// SPDX-License-Identifier: Apache-2.0

// Written once at build time: the prerender renders this route into index.html. No server runs.
export default defineEventHandler((event) => languagePage(event, 'qarr', '/'))
