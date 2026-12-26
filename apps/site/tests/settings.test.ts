// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { normalizeUrl, pageUrl, readSettings, variables } from '../shared/settings'

describe('readSettings', () => {
  it('has the public addresses as defaults', () => {
    expect(readSettings({})).toEqual({
      siteUrl: 'https://qarr.de',
      repositoryUrl: 'https://github.com/ostendorf-cloud/qarr',
      imprintUrl: '',
      privacyUrl: '',
      docsUrl: 'https://docs.qarr.de',
      basePath: '',
    })
  })

  it('takes every address from its variable and drops a trailing slash', () => {
    const settings = readSettings({
      [variables.siteUrl]: 'https://example.com/',
      [variables.imprintUrl]: 'https://legal.example.com/imprint///',
      [variables.privacyUrl]: 'https://legal.example.com/privacy',
      [variables.docsUrl]: 'https://docs.example.com/',
    })
    expect(settings).toMatchObject({
      siteUrl: 'https://example.com',
      imprintUrl: 'https://legal.example.com/imprint',
      privacyUrl: 'https://legal.example.com/privacy',
      docsUrl: 'https://docs.example.com',
    })
  })

  it('treats an empty variable as unset', () => {
    expect(readSettings({ [variables.siteUrl]: '  ' }).siteUrl).toBe('https://qarr.de')
    expect(readSettings({ [variables.imprintUrl]: '  ' }).imprintUrl).toBe('')
  })

  it('takes the public documentation when the variable is not set, and no link when it is set and empty', () => {
    expect(readSettings({}).docsUrl).toBe('https://docs.qarr.de')
    expect(readSettings({ [variables.docsUrl]: '' }).docsUrl).toBe('')
    expect(readSettings({ [variables.docsUrl]: '  ' }).docsUrl).toBe('')
  })

  it('refuses a value that is no http address and names the variable', () => {
    expect(() => readSettings({ [variables.siteUrl]: 'qarr.example.com' })).toThrow(/QARR_SITE_URL/)
    expect(() => readSettings({ [variables.imprintUrl]: 'ftp://example.com' })).toThrow(/http/)
    expect(() => readSettings({ [variables.docsUrl]: 'docs.example.com' })).toThrow(/QARR_DOCS_URL/)
  })
})

describe('normalizeUrl', () => {
  it('refuses a query and a fragment', () => {
    expect(() => normalizeUrl('X', 'https://example.com/?a=1')).toThrow(/query/)
    expect(() => normalizeUrl('X', 'https://example.com/#a')).toThrow(/fragment/)
  })
})

describe('pageUrl', () => {
  it('puts the locale into the address of the page', () => {
    expect(pageUrl(readSettings({}), 'de-DE')).toBe('https://qarr.de/de-DE/')
  })

  it('ends the address of a page below the locale with a slash', () => {
    expect(pageUrl(readSettings({}), 'en-US', 'imprint')).toBe('https://qarr.de/en-US/imprint/')
  })
})
