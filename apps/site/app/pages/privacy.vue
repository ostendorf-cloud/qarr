<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import {
  cloudflarePlaceholder,
  hetznerHostingPlaceholder,
  hetznerMailPlaceholder,
  operatorPlaceholders,
  selfHostingPlaceholder,
} from '#ui/operator'
import { buildHead } from '../../shared/seo'
import type { LocaleCode } from '../../shared/settings'
import { privacyText } from '~/legal/privacy'

// The privacy policy: the shared blocks of the UI library and the own sections of qarr, whose text
// is in app/legal/privacy.ts.
const { t, locale } = useI18n()
const switchLocalePath = useSwitchLocalePath()
const settings = useSiteSettings()
const text = computed(() => privacyText[locale.value as LocaleCode])

useHead(() =>
  buildHead({
    settings,
    locale: locale.value,
    path: 'privacy',
    title: `${t('privacy.title')} | qarr`,
    description: t('privacy.description'),
  }),
)
</script>

<template>
  <CustomLegalPage
    :title="t('privacy.title')"
    :locale="locale"
    :operator="operatorPlaceholders"
    :missing-label="t('legal.missing')"
    :german-to="switchLocalePath('de-DE')"
  >
    <LegalHosting
      :locale="locale"
      :self-hosting="selfHostingPlaceholder"
      :hetzner-hosting="hetznerHostingPlaceholder"
    />
    <LegalCloudflare :locale="locale" :cloudflare="cloudflarePlaceholder" />
    <LegalController :locale="locale" :operator="operatorPlaceholders" />
    <LegalRights :locale="locale" />
    <LegalEncryption :locale="locale" :cloudflare="cloudflarePlaceholder" />
    <section id="qr-codes" :lang="locale" class="flex flex-col gap-3">
      <h2 class="text-xl font-semibold">{{ text.generator.heading }}</h2>
      <p v-for="paragraph in text.generator.paragraphs" :key="paragraph">{{ paragraph }}</p>
    </section>
    <LegalLocalStorage :locale="locale">
      <p v-for="paragraph in text.storage" :key="paragraph">{{ paragraph }}</p>
    </LegalLocalStorage>
    <LegalServerLogs
      :locale="locale"
      :self-hosting="selfHostingPlaceholder"
      :hetzner-hosting="hetznerHostingPlaceholder"
    />
    <section id="api" :lang="locale" class="flex flex-col gap-3">
      <h2 class="text-xl font-semibold">{{ text.api.heading }}</h2>
      <p v-for="paragraph in text.api.paragraphs" :key="paragraph">{{ paragraph }}</p>
    </section>
    <LegalContact :locale="locale" :hetzner-mail="hetznerMailPlaceholder" />
  </CustomLegalPage>
</template>
