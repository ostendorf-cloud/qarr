// SPDX-License-Identifier: Apache-2.0

import { legacyPage } from '../../../shared/legacy-page'
import type { Settings } from '../../../shared/settings'

// The old address /de/. Written once at build time: the prerender renders this route into de/index.html.
export default defineEventHandler((event) => {
  setHeader(event, 'Content-Type', 'text/html; charset=utf-8')
  return legacyPage(useRuntimeConfig(event).public as unknown as Settings, 'de-DE')
})
