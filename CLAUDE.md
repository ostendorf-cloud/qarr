# qarr

The site qarr.de: a QR code maker that runs in the browser, built as static files and served by static-server.

- `cmd/qarr-api`, `internal/`: the Go API (`POST /api/v1/codes`). It reads the JSON of the share link as its body and draws the code in Go. The behavior of the QR logic is the same as in `app/utils/qr`, and the vectors in `apps/site/tests/qr/guided/testdata/vectors.json` and the pictures in `internal/qr/testdata/agreement` hold both together.
- `api/openapi.yaml`: the contract of the API. `internal/api/openapi.gen.go` is generated from it and never edited.
- `apps/site`: the Nuxt app (`@ostendorf-cloud/ui` layer, `@nuxtjs/i18n`, prerendered). Routes are `/de-DE/` and `/en-US/`; `/de/` and `/en/` redirect in the browser. The QR logic is in `app/utils/qr`, the share link in `app/utils/url/fragment.ts`.
- `build/site`: the image on static-server. `build/api`: the image of the API, from scratch. `charts/qarr`: the Helm chart with both components.
- `scripts`, `tests`: Python scripts of the checks, with their tests.
- The share link is the JSON of the settings in the fragment of the address, URI-encoded. Its format is fixed, because old links must open. The logo is never part of it.
- The site stores only `ui-color-mode`, `qarr-locale` and the saved templates (`qarr.templates`, `qarr.template-logo.<id>`) in the local storage and sets no cookie. A new storage key goes into `privacy.yaml` in the same change.
- `decisions/` holds the records that bind this code (the browser renders, the share-link format, the batch of at most 100 rows in the browser). Read them before you change the QR logic or the fragment.
- Run `task check` before a commit. Commits are Conventional, signed (`-S`) and signed off (`-s`).
