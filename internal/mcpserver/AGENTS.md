# The MCP endpoint

`internal/mcpserver` serves `POST /api/v1/mcp`. See
[0005](../../docs/adr/0005-the-mcp-endpoint-reads-static-tokens-from-a-mounted-file.md) and the
README section "MCP" for the contract. The guard is govue's `mcpauth`, the protocol is
`github.com/modelcontextprotocol/go-sdk`.

- `server.go` builds the guard and a stateless handler. `serverFor` makes one `mcp.Server` per
  request, and its tools close over the token the guard found.
- `tokens.go` is `mcpauth.Store` over the file `MCP_TOKENS_FILE` names. `ParseTokens` reads
  `name scope expires sha256` lines. An error names the line and never a value. `FindByHash`
  compares every entry in constant time. `Create` and `Revoke` return `ErrReadOnly`. Never call
  `Guard.Mint` or `Guard.Revoke`: the set is static.
- `tools.go` holds the three tools. `guarded` does the scope check, then the call, and hands the
  outcome to `audited`. That receiving middleware writes one audit line for every `tools/call`,
  also one the SDK answered before a body ran (unknown tool, invalid arguments), so `guarded`
  never records. An audit failure becomes the tool error `audit_unavailable`. The action of an
  unknown tool is `unknown`, never the caller's text.
  `draw` goes through `qr.ParseAt` and `qr.Render`, so a rule has one source with the API.
  Error codes come from `api.Classify`.
- `audit.go` is the `LogRecorder`: token name, tool and outcome (`ok`, `ok:<n>`, `denied`,
  `refused:<code>`). It never holds a token, a text or a client address. `New` refuses a logger
  that drops info while tokens exist. A closed endpoint starts at any level.
- `refusal.go` audits a refused token. `onRefusal` is `mcpauth.Config.OnRefusal`. It queues every
  refusal without waiting and does the same work for every reason, so it never gets faster or
  slower for `unknown`. `drain` writes the line, and it drops a refusal with an empty `TokenID`
  there. That covers `unknown` and any later reason that skips the lookup. Never filter by reason
  or in the hook. The line has the action `token` and the outcome `refused:<reason>`, with the
  message "mcp token refused". The queue holds 64, a full queue drops and counts. `Close` drains
  the queue and `cmd/qarr` calls it at shutdown. A test calls it before it reads the recorder.
  The file store has no revoked state, so a test marks a token revoked in `newFixture`.
  `TestAudit_refusedToken` fails when the line of `revoked` or `expired` is removed.
  `TestRefusalHook_sameWorkForEveryReason` fails when the hook filters in the request.
  The ADR owns the exception of static tokens against the anonymous mode of govue.
- An empty set refuses every call. The call limiter is `ratelimit.New(60, time.Minute, ...)`. A
  bulk call costs one call. `MaxCodes` (20) bounds the work. The budget counts requests, so
  `oneMessage` refuses a body that is an array with `400`: the SDK would run each message of it.
  `TestEndpoint_oneMessage` fails when that check is removed. Both limiters read `Options.Now`,
  so a test fixes the clock and never waits. `TestEndpoint_budgetsFollowTheClock` fails when one
  reads the wall clock.
- `mcpauth` takes from the failure budget after the lookup. An address with an empty budget
  still gets a lookup per request: a wrong token gets `429`, a correct one passes. The API's
  gate reads the budget first with `Peek` and refuses even a valid key. That deviation is
  accepted, see the ADR. Follow-up lives in govue. The MCP budget is its own instance, the same
  size as the API's.
- A test makes its token with `crypto/rand` and hashes it. A token literal in a test is wrong.
  Tests use a fake `mcpauth.Recorder`.
  `TestScopes`, `TestEndpoint_origin` and `TestAudit_everyCall` fail when the scope check, the
  Origin option or the audit is removed. `TestAudit_beforeTheBody` fails when the audit moves
  back into a tool body.
- The endpoint sits under `/api/`, so `webapp.NewViews` skips it for the view counter.
- `skills/qarr/SKILL.md` teaches an agent the tools. A new tool or field changes it in the same PR.
