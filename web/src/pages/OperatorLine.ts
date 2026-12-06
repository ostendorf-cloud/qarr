// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { createTextVNode, defineComponent, type PropType } from 'vue'

import {
  beginToken,
  endToken,
  useOperatorTokens,
  type Operator,
  type OptionalField,
} from '../operator'

// One optional part of the operator block: a line, a paragraph or a section. The prerender
// wraps the slot in the begin and end token of the field, and the server drops the whole span
// when the value is empty. The browser renders the slot when the value is set. With `always`
// the browser renders it either way, for a part that has its own fallback when the value is
// empty. The tokens are text, so they sit between elements and never inside an attribute.
export default defineComponent({
  name: 'OperatorLine',
  props: {
    operator: { type: Object as PropType<Operator>, required: true },
    field: { type: String as PropType<OptionalField>, required: true },
    always: { type: Boolean, default: false },
  },
  setup(props, { slots }) {
    const tokens = useOperatorTokens()
    return () => {
      const content = slots.default?.() ?? []
      if (tokens) {
        return [
          createTextVNode(beginToken(props.field)),
          ...content,
          createTextVNode(endToken(props.field)),
        ]
      }
      return props.always || props.operator[props.field] ? content : []
    }
  },
})
