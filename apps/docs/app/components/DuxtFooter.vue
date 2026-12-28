<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import type { AppVersion } from '#ui/app-version'

// The shared footer of the UI library with the version of the build. The name replaces the footer of
// the duxt layer in every layout (Nuxt's layer override). The texts are those of the footer of qarr.de.
const { t } = useI18n({
  messages: {
    'en-US': {
      siteFooter: {
        copyright: '© 2026 Simon Ostendorf. Source available under the Apache License 2.0.',
        imprint: 'Imprint',
        privacy: 'Privacy',
        links: 'Project',
        legal: 'Legal',
        release: 'Release notes for version {version}',
        dev: 'Development build',
      },
    },
    'de-DE': {
      siteFooter: {
        copyright: '© 2026 Simon Ostendorf. Quelltext unter der Apache License 2.0.',
        imprint: 'Impressum',
        privacy: 'Datenschutz',
        links: 'Projekt',
        legal: 'Rechtliches',
        release: 'Versionshinweise für Version {version}',
        dev: 'Entwicklungsversion',
      },
    },
  },
})
const duxt = useDuxtConfig()
const localeLink = useDuxtLink()
const consent = useDuxtConsent()
const sidebarFoot = inject(duxtSidebarFootKey, undefined)

const value = process.env.APP_VERSION
const version = computed<AppVersion>(() =>
  !value || value === 'dev'
    ? { kind: 'build', value: 'dev', label: t('siteFooter.dev') }
    : {
        kind: 'release',
        value,
        label: t('siteFooter.release', { version: value }),
        releaseNotesUrl: `https://github.com/ostendorf-cloud/qarr/releases/tag/v${value}`,
      },
)
</script>

<template>
  <CustomSiteFooter
    :version="version"
    class="mt-16"
    container-class="max-w-(--duxt-container-width)"
    :copyright="t('siteFooter.copyright')"
    :imprint-url="duxt.legal?.imprint ?? ''"
    :privacy-url="duxt.legal?.privacyPolicy ?? ''"
    :imprint-label="t('siteFooter.imprint')"
    :privacy-label="t('siteFooter.privacy')"
    :links-label="t('siteFooter.links')"
    :legal-label="t('siteFooter.legal')"
    repository-label=""
    docs-label=""
  >
    <NuxtLink :to="localeLink('/')" :aria-label="duxt.logo?.alt || duxt.title">
      <DuxtBrand size="sm" />
    </NuxtLink>
    <a
      v-if="duxt.poweredBy !== false && duxt.layerVersion"
      :class="{ 'lg:hidden': sidebarFoot }"
      :href="duxt.layerHomepage ?? duxt.layerRepository"
      target="_blank"
      rel="noopener"
      class="hover:text-foreground"
    >
      {{ t('duxt.footer.poweredBy') }} duxt&nbsp;v{{ duxt.layerVersion }}
    </a>
    <button
      v-if="consent.connected.value"
      type="button"
      class="cursor-pointer hover:text-foreground"
      @click="consent.open()"
    >
      {{ t('duxt.footer.consent') }}
    </button>
  </CustomSiteFooter>
</template>
