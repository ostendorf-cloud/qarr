// SPDX-License-Identifier: Apache-2.0

import { readFileSync } from 'node:fs'

import AxeBuilder from '@axe-core/playwright'
import { expect, test as base, type Page } from '@playwright/test'

// What the suite checks: the head and the landmarks, an accessibility scan, a code that is made,
// styled, given a logo, exported and shared as a link, a batch from a CSV file as a ZIP and as a
// PDF sheet, a file over the row bound that is refused, the footer links, the language, the theme,
// and that nothing is stored but the preferences.
//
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
  {
    locale: 'de-DE',
    lang: 'de-DE',
    text: 'Text',
    png: 'PNG herunterladen',
    copy: 'Link kopieren',
    batch: { file: 'CSV-Datei', generate: '3 Codes erzeugen', type: 'Dateityp', refused: '101 Zeilen' },
  },
  {
    locale: 'en-US',
    lang: 'en-US',
    text: 'Text',
    png: 'Download PNG',
    copy: 'Copy link',
    batch: { file: 'CSV file', generate: 'Generate 3 codes', type: 'File type', refused: '101 rows' },
  },
]

// A CSV file of three rows, named like the columns the page maps on its own.
const threeRows = {
  name: 'codes.csv',
  mimeType: 'text/csv',
  buffer: Buffer.from(
    'label,text\nRegal 7,https://example.org/a\nRegal 8,https://example.org/b\nBüro,https://example.org/c\n',
  ),
}

/** The names of the entries of a ZIP, read from its central directory. */
function zipNames(path: string): string[] {
  const zip = readFileSync(path)
  const end = zip.length - 22
  expect(zip.readUInt32LE(end)).toBe(0x06054b50)
  const count = zip.readUInt16LE(end + 10)
  const names: string[] = []
  let at = zip.readUInt32LE(end + 16)
  for (let i = 0; i < count; i++) {
    const length = zip.readUInt16LE(at + 28)
    names.push(zip.subarray(at + 46, at + 46 + length).toString('utf8'))
    at += 46 + length
  }
  return names
}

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

