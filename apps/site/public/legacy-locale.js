// SPDX-License-Identifier: Apache-2.0

// The old addresses /de/ and /en/ send the visitor to the new address. The fragment of the address
// never reaches a server, so only the browser can carry it: old share links keep their settings.
;(function () {
  try {
    var target = document.currentScript.getAttribute('data-target')
    if (target) window.location.replace(target + window.location.search + window.location.hash)
  } catch (error) {
    // The link on the page still works.
  }
})()
