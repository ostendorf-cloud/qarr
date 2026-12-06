# qarr

QR codes with your own content, colours and logo, generated in your browser.

## Install

```sh
task setup
```

Installs the pinned toolchain (Go, Node, pnpm, and the lint and release tooling) through `mise`.

## Use

```sh
task build   # builds the frontend, then compiles bin/qarr
bin/qarr
```

The server reads its configuration from the environment; see the Configuration table below.
It serves the embedded single page application on its public listener, and health, readiness
and metrics on a second, metrics listener, never on the public one.

## Configuration

| Variable | Purpose | Default |
| --- | --- | --- |
| `OPERATOR_NAME`, `OPERATOR_STREET`, `OPERATOR_POSTAL_CODE`, `OPERATOR_CITY`, `OPERATOR_EMAIL` | Who runs the instance, named in the imprint and the privacy page. Required: the server refuses to start while one is missing, empty or a placeholder. See "Legal pages" | none |
| `OPERATOR_COUNTRY`, `OPERATOR_PHONE`, `OPERATOR_REPRESENTATIVE`, `OPERATOR_REGISTER`, `OPERATOR_VAT_ID`, `OPERATOR_CONTENT_RESPONSIBLE`, `OPERATOR_DATA_PROTECTION` | Optional operator facts. An empty value leaves its line out of the pages | unset |
| `ADDR` | Address the public HTTP server listens on | `:8080` |
| `METRICS_ADDR` | Address the metrics listener listens on: `/healthz`, `/readyz` and `/metrics` | `:9090` |
| `LOG_LEVEL` | `debug`, `info`, `warn` or `error` | `info` |
| `UMAMI_URL` | Base URL of a Umami instance; page views are reported to it from the server | unset |
| `UMAMI_WEBSITE_ID` | Umami website id (a UUID) | unset |
| `SITE_URL` | Public origin without path: canonical and hreflang links, sitemap and the Umami hostname (its bare host) | `https://qarr.de` |
| `TRUSTED_PROXIES` | Comma separated CIDRs of the proxies in front of qarr; without them, behind a proxy, no view is counted | unset |
| `API_KEYS`, `API_KEYS_FILE` | The API keys, or the path of a file holding them. One key or several, one per line or separated by commas, each at least 32 characters. Not both. See "API" | unset, the API is closed |
| `MCP_TOKENS_FILE` | Path of a file holding the MCP tokens, one line each: `name scope expires sha256`. See "MCP" | unset, the MCP endpoint is closed |
| `MCP_ORIGINS` | Comma separated browser origins (`scheme://host[:port]`) that may call the MCP endpoint | unset, no browser page |
| `UMAMI_TIMEOUT`, `UMAMI_QUEUE_SIZE` | Optional govue settings: post timeout and queue size | `5s`, `256` |
| `LOGOS_DIR` | Directory of preset logo pictures. Not together with a bucket | unset |
| `LOGOS_S3_ENDPOINT` | Base URL of the S3 compatible service. Required with a bucket | unset |
| `LOGOS_S3_BUCKET` | Bucket of preset logo pictures. Setting it selects the bucket source | unset |
| `LOGOS_S3_REGION` | Signing region | `us-east-1` |
| `LOGOS_S3_PREFIX` | Only keys below this prefix are listed | unset |
| `LOGOS_S3_ACCESS_KEY_ID`, `LOGOS_S3_ACCESS_KEY_ID_FILE` | Read-only access key id, or the path of a file holding it. Required with a bucket | unset |
| `LOGOS_S3_SECRET_ACCESS_KEY`, `LOGOS_S3_SECRET_ACCESS_KEY_FILE` | Read-only secret access key, or the path of a file holding it. Required with a bucket | unset |

## Preset logos

- With neither `LOGOS_DIR` nor a bucket set, the page offers upload only and the server says so
  once at startup.
