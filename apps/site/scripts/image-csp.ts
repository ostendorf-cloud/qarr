// SPDX-License-Identifier: Apache-2.0

// Loads the site from a running site image in Chromium and fails on a
// Content-Security-Policy violation, a page error, a console error, a failed request or a request
// to another origin. The page must work with no call outside its own origin.
// Chromium may abort the navigation to / when the start page redirects to a language
// before the document finishes loading. Only that abort is expected.
//
// It opens both languages, draws a code, adds a logo, exports PNG and SVG and copies the share link
// under the policy, makes a batch from a CSV file as a ZIP and as a PDF sheet (the module worker
// and the download of a blob must pass the policy), switches the language and the theme with the controls of the page, and opens
// the page of an unknown address. It opens the imprint and the privacy page in both languages, both color
// modes and at three widths, goes from a legal page to the start page with the header link and
// switches the language on a legal page. OPERATOR_NAME is the operator the image got, empty for none.
//
// Usage: node scripts/image-csp.ts <site url>
import { chromium } from '@playwright/test'

const siteUrl = process.argv[2]
if (!siteUrl) {
  console.error('usage: node scripts/image-csp.ts <site url>')
  process.exit(2)
}
const origin = new URL(siteUrl).origin
// The page may live below a path. The paths below are paths of the site.
const base = new URL(siteUrl).pathname.replace(/\/+$/, '')
const at = (path: string) => new URL(base + path, siteUrl).href

