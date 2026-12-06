<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import type { Operator } from '../operator'
import OperatorLine from './OperatorLine'

// The name and the postal address of the operator, one line each. Shared by
// the imprint and the privacy page, so neither holds an operator fact itself.
// The prerender renders tokens in place of the values, see operator.ts.

defineProps<{ operator: Operator }>()
</script>

<template>
  <p>
    {{ operator.name }}<br />
    {{ operator.street }}<br />
    {{ operator.postalCode }} {{ operator.city }}
    <OperatorLine field="country" :operator="operator"><br />{{ operator.country }}</OperatorLine>
  </p>
</template>