for (const { locale, lang, text, png, copy, batch } of pages) {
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

    test('shows the product and its example without JavaScript', async ({ browser, baseURL }) => {
      const context = await browser.newContext({ baseURL, javaScriptEnabled: false })
      try {
        const page = await context.newPage()
        await page.goto(`/${locale}/`)
        await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
        const example = page.getByRole('img', { name: /example.org/ })
        await expect(example).toBeVisible()
        await expect.poll(() => example.evaluate((image: HTMLImageElement) => image.naturalWidth)).toBe(266)
        const notice = page.locator('noscript')
        await expect(notice).toBeVisible()
        expect(await notice.textContent()).toMatch(/Enable JavaScript|Aktiviere JavaScript/)
        await expect(page.locator('meta[property="og:image"]')).toHaveAttribute(
          'content',
          'https://qarr.de/social-preview.png',
        )
        expect((await page.request.get('/social-preview.png')).ok()).toBe(true)
      } finally {
        await context.close()
      }
    })

    test('puts the button of a new template on the line of its name field', async ({ page }) => {
      await page.goto(`/${locale}/`)
      const input = page.locator('form[data-name] input')
      const button = page.locator('form[data-name] button[type=submit]')
      const hintId = await input.getAttribute('aria-describedby')
      const hint = page.locator(`[id="${hintId}"]`)
      for (const [width, height] of [
        [375, 800],
        [1280, 800],
      ]) {
        await page.setViewportSize({ width, height })
        const i = (await input.boundingBox())!
        const b = (await button.boundingBox())!
        const h = (await hint.boundingBox())!
        expect(Math.abs(b.y - i.y)).toBeLessThanOrEqual(1)
        expect(Math.abs(b.y + b.height - (i.y + i.height))).toBeLessThanOrEqual(1)
        expect(h.y).toBeGreaterThanOrEqual(i.y + i.height)
      }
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
      await expect(page.getByText(/fill in the form to see your code|um deinen Code zu sehen/)).toBeVisible()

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

    test('makes a batch from a CSV file as a ZIP and as a PDF sheet', async ({ page }) => {
      await page.goto(`/${locale}/`)
      await page.getByLabel(batch.file, { exact: true }).setInputFiles(threeRows)
      await expect(page.locator('[data-preview-row]')).toHaveCount(3)

      for (const [type, name, entries] of [
        ['zip-png', 'qarr-codes.zip', ['0002-regal-7.png', '0003-regal-8.png', '0004-buro.png']],
        ['zip-svg', 'qarr-codes.zip', ['0002-regal-7.svg', '0003-regal-8.svg', '0004-buro.svg']],
      ] as const) {
        await page.getByLabel(batch.type).selectOption(type)
        await page.getByRole('button', { name: batch.generate }).click()
        const [download] = await Promise.all([
          page.waitForEvent('download'),
          page.locator('[data-action="download"]').click(),
        ])
        expect(download.suggestedFilename()).toBe(name)
        expect(zipNames((await download.path())!)).toEqual(entries)
      }

      await page.getByLabel(batch.type).selectOption('pdf')
      await page.getByRole('button', { name: batch.generate }).click()
      const [sheet] = await Promise.all([
        page.waitForEvent('download'),
        page.locator('[data-action="download"]').click(),
      ])
      expect(sheet.suggestedFilename()).toBe('qarr-codes.pdf')
      expect(
        readFileSync((await sheet.path())!)
          .subarray(0, 8)
          .toString('latin1'),
      ).toBe('%PDF-1.4')
    })

    test('refuses a file over 100 rows whole, with its row count', async ({ page }) => {
      await page.goto(`/${locale}/`)
      const rows = Array.from({ length: 101 }, (_, i) => `https://example.org/${i}`).join('\n')
      await page.getByLabel(batch.file, { exact: true }).setInputFiles({
        name: 'big.csv',
        mimeType: 'text/csv',
        buffer: Buffer.from(`text\n${rows}\n`),
      })
      await expect(page.getByRole('alert').filter({ hasText: batch.refused })).toBeVisible()
      await expect(page.locator('[data-action="start"]')).toHaveCount(0)
    })

    test('has no accessibility finding in the batch panel', async ({ page }) => {
      await page.goto(`/${locale}/`)
      await page.getByLabel(batch.file, { exact: true }).setInputFiles(threeRows)
      await page.getByRole('button', { name: batch.generate }).click()
      await expect(page.locator('[data-result]')).toBeVisible()
      const result = await new AxeBuilder({ page })
        .include('[data-batch]')
        .withTags(['wcag2a', 'wcag2aa', 'wcag22aa'])
        .analyze()
      expect(result.violations).toEqual([])
    })

    for (const width of [360, 768, 1280]) {
      test(`shows the two header controls on one line at ${width} pixels`, async ({ page }) => {
        await page.setViewportSize({ width, height: 800 })
        await page.goto(`/${locale}/`)
        const buttons = page.getByRole('banner').getByRole('button')
        await expect(buttons).toHaveCount(2)
        const [first, second] = [await buttons.nth(0).boundingBox(), await buttons.nth(1).boundingBox()]
        expect(Math.abs(first!.y - second!.y)).toBeLessThanOrEqual(1)
        const overflow = await page.evaluate(
          () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
        )
        expect(overflow).toBeLessThanOrEqual(0)
      })
    }

    test('works the header controls with the keyboard alone', async ({ page }) => {
      await page.goto(`/${locale}/`)
      // The page is prerendered. The menus answer only after Vue has taken over.
      await page.waitForLoadState('networkidle')
      const banner = page.getByRole('banner')
      const languageButton = banner.getByRole('button', { name: /^(Sprache|Language):/ })
      const themeButton = banner.getByRole('button', { name: /^(Darstellung|Theme)$/ })
      const items = page.getByRole('menuitemradio')

      // The skip link, the name of the site and the link to the documentation come first.
      for (let i = 0; i < 4; i++) await page.keyboard.press('Tab')
      await expect(languageButton).toBeFocused()
      await page.keyboard.press('Tab')
      await expect(themeButton).toBeFocused()

      for (const button of [themeButton, languageButton]) {
        await button.focus()
        await page.keyboard.press('Enter')
        await expect(items.first()).toBeFocused()
        await page.keyboard.press('ArrowDown')
        await expect(items.nth(1)).toBeFocused()
        await page.keyboard.press('ArrowUp')
        await expect(items.first()).toBeFocused()
        await page.keyboard.press('Escape')
        await expect(page.getByRole('menu')).toHaveCount(0)
        await expect(button).toBeFocused()
      }

      const other =
        locale === 'de-DE' ? { name: 'English', code: 'en-US' } : { name: 'Deutsch', code: 'de-DE' }
      await page.keyboard.press('Enter')
      await expect(items.first()).toBeFocused()
      // The list holds German first, then English.
      if (locale === 'de-DE') await page.keyboard.press('ArrowDown')
      await expect(page.getByRole('menuitemradio', { name: other.name })).toBeFocused()
      await page.keyboard.press('Enter')
      await expect(page).toHaveURL(new RegExp(`/${other.code}/?$`))
      await expect(page.locator('html')).toHaveAttribute('lang', other.code)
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

test('skips to the editor without replacing the QR configuration in the address', async ({ page }) => {
  await page.goto('/en-US/')
  await page.getByRole('textbox', { name: 'Text' }).fill('https://example.org')
  await drawnCode(page)
  await expect(page).toHaveURL(/#.+/)
  const shareUrl = page.url()

  await page.getByRole('link', { name: 'Skip to the content' }).focus()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('main')).toBeFocused()
  await expect(page).toHaveURL(shareUrl)

  await page.reload()
  await expect(page.getByRole('textbox', { name: 'Text' })).toHaveValue('https://example.org')
})

test('switches the language and keeps the code in the link', async ({ page }) => {
  await page.goto('/de-DE/')
  await page.getByRole('textbox', { name: 'Text' }).fill('https://example.org')
  await expect(page.getByRole('img', { name: 'Der gezeichnete Code' })).toBeVisible()
  await expect.poll(() => page.evaluate(() => window.location.hash)).toContain('%22v%22')
  await page.getByRole('button', { name: /Sprache/ }).click()
  await page.getByRole('menuitemradio', { name: 'English' }).click()
  await expect(page).toHaveURL(/\/en-US\/?#/)
  await expect(page.getByRole('textbox', { name: 'Text' })).toHaveValue('https://example.org')
  await expect(page.locator('html')).toHaveAttribute('lang', 'en-US')
})

test('keeps a SEPA form with its entries when the language changes', async ({ page }) => {
  await page.goto('/en-US/')
  await page.getByLabel('What the code says').selectOption({ label: 'SEPA transfer' })
  await page.getByLabel('Recipient name').fill('Example Association')
  await page.getByLabel('IBAN').fill('DE89 3704 0044 0532 0130 00')
  await expect(page.getByRole('img', { name: 'The drawn code' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Add a logo' })).toBeDisabled()
  await expect.poll(() => page.evaluate(() => window.location.hash)).toContain('%22sepa%22')

  await page.getByRole('button', { name: /Language/ }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/\/de-DE\/?#/)
  await expect(page.getByLabel('Was der Code enthält')).toHaveValue('sepa')
  await expect(page.getByLabel('Name des Empfängers')).toHaveValue('Example Association')
  await expect(page.getByLabel('IBAN')).toHaveValue('DE89 3704 0044 0532 0130 00')
  await expect(page.getByRole('img', { name: 'Der gezeichnete Code' })).toBeVisible()

  const result = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag22aa']).analyze()
  expect(result.violations).toEqual([])
})

test('switches the theme and remembers it', async ({ page }) => {
  await page.goto('/en-US/')
  await page.getByRole('button', { name: /Theme/ }).click()
  await page.getByRole('menuitemradio', { name: 'Dark' }).click()
  await expect(page.locator('html')).toHaveClass(/dark/)
  const stored = () => page.evaluate(() => window.localStorage.getItem('ui-color-mode'))
  await expect.poll(stored).toBe('dark')
  await page.reload()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await expect(page.locator('html')).toHaveAttribute('data-theme-preference', 'dark')

  await page.getByRole('button', { name: /Theme/ }).click()
  await page.getByRole('menuitemradio', { name: 'System' }).click()
  await expect.poll(stored).toBeNull()
})

for (const colorScheme of ['light', 'dark'] as const) {
  test(`has no accessibility finding in the header with the theme menu open, ${colorScheme}`, async ({
    page,
  }) => {
    await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' })
    await page.goto('/en-US/')
    await page.getByRole('button', { name: 'Theme' }).click()
    const menu = page.getByRole('menu')
    await expect(menu).toBeVisible()
    // The menu fades in. A scan during the animation reads colors that are not the final ones.
    await menu.evaluate((element) => Promise.all(element.getAnimations().map((a) => a.finished)))
    const result = await new AxeBuilder({ page })
      .include('header')
      .include('[role="menu"]')
      .withTags(['wcag2a', 'wcag2aa', 'wcag22aa'])
      .analyze()
    expect(result.violations).toEqual([])
  })
}

const legalPages = [
  { path: 'imprint', 'de-DE': 'Impressum', 'en-US': 'Imprint' },
  { path: 'privacy', 'de-DE': 'Datenschutzerklärung', 'en-US': 'Privacy policy' },
] as const

// This build has no file server, so the operator values of these pages are their placeholders.
for (const legal of legalPages) {
  for (const locale of ['de-DE', 'en-US'] as const) {
    test.describe(`${locale} ${legal.path}`, () => {
      test.use({ locale })

      test('is reached from the address without a language, with one h1 and its head', async ({ page }) => {
        await page.goto(`/${legal.path}/`)
        await expect(page).toHaveURL(new RegExp(`/${locale}/${legal.path}/?$`))
        await expect(page.getByRole('heading', { level: 1 })).toHaveText(legal[locale])
        await expect(page.getByRole('heading', { level: 1 })).toHaveCount(1)
        await expect(page).toHaveTitle(`${legal[locale]} | qarr`)
        await expect(page.locator('link[rel="canonical"]')).toHaveAttribute(
          'href',
          `https://qarr.de/${locale}/${legal.path}/`,
        )
      })

      for (const colorScheme of ['light', 'dark'] as const) {
        test(`has no accessibility finding and no sideways scrolling, ${colorScheme}`, async ({ page }) => {
          await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' })
          for (const width of [360, 768, 1280]) {
            await page.setViewportSize({ width, height: 800 })
            await page.goto(`/${locale}/${legal.path}/`)
            await page.waitForLoadState('networkidle')
            const overflow = await page.evaluate(
              () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
            )
            expect(overflow, `${width} pixels`).toBeLessThanOrEqual(0)
            const result = await new AxeBuilder({ page })
              .withTags(['wcag2a', 'wcag2aa', 'wcag22aa'])
              .analyze()
            expect(result.violations, `${width} pixels`).toEqual([])
          }
        })
      }
    })
  }
}

for (const [locale, note] of [
  ['de-DE', 'Streitbeilegungsverfahren'],
  ['en-US', 'dispute resolution proceedings'],
] as const) {
  test(`the imprint in ${locale} has the note on consumer dispute resolution`, async ({ page }) => {
    await page.goto(`/${locale}/imprint/`)
    await expect(page.getByRole('main')).toContainText(note)
  })
}

for (const [locale, contract] of [
  ['de-DE', 'Mit Cloudflare besteht ein Vertrag über Auftragsverarbeitung.'],
  ['en-US', 'A data processing agreement is in place with Cloudflare.'],
] as const) {
  test(`the privacy page in ${locale} names the contract with Cloudflare`, async ({ page }) => {
    await page.goto(`/${locale}/privacy/`)
    await expect(page.getByRole('main')).toContainText(contract)
  })
}

test('the root address sends the visitor to a language', async ({ page }) => {
  await page.goto('/')
  await expect(page).toHaveURL(/\/(de-DE|en-US)\/$/)
})

test('the old addresses answer 404', async ({ request }) => {
  for (const path of ['/de/', '/en/']) {
    expect((await request.get(path)).status()).toBe(404)
  }
})

test.describe('the language of the browser', () => {
  test.use({ locale: 'en-GB' })
  test('picks the page of its language', async ({ page }) => {
    await page.goto('/')
    await expect(page).toHaveURL(/\/en-US\/$/)
  })
})

test('an unknown address shows the page of an unknown address', async ({ page }) => {
  const response = await page.goto('/no-such-page')
  expect(response?.status()).toBe(404)
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
})

test('stores nothing but the preferences of the page', async ({ page }) => {
  await page.goto('/en-US/')
  await page.getByRole('textbox', { name: 'Text' }).fill('secret text')
  await expect(page.getByRole('img', { name: 'The drawn code' })).toBeVisible()
  const storage = await page.evaluate(() => ({
    keys: Object.keys(window.localStorage),
    cookie: document.cookie,
  }))
  expect(storage.cookie).toBe('')
  // No choice of a color mode and of a language yet, so there is no entry for them.
  expect(storage.keys).not.toContain('ui-color-mode')
  expect(storage.keys).not.toContain('ui-locale')
  expect(storage.keys.filter((key) => !['ui-color-mode', 'ui-locale'].includes(key))).toEqual([])
})

test.describe('a chosen language', () => {
  test.use({ locale: 'de-DE' })
  test('is stored as ui-locale and wins over the language of the browser', async ({ page }) => {
    await page.goto('/de-DE/')
    await page.waitForLoadState('networkidle')
    await page.getByRole('button', { name: /Sprache/ }).click()
    await page.getByRole('menuitemradio', { name: 'English' }).click()
    await expect(page).toHaveURL(/\/en-US\/?$/)
    expect(await page.evaluate(() => Object.entries(window.localStorage))).toEqual([['ui-locale', 'en-US']])
    expect(await page.evaluate(() => document.cookie)).toBe('')
    await page.goto('/')
    await expect(page).toHaveURL(/\/en-US\/$/)
  })
})

test('warns before reloading with a queued edit and reloads cleanly once saved', async ({ page }) => {
  await page.clock.install()
  await page.goto('/en-US/')
  const text = page.getByRole('textbox', { name: 'Text' })
  // Real input provides the user activation required for a beforeunload dialog.
  await text.click()
  await page.clock.pauseAt((await page.evaluate(() => Date.now())) + 1000)
  await text.pressSequentially('123456789')
  await expect(page).toHaveURL(/12345678%22/)
  await expect(text).toHaveValue('123456789')

  await Promise.all([
    page.waitForEvent('dialog', { timeout: 5000 }).then(async (dialog) => {
      expect(dialog.type()).toBe('beforeunload')
      await dialog.dismiss()
    }),
    page.evaluate(() => window.location.reload()),
  ])
  await expect(page).toHaveURL(/12345678%22/)
  await expect(text).toHaveValue('123456789')

  await page.clock.runFor(500)
  await expect(page).toHaveURL(/123456789%22/)
  await page.clock.resume()
  await page.reload()
  await expect(text).toHaveValue('123456789')
})

test('keeps the pending edit when switching languages', async ({ page }) => {
  await page.goto('/en-US/')
  const text = page.getByRole('textbox', { name: 'Text' })
  await text.fill('first')
  await expect(page).toHaveURL(/first/)
  await text.fill('latest')
  await page.getByRole('button', { name: /Language:/ }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/\/de-DE/)
  await expect(text).toHaveValue('latest')
  await page.goBack()
  await expect(page).toHaveURL(/\/en-US/)
  await expect(text).toHaveValue('latest')
})

test('switches languages in-app and keeps the latest text after a burst of edits', async ({ page }) => {
  await page.addInitScript(() => {
    // Model WebKit's shared limit for History API writes in a single document.
    let writes = 0
    for (const method of ['replaceState', 'pushState'] as const) {
      const original = history[method].bind(history)
      history[method] = (...args) => {
        if (++writes > 100) throw new DOMException('History write quota exceeded', 'SecurityError')
        original(...args)
      }
    }
  })
  await page.goto('/en-US/')
  const navigations: string[] = []
  page.on('request', (request) => {
    if (request.isNavigationRequest()) navigations.push(request.url())
  })
  const text = page.getByRole('textbox', { name: 'Text' })
  const input = await text.elementHandle()
  await page.getByRole('button', { name: /Language:/ }).click()
  const german = page.getByRole('menuitemradio', { name: 'Deutsch' })
  const target = await german.elementHandle()
  await input.evaluate(async (input, languageItem) => {
    if (!(input instanceof HTMLTextAreaElement)) throw new Error('Expected the QR text area')
    for (let count = 1; count <= 120; count++) {
      input.value = 'a'.repeat(count)
      input.dispatchEvent(new Event('input', { bubbles: true }))
      await Promise.resolve()
    }
    languageItem.dispatchEvent(new MouseEvent('click', { bubbles: true }))
  }, target)
  await expect(page).toHaveURL(/\/de-DE/)
  await expect(text).toHaveValue('a'.repeat(120))
  await page.goBack()
  await expect(page).toHaveURL(/\/en-US/)
  await expect(text).toHaveValue('a'.repeat(120))
  expect(navigations).toEqual([])
})

test('allows a language change with a malformed fragment', async ({ page }) => {
  await page.goto('/en-US/')
  await page.getByLabel('What the code says').waitFor()
  await page.evaluate(() => history.replaceState(history.state, '', '#%ZZ'))
  await page.getByRole('button', { name: /Language:/ }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/\/de-DE/)
})

test('fits a dense code and the form on a phone', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 720 })
  await page.goto('/en-US/')
  await page.getByRole('textbox', { name: 'Text' }).fill('a'.repeat(650))
  await drawnCode(page)
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(360)
})

test('clears the copy confirmation when the link changes', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  await page.goto('/en-US/')
  const text = page.getByRole('textbox', { name: 'Text' })
  await text.fill('first')
  await page.getByRole('button', { name: 'Copy link' }).click()
  await expect(page.getByText('Link copied')).toBeVisible()
  await text.fill('latest')
  await expect(page.getByText('Link copied')).toHaveCount(0)
})

test('updates the template list when another tab saves a style', async ({ page, context }) => {
  await page.goto('/en-US/')
  const other = await context.newPage()
  await other.goto('/en-US/')
  await expect(other.getByText('No templates saved yet.')).toBeVisible()
  await page.getByLabel('Name of the template').fill('Demo')
  await page.getByRole('button', { name: 'Save current style' }).click()
  await expect(other.getByText('Demo', { exact: true })).toBeVisible()
})
