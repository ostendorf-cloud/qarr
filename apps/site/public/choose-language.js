// SPDX-License-Identifier: Apache-2.0

// The root address has no content. This script sends the visitor to a language: the choice stored by
// the language switch first, then the language of the browser, then German, the default language. Without a script the
// page shows a link for each language. Keep the codes in step with shared/settings.ts.
;(function () {
  try {
    var languages = ['de-DE', 'en-US']
    var target = ''
    try {
      target = window.localStorage.getItem('qarr-locale') || ''
    } catch (error) {
      // Storage can be blocked. The language of the browser decides.
    }
    // Browsers that chose a language before the codes had a region stored de or en.
    if (target === 'de' || target === 'en') {
      target = languages.filter(function (code) {
        return code.slice(0, 2) === target
      })[0]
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
