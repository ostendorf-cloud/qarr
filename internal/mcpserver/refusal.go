// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"context"
	"net/http"

	"github.com/ostendorf-cloud/govue/mcpauth"
)

// refusalQueueSize bounds the refusals that wait for the audit. A full queue
// drops the refusal and counts it, so a flood never slows a request down.
const refusalQueueSize = 64

// onRefusal is mcpauth.Config.OnRefusal. The guard calls it inside the request
// for every token it looked up and refused, so its run time is part of the
// response time. It does the same work for every reason: one non blocking hand
// over to the queue. It never reads the request, which carries no secret, and
// it never changes the answer.
func (s *Server) onRefusal(_ *http.Request, f mcpauth.Refusal) error {
	select {
	case s.refusals <- f:
	default:
		s.dropped.Add(1)
	}
	return nil
}

// drain writes the audit line of each queued refusal, outside the request. It
// stops when Close asks and the queue is empty.
func (s *Server) drain() {
	defer close(s.drained)
	for {
		select {
		case f := <-s.refusals:
			s.recordRefusal(f)
		case <-s.stop:
			for {
				select {
				case f := <-s.refusals:
					s.recordRefusal(f)
				default:
					return
				}
			}
		}
	}
}

// recordRefusal writes one audit line for a refusal that names a token.
//
// The filter sits here and not in onRefusal, so the hook costs the same for
// every reason. A refusal with an empty TokenID names nobody: an unknown
// secret, and later any refusal that skips the lookup. A line for it would let
// a client with no token fill the log, so it gets none. Dropping by an empty
// TokenID, not by the reason, keeps the filter right for a reason govue adds.
func (s *Server) recordRefusal(f mcpauth.Refusal) {
	if n := s.dropped.Swap(0); n > 0 {
		s.logger.Warn("refused MCP tokens were not recorded, the queue was full", "refusals", n)
	}
	if f.TokenID == "" {
		return
	}
	err := s.recorder.Record(context.Background(), mcpauth.AuditEntry{
		TokenID: f.TokenID,
		Owner:   f.TokenID,
		Action:  actionRefusedToken,
		Subject: "refused:" + string(f.Reason),
	})
	if err != nil {
		s.logger.Error("a refused MCP token could not be recorded", "error", err)
	}
}

// Close stops the audit of refused tokens after it has written what is queued.
// Call it once the server no longer takes requests. It returns the error of ctx
// when the queue is not empty in time. A second call waits the same way.
func (s *Server) Close(ctx context.Context) error {
	s.closeOnce.Do(func() { close(s.stop) })
	// A drained queue wins over an expired ctx. Without this check the select
	// below picks a ready case at random and reports a timeout nobody had.
	select {
	case <-s.drained:
		return nil
	default:
	}
	select {
	case <-s.drained:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
