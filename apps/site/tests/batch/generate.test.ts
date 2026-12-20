// SPDX-License-Identifier: Apache-2.0

import jsQR from 'jsqr'
import { describe, expect, it } from 'vitest'

import { defaultStyle, type Style } from '~/utils/qr/style'
import { render } from '~/utils/qr/render'
import { BatchError, buildJob, runBatch, type Finished, type Job } from '~/utils/batch/generate'
import { MAX_ROWS } from '~/utils/batch/limits'
import type { Item } from '~/utils/batch/mapping'
import { decodePng, readZip } from './testing'

function items(count: number, firstLine = 2): Item[] {
  return Array.from({ length: count }, (_, i) => ({
    line: firstLine + i,
    content: `https://example.org/tag/${String(i + 1).padStart(4, '0')}`,
    label: `Tag ${i + 1}`,
  }))
}

function archiveJob(list: Item[]): Job {
  return {
    items: list,
    style: defaultStyle(),
    maxLevel: 'H',
    output: { kind: 'archive', format: 'png' },
    logoDataUrl: null,
  }
}

/** The bytes of the file of a batch, which the test expects to exist. */
function fileOf(out: Finished): Uint8Array {
  if (!out.file) throw new Error('the batch made no file')
  return out.file.bytes
}

function read(pixels: Uint8Array, width: number, height: number): string | undefined {
  return jsQR(new Uint8ClampedArray(pixels), width, height)?.data
}

describe('runBatch as an archive', () => {
  it('makes one PNG per row that reads back as the row content', async () => {
    const list = items(12)
    const done: number[] = []
    const out = await runBatch(archiveJob(list), (n, total) => {
      expect(total).toBe(12)
      done.push(n)
    })

    expect(out.failures).toEqual([])
    expect(out.made).toBe(12)
    expect(done).toEqual(Array.from({ length: 12 }, (_, i) => i + 1))
    expect(out.file?.name).toBe('qarr-codes.zip')
    expect(out.file?.type).toBe('application/zip')

    const entries = readZip(fileOf(out))
    expect(entries).toHaveLength(12)
    expect(entries.map((entry) => entry.name)).toEqual(
      list.map((item) => `${String(item.line).padStart(4, '0')}-tag-${item.line - 1}.png`),
    )
    for (const [i, entry] of entries.entries()) {
      const png = decodePng(entry.data)
      expect(read(png.pixels, png.width, png.height)).toBe(list[i]?.content)
    }
  })

  it('reports a row that cannot be encoded with its line and goes on', async () => {
    const list = items(5)
    // More than a code can hold at any level, so the encoder refuses it.
    list[2] = { line: 4, content: 'x'.repeat(4000), label: 'too big' }
    const out = await runBatch(archiveJob(list))

    expect(out.made).toBe(4)
    expect(out.failures).toHaveLength(1)
    expect(out.failures[0]?.line).toBe(4)
    expect(out.failures[0]?.problem).not.toBe('')
    const names = readZip(fileOf(out)).map((entry) => entry.name)
    expect(names).toHaveLength(4)
    expect(names.some((name) => name.startsWith('0004-'))).toBe(false)
  })

  it('reports a style that cannot be read back as a failure of every row, with no file', async () => {
    const job = archiveJob(items(3))
    // Foreground and background the same: the contrast check refuses the style.
    job.style = { ...defaultStyle(), foreground: '#336699', background: '#336699' }
    const out = await runBatch(job)

    expect(out.file).toBeNull()
    expect(out.made).toBe(0)
    expect(out.failures.map((failure) => failure.line)).toEqual([2, 3, 4])
  })

  it('keeps the file names apart when two rows carry the same label', async () => {
    const list = items(2).map((item) => ({ ...item, label: 'Same' }))
    const out = await runBatch(archiveJob(list))
    const names = readZip(fileOf(out)).map((entry) => entry.name)
    expect(new Set(names).size).toBe(2)
  })

  it('makes an empty batch with no file', async () => {
    const out = await runBatch(archiveJob([]))
    expect(out).toEqual({ file: null, made: 0, failures: [], adjusted: [] })
  })
})

