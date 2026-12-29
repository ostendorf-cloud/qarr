// SPDX-License-Identifier: Apache-2.0

/**
 * Keeps the page URL's fragment in step with the configuration, in both
 * directions.
 *
 * On creation it restores text and style from whatever fragment the page
 * was opened with, so a shared link reproduces the style it was copied
 * from. From then on it updates the fragment as either one changes, with
 * no separate "copy link" step to remember.
 *
 * The address bar is updated with `history.replaceState`, never by
 * assigning `location.hash` and never with `pushState`: both of those add a
 * new entry to the browser's history, which would turn every keystroke into
 * something a "back" press has to undo one at a time.
 */

import { onScopeDispose, ref, watch, type Ref } from 'vue'
import type { RouterHistory } from 'vue-router'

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

export interface UrlFragmentState {
  /** The length of the fragment the current text and style encode to. */
  length: Ref<number>
}

// WebKit shares a budget of 100 history writes per 30 seconds with navigation.
// Allow short bursts immediately for reloads, then write at most twice a second.
const EDIT_BURST = 8
const EDIT_INTERVAL_MS = 500
const historyWrites = new WeakMap<RouterHistory, { nextWrite: number; flush?: () => void }>()

export function flushPendingUrlFragment(routerHistory: RouterHistory): void {
  historyWrites.get(routerHistory)?.flush?.()
}

export function useUrlFragment(
  routerHistory: RouterHistory,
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
  const writes = historyWrites.get(routerHistory) ?? { nextWrite: -Infinity }
  historyWrites.set(routerHistory, writes)
  let pending: { fragment: string; href: string; timer: ReturnType<typeof setTimeout> } | undefined

  function warnBeforeUnload(event: BeforeUnloadEvent): void {
    // Let the browser offer to stay while the current edit is missing from the URL.
    event.preventDefault()
    event.returnValue = true
  }

  function clearPending(): void {
    if (!pending) return
    clearTimeout(pending.timer)
    pending = undefined
    window.removeEventListener('beforeunload', warnBeforeUnload)
  }

  function write(fragment: string, now: number): void {
    if (currentFragment() === fragment) return
    // Keep the router's copy of this entry current too. Otherwise the next
    // navigation writes the old address back into the entry used by Back.
    const path = routerHistory.location.split('#')[0]
    routerHistory.replace(fragment ? path + '#' + fragment : path)
    writes.nextWrite =
      Math.max(writes.nextWrite, now - (EDIT_BURST - 1) * EDIT_INTERVAL_MS) + EDIT_INTERVAL_MS
  }

  function flush(): void {
    if (!pending) return
    const { fragment, href } = pending
    clearPending()
    // Back or another navigation may already have moved to a different entry.
    if (window.location.href === href) write(fragment, performance.now())
  }

  writes.flush = flush
  onScopeDispose(() => {
    clearPending()
    if (writes.flush === flush) delete writes.flush
  })

  function sync(): void {
    const fragment = encodeFragment(text.value, style.value, guidedOf(guided))
    length.value = fragment.length
    clearPending()
    if (currentFragment() === fragment) return
    const now = performance.now()
    if (now >= writes.nextWrite) {
      write(fragment, now)
      return
    }
    pending = {
      fragment,
      href: window.location.href,
      timer: setTimeout(flush, Math.ceil(writes.nextWrite - now)),
    }
    window.addEventListener('beforeunload', warnBeforeUnload)
  }

  watch([text, style, ...(guided ? [guided.kind, guided.fields] : [])], sync, { deep: true })

  return { length }
}

function currentFragment(): string {
  // The build renders the page in Node, where there is no address and so no
  // fragment to restore.
  if (typeof window === 'undefined') return ''
  return window.location.hash.startsWith('#') ? window.location.hash.slice(1) : window.location.hash
}
