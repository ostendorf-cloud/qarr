<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { GovueFooter, GovueLegalPage, legalPath, useLanguage } from '@ostendorf-cloud/govue'

import { useOperator } from '../operator'
import OperatorAddress from './OperatorAddress.vue'
import OperatorContact from './OperatorContact.vue'
import OperatorLine from './OperatorLine'

// The imprint of qarr, in the govue page shell. Its sections and wording follow
// the ostendorf.tech imprint, which the owner declared the template of all his
// sites. The operator is no part of this file: the deployment supplies it and
// the server writes it into the page, see operator.ts. The prerender writes
// tokens, the server fills them at start, and the browser renders the values.
// A value the deployment leaves out leaves its line or section out. The
// editorial section is the one exception: tokens cannot say "else the
// address", so the prerender drops it with an empty value and the browser
// shows the operator address there.

const { locale } = useLanguage()
const operator = useOperator()
</script>

<template>
  <GovueLegalPage page="imprint">
    <div v-if="locale === 'de'" class="flex flex-col gap-6 text-text">
      <p class="text-text-muted">Rechtlich verbindlich ist die deutsche Fassung.</p>

      <template v-if="operator">
        <section class="flex flex-col gap-3">
          <OperatorAddress :operator="operator" />
          <OperatorLine field="representative" :operator="operator"
            ><p>Vertreten durch: {{ operator.representative }}</p></OperatorLine
          >
          <OperatorLine field="register" :operator="operator"
            ><p>Registereintrag: {{ operator.register }}</p></OperatorLine
          >
        </section>

        <section class="flex flex-col gap-3">
          <h2 class="text-xl font-semibold">Kontakt</h2>
          <OperatorContact :operator="operator" locale="de" />
        </section>

        <OperatorLine field="vatId" :operator="operator">
          <section class="flex flex-col gap-3">
            <h2 class="text-xl font-semibold">Umsatzsteuer-ID</h2>
            <p>
              Umsatzsteuer-Identifikationsnummer gemäß §27a Umsatzsteuergesetz:
              {{ operator.vatId }}
            </p>
          </section>
        </OperatorLine>

        <OperatorLine field="contentResponsible" :operator="operator" always>
          <section class="flex flex-col gap-3">
            <h2 class="text-xl font-semibold">Redaktionell verantwortlich nach § 18 Abs. 2 MStV</h2>
            <p v-if="operator.contentResponsible">{{ operator.contentResponsible }}</p>
            <OperatorAddress v-else :operator="operator" />
          </section>
        </OperatorLine>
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
          <OperatorLine field="representative" :operator="operator"
            ><p>Represented by: {{ operator.representative }}</p></OperatorLine
          >
          <OperatorLine field="register" :operator="operator"
            ><p>Register entry: {{ operator.register }}</p></OperatorLine
          >
        </section>

        <section class="flex flex-col gap-3">
          <h2 class="text-xl font-semibold">Contact</h2>
          <OperatorContact :operator="operator" locale="en" />
        </section>

        <OperatorLine field="vatId" :operator="operator">
          <section class="flex flex-col gap-3">
            <h2 class="text-xl font-semibold">VAT ID</h2>
            <p>
              VAT identification number per Section 27a of the German VAT Act:
              {{ operator.vatId }}
            </p>
          </section>
        </OperatorLine>

        <OperatorLine field="contentResponsible" :operator="operator" always>
          <section class="flex flex-col gap-3">
            <h2 class="text-xl font-semibold">
              Editorially responsible under Section 18(2) of the German Interstate Media Treaty
              (MStV)
            </h2>
            <p v-if="operator.contentResponsible">{{ operator.contentResponsible }}</p>
            <OperatorAddress v-else :operator="operator" />
          </section>
        </OperatorLine>
      </template>
    </div>
  </GovueLegalPage>
  <GovueFooter :legal="['imprint', 'privacy']" />
</template>
