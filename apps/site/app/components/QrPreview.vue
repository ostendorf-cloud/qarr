<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import type { Status } from '~/composables/useQrCode'
import { png, svg } from '~/utils/qr/export'
import { dataURL } from '~/utils/qr/logo'
import type { Result } from '~/utils/qr/render'
import type { Style } from '~/utils/qr/style'
import { COMFORTABLE_FRAGMENT_LENGTH } from '~/utils/url/fragment'

// The preview: the drawn code, whether it reads back, the export buttons and the share link.
// Everything stays in the tab: the files are built from the pixels in memory.
const props = defineProps<{
  status: Status
  result: Result | null
  adjusted: string[]
  // Named qrStyle: Vue reserves a prop named style for its own class and style merging.
  qrStyle: Style
  /** The address that holds the configuration, built when the button is pressed. */
  buildLink: () => string
  /** The length of the fragment of that address. */
  linkLength: number
}>()

const { t } = useI18n()
const canvasRef = useTemplateRef<HTMLCanvasElement>('canvas')
const downloading = ref(false)
const copy = ref<'idle' | 'done' | 'failed'>('idle')

watch(
  [() => props.result, canvasRef],
  ([result, canvas]) => {
    if (!canvas || !result) return
    canvas.width = result.width
    canvas.height = result.height
    canvas.getContext('2d')?.putImageData(new ImageData(result.pixels, result.width, result.height), 0, 0)
  },
  { immediate: true, flush: 'post' },
)

const summary = computed(() =>
  props.result ? t('preview.summary', { level: props.result.level, modules: props.result.matrix.size }) : '',
)
const tooLong = computed(() => props.linkLength > COMFORTABLE_FRAGMENT_LENGTH)

async function downloadPng(): Promise<void> {
  if (!props.result) return
  downloading.value = true
  try {
    save(await png(props.result), 'qarr-code.png')
  } finally {
    downloading.value = false
  }
}

function downloadSvg(): void {
  if (!props.result) return
  const logoUrl = props.qrStyle.logo ? dataURL(props.qrStyle.logo) : null
  save(new Blob([svg(props.result, props.qrStyle, logoUrl)], { type: 'image/svg+xml' }), 'qarr-code.svg')
}

// A plain anchor click inside the tab: the blob is built from memory, never fetched or posted.
function save(blob: Blob, name: string): void {
  const url = URL.createObjectURL(blob)
  try {
    const link = document.createElement('a')
    link.href = url
    link.download = name
    link.click()
  } finally {
    URL.revokeObjectURL(url)
  }
}

watch(
  () => props.buildLink(),
  () => {
    copy.value = 'idle'
  },
)

async function copyLink(): Promise<void> {
  const link = props.buildLink()
  try {
    await navigator.clipboard.writeText(link)
    if (link === props.buildLink()) copy.value = 'done'
  } catch {
    if (link === props.buildLink()) copy.value = 'failed'
  }
}
</script>

<template>
  <div class="flex flex-col items-start gap-4">
    <p v-if="status === 'empty'" class="text-muted-foreground">{{ t('preview.empty') }}</p>
    <UiAlert v-else-if="status === 'failed'" variant="destructive" role="alert">
      <UiAlertDescription>{{ t('preview.failed') }}</UiAlertDescription>
    </UiAlert>

    <template v-if="status === 'ready' && result">
      <canvas
        ref="canvas"
        class="qr-checkerboard h-auto max-w-full rounded-md border"
        role="img"
        :aria-label="t('preview.canvas')"
      />
      <p class="text-sm text-muted-foreground">{{ summary }}</p>
      <p class="text-sm">{{ t('preview.verified') }}</p>
      <p v-if="adjusted.length > 0" class="text-sm text-muted-foreground">{{ t('preview.adjusted') }}</p>

      <div class="flex flex-wrap gap-2">
        <UiButton type="button" variant="secondary" :disabled="downloading" @click="downloadPng">
          {{ t('preview.png') }}
        </UiButton>
        <UiButton type="button" variant="secondary" @click="downloadSvg">{{ t('preview.svg') }}</UiButton>
      </div>

      <section class="flex flex-col items-start gap-2 border-t pt-4" :aria-label="t('share.title')">
        <h3 class="text-sm font-medium">{{ t('share.title') }}</h3>
        <p class="text-sm text-muted-foreground">{{ t('share.privacy') }}</p>
        <p v-if="qrStyle.logo" class="text-sm text-muted-foreground">{{ t('share.logo') }}</p>
        <UiAlert v-if="tooLong" role="status">
          <UiAlertDescription>{{ t('share.long', { length: linkLength }) }}</UiAlertDescription>
        </UiAlert>
        <UiButton type="button" variant="outline" @click="copyLink">{{ t('share.copy') }}</UiButton>
        <p v-if="copy === 'done'" role="status" class="text-sm">{{ t('share.copied') }}</p>
        <p v-else-if="copy === 'failed'" role="alert" class="text-sm text-destructive">
          {{ t('share.failed') }}
        </p>
      </section>
    </template>
  </div>
</template>
