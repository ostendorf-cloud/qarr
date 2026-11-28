# The API

`internal/api` serves `POST /api/v1/codes`, `internal/qr` draws. See
[0001](../../docs/adr/0001-the-browser-renders-the-api-is-a-second-surface.md) and the README
section "API" for the contract.

- Keys are SHA-256 digests (`api.NewKeys`), compared in constant time over every entry
  (`Keys.Lookup`). A key is read from `Authorization: Bearer` only. Nothing logs, labels or
  stores a key or a digest, the limiter and the logs use an eight digit id of the digest.
- An empty key set refuses every call. A missing and a wrong key answer the same bytes.
- A test makes its key with `crypto/rand` and only hashes it. A key literal in a test or a
  fixture is wrong.
- The limit (`NewLimiter`, 60 calls a minute) runs after the key check, per key id, so a caller
  without a key never fills the limiter. Failed attempts are not limited yet.
- No batch route. The page's CSV batch (ADR 0004) runs in the browser and calls no API. The
  API's own batch limit is still open.
- `internal/webapp.NewViews` skips `/api/` for the view counter. A new route goes under that
  prefix.
- `internal/qr` mirrors `web/src/qr` for free text only: the contrast floor, the repair loop
  from level M, the round and square modules. It draws no logo and no guided kind. The two
  encoders pick different modes and masks, so the bytes differ. `internal/qr/testdata/agreement`
  holds configurations and the PNG the page draws for each. `web/src/qr/agreement.test.ts` checks
  the PNG against the page, `qr_test.go` decodes it and its own with the same text.
  `QARR_UPDATE_FIXTURES=1 pnpm exec vitest run src/qr/agreement.test.ts` in `web/` rewrites them.
- `Decode` is told the text is UTF-8. Without that gozxing guesses a charset and misreads mixed
  scripts.
