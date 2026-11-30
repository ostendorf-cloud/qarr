// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"testing"
	"time"

	govueapi "github.com/ostendorf-cloud/govue/api"
	"github.com/ostendorf-cloud/govue/clientip"
	"github.com/ostendorf-cloud/govue/middleware"
	"github.com/ostendorf-cloud/govue/ratelimit"
	"github.com/ostendorf-cloud/qarr/internal/api"
	"github.com/ostendorf-cloud/qarr/internal/qr"
)

const (
	clientA = "198.51.100.10:40000"
	clientB = "198.51.100.11:40000"
)

// clock is a limiter clock a test moves by hand.
type clock struct{ now time.Time }

func newClock() *clock { return &clock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)} }

func (c *clock) Now() time.Time { return c.now }

func TestNewFailureLimiter(t *testing.T) {
	t.Parallel()

	limiter := api.NewFailureLimiter()
	for i := range api.FailedAttemptsPerMinute {
		if ok, _ := limiter.Take("address"); !ok {
			t.Fatalf("attempt %d of %d was refused", i+1, api.FailedAttemptsPerMinute)
		}
	}
	if ok, wait := limiter.Take("address"); ok || wait <= 0 {
		t.Fatalf("the attempt over the budget: allowed = %v, wait = %v, want refused with a wait", ok, wait)
	}
	// The map stays at its cap however many addresses come.
	for i := range api.FailedAttemptAddresses + 500 {
		limiter.Take(strconv.Itoa(i))
	}
	if got := limiter.Len(); got > api.FailedAttemptAddresses {
		t.Fatalf("the limiter tracks %d addresses, cap is %d", got, api.FailedAttemptAddresses)
	}
}

func TestAPI_failedAttemptsPerAddress(t *testing.T) {
	t.Parallel()

	const budget = 3
	c := newClock()
	failures := ratelimit.New(budget, time.Minute, 100)
	failures.Now = c.Now
	r := newRigWith(t, rigOptions{failures: failures})
	wrong := newKey(t)

	// Until the budget is empty a missing and a wrong key answer the same.
	var first string
	for i := range budget {
		header := bearer(wrong)
		if i%2 == 0 {
			header = http.Header{"Content-Type": {"application/json"}}
		}
		rec := r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, header)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status = %d, want 401", i+1, rec.Code)
		}
		if rec.Header().Get("Retry-After") != "" {
			t.Fatalf("attempt %d: a 401 carries Retry-After", i+1)
		}
		if first == "" {
			first = withoutRequestID(rec)
		} else if got := withoutRequestID(rec); got != first {
			t.Fatalf("attempt %d: a wrong key answers differently from a missing one", i+1)
		}
	}

	// The budget is empty: the next failure is 429 with a whole second wait.
	rec := r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, bearer(wrong))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("over the budget: status = %d, want 429", rec.Code)
	}
	if got := errorCode(t, rec); got != govueapi.CodeTooManyRequests {
		t.Fatalf("over the budget: code = %q", got)
	}
	wait, err := strconv.Atoi(rec.Header().Get("Retry-After"))
	if err != nil || wait < 1 {
		t.Fatalf("Retry-After = %q, want a whole number of seconds from 1", rec.Header().Get("Retry-After"))
	}
	if rec.Header().Get("WWW-Authenticate") != "" {
		t.Error("a 429 carries a Bearer challenge")
	}
	// A missing key is refused the same way once the budget is empty.
	missing := r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, http.Header{})
	if missing.Code != http.StatusTooManyRequests || withoutRequestID(missing) != withoutRequestID(rec) {
		t.Fatalf("a missing key over the budget: status = %d, want the answer of a wrong key", missing.Code)
	}

	// A valid key gets the same answer from this address, and spends nothing.
	for i := range 3 * budget {
		valid := r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, bearer(r.key))
		if valid.Code != http.StatusTooManyRequests || withoutRequestID(valid) != withoutRequestID(rec) {
			t.Fatalf("valid call %d from the empty address: status = %d, want the answer of a wrong key", i+1, valid.Code)
		}
		if valid.Header().Get("Retry-After") == "" {
			t.Fatalf("valid call %d from the empty address: no Retry-After", i+1)
		}
	}
	// Another address has a budget of its own, and its valid key is served.
	if rec := r.callFrom(t, clientB, http.MethodPost, api.CodesPath, goodBody, bearer(wrong)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("another address: status = %d, want 401", rec.Code)
	}
	if rec := r.callFrom(t, clientB, http.MethodPost, api.CodesPath, goodBody, bearer(r.key)); rec.Code != http.StatusOK {
		t.Fatalf("another address, valid key: status = %d, want 200", rec.Code)
	}

	// The budget refills, and the valid key is served again.
	c.now = c.now.Add(time.Minute)
	if rec := r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, bearer(r.key)); rec.Code != http.StatusOK {
		t.Fatalf("after a minute, valid key: status = %d, want 200", rec.Code)
	}
	if rec := r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, bearer(wrong)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("after a minute: status = %d, want 401", rec.Code)
	}
}

