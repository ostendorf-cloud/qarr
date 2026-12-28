<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import type { AppVersion } from '#ui/app-version'

// The shared footer of the UI library with the name of qarr. The imprint and the privacy policy show
// when the settings of the running image name their addresses, and they are absent otherwise.
const { t } = useI18n()
const settings = useSiteSettings()

// The version of the build. A release links its notes, any other build shows "dev".
const value = process.env.APP_VERSION
const version = computed<AppVersion>(() =>
  !value || value === 'dev'
    ? { kind: 'build', value: 'dev', label: t('appVersion.dev') }
    : {
        kind: 'release',
        value,
        label: t('appVersion.release', { version: value }),
        releaseNotesUrl: `${settings.repositoryUrl}/releases/tag/v${value}`,
      },
)
</script>

<template>
  <CustomSiteFooter
    :version="version"
    :copyright="t('footer.copyright')"
    :repository-url="settings.repositoryUrl"
    :docs-url="settings.docsUrl"
    :imprint-url="settings.imprintUrl"
    :privacy-url="settings.privacyUrl"
    :repository-label="t('footer.repository')"
    :docs-label="t('footer.docs')"
    :imprint-label="t('footer.imprint')"
    :privacy-label="t('footer.privacy')"
    :links-label="t('footer.label')"
    :legal-label="t('footer.legalLabel')"
  >
    <span class="flex items-center gap-2 text-base font-semibold text-foreground">
      <QarrMark />
      {{ t('app.name') }}
    </span>
  </CustomSiteFooter>
</template>
