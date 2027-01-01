# qarr

The site qarr.de: a QR code maker that runs in the browser, built as static files and served by static-server.

- `cmd/qarr-api`, `internal/`: the Go API (`POST /v1/codes`). It reads the JSON of the share link as its body and draws the code in Go. The behavior of the QR logic is the same as in `app/utils/qr`, and the vectors in `apps/site/tests/qr/guided/testdata/vectors.json` and the pictures in `internal/qr/testdata/agreement` hold both together.
- `internal/api/mcp*.go`: the MCP endpoint `POST /v1/mcp`, behind static tokens from a mounted file. It is not in the OpenAPI contract. `skills/qarr/SKILL.md` is the agent skill for its tools. Change the tools and the skill together.
- `api/openapi.yaml`: the contract of the API. `internal/api/openapi.gen.go` is generated from it and never edited.
- `apps/site`: the Nuxt app (`@ostendorf-cloud/ui` layer, `@nuxtjs/i18n`, prerendered). Routes are `/de-DE/` and `/en-US/`. The QR logic is in `app/utils/qr`, the share link in `app/utils/url/fragment.ts`.
- `apps/docs`: the documentation site for docs.qarr.de, a Nuxt app on the `@kirchdev/duxt` layer. Its pages are Markdown in `docs/` (English) and `docs/de/` (German), and its API reference is generated from `api/openapi.yaml`. English is at `/` and German at `/de-DE/`. The footer comes from `@ostendorf-cloud/ui`, which is limited to its custom components, because the layer brings its own theme. Skill `duxt` has the rules.
- `build/site`, `build/docs`: the images on static-server. `build/api`: the image of the API, from scratch. `charts/qarr`: the Helm chart with the three components. `api.ingressHost` gives the API a host of its own, and without it the chart routes `/api` on the host of the site.
- `scripts`, `tests`: Python scripts of the checks, with their tests.
- The share link is the JSON of the settings in the fragment of the address, URI-encoded. Its format is fixed, because old links must open. The logo is never part of it.
- The site stores only `ui-color-mode`, `ui-locale` and the saved templates (`qarr.templates`, `qarr.template-logo.<id>`) in the local storage and sets no cookie.
- The imprint and the privacy page (`apps/site/app/pages`) come from the shared blocks of `@ostendorf-cloud/ui`. The own text is in `apps/site/app/legal/privacy.ts`, all rights reserved (`NOTICE`), and changes with the data the site or the API handles.
- `decisions/` holds the records that bind this code (the browser renders, the share-link format, the batch of at most 100 rows in the browser, the MCP endpoint with static tokens, the host of the API). Read them before you change the QR logic or the fragment.
- Run `task check` before a commit. Commits are Conventional, signed (`-S`) and signed off (`-s`).
