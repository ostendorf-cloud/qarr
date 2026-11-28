// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * Readers for what the writers in this folder produce, for the tests only.
 * They share only `crc32` with the writers, whose check value the zip test
 * anchors, so a test that reads a file back checks the format and not the
 * writer against itself. Nothing in the page imports this file.
 */

import { inflateSync } from 'node:zlib'

import { expect } from 'vitest'

import { crc32 } from './bytes'

export interface ZipEntry {
  name: string
  data: Uint8Array
  crc: number
}

/** The central directory, then each entry, checking that the local headers agree. */
export function readZip(zip: Uint8Array): ZipEntry[] {
  const view = new DataView(zip.buffer, zip.byteOffset, zip.byteLength)
  const end = zip.length - 22
  expect(view.getUint32(end, true)).toBe(0x06054b50)
  const count = view.getUint16(end + 10, true)
  const directorySize = view.getUint32(end + 12, true)
  let at = view.getUint32(end + 16, true)
  expect(at + directorySize).toBe(end)

  const out: ZipEntry[] = []
  for (let i = 0; i < count; i++) {
    expect(view.getUint32(at, true)).toBe(0x02014b50)
    const crc = view.getUint32(at + 16, true)
    const size = view.getUint32(at + 24, true)
    const nameLength = view.getUint16(at + 28, true)
    const offset = view.getUint32(at + 42, true)
    const name = new TextDecoder().decode(zip.subarray(at + 46, at + 46 + nameLength))

    expect(view.getUint32(offset, true)).toBe(0x04034b50)
    expect(view.getUint16(offset + 8, true)).toBe(0)
    expect(view.getUint32(offset + 14, true)).toBe(crc)
    expect(view.getUint32(offset + 22, true)).toBe(size)
    const localName = view.getUint16(offset + 26, true)
    const start = offset + 30 + localName
    const data = zip.subarray(start, start + size)
    expect(crc32(data)).toBe(crc)
    out.push({ name, data, crc })
    at += 46 + nameLength
  }
  return out
}

export interface DecodedPng {
  width: number
  height: number
  pixels: Uint8Array
}

/** A reader for exactly what the PNG writer produces, checking every checksum. */
export function decodePng(png: Uint8Array): DecodedPng {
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
