// SPDX-License-Identifier: Apache-2.0

/**
 * A ZIP archive of flat files, written without compression: a PNG is already
 * compressed, so deflating it again would cost time for nothing.
 *
 * What an extractor does with an entry name is the risk of any archive writer,
 * the classic being a name with `../` that lands outside the target folder. A
 * name here comes from a CSV cell, so this writer does not trust its caller:
 * it takes only a plain file name of ASCII letters, digits, dots, hyphens and
 * underscores, that starts and ends with a letter or a digit, with no
 * directory part, no drive, no leading dot and no Windows device name, and it
 * refuses a second name that differs only in case. A name that fails throws,
 * it is never rewritten. `entryName` in `names.ts` is what builds names.
 *
 * The format has no ZIP64 part, so the entry count and every size stay under
 * the 16 and 32 bit fields, and exceeding one throws.
 */

import { concat, crc32 } from './bytes'

export const MAX_ENTRIES = 1000
const MAX_BYTES = 0xffffffff - 1024 * 1024

const NAME = /^[A-Za-z0-9](?:[A-Za-z0-9._-]{0,98}[A-Za-z0-9])?$/
const DEVICE = /^(?:con|prn|aux|nul|com[0-9]|lpt[0-9])(?:\..*)?$/i

// 2026-01-01 00:00:00. A fixed stamp keeps the archive the same bytes for the
// same codes, and nothing about when a batch was made belongs in a label file.
const DOS_DATE = ((2026 - 1980) << 9) | (1 << 5) | 1
const DOS_TIME = 0

export type ZipErrorCode = 'unsafe-name' | 'reserved-name' | 'name-taken' | 'too-many-entries' | 'too-large'

/** A refusal of the writer. The code is what a page maps to its own words. */
export class ZipError extends Error {
  constructor(
    readonly code: ZipErrorCode,
    message: string,
  ) {
    super(message)
    this.name = 'ZipError'
  }
}

/** Throws unless `name` is a name this writer takes. */
export function checkName(name: string): void {
  if (!NAME.test(name) || name.includes('..')) {
    throw new ZipError('unsafe-name', `unsafe entry name ${JSON.stringify(name)}`)
  }
  if (DEVICE.test(name)) throw new ZipError('reserved-name', `reserved entry name ${JSON.stringify(name)}`)
}

interface Entry {
  name: Uint8Array
  crc: number
  size: number
  offset: number
}

export class ZipWriter {
  private readonly parts: Uint8Array[] = []
  private readonly entries: Entry[] = []
  private readonly seen = new Set<string>()
  private size = 0

  /** Bytes written so far, so a caller can stop before the output outgrows its bound. */
  get length(): number {
    return this.size
  }

  add(name: string, data: Uint8Array): void {
    checkName(name)
    if (this.entries.length >= MAX_ENTRIES)
      throw new ZipError('too-many-entries', `more than ${MAX_ENTRIES} entries`)
    const folded = name.toLowerCase()
    if (this.seen.has(folded)) throw new ZipError('name-taken', `entry name ${JSON.stringify(name)} is taken`)
    if (this.size + data.length + 2 * name.length + 100 > MAX_BYTES) {
      throw new ZipError('too-large', 'the archive would pass the 4 GiB a ZIP without ZIP64 holds')
    }
    this.seen.add(folded)

    const encoded = new TextEncoder().encode(name)
    const crc = crc32(data)
    const header = new Uint8Array(30)
    const view = new DataView(header.buffer)
    view.setUint32(0, 0x04034b50, true)
    view.setUint16(4, 20, true) // version needed
    view.setUint16(6, 0, true) // flags
    view.setUint16(8, 0, true) // method: stored
    view.setUint16(10, DOS_TIME, true)
    view.setUint16(12, DOS_DATE, true)
    view.setUint32(14, crc, true)
    view.setUint32(18, data.length, true)
    view.setUint32(22, data.length, true)
    view.setUint16(26, encoded.length, true)
    view.setUint16(28, 0, true) // extra length

    this.entries.push({ name: encoded, crc, size: data.length, offset: this.size })
    for (const part of [header, encoded, data]) {
      this.parts.push(part)
      this.size += part.length
    }
  }

  finish(): Uint8Array {
    const start = this.size
    const central: Uint8Array[] = []
    for (const entry of this.entries) {
      const record = new Uint8Array(46 + entry.name.length)
      const view = new DataView(record.buffer)
      view.setUint32(0, 0x02014b50, true)
      view.setUint16(4, 20, true) // made by
      view.setUint16(6, 20, true) // version needed
      view.setUint16(8, 0, true)
      view.setUint16(10, 0, true)
      view.setUint16(12, DOS_TIME, true)
      view.setUint16(14, DOS_DATE, true)
      view.setUint32(16, entry.crc, true)
      view.setUint32(20, entry.size, true)
      view.setUint32(24, entry.size, true)
      view.setUint16(28, entry.name.length, true)
      // extra, comment, disk, internal and external attributes stay zero
      view.setUint32(42, entry.offset, true)
      record.set(entry.name, 46)
      central.push(record)
    }
    const directory = concat(central)

    const end = new Uint8Array(22)
    const view = new DataView(end.buffer)
    view.setUint32(0, 0x06054b50, true)
    view.setUint16(8, this.entries.length, true)
    view.setUint16(10, this.entries.length, true)
    view.setUint32(12, directory.length, true)
    view.setUint32(16, start, true)

    return concat([...this.parts, directory, end])
  }
}
