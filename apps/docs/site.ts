// SPDX-License-Identifier: Apache-2.0

// The public address of the documentation site, with its path. Canonical links, hreflang and the
// pages of the sitemap carry it. The image is built once with a placeholder of static-server,
// which writes the real origin and path when the container starts. A build without the variable
// takes the public address.
//
// The variable is not QARR_DOCS_URL: that is the setting of the site qarr.de, which links here.
//
// The sitemap module adds the base path of the site (NUXT_APP_BASE_URL) to this address, and the
// canonical links do not, so the build writes the path twice into the sitemap. static-server
// folds a doubled base path into one.
export const siteUrl = process.env.QARR_DOCS_SITE_URL || 'https://docs.qarr.de'

// The languages of the site. The first is the default language, the one of the folder docs/. Its pages
// have no prefix, and the German ones are at /de-DE/. app.config.ts names the same two in duxt.locales.
export const siteLocales = ['en-US', 'de-DE'] as const

// The links to the imprint and the privacy policy. The image build sets placeholders. A build for
// development has none, and the footer shows no link.
export const legalUrls = {
  imprint: process.env.QARR_IMPRINT_URL ?? '',
  privacyPolicy: process.env.QARR_PRIVACY_URL ?? '',
}
