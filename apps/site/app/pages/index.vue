<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { buildHead } from '../../shared/seo'
import { encodeFragment } from '~/utils/url/fragment'
import { guidedOf } from '~/composables/useUrlFragment'

// The page is thin: the state lives in useQrCode and useUrlFragment. The form of every kind, free
// text or guided, writes into it. The page is prerendered, the code is drawn after the page is
// mounted, because the fragment never reaches the server.
const { t, locale } = useI18n()
const settings = useSiteSettings()
const base = useRuntimeConfig().app.baseURL

useHead(() =>
  buildHead({
    settings,
    locale: locale.value,
    title: t('meta.title'),
    description: t('meta.description'),
    image: {
      url: `${settings.siteUrl}/social-preview.png`,
      width: 1200,
      height: 630,
      alt: t('page.example'),
    },
  }),
)

const code = useQrCode()
// The fragment is read in the browser only: the prerender has no address.
// The fragment of the first load was read before the router started (plugins/initial-fragment.client.ts).
// Later visits of the page, such as a language change, read the address.
const opened = useState<string>('initial-fragment', () => '')
const fragment = import.meta.client
  ? useUrlFragment(useRouter().options.history, code.text, code.style, code, opened.value || undefined)
  : { length: ref(0) }
opened.value = ''

function buildLink(): string {
  const encoded = encodeFragment(code.text.value, code.style.value, guidedOf(code))
  const { origin, pathname, search } = window.location
  return `${origin}${pathname}${search}${encoded ? `#${encoded}` : ''}`
}

// A code of a guided kind becomes free text: the text it said stays.
function toText(): void {
  code.text.value = code.content.value
  code.kind.value = 'text'
  code.notice.value = null
}

// A logo is raw pixels that no watcher sees change, so a template with one needs a redraw.
function onTemplateApplied({ hasLogo }: { hasLogo: boolean }): void {
  if (hasLogo) code.redraw()
}

// What a field of a guided kind takes when the file has no column for it.
const batchFields = computed(() => (code.kind.value === 'text' ? {} : code.fields.value[code.kind.value]))

onMounted(() => code.redraw())
</script>

<template>
  <div class="mx-auto flex w-full max-w-7xl flex-col gap-6 px-4 py-8 sm:px-6">
    <div class="flex flex-wrap items-center justify-between gap-x-8 gap-y-4">
      <div class="flex flex-col gap-3">
        <h1 class="text-3xl font-semibold tracking-tight">{{ t('page.title') }}</h1>
        <p class="text-lg text-muted-foreground">{{ t('page.lead') }}</p>
        <ul class="list-disc space-y-1 pl-5 text-sm">
          <li>{{ t('page.kinds') }}</li>
          <li>{{ t('page.style') }}</li>
          <li>{{ t('page.batch') }}</li>
        </ul>
      </div>
      <img
        :src="`${base}example-code.png`"
        :alt="t('page.example')"
        width="266"
        height="266"
        class="size-24 rounded-md border [image-rendering:pixelated] sm:size-32"
      />
    </div>

    <noscript>{{ t('page.javascript') }}</noscript>

    <ClientOnly>
      <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <UiCard as="section" :aria-labelledby="'form-title'">
          <UiCardHeader>
            <UiCardTitle id="form-title" as="h2">{{ t('form.title') }}</UiCardTitle>
          </UiCardHeader>
          <UiCardContent>
            <QrForm
              v-model:text="code.text.value"
              v-model:qr-style="code.style.value"
              v-model:kind="code.kind.value"
              v-model:fields="code.fields.value"
              :errors="code.errors.value"
              :notice="code.notice.value"
              :logo-blocked="code.kind.value === 'sepa'"
              @switch-kind="code.switchKind"
              @to-text="toText"
            />
          </UiCardContent>
        </UiCard>

        <div class="flex min-w-0 flex-col gap-6">
          <UiCard as="section" :aria-labelledby="'preview-title'">
            <UiCardHeader>
              <UiCardTitle id="preview-title" as="h2">{{ t('preview.title') }}</UiCardTitle>
            </UiCardHeader>
            <UiCardContent>
              <QrPreview
                :status="code.status.value"
                :result="code.result.value"
                :adjusted="code.adjusted.value"
                :qr-style="code.drawStyle.value"
                :build-link="buildLink"
                :link-length="fragment.length.value"
              />
            </UiCardContent>
          </UiCard>
          <UiCard as="section" :aria-labelledby="'templates-title'">
            <UiCardHeader>
              <UiCardTitle id="templates-title" as="h2">{{ t('templates.title') }}</UiCardTitle>
            </UiCardHeader>
            <UiCardContent>
              <TemplatePanel
                v-model:qr-style="code.style.value"
                :logo-blocked="code.kind.value === 'sepa'"
                @applied="onTemplateApplied"
              />
            </UiCardContent>
          </UiCard>
        </div>
      </div>

      <UiCard as="section" :aria-labelledby="'batch-title'">
        <UiCardHeader>
          <UiCardTitle id="batch-title" as="h2">{{ t('batch.title') }}</UiCardTitle>
        </UiCardHeader>
        <UiCardContent>
          <BatchPanel :kind="code.kind.value" :fields="batchFields" :qr-style="code.drawStyle.value" />
        </UiCardContent>
      </UiCard>
    </ClientOnly>
  </div>
</template>
