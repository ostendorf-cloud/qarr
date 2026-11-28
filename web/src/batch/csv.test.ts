// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'

import { detectDelimiter, parseCsv, readCsvFile, type CsvResult } from './csv'
import { MAX_COLUMNS, MAX_FILE_BYTES, MAX_ROW_LENGTH, MAX_ROWS } from './limits'

function rowsOf(result: CsvResult) {
  if (!result.ok) throw new Error(`expected a parsed file, got ${result.error.code}`)
  return result.rows
}

function errorOf(result: CsvResult) {
  if (result.ok) throw new Error('expected a refusal')
  return result.error
}

/** A file of `count` data rows under one header, like an inventory export. */
function inventory(count: number): string {
  const lines = ['ssid,password,label']
  for (let i = 1; i <= count; i++) lines.push(`Lager-${i},geheim-${1000 + i},Regal ${i}`)
  return lines.join('\n') + '\n'
}

describe('parseCsv', () => {
  it('reads a header and rows with the line each row starts on', () => {
    const result = parseCsv('ssid,password\nBuero,abcdefgh\nLager,12345678\n')
    expect(result.ok && result.header).toEqual(['ssid', 'password'])
    expect(rowsOf(result)).toEqual([
      { line: 2, cells: ['Buero', 'abcdefgh'] },
      { line: 3, cells: ['Lager', '12345678'] },
    ])
  })

  it('reads a quoted field with a delimiter, a doubled quote and a line break', () => {
    const result = parseCsv('a,b\n"x, y","say ""hi""\nthere"\nnext,row\n')
    expect(rowsOf(result)).toEqual([
      { line: 2, cells: ['x, y', 'say "hi"\nthere'] },
      // The break inside the quotes is a line of the file.
      { line: 4, cells: ['next', 'row'] },
    ])
  })

  it.each([
    ['CRLF', '\r\n'],
    ['LF', '\n'],
    ['CR', '\r'],
  ])('splits records at %s', (_name, eol) => {
    const result = parseCsv(`a,b${eol}1,2${eol}3,4${eol}`)
    expect(rowsOf(result).map((r) => r.cells)).toEqual([
      ['1', '2'],
      ['3', '4'],
    ])
    expect(rowsOf(result).map((r) => r.line)).toEqual([2, 3])
  })

  it('reads the last row without a final line break', () => {
    expect(rowsOf(parseCsv('a\n1\n2')).map((r) => r.cells)).toEqual([['1'], ['2']])
  })

  it('skips blank lines and keeps the line numbers of the rows after them', () => {
    const result = parseCsv('a,b\n\n1,2\n  \n3,4\n')
    expect(rowsOf(result)).toEqual([
      { line: 3, cells: ['1', '2'] },
      { line: 5, cells: ['3', '4'] },
    ])
  })

  it('drops a byte order mark so the first header is its own name', () => {
    const result = parseCsv('﻿ssid,password\nBuero,abcdefgh\n')
    expect(result.ok && result.header[0]).toBe('ssid')
  })

  it('keeps a quote inside an unquoted field as text', () => {
    expect(rowsOf(parseCsv('a\n5" pipe\n'))[0].cells).toEqual(['5" pipe'])
  })

  it('reads an empty quoted field and an empty trailing field', () => {
    expect(rowsOf(parseCsv('a,b,c\n"",x,\n'))[0].cells).toEqual(['', 'x', ''])
  })

  it('keeps non-ASCII text whole', () => {
    expect(rowsOf(parseCsv('name\n"Grüße aus Köln, 東京"\n'))[0].cells).toEqual([
      'Grüße aus Köln, 東京',
    ])
  })
})

describe('detectDelimiter', () => {
  it.each([
    ['a,b,c\n1,2,3', ','],
    ['a;b;c\n1;2;3', ';'],
    ['a\tb\tc\n1\t2\t3', '\t'],
    ['a\n1', ','],
    // A German spreadsheet: decimal commas in the data, semicolons in the header.
    ['name;preis\nTisch;12,50', ';'],
    // A delimiter inside a quoted header does not count.
    ['"a;b;c",d\n1,2', ','],
  ])('reads %j as delimited by %j', (text, expected) => {
    expect(detectDelimiter(text)).toBe(expected)
  })

  it('splits the rows of a semicolon file', () => {
    const result = parseCsv('name;preis\nTisch;12,50\n')
    expect(rowsOf(result)[0].cells).toEqual(['Tisch', '12,50'])
  })
})

