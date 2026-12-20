// SPDX-License-Identifier: Apache-2.0

// Reads the fragment of the address before the router starts. The router rewrites the address while
// the page starts (the path gets its language and its trailing slash), and a read in the setup of
// the page can find the fragment gone. The share link lives in the fragment, so it is kept here.
export default defineNuxtPlugin({
  name: 'initial-fragment',
  enforce: 'pre',
  setup() {
    const hash = window.location.hash
    // The prerendered page carries an empty value in its payload, so the value is set and not initialized.
    useState<string>('initial-fragment', () => '').value = hash.startsWith('#') ? hash.slice(1) : hash
  },
})
