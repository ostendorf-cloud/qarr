// SPDX-License-Identifier: Apache-2.0

import { fileURLToPath } from 'node:url'

import { defineVitestProject } from '@nuxt/test-utils/config'
import { defineConfig } from 'vitest/config'

// Two projects. The unit tests of the plain TypeScript run in jsdom. The tests of the components
// and of the page run in a Nuxt environment, because the components use the UI library and the i18n module.
export default defineConfig({
  test: {
    projects: [
      {
        resolve: { alias: { '~': fileURLToPath(new URL('./app', import.meta.url)) } },
        test: {
          name: 'unit',
          environment: 'jsdom',
          include: ['tests/**/*.test.ts'],
          exclude: ['tests/components/**', 'tests/pages/**'],
          setupFiles: ['tests/setup.ts'],
        },
      },
      await defineVitestProject({
        test: {
          name: 'components',
          include: ['tests/components/**/*.test.ts', 'tests/pages/**/*.test.ts'],
          setupFiles: ['tests/setup.ts'],
          environment: 'nuxt',
          environmentOptions: { nuxt: { domEnvironment: 'happy-dom' } },
        },
      }),
    ],
  },
})
