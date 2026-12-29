<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import type { Style } from '~/utils/qr/style'
import {
  applyTo,
  fromStyle,
  MAX_IMPORT_BYTES,
  MAX_LOGO_SIDE,
  MAX_NAME_LENGTH,
  MAX_TEMPLATES,
  type Template,
} from '~/utils/templates/schema'
import { createTemplateStore, LIST_KEY, type Failure } from '~/utils/templates/store'

// Saved templates: the colors, the shape and the logo under a name, kept in the local storage of
// this browser. Nothing is sent anywhere.
const props = withDefaults(
  defineProps<{
    /** True for a SEPA code, which takes no logo: a template then applies without its logo. */
    logoBlocked?: boolean
  }>(),
  { logoBlocked: false },
)
const emit = defineEmits<{ applied: [{ hasLogo: boolean }] }>()

const { t } = useI18n()

// Named qrStyle: Vue reserves a prop named style for its own class and style merging.
const style = defineModel<Style>('qrStyle', { required: true })

const id = useId()

// The page is prerendered and the storage exists in the browser only: the store is opened once
// the panel is mounted, so the markup of the server never claims that storing failed.
let store = createTemplateStore(null)
const available = ref(true)
const templates = ref<Template[]>([])

onMounted(() => {
  store = createTemplateStore()
  available.value = store.available
  templates.value = store.list()
  window.addEventListener('storage', onStorage)
})

onUnmounted(() => window.removeEventListener('storage', onStorage))

const name = ref('')
const message = ref('')
const problem = ref('')
const renaming = ref<string | null>(null)
const renameTo = ref('')
const confirming = ref<string | null>(null)
const fileInput = useTemplateRef<HTMLInputElement>('fileInput')
const root = useTemplateRef<HTMLElement>('root')

const limits = { max: MAX_NAME_LENGTH, size: MAX_IMPORT_BYTES / 1024 / 1024 }

/** Moves the focus once the DOM shows the new state. */
async function focus(selector: string): Promise<void> {
  await nextTick()
  root.value?.querySelector<HTMLElement>(selector)?.focus()
}

function say(text: string): void {
  message.value = text
  problem.value = ''
}

function fail(reason: Failure): void {
  message.value = ''
  problem.value = t(`templates.error.${reason}`, {
    max: reason === 'limit' ? MAX_TEMPLATES : MAX_NAME_LENGTH,
    side: MAX_LOGO_SIDE,
  })
}

function refresh(): void {
  templates.value = store.list()
}

function onStorage(event: StorageEvent): void {
  if (event.key !== LIST_KEY && event.key !== null) return
  refresh()
  if (!templates.value.some((entry) => entry.id === renaming.value)) renaming.value = null
  if (!templates.value.some((entry) => entry.id === confirming.value)) confirming.value = null
}

function save(): void {
  const result = store.save(fromStyle(style.value, '', name.value))
  if (!result.ok) return fail(result.reason)
  name.value = ''
  refresh()
  say(t('templates.saved', { name: result.value.name }))
}

function apply(template: Template): void {
  const skipLogo = props.logoBlocked && template.logo !== null
  // Every change replaces the whole style: a model tells its parent only when it is reassigned.
  style.value = applyTo(style.value, template, !props.logoBlocked)
  const text = t('templates.applied', { name: template.name })
  say(skipLogo ? `${text} ${t('templates.logoSkipped')}` : text)
  emit('applied', { hasLogo: style.value.logo !== null })
}

function startRename(template: Template): void {
  confirming.value = null
  renaming.value = template.id
  renameTo.value = template.name
  void focus(`[data-template="${template.id}"] input`)
}

function cancelRename(template: Template): void {
  renaming.value = null
  void focus(`[data-template="${template.id}"] [data-action="rename"]`)
}

function commitRename(template: Template): void {
  const result = store.rename(template.id, renameTo.value)
  if (!result.ok) return fail(result.reason)
  renaming.value = null
  refresh()
  say(t('templates.renamed', { name: result.value.name }))
  void focus(`[data-template="${template.id}"] [data-action="rename"]`)
}

function askRemove(template: Template): void {
  renaming.value = null
  confirming.value = template.id
  void focus(`[data-template="${template.id}"] [data-action="confirm"]`)
}

function cancelRemove(template: Template): void {
  confirming.value = null
  void focus(`[data-template="${template.id}"] [data-action="remove"]`)
}

function remove(template: Template): void {
  const at = templates.value.findIndex((entry) => entry.id === template.id)
  const result = store.remove(template.id)
  confirming.value = null
  if (!result.ok) return fail(result.reason)
  refresh()
  say(t('templates.removed', { name: template.name }))
  // The button that was pressed is gone: land on the next template, the previous one when it was
  // the last, or on the name field when none is left.
  const neighbor = templates.value[Math.min(at, templates.value.length - 1)]
  void focus(neighbor ? `[data-template="${neighbor.id}"] [data-action="apply"]` : '[data-name] input')
}

