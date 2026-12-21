<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The body box of the "try it" client of the API reference. The layer ships an editor on CodeMirror
// here. CodeMirror writes a style element into the page when it starts, and the policy of the image
// allows no inline style that the build did not hash, so the editor would run into the policy. This
// component takes the place of the layer's one (Nuxt's layer override, same name and same props)
// and shows the plain text box that the layer itself falls back to.
//
// The layer has no setting that turns the client off, and the API sends no CORS headers, so the
// client cannot reach an API from this site. Its request samples are what the page is for.
defineProps<{
  ariaLabel?: string
  minHeight?: string
  // The keys of the body that the editor completes. A text box has no completion.
  keys?: unknown[]
}>()

const model = defineModel<string>({ default: '' })
</script>

<template>
  <div
    class="overflow-hidden rounded-md border border-input bg-transparent shadow-sm focus-within:border-ring focus-within:ring-3 focus-within:ring-ring/50"
  >
    <UiTextarea
      v-model="model"
      :aria-label="ariaLabel"
      spellcheck="false"
      class="rounded-none border-0 p-3 font-mono text-xs shadow-none focus-visible:ring-0"
      :style="{ minHeight: minHeight ?? '12rem' }"
    />
  </div>
</template>
