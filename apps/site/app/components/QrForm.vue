<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ratio } from '~/utils/theme/contrast'
import { KINDS, type AllFields, type Errors, type Kind } from '~/utils/qr/guided'
import { fromFile, LOGO_TYPES, MAX_LOGO_BYTES } from '~/utils/qr/logo'
import { MIN_CONTRAST, type Style } from '~/utils/qr/style'

// The form of the page: the kind of the code, its text or its guided form, the colors, the shape
// and the logo. The data goes up through the models. A picture is read in this tab and never sent
// anywhere. A change of kind is not written here but emitted, so the parent can carry the fields
// over and say what it left behind.
const props = withDefaults(
  defineProps<{
    /** What a guided form refuses, by field key. */
    errors?: Errors
    /** What the last switch of kind left behind, if anything. */
    notice?: { from: Kind; dropped: string[] } | null
    /** True for a SEPA code, which takes no logo: the standard fixes the error correction level. */
    logoBlocked?: boolean
  }>(),
  { errors: () => ({}), notice: null, logoBlocked: false },
)
const emit = defineEmits<{ toText: []; switchKind: [Kind] }>()

const { t } = useI18n()

const kind = defineModel<Kind>('kind', { default: 'text' })
const fields = defineModel<AllFields>('fields', { required: true })
const text = defineModel<string>('text', { default: '' })
// Named qrStyle: Vue reserves a prop named style for its own class and style merging.
const style = defineModel<Style>('qrStyle', { required: true })

const id = useId()

function kindLabel(value: Kind): string {
  return t(`form.kind.${value}`)
}

/** The status line after a switch: the kind that was left and the labels of what stayed behind. */
const droppedText = computed(() => {
  const notice = props.notice
  if (!notice) return ''
  const labels = notice.dropped.map((key) =>
    notice.from === 'text' ? kindLabel('text') : t(`form.field.${notice.from}.${key}`),
  )
  return t('form.switched.dropped', { from: kindLabel(notice.from), fields: labels.join(', ') })
})

function onKindChosen(value: unknown): void {
  const next = String(value)
  if ((KINDS as readonly string[]).includes(next)) emit('switchKind', next as Kind)
}

/** Every change replaces the whole style: a model tells its parent only when it is reassigned. */
function patch(fields: Partial<Style>): void {
  style.value = { ...style.value, ...fields }
}

const shape = computed({
  get: () => style.value.shape,
  set: (value) => patch({ shape: value === 'round' ? 'round' : 'square' }),
})
const foreground = computed({
  get: () => style.value.foreground,
  set: (value) => patch({ foreground: value }),
})
const background = computed({
  get: () => (style.value.background === '' ? '#ffffff' : style.value.background),
  set: (value) => patch({ background: value }),
})
const transparent = computed({
  get: () => style.value.background === '',
  set: (on) => patch({ background: on ? '' : '#ffffff' }),
})

// A low contrast is a state of the form, shown before the preview says the code failed.
const contrast = computed(() => {
  if (style.value.background === '') return null
  const value = ratio(style.value.foreground, style.value.background)
  return Number.isFinite(value) && value < MIN_CONTRAST ? value.toFixed(1) : null
})

const logo = computed(() => style.value.logo)
const logoError = ref('')
const choosingLogo = ref(false)
const logoInput = useTemplateRef<HTMLInputElement>('logoInput')
const maxLogoMiB = MAX_LOGO_BYTES / 1024 / 1024

const fraction = computed({
  get: () => logo.value?.fraction ?? 0.2,
  set: (value) => {
    if (logo.value) patch({ logo: { ...logo.value, fraction: value } })
  },
})
const plate = computed({
  get: () => logo.value?.plate ?? true,
  set: (value) => {
    if (logo.value) patch({ logo: { ...logo.value, plate: value } })
  },
})

async function onLogoChosen(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  logoError.value = ''
  if (!LOGO_TYPES.includes(file.type)) {
    logoError.value = t('form.logo.errorType')
    return
  }
  if (file.size > MAX_LOGO_BYTES) {
    logoError.value = t('form.logo.errorSize', { size: maxLogoMiB })
    return
  }
  choosingLogo.value = true
  try {
    patch({ logo: await fromFile(file, logo.value?.fraction ?? 0.2, true) })
  } catch {
    // The library says what went wrong in English. The page says it in the language of the visitor.
    logoError.value = t('form.logo.errorOther')
  } finally {
    choosingLogo.value = false
  }
}

function removeLogo(): void {
  patch({ logo: null })
  logoError.value = ''
}
</script>