function exportFile(): void {
  const blob = new Blob([store.exportText()], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = 'qarr-templates.json'
  link.click()
  URL.revokeObjectURL(url)
  const count = templates.value.length
  say(count === 1 ? t('templates.exportedOne') : t('templates.exported', { count }))
}

async function importFile(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  // Refused by its size before it is read at all.
  if (file.size > MAX_IMPORT_BYTES) {
    message.value = ''
    problem.value = t('templates.error.fileTooLarge', limits)
    return
  }
  const result = store.importText(await file.text())
  if (!result.ok) return fail(result.reason)
  refresh()
  say(t('templates.imported', result.value))
}
</script>

<template>
  <div ref="root" class="flex flex-col gap-4">
    <p class="text-sm text-muted-foreground">{{ t('templates.description') }}</p>
    <UiAlert v-if="!available" role="status">
      <UiAlertDescription>{{ t('templates.unavailable') }}</UiAlertDescription>
    </UiAlert>

    <form data-name @submit.prevent="save">
      <UiField>
        <UiFieldLabel :for="`${id}-name`">{{ t('templates.nameLabel') }}</UiFieldLabel>
        <div class="flex items-center gap-3">
          <UiInput
            :id="`${id}-name`"
            v-model="name"
            class="min-w-0 flex-1"
            :disabled="!available"
            :aria-describedby="`${id}-name-hint`"
            autocomplete="off"
          />
          <UiButton type="submit" class="shrink-0" :disabled="!available">{{ t('templates.save') }}</UiButton>
        </div>
        <UiFieldDescription :id="`${id}-name-hint`">{{ t('templates.nameHint', limits) }}</UiFieldDescription>
      </UiField>
    </form>

    <p v-if="templates.length === 0" class="text-sm text-muted-foreground">{{ t('templates.empty') }}</p>
    <ul v-else :aria-label="t('templates.list')" class="flex flex-col gap-2">
      <li
        v-for="template in templates"
        :key="template.id"
        :data-template="template.id"
        class="flex flex-wrap items-center gap-3 rounded-lg border p-3"
      >
        <span
          class="size-6 shrink-0 rounded-sm border"
          :style="{ background: template.foreground }"
          aria-hidden="true"
        />
        <span class="break-all">{{ template.name }}</span>
        <span v-if="template.logo" class="text-sm text-muted-foreground">{{ t('templates.hasLogo') }}</span>

        <form
          v-if="renaming === template.id"
          class="flex flex-wrap items-end gap-3"
          @submit.prevent="commitRename(template)"
        >
          <UiField class="w-auto">
            <UiFieldLabel :for="`${id}-rename-${template.id}`">
              {{ t('templates.renameLabel', { name: template.name }) }}
            </UiFieldLabel>
            <UiInput :id="`${id}-rename-${template.id}`" v-model="renameTo" autocomplete="off" />
          </UiField>
          <UiButton type="submit">{{ t('templates.renameSave') }}</UiButton>
          <UiButton type="button" variant="ghost" @click="cancelRename(template)">
            {{ t('templates.cancel') }}
          </UiButton>
        </form>
        <div v-else-if="confirming === template.id" class="flex flex-wrap items-center gap-3" role="group">
          <span class="text-sm">{{ t('templates.confirm', { name: template.name }) }}</span>
          <UiButton type="button" variant="destructive" data-action="confirm" @click="remove(template)">
            {{ t('templates.confirmYes') }}
          </UiButton>
          <UiButton type="button" variant="ghost" @click="cancelRemove(template)">
            {{ t('templates.cancel') }}
          </UiButton>
        </div>
        <template v-else>
          <UiButton
            type="button"
            variant="secondary"
            data-action="apply"
            :aria-label="t('templates.applyLabel', { name: template.name })"
            @click="apply(template)"
          >
            {{ t('templates.apply') }}
          </UiButton>
          <UiButton
            type="button"
            variant="ghost"
            data-action="rename"
            :aria-label="t('templates.renameLabelButton', { name: template.name })"
            @click="startRename(template)"
          >
            {{ t('templates.rename') }}
          </UiButton>
          <UiButton
            type="button"
            variant="ghost"
            data-action="remove"
            :aria-label="t('templates.removeLabel', { name: template.name })"
            @click="askRemove(template)"
          >
            {{ t('templates.remove') }}
          </UiButton>
        </template>
      </li>
    </ul>

    <div class="flex flex-wrap items-center gap-3">
      <UiButton type="button" variant="secondary" :disabled="templates.length === 0" @click="exportFile">
        {{ t('templates.export') }}
      </UiButton>
      <UiButton type="button" variant="secondary" :disabled="!available" @click="fileInput?.click()">
        {{ t('templates.import') }}
      </UiButton>
      <!-- Opened by the button above, so it is no second tab stop. -->
      <input
        ref="fileInput"
        type="file"
        accept="application/json,.json"
        class="sr-only"
        tabindex="-1"
        :aria-label="t('templates.importLabel')"
        @change="importFile"
      />
    </div>
    <p class="text-sm text-muted-foreground">{{ t('templates.importHint', limits) }}</p>
    <p class="text-sm text-muted-foreground">
      {{ t('templates.stored', { side: MAX_LOGO_SIDE, max: MAX_TEMPLATES }) }}
    </p>

    <UiAlert v-if="message" role="status">
      <UiAlertDescription>{{ message }}</UiAlertDescription>
    </UiAlert>
    <UiAlert v-if="problem" variant="destructive" role="alert">
      <UiAlertDescription>{{ problem }}</UiAlertDescription>
    </UiAlert>
  </div>
</template>