- One source at most. A directory and any `LOGOS_S3_*` setting together stop the start.
- A configured source that cannot be read stops the start with one error.
- The server lists the pictures at `/logos.json` and serves each one at `/logos/<name>` on its own
  origin, never by a redirect. The server keeps the list for 60 seconds, so a picture added to
  the source shows up within a minute. A browser keeps a picture for an hour.
- Served: PNG, JPEG and SVG files of at most 2 MiB, with a plain file name, at the top level of
  the source.
- Prefer the `_FILE` variables for the key pair, so the key stays out of the process environment.

## API

A second surface for scripts. The page never calls it, so every call needs a key.

| Route | Purpose |
| --- | --- |
| `POST /api/v1/codes` | Draws a code from the JSON of the page address (ADR 0002) and answers it as a PNG or an SVG |

- The key goes in the header `Authorization: Bearer <key>`. A key in the query is never read.
- Keys come from `API_KEYS` or the file named by `API_KEYS_FILE`, never both. Prefer the file,
  mounted from a Secret, so the keys stay out of the process environment. A key has at least 32
  characters of printable ASCII with no space, and a key listed twice stops the start. Make one
  with `openssl rand -base64 32`. An invalid list stops the start with an error that names the
  entry and never repeats a key. With neither setting the API is closed.
- A missing and a wrong key get the same `401`. A call over the limit of its key (60 a minute)
  gets `429` with `Retry-After`.
- A call with a missing or a wrong key spends from a budget of 10 a minute per client address.
  A call with a valid key spends nothing from it. Once the budget is empty, every call from that
  address gets `429` with `Retry-After`, a valid key included, until the window has passed. The
  answer depends on the address and never on the key. Behind a reverse proxy set
  `TRUSTED_PROXIES` to that proxy, or every caller shares the address of the proxy and one bad
  caller uses up the budget of all.
- The server keeps the budget of up to 10,000 addresses in memory per pod, in govue's
  `ratelimit` limiter. At the cap it drops the entries that have refilled, and if none has, an
  arbitrary one instead of growing. That can give an address its full budget back early. A
  restart empties it, and N pods allow N times the budget.
- An error has the shape of govue's `api` package:
  `{"error":{"code":"unauthenticated","message":"...","request_id":"..."}}`, with the same id in
  the header `X-Request-Id`. The codes are `unauthenticated` (401), `too_many_requests` (429),
  `not_found` (404), `method_not_allowed` (405), `not_acceptable` (406),
  `unsupported_media_type` (415), `request_too_large` (413), `invalid_argument` (400, a body
  that cannot be read), `internal` (500), and for a refused configuration
  `invalid_fields`, `unsupported_version`, `text_required`, `invalid_configuration` (all 400)
  and `unreadable` (422).
- There is no batch route yet. The page's CSV batch (100 rows) runs in the browser and calls no
  API. A script that needs more draws one code per call.
- The body is `application/json`, at most 64 KiB, for example
  `{"v":1,"text":"https://example.com","style":{"shape":"round","foreground":"#0f766e"}}`.
  A field left out takes the page's default.
- `Accept: image/svg+xml` selects the SVG. `image/png`, `*/*` or no header selects the PNG.
- A guided kind is `"kind"` (`wifi`, `vcard`, `event`, `tel` or `sepa`) with `"fields"`, an object
  of strings, exactly as in the page address. The text is built from the fields, a `text` beside
  them is ignored, and one call draws one format. The text is byte equal to the one the page
  builds from the same fields, apart from the DTSTAMP of an appointment, which is the clock. A
  SEPA code is drawn at error correction level M, as on the page. Example:
  `{"v":1,"kind":"wifi","fields":{"ssid":"Home","security":"WPA","password":"correct horse"}}`.
- Refused with `400`: guided fields the page refuses (`invalid_fields`), a version other than 1,
  an empty text, and a style whose modules do not stand out from the ground (3:1, as on the
  page). The body is the error shape above and never repeats the request. `invalid_fields` adds
  `details`, one entry per refused field with the page's own code and its bound:
  `{"error":{"code":"invalid_fields","details":{"iban":{"code":"ibanChecksum"}}}}`. The codes are
  `required`, `nameRequired`, `control`, `tooLong`, `tooLongBytes`, `tooShort`, `format`,
  `ibanChecksum`, `amountRange`, `endBeforeStart` and `payloadTooBig`. A code that does not read
  back at any error correction level is `422`.
