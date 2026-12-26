<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The shared footer of the UI library with the name of qarr. The imprint and the privacy policy show
// when the settings of the running image name their addresses, and they are absent otherwise.
const { t } = useI18n()
const settings = useSiteSettings()
</script>

<template>
  <CustomSiteFooter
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
