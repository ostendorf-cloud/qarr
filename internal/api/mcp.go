// SPDX-License-Identifier: Apache-2.0

package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ostendorf-cloud/qarr/internal/version"
)

const (
	// The names of the tools, which are also the tool of every audit line.
	toolListKinds   = "list_guided_kinds"
	toolCreateCode  = "create_code"
	toolCreateCodes = "create_codes"

	// toolUnknown is the tool of a call to a name that is no tool. The name is the caller's text,
	// so it never reaches the audit or a metric.
	toolUnknown = "unknown"

	// Outcomes of a call that fails before a tool body runs. The SDK answers those itself: a name
	// that is no tool, and arguments that are not valid for the tool.
	outcomeUnknownTool      = "refused:unknown_tool"
	outcomeInvalidArguments = "refused:invalid_arguments"
	outcomeDenied           = "denied"

	mcpInstructions = "qarr makes QR codes. Call list_guided_kinds to see the guided kinds and their fields. " +
		"Call create_code for one code and create_codes for up to 20. Nothing is stored."
)

func knownTool(name string) bool {
	switch name {
	case toolListKinds, toolCreateCode, toolCreateCodes:
		return true
	default:
		return false
	}
}

// newMCPHandler builds the protocol handler of the endpoint. It is stateless: each request gets a
// server of its own, answers with one JSON body and keeps nothing for the next one.
func (a *API) newMCPHandler() http.Handler {
	return mcp.NewStreamableHTTPHandler(a.mcpServerFor, &mcp.StreamableHTTPOptions{
		Stateless:           true,
		JSONResponse:        true,
		MaxRequestBodyBytes: maxMCPBody,
	})
}

// mcpServerFor builds the protocol server of one request. The tools close over the token the
// guard found, so a call never reads who is calling from anywhere else. A request that did not
// pass the guard has no token and gets no server.
func (a *API) mcpServerFor(r *http.Request) *mcp.Server {
	caller, ok := mcpCallerFrom(r.Context())
	if !ok {
		return nil
	}
	srv := mcp.NewServer(&mcp.Implementation{Name: "qarr", Version: version.Version}, &mcp.ServerOptions{
		Instructions: mcpInstructions,
		SchemaCache:  a.mcpSchemas,
	})
	srv.AddReceivingMiddleware(a.audited(caller, loggerFrom(r.Context())))
	a.addTools(srv, caller, loggerFrom(r.Context()))
	return srv
}

// outcomeKey carries a callOutcome in the context of one call.
type outcomeKey struct{}

// callOutcome is what a tool body tells the audit middleware. It stays empty when the SDK
// answered before a body ran.
type callOutcome struct{ outcome string }

// audited writes one log line for every tools/call of one token, once, whatever answered it: a
// tool body, the scope check or the SDK itself. The line holds the token name, the tool and the
// outcome. It never holds the token, a digest, the arguments, a text or an address. It counts the
// call too.
func (a *API) audited(caller mcpCaller, logger *slog.Logger) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method != "tools/call" {
				return next(ctx, method, req)
			}
			box := &callOutcome{}
			res, err := next(context.WithValue(ctx, outcomeKey{}, box), method, req)

			tool := toolUnknown
			if p, ok := req.GetParams().(*mcp.CallToolParamsRaw); ok && knownTool(p.Name) {
				tool = p.Name
			}
			outcome := box.outcome
			if outcome == "" {
				outcome = outcomeInvalidArguments
				if tool == toolUnknown {
					outcome = outcomeUnknownTool
				}
			}
			a.metrics.mcpCall(tool, outcome)
			// The key "token" holds the name of the token, never the token. The linter forbids the key
			// for every other line.
			logger.InfoContext(ctx, "mcp tool call",
				"audit", true,
				"token", caller.name, //nolint:sloglint // the value is the name of a token
				"tool", tool,
				"outcome", outcome,
			)
			return res, err
		}
	}
}
