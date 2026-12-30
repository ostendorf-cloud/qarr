<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()

function skipToContent(event: MouseEvent): void {
  const main = document.getElementById('main')
  if (!main) return

  // The fragment belongs to the QR configuration.
  event.preventDefault()
  main.focus()
  main.scrollIntoView()
}
</script>

<template>
  <UiButton
    as-child
    variant="outline"
    class="fixed top-2 left-2 z-50 -translate-y-16 focus-visible:translate-y-0"
  >
    <a href="#main" @click="skipToContent">{{ t('a11y.skip') }}</a>
  </UiButton>
</template>
