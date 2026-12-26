// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { buildHead, robotsTxt, sitemapXml, structuredData } from '../shared/seo'
import { readSettings } from '../shared/settings'

const settings = readSettings({})
const input = { settings, locale: 'de-DE', title: 'Titel', description: 'Beschreibung' }

describe('buildHead', () => {
  it('names the canonical address of the locale', () => {
    expect(buildHead(input).link).toContainEqual({ rel: 'canonical', href: 'https://qarr.de/de-DE/' })
  })

  it('lists every language and a default as alternates', () => {
    expect(buildHead(input).link.filter((item) => item.rel === 'alternate')).toEqual([
      { rel: 'alternate', hreflang: 'de-DE', href: 'https://qarr.de/de-DE/' },
      { rel: 'alternate', hreflang: 'en-US', href: 'https://qarr.de/en-US/' },
      { rel: 'alternate', hreflang: 'x-default', href: 'https://qarr.de/de-DE/' },
    ])
  })

  it('sets the language, the title and the Open Graph tags', () => {
    const head = buildHead(input)
    expect(head.htmlAttrs).toEqual({ lang: 'de-DE' })
    expect(head.title).toBe('Titel')
    expect(head.meta).toContainEqual({ name: 'description', content: 'Beschreibung' })
    expect(head.meta).toContainEqual({ property: 'og:locale', content: 'de_DE' })
    expect(head.meta).toContainEqual({ property: 'og:locale:alternate', content: 'en_US' })
    expect(head.meta).toContainEqual({ property: 'og:url', content: 'https://qarr.de/de-DE/' })
  })

  it('adds the picture of the preview only when there is one', () => {
    expect(buildHead(input).meta.some((item) => 'property' in item && item.property === 'og:image')).toBe(
      false,
    )
    const withImage = buildHead({
      ...input,
      image: { url: 'https://qarr.de/a.png', width: 1200, height: 630, alt: 'Alt' },
    })
    expect(withImage.meta).toContainEqual({ property: 'og:image', content: 'https://qarr.de/a.png' })
    expect(withImage.meta).toContainEqual({ name: 'twitter:card', content: 'summary_large_image' })
  })
})

describe('buildHead of a legal page', () => {
  const head = buildHead({ ...input, path: 'imprint' })

  it('names the page in the canonical, the alternate and the Open Graph address', () => {
    expect(head.link).toEqual([
      { rel: 'canonical', href: 'https://qarr.de/de-DE/imprint/' },
      { rel: 'alternate', hreflang: 'de-DE', href: 'https://qarr.de/de-DE/imprint/' },
      { rel: 'alternate', hreflang: 'en-US', href: 'https://qarr.de/en-US/imprint/' },
      { rel: 'alternate', hreflang: 'x-default', href: 'https://qarr.de/de-DE/imprint/' },
    ])
    expect(head.meta).toContainEqual({ property: 'og:url', content: 'https://qarr.de/de-DE/imprint/' })
  })

  it('has no structured data', () => {
    expect(head.script).toEqual([])
  })
})

describe('structured data', () => {
  it('is one data block with the site and the web application, with absolute addresses', () => {
    const { script } = buildHead(input)
    expect(script).toHaveLength(1)
    expect(script[0]!.type).toBe('application/ld+json')
    const data = JSON.parse(script[0]!.innerHTML)
    expect(data['@context']).toBe('https://schema.org')
    const [site, app] = data['@graph']
    expect(site).toMatchObject({ '@type': 'WebSite', url: 'https://qarr.de/de-DE/', inLanguage: 'de-DE' })
    expect(app).toMatchObject({
      '@type': 'WebApplication',
      name: 'qarr',
      description: 'Beschreibung',
      url: 'https://qarr.de/de-DE/',
    })
  })

  it('has one identifier for each language', () => {
    const ids = (locale: string) =>
      (JSON.parse(structuredData({ ...input, locale }))['@graph'] as { '@id': string }[]).map(
        (item) => item['@id'],
      )
    const [german, english] = [ids('de-DE'), ids('en-US')]
    for (const [index, id] of german.entries()) expect(english[index]).not.toBe(id)
  })

  it('names no organization and no rating', () => {
    expect(structuredData(input)).not.toMatch(/Organization|aggregateRating|review/)
  })

  it('follows the base path of the site', () => {
    const below = readSettings({ QARR_SITE_URL: 'https://example.com/site' })
    expect(structuredData({ ...input, settings: below })).toContain('"url":"https://example.com/site/de-DE/"')
  })

  it('cannot end the script element', () => {
    const text = structuredData({ ...input, description: 'a </script><b>' })
    expect(text).not.toContain('<')
    expect(JSON.parse(text)['@graph'][1].description).toBe('a </script><b>')
  })
})

describe('robotsTxt and sitemapXml', () => {
  it('points robots.txt to the sitemap and disallows nothing', () => {
    expect(robotsTxt(settings)).toContain('Sitemap: https://qarr.de/sitemap.xml')
    expect(robotsTxt(settings)).not.toContain('Disallow')
  })

  it('lists each page once with the alternates', () => {
    const xml = sitemapXml(settings)
    expect(xml.split('<url>')).toHaveLength(7)
    expect(xml).toContain('<loc>https://qarr.de/de-DE/imprint/</loc>')
    expect(xml).toContain('<loc>https://qarr.de/en-US/privacy/</loc>')
    expect(xml).toContain('hreflang="x-default" href="https://qarr.de/de-DE/privacy/"')
    expect(xml).toContain('<loc>https://qarr.de/de-DE/</loc>')
    expect(xml).toContain('<loc>https://qarr.de/en-US/</loc>')
    expect(xml).toContain('hreflang="x-default" href="https://qarr.de/de-DE/"')
    expect(xml).not.toContain('/de/')
    expect(xml).not.toContain('/en/')
  })

  it('follows another address of the site', () => {
    expect(sitemapXml(readSettings({ QARR_SITE_URL: 'https://example.com' }))).toContain(
      '<loc>https://example.com/en-US/</loc>',
    )
  })
})