describe('the bounds on untrusted input', () => {
  it('takes exactly the largest number of rows', () => {
    const result = parseCsv(inventory(MAX_ROWS))
    expect(rowsOf(result)).toHaveLength(MAX_ROWS)
  })

  it('refuses one row more and names how many rows the file holds', () => {
    const error = errorOf(parseCsv(inventory(MAX_ROWS + 1)))
    expect(error.code).toBe('too-many-rows')
    expect(error.rows).toBe(MAX_ROWS + 1)
    expect(error.message).toContain(String(MAX_ROWS + 1))
  })

  it('counts every row of a file far past the bound', () => {
    const error = errorOf(parseCsv(inventory(5000)))
    expect(error.code).toBe('too-many-rows')
    expect(error.rows).toBe(5000)
  })

  it('does not count blank lines as rows', () => {
    const text = inventory(MAX_ROWS) + '\n\n\n'
    expect(rowsOf(parseCsv(text))).toHaveLength(MAX_ROWS)
  })

  it('takes a row of exactly the largest length', () => {
    // The line break does not count towards the length.
    const cell = 'x'.repeat(MAX_ROW_LENGTH)
    expect(rowsOf(parseCsv(`a\n${cell}\n`))[0].cells[0]).toHaveLength(MAX_ROW_LENGTH)
  })

  it('takes a last row of exactly the largest length with no line break after it', () => {
    const cell = 'x'.repeat(MAX_ROW_LENGTH)
    expect(rowsOf(parseCsv(`a\n${cell}`))[0].cells[0]).toHaveLength(MAX_ROW_LENGTH)
  })

  it('refuses a last row one character longer with no line break, as with one', () => {
    const cell = 'x'.repeat(MAX_ROW_LENGTH + 1)
    const withBreak = errorOf(parseCsv(`a\nb\n${cell}\n`))
    const without = errorOf(parseCsv(`a\nb\n${cell}`))
    expect(without.code).toBe('row-too-long')
    expect(without.line).toBe(3)
    expect(without).toEqual(withBreak)
  })

  it('refuses a row one character longer, with its line', () => {
    const cell = 'x'.repeat(MAX_ROW_LENGTH + 1)
    const error = errorOf(parseCsv(`a\nb\n${cell}\n`))
    expect(error.code).toBe('row-too-long')
    expect(error.line).toBe(3)
  })

  it('refuses a quote that is never closed instead of reading the file into one cell', () => {
    const error = errorOf(parseCsv('a\n"opened\nand\nnever closed\n'))
    expect(error.code).toBe('unterminated-quote')
    expect(error.line).toBe(2)
  })

  it('stops an unclosed quote at the row bound when the file is large', () => {
    const error = errorOf(parseCsv(`a\n"${'y'.repeat(MAX_FILE_BYTES - 10)}`))
    expect(error.code).toBe('row-too-long')
    expect(error.line).toBe(2)
  })

  it('takes the largest number of columns', () => {
    const header = Array.from({ length: MAX_COLUMNS }, (_, i) => `c${i}`).join(',')
    expect(parseCsv(`${header}\n1\n`).ok).toBe(true)
  })

  it('refuses one column more, with its line', () => {
    const header = Array.from({ length: MAX_COLUMNS + 1 }, (_, i) => `c${i}`).join(',')
    const error = errorOf(parseCsv(`${header}\n1\n`))
    expect(error.code).toBe('too-many-columns')
    expect(error.line).toBe(1)
  })

  it('refuses a text longer than the file bound', () => {
    const error = errorOf(parseCsv('a\n' + 'x'.repeat(MAX_FILE_BYTES)))
    expect(error.code).toBe('file-too-large')
  })

  it('refuses text with a NUL character as not being text', () => {
    expect(errorOf(parseCsv('a\n1\u00002\n')).code).toBe('binary')
  })

  it.each([
    ['nothing', ''],
    ['only blank lines', '\n\n  \n'],
    ['a header and no rows', 'a,b\n'],
  ])('refuses %s', (_name, text) => {
    expect(errorOf(parseCsv(text)).code).toBe('empty')
  })
})

describe('readCsvFile', () => {
  it('reads a small file', async () => {
    const result = await readCsvFile(new Blob(['a\n1\n'], { type: 'text/csv' }))
    expect(rowsOf(result)).toHaveLength(1)
  })

  it('reads UTF-8 text with umlauts and a byte order mark intact', async () => {
    const bytes = new TextEncoder().encode('﻿Name;Straße\nMüller;Größe\n')
    const result = await readCsvFile(new Blob([bytes]))
    expect(result.ok && result.header).toEqual(['Name', 'Straße'])
    expect(rowsOf(result)[0].cells).toEqual(['Müller', 'Größe'])
  })

  it('refuses a Windows-1252 file, as Excel saves a plain CSV', async () => {
    // "Name;Straße\nMüller;Größe\n" with each umlaut and the sharp s as one
    // byte: 0xFC, 0xDF and 0xF6. None of them is valid UTF-8 on its own.
    const bytes = Uint8Array.from([...'Name;Straße\nMüller;Größe\n'].map((c) => c.charCodeAt(0)))
    expect([...bytes]).toContain(0xfc)
    const result = await readCsvFile(new Blob([bytes], { type: 'text/csv' }))
    expect(errorOf(result).code).toBe('not-utf8')
  })

  it('refuses a file over the size bound without reading it', async () => {
    let read = false
    const huge = {
      size: MAX_FILE_BYTES + 1,
      arrayBuffer: () => {
        read = true
        return Promise.resolve(new ArrayBuffer(0))
      },
    } as unknown as Blob
    const result = await readCsvFile(huge)
    expect(errorOf(result).code).toBe('file-too-large')
    expect(read).toBe(false)
  })

  it('takes a file of exactly the size bound and refuses one byte more', async () => {
    const head = 'a\n1\n'
    const exact = head + '\n'.repeat(MAX_FILE_BYTES - head.length)
    const ok = await readCsvFile(new Blob([exact]))
    expect(ok).toMatchObject({ ok: true })
    const over = await readCsvFile(new Blob([exact + '\n']))
    expect(errorOf(over).code).toBe('file-too-large')
  })

  it('refuses a single row over the row bound even in a file within the size bound', async () => {
    const result = await readCsvFile(new Blob(['a\n' + '1'.repeat(MAX_FILE_BYTES - 2)]))
    expect(errorOf(result).code).toBe('row-too-long')
  })
})
