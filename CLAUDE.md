# qarr

The site qarr.de: a QR code maker that runs in the browser, built as static files and served by static-server.

- `apps/site`: the Nuxt app (`@ostendorf-cloud/ui` layer, `@nuxtjs/i18n`, prerendered). Routes are `/de/` and `/en/`. The QR logic is in `app/utils/qr`, the share link in `app/utils/url/fragment.ts`.
- `build/site`: the image on static-server. `charts/qarr`: the Helm chart.
- `scripts`, `tests`: Python scripts of the checks, with their tests.
- The share link is the JSON of the settings in the fragment of the address, URI-encoded. Its format is fixed, because old links must open. The logo is never part of it.
- The site stores only `ui-color-mode`, `qarr-locale` and the saved templates (`qarr.templates`, `qarr.template-logo.<id>`) in the local storage and sets no cookie. A new storage key goes into `privacy.yaml` in the same change.
- `decisions/` holds the records that bind this code (the browser renders, the share-link format, the batch of at most 100 rows in the browser). Read them before you change the QR logic or the fragment.
- Run `task check` before a commit. Commits are Conventional, signed (`-S`) and signed off (`-s`).
