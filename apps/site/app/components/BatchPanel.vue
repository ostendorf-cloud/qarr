<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { startBatch, type Running } from '~/utils/batch/client'
import { readCsvFile, type CsvError, type CsvResult } from '~/utils/batch/csv'
import { BatchError, buildJob, type Failure, type Finished, type Output } from '~/utils/batch/generate'
import { MAX_COLUMNS, MAX_FILE_BYTES, MAX_OUTPUT_BYTES, MAX_ROW_LENGTH, MAX_ROWS } from '~/utils/batch/limits'
import { autoMapping, prepare, type Mapping, type Problem } from '~/utils/batch/mapping'
import { DEFAULT_CODE_MM, MAX_CODE_MM, MIN_CODE_MM, PAGE_NAMES, type PageName } from '~/utils/batch/pdf'
import { SPECS, type Fields, type Kind } from '~/utils/qr/guided'
import { dataURL } from '~/utils/qr/logo'
import type { Style } from '~/utils/qr/style'

// Many codes from a CSV file: the file is read, mapped to the text or the fields of the current
// kind, drawn and decode-checked in a worker, and handed back as a ZIP or a PDF sheet.
// Everything stays in the tab: nothing is uploaded, and the panel keeps nothing between visits.
const props = defineProps<{
  kind: Kind
  /** The guided form on the page: what a field with no column takes. */
  fields: Fields
  /** The style the page draws with. The rule of the kind is applied again when the job is built. */
  qrStyle: Style
}>()

const { t } = useI18n()
const id = useId()

/** The rows of the preview table. */
const PREVIEW_ROWS = 5
/** The problems listed before the rest is only counted. */
const LISTED = 20
/** A select takes no empty value, so "no column" is a word no column index can be. */
const NO_COLUMN = 'none'

type Phase = 'idle' | 'running' | 'done'
type Format = 'zip-png' | 'zip-svg' | 'pdf'

const fileInput = useTemplateRef<HTMLInputElement>('file')
const parsed = shallowRef<CsvResult | null>(null)
const fileName = ref('')
const loadedAt = shallowRef(new Date())
const mapping = ref<Mapping>({ text: 0, fields: {}, label: null })
const kindOfFile = ref<Kind>(props.kind)
const format = ref<Format>('zip-png')
const page = ref<PageName>('A4')
const codeSize = ref(String(DEFAULT_CODE_MM))
const phase = ref<Phase>('idle')
const done = ref(0)
const finished = shallowRef<Finished | null>(null)
const problem = ref('')
let running: Running | null = null

const csv = computed(() => (parsed.value?.ok ? parsed.value : null))

function csvProblem(error: CsvError): string {
  switch (error.code) {
    case 'file-too-large':
      return t('batch.error.fileTooLarge', { size: MAX_FILE_BYTES / 1024 })
    case 'binary':
      return t('batch.error.binary')
    case 'not-utf8':
      return t('batch.error.notUtf8')
    case 'empty':
      return t('batch.error.empty')
    case 'too-many-rows':
      return t('batch.error.tooManyRows', { rows: error.rows ?? 0, max: MAX_ROWS })
    case 'row-too-long':
      return t('batch.error.rowTooLong', { line: error.line ?? 0, max: MAX_ROW_LENGTH })
    case 'too-many-columns':
      return t('batch.error.tooManyColumns', { max: MAX_COLUMNS })
    case 'unterminated-quote':
      return t('batch.error.unterminatedQuote', { line: error.line ?? 0 })
  }
}

async function chooseFile(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return

  reset()
  fileName.value = file.name
  const result = await readCsvFile(file)
  if (!result.ok) {
    problem.value = csvProblem(result.error)
    parsed.value = null
    return
  }
  parsed.value = result
  loadedAt.value = new Date()
  kindOfFile.value = props.kind
  mapping.value = autoMapping(props.kind, result.header)
}

function reset(): void {
  running?.cancel()
  running = null
  phase.value = 'idle'
  finished.value = null
  problem.value = ''
  done.value = 0
}

// A change of kind asks the form of the new kind for its own columns.
watch(
  () => props.kind,
  (kind) => {
    if (!csv.value || kind === kindOfFile.value) return
    kindOfFile.value = kind
    mapping.value = autoMapping(kind, csv.value.header)
    finished.value = null
  },
)

const delimiterName = computed(() => {
  switch (csv.value?.delimiter) {
    case ';':
      return t('batch.delimiter.semicolon')
    case '\t':
      return t('batch.delimiter.tab')
    default:
      return t('batch.delimiter.comma')
  }
})

const columns = computed(() =>
  (csv.value?.header ?? []).map((name, index) => ({
    value: String(index),
    label: t('batch.column', { number: index + 1, name: name === '' ? t('batch.unnamed') : name }),
  })),
)