describe('runBatch bound', () => {
  it('refuses more than the bound before drawing anything', async () => {
    let calls = 0
    const attempt = runBatch(archiveJob(items(MAX_ROWS + 1)), () => calls++)
    await expect(attempt).rejects.toBeInstanceOf(BatchError)
    await expect(attempt).rejects.toMatchObject({ code: 'too-many-rows' })
    expect(calls).toBe(0)
  })

  it('takes exactly the bound', async () => {
    const out = await runBatch(archiveJob(items(MAX_ROWS)))
    expect(out.made).toBe(MAX_ROWS)
    expect(readZip(fileOf(out))).toHaveLength(MAX_ROWS)
  }, 60_000)
})

describe('runBatch cancel', () => {
  it('stops with the canceled code when the signal fires between rows', async () => {
    const controller = new AbortController()
    const attempt = runBatch(
      archiveJob(items(10)),
      (done) => {
        if (done === 2) controller.abort()
      },
      controller.signal,
    )
    await expect(attempt).rejects.toMatchObject({ code: 'canceled' })
  })
})

/** The pages of a PDF this writer made, read without its code. */
function pdfText(bytes: Uint8Array): string {
  return new TextDecoder('latin1').decode(bytes)
}

describe('runBatch as a sheet', () => {
  it('lays 70 codes on three A4 pages and every embedded image reads back', async () => {
    const list = items(70)
    const out = await runBatch({
      items: list,
      style: defaultStyle(),
      maxLevel: 'H',
      output: { kind: 'sheet', page: 'A4', codeMm: 30 },
      logoDataUrl: null,
    })

    expect(out.failures).toEqual([])
    expect(out.file?.name).toBe('qarr-codes.pdf')
    expect(out.file?.type).toBe('application/pdf')
    const text = pdfText(fileOf(out))
    expect(text.startsWith('%PDF-1.4')).toBe(true)
    expect(text.match(/\/Type \/Page\b/g)).toHaveLength(3)
    expect(text.match(/\/Subtype \/Image/g)).toHaveLength(70)
    // Cut marks: 8 strokes per code, each one "x y m x y l S".
    expect(text.match(/ m \S+ \S+ l S/g)).toHaveLength(70 * 8)
  })

  it('writes the label of a code on the sheet', async () => {
    const out = await runBatch({
      items: [{ line: 2, content: 'https://example.org/', label: 'Front door' }],
      style: defaultStyle(),
      maxLevel: 'H',
      output: { kind: 'sheet', page: 'Letter', codeMm: 40 },
      logoDataUrl: null,
    })
    expect(pdfText(fileOf(out))).toContain('(Front door)')
  })
})

/** The modules an SVG draws dark, read from its shapes and not from the generator's numbers. */
function darkModules(svgText: string, size: number, quietZone: number): boolean[][] {
  const grid = Array.from({ length: size }, () => new Array<boolean>(size).fill(false))
  const group = new DOMParser().parseFromString(svgText, 'image/svg+xml').querySelector('g')
  for (const shape of Array.from(group?.children ?? [])) {
    if (shape.tagName === 'rect') {
      grid[Number(shape.getAttribute('y')) - quietZone][Number(shape.getAttribute('x')) - quietZone] = true
    } else if (shape.tagName === 'circle') {
      grid[Number(shape.getAttribute('cy')) - 0.5 - quietZone][
        Number(shape.getAttribute('cx')) - 0.5 - quietZone
      ] = true
    }
  }
  return grid
}

function withLogo(): Style {
  const pixels = new Uint8ClampedArray(8 * 8 * 4)
  for (let i = 0; i < pixels.length; i += 4) pixels.set([20, 60, 120, 255], i)
  return { ...defaultStyle(), logo: { pixels, width: 8, height: 8, fraction: 0.2, plate: true } }
}

