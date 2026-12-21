---
status: accepted
date: 2026-12-21
---

# 0004. The MCP endpoint reads static tokens from a mounted file

## Context

- An agent should make codes through the Model Context Protocol, without a browser.
- [0001](0001-the-browser-renders-the-api-is-a-second-surface.md) lets the API require a key from every caller. qarr stores nothing and has no database.
- A token must tell who called, so the audit can name a caller without holding a secret.
- The API keys already arrive as a Secret mounted as a file.
- The API has the failure budget, the call limit, the client address and the request ID, all unexported in `internal/api`.

## Options

- A shared guard library plus the official Go SDK. Less code here, but a dependency for one route.
- Our own guard on the official Go SDK, in `internal/api`, reusing the API's building blocks.
- A hand written JSON-RPC layer. The SDK owns the protocol, so this carries it for nothing.
- A token table in a database, or one key shared with the API. A store for a service that stores nothing, or no caller name and no scope.

## Decision

`POST /api/v1/mcp` (`/v1/mcp` in the process) is stateless, built on `github.com/modelcontextprotocol/go-sdk`, and guarded by our own code.

- No `govue` dependency. The guard lives in `internal/api` (`mcp*.go`) and reuses the failure budget, the limiter, `clientAddr` and the request ID middleware.
- Tokens come from a file the chart mounts, one line each: `name scope expires sha256`. The hash is the SHA-256 of the whole token. The process keeps only the hashes: a presented token is hashed and never stored or logged. The scope is `read` or `write`, and `write` covers `read`.
- The MCP endpoint has a failure budget of its own, the same size as the API's: 10 a minute per address. A token has 60 calls a minute.
- The audit is one log line per tool call. A refused or expired token gets no line of its own.
- The route is not in `api/openapi.yaml`. The protocol describes it. The guard's refusals have the shape of `Problem` with their own table.
- A log level above `info` with tokens configured stops the start, because the audit line would be dropped.

## Consequences

- No table, no migration and no state beyond the file. A token is rotated by editing the Secret and restarting the pods.
- Tokens are static. Nothing mints or revokes at runtime.
- The failure budget limits noise, not guesses. The 256 bit token protects the endpoint.
- Limits are per pod, as on the API.
- A batch costs one of the 60 calls, so a token can make 1200 codes a minute. The cap of 20 per call bounds the work.
- The create tools carry the read-only hint, because they change nothing on a server, yet need `write`: the scope says who may spend the server's work.
- An operator sees guesses at unknown tokens in the ingress log and the failure budget, not in the audit.