const problems: string[] = []
const browser = await chromium.launch()
try {
  const page = await browser.newPage()
  let expectNotFound = false
  await page.addInitScript(() => {
    document.addEventListener('securitypolicyviolation', (event) => {
      console.error(`CSP violation: ${event.violatedDirective} ${event.blockedURI}`)
    })
  })
  page.on('console', (message) => {
    if (message.type() !== 'error') return
    // The page of an unknown address: the browser logs the status, and Nuxt logs the error it shows.
    if (expectNotFound && !message.text().startsWith('CSP violation')) return
    problems.push(`console error: ${message.text()}`)
  })
  page.on('pageerror', (error) => problems.push(`page error: ${error.message}`))
  page.on('requestfailed', (request) => {
    const errorText = request.failure()?.errorText
    if (request.isNavigationRequest() && request.url() === at('/') && errorText === 'net::ERR_ABORTED') return
    problems.push(`request failed: ${request.url()}: ${errorText}`)
  })
  page.on('request', (request) => {
    const url = request.url()
    if (!url.startsWith('data:') && !url.startsWith('blob:') && new URL(url).origin !== origin) {
      problems.push(`request to another origin: ${url}`)
    }
  })

  for (const path of ['/', '/de-DE/', '/en-US/']) {
    const response = await page.goto(at(path), { waitUntil: 'networkidle' })
    if (response?.status() !== 200) problems.push(`${path} answered ${response?.status()}`)
    if (path === '/') {
      await page.waitForURL((url) => {
        const pathname = url.pathname.replace(/\/$/, '')
        return pathname === `${base}/de-DE` || pathname === `${base}/en-US`
      })
      await page.waitForLoadState('networkidle')
      continue
    }
    const header = response?.headers()['content-security-policy'] ?? ''
    if (!header.includes("script-src 'self'") || !header.includes("'sha256-"))
      problems.push(`${path}: the policy has no script hashes`)
    // The structured data is a data block. It must be there, parse, hold no placeholder and name
    // addresses of this site, and the policy must not report it.
    const data = await page.locator('script[type="application/ld+json"]').first().textContent()
    try {
      const graph = JSON.parse(data ?? '')['@graph'] as { url: string }[]
      if (!graph.every((item) => item.url === at(path)))
        problems.push(`${path}: the structured data does not name ${at(path)}`)
    } catch {
      problems.push(`${path}: the structured data is missing or no JSON`)
    }
    const canonical = await page.locator('link[rel="canonical"]').getAttribute('href')
    if (canonical !== at(path)) problems.push(`${path}: the canonical link is ${canonical}, want ${at(path)}`)
  }

  // The settings of the running image: the footer links the imprint and the privacy policy.
  await page.goto(at('/en-US/'), { waitUntil: 'networkidle' })
  for (const [name, href] of [
    ['Imprint', process.env.IMPRINT_URL],
    ['Privacy', process.env.PRIVACY_URL],
  ]) {
    if (!href) continue
    const link = page.getByRole('navigation', { name: 'Legal' }).getByRole('link', { name })
    if ((await link.getAttribute('href')) !== href)
      problems.push(`the ${name} link does not point to ${href}`)
  }

  // The address of the documentation is a setting too. The link sits next to the one to the source.
  const docs = process.env.DOCS_URL
  const docsLink = page
    .getByRole('navigation', { name: 'Project' })
    .getByRole('link', { name: 'Documentation' })
  if (docs) {
    if ((await docsLink.getAttribute('href')) !== docs)
      problems.push(`the Documentation link does not point to ${docs}`)
  } else if ((await docsLink.count()) !== 0) {
    problems.push('the footer links the documentation, which was not set')
  }
  // The header links it too, next to the name.
  const headerLink = page.getByRole('banner').getByRole('link', { name: 'Documentation' })
  if (docs) {
    if ((await headerLink.count()) !== 1 || (await headerLink.getAttribute('href')) !== docs)
      problems.push(`the header does not link the documentation ${docs}`)
  } else if ((await headerLink.count()) !== 0) {
    problems.push('the header links the documentation, which was not set')
  }

  // The legal pages under the policy, with the operator of the running image or without one.
  const operator = process.env.OPERATOR_NAME
  for (const [locale, name, missing] of [
    ['de-DE', 'imprint', 'Für diese Installation sind keine Angaben zum Betreiber hinterlegt.'],
    ['de-DE', 'privacy', 'Für diese Installation sind keine Angaben zum Betreiber hinterlegt.'],
    ['en-US', 'imprint', 'This installation has no operator details set.'],
    ['en-US', 'privacy', 'This installation has no operator details set.'],
  ]) {
    for (const colorScheme of ['light', 'dark'] as const) {
      await page.emulateMedia({ colorScheme })
      for (const width of [360, 768, 1280]) {
        const where = `/${locale}/${name}/ ${colorScheme} at ${width} pixels`
        await page.setViewportSize({ width, height: 800 })
        const response = await page.goto(at(`/${locale}/${name}/`), { waitUntil: 'networkidle' })
        if (response?.status() !== 200) problems.push(`${where} answered ${response?.status()}`)
        await page.getByRole('heading', { level: 1 }).waitFor({ timeout: 10_000 })
        const shown = page
          .getByRole('main')
          .getByText(operator || missing)
          .first()
        await shown.waitFor({ timeout: 10_000 })
        const overflow = await page.evaluate(
          () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
        )
        if (overflow > 0) problems.push(`${where} scrolls sideways by ${overflow} pixels`)
      }
    }
  }
  await page.emulateMedia({ colorScheme: 'light' })
  await page.setViewportSize({ width: 1280, height: 800 })

  // From a legal page the header leads to the start page without a new load, and a code is drawn.
  await page.goto(at('/en-US/privacy/'), { waitUntil: 'networkidle' })
  await page
    .getByRole('banner')
    .getByRole('link', { name: /start page/ })
    .click()
  await page.getByRole('textbox', { name: 'Text' }).fill('https://example.org')
  await page.getByRole('img', { name: 'The drawn code' }).waitFor({ timeout: 10_000 })

  // The language switch keeps the legal page.
  await page.goto(at('/en-US/imprint/'), { waitUntil: 'networkidle' })
  await page.getByRole('button', { name: 'Language: English' }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await page.waitForURL((url) => url.pathname.replace(/\/$/, '') === `${base}/de-DE/imprint`)
  await page.getByRole('heading', { level: 1, name: 'Impressum' }).waitFor({ timeout: 10_000 })
  await page.goto(at('/en-US/'), { waitUntil: 'networkidle' })

  // The main path under the policy: draw a code, add a logo, export, copy the link.
  await page.context().grantPermissions(['clipboard-read', 'clipboard-write'], { origin })
  await page.getByRole('textbox', { name: 'Text' }).fill('https://example.org')
  await page.getByRole('img', { name: 'The drawn code' }).waitFor({ timeout: 10_000 })
  await page.getByLabel('Logo picture').setInputFiles({
    name: 'logo.svg',
    mimeType: 'image/svg+xml',
    buffer: Buffer.from(
      '<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64"><circle cx="32" cy="32" r="30" fill="#c0392b"/></svg>',
    ),
  })
  await page.getByRole('button', { name: 'Remove logo' }).waitFor({ timeout: 10_000 })
  for (const name of ['Download PNG', 'Download SVG']) {
    const [download] = await Promise.all([
      page.waitForEvent('download'),
      page.getByRole('button', { name }).click(),
    ])
    if (!download.suggestedFilename().startsWith('qarr-code.'))
      problems.push(`${name} saved ${download.suggestedFilename()}`)
  }
  await page.getByRole('button', { name: 'Copy link' }).click()
  await page.getByText('Link copied').waitFor({ timeout: 5_000 })

  // A batch under the policy: the module worker loads from the own origin and the file is saved
  // from a blob. A violation of either is logged as a console error and fails the check.
  await page.getByLabel('CSV file', { exact: true }).setInputFiles({
    name: 'codes.csv',
    mimeType: 'text/csv',
    buffer: Buffer.from(
      'label,text\nA,https://example.org/a\nB,https://example.org/b\nC,https://example.org/c\n',
    ),
  })
  for (const [type, filename] of [
    ['zip-png', 'qarr-codes.zip'],
    ['pdf', 'qarr-codes.pdf'],
  ]) {
    await page.getByLabel('File type').selectOption(type)
    await page.getByRole('button', { name: 'Generate 3 codes' }).click()
    const [download] = await Promise.all([
      page.waitForEvent('download', { timeout: 30_000 }),
      page.locator('[data-action="download"]').click({ timeout: 30_000 }),
    ])
    if (download.suggestedFilename() !== filename)
      problems.push(`the batch saved ${download.suggestedFilename()}, want ${filename}`)
  }

  // The menus must open without a policy violation: no inline style may be injected.
  await page.getByRole('button', { name: 'Language: English' }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await page.waitForURL((url) => url.pathname.replace(/\/$/, '') === `${base}/de-DE`)
  await page
    .getByRole('heading', { level: 1, name: 'QR-Code erstellen', exact: true })
    .waitFor({ timeout: 10_000 })
  await page.getByRole('button', { name: /^Darstellung/ }).click()
  await page.getByRole('menuitemradio', { name: 'Dunkel' }).click()
  await page.locator('html.dark').waitFor({ timeout: 5_000 })

  expectNotFound = true
  const missing = await page.goto(at('/no-such-page'), { waitUntil: 'networkidle' })
  if (missing?.status() !== 404) problems.push(`/no-such-page answered ${missing?.status()}, want 404`)
  await page.getByRole('heading', { level: 1 }).waitFor({ timeout: 10_000 })
  // The menus of the 404 page open without a violation too.
  await page
    .getByRole('banner')
    .getByRole('button', { name: /^(Language|Sprache)/ })
    .click()
  await page.getByRole('menuitemradio').first().waitFor({ timeout: 5_000 })
  await page.keyboard.press('Escape')
  await page
    .getByRole('banner')
    .getByRole('button', { name: /^(Theme|Darstellung)/ })
    .click()
  await page.getByRole('menuitemradio').first().waitFor({ timeout: 5_000 })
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