- Both renderers decode their own drawing before answering. The Go and the page renderer cannot
  draw identical bytes, so `internal/qr/testdata/agreement` pins that both read back as the same
  text.
- Keys are stored as SHA-256 digests only and compared in constant time. No key is in a log, a
  metric label or a test fixture. `qarr_api_requests_total` and `qarr_api_request_duration_seconds`
  count the API apart from the page. The codes made and refused, on the API and over MCP, and
  the MCP tool calls are counted too, see the Metrics section of
  [the concept](docs/concepts/qarr.md#metrics).
- Without a key setting a server answers `401` to every API call and says so once at startup.
  With one it says once how many keys it holds, never which.

## MCP

An agent can make codes through the Model Context Protocol at `POST /api/v1/mcp` (ADR 0005). The
endpoint is stateless and answers one JSON body per call. qarr stores nothing: no code, no text, no
token. An agent skill that explains the tools is in [`skills/qarr/SKILL.md`](skills/qarr/SKILL.md).

| Tool | Scope | Purpose |
| --- | --- | --- |
| `list_guided_kinds` | `read` | The guided kinds (`wifi`, `vcard`, `event`, `tel`, `sepa`), their fields and defaults |
| `create_code` | `write` | One code as a PNG or an SVG |
| `create_codes` | `write` | Up to 20 codes in one call, in order, all or nothing |

- The token goes in `Authorization: Bearer <token>`. `write` covers `read`. A missing, an unknown,
  and an expired token get `401`.
- Tokens come from the file named by `MCP_TOKENS_FILE`, mounted from a Secret. A line is
  `name scope expires sha256`, for example `agent write 2027-06-30T00:00:00Z <64 hex digits>`.
  The scope is `read` or `write`, the expiry is RFC 3339 and the hash is the SHA-256 of the whole
  token, `qarr_` included. The server never holds a token, only its hash. Lines starting with `#`
  are comments. A name is 1 to 64 characters of `A-Za-z0-9._-` and is unique. An invalid file
  stops the start with an error that names the line and never repeats a value. Tokens are static:
  edit the file, then restart.
- Mint a token and its line with standard tools. The first line prints the token for you to hand
  to the agent, the second prints the line for the file. The token is not stored anywhere else.

  ```sh
  t="qarr_$(openssl rand -base64 32 | tr '+/' '-_' | tr -d '=\n')"
  echo "token: $t"; echo "line:  agent write 2027-06-30T00:00:00Z $(printf %s "$t" | openssl dgst -sha256 -r | cut -d' ' -f1)"
  ```

- A browser page may call only from an origin in `MCP_ORIGINS`. A request with no `Origin` header
  is not from a page and passes to the token check. Any other origin gets `403`.
- A failed token spends from a budget of the size of the API's (10 a minute per client address,
  then `429`), kept apart from it. An address with an empty budget gets `429` before the token is
  read, a valid token included, as on the API. A valid token may make 60 calls a minute. A call
  of `create_codes` costs one of them. A body holds one JSON-RPC message: an array is refused
  with `400`. Behind a proxy set `TRUSTED_PROXIES`.
- The audit is one log line per call: the token name, the tool and the outcome (`ok`, `ok:<n>`,
  `denied` or `refused:<code>`). A call to an unknown tool and a call with invalid arguments are
  recorded too, as `unknown` or the tool, with `refused:unknown_tool` or
  `refused:invalid_arguments`. It never holds a token, a text or a client address. The server
  refuses to start with tokens at a log level above `info`.
- A refused token leaves one more line when it matches a token of the file: the token name, the
  action `token` and the outcome `refused:expired` or `refused:revoked`. A secret that matches no
  token leaves none. The line is best effort, and the answer to the client does not change.
