// SPDX-License-Identifier: Apache-2.0

// Written once at build time: the prerender renders this route into privacy/index.html.
export default defineEventHandler((event) => languagePage(event, 'Datenschutz / Privacy', '/privacy/'))
