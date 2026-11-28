<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { GovueButton, GovueCard, GovueField, GovueInput, GovueSelect } from '@ostendorf-cloud/govue'

import { readCsvFile, type CsvError, type CsvResult } from '../batch/csv'
import { startBatch, type Running } from '../batch/client'
import { BatchError, type Finished, type Output } from '../batch/generate'
import {
  MAX_COLUMNS,
  MAX_FILE_BYTES,
  MAX_OUTPUT_BYTES,
  MAX_ROW_LENGTH,
  MAX_ROWS,
} from '../batch/limits'
import { autoMapping, prepare, type Mapping } from '../batch/mapping'
import { DEFAULT_CODE_MM, MAX_CODE_MM, MIN_CODE_MM, PAGE_NAMES, type PageName } from '../batch/pdf'
import { useQarrText } from '../i18n/messages'
import { SPECS, type Fields, type Kind } from '../qr/guided'
import type { Level } from '../qr/matrix'
import type { Style } from '../qr/style'

const props = defineProps<{
  kind: Kind
  /** The form on the page: what a field with no column takes. */
  fields: Fields
  /** The style the page draws with, SEPA rule applied. */
  qrStyle: Style
  maxLevel: Level
}>()

const { t: text, locale } = useQarrText()
const t = (key: string, named?: Record<string, string | number>): string =>
  text(`batch.${key}`, named)

/** The rows of the preview table. */
const PREVIEW_ROWS = 5
/** The problems listed before the rest is only counted. */
const LISTED = 20

type Phase = 'idle' | 'running' | 'done'

const parsed = shallowRef<CsvResult | null>(null)
const fileName = ref('')
const loadedAt = shallowRef(new Date())
const mapping = ref<Mapping>({ text: 0, fields: {}, label: null })
const kindOfFile = ref<Kind>(props.kind)
const format = ref<'archive' | 'sheet'>('archive')
const page = ref<PageName>('A4')
const codeSize = ref(String(DEFAULT_CODE_MM))
const phase = ref<Phase>('idle')
const done = ref(0)
const finished = shallowRef<Finished | null>(null)
const problem = ref('')
let running: Running | null = null

const limits = {
  max: MAX_ROWS,
  size: MAX_FILE_BYTES / 1024,
}

const csv = computed(() => (parsed.value?.ok ? parsed.value : null))

function csvProblem(error: CsvError): string {
  switch (error.code) {
    case 'file-too-large':
      return t('error.fileTooLarge', { size: MAX_FILE_BYTES / 1024 })
    case 'binary':
      return t('error.binary')
    case 'not-utf8':
      return t('error.notUtf8')
    case 'empty':
      return t('error.empty')
    case 'too-many-rows':
      return t('error.tooManyRows', { rows: error.rows ?? 0, max: MAX_ROWS })
    case 'row-too-long':
      return t('error.rowTooLong', { line: error.line ?? 0, max: MAX_ROW_LENGTH })
    case 'too-many-columns':
      return t('error.tooManyColumns', { max: MAX_COLUMNS })
    case 'unterminated-quote':
      return t('error.unterminatedQuote', { line: error.line ?? 0 })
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
      return t('semicolon')
    case '\t':
      return t('tab')
    default:
      return t('comma')
  }
})

const columnOptions = computed(() =>
  (csv.value?.header ?? []).map((name, index) => ({
    value: String(index),
    label: t('column', { number: index + 1, name: name === '' ? t('unnamed') : name }),
  })),
)
// A select takes no empty value, so "no column" is a word no column index can be.
const NO_COLUMN = 'none'
const optionalColumns = (none: string) => [
  { value: NO_COLUMN, label: none },
  ...columnOptions.value,
]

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

const pageOptions = PAGE_NAMES.map((name) => ({ value: name, label: name }))
const formatOptions = computed(() => [
  { value: 'archive', label: t('archive') },
  { value: 'sheet', label: t('sheet') },
])

const size = computed(() => {
  const value = Number(codeSize.value)
  return Number.isInteger(value) && value >= MIN_CODE_MM && value <= MAX_CODE_MM ? value : null
})
const sizeProblem = computed(() =>
  format.value === 'sheet' && size.value === null
    ? t('error.codeSize', { min: MIN_CODE_MM, max: MAX_CODE_MM })
    : '',
)