- A refused code answers the tool error with the code of the API (`invalid_fields`, `text_required`,
  `invalid_configuration`) or one of `unsupported_format`, `no_codes`, `too_many_codes`,
  `invalid_codes` and `permission_denied`. It never repeats the request.
- With no `MCP_TOKENS_FILE` the endpoint answers `401` to every call and says so once at startup.

## Privacy and page view counting

Counting is off unless `UMAMI_URL` and `UMAMI_WEBSITE_ID` are both set. Setting only one stops
the start.

- What you type into a QR code is not sent to the server. The code is drawn in the browser, the
  page makes no request with it, and the page address keeps it in the fragment, which a browser
  never sends. It does stay in the browser, including its history. The guided forms (WiFi,
  contact, appointment, telephone number, SEPA transfer) work the same way: their entries are
  put together in the browser and live in that fragment.
- With preset logos on, the page asks its own origin for the list and for a preset you pick.
  Neither request carries what you typed. A logo you upload stays in the browser.
- With counting on, the server reports one page view to Umami after it served the page.
  Counting needs no script in the browser, sets no cookie and stores nothing on the device.
- Reported: the page as the route pattern (`/de/`, `/en/`, `/de/imprint` and so on), never the
  path or a query string, the origin of the referring site, the browser language, the user agent
  and the client address shortened to its first three bytes (IPv4) or six (IPv6). Umami derives
  country, region and city from the shortened address.
- Not counted: a visitor who sends Do Not Track or Global Privacy Control, prefetch, assets,
  preset logo requests, health and metrics routes, and anything that is not a successful HTML
  page.
- Who runs the Umami instance, how long it keeps the data and the legal basis are the operator's
  statements, not this repository's. The privacy page carries them as the owner's promise, in
  line with the ostendorf.tech texts. Neither the code nor the chart sets them.
- The text lives in the privacy page, `web/src/pages/PrivacyPage.vue`, in German and English.
  The start page only links it, so the two cannot disagree.

## Legal pages

- `/de/imprint`, `/en/imprint`, `/de/privacy` and `/en/privacy` are prerendered with the start
  pages `/de/` and `/en/` by `task web:build`, which then runs `govue-check-legal` on the result.
- `/imprint`, `/privacy`, `/impressum`, `/datenschutz` and `/datenschutzerklaerung` redirect to the
  matching page. `/terms` and `/agb` answer 404: qarr has no terms.
- `/` redirects to the start page of the visitor's language.
- The texts are `web/src/pages/ImprintPage.vue` and `PrivacyPage.vue`. The sitemap origin is
  `ORIGIN` in `web/src/entry-prerender.ts`.
- The operator named on both pages comes from the `OPERATOR_*` variables, never from the source.
  The server writes them into the text of the imprint and the privacy page and into every page's
  head when it starts, so they show without JavaScript. It stops with the name of the variable,
  never its value, when a required one is missing, empty or a placeholder such as `[Name]` or
  `TODO`. Each value has at most 300 characters. The values are public text, not secrets.

## Container

```sh
docker compose up --build
```

Builds the multi-stage `Dockerfile` (frontend, static Go binary, then a minimal non-root
runtime stage with no shell) and serves the app at `http://localhost:8080`. Copy `.env.example`
to `.env` first and fill the five required `OPERATOR_*` values, or compose stops.
The published image is one manifest list for `linux/amd64` and `linux/arm64`.
`docker-compose.yaml` is for local development only; see `charts/qarr/README.md` for a cluster
installation.

## Development

```sh
task setup
task check
```

`task check` runs every lint, build and test target one after another; `task --list` shows them
individually. `task web:build` has to run before `task build` or `task test:go` can compile
`cmd/qarr`, since it embeds the built frontend; `task build` and `task test:go` already declare
that dependency, so running either one through Task is enough.

Releases are driven by [release-me](https://github.com/ostendorf-cloud/release-me): Conventional
Commits decide the version, and merging the release pull request it maintains cuts the release.
`CHANGELOG.md` is generated, never hand edited.

## License

Apache-2.0. See [LICENSE](LICENSE).
