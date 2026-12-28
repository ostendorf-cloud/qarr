// SPDX-License-Identifier: Apache-2.0

import { defaultLocale, languageTags, readSettings } from './shared/settings'

// The addresses are build-time settings, read in one place: shared/settings.ts.
const settings = readSettings(process.env)

// qarr: a static site. Every page is rendered to HTML at build time. The code is drawn in the browser.
export default defineNuxtConfig({
  compatibilityDate: '2026-12-01',
  devtools: { enabled: false },
  telemetry: false,

  // The footer shows the version. Without one the build shows "dev".
  vite: { define: { 'process.env.APP_VERSION': JSON.stringify(process.env.VERSION?.trim() || 'dev') } },

  // The shared UI library.
  extends: ['@ostendorf-cloud/ui'],

  modules: ['@nuxt/eslint', '@nuxtjs/i18n'],

  // The tokens of the product, loaded after the layer. They override the defaults of the library.
  css: ['~/assets/css/site.css'],

  typescript: { strict: true, typeCheck: false },

  devServer: { host: '127.0.0.1', port: 3300 },

  runtimeConfig: { public: { ...settings } },

  nitro: {
    // static-server compresses nothing when a request arrives, so the build writes .gz and .br files.
    compressPublicAssets: true,
    prerender: {
      // The pages that lead to a language, the pages of the languages, the two files for search
      // engines and the page for an unknown address.
      routes: [
        '/index.html',
        '/imprint/index.html',
        '/privacy/index.html',
        '/de-DE/',
        '/en-US/',
        '/de-DE/imprint/',
        '/en-US/imprint/',
        '/de-DE/privacy/',
        '/en-US/privacy/',
        '/robots.txt',
        '/sitemap.xml',
        '/404.html',
      ],
      failOnError: true,
    },
  },

  app: {
    head: {
      meta: [{ name: 'viewport', content: 'width=device-width, initial-scale=1' }],
    },
  },

  i18n: {
    // The locale is in the path: /de-DE/ and /en-US/.
    strategy: 'prefix',
    defaultLocale,
    baseUrl: settings.siteUrl,
    locales: [
      { code: 'de-DE', language: languageTags['de-DE'], name: 'Deutsch', file: 'de-DE.json' },
      { code: 'en-US', language: languageTags['en-US'], name: 'English', file: 'en-US.json' },
    ],
    // The path decides the language. The root page (server/routes/index.html.ts) reads the stored
    // choice and the language of the browser. No cookie is written.
    detectBrowserLanguage: false,
  },
})
