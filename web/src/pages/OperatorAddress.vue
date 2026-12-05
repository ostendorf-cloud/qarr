<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { computed } from 'vue'

import { addressLines, type Operator } from '../operator'

// The name and the postal address of the operator, one line each. Shared by
// the imprint and the privacy page, so neither holds an operator fact itself.

const props = defineProps<{ operator: Operator }>()

const lines = computed(() => [props.operator.name, ...addressLines(props.operator)])
</script>

<template>
  <p>
    <template v-for="(line, index) in lines" :key="index">
      {{ line }}<br v-if="index < lines.length - 1" />
    </template>
  </p>
</template>
