// SPDX-License-Identifier: Apache-2.0

import { languageTags, pageUrl, type LocaleCode, type Settings } from './settings'

// The pages at the old addresses /de/ and /en/. They send a visitor on to the page of the language
// with the share link kept. The page is written once at build time. The script is a file of its
// own (public/legacy-locale.js), because the content security policy allows no inline code.
// Replace this with a server redirect once the file server has redirect rules.

const names: Record<LocaleCode, string> = { 'de-DE': 'Deutsch', 'en-US': 'English' }

export function legacyPage(settings: Settings, locale: LocaleCode): string {
  const target = `${settings.basePath}/${locale}/`
  return `<!doctype html>
<html lang="${languageTags[locale]}">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>qarr</title>
    <meta name="robots" content="noindex, follow">
    <link rel="canonical" href="${pageUrl(settings, locale)}">
    <link rel="icon" type="image/svg+xml" href="${settings.basePath}/favicon.svg">
    <link rel="stylesheet" href="${settings.basePath}/root.css">
    <script src="${settings.basePath}/legacy-locale.js" data-target="${target}"></script>
    <noscript><meta http-equiv="refresh" content="0; url=${target}"></noscript>
  </head>
  <body>
    <main>
      <h1>qarr</h1>
      <ul>
        <li><a href="${target}" lang="${languageTags[locale]}">${names[locale]}</a></li>
      </ul>
    </main>
  </body>
</html>
`
}
