// SPDX-License-Identifier: Apache-2.0

package api

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/ostendorf-cloud/qarr/internal/config"
)

const (
	// maxMCPBody bounds a request to the MCP endpoint. A batch of 20 texts of the longest size a
	// code can hold stays far below it.
	maxMCPBody = 128 << 10

	// errorOriginNotAllowed is the code of a call from a browser origin that is not listed. It
	// belongs to the MCP endpoint alone, so it is not in the spec of the API.
	errorOriginNotAllowed ErrorCode = "origin_not_allowed"
)

// mcpProblems holds the refusals of the guard of /v1/mcp. They have the shape of Problem, but the
// endpoint is a JSON-RPC endpoint that the protocol describes, so the table is kept apart from
// problems and from the spec of the API.
var mcpProblems = map[ErrorCode]problemInfo{
	ErrorCodeUnauthenticated:  {http.StatusUnauthorized, "A valid MCP token is required"},
	errorOriginNotAllowed:     {http.StatusForbidden, "This origin may not call the MCP endpoint"},
	ErrorCodeTooManyRequests:  {http.StatusTooManyRequests, "Too many requests"},
	ErrorCodeMethodNotAllowed: {http.StatusMethodNotAllowed, "Use POST"},
	ErrorCodeRequestTooLarge:  {http.StatusRequestEntityTooLarge, "The body must be at most 131072 bytes"},
	ErrorCodeInvalidArgument:  {http.StatusBadRequest, "The body must hold one JSON-RPC message"},
}

func writeMCPProblem(w http.ResponseWriter, r *http.Request, code ErrorCode) {
	writeProblemFrom(mcpProblems, w, r, refusal{code: code})
}

// mcpCaller is the token a request to /v1/mcp came with. The guard puts it in the context of the
// request, and the tools read who is calling from nowhere else.
type mcpCaller struct {
	name  string
	scope config.Scope
}

type mcpCallerKey struct{}

func mcpCallerFrom(ctx context.Context) (mcpCaller, bool) {
	caller, ok := ctx.Value(mcpCallerKey{}).(mcpCaller)
	return caller, ok
}

// newMCPRing builds the ring of the digests of the tokens, in the order of the file.
func newMCPRing(tokens config.Tokens) *Keyring {
	ring := &Keyring{}
	for _, token := range tokens.List() {
		ring.digests = append(ring.digests, token.Digest)
	}
	return ring
}

// mcpGuard checks a request to /v1/mcp before the protocol handler sees it, in this order:
//
//  1. An Origin header that is not listed gets 403. No Origin header passes.
//  2. An address with no failed call left gets 429, before the token is read.
//  3. A missing, unknown or expired token gets 401 and spends from the budget of its address.
//  4. A token with no call left gets 429.
//  5. Any method but POST gets 405.
//  6. A body over the limit gets 413 and a JSON array gets 400. The call limit counts requests and
//     the protocol handler would run every message of an array, so an array would run more calls
//     than it costs.
//  7. The token goes in the context and the protocol handler runs.
//
// The answer to a missing, an unknown and an expired token is the same, byte for byte apart from
// the request ID.
func (a *API) mcpGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.originAllowed(r) {
			writeMCPProblem(w, r, errorOriginNotAllowed)
			return
		}
		now := a.now()
		addr := clientAddr(r, a.trusted)
		if allowed, wait := a.mcpFailures.allowed(addr, now); !allowed {
			a.mcpTooMany(w, r, wait)
			return
		}
		position, ok := a.mcpRing.Lookup(bearer(r))
		var token config.Token
		if ok {
			token = a.mcpTokens[position]
			ok = now.Before(token.Expires)
		}
		if !ok {
			if allowed, wait := a.mcpFailures.spend(addr, now); !allowed {
				// A call that passed the check at the same time used up the last one.
				a.mcpTooMany(w, r, wait)
				return
			}
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeMCPProblem(w, r, ErrorCodeUnauthenticated)
			return
		}
		if allowed, wait := a.mcpLimiter.take(position, now); !allowed {
			a.mcpTooMany(w, r, wait)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			writeMCPProblem(w, r, ErrorCodeMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxMCPBody))
		if err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				writeMCPProblem(w, r, ErrorCodeRequestTooLarge)
				return
			}
			writeMCPProblem(w, r, ErrorCodeInvalidArgument)
			return
		}
		if trimmed := bytes.TrimLeft(body, " \t\r\n"); len(trimmed) > 0 && trimmed[0] == '[' {
			writeMCPProblem(w, r, ErrorCodeInvalidArgument)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		ctx := context.WithValue(r.Context(), mcpCallerKey{}, mcpCaller{name: token.Name, scope: token.Scope})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *API) mcpTooMany(w http.ResponseWriter, r *http.Request, wait time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(retryAfter(wait)))
	writeMCPProblem(w, r, ErrorCodeTooManyRequests)
}

// originAllowed reports whether a request may come from the page that sent it. A request with no
// Origin header is not from a page and passes. One with a header must have exactly one value, and
// it must be a listed origin.
func (a *API) originAllowed(r *http.Request) bool {
	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		return true
	}
	return len(origins) == 1 && slices.Contains(a.mcpOrigins, origins[0])
}
