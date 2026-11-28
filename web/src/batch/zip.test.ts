// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'

import { crc32 } from './bytes'
import { entryName, slug } from './names'
import { checkName, MAX_ENTRIES, ZipError, ZipWriter } from './zip'

/** A reader that shares no code with the writer: the central directory, then each entry. */
function readZip(zip: Uint8Array): { name: string; data: Uint8Array; crc: number }[] {
  const view = new DataView(zip.buffer, zip.byteOffset, zip.byteLength)
  const end = zip.length - 22
  expect(view.getUint32(end, true)).toBe(0x06054b50)
  const count = view.getUint16(end + 10, true)
  const directorySize = view.getUint32(end + 12, true)
  let at = view.getUint32(end + 16, true)
  expect(at + directorySize).toBe(end)

  const out: { name: string; data: Uint8Array; crc: number }[] = []
  for (let i = 0; i < count; i++) {
    expect(view.getUint32(at, true)).toBe(0x02014b50)
    const crc = view.getUint32(at + 16, true)
    const size = view.getUint32(at + 24, true)
    const nameLength = view.getUint16(at + 28, true)
    const offset = view.getUint32(at + 42, true)
    const name = new TextDecoder().decode(zip.subarray(at + 46, at + 46 + nameLength))

    // The local header must agree with the central one.
    expect(view.getUint32(offset, true)).toBe(0x04034b50)
    expect(view.getUint16(offset + 8, true)).toBe(0)
    expect(view.getUint32(offset + 14, true)).toBe(crc)
    expect(view.getUint32(offset + 22, true)).toBe(size)
    const localName = view.getUint16(offset + 26, true)
    const start = offset + 30 + localName
    out.push({ name, data: zip.subarray(start, start + size), crc })
    at += 46 + nameLength
  }
  return out
}

describe('crc32', () => {
  it('matches the check value of the standard', () => {
    expect(crc32(new TextEncoder().encode('123456789'))).toBe(0xcbf43926)
  })

  it('is zero for no data', () => {
    expect(crc32(new Uint8Array(0))).toBe(0)
  })
})

describe('ZipWriter', () => {
  it('writes entries that read back with their name, bytes and checksum', () => {
    const zip = new ZipWriter()
    const a = new TextEncoder().encode('first file')
    const b = Uint8Array.from({ length: 1000 }, (_, i) => i % 251)
    zip.add('0002-buero.png', a)
    zip.add('0003.png', b)

    const entries = readZip(zip.finish())
    expect(entries.map((e) => e.name)).toEqual(['0002-buero.png', '0003.png'])
    expect(Array.from(entries[0].data)).toEqual(Array.from(a))
    expect(Array.from(entries[1].data)).toEqual(Array.from(b))
    expect(entries[1].crc).toBe(crc32(b))
  })

  it('writes an archive with no entry that still has a directory', () => {
    expect(readZip(new ZipWriter().finish())).toEqual([])
  })

  it('writes the same bytes for the same entries', () => {
    const make = () => {
      const zip = new ZipWriter()
      zip.add('0002.png', Uint8Array.of(1, 2, 3))
      return zip.finish()
    }
    expect(Array.from(make())).toEqual(Array.from(make()))
  })

  it('counts the bytes written so far', () => {
    const zip = new ZipWriter()
    expect(zip.length).toBe(0)
    zip.add('0002.png', new Uint8Array(10))
    expect(zip.length).toBe(30 + 8 + 10)
  })

  it.each([
    ['a parent directory', '../evil.png'],
    ['a deeper parent directory', 'a/../../evil.png'],
    ['an absolute path', '/etc/passwd'],
    ['a Windows drive', 'C:evil.png'],
    ['a backslash path', '..\\evil.png'],
    ['a directory part', 'sub/0002.png'],
    ['a leading dot', '.hidden.png'],
    ['a name that is two dots', '..'],
    ['two dots inside', 'a..b.png'],
    ['a trailing dot', 'file.'],
    ['a space', 'my file.png'],
    ['a newline', 'a\nb.png'],
    ['a NUL', 'a\u0000b.png'],
    ['a non ASCII letter', 'büro.png'],
    ['a right to left override', 'a‮gnp.exe'],
    ['an empty name', ''],
    ['a name of 101 characters', 'a'.repeat(101)],
    ['a Windows device name', 'con.png'],
    ['a Windows device name in capitals', 'NUL'],
    ['a Windows port name', 'com1.txt'],
  ])('refuses %s', (_name, name) => {
    expect(() => new ZipWriter().add(name, new Uint8Array(1))).toThrow(ZipError)
    expect(() => checkName(name)).toThrow(/entry name/)
  })

  it('takes a name of exactly 100 characters', () => {
    expect(() => checkName('a'.repeat(100))).not.toThrow()
  })

  it('refuses a name already taken, whatever its case', () => {
    const zip = new ZipWriter()
    zip.add('0002.png', new Uint8Array(1))
    expect(() => zip.add('0002.PNG', new Uint8Array(1))).toThrow(/is taken/)
  })

  it('refuses an entry past the entry bound and keeps the earlier ones intact', () => {
    const zip = new ZipWriter()
    for (let i = 0; i < MAX_ENTRIES; i++) zip.add(`${i}.txt`, new Uint8Array(0))
    expect(() => zip.add('one-more.txt', new Uint8Array(0))).toThrow(/more than 1000 entries/)
    expect(readZip(zip.finish())).toHaveLength(MAX_ENTRIES)
  })
})

describe('slug and entryName', () => {
  it.each([
    ['Regal 7, Fach B', 'regal-7-fach-b'],
    ['Büro Süd', 'buro-sud'],
    ['Straße', 'strasse'],
    ['../../etc/passwd', 'etc-passwd'],
    ['  --  ', ''],
    ['東京', ''],
    ['', ''],
    ['a'.repeat(60), 'a'.repeat(40)],
    // Cut where a hyphen would end the name.
    ['a'.repeat(39) + ' bbb', 'a'.repeat(39)],
  ])('turns %j into %j', (label, expected) => {
    expect(slug(label)).toBe(expected)
  })

  it('numbers an entry by its line and appends the label', () => {
    expect(entryName(7, 'Regal 7', 'png')).toBe('0007-regal-7.png')
    expect(entryName(12345, '', 'png')).toBe('12345.png')
  })

  it.each(['../../x', 'CON', 'a/b', '‮evil', 'x'.repeat(5000), '.', '東京', 'a\nb'])(
    'builds a name the writer accepts from the label %j',
    (label) => {
      expect(() => checkName(entryName(2, label, 'png'))).not.toThrow()
    },
  )
})
