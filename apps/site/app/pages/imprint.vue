<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { operatorPlaceholders } from '#ui/operator'
import { buildHead } from '../../shared/seo'

// The imprint from the shared blocks of the UI library. The operator is a setting of the running
// image: the file server writes the values into the page.
const { t, locale } = useI18n()
const switchLocalePath = useSwitchLocalePath()
const settings = useSiteSettings()

useHead(() =>
  buildHead({
    settings,
    locale: locale.value,
    path: 'imprint',
    title: `${t('imprint.title')} | qarr`,
    description: t('imprint.description'),
  }),
)
</script>

<template>
  <CustomLegalPage
    :title="t('imprint.title')"
    :locale="locale"
    :operator="operatorPlaceholders"
    :missing-label="t('legal.missing')"
    :german-to="switchLocalePath('de-DE')"
  >
    <CustomLegalOperator kind="imprint" :locale="locale" :operator="operatorPlaceholders" />
  </CustomLegalPage>
</template>
