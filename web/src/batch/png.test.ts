// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { inflateSync } from 'node:zlib'

import jsQR from 'jsqr'
import { describe, expect, it } from 'vitest'

import { crc32 } from './bytes'
import { encodePng } from './png'
import { render } from '../qr/render'
import { defaultStyle } from '../qr/style'

interface Decoded {
  width: number
  height: number
  pixels: Uint8Array
}

/** A PNG reader for exactly what the writer produces, checking every checksum. */
function decode(png: Uint8Array): Decoded {
  expect(Array.from(png.subarray(0, 8))).toEqual([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a])
  const view = new DataView(png.buffer, png.byteOffset, png.byteLength)
  let at = 8
  let width = 0
  let height = 0
  const idat: Uint8Array[] = []
  const types: string[] = []
  while (at < png.length) {
    const length = view.getUint32(at)
    const type = String.fromCharCode(...png.subarray(at + 4, at + 8))
    const data = png.subarray(at + 8, at + 8 + length)
    expect(view.getUint32(at + 8 + length)).toBe(crc32(png.subarray(at + 4, at + 8 + length)))
    types.push(type)
    if (type === 'IHDR') {
      width = view.getUint32(at + 8)
      height = view.getUint32(at + 12)
      expect(Array.from(data.subarray(8))).toEqual([8, 6, 0, 0, 0])
    }
    if (type === 'IDAT') idat.push(data)
    at += 12 + length
  }
  expect(types).toEqual(['IHDR', 'IDAT', 'IEND'])
  const raw = inflateSync(Buffer.concat(idat))
  const stride = width * 4
  expect(raw.length).toBe(height * (stride + 1))
  const pixels = new Uint8Array(height * stride)
  for (let y = 0; y < height; y++) {
    expect(raw[y * (stride + 1)]).toBe(0)
    pixels.set(raw.subarray(y * (stride + 1) + 1, (y + 1) * (stride + 1)), y * stride)
  }
  return { width, height, pixels }
}

describe('encodePng', () => {
  it('writes the pixels it was given, losslessly', async () => {
    const pixels = Uint8ClampedArray.from({ length: 3 * 2 * 4 }, (_, i) => (i * 37) % 256)
    const out = decode(await encodePng(pixels, 3, 2))
    expect(out.width).toBe(3)
    expect(out.height).toBe(2)
    expect(Array.from(out.pixels)).toEqual(Array.from(pixels))
  })

  it('writes a drawn code that decodes back to its content', async () => {
    const content = 'WIFI:T:WPA;S:Buero;P:geheim-1234;;'
    const drawn = render(content, defaultStyle())
    const out = decode(await encodePng(drawn.pixels, drawn.width, drawn.height))
    const read = jsQR(new Uint8ClampedArray(out.pixels), out.width, out.height)
    expect(read?.data).toBe(content)
  })

  it('compresses a two colour code far below its raw size', async () => {
    const drawn = render('https://qarr.example/s/lager', defaultStyle())
    const png = await encodePng(drawn.pixels, drawn.width, drawn.height)
    expect(png.length).toBeLessThan(drawn.pixels.length / 20)
  })

  it.each([
    ['no width', 0, 2, 0],
    ['no height', 2, 0, 0],
    ['a fractional width', 1.5, 2, 12],
    ['a buffer too short for its size', 2, 2, 12],
    ['a buffer too long for its size', 2, 2, 20],
  ])('refuses %s', async (_name, width, height, length) => {
    await expect(encodePng(new Uint8ClampedArray(length), width, height)).rejects.toThrow(
      RangeError,
    )
  })
})
