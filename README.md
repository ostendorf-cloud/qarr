<div align="center">

<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/wordmark-dark.svg">
    <img src=".github/assets/wordmark.svg" alt="qarr" height="48">
  </picture>
</h1>

**Make QR codes in your browser, style them, add a logo and download them as PNG, SVG or a PDF sheet**

[![License](https://img.shields.io/badge/license-Apache--2.0-00656e?style=flat-square&labelColor=24292f)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/ostendorf-cloud/qarr/check.yaml?label=CI&style=flat-square&labelColor=24292f)](https://github.com/ostendorf-cloud/qarr/actions/workflows/check.yaml)
[![Scorecard](https://img.shields.io/ossf-scorecard/github.com/ostendorf-cloud/qarr?label=scorecard&style=flat-square&labelColor=24292f&color=00656e)](https://scorecard.dev/viewer/?uri=github.com/ostendorf-cloud/qarr)

**[📚 Documentation](https://docs.qarr.de)** · **[🤝 Contributing](CONTRIBUTING.md)** · **[🔒 Security](SECURITY.md)**

</div>

---

## ✨ What it is

qarr is the site behind qarr.de. You type a text or a link and get a QR code. You pick the shape of the dots and the colors, add a logo and download the code as PNG or SVG. A CSV file turns into one code per row, as a ZIP of PNG or SVG files or as a PDF sheet with cut marks. Besides free text, the page has forms for WiFi, a contact (vCard), an appointment, a telephone number and a SEPA transfer, and builds the text in the format scanners expect. You can save a style as a template in the browser and apply it again later. The site is in German and English.

## 💡 Why use it

- **The content stays in your browser.** The code is drawn on your device. The site has no server that receives your text.
- **A CSV file stays in your browser too.** The file is read and drawn in a tab, at most 100 rows at a time, and never uploaded. Every code is read back before it goes into the ZIP of PNG or SVG files or onto the PDF sheet. A larger file is refused whole.
- **A link carries the whole setup.** The settings and the text are in the part of the address after the `#`. A browser never sends that part to a server. Open the link and you get the same code. The logo is not part of the link.
- **No cookies and no tracking.** The site stores the color mode, the language you chose and the templates you save in the browser. Nothing leaves it.
- **It checks the result.** The page reads the drawn code back and tells you when the colors or the logo make it unreadable.

## 🚀 Quick start

The released image is `ghcr.io/ostendorf-cloud/qarr-site`. It serves the site on port 3000:

```sh
podman run --rm --read-only -p 127.0.0.1:3000:3000 \
  -e STATIC_SERVER_PUBLIC_URL=http://127.0.0.1:3000 \
  ghcr.io/ostendorf-cloud/qarr-site:<version>
```

Open `http://127.0.0.1:3000/de-DE/` or `/en-US/`.

## ⚙️ Settings

The image reads these values when it starts. The same image runs on every host.

| Variable                        | What it sets                                                         |
| ------------------------------- | -------------------------------------------------------------------- |
| `STATIC_SERVER_PUBLIC_URL`      | The address the site is reached at. It becomes the canonical address |
| `STATIC_SERVER_VAR_IMPRINT_URL` | The address of the imprint. The footer shows the link when it is set |
| `STATIC_SERVER_VAR_PRIVACY_URL` | The address of the privacy policy, shown the same way                |
| `STATIC_SERVER_VAR_DOCS_URL`    | The address of the documentation. The header and the footer link it. Empty means no link |
| `STATIC_SERVER_VAR_PRIVACY_SELF_HOSTING` | The privacy page says that the site runs on your own hardware in Germany |
| `STATIC_SERVER_VAR_PRIVACY_HETZNER_HOSTING` | The privacy page says that it runs on a rented server in the European Union |
| `STATIC_SERVER_VAR_PRIVACY_CLOUDFLARE` | The privacy page describes the proxy of Cloudflare |
| `STATIC_SERVER_VAR_PRIVACY_HETZNER_MAIL` | The privacy page says that your mail server runs at Hetzner |
| `STATIC_SERVER_VAR_OPERATOR_*` | The operator: `NAME`, `STREET`, `POSTAL_CODE`, `CITY`, `EMAIL`, `COUNTRY`, `PHONE`, `REPRESENTATIVE`, `REGISTER`, `VAT_ID`, `CONTENT_RESPONSIBLE`, `DATA_PROTECTION`. ASCII only, at most 200 characters |

The site has an imprint at `/imprint/` and a privacy page at `/privacy/`. They show their text when `NAME`, `STREET`, `POSTAL_CODE`, `CITY` and `EMAIL` of the operator are set. The footer links them when `STATIC_SERVER_VAR_IMPRINT_URL` and `STATIC_SERVER_VAR_PRIVACY_URL` are set: operator data alone adds no link. Any non-empty value turns a `PRIVACY_*` setting on, also `false`.

The shared legal texts are all rights reserved (see [NOTICE](NOTICE)) and describe the sites of their author. If you run an instance of your own, set the two addresses to your own pages.

`task up` links the pages of the local site and fills them with a made-up operator. The chart leaves both addresses empty until you set `imprintUrl` and `privacyUrl`. The chart sets the link to the documentation from the host of `docs` or from `docsUrl`. A build without the setting links `https://docs.qarr.de`.

## 📦 Install

The Helm chart is `oci://ghcr.io/ostendorf-cloud/charts/qarr`. It runs the image as user 65532 with a read-only file system and no capabilities. See [the values](charts/qarr/README.md).

The documentation has its own image, `ghcr.io/ostendorf-cloud/qarr-docs`. It reads the same two legal settings as the site and serves on port 3000. The chart deploys it with `docs.enabled` and a host of its own in `docs.ingressHost`.

## 🔌 API

The page calls no API. Scripts that need a code call `qarr-api`, a second service that draws the same codes. Every call needs a key.

| Route                | What it does                                                                     |
| -------------------- | -------------------------------------------------------------------------------- |
| `POST /v1/codes`     | Draws a code from the JSON of a share link and answers it as a PNG or an SVG     |

The API has a host of its own, which the chart sets with `api.ingressHost`, for example `https://api.example.com/v1/codes`. When that value is empty, the chart routes `/api` on the host of the site to the service and strips the prefix, so the address is `https://<host>/api/v1/codes`. Compose and `task dev` publish the service on its own port. The record is [decisions/0005](decisions/0005-the-api-has-a-host-of-its-own.md). The contract is [api/openapi.yaml](api/openapi.yaml).

The example calls the local service of `task up`.

```sh
curl -sS -X POST http://localhost:3301/v1/codes \
  -H "Authorization: Bearer $QARR_KEY" -H "Content-Type: application/json" \
  -H "Accept: image/svg+xml" \
  -d '{"v":1,"text":"https://example.com","style":{"shape":"round","foreground":"#0f766e"}}' \
  -o code.svg
```

The body is the JSON of a share link. It holds `v` (always 1) and either `text` or a guided `kind` (`wifi`, `vcard`, `event`, `tel` or `sepa`) with `fields`, an object of strings. The text of a guided kind is built from its fields, byte for byte as the page builds it. `style` takes `shape` (`square` or `round`), `foreground` and `background`, and a field that is left out takes the default of the page. `Accept: image/svg+xml` gives an SVG. `image/png`, `*/*` or no header gives a PNG. The body is at most 64 KiB. The API reads the drawn code back before it answers and refuses one that does not read.

### Keys

- Make a key with `openssl rand -base64 32`. A key has at least 32 characters of printable ASCII and no space.
- Send it as `Authorization: Bearer <key>`. A key in the query is never read.
- The service keeps SHA-256 digests only and compares them in constant time. A missing key and a wrong key get the same 401.
- Without a key setting the API is closed and answers every call with 401.

### Settings

| Variable                | Default | What it sets                                                                                                  |
| ----------------------- | ------- | ------------------------------------------------------------------------------------------------------------- |
| `QARR_API_KEYS`         |         | Keys separated by commas or line breaks. Use it or the file, never both                                        |
| `QARR_API_KEYS_FILE`    |         | A file with one key per line, for example a mounted Secret. A file without a key leaves the API closed         |
| `QARR_TRUSTED_PROXIES`  |         | CIDRs of the proxies in front of the API. Only they may set `X-Forwarded-For` and `X-Request-ID`               |
| `QARR_LISTEN_ADDR`      | `:8080` | The address of the API and its health endpoints `/healthz` and `/readyz`                                       |
| `QARR_METRICS_ADDR`     | `:9090` | The address of `/metrics`                                                                                      |
| `QARR_LOG_LEVEL`        | `info`  | `debug`, `info`, `warn` or `error`. With MCP tokens it must be `info` or `debug`                               |
| `QARR_MCP_TOKENS_FILE`  |         | A file with one MCP token per line, see [MCP](#mcp). A file without a token leaves `/v1/mcp` closed            |
| `QARR_MCP_ORIGINS`      |         | Browser origins that may call `/v1/mcp`, separated by commas, each as `scheme://host[:port]`                   |

An invalid setting stops the start with an error that names it. An error about a key names the position of the entry and an error about a token names the line. Neither repeats the value.

### Limits

- A key may make 60 calls a minute. The next call gets 429 with `Retry-After`.
- A call with a missing or a wrong key spends from a budget of 10 a minute for the address of the caller. A call with a valid key spends nothing. When the budget is empty, every call from that address gets 429, a valid key included, until a call is back. An IPv6 address counts as its /64.
- The address is the peer of the connection. Behind a proxy, set `QARR_TRUSTED_PROXIES` to it. The service then takes the first address in `X-Forwarded-For` from the right that is not a trusted proxy. Without it every caller has the address of the proxy and one bad caller uses up the budget of all.
- The counts live in the memory of each pod and are never written. An address leaves the memory a minute after its last failed call, and a sweep every 5 seconds removes it, so it stays at most 65 seconds. The table holds at most 10,000 addresses. At the limit the service drops the entries that are full again and, when there are none, an arbitrary one. N pods allow N times the limits and a restart empties them.

### MCP

An agent can make codes through the Model Context Protocol at `POST /v1/mcp`, on the same host as the API. The endpoint is stateless and answers one JSON body per call. qarr stores nothing: no code, no text, no token. An agent skill that explains the tools is [skills/qarr/SKILL.md](skills/qarr/SKILL.md). The record is [decisions/0004](decisions/0004-the-mcp-endpoint-reads-static-tokens-from-a-mounted-file.md).

| Tool                | Scope   | What it does                                                                     |
| ------------------- | ------- | -------------------------------------------------------------------------------- |
| `list_guided_kinds` | `read`  | The guided kinds, their fields, the default style and the limits                 |
| `create_code`       | `write` | One code as a PNG image or an SVG text                                           |
| `create_codes`      | `write` | Up to 20 codes in one call, in order, all or nothing                             |

- Send the token as `Authorization: Bearer <token>`. `write` covers `read`. A missing, an unknown and an expired token get 401. An API key does not open this endpoint and a token does not open `/v1/codes`.
- Tokens come from the file named by `QARR_MCP_TOKENS_FILE`. A line is `name scope expires sha256`, for example `agent write 2027-06-30T00:00:00Z <64 hex digits>`. The scope is `read` or `write`, the expiry is RFC 3339 and the hash is the SHA-256 of the whole token, `qarr_` included. The name is 1 to 64 characters of `A-Za-z0-9._-` and unique. Lines that start with `#` are comments. The service holds hashes only. An invalid file stops the start with an error that names the line. Tokens are static: edit the file and restart. With the chart, `api.mcp.tokensSecret` names the Secret with the entry `mcp-tokens`.
- Mint a token and its line with standard tools. The first line prints the token for the agent, the second the line for the file. The token is kept nowhere else.

  ```sh
  t="qarr_$(openssl rand -base64 32 | tr '+/' '-_' | tr -d '=\n')"
  echo "token: $t"; echo "line:  agent write 2027-06-30T00:00:00Z $(printf %s "$t" | openssl dgst -sha256 -r | cut -d' ' -f1)"
  ```

- A call with an `Origin` header must come from an origin in `QARR_MCP_ORIGINS`, or it gets 403. A call without one is not from a page and goes on to the token check.
- A failed token spends from a budget of 10 a minute for the address, kept apart from the budget of the API. An address with an empty budget gets 429 before the token is read, a valid token included. A valid token may make 60 calls a minute, and a `create_codes` call costs one. A body holds one JSON-RPC message of at most 128 KiB: an array gets 400, a body over the limit 413 and any method but POST 405.
- The audit is one log line per tool call: `msg` "mcp tool call", `audit` true, `token` (the name), `tool` and `outcome` (`ok`, `ok:<n>`, `denied` or `refused:<code>`, with `refused:unknown_tool` and `refused:invalid_arguments` for calls the protocol layer refuses). It holds no token, no hash, no argument, no text and no address. A refused token leaves no line of its own.
- A refused code is a tool error with a JSON text `{code, message, details}`: the codes of the API (`invalid_fields`, `text_required`, `invalid_configuration`, `unsupported_version`, `unreadable`, `invalid_argument`, `internal`) or `unsupported_format`, `no_codes`, `too_many_codes`, `invalid_codes` and `permission_denied`. It never repeats a value of the request.
- With no token file every call gets 401. `qarr_mcp_calls_total` counts the calls by `tool` and `outcome` (`ok`, `denied` or `refused`), and the codes made over MCP count in `qarr_codes_total`.

### Errors

An error is `application/problem+json` with `type` (`about:blank`), `title`, `status`, `code` and `request_id`, the same ID as in the header `X-Request-ID`. An error never repeats the request or a key. A caller branches on `code`:

| Status | `code`                                                                                          |
| ------ | ----------------------------------------------------------------------------------------------- |
| 400    | `invalid_argument` (the body is no JSON object), `unsupported_version`, `text_required`, `invalid_configuration` (a bad style, or colors that do not stand out by 3:1), `invalid_fields` |
| 401    | `unauthenticated`                                                                               |
| 404    | `not_found`                                                                                     |
| 405    | `method_not_allowed`                                                                            |
| 406    | `not_acceptable`                                                                                |
| 413    | `request_too_large`                                                                             |
| 415    | `unsupported_media_type`                                                                        |
| 422    | `unreadable` (no error correction level gives a code that reads back)                           |
| 429    | `too_many_requests`                                                                             |
| 500    | `internal`                                                                                      |

`invalid_fields` adds `fields`, one entry for each refused field, such as `{"iban":{"code":"ibanChecksum"}}`. The field codes are the ones of the page: `required`, `nameRequired`, `control`, `tooLong`, `tooLongBytes`, `tooShort`, `format`, `ibanChecksum`, `amountRange`, `endBeforeStart` and `payloadTooBig`. `tooShort` and `tooLong` carry `min` or `max`.

### Metrics

`/metrics` is on its own port. A label is a route template, a status code, a kind, a format or an error code, never a key or an address.

| Metric                              | Labels            | What it counts                                  |
| ----------------------------------- | ----------------- | ----------------------------------------------- |
| `qarr_api_requests_total`           | `route`, `code`   | Requests by route template and status           |
| `qarr_api_request_duration_seconds` | `route`           | Time to answer, as a histogram                  |
| `qarr_codes_total`                  | `kind`, `format`  | Codes drawn                                     |
| `qarr_codes_refused_total`          | `code`            | Calls refused after the key check, by error code |

The log is JSON on standard output, one line for each request with the method, the route template, the status, the duration and the request ID. It holds no body, no key and no address.

## 🛠️ Development

See [CONTRIBUTING.md](CONTRIBUTING.md). `task dev` serves the site with reload on `http://127.0.0.1:3300/de-DE/`, the API on `http://127.0.0.1:3301` and the documentation on `http://127.0.0.1:3302/de-DE/`. `task dev:docs` serves the documentation alone. `task up` builds the three images and runs them. The API starts closed. Put keys into `.dev/api-keys`, one per line, and run `task up` again.

## 🤝 Contributing

Commits are Conventional Commits, signed and signed off. [CONTRIBUTING.md](CONTRIBUTING.md) has the checks.

## 🔒 Security

Report a vulnerability as [SECURITY.md](SECURITY.md) says.

## 📄 License

Apache-2.0, see [LICENSE](LICENSE). The legal texts are all rights reserved, see [NOTICE](NOTICE).
