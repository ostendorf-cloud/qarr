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
// for every refusal, so its run time is part of the response time. A refusal
// with the reason blocked is only counted. The guard decides it before any
// lookup and it says nothing about a token, so this check leaks no timing about
// a token. Every other reason does the same work: one non blocking hand over to
// the queue. A run of blocked requests from one address must not push out the
// lines of a revoked or expired token. The hook never reads the request, which
// carries no secret, and it never changes the answer.
func (s *Server) onRefusal(_ *http.Request, f mcpauth.Refusal) error {
	if f.Reason == mcpauth.ReasonBlocked {
		s.blocked.Add(1)
		return nil
	}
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
					// Counts without a later refusal to carry them
					// would stay unreported.
					s.reportCounts()
					return
				}
			}
		}
	}
}

// reportCounts logs one warning for each counter that is not zero and resets it.
// The worker calls it before each refusal it writes and once more when it stops.
func (s *Server) reportCounts() {
	if n := s.dropped.Swap(0); n > 0 {
		s.logger.Warn("refused MCP tokens were not recorded, the queue was full", "refusals", n)
	}
	if n := s.blocked.Swap(0); n > 0 {
		s.logger.Warn("requests from blocked addresses were refused and not queued for the audit", "refusals", n)
	}
}

// recordRefusal writes one audit line for a refusal that names a token.
//
// The filter for an empty TokenID sits here and not in onRefusal, so an unknown
// secret costs the hook the same as a revoked or expired one. A refusal with an
// empty TokenID names nobody: an unknown secret, and later any refusal that
// skips the lookup. A line for it would let a client with no token fill the
// log, so it gets none. Dropping by an empty TokenID, not by the reason, keeps
// the filter right for a reason govue adds. Only blocked is filtered by reason,
// in the hook, see onRefusal.
func (s *Server) recordRefusal(f mcpauth.Refusal) {
	s.reportCounts()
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
