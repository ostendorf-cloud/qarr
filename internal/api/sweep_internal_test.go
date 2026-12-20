// SPDX-License-Identifier: Apache-2.0

package api

import (
	"net/netip"
	"sync"
	"testing"
	"time"
)

func TestAPI_sweepForgetsAnIdleAddress(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	now := epoch
	a := New(Options{Now: func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}})
	a.failures.spend(netip.MustParseAddr("192.0.2.1"), epoch)
	if a.failures.size() != 1 {
		t.Fatalf("size = %d, want 1", a.failures.size())
	}

	ticks := make(chan time.Time)
	done := make(chan struct{})
	go func() {
		a.sweepOn(t.Context(), ticks)
		close(done)
	}()
	mu.Lock()
	now = epoch.Add(time.Minute + sweepEvery)
	mu.Unlock()
	ticks <- now // no API call happens in between: only the tick sweeps
	ticks <- now // the loop took the first tick and finished its sweep
	if a.failures.size() != 0 {
		t.Fatalf("size = %d after a minute without calls, want 0", a.failures.size())
	}
}
