<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { phoneHref, type Operator } from '../operator'

// The phone number and the email address of the operator. The phone line is
// left out when no number is set. Shared by the imprint and the privacy page.

defineProps<{ operator: Operator; locale: 'de' | 'en' }>()
</script>

<template>
  <p>
    <template v-if="operator.phone">
      {{ locale === 'de' ? 'Telefon:' : 'Phone:' }}
      <a class="text-accent-text hover:underline" :href="phoneHref(operator.phone)">{{
        operator.phone
      }}</a
      ><br />
    </template>
    {{ locale === 'de' ? 'E-Mail:' : 'Email:' }}
    <a class="text-accent-text hover:underline" :href="`mailto:${operator.email}`">{{
      operator.email
    }}</a>
  </p>
</template>
