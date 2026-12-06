// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { createGovueI18n } from '@ostendorf-cloud/govue'
import { render } from '@ostendorf-cloud/govue/server'
import { describe, expect, it } from 'vitest'

import { messages } from '../i18n/messages'
import { beginToken, endToken, fieldToken, operatorTokensKey } from '../operator'
import { fixtureOperator } from '../operatorFixture'
import ImprintPage from './ImprintPage.vue'
import PrivacyPage from './PrivacyPage.vue'

// What the prerender writes for operator.Fill of govue. The server fills these tokens when it
// starts, internal/webapp/operator_test.go runs the fill. A token must sit in text and a
// value must never reach the build output.

const locales = ['de', 'en'] as const

function prerender(page: typeof ImprintPage, locale: 'de' | 'en'): Promise<string> {
  return render(page, {
    setup: (app) => {
      app.use(createGovueI18n({ locale, messages }))
      app.provide(operatorTokensKey, true)
    },
  })
}

const pages = [
  ['imprint', ImprintPage],
  ['privacy', PrivacyPage],
] as const

describe.each(pages)('the prerendered %s page', (_name, page) => {
  it.each(locales)('names the operator by tokens and holds no value (%s)', async (locale) => {
    const html = await prerender(page, locale)

    for (const field of ['name', 'street', 'postalCode', 'city', 'email'] as const) {
      expect(html).toContain(fieldToken(field))
    }
    // The country is left out: the text of the page itself says "Germany".
    for (const [field, value] of Object.entries(fixtureOperator)) {
      if (field !== 'country') {
        expect(html).not.toContain(value)
      }
    }
  })

  it.each(locales)('keeps every token in text and never in an attribute (%s)', async (locale) => {
    const html = await prerender(page, locale)

    expect(html).not.toMatch(/="[^"]*__GOVUE_OPERATOR_/)
    expect(html).not.toMatch(/<[^>]*__GOVUE_OPERATOR_[^<]*>/)
  })

  it.each(locales)('closes every optional line it opens (%s)', async (locale) => {
    const html = await prerender(page, locale)

    const begins = [...html.matchAll(/__GOVUE_OPERATOR_BEGIN_([A-Z_]+)__/g)].map((m) => m[1])
    const ends = [...html.matchAll(/__GOVUE_OPERATOR_END_([A-Z_]+)__/g)].map((m) => m[1])
    expect(begins).toContain('PHONE')
    expect(ends).toEqual(begins)
  })
})

describe('the prerendered imprint', () => {
  it.each(locales)('wraps each optional part in its own line (%s)', async (locale) => {
    const html = await prerender(ImprintPage, locale)

    for (const field of [
      'representative',
      'register',
      'vatId',
      'contentResponsible',
      'phone',
      'country',
    ] as const) {
      expect(html).toContain(beginToken(field))
      expect(html).toContain(endToken(field))
    }
  })
})

describe('the prerendered privacy page', () => {
  it.each(locales)('wraps the data protection contact in its own line (%s)', async (locale) => {
    const html = await prerender(PrivacyPage, locale)

    expect(html).toContain(beginToken('dataProtection'))
    expect(html).toContain(endToken('dataProtection'))
  })
})
