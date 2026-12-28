// SPDX-License-Identifier: Apache-2.0

import { mountSuspended } from '@nuxt/test-utils/runtime'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import SiteFooter from '~/components/SiteFooter.vue'

// The settings of the build, as the page reads them. A test changes them and the next one gets them back.
let settings: Record<string, unknown>
let original: Record<string, unknown>

beforeEach(() => {
  settings = useRuntimeConfig().public as Record<string, unknown>
  original = { ...settings }
})
afterEach(() => {
  Object.assign(settings, original)
  process.env.APP_VERSION = 'dev'
})

async function footerLinks(): Promise<string[]> {
  const wrapper = await mountSuspended(SiteFooter)
  return wrapper.findAll('a').map((link) => link.attributes('href') ?? '')
}

describe('SiteFooter', () => {
  it('links the documentation next to the repository when its address is set', async () => {
    settings.docsUrl = 'https://docs.example.test'
    const wrapper = await mountSuspended(SiteFooter)
    const link = wrapper.find('a[href="https://docs.example.test"]')
    expect(link.exists()).toBe(true)
    expect(link.text()).toBe('Dokumentation')
    expect(link.element.closest('li')?.getAttribute('data-ss-any')).toBe('https://docs.example.test')
    expect(await footerLinks()).toContain(settings.repositoryUrl)
  })

  it('has no link to the documentation when its address is empty', async () => {
    settings.docsUrl = ''
    const links = await footerLinks()
    expect(links).toEqual([settings.repositoryUrl])
  })

  it('shows the imprint and the privacy policy only when they are set', async () => {
    settings.imprintUrl = 'https://legal.example.test/imprint'
    settings.privacyUrl = ''
    const links = await footerLinks()
    expect(links).toContain('https://legal.example.test/imprint')
    expect(links.some((link) => link.includes('privacy'))).toBe(false)
  })

  it('shows dev without a link in a build without a version, also without legal pages', async () => {
    settings.imprintUrl = ''
    settings.privacyUrl = ''
    const wrapper = await mountSuspended(SiteFooter)
    const legal = wrapper.find('nav[aria-label="Rechtliches"]')
    expect(legal.text()).toContain('dev')
    expect(legal.text()).toContain('Entwicklungsversion')
    expect(legal.find('a').exists()).toBe(false)
  })

  it('links the notes of a release', async () => {
    process.env.APP_VERSION = '1.2.3'
    const wrapper = await mountSuspended(SiteFooter)
    const link = wrapper.find('a[href="https://github.com/ostendorf-cloud/qarr/releases/tag/v1.2.3"]')
    expect(link.text()).toContain('v1.2.3')
    expect(link.text()).toContain('Versionshinweise für Version 1.2.3')
  })
})