<template>
  <form class="flex flex-col gap-6" @submit.prevent>
    <UiField>
      <UiFieldLabel :for="`${id}-kind`">{{ t('form.kind.label') }}</UiFieldLabel>
      <UiNativeSelect
        :id="`${id}-kind`"
        :model-value="kind"
        :aria-describedby="`${id}-kind-hint`"
        @update:model-value="onKindChosen"
      >
        <UiNativeSelectOption v-for="option in KINDS" :key="option" :value="option">
          {{ kindLabel(option) }}
        </UiNativeSelectOption>
      </UiNativeSelect>
      <UiFieldDescription :id="`${id}-kind-hint`">{{ t('form.kind.hint') }}</UiFieldDescription>
    </UiField>
    <p v-if="notice" role="status" class="text-sm text-muted-foreground">{{ droppedText }}</p>

    <UiField v-if="kind === 'text'">
      <UiFieldLabel :for="`${id}-text`">{{ t('form.text.label') }}</UiFieldLabel>
      <UiTextarea
        :id="`${id}-text`"
        v-model="text"
        :rows="3"
        :placeholder="t('form.text.placeholder')"
        :aria-describedby="`${id}-text-hint`"
        autocomplete="off"
        spellcheck="false"
      />
      <UiFieldDescription :id="`${id}-text-hint`">{{ t('form.text.hint') }}</UiFieldDescription>
    </UiField>
    <div v-else class="flex flex-col gap-4">
      <GuidedFields
        :key="kind"
        :model-value="fields[kind]"
        :kind="kind"
        :errors="errors"
        @update:model-value="(next) => (fields = { ...fields, [kind]: next })"
      />
      <UiButton type="button" variant="secondary" class="w-fit" @click="emit('toText')">
        {{ t('form.guided.toText') }}
      </UiButton>
    </div>

    <div class="flex flex-wrap items-end gap-4">
      <UiField class="w-auto">
        <UiFieldLabel :for="`${id}-fg`">{{ t('form.colors.foreground') }}</UiFieldLabel>
        <UiInput :id="`${id}-fg`" v-model="foreground" type="color" class="h-11 w-16 p-1" />
      </UiField>
      <UiField class="w-auto">
        <UiFieldLabel :for="`${id}-bg`">{{ t('form.colors.background') }}</UiFieldLabel>
        <UiInput
          :id="`${id}-bg`"
          v-model="background"
          type="color"
          class="h-11 w-16 p-1"
          :disabled="transparent"
        />
      </UiField>
      <div class="flex items-center gap-2 pb-2.5">
        <UiCheckbox :id="`${id}-transparent`" v-model="transparent" />
        <UiLabel :for="`${id}-transparent`">{{ t('form.colors.transparent') }}</UiLabel>
      </div>
    </div>
    <UiAlert v-if="contrast" variant="destructive" role="alert">
      <UiAlertDescription>{{ t('form.colors.low', { ratio: contrast }) }}</UiAlertDescription>
    </UiAlert>

    <UiField>
      <UiFieldLabel :for="`${id}-shape`">{{ t('form.shape.label') }}</UiFieldLabel>
      <UiNativeSelect :id="`${id}-shape`" v-model="shape">
        <UiNativeSelectOption value="square">{{ t('form.shape.square') }}</UiNativeSelectOption>
        <UiNativeSelectOption value="round">{{ t('form.shape.round') }}</UiNativeSelectOption>
      </UiNativeSelect>
    </UiField>

    <fieldset class="flex flex-col gap-3 rounded-lg border p-4" :disabled="logoBlocked">
      <legend class="px-1 text-sm font-medium">{{ t('form.logo.title') }}</legend>
      <p class="text-sm text-muted-foreground">{{ t('form.logo.hint') }}</p>
      <p class="text-sm text-muted-foreground">{{ t('form.logo.notShared') }}</p>
      <UiButton
        type="button"
        variant="secondary"
        class="w-fit"
        :disabled="choosingLogo || logoBlocked"
        @click="logoInput?.click()"
      >
        {{ logo ? t('form.logo.replace') : t('form.logo.add') }}
      </UiButton>
      <input
        ref="logoInput"
        type="file"
        accept="image/png,image/jpeg,image/svg+xml"
        class="sr-only"
        :aria-label="t('form.logo.input')"
        tabindex="-1"
        :disabled="choosingLogo || logoBlocked"
        @change="onLogoChosen"
      />
      <p class="text-sm text-muted-foreground">{{ t('form.logo.limit', { size: maxLogoMiB }) }}</p>
      <p v-if="logoBlocked" class="text-sm text-muted-foreground">{{ t('form.logo.sepaBlocked') }}</p>
      <UiAlert v-if="logoError" variant="destructive" role="alert">
        <UiAlertDescription>{{ logoError }}</UiAlertDescription>
      </UiAlert>

      <template v-if="logo">
        <div class="flex flex-col gap-2">
          <UiLabel :for="`${id}-size`">{{ t('form.logo.size') }}</UiLabel>
          <input
            :id="`${id}-size`"
            v-model.number="fraction"
            type="range"
            min="0.08"
            max="0.5"
            step="0.01"
            class="w-full accent-primary"
          />
          <p class="text-sm text-muted-foreground">
            {{ t('form.logo.sizeValue', { percent: Math.round(fraction * 100) }) }}
          </p>
        </div>
        <div class="flex items-center gap-2">
          <UiCheckbox :id="`${id}-plate`" v-model="plate" />
          <UiLabel :for="`${id}-plate`">{{ t('form.logo.plate') }}</UiLabel>
        </div>
        <UiButton type="button" variant="ghost" class="w-fit" @click="removeLogo">
          {{ t('form.logo.remove') }}
        </UiButton>
      </template>
    </fieldset>
  </form>
</template>