func TestAPI_validKeyFromAnAddressOverItsBudget(t *testing.T) {
	t.Parallel()

	c := newClock()
	failures := ratelimit.New(2, time.Minute, 100)
	failures.Now = c.Now
	r := newRigWith(t, rigOptions{failures: failures})
	wrong := bearer(newKey(t))

	for range 2 {
		r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, wrong)
	}
	rec := r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, bearer(r.key))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("valid key from an address over its budget: status = %d, want 429", rec.Code)
	}
	if got := errorCode(t, rec); got != govueapi.CodeTooManyRequests {
		t.Fatalf("code = %q, want %q", got, govueapi.CodeTooManyRequests)
	}
	if wait, err := strconv.Atoi(rec.Header().Get("Retry-After")); err != nil || wait < 1 {
		t.Fatalf("Retry-After = %q, want a whole number of seconds from 1", rec.Header().Get("Retry-After"))
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want the error envelope, not a drawing", got)
	}
}

// TestFailureLimiter pins what the gate relies on in govue's limiter: Peek
// reads a budget without spending it or tracking an address, and Take is the
// one call that spends.
func TestFailureLimiter(t *testing.T) {
	t.Parallel()

	c := newClock()
	limiter := ratelimit.New(2, time.Minute, 3)
	limiter.Now = c.Now

	// Looking at an address tracks nothing and spends nothing.
	for range 5 {
		if allowed, _ := limiter.Peek("a"); !allowed {
			t.Fatal("an unknown address is exhausted")
		}
	}
	if limiter.Len() != 0 {
		t.Fatalf("Peek tracks %d addresses, want 0", limiter.Len())
	}

	for i := range 2 {
		if ok, _ := limiter.Take("a"); !ok {
			t.Fatalf("take %d was refused", i+1)
		}
	}
	allowed, wait := limiter.Peek("a")
	if allowed || wait <= 0 {
		t.Fatalf("Peek = %v, %v after the budget, want false with a wait", allowed, wait)
	}
	// Peek spends nothing: a take over the budget is refused, the wait is the
	// same, and the address recovers when the wait has passed.
	if ok, again := limiter.Take("a"); ok || again != wait {
		t.Fatalf("Take over the budget = %v, %v, want refused with %v", ok, again, wait)
	}
	c.now = c.now.Add(wait)
	if allowed, _ := limiter.Peek("a"); !allowed {
		t.Fatal("the address is still exhausted after its wait")
	}

	// The map stays at its cap.
	for i := range 20 {
		limiter.Take(strconv.Itoa(i))
	}
	if limiter.Len() > 3 {
		t.Fatalf("the limiter tracks %d addresses, cap is 3", limiter.Len())
	}
}

func TestAPI_validKeysSpendNothingFromTheBudget(t *testing.T) {
	t.Parallel()

	failures := ratelimit.New(2, time.Minute, 100)
	r := newRigWith(t, rigOptions{failures: failures})
	for range 20 {
		r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, bearer(r.key))
	}
	if failures.Len() != 0 {
		t.Fatalf("calls with a valid key opened %d buckets of the failed attempts", failures.Len())
	}
	// The first two failures of the address are still answered 401.
	for i := range 2 {
		if rec := r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, bearer(newKey(t))); rec.Code != http.StatusUnauthorized {
			t.Fatalf("failure %d: status = %d, want 401", i+1, rec.Code)
		}
	}
}