const canStart = computed(
  () =>
    phase.value !== 'running' &&
    (prepared.value?.items.length ?? 0) > 0 &&
    sizeProblem.value === '',
)

function failure(caught: unknown): string {
  if (caught instanceof BatchError) {
    if (caught.code === 'cancelled') return t('cancelled')
    if (caught.code === 'output-too-large') {
      return t('error.outputTooLarge', { size: MAX_OUTPUT_BYTES / (1024 * 1024) })
    }
    if (caught.code === 'too-many-rows') {
      return t('error.tooManyRows', { rows: prepared.value?.items.length ?? 0, max: MAX_ROWS })
    }
  }
  return t('error.failed')
}

async function start(): Promise<void> {
  if (!prepared.value || !canStart.value) return
  const output: Output =
    format.value === 'sheet'
      ? { kind: 'sheet', page: page.value, codeMm: size.value ?? DEFAULT_CODE_MM }
      : { kind: 'archive' }

  reset()
  phase.value = 'running'
  running = startBatch(
    {
      items: prepared.value.items,
      style: props.qrStyle,
      maxLevel: props.maxLevel,
      output,
    },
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

function download(): void {
  const file = finished.value?.file
  if (!file) return
  const url = URL.createObjectURL(
    new Blob([file.bytes as Uint8Array<ArrayBuffer>], { type: file.type }),
  )
  const link = document.createElement('a')
  link.href = url
  link.download = file.name
  link.click()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <GovueCard :title="t('title')" as="section" :lang="locale()">
    <div class="flex flex-col gap-4" data-batch>
      <p class="text-sm text-text-muted">{{ t('intro') }}</p>
      <p class="text-sm text-text" data-bound>{{ t('bound', limits) }}</p>

      <div class="flex flex-col gap-1">
        <label for="batch-file" class="text-sm font-medium text-text">{{ t('file') }}</label>
        <input
          id="batch-file"
          type="file"
          accept=".csv,text/csv,text/plain"
          class="text-base text-text"
          aria-describedby="batch-file-hint"
          :disabled="phase === 'running'"
          @change="chooseFile"
        />
        <p id="batch-file-hint" class="text-sm text-text-muted">{{ t('fileHint') }}</p>
      </div>

      <p v-if="problem" role="alert" class="text-sm text-danger-text">{{ problem }}</p>

      <template v-if="csv && prepared">
        <p class="text-sm text-text-muted">
          {{ t('read', { name: fileName, rows: csv.rows.length, delimiter: delimiterName }) }}
        </p>

        <section class="flex flex-col gap-3" :aria-label="t('mappingTitle')">
          <h3 class="text-base font-semibold text-text">{{ t('mappingTitle') }}</h3>
          <GovueField v-if="kind === 'text'" :label="t('columnText')">
            <GovueSelect
              :model-value="column(mapping.text)"
              :options="columnOptions"
              :disabled="phase === 'running'"
              @update:model-value="setText"
            />
          </GovueField>
          <GovueField
            v-for="spec in specs"
            :key="spec.key"
            :label="text(`field.${kind}.${spec.key}`)"
          >
            <GovueSelect
              :model-value="column(mapping.fields[spec.key])"
              :options="optionalColumns(t('keep'))"
              :disabled="phase === 'running'"
              @update:model-value="setField(spec.key, $event)"
            />
          </GovueField>
          <GovueField :label="t('columnLabel')" :hint="t('labelHint')">
            <GovueSelect
              :model-value="column(mapping.label)"
              :options="optionalColumns(t('noColumn'))"
              :disabled="phase === 'running'"
              @update:model-value="setLabel"
            />
          </GovueField>
        </section>

        <section class="flex flex-col gap-3" :aria-label="t('previewTitle')">
          <h3 class="text-base font-semibold text-text">{{ t('previewTitle') }}</h3>
          <p role="status" class="text-sm text-text" data-summary>
            {{ t('previewSummary', { ready: prepared.items.length, rows: csv.rows.length }) }}
          </p>
          <div v-if="previewRows.length > 0" class="overflow-x-auto">
            <table class="w-full text-left text-sm text-text">
              <caption class="sr-only">
                {{
                  t('previewCaption')
                }}
              </caption>
              <thead>
                <tr>
                  <th scope="col" class="pr-3">{{ t('previewLine') }}</th>
                  <th v-if="hasLabels" scope="col" class="pr-3">{{ t('previewLabel') }}</th>
                  <th scope="col">{{ t('previewContent') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in previewRows" :key="row.line" data-preview-row>
                  <td class="pr-3">{{ row.line }}</td>
                  <td v-if="hasLabels" class="pr-3">{{ row.label }}</td>
                  <td class="break-all">
                    {{ row.content.length > 80 ? `${row.content.slice(0, 80)}...` : row.content }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-if="listedProblems.length > 0">
            <h4 class="text-sm font-semibold text-danger-text">{{ t('problemsTitle') }}</h4>
            <ul class="text-sm text-danger-text" data-problems>
              <li v-for="item in listedProblems" :key="item.line">
                {{ t('problemLine', { line: item.line, problem: item.problem }) }}
              </li>
              <li v-if="hiddenProblems > 0">{{ t('more', { count: hiddenProblems }) }}</li>
            </ul>
          </div>
        </section>

        <section class="flex flex-col gap-3" :aria-label="t('outputTitle')">
          <h3 class="text-base font-semibold text-text">{{ t('outputTitle') }}</h3>
          <GovueField :label="t('output')">
            <GovueSelect
              :model-value="format"
              :options="formatOptions"
              @update:model-value="
                (value: string) => {
                  format = value === 'sheet' ? 'sheet' : 'archive'
                  finished = null
                }
              "
            />
          </GovueField>
          <template v-if="format === 'sheet'">
            <GovueField :label="t('page')">
              <GovueSelect
                :model-value="page"
                :options="pageOptions"
                @update:model-value="
                  (value: string) => {
                    page = value as PageName
                    finished = null
                  }
                "
              />
            </GovueField>
            <GovueField
              :label="t('codeSize')"
              :hint="t('codeSizeHint', { min: MIN_CODE_MM, max: MAX_CODE_MM })"
              :error="sizeProblem || undefined"
            >
              <GovueInput v-model="codeSize" type="number" inputmode="numeric" />
            </GovueField>
          </template>
        </section>

        <div class="flex flex-wrap items-center gap-3">
          <GovueButton
            v-if="phase !== 'running'"
            type="button"
            variant="primary"
            data-action="start"
            :disabled="!canStart"
            @click="start"
          >
            {{ t('start', { count: prepared.items.length }) }}
          </GovueButton>
          <template v-else>
            <GovueButton type="button" variant="secondary" data-action="cancel" @click="cancel">
              {{ t('cancel') }}
            </GovueButton>
            <p role="status" class="text-sm text-text" data-progress>
              {{ t('progress', { done, total: prepared.items.length }) }}
            </p>
          </template>
        </div>
      </template>

      <section v-if="finished" class="flex flex-col gap-3" data-result>
        <p role="status" class="text-sm text-text">
          {{
            finished.file
              ? t('resultSummary', { made: finished.made, failed: finished.failures.length })
              : t('resultNone')
          }}
        </p>
        <div v-if="finished.file">
          <GovueButton type="button" variant="primary" data-action="download" @click="download">
            {{ t('download', { name: finished.file.name }) }}
          </GovueButton>
        </div>
        <div v-if="finished.failures.length > 0">
          <h4 class="text-sm font-semibold text-danger-text">{{ t('failedTitle') }}</h4>
          <ul class="text-sm text-danger-text" data-failures>
            <li v-for="item in finished.failures.slice(0, LISTED)" :key="item.line">
              {{ t('problemLine', { line: item.line, problem: item.problem }) }}
            </li>
            <li v-if="finished.failures.length > LISTED">
              {{ t('more', { count: finished.failures.length - LISTED }) }}
            </li>
          </ul>
        </div>
        <div v-if="finished.adjusted.length > 0">
          <h4 class="text-sm font-semibold text-text">{{ t('adjustedTitle') }}</h4>
          <ul class="text-sm text-text-muted">
            <li v-for="item in finished.adjusted.slice(0, LISTED)" :key="item.line">
              {{ t('problemLine', { line: item.line, problem: item.notes.join(', ') }) }}
            </li>
          </ul>
        </div>
      </section>
    </div>
  </GovueCard>
</template>
