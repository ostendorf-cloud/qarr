// SPDX-License-Identifier: Apache-2.0

import type { H3Event } from 'h3'
import { startPage } from '#ui/start-page'

import { defaultLocale, type Settings } from '../../shared/settings'

// The page at an address without a language. It sends a visitor on to the stored language, else to
// the one of the browser. The prerender writes it once at build time.
export function languagePage(event: H3Event, title: string, path: string): string {
  setHeader(event, 'Content-Type', 'text/html; charset=utf-8')
  const settings = useRuntimeConfig(event).public as unknown as Settings
  return startPage({
    locales: [
      { code: 'de-DE', name: 'Deutsch' },
      { code: 'en-US', name: 'English' },
    ],
    defaultLocale,
    title,
    path,
    base: settings.basePath,
    siteUrl: settings.siteUrl,
    icon: `${settings.basePath}/favicon.svg`,
  })
}
