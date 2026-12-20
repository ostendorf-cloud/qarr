// SPDX-License-Identifier: Apache-2.0

import { inflateSync } from 'node:zlib'

import jsQR from 'jsqr'
import { describe, expect, it } from 'vitest'

import {
  fitLabel,
  LATIN1_WIDTHS,
  layout,
  MAX_CODE_MM,
  MIN_CODE_MM,
  PAGE_SIZES,
  PdfError,
  PdfSheet,
  pdfString,
  textWidth,
  WIDTHS,
  winAnsi,
  type PageName,
} from '~/utils/batch/pdf'
import { render } from '~/utils/qr/render'
import { defaultStyle } from '~/utils/qr/style'

const MM = 72 / 25.4

function latin1(bytes: Uint8Array): string {
  return Buffer.from(bytes).toString('latin1')
}

/** A sheet of WiFi codes the way an inventory export would make them. */
async function wifiSheet(count: number, page: PageName, codeMm: number, label = true) {
  const sheet = new PdfSheet(page, codeMm)
  const contents: string[] = []
  for (let i = 1; i <= count; i++) {
    const content = `WIFI:T:WPA;S:Lager-${i};P:geheim-${1000 + i};;`
    const drawn = render(content, defaultStyle())
    await sheet.add(drawn.pixels, drawn.width, drawn.height, label ? `Regal ${i}` : '')
    contents.push(content)
  }
  return { pdf: sheet.finish(), contents }
}

/** The decoded text of each page's content stream. */
function pageContents(text: string): string[] {
  const out: string[] = []
  for (const match of text.matchAll(/<< {2}\/Length (\d+) >>\nstream\n/g)) {
    const start = (match.index ?? 0) + match[0].length
    out.push(text.slice(start, start + Number(match[1])))
  }
  return out
}

/** Each image stream, inflated, with its size. */
function images(text: string): { width: number; height: number; rgb: Buffer }[] {
  const out: { width: number; height: number; rgb: Buffer }[] = []
  const pattern =
    /\/Subtype \/Image \/Width (\d+) \/Height (\d+) \/ColorSpace \/DeviceRGB \/BitsPerComponent 8 \/Filter \/FlateDecode \/Length (\d+) >>\nstream\n/g
  for (const match of text.matchAll(pattern)) {
    const start = (match.index ?? 0) + match[0].length
    const raw = Buffer.from(text.slice(start, start + Number(match[3])), 'latin1')
    out.push({ width: Number(match[1]), height: Number(match[2]), rgb: inflateSync(raw) })
  }
  return out
}

function toRgba(rgb: Buffer): Uint8ClampedArray {
  const out = new Uint8ClampedArray((rgb.length / 3) * 4)
  for (let i = 0, o = 0; i < rgb.length; i += 3, o += 4) {
    out[o] = rgb[i]
    out[o + 1] = rgb[i + 1]
    out[o + 2] = rgb[i + 2]
    out[o + 3] = 255
  }
  return out
}

