// SPDX-License-Identifier: Apache-2.0

import AxeBuilder from '@axe-core/playwright'
import { expect, test as base, type Page } from '@playwright/test'

// The suite builds the site with these two addresses (task check:site-e2e). The image and the
// replacement of its placeholders are tested by `task check:image-run`.
const imprint = 'https://legal.example.test/imprint'
const privacy = 'https://legal.example.test/privacy'

// Every test fails on a console error, a page error or a request to another origin.
const test = base.extend({
  page: async ({ page, baseURL }, use) => {
    const problems: string[] = []
    page.on('console', (message) => {
      if (message.type() !== 'error') return
      // The page of an unknown address: the browser logs the status 404, and Nuxt logs the error it shows.
      if (page.url().endsWith('/no-such-page')) return
      problems.push(message.text())
    })
    page.on('pageerror', (error) => problems.push(error.message))
    page.on('request', (request) => {
      const url = request.url()
      if (
        !url.startsWith('data:') &&
        !url.startsWith('blob:') &&
        new URL(url).origin !== new URL(baseURL!).origin
      )
        problems.push(`request to another origin: ${url}`)
    })
    await use(page)
    expect(problems).toEqual([])
  },
})

const pages = [
  { locale: 'de', lang: 'de-DE', text: 'Text', png: 'PNG herunterladen', copy: 'Link kopieren' },
  { locale: 'en', lang: 'en-US', text: 'Text', png: 'Download PNG', copy: 'Copy link' },
]

// A logo as a file the visitor could pick: a filled circle, as SVG.
const logo = {
  name: 'logo.svg',
  mimeType: 'image/svg+xml',
  buffer: Buffer.from(
    '<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64"><circle cx="32" cy="32" r="30" fill="#c0392b"/></svg>',
  ),
}

async function drawnCode(page: Page): Promise<string> {
  const canvas = page.getByRole('img', { name: /Der gezeichnete Code|The drawn code/ })
  await expect(canvas).toBeVisible()
  return canvas.evaluate((element) => (element as HTMLCanvasElement).toDataURL())
}

for (const { locale, lang, text, png, copy } of pages) {
  test.describe(locale, () => {
    test('renders one h1, the landmarks and the head of a page that search engines read', async ({
      page,
    }) => {
      await page.goto(`/${locale}/`)
      await expect(page.locator('html')).toHaveAttribute('lang', lang)
      await expect(page.getByRole('heading', { level: 1 })).toHaveCount(1)
      await expect(page.getByRole('banner')).toBeVisible()
      await expect(page.getByRole('main')).toBeVisible()
      await expect(page.getByRole('contentinfo')).toBeVisible()
      await expect(page).toHaveTitle(/qarr/)
      await expect(page.locator('meta[name="description"]')).toHaveAttribute('content', /.{40,}/)
      await expect(page.locator('link[rel="canonical"]')).toHaveAttribute(
        'href',
        `https://qarr.de/${locale}/`,
      )
      await expect(page.locator('link[rel="alternate"][hreflang]')).toHaveCount(3)
    })

    test('has no accessibility finding', async ({ page }) => {
      await page.goto(`/${locale}/`)
      await page.getByRole('textbox', { name: text }).fill('https://example.org')
      await drawnCode(page)
      const result = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag22aa']).analyze()
      expect(result.violations).toEqual([])
    })

    test('makes a code, styles it, adds a logo, exports it and shares it as a link', async ({
      page,
      context,
      baseURL,
    }) => {
      await context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: baseURL! })
      await page.goto(`/${locale}/`)
      await expect(page.getByText(/Type a text|Gib einen Text ein/)).toBeVisible()

      await page.getByRole('textbox', { name: text }).fill('https://example.org')
      const plain = await drawnCode(page)

      await page.getByLabel(/Foreground|Vordergrund/).fill('#1d4ed8')
      await page.getByLabel(/Module shape|Form der Module/).selectOption('round')
      const styled = await drawnCode(page)
      expect(styled).not.toBe(plain)

      await page.getByLabel(/Logo picture|Logo-Bild/).setInputFiles(logo)
      await expect(page.getByRole('button', { name: /Remove logo|Logo entfernen/ })).toBeVisible()
      const withLogo = await drawnCode(page)
      expect(withLogo).not.toBe(styled)

      const [pngDownload] = await Promise.all([
        page.waitForEvent('download'),
        page.getByRole('button', { name: png }).click(),
      ])
      expect(pngDownload.suggestedFilename()).toBe('qarr-code.png')
      const [svgDownload] = await Promise.all([
        page.waitForEvent('download'),
        page.getByRole('button', { name: /Download SVG|SVG herunterladen/ }).click(),
      ])
      expect(svgDownload.suggestedFilename()).toBe('qarr-code.svg')

      await page.getByRole('button', { name: copy }).click()
      const link = await page.evaluate(() => navigator.clipboard.readText())
      expect(link).toContain(`/${locale}/#`)
      expect(decodeURIComponent(link)).toContain('"v":1')
      // The link carries the text and the style, never the logo.
      const other = await context.newPage()
      await other.goto(link)
      await expect(other.getByRole('textbox', { name: text })).toHaveValue('https://example.org')
      await expect(other.getByLabel(/Module shape|Form der Module/)).toHaveValue('round')
      const reopened = await drawnCode(other)
      expect(reopened).toBe(styled)
    })

    test('says so when the contrast is too low and when a picture is no logo', async ({ page }) => {
      await page.goto(`/${locale}/`)
      await page.getByRole('textbox', { name: text }).fill('hello')
      await page.getByLabel(/Foreground|Vordergrund/).fill('#dddddd')
      await expect(page.getByRole('alert').first()).toContainText(/3 to 1|3 zu 1/)
      await page.getByLabel(/Logo picture|Logo-Bild/).setInputFiles({
        name: 'note.txt',
        mimeType: 'text/plain',
        buffer: Buffer.from('not a picture'),
      })
      await expect(page.getByRole('alert').filter({ hasText: /PNG, JPEG|PNG-, JPEG/ })).toBeVisible()
    })

    test('links the footer to the configured addresses', async ({ page }) => {
      await page.goto(`/${locale}/`)
      const footer = page.getByRole('contentinfo')
      await expect(footer.locator(`a[href="${imprint}"]`)).toBeVisible()
      await expect(footer.locator(`a[href="${privacy}"]`)).toBeVisible()
      await expect(footer.locator('a[href^="https://github.com/ostendorf-cloud/qarr"]')).toBeVisible()
    })
  })
}

