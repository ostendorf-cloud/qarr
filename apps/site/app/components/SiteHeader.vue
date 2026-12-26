<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The name on the left. On the right the language control and the color mode control of the UI
// library. The locale is in the path, so a reload shows the same language.
const { t, locale, locales } = useI18n()
const localePath = useLocalePath()
const switchLocalePath = useSwitchLocalePath()

const languages = computed(() => locales.value.map(({ code, name }) => ({ code, name: name ?? code })))
const languageLabel = computed(() => {
  const current = locales.value.find((item) => item.code === locale.value)
  return t('preferences.languageCurrent', { name: current?.name ?? locale.value })
})
const language = computed({
  get: () => locale.value,
  set: (code: string) => {
    // The root page reads this key to send a visitor to the language chosen last.
    try {
      window.localStorage.setItem('qarr-locale', code)
    } catch {
      // Storage can be blocked. The path still holds the language.
    }
    // The switch keeps the page, and the fragment with it: the fragment holds the code.
    // The router encodes the fragment again, so it gets it decoded.
    const hash = decodeURIComponent(window.location.hash)
    void navigateTo({ path: switchLocalePath(code as typeof locale.value), hash })
  },
})
</script>

<template>
  <header class="sticky top-0 z-40 border-b bg-background">
    <div class="mx-auto flex w-full max-w-6xl items-center justify-between gap-x-6 px-4 py-2 sm:px-6">
      <NuxtLink
        :to="localePath('/')"
        :aria-label="t('nav.home')"
        class="flex items-center gap-2 rounded-md font-semibold outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
      >
        <QarrMark />
        {{ t('app.name') }}
      </NuxtLink>
      <nav :aria-label="t('nav.label')">
        <CustomHeaderControls
          v-model="language"
          :locales="languages"
          :language-label="languageLabel"
          :theme-label="t('preferences.theme')"
          :light-label="t('theme.light')"
          :dark-label="t('theme.dark')"
          :system-label="t('theme.system')"
        />
      </nav>
    </div>
  </header>
</template>
