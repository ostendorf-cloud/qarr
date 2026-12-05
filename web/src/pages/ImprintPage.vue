<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { GovueFooter, GovueLegalPage, legalPath, useLanguage } from '@ostendorf-cloud/govue'

import { readOperator } from '../operator'
import OperatorAddress from './OperatorAddress.vue'
import OperatorContact from './OperatorContact.vue'

// The imprint of qarr, in the govue page shell. Its sections and wording follow
// the ostendorf.tech imprint, which the owner declared the template of all his
// sites. The operator is no part of this file: the deployment supplies it and
// the server writes it into the page, see operator.ts. The prerender has no
// operator, so the sections that name one render in the browser. A value the
// deployment leaves out leaves its line or section out.

const { locale } = useLanguage()
const operator = readOperator()
</script>

<template>
  <GovueLegalPage page="imprint">
    <div v-if="locale === 'de'" class="flex flex-col gap-6 text-text">
      <p class="text-text-muted">Rechtlich verbindlich ist die deutsche Fassung.</p>

      <template v-if="operator">
        <section class="flex flex-col gap-3">
          <OperatorAddress :operator="operator" />
          <p v-if="operator.representative">Vertreten durch: {{ operator.representative }}</p>
          <p v-if="operator.register">Registereintrag: {{ operator.register }}</p>
        </section>

        <section class="flex flex-col gap-3">
          <h2 class="text-xl font-semibold">Kontakt</h2>
          <OperatorContact :operator="operator" locale="de" />
        </section>

        <section v-if="operator.vatId" class="flex flex-col gap-3">
          <h2 class="text-xl font-semibold">Umsatzsteuer-ID</h2>
          <p>
            Umsatzsteuer-Identifikationsnummer gemäß §27a Umsatzsteuergesetz: {{ operator.vatId }}
          </p>
        </section>

        <section class="flex flex-col gap-3">
          <h2 class="text-xl font-semibold">Redaktionell verantwortlich nach § 18 Abs. 2 MStV</h2>
          <p v-if="operator.contentResponsible">{{ operator.contentResponsible }}</p>
          <OperatorAddress v-else :operator="operator" />
        </section>
      </template>
    </div>

    <div v-else class="flex flex-col gap-6 text-text">
      <p class="text-text-muted">
        This English text is a convenience translation. The German version is the legally binding
        one.
        <a
          class="text-accent-text hover:underline"
          :href="legalPath('imprint', 'de')"
          lang="de"
          hreflang="de"
          >View the German version</a
        >
      </p>

      <template v-if="operator">
        <section class="flex flex-col gap-3">
          <OperatorAddress :operator="operator" />
          <p v-if="operator.representative">Represented by: {{ operator.representative }}</p>
          <p v-if="operator.register">Register entry: {{ operator.register }}</p>
        </section>

        <section class="flex flex-col gap-3">
          <h2 class="text-xl font-semibold">Contact</h2>
          <OperatorContact :operator="operator" locale="en" />
        </section>

        <section v-if="operator.vatId" class="flex flex-col gap-3">
          <h2 class="text-xl font-semibold">VAT ID</h2>
          <p>
            VAT identification number per Section 27a of the German VAT Act: {{ operator.vatId }}
          </p>
        </section>

        <section class="flex flex-col gap-3">
          <h2 class="text-xl font-semibold">
            Editorially responsible under Section 18(2) of the German Interstate Media Treaty (MStV)
          </h2>
          <p v-if="operator.contentResponsible">{{ operator.contentResponsible }}</p>
          <OperatorAddress v-else :operator="operator" />
        </section>
      </template>
    </div>
  </GovueLegalPage>
  <GovueFooter :legal="['imprint', 'privacy']" />
</template>
