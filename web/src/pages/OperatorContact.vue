<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { phoneHref, useOperatorTokens, type Operator } from '../operator'
import OperatorLine from './OperatorLine'

// The phone number and the email address of the operator. The phone line is
// left out when no number is set. Shared by the imprint and the privacy page.
// The prerender writes the values as plain text, because a token never sits in
// an attribute. The links appear once the client mounts.

defineProps<{ operator: Operator; locale: 'de' | 'en' }>()

const tokens = useOperatorTokens()
</script>

<template>
  <p>
    <OperatorLine field="phone" :operator="operator">
      {{ locale === 'de' ? 'Telefon:' : 'Phone:' }}
      <template v-if="tokens">{{ operator.phone }}</template>
      <a v-else class="text-accent-text hover:underline" :href="phoneHref(operator.phone ?? '')">{{
        operator.phone
      }}</a><br />
    </OperatorLine>
    {{ locale === 'de' ? 'E-Mail:' : 'Email:' }}
    <template v-if="tokens">{{ operator.email }}</template>
    <a v-else class="text-accent-text hover:underline" :href="`mailto:${operator.email}`">{{
      operator.email
    }}</a>
  </p>
</template>
