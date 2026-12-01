// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"context"
	"errors"
	"log/slog"

	"github.com/ostendorf-cloud/govue/mcpauth"
)

// ErrAuditDisabled is what a LogRecorder returns when its logger would drop
// the line. An audit that silently does nothing is worse than a refused call.
var ErrAuditDisabled = errors.New("mcp audit: the logger drops info lines")

// actionRefusedToken is the action of the line a refused token leaves. It is
// no tool name: the guard refused the token before any tool was named.
const actionRefusedToken = "token"

// LogRecorder is the audit: one structured log line per tool call, and one per
// refused token that the guard found in the store. The line holds the token
// name, the tool and the outcome. A refused token has the action "token" and
// the outcome "refused:<reason>". It never holds a token, a request text or a
// client address.
type LogRecorder struct {
	Logger *slog.Logger
}

// Record writes the line. It fails when the logger is nil or does not log at
// info level, so a call that cannot be accounted for is not answered.
func (r LogRecorder) Record(ctx context.Context, e mcpauth.AuditEntry) error {
	if r.Logger == nil || !r.Logger.Enabled(ctx, slog.LevelInfo) {
		return ErrAuditDisabled
	}
	message := "mcp tool call"
	if e.Action == actionRefusedToken {
		message = "mcp token refused"
	}
	r.Logger.InfoContext(ctx, message,
		"audit", true,
		"token", e.TokenID,
		"owner", e.Owner,
		"tool", e.Action,
		"outcome", e.Subject,
	)
	return nil
}
