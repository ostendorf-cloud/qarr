<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The name on the left. On the right the language control and the color mode control.
const { t } = useI18n()
const localePath = useLocalePath()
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
      <nav :aria-label="t('nav.label')" class="flex items-center gap-1">
        <LanguageMenu />
        <ThemeMenu />
      </nav>
    </div>
  </header>
</template>
