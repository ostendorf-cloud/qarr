<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import {
  isRequired,
  SPECS,
  type Errors,
  type FieldSpec,
  type Fields,
  type GuidedKind,
} from '~/utils/qr/guided'

// The form of one guided kind, built from its field list. It holds no state of its own except
// which fields the visitor has been at: an error shows only for those, so a form nobody has
// touched is not a form full of mistakes. The entries are never logged and never leave the tab.
const props = defineProps<{
  kind: GuidedKind
  /** What the encoder refuses, by field key. */
  errors: Errors
}>()

const fields = defineModel<Fields>({ required: true })
const { t } = useI18n()
const id = useId()

const touched = reactive<Record<string, boolean>>({})

/** The fields that carry a hint, by `kind.key`. The hint text is `form.hint.<name>`. */
const HINTS: Record<string, string> = {
  'wifi.password': 'wifiPassword',
  'sepa.iban': 'sepaIban',
  'sepa.bic': 'sepaBic',
  'sepa.amount': 'sepaAmount',
  'tel.number': 'telNumber',
  'event.end': 'eventEnd',
}

const specs = computed(() => SPECS[props.kind])

function controlId(spec: FieldSpec): string {
  return `${id}-${spec.key}`
}

function hint(spec: FieldSpec): string | undefined {
  const name = HINTS[`${props.kind}.${spec.key}`]
  return name ? t(`form.hint.${name}`) : undefined
}

function error(spec: FieldSpec): string | undefined {
  const found = props.errors[spec.key]
  if (!found || !touched[spec.key]) return undefined
  return t(`form.error.${found.code}`, { min: found.min ?? 0, max: found.max ?? 0 })
}

/** The ids of the hint and the error of a field, for aria-describedby. */
function describedBy(spec: FieldSpec): string | undefined {
  const ids = [hint(spec) ? `${controlId(spec)}-hint` : '', error(spec) ? `${controlId(spec)}-error` : '']
  return ids.filter(Boolean).join(' ') || undefined
}

function value(spec: FieldSpec): string {
  return fields.value[spec.key] ?? ''
}

/** Every change replaces the whole object: a model tells its parent only when it is reassigned. */
function set(key: string, next: string | number | boolean): void {
  fields.value = { ...fields.value, [key]: String(next) }
}

function required(spec: FieldSpec): boolean {
  return isRequired(spec, fields.value)
}

const allDay = computed(() => fields.value.allDay === 'true')

/**
 * Switching between a day and a moment keeps the date a person already picked: a moment is cut
 * down to its day, a day starts at midnight.
 */
function setAllDay(on: boolean): void {
  const convert = (text: string | undefined): string => {
    if (!text) return ''
    return on ? text.slice(0, 10) : text.length === 10 ? `${text}T00:00` : text
  }
  fields.value = {
    ...fields.value,
    allDay: on ? 'true' : '',
    start: convert(fields.value.start),
    end: convert(fields.value.end),
  }
}

function inputType(spec: FieldSpec): string {
  if (spec.control === 'datetime') return allDay.value ? 'date' : 'datetime-local'
  return spec.control
}
</script>

<template>
  <div class="flex flex-col gap-4">
    <template v-for="spec in specs" :key="spec.key">
      <div v-if="spec.control === 'check'" class="flex items-center gap-2">
        <UiCheckbox
          :id="controlId(spec)"
          :model-value="value(spec) === 'true'"
          @update:model-value="
            (on) =>
              spec.key === 'allDay' ? setAllDay(on === true) : set(spec.key, on === true ? 'true' : '')
          "
        />
        <UiLabel :for="controlId(spec)">{{ t(`form.field.${kind}.${spec.key}`) }}</UiLabel>
      </div>

      <UiField v-else @focusout="touched[spec.key] = true">
        <UiFieldLabel :for="controlId(spec)">{{ t(`form.field.${kind}.${spec.key}`) }}</UiFieldLabel>

        <UiTextarea
          v-if="spec.control === 'textarea'"
          :id="controlId(spec)"
          :model-value="value(spec)"
          :rows="3"
          :required="required(spec)"
          :aria-describedby="describedBy(spec)"
          :aria-invalid="error(spec) ? 'true' : undefined"
          @update:model-value="(next) => set(spec.key, next)"
        />
        <UiNativeSelect
          v-else-if="spec.control === 'select'"
          :id="controlId(spec)"
          :model-value="value(spec)"
          :required="required(spec)"
          :aria-describedby="describedBy(spec)"
          :aria-invalid="error(spec) ? 'true' : undefined"
          @update:model-value="(next) => set(spec.key, String(next))"
        >
          <UiNativeSelectOption v-for="option in spec.options" :key="option" :value="option">
            {{ t(`form.option.${option}`) }}
          </UiNativeSelectOption>
        </UiNativeSelect>
        <UiInput
          v-else
          :id="controlId(spec)"
          :type="inputType(spec)"
          :model-value="value(spec)"
          :placeholder="spec.placeholder"
          :autocomplete="spec.autocomplete"
          :required="required(spec)"
          :aria-describedby="describedBy(spec)"
          :aria-invalid="error(spec) ? 'true' : undefined"
          @update:model-value="(next) => set(spec.key, next)"
        />

        <UiFieldDescription v-if="hint(spec)" :id="`${controlId(spec)}-hint`">{{
          hint(spec)
        }}</UiFieldDescription>
        <UiFieldError v-if="error(spec)" :id="`${controlId(spec)}-error`">{{ error(spec) }}</UiFieldError>
      </UiField>
    </template>
  </div>
</template>