describe('a print sheet', () => {
  it('holds every code on pages of the chosen size, and each code reads back', async () => {
    const { pdf, contents } = await wifiSheet(70, 'A4', 30)
    const text = latin1(pdf)

    expect(text.startsWith('%PDF-1.4\n')).toBe(true)
    expect(text.endsWith('%%EOF\n')).toBe(true)
    // 5 columns by 6 rows of a 30 mm code with a label: 30 a page, 70 codes.
    expect(text.match(/\/Type \/Page /g)).toHaveLength(3)
    expect(text).toContain('/Count 3')
    expect(text).toContain(`/MediaBox [0 0 ${Math.round(210 * MM * 1000) / 1000} `)

    const found = images(text)
    expect(found).toHaveLength(70)
    for (const [i, image] of found.entries()) {
      const read = jsQR(toRgba(image.rgb), image.width, image.height)
      expect(read?.data).toBe(contents[i])
    }
  })

  it('writes a cross reference table that points at every object', async () => {
    const { pdf } = await wifiSheet(7, 'A4', 30)
    const text = latin1(pdf)
    const start = Number(/startxref\n(\d+)\n%%EOF\n$/.exec(text)?.[1])
    expect(text.slice(start, start + 5)).toBe('xref\n')
    const lines = text.slice(start).split('\n')
    const [, size] = lines[1].split(' ').map(Number)
    expect(lines[2]).toBe('0000000000 65535 f ')
    for (let id = 1; id < size; id++) {
      const entry = lines[2 + id]
      expect(entry).toMatch(/^\d{10} 00000 n $/)
      expect(entry).toHaveLength(19)
      const offset = Number(entry.slice(0, 10))
      expect(text.slice(offset, offset + `${id} 0 obj`.length)).toBe(`${id} 0 obj`)
    }
    expect(text).toContain(`/Size ${size}`)
  })

  it('puts a cut mark at both ends of every cell edge, eight strokes a cell', async () => {
    const { pdf } = await wifiSheet(12, 'A4', 30)
    const strokes = pageContents(latin1(pdf)).join('\n').match(/ l S$/gm) ?? []
    expect(strokes).toHaveLength(12 * 8)
  })

  it('keeps every cell on the page and a gutter between neighbors', async () => {
    const { pdf } = await wifiSheet(30, 'A4', 30)
    const content = pageContents(latin1(pdf))[0]
    const cells = [...content.matchAll(/q ([\d.]+) 0 0 [\d.]+ ([\d.]+) ([\d.]+) cm/g)].map((m) => ({
      side: Number(m[1]),
      x: Number(m[2]),
      y: Number(m[3]),
    }))
    expect(cells).toHaveLength(30)
    const { width, height } = PAGE_SIZES.A4
    for (const c of cells) {
      expect(c.side).toBeCloseTo(30 * MM, 2)
      expect(c.x).toBeGreaterThanOrEqual(10 * MM - 0.01)
      expect(c.x + c.side).toBeLessThanOrEqual((width - 10) * MM + 0.01)
      expect(c.y).toBeGreaterThanOrEqual(10 * MM - 0.01)
      expect(c.y + c.side).toBeLessThanOrEqual((height - 10) * MM + 0.01)
    }
    for (const [i, a] of cells.entries()) {
      for (const b of cells.slice(i + 1)) {
        const apartX = Math.abs(a.x - b.x) - a.side
        const apartY = Math.abs(a.y - b.y) - a.side
        // Never closer than the gutter in both directions at once.
        expect(Math.max(apartX, apartY)).toBeGreaterThanOrEqual(8 * MM - 0.01)
      }
    }
  })

  it('sets the label under its code, with a label per code that has one', async () => {
    const sheet = new PdfSheet('A4', 40)
    const drawn = render('https://qarr.example/a', defaultStyle())
    await sheet.add(drawn.pixels, drawn.width, drawn.height, 'Regal 7, Fach B')
    await sheet.add(drawn.pixels, drawn.width, drawn.height, '')
    const content = pageContents(latin1(sheet.finish()))[0]
    expect(content).toContain('/F1 8 Tf')
    expect(content.match(/ Tj ET/g)).toHaveLength(1)
    expect(content).toContain('(Regal 7\\054 Fach B) Tj ET')
  })

  it('leaves out the label band, and fits more codes, when no code has a label', async () => {
    expect(layout('A4', 30, false).perPage).toBeGreaterThan(layout('A4', 30, true).perPage)
    const { pdf } = await wifiSheet(35, 'A4', 30, false)
    const text = latin1(pdf)
    expect(text).not.toContain('Tj ET')
    // 5 by 7 unlabeled cells fit 35 codes on one page.
    expect(text.match(/\/Type \/Page /g)).toHaveLength(1)
  })

  it.each([
    ['A4', 5, 6],
    ['A3', 7, 9],
    ['Letter', 5, 6],
  ] as const)('lays a 30 mm labeled code out on %s as %i columns of %i rows', (page, c, r) => {
    const grid = layout(page, 30, true)
    expect(grid.columns).toBe(c)
    expect(grid.rows).toBe(r)
    expect(grid.perPage).toBe(c * r)
  })

  it('writes a transparent ground as paper', async () => {
    const sheet = new PdfSheet('A4', 30)
    await sheet.add(new Uint8ClampedArray(2 * 2 * 4), 2, 2, '')
    const [image] = images(latin1(sheet.finish()))
    expect(Array.from(image.rgb)).toEqual(new Array<number>(12).fill(255))
  })

  it('refuses a sheet with no code', () => {
    expect(() => new PdfSheet('A4', 30).finish()).toThrow(PdfError)
  })

  it('refuses a pixel buffer that does not match its size', async () => {
    await expect(new PdfSheet('A4', 30).add(new Uint8ClampedArray(12), 2, 2, '')).rejects.toThrow(
      /does not match/,
    )
  })
})

