// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package api

import (
	"math"
	"sync"
	"time"
)

// failureSweepEvery is how long the limiter goes between sweeps of fully
// refilled buckets, even if the map never reaches its cap.
const failureSweepEvery = time.Minute

// failureBucket is the tokens of one client address as of the last charge.
type failureBucket struct {
	tokens    float64
	touchedAt time.Time
}

// FailureLimiter is a token bucket per client address for the calls that
// carry no valid key. It differs from govue's ratelimit in one way the gate
// needs: Exhausted reads a bucket without spending from it, so an address
// can be refused before its key is looked up while a call that turns out to
// hold a valid key costs nothing.
//
// The map is bounded. A bucket that has refilled to its burst holds nothing
// worth keeping and is dropped by a sweep. At the cap, with no such bucket
// left, one arbitrary bucket is evicted, which can only give its address a
// fresh budget early.
type FailureLimiter struct {
	// Now returns the current time. It defaults to time.Now and exists so a
	// test can move the clock.
	Now func() time.Time

	mu          sync.Mutex
	burst       float64
	perSecond   float64
	maxKeys     int
	buckets     map[string]*failureBucket
	lastSweptAt time.Time
}

// NewFailureBudget returns a limiter that allows burst failed attempts at once
// per address and refills one burst every per, tracking at most maxKeys
// addresses. A maxKeys below 1 is read as 1 and a per of zero or less as one
// second.
func NewFailureBudget(burst int, per time.Duration, maxKeys int) *FailureLimiter {
	if maxKeys < 1 {
		maxKeys = 1
	}
	if per <= 0 {
		per = time.Second
	}
	return &FailureLimiter{
		Now:       time.Now,
		burst:     float64(burst),
		perSecond: float64(burst) / per.Seconds(),
		maxKeys:   maxKeys,
		buckets:   make(map[string]*failureBucket),
	}
}

// Exhausted reports whether the address has no attempt left, and how long
// until it has one. It spends nothing and tracks no new address.
func (l *FailureLimiter) Exhausted(address string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	b, tracked := l.buckets[address]
	if !tracked {
		return false, 0
	}
	tokens := l.refill(b.tokens, l.clock().Sub(b.touchedAt))
	if tokens >= 1 {
		return false, 0
	}
	return true, l.wait(tokens)
}

// Charge spends one attempt of the address. When none is left it spends
// nothing and returns how long until one is.
func (l *FailureLimiter) Charge(address string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.clock()
	l.maybeSweep(now)

	b, tracked := l.buckets[address]
	if !tracked {
		b = l.start(address, now)
	}
	b.tokens = l.refill(b.tokens, now.Sub(b.touchedAt))
	b.touchedAt = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, l.wait(b.tokens)
}

// Len reports how many addresses are tracked.
func (l *FailureLimiter) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}

func (l *FailureLimiter) clock() time.Time {
	if l.Now == nil {
		return time.Now()
	}
	return l.Now()
}

// start adds a full bucket, evicting an arbitrary one first at the cap.
func (l *FailureLimiter) start(address string, now time.Time) *failureBucket {
	if len(l.buckets) >= l.maxKeys {
		for existing := range l.buckets {
			delete(l.buckets, existing)
			break
		}
	}
	b := &failureBucket{tokens: l.burst, touchedAt: now}
	l.buckets[address] = b
	return b
}

// maybeSweep drops the buckets that have refilled completely, when the sweep
// interval has passed or the map is at its cap.
func (l *FailureLimiter) maybeSweep(now time.Time) {
	if now.Sub(l.lastSweptAt) < failureSweepEvery && len(l.buckets) < l.maxKeys {
		return
	}
	for address, b := range l.buckets {
		if l.refill(b.tokens, now.Sub(b.touchedAt)) >= l.burst {
			delete(l.buckets, address)
		}
	}
	l.lastSweptAt = now
}

// refill projects tokens forward by elapsed, up to the burst. A clock that
// steps backwards counts as no time passing.
func (l *FailureLimiter) refill(tokens float64, elapsed time.Duration) float64 {
	if elapsed < 0 {
		elapsed = 0
	}
	return math.Min(l.burst, tokens+elapsed.Seconds()*l.perSecond)
}

// wait turns a balance below one token into the time until the next token,
// rounded up. A limiter with no burst never refills and reports a minute.
func (l *FailureLimiter) wait(tokens float64) time.Duration {
	if l.perSecond <= 0 {
		return failureSweepEvery
	}
	return time.Duration(math.Ceil((1 - tokens) / l.perSecond * float64(time.Second)))
}
