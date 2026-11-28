// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import jsQR from 'jsqr'
import { describe, expect, it } from 'vitest'

import { encodePng } from './png'
import { decodePng as decode } from './testing'
import { render } from '../qr/render'
import { defaultStyle } from '../qr/style'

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
