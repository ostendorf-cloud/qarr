// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/govue/mcpauth"
)

// TestAudit_refusedToken: a token the guard found and refused leaves one audit
// line that names it, for revoked and expired. An unknown token names nobody
// and leaves none. The answer is the same bytes for all three reasons.
// It fails when the line of revoked or expired is removed.
func TestAudit_refusedToken(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	unknown, _ := mintSecret(t)
	body := callBody(t, toolCreateCode, map[string]any{"text": "x"})

	tests := []struct {
		name   string
		secret string
		want   *mcpauth.AuditEntry
	}{
		{"unknown", unknown, nil},
		{"revoked", f.revoked, &mcpauth.AuditEntry{TokenID: "revoked", Owner: "revoked", Action: actionRefusedToken, Subject: "refused:revoked"}},
		{"expired", f.expired, &mcpauth.AuditEntry{TokenID: "expired", Owner: "expired", Action: actionRefusedToken, Subject: "refused:expired"}},
	}
	var want []mcpauth.AuditEntry
	var first *reply
	for _, tt := range tests {
		w := f.do(t, request{secret: tt.secret, body: body})
		got := reply{code: w.Code, body: w.Body.String(), header: w.Header().Clone()}
		if got.code != http.StatusUnauthorized {
			t.Fatalf("%s: status = %d, want %d", tt.name, got.code, http.StatusUnauthorized)
		}
		if first == nil {
			first = &got
		} else if !reflect.DeepEqual(*first, got) {
			t.Errorf("%s: the answer differs from the one of %s: %+v, want %+v", tt.name, tests[0].name, got, *first)
		}
		if tt.want != nil {
			want = append(want, *tt.want)
		}
	}

	// Close writes what is queued, so the lines are all there to read.
	if err := f.srv.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := f.rec.all()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("audit = %+v, want %+v", got, want)
	}
}

// reply is what a client sees of an answer.
type reply struct {
	code   int
	body   string
	header http.Header
}

// TestAudit_refusedTokenLogLine runs the real recorder and reads the line back.
// It names the token and the reason, and it holds no secret, no hash and no
// client address.
func TestAudit_refusedTokenLogLine(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	f := newFixture(t, func(o *Options) {
		o.Recorder = nil
		o.Logger = slog.New(slog.NewJSONHandler(&buf, nil))
	})
	unknown, _ := mintSecret(t)
	for _, secret := range []string{f.revoked, f.expired, unknown} {
		f.do(t, request{secret: secret, body: callBody(t, toolListKinds, map[string]any{})})
	}
	if err := f.srv.Close(context.Background()); err != nil {
		t.Fatal(err)
	}

	var lines []map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatalf("log line %q: %v", raw, err)
		}
		if m["audit"] == true {
			lines = append(lines, m)
		}
	}
	if len(lines) != 2 {
		t.Fatalf("%d audit lines in %s, want 2: revoked and expired", len(lines), buf.String())
	}
	for i, reason := range []string{"revoked", "expired"} {
		l := lines[i]
		if l["token"] != reason || l["owner"] != reason || l["tool"] != actionRefusedToken || l["outcome"] != "refused:"+reason {
			t.Errorf("line %d = %v", i, l)
		}
	}
	all := buf.String()
	for what, secret := range map[string]string{
		"the revoked token":      f.revoked,
		"the revoked token hash": sum(f.revoked),
		"the expired token":      f.expired,
		"the unknown token":      unknown,
		"the unknown token hash": sum(unknown),
		"the address":            "192.0.2.1",
	} {
		if strings.Contains(all, secret) {
			t.Errorf("the log holds %s", what)
		}
	}
}

// TestRefusalHook_sameWorkForEveryReason: the hook queues every refusal, the
// unknown ones too. Only the drain filters, so the hook is no faster or slower
// for one reason.
func TestRefusalHook_sameWorkForEveryReason(t *testing.T) {
	t.Parallel()

	refusals := []mcpauth.Refusal{
		{Reason: mcpauth.ReasonUnknown},
		{Reason: mcpauth.ReasonRevoked, TokenID: "a"},
		{Reason: mcpauth.ReasonExpired, TokenID: "a"},
	}
	s := &Server{refusals: make(chan mcpauth.Refusal, len(refusals))}
	for _, r := range refusals {
		if err := s.onRefusal(nil, r); err != nil {
			t.Fatalf("%s: %v", r.Reason, err)
		}
	}
	if got := len(s.refusals); got != len(refusals) {
		t.Fatalf("%d refusals queued, want %d", got, len(refusals))
	}
	if got := s.dropped.Load(); got != 0 {
		t.Fatalf("dropped = %d, want 0", got)
	}
}

// blockingRecorder holds every Record until release is closed.
type blockingRecorder struct {
	release chan struct{}
	fakeRecorder
}

func (b *blockingRecorder) Record(ctx context.Context, e mcpauth.AuditEntry) error {
	<-b.release
	return b.fakeRecorder.Record(ctx, e)
}

// TestAudit_refusalQueueFull: a slow audit never slows a request down. A full
// queue drops the refusal and counts it.
func TestAudit_refusalQueueFull(t *testing.T) {
	t.Parallel()

	rec := &blockingRecorder{release: make(chan struct{})}
	f := newFixture(t, func(o *Options) { o.Recorder = rec })
	body := callBody(t, toolListKinds, map[string]any{})
	const requests = refusalQueueSize + 21

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range requests {
			f.do(t, request{secret: f.revoked, body: body})
		}
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("a request waits for the audit of a refused token")
	}
	if got := f.srv.dropped.Load(); got < 20 {
		t.Errorf("dropped = %d, want at least 20", got)
	}

	close(rec.release)
	if err := f.srv.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := len(rec.all()); n == 0 || n > refusalQueueSize+1 {
		t.Errorf("%d lines written, want between 1 and %d", n, refusalQueueSize+1)
	}
}
