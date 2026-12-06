// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { afterEach, describe, expect, it } from 'vitest'

import {
  beginToken,
  endToken,
  fieldToken,
  META_NAME,
  phoneHref,
  readOperator,
  tokenOperator,
} from './operator'
import { clearOperatorMeta, fixtureOperator, setOperatorMeta } from './operatorFixture'

const complete = {
  name: fixtureOperator.name,
  street: fixtureOperator.street,
  postalCode: fixtureOperator.postalCode,
  city: fixtureOperator.city,
  email: fixtureOperator.email,
}

afterEach(clearOperatorMeta)

describe('tokens', () => {
  it('names the fields the way operator.Fill does', () => {
    expect(fieldToken('name')).toBe('__GOVUE_OPERATOR_NAME__')
    expect(fieldToken('postalCode')).toBe('__GOVUE_OPERATOR_POSTAL_CODE__')
    expect(fieldToken('vatId')).toBe('__GOVUE_OPERATOR_VAT_ID__')
    expect(beginToken('dataProtection')).toBe('__GOVUE_OPERATOR_BEGIN_DATA_PROTECTION__')
    expect(endToken('contentResponsible')).toBe('__GOVUE_OPERATOR_END_CONTENT_RESPONSIBLE__')
  })

  it('holds a token for every field and no value', () => {
    const tokens = tokenOperator()

    expect(Object.keys(tokens)).toHaveLength(12)
    for (const value of Object.values(tokens)) {
      expect(value).toMatch(/^__GOVUE_OPERATOR_[A-Z_]+__$/)
    }
  })
})

describe('phoneHref', () => {
  it('keeps the plus sign and the digits', () => {
    expect(phoneHref('+49 30 1234567')).toBe('tel:+49301234567')
    expect(phoneHref('(030) 123-4567')).toBe('tel:0301234567')
  })
})

describe('readOperator', () => {
  it('returns undefined when the page has no operator tag', () => {
    expect(readOperator()).toBeUndefined()
  })

  it('returns undefined for the unsubstituted placeholder', () => {
    setOperatorMeta('__QARR_OPERATOR__')

    expect(readOperator()).toBeUndefined()
  })

  it('returns undefined for an empty attribute', () => {
    setOperatorMeta('')

    expect(readOperator()).toBeUndefined()
  })

  it.each([
    ['a JSON array', '[]'],
    ['a JSON string', '"Erika Mustermann"'],
    ['JSON null', 'null'],
  ])('returns undefined for %s', (_name, content) => {
    setOperatorMeta(content)

    expect(readOperator()).toBeUndefined()
  })

  it.each(['name', 'street', 'postalCode', 'city', 'email'])(
    'returns undefined when the required field %s is missing',
    (field) => {
      const without: Record<string, string> = { ...complete }
      delete without[field]
      setOperatorMeta(JSON.stringify(without))

      expect(readOperator()).toBeUndefined()
    },
  )

  it('returns undefined when a required field is blank', () => {
    setOperatorMeta(JSON.stringify({ ...complete, city: '   ' }))

    expect(readOperator()).toBeUndefined()
  })

  it('returns undefined when a required field is not a string', () => {
    setOperatorMeta(JSON.stringify({ ...complete, postalCode: 10115 }))

    expect(readOperator()).toBeUndefined()
  })

  it('returns the required fields alone when nothing else is set', () => {
    setOperatorMeta(JSON.stringify(complete))

    expect(readOperator()).toEqual(complete)
  })

  it('returns every field the server can write', () => {
    setOperatorMeta(JSON.stringify(fixtureOperator))

    expect(readOperator()).toEqual(fixtureOperator)
  })

  it('keeps the optional fields that are set and drops the ones that are not', () => {
    setOperatorMeta(
      JSON.stringify({
        ...complete,
        phone: '+49 30 1234567',
        vatId: '',
        register: 42,
        dataProtection: 'datenschutz@example.test',
      }),
    )

    expect(readOperator()).toEqual({
      ...complete,
      phone: '+49 30 1234567',
      dataProtection: 'datenschutz@example.test',
    })
  })

  it('ignores a field the contract does not name', () => {
    setOperatorMeta(JSON.stringify({ ...complete, admin: 'yes' }))

    expect(readOperator()).toEqual(complete)
  })

  it('reads a document that is passed in', () => {
    const doc = document.implementation.createHTMLDocument('x')
    const meta = doc.createElement('meta')
    meta.setAttribute('name', META_NAME)
    meta.setAttribute('content', JSON.stringify(complete))
    doc.head.appendChild(meta)

    expect(readOperator(doc)).toEqual(complete)
    expect(readOperator()).toBeUndefined()
  })

  it('reads the attribute back the way the server escapes it', () => {
    // govue's AttributeValue writes the JSON through html.EscapeString. The
    // browser unescapes the attribute before getAttribute returns it, so the
    // JSON the server had is what readOperator parses. A markup character in
    // a value stays text and never becomes an element.
    const host = document.createElement('div')
    host.innerHTML =
      `<meta name="${META_NAME}" content="{&#34;name&#34;:&#34;&lt;b&gt;Erika&lt;/b&gt; &amp; Sohn&#34;,` +
      '&#34;street&#34;:&#34;Musterstrasse 12&#34;,&#34;postalCode&#34;:&#34;10115&#34;,' +
      '&#34;city&#34;:&#34;Berlin&#34;,&#34;email&#34;:&#34;operator@example.test&#34;}">'
    document.head.appendChild(host.firstElementChild as Element)

    expect(readOperator()?.name).toBe('<b>Erika</b> & Sohn')
  })
})
