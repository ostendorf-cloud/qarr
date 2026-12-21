// SPDX-License-Identifier: Apache-2.0

// The root address has no content. This script sends the visitor to a language: the choice stored by
// the language switch first, then the language of the browser, then English, the default language. Without a script the
// page shows a link for each language. Keep the codes in step with site.ts. The choice of the language switch is stored by qarr.de on its own origin, so this site
// usually reads the language of the browser only.
;(function () {
  try {
    var languages = ['en-US', 'de-DE']
    var target = ''
    try {
      target = window.localStorage.getItem('qarr-locale') || ''
    } catch (error) {
      // Storage can be blocked. The language of the browser decides.
    }
    if (languages.indexOf(target) === -1) {
      target = languages[0]
      var preferred =
        navigator.languages && navigator.languages.length ? navigator.languages : [navigator.language]
      for (var i = 0; i < preferred.length; i++) {
        var tag = String(preferred[i]).toLowerCase()
        var match = languages.filter(function (code) {
          return code.slice(0, 2).toLowerCase() === tag.slice(0, 2)
        })[0]
        if (match) {
          target = match
          break
        }
      }
    }
    // The site may live below a path: the script sits at the root of the site.
    var base = new URL(document.currentScript.src).pathname.replace(/choose-language\.js$/, '')
    window.location.replace(base + target + '/' + window.location.search + window.location.hash)
  } catch (error) {
    // The links on the page still work.
  }
})()
