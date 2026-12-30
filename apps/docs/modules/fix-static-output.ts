// SPDX-License-Identifier: Apache-2.0

import { readFile, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { defineNuxtModule } from '@nuxt/kit'
import { fixSitemaps, removePreviews } from '../build/sitemap-alternates'
import { siteLocales } from '../site'

// The sitemap module lists a sitemap for every language of the theme and knows only some of the
// alternate links. After the prerender the sitemaps get the languages of the site and the
// alternate links of every page (build/sitemap-alternates.ts), and the previews of the layer, a
// development aid, are left out of the files.
export default defineNuxtModule({
  meta: { name: 'fix-static-output' },
  setup(_options, nuxt) {
    nuxt.hook('nitro:init', (nitro) => {
      nitro.hooks.hook('prerender:done', async ({ prerenderedRoutes }) => {
        const publicDir = nitro.options.output.publicDir
        const base = nitro.options.baseURL.replace(/\/+$/, '')
        if (base) {
          // Duxt's static redirects use host-root paths, including on installations below a base path.
          await Promise.all(
            prerenderedRoutes.map(async ({ fileName }) => {
              if (!fileName?.endsWith('.html')) return
              const file = join(publicDir, fileName)
              const contents = await readFile(file, 'utf8')
              if (!contents.includes('<meta http-equiv="refresh"')) return
              const fixed = contents.replace(
                /(content="0; url=|location\.replace\(")(\/(?!\/)[^"]*)/g,
                (match, start: string, path: string) =>
                  path === base || path.startsWith(`${base}/`) ? match : `${start}${base}${path}`,
              )
              if (fixed !== contents) await writeFile(file, fixed)
            }),
          )
        }
        await fixSitemaps(publicDir, [...siteLocales], siteLocales[0])
      })
      // The static files of the layer are copied when the build ends, after the prerender.
      nitro.hooks.hook('compiled', async () => {
        await removePreviews(nitro.options.output.publicDir)
      })
    })
  },
})
