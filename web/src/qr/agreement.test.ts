// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * The browser's half of the agreement between the two renderers, see
 * docs/adr/0001. The Go package internal/qr reads the same configuration
 * files, draws its own code, and decodes both its own PNG and the PNG this
 * test pins. Neither side can make the bytes equal, since the two encoders
 * may pick different masks, so what is held is that both read back as the
 * same text.
 *
 * Each configuration in internal/qr/testdata/agreement is read the way the
 * page reads its link and drawn by the page's own pipeline. The committed PNG
 * must hold exactly those pixels. The comparison is on pixels, not on file
 * bytes, because the bytes of a compressed PNG depend on the zlib build.
 * After a deliberate change of the pipeline, QARR_UPDATE_FIXTURES=1 rewrites
 * the files, and the diff is reviewed like code.
 */

import { readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { crc32, deflateSync, inflateSync } from 'node:zlib'

import { describe, expect, it } from 'vitest'

import { decodeFragment } from '../url/fragment'
import { decodes, render } from './render'

// Vitest runs from web/. The jsdom environment gives import.meta.url no file
// scheme, so the directory is found from the working directory instead.
const directory = join(process.cwd(), '..', 'internal', 'qr', 'testdata', 'agreement')

const signature = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a])

function chunk(type: string, data: Buffer): Buffer {
  const length = Buffer.alloc(4)
  length.writeUInt32BE(data.length)
  const body = Buffer.concat([Buffer.from(type, 'latin1'), data])
  const sum = Buffer.alloc(4)
  sum.writeUInt32BE(crc32(body))
  return Buffer.concat([length, body, sum])
}

/** An RGBA buffer as a PNG file, every row unfiltered. */
function pngBytes(pixels: Uint8ClampedArray, width: number, height: number): Buffer {
  const stride = width * 4
  const rows = Buffer.alloc(height * (1 + stride))
  for (let y = 0; y < height; y++) {
    rows.set(pixels.subarray(y * stride, (y + 1) * stride), y * (1 + stride) + 1)
  }
  const header = Buffer.alloc(13)
  header.writeUInt32BE(width, 0)
  header.writeUInt32BE(height, 4)
  header.set([8, 6, 0, 0, 0], 8)
  return Buffer.concat([
    signature,
    chunk('IHDR', header),
    chunk('IDAT', deflateSync(rows, { level: 9 })),
    chunk('IEND', Buffer.alloc(0)),
  ])
}

/** The pixels of a PNG this test wrote: 8 bit RGBA, every row unfiltered. */
function readPixels(file: Buffer): { width: number; height: number; pixels: Buffer } {
  expect(file.subarray(0, 8).equals(signature)).toBe(true)
  let width = 0
  let height = 0
  const data: Buffer[] = []
  for (let at = 8; at < file.length;) {
    const length = file.readUInt32BE(at)
    const type = file.subarray(at + 4, at + 8).toString('latin1')
    const body = file.subarray(at + 8, at + 8 + length)
    if (type === 'IHDR') {
      width = body.readUInt32BE(0)
      height = body.readUInt32BE(4)
    }
    if (type === 'IDAT') data.push(body)
    at += 12 + length
  }
  const rows = inflateSync(Buffer.concat(data))
  const stride = width * 4
  const pixels = Buffer.alloc(height * stride)
  for (let y = 0; y < height; y++) {
    expect(rows[y * (1 + stride)]).toBe(0)
    rows.copy(pixels, y * stride, y * (1 + stride) + 1, (y + 1) * (1 + stride))
  }
  return { width, height, pixels }
}

const names = readdirSync(directory)
  .filter((file) => file.endsWith('.json'))
  .map((file) => file.slice(0, -'.json'.length))
  .sort()

describe('agreement with the Go renderer', () => {
  it('has configurations to agree on', () => {
    expect(names.length).toBeGreaterThanOrEqual(6)
  })

  it.each(names)(
    '%s: the page reads the configuration and draws a code that reads back',
    (name) => {
      const json = readFileSync(join(directory, `${name}.json`), 'utf8')
      const wanted = JSON.parse(json) as { text: string }

      // The way the page reads a link: the JSON, URL encoded, as a fragment.
      const restored = decodeFragment(encodeURIComponent(json.trim()))
      if (restored === null) {
        throw new Error(`${name}: the page cannot read the configuration`)
      }
      expect(restored.text).toBe(wanted.text)

      const result = render(restored.text, restored.style)
      expect(decodes(result, wanted.text)).toBe(true)

      const file = join(directory, `${name}.png`)
      if (process.env.QARR_UPDATE_FIXTURES === '1') {
        writeFileSync(file, pngBytes(result.pixels, result.width, result.height))
      }
      const pinned = readPixels(readFileSync(file))
      expect(pinned.width).toBe(result.width)
      expect(pinned.height).toBe(result.height)
      expect(pinned.pixels.equals(Buffer.from(result.pixels))).toBe(true)
    },
  )
})
