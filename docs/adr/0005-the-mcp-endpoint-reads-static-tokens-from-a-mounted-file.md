# 0005. The MCP endpoint reads static tokens from a mounted file

## Status

proposed

## Context

- An agent should be able to make QR codes through the Model Context Protocol, without a browser.
- [0001](0001-the-browser-renders-the-api-is-a-second-surface.md) keeps payloads out of every
  server by default and lets the API require a key from every caller.
- qarr stores nothing and has no database. The owner decided on 2026-11-30 that this stays so.
- govue `mcpauth` (v0.13.0) owns the guard: Origin check, bearer parse, scope check, failure
  budget, per token call budget and the audit hook. It needs a `Store` to look a token up by hash.
- The HTTP API keys already arrive as a Secret mounted as a file, read once at start.
- A token must tell who called, so the audit can name a caller without holding a secret.

## Decision

We serve the MCP endpoint at `/api/v1/mcp` and read its tokens from a Secret file that the chart
mounts, implementing `mcpauth.Store` read only over that file.

- The file holds one line per token: `name scope expires sha256`. The name is the token id and the
  owner. The hash is SHA-256 of the whole token, prefix `qarr_` included. A secret never enters
  the process.
- The scopes are `read` and `write`, and `write` covers `read`. A line with a past expiry never
  matches. Lookup compares every entry in constant time.
- The tools are `list_guided_kinds`, `create_code` and `create_codes` (at most 20 per call, all or
  nothing). None stores or lists a code.
- The audit is one structured log line per call through `mcpauth.Recorder`. It holds the token
  name, the tool and the outcome, never a token, a payload text or a client address. A receiving
  middleware of the SDK writes it, so a call the SDK refuses before a tool runs is recorded too.
- The protocol layer is the official `github.com/modelcontextprotocol/go-sdk`, stateless, with one
  JSON body per call. A request body holds one JSON-RPC message. An array is refused with `400`
  before the SDK reads it, because the call budget counts requests and the SDK would run every
  message of an array.
- An empty token set refuses every call with `401`. The path sits under `/api/`, so the page view
  counter skips it.

## Consequences

- Positive: no table, no migration and no state beyond the file, which fits "qarr stores nothing".
- Positive: a token is revoked or rotated by editing the Secret and restarting the pods.
- Negative: tokens are static. Nothing mints or revokes at runtime, and `Create` and `Revoke` of the
  store return an error by design. A change needs a restart.
- Negative: `mcpauth` v0.13.0 takes from the failure budget after the lookup and has no `Peek`
  before it. An address with an empty budget still gets a lookup on every request. A wrong or
  missing token from it gets `429` instead of `401`, and a correct token from it passes. The
  budget limits the noise, not the guesses. The 256 bit token is what protects the endpoint. The
  HTTP API differs: its gate reads the budget first with `Peek`, so it refuses even a valid key
  from such an address (`TestAPI_gateReadsTheBudgetWithPeek`). The owner accepted the difference
  on 2026-11-30. Each surface keeps its own budget of the same size, so an address has one on
  the API and one on the MCP endpoint. Follow-up in govue: `Peek` before the lookup in `mcpauth`.
- Negative: a bulk call costs one call of the 60 a minute budget of its token, so a token can make
  1200 codes a minute. The cap of 20 per call is what bounds the work.
- Negative: the create tools carry the MCP read only hint, because they change nothing on a server,
  yet they need the `write` scope. A reader token may list the kinds only. The hint tells a client
  that a call is safe to repeat. The scope tells the guard who may spend the server's work.
- Negative: the audit is a log line, so a log level above info drops it. The server refuses to
  start with tokens configured at such a level. A closed endpoint starts at any level.

## Alternatives

- A token table in a database: rejected. It adds a store, migrations and an admin surface to a
  service that stores nothing.
- One shared key with the HTTP API: rejected. It cannot tell callers apart, so the audit has no
  name and one leak revokes every caller. It also gives a scope-less key to a protocol that needs
  scopes.
- A token as an environment variable: rejected. The environment is readable by more than the
  process, and the chart keeps every secret out of it. A file mounted at mode `0400` is the pattern
  of the API keys.
- A hand written JSON-RPC layer: rejected. The SDK owns the protocol, so qarr does not carry it.
- Session based transport: rejected. No call needs state between two requests.
