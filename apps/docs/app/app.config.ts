// SPDX-License-Identifier: Apache-2.0

// Everything the theme shows is data. The pages come from the docs folder at the root of the
// repository, German pages from docs/de, the API reference from api/openapi.yaml. The files of the
// logo are set in nuxt.config.ts, because their address carries the base path of the site.
export default defineAppConfig({
  duxt: {
    title: 'qarr',
    organization: { name: 'qarr', url: 'https://qarr.de' },
    logo: { alt: 'qarr' },
    locales: ['en-US', 'de-DE'],
    // The English pages are the tree in docs itself, the German ones are in docs/de. This is a fact
    // about the folders and has nothing to do with the language that / leads to.
    sourceOptions: { defaultLocale: 'en-US' },
    sources: [
      {
        path: 'docs',
        locales: ['en-US', { locale: 'de-DE', path: 'docs/de' }],
        // The build reads no git history, so a build in a container and one in a checkout agree.
        history: false,
        generated: [{ type: 'openapi', path: 'api/openapi.yaml', label: 'API' }],
      },
    ],
    sections: [
      {
        label: { 'de-DE': 'Erste Schritte', 'en-US': 'Getting started' },
        to: '/getting-started',
        icon: 'lucide:rocket',
      },
      { label: { 'de-DE': 'Anleitungen', 'en-US': 'Guides' }, to: '/guides', icon: 'lucide:book-open' },
      { label: { 'de-DE': 'Konzepte', 'en-US': 'Concepts' }, to: '/concepts', icon: 'lucide:lightbulb' },
      { label: { 'de-DE': 'Referenz', 'en-US': 'Reference' }, to: '/reference', icon: 'lucide:list' },
      { label: { 'de-DE': 'Betrieb', 'en-US': 'Operations' }, to: '/operations', icon: 'lucide:server' },
    ],
    navigation: [
      {
        label: { 'de-DE': 'Doku', 'en-US': 'Docs' },
        to: '/getting-started',
        icon: 'lucide:book-open-text',
      },
    ],
    // No tracking: the page feedback row needs a collector, so it is off.
    feedback: false,
  },
})
