// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'

import { emptyFields } from '~/utils/qr/guided'
import { parseCsv } from '~/utils/batch/csv'
import { autoMapping, prepare } from '~/utils/batch/mapping'

const NOW = new Date('2026-11-28T10:00:00Z')

function rowsOf(text: string) {
  const result = parseCsv(text)
  if (!result.ok) throw new Error(result.error.message)
  return result
}

describe('autoMapping', () => {
  it('takes the column named like a field and the label column', () => {
    const mapping = autoMapping('wifi', ['Label', 'SSID', 'Password', 'extra'])
    expect(mapping.fields.ssid).toBe(1)
    expect(mapping.fields.password).toBe(2)
    expect(mapping.fields.security).toBeNull()
    expect(mapping.label).toBe(0)
  })

  it('maps free text to a column named text, else to the first column', () => {
    expect(autoMapping('text', ['id', 'Text']).text).toBe(1)
    expect(autoMapping('text', ['id', 'other']).text).toBe(0)
  })

  it('does not take one column twice', () => {
    const mapping = autoMapping('text', ['label', 'x'])
    expect(mapping.text).toBe(0)
    expect(mapping.label).toBeNull()
  })
})

describe('prepare', () => {
  it('turns every row of free text into an item with its line and label', () => {
    const csv = rowsOf('label,text\nDoor,https://example.org/a\nGate,https://example.org/b\n')
    const mapping = autoMapping('text', csv.header)
    const out = prepare('text', csv.rows, mapping, { fields: {} }, NOW)
    expect(out.problems).toEqual([])
    expect(out.items).toEqual([
      { line: 2, content: 'https://example.org/a', label: 'Door' },
      { line: 3, content: 'https://example.org/b', label: 'Gate' },
    ])
  })

  it('reports an empty text with its line and keeps the other rows', () => {
    const csv = rowsOf('text,label\nfirst,a\n ,b\nthird,c\n')
    const out = prepare('text', csv.rows, autoMapping('text', csv.header), { fields: {} }, NOW)
    expect(out.items.map((item) => item.line)).toEqual([2, 4])
    expect(out.problems).toEqual([{ line: 3, code: 'empty-text', problem: 'the text is empty' }])
  })

  it('builds a WiFi string per row and names the field that failed', () => {
    const csv = rowsOf('ssid,password\nGuest,correct horse\n,missing name\n')
    const out = prepare(
      'wifi',
      csv.rows,
      autoMapping('wifi', csv.header),
      { fields: { ...emptyFields().wifi, security: 'WPA' } },
      NOW,
    )
    expect(out.items).toHaveLength(1)
    expect(out.items[0]?.content).toBe('WIFI:T:WPA;S:Guest;P:correct horse;;')
    expect(out.problems).toHaveLength(1)
    expect(out.problems[0]?.line).toBe(3)
    expect(out.problems[0]?.problem).toContain('ssid')
    expect(out.problems[0]).toMatchObject({ code: 'fields', errors: { ssid: { code: 'required' } } })
  })

  it('keeps the value of the form for a field with no column', () => {
    const csv = rowsOf('ssid\nGuest\n')
    const out = prepare(
      'wifi',
      csv.rows,
      autoMapping('wifi', csv.header),
      { fields: { ...emptyFields().wifi, security: 'nopass' } },
      NOW,
    )
    expect(out.items[0]?.content).toContain('T:nopass')
  })

  it('reads a check box from a word', () => {
    const csv = rowsOf('ssid,hidden\nA,yes\nB,no\n')
    const out = prepare(
      'wifi',
      csv.rows,
      autoMapping('wifi', csv.header),
      { fields: { ...emptyFields().wifi, security: 'nopass' } },
      NOW,
    )
    expect(out.items[0]?.content).toContain('H:true')
    expect(out.items[1]?.content).not.toContain('H:true')
  })

  it('uses one time for every row of an appointment', () => {
    const csv = rowsOf('title,start\nA,2026-12-01T10:00\nB,2026-12-02T10:00\n')
    const out = prepare('event', csv.rows, autoMapping('event', csv.header), { fields: {} }, NOW)
    expect(out.problems).toEqual([])
    const stamps = out.items.map((item) => /DTSTAMP:(\S+)/.exec(item.content)?.[1])
    expect(stamps[0]).toBeDefined()
    expect(stamps[0]).toBe(stamps[1])
  })

  it('treats a missing cell as empty', () => {
    const csv = rowsOf('a,b\n1\n')
    const out = prepare('text', csv.rows, { text: 1, fields: {}, label: null }, { fields: {} }, NOW)
    expect(out.problems).toEqual([{ line: 2, code: 'empty-text', problem: 'the text is empty' }])
  })
})
