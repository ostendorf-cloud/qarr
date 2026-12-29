<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { flushPendingUrlFragment } from '~/composables/useUrlFragment'

// The shared header of the UI library with the name of qarr and the link to the documentation. It stores the language a visitor picks
// (ui-locale). The locale is in the path, so a reload shows the same language.
const { t, locale, locales } = useI18n()
const settings = useSiteSettings()
const localePath = useLocalePath()
const switchLocalePath = useSwitchLocalePath()
const routerHistory = useRouter().options.history

const languages = computed(() => locales.value.map(({ code, name }) => ({ code, name: name ?? code })))
const languageLabel = computed(() => {
  const current = locales.value.find((item) => item.code === locale.value)
  return t('preferences.languageCurrent', { name: current?.name ?? locale.value })
})
const language = computed({
  get: () => locale.value,
  set: (code: string) => {
    // Save any queued edit to the current entry before the router pushes the next one.
    flushPendingUrlFragment(routerHistory)
    // The switch keeps the page, and the fragment with it: the fragment holds the code.
    // The router encodes the fragment again, so it gets it decoded.
    let hash = ''
    try {
      hash = decodeURIComponent(window.location.hash)
    } catch {
      // A malformed escape cannot hold a share link.
    }
    void navigateTo({ path: switchLocalePath(code as typeof locale.value).split('#')[0], hash })
  },
})
</script>

<template>
  <CustomSiteHeader
    v-model="language"
    :home-to="localePath('/')"
    :home-label="t('nav.home')"
    :docs-url="settings.docsUrl"
    :docs-label="t('nav.docs')"
    :nav-label="t('nav.label')"
    :locales="languages"
    :language-label="languageLabel"
    :theme-label="t('preferences.theme')"
    :light-label="t('theme.light')"
    :dark-label="t('theme.dark')"
    :system-label="t('theme.system')"
  >
    <template #logo>
      <span class="flex items-center gap-2">
        <QarrMark />
        {{ t('app.name') }}
      </span>
    </template>
  </CustomSiteHeader>
</template>
