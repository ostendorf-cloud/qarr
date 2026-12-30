// SPDX-License-Identifier: Apache-2.0

// Loads the documentation site from a running docs image in Chromium, in both languages, switches
// the language in both directions, expects no cookie, searches the site, checks the icon link, and fails on a Content-Security-Policy violation, on a page error, on a
// failed request or on a request to another origin. The site must work with no call outside its own
// origin.
//
// Usage: node scripts/image-csp.ts <site url>
import { chromium } from '@playwright/test'

const siteUrl = process.argv[2]
if (!siteUrl) {
  console.error('usage: node scripts/image-csp.ts <site url>')
  process.exit(2)
}
const origin = new URL(siteUrl).origin
// The site may live below a path, such as /docs. The paths below are paths of the site.
const base = new URL(siteUrl).pathname.replace(/\/+$/, '')
const at = (path: string) => new URL(base + path, siteUrl).href

const problems: string[] = []
const browser = await chromium.launch()
try {
  const page = await browser.newPage()
  await page.addInitScript(() => {
    document.addEventListener('securitypolicyviolation', (event) => {
      console.error(`CSP violation: ${event.violatedDirective} ${event.blockedURI}`)
    })
  })
  page.on('console', (message) => {
    if (message.type() !== 'error') return
    problems.push(`console error: ${message.text()}`)
  })
  page.on('pageerror', (error) => problems.push(`page error: ${error.message}`))
  page.on('requestfailed', (request) => problems.push(`request failed: ${request.url()}`))
  // The console names no address for a status of 404, so the answer is checked here.
  page.on('response', (response) => {
    if (response.status() >= 400) problems.push(`${response.url()} answered ${response.status()}`)
  })
  page.on('request', (request) => {
    const url = request.url()
    if (!url.startsWith('data:') && !url.startsWith('blob:') && new URL(url).origin !== origin) {
      problems.push(`request to another origin: ${url}`)
    }
  })

  // A load state does not change when the page switches without a load, so the open requests count.
  const open = new Set<unknown>()
  page.on('request', (request) => open.add(request))
  page.on('requestfinished', (request) => open.delete(request))
  page.on('requestfailed', (request) => open.delete(request))
  const settled = async () => {
    const end = Date.now() + 10_000
    for (let quiet = 0; quiet < 5; quiet = open.size === 0 ? quiet + 1 : 0) {
      if (Date.now() > end) throw new Error('the page still loads after 10 seconds')
      await page.waitForTimeout(100)
    }
  }

  // The root of each language leads to the first page of Getting started.
  const firstGuide = '/getting-started/make-your-first-code'
  const roots: Record<string, string> = {
    '/': firstGuide,
    '/de-DE': `/de-DE${firstGuide}`,
  }
  for (const path of [
    '/',
    '/de-DE',
    '/guides/guided-kinds',
    '/de-DE/reference/codes-endpoint',
    '/api/codes/createcode',
  ]) {
    const response = await page.goto(at(path), { waitUntil: 'networkidle' })
    if (response?.status() !== 200) problems.push(`${path} answered ${response?.status()}`)
    const header = response?.headers()['content-security-policy'] ?? ''
    const target = roots[path]
    // A page has hashes for its inline scripts. The redirect pages have no inline script
    // at all.
    const wanted = target
      ? "script-src 'self' 'wasm-unsafe-eval'"
      : "script-src 'self' 'wasm-unsafe-eval' 'sha256-"
    if (!header.includes(wanted)) problems.push(`${path}: the policy lacks ${wanted}`)
    if (target) {
      // static-server 0.2.0 sends a page without a trailing slash to the folder address.
      await page.waitForURL(`**${base}${target}{,/}`, { timeout: 10_000 })
      await settled()
    }
  }

  // The menu in the header changes the language, and the page stays the same. The sidebar has to
  // follow: it holds the sections of the new language and none of the old one.
  const sidebar = page.locator('[data-duxt-sidebar-column]')
  const languages = {
    en: { prefix: '', name: 'English', menu: 'Change language', section: 'Getting started' },
    de: { prefix: '/de-DE', name: 'Deutsch', menu: 'Sprache wechseln', section: 'Erste Schritte' },
  }
  for (const path of [firstGuide, '/api/codes/createcode']) {
    for (const [from, to] of [
      [languages.en, languages.de],
      [languages.de, languages.en],
    ] as const) {
      await page.goto(at(from.prefix + path), { waitUntil: 'networkidle' })
      await page
        .getByRole('banner')
        .getByRole('button', { name: from.menu })
        .click()
      await page.getByRole('menuitem', { name: to.name }).click()
      await page.waitForURL(`**${base}${to.prefix}${path}{,/}`, { timeout: 10_000 })
      await sidebar.getByText(to.section, { exact: true }).first().waitFor({ timeout: 10_000 })
      await sidebar
        .getByText(from.section, { exact: true })
        .first()
        .waitFor({ state: 'detached', timeout: 10_000 })
      await settled()
    }
  }
  const cookies = await page.context().cookies()
  if (cookies.length > 0) problems.push(`the site set a cookie: ${cookies.map((c) => c.name).join(', ')}`)

  // The links to the imprint and the privacy policy come from the settings of the running image.
  // The file server writes them into the HTML, and the footer shows them without a script.
  await page.goto(at('/guides/guided-kinds'), { waitUntil: 'networkidle' })
  for (const href of [process.env.IMPRINT_URL, process.env.PRIVACY_URL]) {
    if (!href) continue
    await page
      .locator(`footer a[href="${href}"]`)
      .first()
      .waitFor({ timeout: 10_000 })
      .catch(() => problems.push(`the footer has no link to ${href}`))
  }

  // The icon link has to carry the base path. Below /docs, the address /favicon.svg answers 200 with
  // the icon of the landing page, so the address is compared and not only the status.
  const icons = await page
    .locator('link[rel="icon"]')
    .evaluateAll((links) => links.map((link) => link.getAttribute('href')))
  if (icons.length !== 1) {
    problems.push(`the page has ${icons.length} icon links`)
  } else {
    const href = icons[0] ?? ''
    const wanted = `${base}/favicon.svg`
    if (href !== wanted) {
      problems.push(`the icon link points to ${href}, not ${wanted}`)
    } else {
      const address = new URL(href, siteUrl).href
      const icon = await page.request.get(address)
      const type = icon.headers()['content-type'] ?? ''
      if (icon.status() !== 200 || !type.startsWith('image/svg+xml')) {
        problems.push(`the icon ${address} answered ${icon.status()} with the type ${type}`)
      }
    }
  }

  // The search runs SQLite as WebAssembly in the page. It has to find a page.
  await page.goto(at('/guides/guided-kinds'), { waitUntil: 'networkidle' })
  await page.keyboard.press('Control+k')
  await page.keyboard.type('SEPA')
  await page
    .getByRole('dialog')
    .getByText(/SEPA/i)
    .first()
    .waitFor({ timeout: 10_000 })
} catch (error) {
  problems.push(`the check failed: ${error instanceof Error ? error.message : String(error)}`)
} finally {
  await browser.close()
}

if (problems.length > 0) {
  for (const problem of new Set(problems)) console.error(`image-csp: ${problem}`)
  process.exit(1)
}
console.log('image-csp: no policy violation, no failed request and no request to another origin')
