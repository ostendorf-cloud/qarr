// SPDX-License-Identifier: Apache-2.0

package api

import (
	"net/http"
	"net/netip"
	"testing"
	"time"
)

// The guard answers with codes of its own table, and every one has a status and a title.
func TestMCPProblems(t *testing.T) {
	t.Parallel()

	want := map[ErrorCode]int{
		ErrorCodeUnauthenticated:  http.StatusUnauthorized,
		errorOriginNotAllowed:     http.StatusForbidden,
		ErrorCodeTooManyRequests:  http.StatusTooManyRequests,
		ErrorCodeMethodNotAllowed: http.StatusMethodNotAllowed,
		ErrorCodeRequestTooLarge:  http.StatusRequestEntityTooLarge,
		ErrorCodeInvalidArgument:  http.StatusBadRequest,
	}
	if len(mcpProblems) != len(want) {
		t.Fatalf("mcpProblems has %d entries, want %d", len(mcpProblems), len(want))
	}
	for code, status := range want {
		if info := mcpProblems[code]; info.status != status || info.title == "" {
			t.Errorf("%s = %+v, want status %d and a title", code, info, status)
		}
	}
	// The code of the guard alone is not in the table of the API, which the spec holds.
	if _, ok := problems[errorOriginNotAllowed]; ok {
		t.Fatal("origin_not_allowed is in the table of the API")
	}
}

// The ticker sweeps the failure budget of the MCP endpoint too.
func TestAPI_sweepForgetsAnIdleMCPAddress(t *testing.T) {
	t.Parallel()

	now := epoch
	a := New(Options{Now: func() time.Time { return now }})
	a.mcpFailures.spend(netip.MustParseAddr("192.0.2.1"), epoch)
	if a.mcpFailures.size() != 1 || a.failures.size() != 0 {
		t.Fatalf("sizes = %d and %d, want 1 and 0", a.mcpFailures.size(), a.failures.size())
	}

	ticks := make(chan time.Time)
	go a.sweepOn(t.Context(), ticks)
	now = epoch.Add(time.Minute + sweepEvery)
	ticks <- now
	ticks <- now // the loop took the first tick and finished its sweep
	if a.mcpFailures.size() != 0 {
		t.Fatalf("size = %d after a minute without calls, want 0", a.mcpFailures.size())
	}
}
