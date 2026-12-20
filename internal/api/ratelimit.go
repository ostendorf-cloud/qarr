// SPDX-License-Identifier: Apache-2.0

package api

import (
	"math"
	"net/netip"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	// CallsPerMinute is how many calls one key may make in a minute, and how many it may make at
	// once from a full bucket.
	CallsPerMinute = 60
	// FailuresPerMinute is how many calls with a missing or a wrong key one client address may
	// make in a minute, and how many it may make at once from a full bucket.
	FailuresPerMinute = 10
	// MaxAddresses caps how many client addresses the failure budget tracks.
	MaxAddresses = 10_000

	// sweepEvery is how often the table is swept for entries that have refilled. An entry is full
	// again at most a minute after its last failed call, so an address leaves memory within a
	// minute plus this interval, also when no call comes, because a ticker sweeps too. A sweep at most this often keeps a flood of calls from walking
	// the whole table on each one.
	sweepEvery = 5 * time.Second
)

// keyLimiter holds a token bucket for each key of the ring. A call spends a token, and a bucket
// refills at one token a second. The number of buckets is the number of keys, so an address or
// an ID never makes the table grow.
type keyLimiter struct {
	buckets []*rate.Limiter
}

func newKeyLimiter(keys int) *keyLimiter {
	l := &keyLimiter{buckets: make([]*rate.Limiter, keys)}
	for i := range l.buckets {
		l.buckets[i] = rate.NewLimiter(rate.Every(time.Minute/CallsPerMinute), CallsPerMinute)
	}
	return l
}

// take spends a token of the key at position i, or says how long to wait for one.
func (l *keyLimiter) take(i int, now time.Time) (bool, time.Duration) {
	if i < 0 || i >= len(l.buckets) {
		return false, time.Minute
	}
	return takeFrom(l.buckets[i], now)
}

func takeFrom(limiter *rate.Limiter, now time.Time) (bool, time.Duration) {
	reservation := limiter.ReserveN(now, 1)
	if !reservation.OK() {
		return false, time.Minute
	}
	if wait := reservation.DelayFrom(now); wait > 0 {
		reservation.CancelAt(now)
		return false, wait
	}
	return true, 0
}

// failureBudget counts the calls without a valid key of each client address. A call with a valid
// key spends nothing and starts no entry. Its answer depends on the address and never on the
// key. The memory is the process's own: N pods allow N times the budget and a restart empties it.
type failureBudget struct {
	mu        sync.Mutex
	entries   map[netip.Addr]*rate.Limiter
	capacity  int
	lastSweep time.Time
}

func newFailureBudget(capacity int) *failureBudget {
	return &failureBudget{entries: make(map[netip.Addr]*rate.Limiter), capacity: capacity}
}

func newBucket() *rate.Limiter {
	return rate.NewLimiter(rate.Every(time.Minute/FailuresPerMinute), FailuresPerMinute)
}

// allowed says whether the address has a failed call left. It spends nothing and starts no
// entry. When the budget is empty it also says how long until one call is back.
func (b *failureBudget) allowed(addr netip.Addr, now time.Time) (bool, time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sweep(now)
	limiter, ok := b.entries[addr]
	if !ok {
		return true, 0
	}
	tokens := limiter.TokensAt(now)
	if tokens >= 1 {
		return true, 0
	}
	return false, time.Duration(math.Ceil((1 - tokens) * float64(time.Minute/FailuresPerMinute)))
}

// spend charges one failed call to the address, or says how long to wait.
func (b *failureBudget) spend(addr netip.Addr, now time.Time) (bool, time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sweep(now)
	limiter, ok := b.entries[addr]
	if !ok {
		if len(b.entries) >= b.capacity {
			b.makeRoom(now)
		}
		limiter = newBucket()
		b.entries[addr] = limiter
	}
	return takeFrom(limiter, now)
}

// sweep drops the entries that have refilled, which have forgotten nothing a new entry does not
// know. It runs at most once every sweepEvery.
func (b *failureBudget) sweep(now time.Time) {
	if now.Sub(b.lastSweep) < sweepEvery && !b.lastSweep.After(now) {
		return
	}
	b.lastSweep = now
	b.removeRefilled(now)
}

// removeRefilled deletes every entry that has refilled.
func (b *failureBudget) removeRefilled(now time.Time) {
	for addr, limiter := range b.entries {
		if limiter.TokensAt(now) >= FailuresPerMinute {
			delete(b.entries, addr)
		}
	}
}

// expire sweeps the table under its lock. A ticker calls it, so an idle process forgets its
// addresses too.
func (b *failureBudget) expire(now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastSweep = now
	b.removeRefilled(now)
}

// makeRoom runs at the cap. Entries that refilled are gone already or go now, and when none has,
// one arbitrary entry goes. That can give an address its budget back early. The table never
// grows past its cap.
func (b *failureBudget) makeRoom(now time.Time) {
	b.sweep(now)
	if len(b.entries) < b.capacity {
		return
	}
	for addr := range b.entries {
		delete(b.entries, addr)
		return
	}
}

// size is the number of addresses held.
func (b *failureBudget) size() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.entries)
}

// retryAfter rounds a wait up to whole seconds, at least one, so a caller that waits exactly
// that long is not turned away again.
func retryAfter(wait time.Duration) int {
	return max(1, int(math.Ceil(wait.Seconds())))
}
