<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { GovueFooter, GovueLegalPage, legalPath, useLanguage } from '@ostendorf-cloud/govue'

// The imprint of qarr, in the govue page shell. Its sections and wording follow
// the ostendorf.tech imprint, which the owner declared the template of all his
// sites. The operator facts are the ones the owner confirmed for all of his
// sites. The contact address info@qarr.de is the owner's to confirm.

const { locale } = useLanguage()
</script>

<template>
  <GovueLegalPage page="imprint">
    <div v-if="locale === 'de'" class="flex flex-col gap-6 text-text">
      <p class="text-text-muted">Rechtlich verbindlich ist die deutsche Fassung.</p>

      <section class="flex flex-col gap-3">
        <p>
          Simon Ostendorf<br />
          Frankenstr. 8<br />
          52070 Aachen
        </p>
      </section>

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold">Kontakt</h2>
        <p>
          Telefon:
          <a class="text-accent-text hover:underline" href="tel:+4915730971784">+49 1573 0971784</a
          ><br />
          E-Mail:
          <a class="text-accent-text hover:underline" href="mailto:info@qarr.de">info@qarr.de</a>
        </p>
      </section>

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold">Umsatzsteuer-ID</h2>
        <p>Umsatzsteuer-Identifikationsnummer gemäß §27a Umsatzsteuergesetz: DE362164357</p>
      </section>

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold">Redaktionell verantwortlich nach § 18 Abs. 2 MStV</h2>
        <p>
          Simon Ostendorf<br />
          Frankenstr. 8<br />
          52070 Aachen
        </p>
      </section>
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

      <section class="flex flex-col gap-3">
        <p>
          Simon Ostendorf<br />
          Frankenstr. 8<br />
          52070 Aachen, Germany
        </p>
      </section>

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold">Contact</h2>
        <p>
          Phone:
          <a class="text-accent-text hover:underline" href="tel:+4915730971784">+49 1573 0971784</a
          ><br />
          Email:
          <a class="text-accent-text hover:underline" href="mailto:info@qarr.de">info@qarr.de</a>
        </p>
      </section>

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold">VAT ID</h2>
        <p>VAT identification number per Section 27a of the German VAT Act: DE362164357</p>
      </section>

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold">
          Editorially responsible under Section 18(2) of the German Interstate Media Treaty (MStV)
        </h2>
        <p>
          Simon Ostendorf<br />
          Frankenstr. 8<br />
          52070 Aachen, Germany
        </p>
      </section>
    </div>
  </GovueLegalPage>
  <GovueFooter :legal="['imprint', 'privacy']" />
</template>
