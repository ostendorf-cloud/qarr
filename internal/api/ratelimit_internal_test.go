// SPDX-License-Identifier: Apache-2.0

package api

import (
	"fmt"
	"net/netip"
	"testing"
	"time"
)

var epoch = time.Date(2026, time.December, 20, 12, 0, 0, 0, time.UTC)

func TestKeyLimiter(t *testing.T) {
	t.Parallel()

	l := newKeyLimiter(2)
	for i := range CallsPerMinute {
		if ok, _ := l.take(0, epoch); !ok {
			t.Fatalf("call %d of a full bucket was refused", i+1)
		}
	}
	ok, wait := l.take(0, epoch)
	if ok || wait <= 0 || wait > time.Second {
		t.Fatalf("call 61: allowed = %v, wait = %v, want a refusal that waits up to a second", ok, wait)
	}
	// A refused call spends nothing: the same instant gives the same answer.
	if ok, again := l.take(0, epoch); ok || again != wait {
		t.Fatalf("a second refused call: allowed = %v, wait = %v, want %v", ok, again, wait)
	}
	// The other key has a bucket of its own.
	if ok, _ := l.take(1, epoch); !ok {
		t.Fatal("a second key was refused for the first one's calls")
	}
	// One token is back after a second.
	if ok, _ := l.take(0, epoch.Add(time.Second)); !ok {
		t.Fatal("a call a second later was refused")
	}
	if ok, _ := l.take(5, epoch); ok {
		t.Fatal("a position outside the ring was allowed")
	}
}

func TestFailureBudget(t *testing.T) {
	t.Parallel()

	b := newFailureBudget(MaxAddresses)
	addr := netip.MustParseAddr("192.0.2.1")
	if ok, _ := b.allowed(addr, epoch); !ok {
		t.Fatal("an unknown address has no budget")
	}
	if b.size() != 0 {
		t.Fatalf("asking started %d entries", b.size())
	}
	for i := range FailuresPerMinute {
		if ok, _ := b.spend(addr, epoch); !ok {
			t.Fatalf("failed call %d was refused", i+1)
		}
	}
	ok, wait := b.allowed(addr, epoch)
	if ok || wait < time.Second || wait > time.Minute/FailuresPerMinute {
		t.Fatalf("after %d failures: allowed = %v, wait = %v", FailuresPerMinute, ok, wait)
	}
	if ok, _ := b.spend(addr, epoch); ok {
		t.Fatal("the 11th failed call was allowed")
	}
	if ok, _ := b.allowed(addr, epoch.Add(wait-time.Millisecond)); ok {
		t.Fatal("the budget came back before the wait was over")
	}
	if ok, _ := b.allowed(addr, epoch.Add(wait)); !ok {
		t.Fatal("the budget did not come back after the wait")
	}
}

func TestFailureBudget_cap(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// after is how long after the failures the next address arrives.
		after time.Duration
		// wantFirst is whether the first address is still tracked afterwards.
		wantTracked int
	}{
		{"nothing has refilled: an arbitrary entry goes", 0, MaxAddresses},
		{"everything has refilled: the table is swept", time.Minute, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := newFailureBudget(MaxAddresses)
			for i := range MaxAddresses {
				addr := netip.AddrFrom4([4]byte{10, byte(i >> 16), byte(i >> 8), byte(i)})
				if ok, _ := b.spend(addr, epoch); !ok {
					t.Fatalf("address %d was refused", i)
				}
			}
			if b.size() != MaxAddresses {
				t.Fatalf("entries = %d, want %d", b.size(), MaxAddresses)
			}
			// One more address at the cap.
			if ok, _ := b.spend(netip.MustParseAddr("203.0.113.9"), epoch.Add(tt.after)); !ok {
				t.Fatal("a new address was refused at the cap")
			}
			if got := b.size(); got != tt.wantTracked {
				t.Fatalf("entries after the new address = %d, want %d", got, tt.wantTracked)
			}
		})
	}
}

func TestFailureBudget_floodStaysBounded(t *testing.T) {
	t.Parallel()

	b := newFailureBudget(100)
	for i := range 1000 {
		b.spend(netip.MustParseAddr(fmt.Sprintf("2001:db8::%x", i)), epoch)
		if b.size() > 100 {
			t.Fatalf("the table grew to %d past its cap of 100", b.size())
		}
	}
}

func TestRetryAfter(t *testing.T) {
	t.Parallel()

	tests := map[time.Duration]int{
		0:                       1,
		time.Millisecond:        1,
		time.Second:             1,
		1001 * time.Millisecond: 2,
		6 * time.Second:         6,
	}
	for wait, want := range tests {
		if got := retryAfter(wait); got != want {
			t.Errorf("retryAfter(%v) = %d, want %d", wait, got, want)
		}
	}
}

func TestFailureBudget_forgetsAnAddressWithinAMinute(t *testing.T) {
	t.Parallel()

	b := newFailureBudget(MaxAddresses)
	addr := netip.MustParseAddr("192.0.2.1")
	other := netip.MustParseAddr("192.0.2.2")
	b.spend(addr, epoch)
	if b.size() != 1 {
		t.Fatalf("size = %d after one failed call, want 1", b.size())
	}
	// Far below the cap, a later call of any address sweeps the table.
	later := epoch.Add(time.Minute + sweepEvery)
	b.allowed(other, later)
	if b.size() != 0 {
		t.Fatalf("size = %d after a minute and a sweep, want 0", b.size())
	}
	b.spend(addr, epoch.Add(24*time.Hour))
	if b.size() != 1 {
		t.Fatalf("size = %d, want 1", b.size())
	}
	b.spend(other, epoch.Add(48*time.Hour))
	if b.size() != 1 {
		t.Fatalf("size = %d a day after the first call, want only the new address", b.size())
	}
}
