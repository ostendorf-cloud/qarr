// SPDX-License-Identifier: Apache-2.0

import assert from 'node:assert/strict'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { test } from 'node:test'

const publicDir = new URL('../.output/public/', import.meta.url)
const base = '/__ss_base__/'
const html = (path: string) =>
  readFileSync(new URL(`${path}index.html`, publicDir), 'utf8')
const version = process.env.VERSION?.trim()

test('the static build exports only the English and German overview aliases', () => {
  const aliases = readdirSync(publicDir, { recursive: true, encoding: 'utf8' }).filter((file) =>
    file.endsWith('getting-started/what-is-qarr/index.html'),
  )
  assert.deepEqual(aliases.sort(), [
    'de-DE/getting-started/what-is-qarr/index.html',
    'getting-started/what-is-qarr/index.html',
  ])
})

test('every static redirect target resolves to a page under the installation base', () => {
  for (const file of readdirSync(publicDir, { recursive: true, encoding: 'utf8' })) {
    if (!file.endsWith('.html')) continue
    const contents = readFileSync(new URL(file, publicDir), 'utf8')
    if (!contents.includes('<meta http-equiv="refresh"')) continue
    const refresh = contents.match(/<meta http-equiv="refresh" content="0; url=([^"]+)"/)
    assert.ok(refresh, `${file} has no refresh target`)
    const scripts = contents.matchAll(/location\.replace\("([^"]+)"/g)
    for (const target of [refresh[1]!, ...Array.from(scripts, (match) => match[1]!)]) {
      const { pathname } = new URL(target, 'https://example.org')
      assert.ok(target.startsWith(base) && pathname.startsWith(base), `${file} redirects to ${target}`)
      const path = pathname.slice(base.length).replace(/\/$/, '')
      const candidates = [path, path ? `${path}/index.html` : 'index.html']
      assert.ok(
        candidates.some((candidate) =>
          statSync(new URL(candidate, publicDir), { throwIfNoEntry: false })?.isFile(),
        ),
        `${file} redirects to missing page ${target}`,
      )
    }
  }
})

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
