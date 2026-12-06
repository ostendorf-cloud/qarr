# 0005. The MCP endpoint reads static tokens from a mounted file

## Status

accepted

## Context

- An agent should be able to make QR codes through the Model Context Protocol, without a browser.
- [0001](0001-the-browser-renders-the-api-is-a-second-surface.md) keeps payloads out of every
  server by default and lets the API require a key from every caller.
- qarr stores nothing and has no database. The owner decided on 2026-11-30 that this stays so.
- govue `mcpauth` (v0.14.0 when this was decided) owns the guard: Origin check, bearer parse,
  scope check, failure budget, per token call budget, the audit hook and the refusal hook. It
  needs a `Store` to look a token up by hash.
- The HTTP API keys already arrive as a Secret mounted as a file, read once at start.
- A token must tell who called, so the audit can name a caller without holding a secret.
- govue names two modes for an MCP endpoint: token mode for an app with accounts and anonymous mode
  for an app without. qarr has no accounts, so the frame would put it in anonymous mode. The owner
  decided on 2026-12-01 that qarr stays on tokens (govue `docs/concepts/mcp-access.md`, decision 1).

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
- A token the guard looked up and refused leaves one more line, through `mcpauth.Config.OnRefusal`.
  It has the action `token` and the outcome `refused:revoked` or `refused:expired`, and it names the
  token. The hook does the same work for every reason except `blocked`: it hands the refusal to a
  bounded queue without waiting, so its run time never tells a client which reason applied. A
  refusal with the reason `blocked` is not queued, only counted, and the worker reports the count
  in one warning line. The guard decides `blocked` before any lookup, so the check leaks nothing
  about a token. The owner decided this on 2026-12-06. A worker writes the
  line from the queue. It drops a refusal with an empty token id there, not in the hook. That
  covers an unknown secret, because there is no token to name, and any later refusal that skips
  the lookup. Without that filter a client with no token could fill the log, one line per request.
  The line never holds a token, a hash, a payload text or a client address, and the hook never
  changes the answer to the client.
- The tokens are an exception to the anonymous mode of govue, and this ADR owns the exception.
  qarr has no accounts, yet the HTTP API stays closed without a key, and an open MCP route would
  bypass that. A caller of the MCP endpoint must therefore hold a token, as a caller of the API
  must hold a key.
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
- Negative: the failure budget limits the noise, not the guesses. The 256 bit token is what
  protects the endpoint. Each surface keeps its own budget of the same size, so an address has
  one on the API and one on the MCP endpoint.
- Resolved: `mcpauth` v0.14.0, which this ADR was written against, took from the failure budget
  after the lookup and had no `Peek` before it. An address with an empty budget still got a
  lookup on every request, a wrong or missing token from it got `429` instead of `401`, and a
  correct token from it passed. The HTTP API differed: its gate reads the budget first with
  `Peek` (`TestAPI_gateReadsTheBudgetWithPeek`). The owner accepted the difference on
  2026-11-30 and the follow-up was `Peek` before the lookup in `mcpauth`. The guard does that
  from govue v0.15.0, and v0.16.0 keeps it. An address with an empty budget is answered `429`
  before the token is read, a correct token included, so the endpoint now behaves like the API
  gate. `TestEndpoint_emptyFailureBudget` pins it. A request refused that way reaches the
  refusal hook with the reason `blocked` and no token id. The hook does not queue it, so a run
  of blocked requests cannot push out a revoked or expired line. It only counts it and the worker
  reports the count in one warning line. The owner decided this on 2026-12-06.
- Negative: a bulk call costs one call of the 60 a minute budget of its token, so a token can make
  1200 codes a minute. The cap of 20 per call is what bounds the work.
- Negative: the create tools carry the MCP read only hint, because they change nothing on a server,
  yet they need the `write` scope. A reader token may list the kinds only. The hint tells a client
  that a call is safe to repeat. The scope tells the guard who may spend the server's work.
- Negative: the audit is a log line, so a log level above info drops it. The server refuses to
  start with tokens configured at such a level. A closed endpoint starts at any level.
- Negative: the audit of a refused token is best effort. The queue holds 64 refusals. A full queue
  drops the refusal and counts it, and the worker then logs one warning with the count. A
  `blocked` refusal is never queued, so it takes no slot. It has its own count and warning. A slow
  audit must not slow a request down. A call is refused when its line cannot be written, and a
  refused token is not held to that. A static file cannot mark a token revoked, so `revoked`
  only appears with a store that can. Today an expired token is the refusal that names a token.
- Negative: a secret that no token matches leaves no line. An operator sees a burst of such
  requests in the ingress log and in the failure budget, not in this audit.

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
- The anonymous mode of govue: rejected. It has no token, no revocation and no audit per caller.
  qarr has no accounts, but its HTTP API needs a key, and an open MCP route would be a way around
  that. The exception to the frame is deliberate.
