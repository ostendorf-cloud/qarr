// SPDX-License-Identifier: Apache-2.0

import { defaultLocale, languageTags, readSettings } from './shared/settings'

// The addresses are build-time settings, read in one place: shared/settings.ts.
const settings = readSettings(process.env)

// qarr: a static site. Every page is rendered to HTML at build time. The code is drawn in the browser.
export default defineNuxtConfig({
  compatibilityDate: '2026-12-01',
  devtools: { enabled: false },
  telemetry: false,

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
      // The root page that leads to a language, the two files for search engines and the page for
      // an unknown address. The pages of the languages are found through their links.
      routes: ['/index.html', '/de/', '/en/', '/robots.txt', '/sitemap.xml', '/404.html'],
      failOnError: true,
    },
  },

  app: {
    head: {
      meta: [{ name: 'viewport', content: 'width=device-width, initial-scale=1' }],
    },
  },

  i18n: {
    // The locale is in the path: /de/ and /en/, the addresses of the old site.
    strategy: 'prefix',
    defaultLocale,
    baseUrl: settings.siteUrl,
    locales: [
      { code: 'de', language: languageTags.de, name: 'Deutsch', file: 'de.json' },
      { code: 'en', language: languageTags.en, name: 'English', file: 'en.json' },
    ],
    // The path decides the language. The root page (public/choose-language.js) reads the stored
    // choice and the language of the browser. No cookie is written.
    detectBrowserLanguage: false,
  },
})