describe('the size of a code', () => {
  it('takes the smallest and the largest size', () => {
    expect(() => layout('A4', MIN_CODE_MM, true)).not.toThrow()
    expect(layout('A4', MAX_CODE_MM, true).perPage).toBeGreaterThanOrEqual(1)
  })

  it.each([MIN_CODE_MM - 1, MAX_CODE_MM + 1, 0, -5, NaN, Infinity])('refuses %s mm', (mm) => {
    expect(() => layout('A4', mm, true)).toThrow(/between 15 and 100 mm/)
    expect(() => new PdfSheet('A4', mm)).toThrow(PdfError)
  })

  it('refuses a page size it does not know', () => {
    expect(() => layout('B5' as PageName, 30, true)).toThrow(/unknown page size/)
  })
})

describe('a label in the file', () => {
  it('never lets a label close the string or add an operator', async () => {
    const hostile = 'x) Tj 0 0 m 600 800 l S (y'
    const sheet = new PdfSheet('A4', 30)
    const drawn = render('https://qarr.example/a', defaultStyle())
    await sheet.add(drawn.pixels, drawn.width, drawn.height, hostile)
    const content = pageContents(latin1(sheet.finish()))[0]
    // One text object, one string: the only ")" in the file's text is the one that ends it.
    expect(content.match(/ Tj ET/g)).toHaveLength(1)
    const text = /\((.*)\) Tj ET/.exec(content)?.[1] ?? ''
    expect(text).not.toContain(')')
    expect(text).not.toContain('(')
    expect(text).toContain('\\051')
    expect(content.match(/ l S$/gm)).toHaveLength(8)
  })

  it('writes every byte of a string as a letter, a digit, a space or an octal escape', () => {
    const everything = Array.from({ length: 256 }, (_, i) => i)
    expect(pdfString(everything)).toMatch(/^\((?:[A-Za-z0-9 ]|\\[0-7]{3})*\)$/)
  })

  it.each([
    ['Büro Süd', [0x42, 0xfc, 0x72, 0x6f, 0x20, 0x53, 0xfc, 0x64]],
    ['a\tb\nc', [0x61, 0x20, 0x62, 0x20, 0x63]],
    ['Regal 7', [0x52, 0x65, 0x67, 0x61, 0x6c, 0x20, 0x37]],
    ['東京', [0x3f, 0x3f]],
    ['a\u0000b', [0x61, 0x3f, 0x62]],
    ['😀', [0x3f]],
  ])('encodes %j for WinAnsi', (label, bytes) => {
    expect(winAnsi(label)).toEqual(bytes)
  })

  it('cuts a label that is wider than its cell and ends it in three dots', () => {
    const cell = 30 * MM
    const long = 'Regal 7, Fach B, Ersatzteile für die Werkstatt im Untergeschoss'
    const fitted = fitLabel(long, cell)
    expect(textWidth(fitted, 8)).toBeLessThanOrEqual(cell)
    expect(fitted.slice(-3)).toEqual([0x2e, 0x2e, 0x2e])
    expect(fitted.length).toBeGreaterThan(3)
  })

  it('keeps a label that fits as it is', () => {
    expect(fitLabel('Regal 7', 30 * MM)).toEqual(winAnsi('Regal 7'))
  })

  it('gives up on a cell too narrow for even the dots', () => {
    expect(fitLabel('Regal 7', 1)).toEqual([0x2e, 0x2e, 0x2e])
  })

  it('holds a width for each Latin 1 byte from 0xA1, none wider than Æ', () => {
    expect(LATIN1_WIDTHS).toHaveLength(0xff - 0xa1 + 1)
    const at = (char: string) => LATIN1_WIDTHS[char.charCodeAt(0) - 0xa1]
    expect(at('Æ')).toBe(1000)
    expect(at('æ')).toBe(889)
    expect(at('¼')).toBe(834)
    expect(at('½')).toBe(834)
    expect(at('¾')).toBe(834)
    expect(at('©')).toBe(737)
    expect(at('®')).toBe(737)
    expect(at('ü')).toBe(556)
    expect(Math.max(...LATIN1_WIDTHS)).toBe(1000)
  })

  it('keeps a label of the widest letters inside its cell, in the fitted text and in the file', async () => {
    const cell = 30 * MM
    // Æ is 1000 units wide, so 8 pt each. Counted by hand, not with textWidth.
    const fitted = fitLabel('Æ'.repeat(40), cell)
    const letters = fitted.filter((byte) => byte === 0xc6).length
    expect(letters).toBeGreaterThan(0)
    expect(letters * 8 + 3 * 0.278 * 8).toBeLessThanOrEqual(cell)

    const sheet = new PdfSheet('A4', 30)
    const drawn = render('https://qarr.example/a', defaultStyle())
    await sheet.add(drawn.pixels, drawn.width, drawn.height, 'Æ'.repeat(40))
    const content = pageContents(latin1(sheet.finish()))[0]
    const grid = layout('A4', 30, true)
    const [, x, shown] = /BT \/F1 8 Tf ([\d.]+) [\d.]+ Td \(([^)]*)\) Tj ET/.exec(content) ?? []
    const width = (shown.match(/\\306/g)?.length ?? 0) * 8 + 3 * 0.278 * 8
    expect(Number(x)).toBeGreaterThanOrEqual(grid.left - 0.01)
    expect(Number(x) + width).toBeLessThanOrEqual(grid.left + grid.cellWidth + 0.01)
  })

  it('holds a width for each printable ASCII character', () => {
    expect(WIDTHS).toHaveLength(95)
    // A few values of the Helvetica metrics, to catch a shifted table.
    expect(WIDTHS[' '.charCodeAt(0) - 32]).toBe(278)
    expect(WIDTHS['A'.charCodeAt(0) - 32]).toBe(667)
    expect(WIDTHS['i'.charCodeAt(0) - 32]).toBe(222)
    expect(WIDTHS['W'.charCodeAt(0) - 32]).toBe(944)
    expect(WIDTHS['~'.charCodeAt(0) - 32]).toBe(584)
  })
})

describe('the code of a refusal', () => {
  it('says why a sheet was refused', () => {
    const codeOf = (run: () => void) => {
      try {
        run()
      } catch (caught) {
        return caught instanceof PdfError ? caught.code : 'other'
      }
      return 'none'
    }
    expect(codeOf(() => new PdfSheet('A4', 14))).toBe('code-size')
    expect(codeOf(() => new PdfSheet('A5' as 'A4', 30))).toBe('page-size')
    expect(codeOf(() => new PdfSheet('A4', 30).finish())).toBe('no-code')
  })
})
