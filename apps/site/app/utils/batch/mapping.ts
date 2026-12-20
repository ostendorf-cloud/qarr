// SPDX-License-Identifier: Apache-2.0

/**
 * Turning the rows of a CSV file into the strings the codes carry. The
 * columns map to the fields of the page's own configuration: for free text
 * one column holds the text, for a guided kind each field of its form takes a
 * column or keeps what the form holds. A row that cannot become a string is a
 * problem with its line, and the other rows go on.
 */

import { SPECS, serialize, type Errors, type Fields, type Kind } from '../qr/guided'
import type { CsvRow } from './csv'

export interface Mapping {
  /** The column that holds the text, for the free text kind. */
  text: number
  /**
   * The column of each field of a guided kind, by field key. A field with no
   * column, or a null one, keeps the value of the form on the page.
   */
  fields: Record<string, number | null>
  /** The column of the label printed under a code and named in its file, if any. */
  label: number | null
}

/** One code to draw: the string it carries and the label that goes with it. */
export interface Item {
  /** The line of the CSV file the row starts on. */
  line: number
  content: string
  label: string
}

/**
 * A row that did not become a string, with its line. `problem` is an English
 * note for logs and tests and is never shown. A page shows `code`, and for
 * `fields` the error of each field, in its own language.
 */
export type Problem =
  | { line: number; code: 'empty-text'; problem: string }
  | { line: number; code: 'fields'; problem: string; errors: Errors }

export interface Prepared {
  items: Item[]
  problems: Problem[]
}

function normalize(name: string): string {
  return name.toLowerCase().replace(/[^a-z0-9]/g, '')
}

const TEXT_NAMES = ['text', 'content', 'payload', 'url', 'link', 'code', 'inhalt']
const LABEL_NAMES = ['label', 'caption', 'beschriftung']

/**
 * A first guess at the mapping from the header: a column named like a field
 * takes that field. Free text takes a column with a name that says so, or the
 * first one.
 */
export function autoMapping(kind: Kind, header: readonly string[]): Mapping {
  const names = header.map(normalize)
  const used = new Set<number>()
  const fields: Record<string, number | null> = {}

  let text = 0
  if (kind === 'text') {
    const found = names.findIndex((name) => TEXT_NAMES.includes(name))
    text = found >= 0 ? found : 0
    used.add(text)
  } else {
    for (const spec of SPECS[kind]) {
      const at = names.indexOf(normalize(spec.key))
      fields[spec.key] = at >= 0 && !used.has(at) ? at : null
      if (fields[spec.key] !== null) used.add(at)
    }
  }

  const label = names.findIndex((name, i) => LABEL_NAMES.includes(name) && !used.has(i))
  return { text, fields, label: label >= 0 ? label : null }
}

const TRUE_WORDS = ['true', 'yes', 'y', '1', 'x', 'ja', 'j', 'wahr']

const ERROR_TEXT: Record<Errors[string]['code'], string> = {
  required: 'is required',
  nameRequired: 'needs a first or last name',
  control: 'holds a control character',
  tooLong: 'is too long',
  tooLongBytes: 'is too long',
  tooShort: 'is too short',
  format: 'has the wrong format',
  ibanChecksum: 'is not a valid IBAN',
  amountRange: 'is out of range',
  endBeforeStart: 'ends before it starts',
  payloadTooBig: 'is too big for one code',
}

/** The problems of a form as an English note for logs and tests, one field after the other. */
export function describeErrors(errors: Errors): string {
  return Object.entries(errors)
    .map(([key, error]) => {
      const limit =
        error.max !== undefined
          ? ` (at most ${error.max})`
          : error.min !== undefined
            ? ` (at least ${error.min})`
            : ''
      return `${key} ${ERROR_TEXT[error.code]}${limit}`
    })
    .join(', ')
}

/**
 * The strings of all rows. `base` is the page's own configuration: what a
 * field with no column takes. `now` is read once for the whole batch, so the
 * time stamp of an appointment is the same in every code.
 */
export function prepare(
  kind: Kind,
  rows: readonly CsvRow[],
  mapping: Mapping,
  base: { fields: Fields },
  now: Date = new Date(),
): Prepared {
  const items: Item[] = []
  const problems: Problem[] = []

  for (const row of rows) {
    const cell = (column: number | null | undefined): string =>
      column === null || column === undefined ? '' : (row.cells[column] ?? '').trim()
    const label = cell(mapping.label)

    if (kind === 'text') {
      // The text is taken as written, apart from the space around it.
      const content = cell(mapping.text)
      if (content === '') {
        problems.push({ line: row.line, code: 'empty-text', problem: 'the text is empty' })
      } else items.push({ line: row.line, content, label })
      continue
    }

    const fields: Fields = {}
    for (const spec of SPECS[kind]) {
      const column = mapping.fields[spec.key]
      if (column === null || column === undefined) {
        fields[spec.key] = base.fields[spec.key] ?? ''
      } else if (spec.control === 'check') {
        fields[spec.key] = TRUE_WORDS.includes(cell(column).toLowerCase()) ? 'true' : ''
      } else {
        fields[spec.key] = cell(column)
      }
    }
    const outcome = serialize(kind, fields, now)
    if (outcome.ok) items.push({ line: row.line, content: outcome.payload, label })
    else {
      problems.push({
        line: row.line,
        code: 'fields',
        problem: describeErrors(outcome.errors),
        errors: outcome.errors,
      })
    }
  }
  return { items, problems }
}
