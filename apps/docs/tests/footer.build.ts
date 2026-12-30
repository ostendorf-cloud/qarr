// SPDX-License-Identifier: Apache-2.0

import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'

const html = (path: string) =>
  readFileSync(new URL(`../.output/public/${path}index.html`, import.meta.url), 'utf8')
const version = process.env.VERSION?.trim()

for (const prefix of ['', 'de-DE/']) {
  test(`the ${prefix || 'en-US'} guide redirects keep the installation base path`, () => {
    const target = `/__ss_base__/${prefix}getting-started/make-your-first-code`
    assert.ok(html(`${prefix}getting-started/what-is-qarr/`).includes(`url=${target}"`))
    const section = html(`${prefix}getting-started/`)
    assert.ok(section.includes(`url=${target}"`))
    assert.ok(section.includes(`location.replace("${target}"`))
  })

  test(`the ${prefix || 'en-US'} home redirect leads to a guide with the product version`, () => {
    const guide = `${prefix}getting-started/make-your-first-code`
    assert.ok(html(prefix).includes(`url=/__ss_base__/${guide}"`))
    const footers = html(`${guide}/`).match(/<footer\b.*?<\/footer>/gs) ?? []
    assert.equal(footers.length, 1)
    const footer = footers[0]!
    assert.ok(footer.includes('href="https://__ss_imprint_url__.invalid"'))
    assert.ok(footer.includes('href="https://__ss_privacy_url__.invalid"'))
    const links = footer.match(/<a\b[^>]*>.*?<\/a>/gs) ?? []
    if (!version || version === 'dev') {
      assert.ok(footer.includes(prefix ? 'Entwicklungsversion' : 'Development build'))
      assert.ok(footer.includes('>dev</span>'))
      assert.ok(!links.some((link) => link.includes('>dev</span>')))
      return
    }
    const expected = `https://github.com/ostendorf-cloud/qarr/releases/tag/v${version}`
    const link = links.find((a) => a.match(/\shref="([^"]*)"/)?.[1] === expected)
    assert.ok(link)
    assert.ok(link.includes(`>v${version}</span>`))
    assert.ok(
      link.includes(
        prefix ? `Versionshinweise für Version ${version}` : `Release notes for version ${version}`,
      ),
    )
  })
}
