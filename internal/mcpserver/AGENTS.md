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
- `refusal.go` audits a refused token. `onRefusal` is `mcpauth.Config.OnRefusal`. It skips the
  reason `blocked` and only counts it (`Server.blocked`, one warning line from the worker, owner
  decision of 2026-12-06). The worker reports the `blocked` and `dropped` counts before each line
  and once more when it stops, so a burst without a later refusal is reported at `Close`
  (`TestRefusalHook_blockedCountIsReportedAtClose`). It queues every other refusal without
  waiting and does the same work for them, so it never gets faster or slower for `unknown`.
  `drain` writes the line, and it drops a refusal with an empty `TokenID` there. That covers
  `unknown` and any later reason that skips the lookup. Never filter another reason or an empty
  `TokenID` in the hook. The line has the action `token` and the outcome `refused:<reason>`, with
  the message "mcp token refused". The queue holds 64, a full queue drops and counts. `Close`
  drains the queue and `cmd/qarr` calls it at shutdown. A test calls it before it reads the
  recorder.
  The file store has no revoked state, so a test marks a token revoked in `newFixture`.
  `TestAudit_refusedToken` fails when the line of `revoked` or `expired` is removed.
  `TestRefusalHook_sameWorkForEveryReason` fails when the hook filters unknown, revoked or expired.
  `TestRefusalHook_blockedIsCountedNotQueued` and `TestRefusalHook_blockedRunKeepsTheRevokedLine`
  fail when the hook queues `blocked`.
  The ADR owns the exception of static tokens against the anonymous mode of govue.
- An empty set refuses every call. The call limiter is `ratelimit.New(60, time.Minute, ...)`. A
  bulk call costs one call. `MaxCodes` (20) bounds the work. The budget counts requests, so a
  body that is an array gets `400`: the SDK would run each message of it.
- The body is capped at `maxBody` (128 KiB) twice. `mcpauth.Config.MaxBodyBytes` is the first
  line: the guard reads the body after the token and the call budget, answers `413` with its JSON
  error `request_too_large` and refuses an array with `400`. `oneMessage` and the SDK's
  `MaxRequestBodyBytes` are the second line and stay. A request cannot reach `oneMessage` with
  such a body, so `TestOneMessage_alone` runs it alone and fails when its array check or its cap
  is removed. `TestEndpoint_bodyCap` fails when `MaxBodyBytes` is set below or above `maxBody`
  or is removed. `TestEndpoint_oneMessage` pins the answer of the whole endpoint.
- Both limiters read `Options.Now`, so a test fixes the clock and never waits.
  `TestEndpoint_budgetsFollowTheClock` fails when one reads the wall clock.
- `mcpauth` peeks at the failure budget before it reads the token, like the API's gate. An
  address with an empty budget gets `429` whatever it sends, a correct token included, and costs
  no lookup. A failed token spends one unit after the lookup. The MCP budget is its own
  instance, the same size as the API's. A blocked request reaches `onRefusal` with the reason
  `blocked` and no token id, and the hook counts it without queueing it.
  `TestEndpoint_emptyFailureBudget` fails when a correct token passes from a blocked address. A
  test that needs many refusals sends each from its own address, see `sendRefused`, or the first
  ten block the rest. See the ADR.
- A test makes its token with `crypto/rand` and hashes it. A token literal in a test is wrong.
  Tests use a fake `mcpauth.Recorder`.
  `TestScopes`, `TestEndpoint_origin` and `TestAudit_everyCall` fail when the scope check, the
  Origin option or the audit is removed. `TestAudit_beforeTheBody` fails when the audit moves
  back into a tool body.
- The endpoint sits under `/api/`, so `webapp.NewViews` skips it for the view counter.
- `metrics.go` holds `qarr_mcp_calls_total`. `audited` counts every call before it audits, so an
  unknown tool is counted as `unknown`. `refuse` counts a refusal in `qr.Recorder`,
  `refusalResult` does not: `createCodes` counts each failed code itself. A new tool needs its name
  in the tool set of `NewMetrics`. The tool code never imports Prometheus.
- `skills/qarr/SKILL.md` teaches an agent the tools. A new tool or field changes it in the same PR.