const specs = computed(() => (props.kind === 'text' ? [] : SPECS[props.kind]))

function column(value: number | null | undefined): string {
  return value === null || value === undefined ? NO_COLUMN : String(value)
}

function setText(value: string): void {
  mapping.value = { ...mapping.value, text: Number(value) }
  finished.value = null
}
function setLabel(value: string): void {
  mapping.value = { ...mapping.value, label: value === NO_COLUMN ? null : Number(value) }
  finished.value = null
}
function setField(key: string, value: string): void {
  mapping.value = {
    ...mapping.value,
    fields: { ...mapping.value.fields, [key]: value === NO_COLUMN ? null : Number(value) },
  }
  finished.value = null
}

const prepared = computed(() =>
  csv.value
    ? prepare(props.kind, csv.value.rows, mapping.value, { fields: props.fields }, loadedAt.value)
    : null,
)

const previewRows = computed(() => prepared.value?.items.slice(0, PREVIEW_ROWS) ?? [])
const listedProblems = computed(() => prepared.value?.problems.slice(0, LISTED) ?? [])
const hiddenProblems = computed(() => Math.max(0, (prepared.value?.problems.length ?? 0) - LISTED))
const hasLabels = computed(() => prepared.value?.items.some((item) => item.label !== '') ?? false)

const size = computed(() => {
  const value = Number(codeSize.value)
  return Number.isInteger(value) && value >= MIN_CODE_MM && value <= MAX_CODE_MM ? value : null
})
const sizeProblem = computed(() =>
  format.value === 'pdf' && size.value === null
    ? t('batch.error.codeSize', { min: MIN_CODE_MM, max: MAX_CODE_MM })
    : '',
)

// A changed choice makes the file of the last run stale.
watch([format, page, codeSize], () => (finished.value = null))

const canStart = computed(
  () => phase.value !== 'running' && (prepared.value?.items.length ?? 0) > 0 && sizeProblem.value === '',
)

function shorten(content: string): string {
  return content.length > 80 ? `${content.slice(0, 80)}…` : content
}

function problemText(item: Problem): string {
  if (item.code === 'empty-text') return t('batch.problem.emptyText')
  return Object.entries(item.errors)
    .map(([key, error]) => {
      const name = props.kind === 'text' ? key : t(`batch.field.${props.kind}.${key}`)
      return `${name}: ${t(`batch.fieldError.${error.code}`, { min: error.min ?? 0, max: error.max ?? 0 })}`
    })
    .join(' ')
}

function failureText(item: Failure): string {
  return t(item.code === 'too-big' ? 'batch.failure.tooBig' : 'batch.failure.notDrawn')
}

function failure(caught: unknown): string {
  if (caught instanceof BatchError) {
    if (caught.code === 'canceled') return t('batch.canceled')
    if (caught.code === 'output-too-large') {
      return t('batch.error.outputTooLarge', { size: MAX_OUTPUT_BYTES / (1024 * 1024) })
    }
    if (caught.code === 'output-failed') return t('batch.error.outputFailed')
    if (caught.code === 'too-many-rows') {
      return t('batch.error.tooManyRows', { rows: prepared.value?.items.length ?? 0, max: MAX_ROWS })
    }
  }
  return t('batch.error.failed')
}

async function start(): Promise<void> {
  if (!prepared.value || !canStart.value) return
  const output: Output =
    format.value === 'pdf'
      ? { kind: 'sheet', page: page.value, codeMm: size.value ?? DEFAULT_CODE_MM }
      : { kind: 'archive', format: format.value === 'zip-svg' ? 'svg' : 'png' }
  // The data URL needs a canvas, so it is made here once and the worker gets the string.
  const logoUrl = format.value === 'zip-svg' && props.qrStyle.logo ? dataURL(props.qrStyle.logo) : null

  reset()
  phase.value = 'running'
  running = startBatch(
    buildJob(props.kind, props.qrStyle, prepared.value.items, output, logoUrl),
    (count) => (done.value = count),
  )
  const mine = running
  try {
    const result = await mine.result
    if (running !== mine) return
    finished.value = result
    phase.value = 'done'
  } catch (caught) {
    if (running !== mine) return
    problem.value = failure(caught)
    phase.value = 'idle'
  } finally {
    if (running === mine) running = null
  }
}

function cancel(): void {
  running?.cancel()
}

// A batch of a panel that is gone has nobody to take its result.
onBeforeUnmount(() => {
  running?.cancel()
  running = null
})

// A plain anchor click inside the tab: the blob is built from memory, never fetched or posted.
function download(): void {
  const file = finished.value?.file
  if (!file) return
  const url = URL.createObjectURL(new Blob([file.bytes as Uint8Array<ArrayBuffer>], { type: file.type }))
  try {
    const link = document.createElement('a')
    link.href = url
    link.download = file.name
    link.click()
  } finally {
    URL.revokeObjectURL(url)
  }
}
</script>

