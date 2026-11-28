// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * Reading a CSV file the visitor chose. The file is untrusted, so every bound
 * in limits.ts is checked while reading and not after: the size before the
 * file is read at all, the length and the column count of a record while the
 * record is read, and the row count before any row is handed on.
 *
 * The format is RFC 4180 with the leniencies spreadsheets need: the delimiter
 * is a comma, a semicolon or a tab, taken from the first line, a line break is
 * CRLF, LF or CR, and a quote inside an unquoted field is plain text. The
 * first record is the header. A blank line is skipped, and a quoted field may
 * hold line breaks.
 */

import { MAX_COLUMNS, MAX_FILE_BYTES, MAX_ROW_LENGTH, MAX_ROWS } from './limits'

export type CsvErrorCode =
  | 'file-too-large'
  | 'binary'
  | 'not-utf8'
  | 'empty'
  | 'too-many-rows'
  | 'row-too-long'
  | 'too-many-columns'
  | 'unterminated-quote'

export interface CsvError {
  code: CsvErrorCode
  /** The line the problem starts on, where it has one. */
  line?: number
  /** The data rows the file holds, for `too-many-rows`. */
  rows?: number
  message: string
}

/** One data row and the line of the file it starts on, counted from 1. */
export interface CsvRow {
  line: number
  cells: string[]
}

export type CsvResult =
  | { ok: true; delimiter: Delimiter; header: string[]; rows: CsvRow[] }
  | { ok: false; error: CsvError }

export type Delimiter = ',' | ';' | '\t'
const DELIMITERS: readonly Delimiter[] = [',', ';', '\t']

class CsvFailure extends Error {
  constructor(readonly error: CsvError) {
    super(error.message)
  }
}

function fail(code: CsvErrorCode, message: string, extra: Partial<CsvError> = {}): never {
  throw new CsvFailure({ code, message, ...extra })
}

/**
 * Reads a chosen file. A file over the size bound is refused unread. A file
 * that is not valid UTF-8 is refused too: Excel saves "CSV" as Windows-1252,
 * and decoding that as UTF-8 would turn every umlaut into U+FFFD with no
 * warning.
 */
export async function readCsvFile(file: Blob): Promise<CsvResult> {
  if (file.size > MAX_FILE_BYTES) return tooLarge()
  let text: string
  try {
    text = new TextDecoder('utf-8', { fatal: true }).decode(await file.arrayBuffer())
  } catch (caught) {
    if (caught instanceof TypeError) {
      return {
        ok: false,
        error: { code: 'not-utf8', message: 'The file is not valid UTF-8 text.' },
      }
    }
    throw caught
  }
  return parseCsv(text)
}

function tooLarge(): CsvResult {
  return {
    ok: false,
    error: {
      code: 'file-too-large',
      message: `The file is larger than ${MAX_FILE_BYTES / 1024} KiB.`,
    },
  }
}

/** The delimiter that splits the first line into most cells, a comma on a tie. */
export function detectDelimiter(text: string): Delimiter {
  const counts: Record<Delimiter, number> = { ',': 0, ';': 0, '\t': 0 }
  let quoted = false
  const end = Math.min(text.length, MAX_ROW_LENGTH)
  for (let i = 0; i < end; i++) {
    const c = text[i]
    if (c === '"') quoted = !quoted
    else if (!quoted && (c === '\n' || c === '\r')) break
    else if (!quoted && (DELIMITERS as readonly string[]).includes(c)) counts[c as Delimiter]++
  }
  let best: Delimiter = ','
  for (const d of DELIMITERS) if (counts[d] > counts[best]) best = d
  return best
}

export function parseCsv(input: string): CsvResult {
  if (input.length > MAX_FILE_BYTES) return tooLarge()
  if (input.includes('\u0000')) {
    return {
      ok: false,
      error: { code: 'binary', message: 'The file is not text: it holds a NUL character.' },
    }
  }
  const text = input.charCodeAt(0) === 0xfeff ? input.slice(1) : input
  try {
    return read(text)
  } catch (caught) {
    if (caught instanceof CsvFailure) return { ok: false, error: caught.error }
    throw caught
  }
}

function read(text: string): CsvResult {
  const delimiter = detectDelimiter(text)
  const n = text.length

  // An object, because the closures below assign it and TypeScript does not
  // follow an assignment made inside a function.
  const found: { header: string[] | null } = { header: null }
  const rows: CsvRow[] = []
  // Counted past MAX_ROWS so the refusal can name how many rows there are, but
  // never stored past it.
  let dataRows = 0

  let cells: string[] = []
  let field = ''
  let atFieldStart = true
  let inQuotes = false
  let quoteLine = 1
  let line = 1
  let recordLine = 1
  let recordStart = 0

  function endField(): void {
    cells.push(field)
    field = ''
    atFieldStart = true
    if (cells.length > MAX_COLUMNS) {
      fail('too-many-columns', `Line ${recordLine} has more than ${MAX_COLUMNS} columns.`, {
        line: recordLine,
      })
    }
  }

  function endRecord(): void {
    endField()
    const blank = cells.length === 1 && cells[0].trim() === ''
    if (!blank) {
      if (found.header === null) found.header = cells
      else {
        dataRows++
        if (dataRows <= MAX_ROWS) rows.push({ line: recordLine, cells })
      }
    }
    cells = []
  }

  // A record may hold MAX_ROW_LENGTH characters, its line break not counted.
  function checkLength(end: number): void {
    if (end - recordStart > MAX_ROW_LENGTH) {
      fail(
        'row-too-long',
        `The row at line ${recordLine} is longer than ${MAX_ROW_LENGTH} characters.`,
        {
          line: recordLine,
        },
      )
    }
  }

  let i = 0
  while (i < n) {
    checkLength(i)
    const c = text[i]

    if (inQuotes) {
      if (c === '"') {
        if (text[i + 1] === '"') {
          field += '"'
          i += 2
        } else {
          inQuotes = false
          i++
        }
      } else if (c === '\r' || c === '\n') {
        // A line break inside a quoted field is data, written as one LF.
        if (c === '\r' && text[i + 1] === '\n') i++
        line++
        field += '\n'
        i++
      } else {
        field += c
        i++
      }
      continue
    }

    if (c === '"' && atFieldStart) {
      inQuotes = true
      quoteLine = line
      atFieldStart = false
      i++
    } else if (c === delimiter) {
      endField()
      i++
    } else if (c === '\r' || c === '\n') {
      if (c === '\r' && text[i + 1] === '\n') i++
      i++
      endRecord()
      line++
      recordLine = line
      recordStart = i
    } else {
      field += c
      atFieldStart = false
      i++
    }
  }

  if (inQuotes) {
    fail('unterminated-quote', `The quote opened at line ${quoteLine} is never closed.`, {
      line: quoteLine,
    })
  }
  // The last record has no line break after it, so the loop never saw its end.
  checkLength(n)
  if (cells.length > 0 || field !== '') endRecord()

  if (dataRows > MAX_ROWS) {
    fail(
      'too-many-rows',
      `The file has ${dataRows} rows and a batch takes at most ${MAX_ROWS}. ` +
        'Split the file, or use the API for larger batches.',
      { rows: dataRows },
    )
  }
  if (found.header === null || dataRows === 0) {
    fail('empty', 'The file has no data rows below its header.')
  }
  return { ok: true, delimiter, header: found.header, rows }
}