// TestAPI_gateReadsTheBudgetWithPeek fails when the gate spends from the
// budget before it knows the key is wrong, for instance by calling Take where
// it calls Peek. A call that is refused must cost its address nothing more,
// and a call with a valid key must cost it nothing.
func TestAPI_gateReadsTheBudgetWithPeek(t *testing.T) {
	t.Parallel()

	const budget = 3
	c := newClock()
	failures := ratelimit.New(budget, time.Minute, 100)
	failures.Now = c.Now
	r := newRigWith(t, rigOptions{failures: failures})
	wrong := bearer(newKey(t))

	// More valid calls than the budget hold: none is refused, none opens a
	// bucket.
	for i := range 2 * budget {
		if rec := r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, bearer(r.key)); rec.Code != http.StatusOK {
			t.Fatalf("valid call %d: status = %d, want 200", i+1, rec.Code)
		}
	}
	if failures.Len() != 0 {
		t.Fatalf("valid calls opened %d buckets", failures.Len())
	}

	// The whole budget is still there for the failures, and no more.
	for i := range budget {
		if rec := r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, wrong); rec.Code != http.StatusUnauthorized {
			t.Fatalf("failure %d: status = %d, want 401", i+1, rec.Code)
		}
	}

	// Refused calls, with any key, spend nothing: the wait Peek reports does
	// not move, so the address is free again exactly when it would have been.
	_, before := failures.Peek("198.51.100.10")
	for i := range 5 * budget {
		header := wrong
		if i%2 == 0 {
			header = bearer(r.key)
		}
		if rec := r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, header); rec.Code != http.StatusTooManyRequests {
			t.Fatalf("refused call %d: status = %d, want 429", i+1, rec.Code)
		}
	}
	if allowed, after := failures.Peek("198.51.100.10"); allowed || after != before {
		t.Fatalf("after refused calls: allowed = %v, wait = %v, want refused with %v", allowed, after, before)
	}
	c.now = c.now.Add(before)
	if rec := r.callFrom(t, clientA, http.MethodPost, api.CodesPath, goodBody, bearer(r.key)); rec.Code != http.StatusOK {
		t.Fatalf("after the wait: status = %d, want 200", rec.Code)
	}
}

func TestAPI_failedAttemptsAddressResolution(t *testing.T) {
	t.Parallel()

	proxy := "10.0.0.5:5000"
	trusting := clientip.NewResolver([]netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")})
	forwarded := func(address string) http.Header {
		h := bearer(newKey(t))
		h.Set("X-Forwarded-For", address)
		return h
	}

	tests := []struct {
		name     string
		resolver *clientip.Resolver
		// two calls, each from the proxy with its own forwarded client
		first, second string
		wantSecond    int
	}{
		{name: "a trusted proxy: another forwarded client has its own budget", resolver: trusting, first: "203.0.113.1", second: "203.0.113.2", wantSecond: http.StatusUnauthorized},
		{name: "a trusted proxy: the same forwarded client shares one", resolver: trusting, first: "203.0.113.1", second: "203.0.113.1", wantSecond: http.StatusTooManyRequests},
		{name: "no trusted proxy: the header is ignored and the proxy is the client", resolver: nil, first: "203.0.113.1", second: "203.0.113.2", wantSecond: http.StatusTooManyRequests},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := newRigWith(t, rigOptions{failures: ratelimit.New(1, time.Minute, 100), resolver: tt.resolver})
			if rec := r.callFrom(t, proxy, http.MethodPost, api.CodesPath, goodBody, forwarded(tt.first)); rec.Code != http.StatusUnauthorized {
				t.Fatalf("first call: status = %d, want 401", rec.Code)
			}
			if rec := r.callFrom(t, proxy, http.MethodPost, api.CodesPath, goodBody, forwarded(tt.second)); rec.Code != tt.wantSecond {
				t.Fatalf("second call: status = %d, want %d", rec.Code, tt.wantSecond)
			}
		})
	}
}

func TestAPI_failedAttemptsMapIsBounded(t *testing.T) {
	t.Parallel()

	const capacity = 5
	failures := ratelimit.New(1, time.Minute, capacity)
	r := newRigWith(t, rigOptions{failures: failures})
	for i := range 40 {
		remote := "192.0.2." + strconv.Itoa(i+1) + ":1000"
		r.callFrom(t, remote, http.MethodPost, api.CodesPath, goodBody, bearer(newKey(t)))
	}
	if got := failures.Len(); got > capacity {
		t.Fatalf("the limiter tracks %d addresses, cap is %d", got, capacity)
	}
}

