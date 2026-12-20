// SPDX-License-Identifier: Apache-2.0

/**
 * Keeps the page URL's fragment in step with the configuration, in both
 * directions.
 *
 * On creation it restores text and style from whatever fragment the page
 * was opened with, so a shared link reproduces the style it was copied
 * from. From then on it keeps the fragment current as either one changes,
 * so the address bar always holds a link to what the page shows right now,
 * with no separate "copy link" step to remember.
 *
 * The address bar is updated with `history.replaceState`, never by
 * assigning `location.hash` and never with `pushState`: both of those add a
 * new entry to the browser's history, which would turn every keystroke into
 * something a "back" press has to undo one at a time. `replaceState` never
 * adds an entry, however often it runs. The debounce on top of it exists
 * only to stop a fast typist from asking the browser to rewrite the address
 * bar on every keystroke; it changes nothing about whether history grows.
 */

import { onScopeDispose, ref, watch, type Ref } from 'vue'

import { decodeFragment, encodeFragment, fragmentLength, type Guided } from '~/utils/url/fragment'
import type { AllFields, Kind } from '~/utils/qr/guided'
import type { Style } from '~/utils/qr/style'

/** The guided half of the state, when the page has one. */
export interface GuidedState {
  kind: Ref<Kind>
  fields: Ref<AllFields>
}

/** What the fragment carries of the guided half: nothing for free text. */
export function guidedOf(state: GuidedState | undefined): Guided | null {
  if (!state || state.kind.value === 'text') return null
  return { kind: state.kind.value, fields: state.fields.value[state.kind.value] }
}

/** How long to wait, after the last change, before the address bar catches up. */
const SYNC_DELAY_MS = 400

export interface UrlFragmentState {
  /** The length of the fragment the current text and style encode to. */
  length: Ref<number>
}

export function useUrlFragment(
  text: Ref<string>,
  style: Ref<Style>,
  guided?: GuidedState,
  /** The fragment the page was opened with, read before the router changed the address. */
  opened?: string,
): UrlFragmentState {
  const restored = decodeFragment(opened ?? currentFragment())
  if (restored) {
    text.value = restored.text
    style.value = restored.style
    if (guided && restored.guided) {
      guided.kind.value = restored.guided.kind
      guided.fields.value[restored.guided.kind] = restored.guided.fields
    }
  }

  const length = ref(fragmentLength(text.value, style.value, guidedOf(guided)))
  let timer: ReturnType<typeof setTimeout> | undefined

  function sync(): void {
    const fragment = encodeFragment(text.value, style.value, guidedOf(guided))
    length.value = fragment.length
    const target = fragment
      ? `${window.location.pathname}${window.location.search}#${fragment}`
      : `${window.location.pathname}${window.location.search}`
    history.replaceState(null, '', target)
  }

  watch(
    [text, style, ...(guided ? [guided.kind, guided.fields] : [])],
    () => {
      clearTimeout(timer)
      timer = setTimeout(sync, SYNC_DELAY_MS)
    },
    { deep: true },
  )

  onScopeDispose(() => clearTimeout(timer))

  return { length }
}

function currentFragment(): string {
  // The build renders the page in Node, where there is no address and so no
  // fragment to restore.
  if (typeof window === 'undefined') return ''
  return window.location.hash.startsWith('#') ? window.location.hash.slice(1) : window.location.hash
}