<template>
  <div class="flex flex-col gap-4" data-batch>
    <p class="text-sm text-muted-foreground">{{ t('batch.intro') }}</p>
    <p class="text-sm" data-bound>{{ t('batch.bound', { max: MAX_ROWS, size: MAX_FILE_BYTES / 1024 }) }}</p>

    <div class="flex flex-col items-start gap-2">
      <UiButton type="button" variant="secondary" :disabled="phase === 'running'" @click="fileInput?.click()">
        {{ t('batch.choose') }}
      </UiButton>
      <input
        ref="file"
        type="file"
        accept=".csv,text/csv"
        class="sr-only"
        :aria-label="t('batch.file')"
        :aria-describedby="`${id}-file-hint`"
        tabindex="-1"
        :disabled="phase === 'running'"
        @change="chooseFile"
      />
      <p :id="`${id}-file-hint`" class="text-sm text-muted-foreground">{{ t('batch.fileHint') }}</p>
    </div>

    <UiAlert v-if="problem" variant="destructive" role="alert">
      <UiAlertDescription>{{ problem }}</UiAlertDescription>
    </UiAlert>

    <template v-if="csv && prepared">
      <p class="text-sm text-muted-foreground">
        {{ t('batch.read', { name: fileName, rows: csv.rows.length, delimiter: delimiterName }) }}
      </p>

      <fieldset class="flex flex-col gap-3" :disabled="phase === 'running'">
        <legend class="text-base font-semibold">{{ t('batch.mappingTitle') }}</legend>
        <UiField v-if="kind === 'text'">
          <UiFieldLabel :for="`${id}-text`">{{ t('batch.columnText') }}</UiFieldLabel>
          <UiNativeSelect
            :id="`${id}-text`"
            :model-value="column(mapping.text)"
            @update:model-value="setText(String($event))"
          >
            <UiNativeSelectOption v-for="option in columns" :key="option.value" :value="option.value">
              {{ option.label }}
            </UiNativeSelectOption>
          </UiNativeSelect>
        </UiField>
        <UiField v-for="spec in specs" :key="spec.key">
          <UiFieldLabel :for="`${id}-${spec.key}`">{{ t(`batch.field.${kind}.${spec.key}`) }}</UiFieldLabel>
          <UiNativeSelect
            :id="`${id}-${spec.key}`"
            :model-value="column(mapping.fields[spec.key])"
            @update:model-value="setField(spec.key, String($event))"
          >
            <UiNativeSelectOption :value="NO_COLUMN">{{ t('batch.keep') }}</UiNativeSelectOption>
            <UiNativeSelectOption v-for="option in columns" :key="option.value" :value="option.value">
              {{ option.label }}
            </UiNativeSelectOption>
          </UiNativeSelect>
        </UiField>
        <UiField>
          <UiFieldLabel :for="`${id}-label`">{{ t('batch.columnLabel') }}</UiFieldLabel>
          <UiNativeSelect
            :id="`${id}-label`"
            :model-value="column(mapping.label)"
            :aria-describedby="`${id}-label-hint`"
            @update:model-value="setLabel(String($event))"
          >
            <UiNativeSelectOption :value="NO_COLUMN">{{ t('batch.noColumn') }}</UiNativeSelectOption>
            <UiNativeSelectOption v-for="option in columns" :key="option.value" :value="option.value">
              {{ option.label }}
            </UiNativeSelectOption>
          </UiNativeSelect>
          <UiFieldDescription :id="`${id}-label-hint`">{{ t('batch.labelHint') }}</UiFieldDescription>
        </UiField>
      </fieldset>

      <section class="flex flex-col gap-3" :aria-label="t('batch.previewTitle')">
        <h3 class="text-base font-semibold">{{ t('batch.previewTitle') }}</h3>
        <p role="status" class="text-sm" data-summary>
          {{ t('batch.previewSummary', { ready: prepared.items.length, rows: csv.rows.length }) }}
        </p>
        <div v-if="previewRows.length > 0" class="overflow-x-auto">
          <table class="w-full text-left text-sm">
            <caption class="sr-only">
              {{
                t('batch.previewCaption')
              }}
            </caption>
            <thead>
              <tr>
                <th scope="col" class="pr-3">{{ t('batch.previewLine') }}</th>
                <th v-if="hasLabels" scope="col" class="pr-3">{{ t('batch.previewLabel') }}</th>
                <th scope="col">{{ t('batch.previewContent') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in previewRows" :key="row.line" data-preview-row>
                <td class="pr-3">{{ row.line }}</td>
                <td v-if="hasLabels" class="pr-3">{{ row.label }}</td>
                <td class="break-all">
                  {{ shorten(row.content) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="listedProblems.length > 0">
          <h4 class="text-sm font-semibold text-destructive">{{ t('batch.problemsTitle') }}</h4>
          <ul class="text-sm text-destructive" data-problems>
            <li v-for="item in listedProblems" :key="item.line">
              {{ t('batch.problemLine', { line: item.line, problem: problemText(item) }) }}
            </li>
            <li v-if="hiddenProblems > 0">{{ t('batch.more', { count: hiddenProblems }) }}</li>
          </ul>
        </div>
      </section>

      <fieldset class="flex flex-col gap-3" :disabled="phase === 'running'">
        <legend class="text-base font-semibold">{{ t('batch.outputTitle') }}</legend>
        <UiField>
          <UiFieldLabel :for="`${id}-format`">{{ t('batch.output') }}</UiFieldLabel>
          <UiNativeSelect :id="`${id}-format`" v-model="format">
            <UiNativeSelectOption value="zip-png">{{ t('batch.zipPng') }}</UiNativeSelectOption>
            <UiNativeSelectOption value="zip-svg">{{ t('batch.zipSvg') }}</UiNativeSelectOption>
            <UiNativeSelectOption value="pdf">{{ t('batch.pdf') }}</UiNativeSelectOption>
          </UiNativeSelect>
        </UiField>
        <template v-if="format === 'pdf'">
          <UiField>
            <UiFieldLabel :for="`${id}-page`">{{ t('batch.page') }}</UiFieldLabel>
            <UiNativeSelect :id="`${id}-page`" v-model="page">
              <UiNativeSelectOption v-for="name in PAGE_NAMES" :key="name" :value="name">{{
                name
              }}</UiNativeSelectOption>
            </UiNativeSelect>
          </UiField>
          <UiField>
            <UiFieldLabel :for="`${id}-size`">{{ t('batch.codeSize') }}</UiFieldLabel>
            <UiInput
              :id="`${id}-size`"
              v-model="codeSize"
              type="number"
              inputmode="numeric"
              :min="MIN_CODE_MM"
              :max="MAX_CODE_MM"
              :aria-describedby="`${id}-size-hint`"
              :aria-invalid="sizeProblem !== ''"
            />
            <UiFieldDescription :id="`${id}-size-hint`">
              {{ sizeProblem || t('batch.codeSizeHint', { min: MIN_CODE_MM, max: MAX_CODE_MM }) }}
            </UiFieldDescription>
          </UiField>
        </template>
      </fieldset>

      <div class="flex flex-wrap items-center gap-3">
        <UiButton
          v-if="phase !== 'running'"
          type="button"
          data-action="start"
          :disabled="!canStart"
          @click="start"
        >
          {{ t('batch.start', { count: prepared.items.length }) }}
        </UiButton>
        <template v-else>
          <UiButton type="button" variant="secondary" data-action="cancel" @click="cancel">
            {{ t('batch.cancel') }}
          </UiButton>
          <p role="status" class="text-sm" data-progress>
            {{ t('batch.progress', { done, total: prepared.items.length }) }}
          </p>
        </template>
      </div>
    </template>

    <section v-if="finished" class="flex flex-col gap-3" :aria-label="t('batch.resultTitle')" data-result>
      <p role="status" class="text-sm">
        {{
          finished.file
            ? t('batch.resultSummary', { made: finished.made, failed: finished.failures.length })
            : t('batch.resultNone')
        }}
      </p>
      <div v-if="finished.file">
        <UiButton type="button" data-action="download" @click="download">
          {{ t('batch.download', { name: finished.file.name }) }}
        </UiButton>
      </div>
      <div v-if="finished.failures.length > 0">
        <h4 class="text-sm font-semibold text-destructive">{{ t('batch.failedTitle') }}</h4>
        <ul class="text-sm text-destructive" data-failures>
          <li v-for="item in finished.failures.slice(0, LISTED)" :key="item.line">
            {{ t('batch.problemLine', { line: item.line, problem: failureText(item) }) }}
          </li>
          <li v-if="finished.failures.length > LISTED">
            {{ t('batch.more', { count: finished.failures.length - LISTED }) }}
          </li>
        </ul>
      </div>
      <div v-if="finished.adjusted.length > 0">
        <h4 class="text-sm font-semibold">{{ t('batch.adjustedTitle') }}</h4>
        <ul class="text-sm text-muted-foreground">
          <li v-for="item in finished.adjusted.slice(0, LISTED)" :key="item.line">
            {{ t('batch.adjustedLine', { line: item.line }) }}
          </li>
        </ul>
      </div>
    </section>
  </div>
</template>