func TestAPI_envelope(t *testing.T) {
	t.Parallel()

	r := newRig(t, nil, true)
	rec := r.call(t, http.MethodPost, api.CodesPath, goodBody, http.Header{})
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
	body := decodeError(t, rec)
	if body.Error.Code != govueapi.CodeUnauthenticated || body.Error.Message == "" {
		t.Fatalf("envelope = %+v, want a code and a message", body.Error)
	}
	// The id in the body is the one in the header, so a caller can report it.
	if body.Error.RequestID == "" || body.Error.RequestID != rec.Header().Get(middleware.RequestIDHeader) {
		t.Fatalf("request_id = %q, header %q", body.Error.RequestID, rec.Header().Get(middleware.RequestIDHeader))
	}
}

func TestAPI_internalFailureIsLoggedWithTheRequestID(t *testing.T) {
	t.Parallel()

	r := newRig(t, nil, true)
	cause := errors.New("the drawing broke in a way qr never reports")
	r.surface.SetRender(func(qr.Config) (*qr.Result, error) { return nil, cause })

	rec := r.call(t, http.MethodPost, api.CodesPath, goodBody, bearer(r.key))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	body := decodeError(t, rec)
	if body.Error.Code != govueapi.CodeInternal || body.Error.RequestID == "" {
		t.Fatalf("envelope = %+v, want code internal with a request id", body.Error)
	}
	// The cause stays on the server.
	if strings.Contains(rec.Body.String(), cause.Error()) {
		t.Fatal("the answer carries the cause of an internal failure")
	}
	// The log line carries the id the caller was given.
	var found bool
	for _, line := range strings.Split(strings.TrimSpace(r.logs.String()), "\n") {
		if strings.Contains(line, `"level":"ERROR"`) {
			found = true
			if !strings.Contains(line, `"request_id":"`+body.Error.RequestID+`"`) {
				t.Fatalf("the error line has no request_id of the answer: %s", line)
			}
			if !strings.Contains(line, cause.Error()) {
				t.Fatalf("the error line has no cause: %s", line)
			}
		}
	}
	if !found {
		t.Fatal("an internal failure is not logged")
	}
}

func TestAPI_svgNeedsNoInlineStyle(t *testing.T) {
	t.Parallel()

	r := newRig(t, nil, true)
	bodies := map[string]string{
		"square":  `{"v":1,"text":"https://example.test/a"}`,
		"round":   `{"v":1,"text":"https://example.test/a","style":{"shape":"round","foreground":"#0f766e","background":"#ffffff"}}`,
		"colours": `{"v":1,"text":"x","style":{"foreground":"#1d4ed8","background":"#fef9c3"}}`,
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			header := bearer(r.key)
			header.Set("Accept", "image/svg+xml")
			rec := r.call(t, http.MethodPost, api.CodesPath, body, header)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d", rec.Code)
			}

			// Walk the whole document: no style element, no style attribute,
			// no script and no link to anything else.
			dec := xml.NewDecoder(strings.NewReader(rec.Body.String()))
			elements := 0
			for {
				token, err := dec.Token()
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					t.Fatalf("the SVG does not parse: %v", err)
				}
				start, ok := token.(xml.StartElement)
				if !ok {
					continue
				}
				elements++
				switch start.Name.Local {
				case "style", "script", "foreignObject", "image", "use":
					t.Errorf("the SVG holds a %s element", start.Name.Local)
				}
				for _, attr := range start.Attr {
					if attr.Name.Local == "style" || strings.HasPrefix(attr.Name.Local, "on") || attr.Name.Local == "href" {
						t.Errorf("the SVG holds an attribute %s on %s", attr.Name.Local, start.Name.Local)
					}
				}
			}
			if elements < 2 {
				t.Fatalf("the SVG has %d elements, want a drawing", elements)
			}

			csp := rec.Header().Get("Content-Security-Policy")
			if strings.Contains(csp, "unsafe-inline") || strings.Contains(csp, "style-src") {
				t.Fatalf("the CSP allows inline style the SVG never uses: %q", csp)
			}
			if !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "sandbox") {
				t.Fatalf("the CSP no longer blocks everything else: %q", csp)
			}
		})
	}
}
