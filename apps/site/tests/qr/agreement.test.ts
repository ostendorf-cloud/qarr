// SPDX-License-Identifier: Apache-2.0

/**
 * The browser's half of the agreement between the page and the Go API, see decisions/0001.
 * internal/qr/testdata/agreement holds configurations, each the JSON of a share link. This test
 * draws every one with the renderer of the page and compares the picture with the PNG next to it.
 * internal/qr/agreement_test.go reads both pictures and requires that each reads back as the
 * text of its configuration.
 *
 * After a deliberate change of the renderer, QARR_UPDATE_FIXTURES=1 rewrites the PNGs, and the
 * diff is reviewed like code. The configurations are written by hand and never rewritten.
 */

import { readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { deflateSync, inflateSync } from 'node:zlib'

import { describe, expect, it } from 'vitest'

import { render } from '~/utils/qr/render'
import { decodeFragment } from '~/utils/url/fragment'

// Vitest runs from apps/site. The jsdom environment gives import.meta.url no file scheme, so the
// directory is found from the working directory instead.
const directory = join(process.cwd(), '..', '..', 'internal', 'qr', 'testdata', 'agreement')

const names = readdirSync(directory)
  .filter((file) => file.endsWith('.json'))
  .map((file) => file.slice(0, -'.json'.length))
  .sort()

interface Picture {
  width: number
  height: number
  /** RGBA, four bytes per pixel. */
  pixels: Uint8Array
}

const CRC_TABLE = Array.from({ length: 256 }, (_, n) => {
  let c = n
  for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1
  return c >>> 0
})

function crc32(bytes: Uint8Array): number {
  let c = 0xffffffff
  for (const byte of bytes) c = CRC_TABLE[(c ^ byte) & 0xff] ^ (c >>> 8)
  return (c ^ 0xffffffff) >>> 0
}

function chunk(type: string, data: Uint8Array): Buffer {
  const body = Buffer.concat([Buffer.from(type, 'ascii'), data])
  const out = Buffer.alloc(8 + data.length + 4)
  out.writeUInt32BE(data.length, 0)
  body.copy(out, 4)
  out.writeUInt32BE(crc32(body), 8 + data.length)
  return out
}

/** A PNG of 8 bit RGBA, no filter, one IDAT chunk: the smallest encoder that makes a valid file. */
function encodePng(picture: Picture): Buffer {
  const { width, height, pixels } = picture
  const header = Buffer.alloc(13)
  header.writeUInt32BE(width, 0)
  header.writeUInt32BE(height, 4)
  header[8] = 8 // bit depth
  header[9] = 6 // color type: RGBA
  const rows = Buffer.alloc(height * (1 + width * 4))
  for (let y = 0; y < height; y++) {
    const at = y * (1 + width * 4)
    rows[at] = 0 // filter: none
    Buffer.from(pixels.buffer, pixels.byteOffset + y * width * 4, width * 4).copy(rows, at + 1)
  }
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk('IHDR', header),
    chunk('IDAT', deflateSync(rows)),
    chunk('IEND', Buffer.alloc(0)),
  ])
}

/** Reads back a PNG that encodePng wrote. Any other color type or filter is an error. */
function decodePng(file: Buffer): Picture {
  let at = 8
  let width = 0
  let height = 0
  const data: Buffer[] = []
  while (at < file.length) {
    const length = file.readUInt32BE(at)
    const type = file.toString('ascii', at + 4, at + 8)
    const body = file.subarray(at + 8, at + 8 + length)
    if (type === 'IHDR') {
      width = body.readUInt32BE(0)
      height = body.readUInt32BE(4)
      if (body[8] !== 8 || body[9] !== 6) throw new Error('not an 8 bit RGBA png')
    } else if (type === 'IDAT') {
      data.push(body)
    }
    at += 12 + length
  }
  const rows = inflateSync(Buffer.concat(data))
  const pixels = new Uint8Array(width * height * 4)
  for (let y = 0; y < height; y++) {
    const from = y * (1 + width * 4)
    if (rows[from] !== 0) throw new Error('a filtered png row')
    pixels.set(rows.subarray(from + 1, from + 1 + width * 4), y * width * 4)
  }
  return { width, height, pixels }
}

function drawn(name: string): Picture {
  const json = readFileSync(join(directory, `${name}.json`), 'utf8')
  const restored = decodeFragment(encodeURIComponent(json))
  if (!restored) throw new Error(`${name}.json is not a share link`)
  const result = render(restored.text, restored.style)
  return { width: result.width, height: result.height, pixels: new Uint8Array(result.pixels) }
}

describe('page agreement with internal/qr', () => {
  if (process.env.QARR_UPDATE_FIXTURES === '1') {
    it('rewrites the pictures', () => {
      for (const name of names) writeFileSync(join(directory, `${name}.png`), encodePng(drawn(name)))
    })
    return
  }

  it('has at least six configurations', () => {
    expect(names.length).toBeGreaterThanOrEqual(6)
  })

  it.each(names)('%s matches its stored picture', (name) => {
    const stored = decodePng(readFileSync(join(directory, `${name}.png`)))
    const now = drawn(name)
    expect(`${now.width}x${now.height}`).toBe(`${stored.width}x${stored.height}`)
    // The pixels, not the bytes of the file: the compressed bytes belong to the zlib of the day.
    expect(Buffer.from(now.pixels).equals(Buffer.from(stored.pixels))).toBe(true)
  })
})