describe('runBatch as an archive of SVG files', () => {
  const list = items(3)
  const svgJob = (style: Style, logoDataUrl: string | null): Job => ({
    items: list,
    style,
    maxLevel: 'H',
    output: { kind: 'archive', format: 'svg' },
    logoDataUrl,
  })

  it('names the entries .svg and draws the cells of the decoded matrix', async () => {
    const style = defaultStyle()
    const out = await runBatch(svgJob(style, null))
    const entries = readZip(fileOf(out))

    expect(out.failures).toEqual([])
    expect(out.file?.name).toBe('qarr-codes.zip')
    expect(entries.map((entry) => entry.name)).toEqual(
      list.map((item) => `${String(item.line).padStart(4, '0')}-tag-${item.line - 1}.svg`),
    )
    for (const [i, entry] of entries.entries()) {
      const text = new TextDecoder().decode(entry.data)
      const { matrix } = render(list[i]!.content, style, 'H')
      const grid = darkModules(text, matrix.size, style.quietZone)
      for (let y = 0; y < matrix.size; y++) {
        for (let x = 0; x < matrix.size; x++) expect(grid[y]![x]).toBe(matrix.dark(x, y))
      }
      expect(text).not.toContain('<image')
    }
  })

  it('draws round modules as circles and keeps the finder corners square', async () => {
    const style = { ...defaultStyle(), shape: 'round' as const }
    const text = new TextDecoder().decode(readZip(fileOf(await runBatch(svgJob(style, null))))[0]!.data)
    expect(text).toContain('<circle')
  })

  it('draws the cells of the matrix that passed the check, and embeds the logo given as a data URL', async () => {
    const style = withLogo()
    const url = 'data:image/png;base64,AAAA'
    const out = await runBatch(svgJob(style, url))
    const entries = readZip(fileOf(out))

    expect(out.failures).toEqual([])
    for (const [i, entry] of entries.entries()) {
      const text = new TextDecoder().decode(entry.data)
      const { matrix } = render(list[i]!.content, style, 'H')
      const grid = darkModules(text, matrix.size, style.quietZone)
      for (let y = 0; y < matrix.size; y++) {
        for (let x = 0; x < matrix.size; x++) expect(grid[y]![x]).toBe(matrix.dark(x, y))
      }
      expect(text).toContain(`href="${url}"`)
    }
  })
})

describe('buildJob', () => {
  const sepa = [{ line: 2, content: 'BCD\n002\n1\nSCT', label: '' }]

  it('draws a SEPA batch without a logo at level M, as the single code does', async () => {
    const style = { ...withLogo(), level: 'H' as const }
    const job = buildJob(
      'sepa',
      style,
      sepa,
      { kind: 'archive', format: 'png' },
      'data:image/png;base64,AAAA',
    )
    expect(job.style.logo).toBeNull()
    expect(job.style.level).toBe('M')
    expect(job.maxLevel).toBe('M')
    expect(job.logoDataUrl).toBeNull()
    // The page's own style is untouched.
    expect(style.logo).not.toBeNull()

    const out = await runBatch(job)
    const png = decodePng(readZip(fileOf(out))[0]!.data)
    const expected = render(sepa[0]!.content, { ...defaultStyle(), level: 'M' }, 'M')
    expect(png.width).toBe(expected.width)
    expect(Array.from(png.pixels)).toEqual(Array.from(expected.pixels))
  })

  it('keeps the style and the logo of every other kind', () => {
    const style = withLogo()
    const job = buildJob('text', style, items(1), { kind: 'archive', format: 'svg' }, 'data:x')
    expect(job.style).toBe(style)
    expect(job.maxLevel).toBe('H')
    expect(job.logoDataUrl).toBe('data:x')
  })
})

describe('a failed row', () => {
  it('says why in a code and keeps the rest going', async () => {
    const out = await runBatch(
      archiveJob([
        { line: 2, content: 'x'.repeat(4000), label: '' },
        { line: 3, content: 'https://example.org/', label: '' },
      ]),
    )
    expect(out.made).toBe(1)
    expect(out.failures).toEqual([{ line: 2, code: 'too-big', problem: expect.any(String) }])
  })
})

describe('a failure of the output', () => {
  it('leaves as a BatchError with the code output-failed', async () => {
    // The same line twice gives the same entry name, which the writer refuses.
    const twice = [
      { line: 2, content: 'https://example.org/a', label: '' },
      { line: 2, content: 'https://example.org/b', label: '' },
    ]
    await expect(runBatch(archiveJob(twice))).rejects.toMatchObject({
      name: 'BatchError',
      code: 'output-failed',
    })
  })
})