test('switches the language and keeps the code in the link', async ({ page }) => {
  await page.goto('/de/')
  await page.getByRole('textbox', { name: 'Text' }).fill('https://example.org')
  await expect(page.getByRole('img', { name: 'Der gezeichnete Code' })).toBeVisible()
  // The address bar catches up after a short pause.
  await expect.poll(() => page.evaluate(() => window.location.hash)).toContain('%22v%22')
  await page.getByRole('button', { name: /Sprache/ }).click()
  await page.getByRole('menuitemradio', { name: 'English' }).click()
  await expect(page).toHaveURL(/\/en\/?#/)
  await expect(page.getByRole('textbox', { name: 'Text' })).toHaveValue('https://example.org')
  await expect(page.locator('html')).toHaveAttribute('lang', 'en-US')
})

test('keeps a SEPA form with its entries when the language changes', async ({ page }) => {
  await page.goto('/en/')
  await page.getByLabel('What the code says').selectOption({ label: 'SEPA transfer' })
  await page.getByLabel('Recipient name').fill('Example Association')
  await page.getByLabel('IBAN').fill('DE89 3704 0044 0532 0130 00')
  await expect(page.getByRole('img', { name: 'The drawn code' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Add a logo' })).toBeDisabled()
  await expect.poll(() => page.evaluate(() => window.location.hash)).toContain('%22sepa%22')

  await page.getByRole('button', { name: /Language/ }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/\/de\/?#/)
  await expect(page.getByLabel('Was der Code enthält')).toHaveValue('sepa')
  await expect(page.getByLabel('Name des Empfängers')).toHaveValue('Example Association')
  await expect(page.getByLabel('IBAN')).toHaveValue('DE89 3704 0044 0532 0130 00')
  await expect(page.getByRole('img', { name: 'Der gezeichnete Code' })).toBeVisible()

  const result = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag22aa']).analyze()
  expect(result.violations).toEqual([])
})

test('switches the theme and remembers it', async ({ page }) => {
  await page.goto('/en/')
  await page.getByRole('button', { name: /Theme/ }).click()
  await page.getByRole('menuitemradio', { name: 'Dark' }).click()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await page.reload()
  await expect(page.locator('html')).toHaveClass(/dark/)
})

test('the root address sends the visitor to a language', async ({ page }) => {
  await page.goto('/')
  await expect(page).toHaveURL(/\/(de|en)\/$/)
})

test('an unknown address shows the page of an unknown address', async ({ page }) => {
  const response = await page.goto('/no-such-page')
  expect(response?.status()).toBe(404)
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
})

test('stores nothing but the preferences of the page', async ({ page }) => {
  await page.goto('/en/')
  await page.getByRole('textbox', { name: 'Text' }).fill('secret text')
  await expect(page.getByRole('img', { name: 'The drawn code' })).toBeVisible()
  const storage = await page.evaluate(() => ({
    keys: Object.keys(window.localStorage),
    cookie: document.cookie,
  }))
  expect(storage.cookie).toBe('')
  expect(storage.keys.filter((key) => !['ui-color-mode', 'qarr-locale'].includes(key))).toEqual([])
})
