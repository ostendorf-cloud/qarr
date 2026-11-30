# The API

`internal/api` serves `POST /api/v1/codes`, `internal/qr` draws. See
[0001](../../docs/adr/0001-the-browser-renders-the-api-is-a-second-surface.md) and the README
section "API" for the contract.

- Keys come from `API_KEYS` or `API_KEYS_FILE` (`internal/config`), parsed once by
  `api.ParseKeys`: at least 32 printable characters, no duplicate. An error names the entry
  position and never the value. They are SHA-256 digests (`api.NewKeys`), compared in constant
  time over every entry (`Keys.Lookup`). A key is read from `Authorization: Bearer` only.
  Nothing logs, labels or stores a key. The limiter id is the whole digest hex, never a prefix.
- An empty key set refuses every call. A missing and a wrong key answer the same bytes apart
  from `request_id`.
- A test makes its key with `crypto/rand` and only hashes it. A key literal in a test or a
  fixture is wrong.
- The key limit (`NewLimiter`, 60 calls a minute) runs after the key check, per key id, so a
  caller without a key never fills it. A failed key is charged to `NewFailureLimiter` (10 a
  minute, 10,000 addresses) per `clientip` address, only after `Lookup` missed, so a valid key
  never spends it. The gate asks `Peek` first, before `Lookup`: an address with no attempt
  left gets 429 for any key, a valid one included, until the window has passed. Else a failed
  key gets 401. It is govue's `ratelimit.Limiter`: `Peek` reads a bucket without spending or
  creating one, `Take` spends. A call that is not a failure never reaches `Take`.
  `TestAPI_gateReadsTheBudgetWithPeek` fails when the gate spends before `Lookup`.
  `TRUSTED_PROXIES` sets the resolver.
- Every error is govue's `api` envelope through `fail`. A 5xx is logged with the request scoped
  logger first and its cause never reaches the body. The SVG CSP is `default-src 'none'; sandbox`
  and `TestAPI_svgNeedsNoInlineStyle` parses the output to keep it that way.
- No batch route. The page's CSV batch (ADR 0004) runs in the browser and calls no API. The
  API's own batch limit is still open.
- `internal/webapp.NewViews` skips `/api/` for the view counter. A new route goes under that
  prefix.
- `internal/qr` mirrors `web/src/qr`: the contrast floor, the repair loop from level M, the
  round and square modules. It draws no logo. The two encoders pick different modes and masks,
  so the bytes differ. `internal/qr/testdata/agreement` holds configurations and the PNG the
  page draws for each. `web/src/qr/agreement.test.ts` checks the PNG against the page,
  `qr_test.go` decodes it and its own with the same text.
  `QARR_UPDATE_FIXTURES=1 pnpm exec vitest run src/qr/agreement.test.ts` in `web/` rewrites them.
- `internal/qr/guided` ports `web/src/qr/guided` for the five kinds, one text per call. The text
  must be byte equal to the page's for equal fields. `testdata/vectors.json` holds cases the
  page's own `serialize` wrote. `TestAgreement` reads it and so does
  `web/src/qr/guided/agreement.test.ts`. Running that test in `web/` with `QARR_UPDATE_FIXTURES=1`
  rewrites it. A change to a web encoder needs the port and the fixture in the same PR.
- Refused guided fields answer `400 invalid_fields`. `details` maps a field key to
  `{code, min?, max?}`, the page's own codes, and never holds an input value. A SEPA code is held
  at level M (`Config.MaxLevel`), as on the page. The DTSTAMP of an appointment is the clock,
  `qr.ParseAt` takes it for a test.
- `Decode` is told the text is UTF-8. Without that gozxing guesses a charset and misreads mixed
  scripts.
