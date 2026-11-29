// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * The browser's half of the agreement between the two guided encoders, see
 * docs/adr/0001. internal/qr/guided builds the same text from the same fields
 * and reads the same file. Each case holds its input and what this module
 * answers: the text, or the error of each field. A payload from the API and
 * from the page for equal input must be equal to the byte, so Go checks its
 * answer against exactly these expectations.
 *
 * After a deliberate change of an encoder, QARR_UPDATE_FIXTURES=1 rewrites
 * the expectations, and the diff is reviewed like code. The inputs are
 * written by hand and never rewritten.
 */

import { readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

import { describe, expect, it } from 'vitest'

import { serialize, type Errors, type Fields, type GuidedKind } from '.'

interface Case {
  name: string
  kind: GuidedKind
  fields: Fields
  payload?: string
  errors?: Errors
}

interface Vectors {
  now: string
  cases: Case[]
}

// Vitest runs from web/. The jsdom environment gives import.meta.url no file
// scheme, so the directory is found from the working directory instead.
const file = join(process.cwd(), '..', 'internal', 'qr', 'guided', 'testdata', 'vectors.json')

const vectors = JSON.parse(readFileSync(file, 'utf8')) as Vectors
const now = new Date(vectors.now)

function answer(c: Case): Pick<Case, 'payload' | 'errors'> {
  const outcome = serialize(c.kind, c.fields, now)
  return outcome.ok ? { payload: outcome.payload } : { errors: outcome.errors }
}

describe('guided agreement with internal/qr/guided', () => {
  if (process.env.QARR_UPDATE_FIXTURES === '1') {
    it('rewrites the expectations', () => {
      const lines = vectors.cases.map((c) =>
        JSON.stringify({ name: c.name, kind: c.kind, fields: c.fields, ...answer(c) }),
      )
      const text = `{\n  "now": ${JSON.stringify(vectors.now)},\n  "cases": [\n    ${lines.join(',\n    ')}\n  ]\n}\n`
      writeFileSync(file, text)
    })
    return
  }

  it('has a case for every kind', () => {
    expect(new Set(vectors.cases.map((c) => c.kind))).toEqual(
      new Set(['wifi', 'vcard', 'event', 'tel', 'sepa']),
    )
  })

  it.each(vectors.cases.map((c) => [c.name, c] as const))('%s', (_name, c) => {
    expect(answer(c)).toEqual({ payload: c.payload, errors: c.errors })
  })
})
