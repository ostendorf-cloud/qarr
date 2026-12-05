// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	govueapi "github.com/ostendorf-cloud/govue/api"
	"github.com/ostendorf-cloud/govue/clientip"
	"github.com/ostendorf-cloud/govue/mcpauth"
	"github.com/ostendorf-cloud/qarr/internal/api"
)

// testNow is the clock of every test. The tokens below expire after it.
var testNow = time.Date(2026, time.November, 30, 12, 0, 0, 0, time.UTC)

const (
	tokenExpiry  = "2027-06-30T00:00:00Z"
	endpointPath = Path
	listedOrigin = "https://app.example"
)

// mintSecret makes a secret in the shape of a real one: the prefix and 32
// random bytes. The hash is the SHA-256 of the whole string, as a file holds it.
func mintSecret(t *testing.T) (secret, hash string) {
	t.Helper()
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	secret = TokenPrefix + base64.RawURLEncoding.EncodeToString(b)
	return secret, sum(secret)
}

// fakeRecorder keeps what the audit was given.
type fakeRecorder struct {
	mu      sync.Mutex
	entries []mcpauth.AuditEntry
	err     error
}

func (f *fakeRecorder) Record(_ context.Context, e mcpauth.AuditEntry) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.entries = append(f.entries, e)
	return nil
}

func (f *fakeRecorder) all() []mcpauth.AuditEntry {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]mcpauth.AuditEntry(nil), f.entries...)
}

// fixture is a server with a reader, a writer, an expired and a revoked token.
type fixture struct {
	srv     *Server
	rec     *fakeRecorder
	reader  string
	writer  string
	expired string
	revoked string
	// clients counts the addresses sendRefused has used.
	clients int
}

func newFixture(t *testing.T, mutate ...func(*Options)) *fixture {
	t.Helper()
	f := &fixture{rec: &fakeRecorder{}}
	var hr, hw, he, hv string
	f.reader, hr = mintSecret(t)
	f.writer, hw = mintSecret(t)
	f.expired, he = mintSecret(t)
	f.revoked, hv = mintSecret(t)
	set, err := ParseTokens(
		"reader read " + tokenExpiry + " " + hr + "\n" +
			"writer write " + tokenExpiry + " " + hw + "\n" +
			"expired write 2026-01-01T00:00:00Z " + he + "\n" +
			"revoked write " + tokenExpiry + " " + hv + "\n")
	if err != nil {
		t.Fatal(err)
	}
	// The file has no revocation. A store with one marks the token like this.
	for i := range set.entries {
		if set.entries[i].token.ID == "revoked" {
			at := testNow.Add(-time.Hour)
			set.entries[i].token.RevokedAt = &at
		}
	}
	opts := Options{
		Tokens:   set,
		Origins:  []string{listedOrigin},
		Logger:   infoLogger(),
		Recorder: f.rec,
		Now:      func() time.Time { return testNow },
	}
	for _, m := range mutate {
		m(&opts)
	}
	f.srv, err = New(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.srv.Close(context.Background()) })
	return f
}

// trustedPeer is a resolver that trusts the address httptest gives every request
// as its peer, so a test sets the client address with X-Forwarded-For.
func trustedPeer() *clientip.Resolver {
	return clientip.NewResolver([]netip.Prefix{netip.MustParsePrefix("192.0.2.1/32")})
}

// request is one HTTP request to the endpoint.
type request struct {
	secret string
	origin string
	method string
	body   string
	header map[string]string
}

func (f *fixture) do(t *testing.T, r request) *httptest.ResponseRecorder {
	t.Helper()
	method := r.method
	if method == "" {
		method = http.MethodPost
	}
	req := httptest.NewRequestWithContext(context.Background(), method, endpointPath, strings.NewReader(r.body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if r.secret != "" {
		req.Header.Set("Authorization", "Bearer "+r.secret)
	}
	if r.origin != "" {
		req.Header.Set("Origin", r.origin)
	}
	for k, v := range r.header {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	f.srv.ServeHTTP(w, req)
	return w
}

// rpc is the JSON-RPC body of a method with params.
func rpc(t *testing.T, method string, params any) string {
	t.Helper()
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func callBody(t *testing.T, tool string, args any) string {
	t.Helper()
	return rpc(t, "tools/call", map[string]any{"name": tool, "arguments": args})
}

// content is one element of a tool result.
type content struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Data     string `json:"data"`
	MIMEType string `json:"mimeType"`
}

type toolResult struct {
	Content []content `json:"content"`
	IsError bool      `json:"isError"`
}

// tool calls a tool and reads its result. A transport failure fails the test.
func (f *fixture) tool(t *testing.T, secret, name string, args any) toolResult {
	t.Helper()
	w := f.do(t, request{secret: secret, body: callBody(t, name, args)})
	if w.Code != http.StatusOK {
		t.Fatalf("%s: status = %d, body %s", name, w.Code, w.Body)
	}
	var env struct {
		Result toolResult `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("%s: body %q: %v", name, w.Body, err)
	}
	if env.Error != nil {
		t.Fatalf("%s: protocol error %q", name, env.Error.Message)
	}
	return env.Result
}

// refusalOf reads the JSON body of a tool error.
func refusalOf(t *testing.T, res toolResult) refusal {
	t.Helper()
	if !res.IsError || len(res.Content) != 1 {
		t.Fatalf("result = %+v, want one error text", res)
	}
	var r refusal
	if err := json.Unmarshal([]byte(res.Content[0].Text), &r); err != nil {
		t.Fatalf("error text %q: %v", res.Content[0].Text, err)
	}
	return r
}

func TestEndpoint_guard(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	list := rpc(t, "tools/list", map[string]any{})
	other, _ := mintSecret(t)

	tests := []struct {
		name string
		req  request
		want int
	}{
		{name: "no header", req: request{body: list}, want: http.StatusUnauthorized},
		{name: "unknown secret", req: request{secret: other, body: list}, want: http.StatusUnauthorized},
		{name: "not a secret", req: request{secret: "token", body: list}, want: http.StatusUnauthorized},
		{name: "expired token", req: request{secret: f.expired, body: list}, want: http.StatusUnauthorized},
		{name: "reader", req: request{secret: f.reader, body: list}, want: http.StatusOK},
		{name: "writer", req: request{secret: f.writer, body: list}, want: http.StatusOK},
		{name: "listed origin", req: request{secret: f.reader, origin: listedOrigin, body: list}, want: http.StatusOK},
		{name: "other origin", req: request{secret: f.reader, origin: "https://evil.example", body: list}, want: http.StatusForbidden},
		{name: "null origin", req: request{secret: f.reader, origin: "null", body: list}, want: http.StatusForbidden},
		{name: "other origin without a token", req: request{origin: "https://evil.example", body: list}, want: http.StatusForbidden},
		{name: "get is not served", req: request{secret: f.reader, method: http.MethodGet}, want: http.StatusMethodNotAllowed},
		{name: "delete is not served", req: request{secret: f.reader, method: http.MethodDelete}, want: http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := f.do(t, tt.req).Code; got != tt.want {
				t.Fatalf("status = %d, want %d", got, tt.want)
			}
		})
	}
}

// TestEndpoint_origin pins the Origin rule on its own: with no list, a browser
// page is refused even with a valid token, and a client without Origin passes.
func TestEndpoint_origin(t *testing.T) {
	t.Parallel()

	f := newFixture(t, func(o *Options) { o.Origins = nil })
	list := rpc(t, "tools/list", map[string]any{})
	if got := f.do(t, request{secret: f.reader, origin: listedOrigin, body: list}).Code; got != http.StatusForbidden {
		t.Errorf("origin with no list: status = %d, want %d", got, http.StatusForbidden)
	}
	if got := f.do(t, request{secret: f.reader, body: list}).Code; got != http.StatusOK {
		t.Errorf("no origin: status = %d, want %d", got, http.StatusOK)
	}
}

// TestEndpoint_noTokens: with no token configured the endpoint refuses every
// call, for a nil set and an empty one, whatever the caller sends.
func TestEndpoint_noTokens(t *testing.T) {
	t.Parallel()

	secret, _ := mintSecret(t)
	empty, err := ParseTokens("# nothing\n")
	if err != nil {
		t.Fatal(err)
	}
	for name, set := range map[string]*Tokens{"nil": nil, "empty": empty} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, func(o *Options) { o.Tokens = set })
			for _, body := range []string{
				rpc(t, "tools/list", map[string]any{}),
				callBody(t, toolCreateCode, map[string]any{"text": "x"}),
			} {
				if got := f.do(t, request{secret: secret, body: body}).Code; got != http.StatusUnauthorized {
					t.Errorf("status = %d, want %d", got, http.StatusUnauthorized)
				}
				if got := f.do(t, request{body: body}).Code; got != http.StatusUnauthorized {
					t.Errorf("no header: status = %d, want %d", got, http.StatusUnauthorized)
				}
			}
			if n := len(f.rec.all()); n != 0 {
				t.Errorf("%d audit entries for refused calls, want none", n)
			}
		})
	}
}

func TestEndpoint_callBudget(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	list := rpc(t, "tools/list", map[string]any{})
	for i := range CallsPerMinute {
		if got := f.do(t, request{secret: f.reader, body: list}).Code; got != http.StatusOK {
			t.Fatalf("call %d: status = %d, want %d", i+1, got, http.StatusOK)
		}
	}
	if got := f.do(t, request{secret: f.reader, body: list}).Code; got != http.StatusTooManyRequests {
		t.Fatalf("call over the budget: status = %d, want %d", got, http.StatusTooManyRequests)
	}
	// The budget is the token's own.
	if got := f.do(t, request{secret: f.writer, body: list}).Code; got != http.StatusOK {
		t.Fatalf("another token: status = %d, want %d", got, http.StatusOK)
	}
}

// TestEndpoint_emptyFailureBudget pins the order of the guard: it peeks at the
// failure budget before it reads the token. An address with an empty budget is
// answered 429 whatever it sends, a correct token included, like the API gate.
// The budget is per address, so another address still gets in.
func TestEndpoint_emptyFailureBudget(t *testing.T) {
	t.Parallel()

	f := newFixture(t, func(o *Options) { o.ClientIP = trustedPeer() })
	wrong, _ := mintSecret(t)
	list := rpc(t, "tools/list", map[string]any{})
	for range api.FailedAttemptsPerMinute {
		f.do(t, request{secret: wrong, body: list})
	}
	if got := f.do(t, request{secret: wrong, body: list}).Code; got != http.StatusTooManyRequests {
		t.Fatalf("wrong token over the budget: status = %d, want %d", got, http.StatusTooManyRequests)
	}
	if got := f.do(t, request{secret: f.reader, body: list}).Code; got != http.StatusTooManyRequests {
		t.Fatalf("correct token over the budget: status = %d, want %d", got, http.StatusTooManyRequests)
	}
	other := request{secret: f.reader, body: list, header: map[string]string{"X-Forwarded-For": "198.51.100.7"}}
	if got := f.do(t, other).Code; got != http.StatusOK {
		t.Fatalf("correct token from another address: status = %d, want %d", got, http.StatusOK)
	}
}

// TestEndpoint_oneMessage fails when a body with several messages reaches the
// protocol handler. The budget counts requests, so such a body would run more
// calls than it costs. The array is longer than the whole budget, so a bypass
// shows as tool calls and audit lines.
func TestEndpoint_oneMessage(t *testing.T) {
	t.Parallel()

	call := callBody(t, toolCreateCode, map[string]any{"text": "x"})
	many := "[" + strings.TrimSuffix(strings.Repeat(call+",", CallsPerMinute+10), ",") + "]"
	tests := []struct {
		name   string
		body   string
		header map[string]string
		want   int
	}{
		{"array, no version", many, nil, http.StatusBadRequest},
		{"array, current version", many, map[string]string{"MCP-Protocol-Version": "2025-06-18"}, http.StatusBadRequest},
		{"array, old version", many, map[string]string{"MCP-Protocol-Version": "2025-03-26"}, http.StatusBadRequest},
		{"array of one", "[" + call + "]", nil, http.StatusBadRequest},
		{"array after white space", " \r\n\t" + many, nil, http.StatusBadRequest},
		{"body over the cap", strings.Repeat(" ", maxBody+1) + call, nil, http.StatusRequestEntityTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			if got := f.do(t, request{secret: f.writer, body: tt.body, header: tt.header}).Code; got != tt.want {
				t.Fatalf("status = %d, want %d", got, tt.want)
			}
			if got := f.rec.all(); len(got) != 0 {
				t.Fatalf("audit = %+v, want no entry: no tool may run", got)
			}
			// The refused body cost one request, not its messages.
			if res := f.tool(t, f.writer, toolCreateCode, map[string]any{"text": "x"}); res.IsError {
				t.Fatalf("a call after the refusal: %+v", res)
			}
			if got := f.rec.all(); len(got) != 1 {
				t.Fatalf("audit = %+v, want the one call", got)
			}
		})
	}
}

// TestOneMessage_alone runs oneMessage without the guard in front of it. The
// guard of mcpauth refuses an array and a body over the cap before this handler
// sees them, so a test through the endpoint no longer reaches these checks.
// oneMessage stays as the second line, and this test fails when its array check
// or its cap is removed.
func TestOneMessage_alone(t *testing.T) {
	t.Parallel()

	call := callBody(t, toolCreateCode, map[string]any{"text": "x"})
	tests := []struct {
		name       string
		body       string
		want       int
		wantPassed bool
	}{
		{"one message", call, http.StatusOK, true},
		{"empty body", "", http.StatusOK, true},
		{"array", "[" + call + "," + call + "]", http.StatusBadRequest, false},
		{"array of one", "[" + call + "]", http.StatusBadRequest, false},
		{"array after white space", " \r\n\t[" + call + "]", http.StatusBadRequest, false},
		{"body over the cap", strings.Repeat(" ", maxBody+1) + call, http.StatusRequestEntityTooLarge, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var passed bool
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				passed = true
				got, err := io.ReadAll(r.Body)
				if err != nil || string(got) != tt.body {
					t.Errorf("the next handler read %d bytes (%v), want the body unchanged", len(got), err)
				}
				w.WriteHeader(http.StatusOK)
			})
			req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, endpointPath, strings.NewReader(tt.body))
			w := httptest.NewRecorder()
			oneMessage(next).ServeHTTP(w, req)
			if w.Code != tt.want || passed != tt.wantPassed {
				t.Fatalf("status = %d, passed on = %t, want %d, %t", w.Code, passed, tt.want, tt.wantPassed)
			}
		})
	}
}

// TestEndpoint_bodyCap pins the cap the guard gets from mcpauth.Config. A body
// of exactly maxBody bytes passes, so a cap set below it fails the first case.
// A body of one byte more gets the guard's own JSON answer, not the plain text
// of oneMessage behind it, so a cap that is missing or set above maxBody fails
// the second case. The guard reads the body after the token and the call budget,
// so a refused body runs no tool and writes no audit line.
func TestEndpoint_bodyCap(t *testing.T) {
	t.Parallel()

	list := rpc(t, "tools/list", map[string]any{})
	atCap := list + strings.Repeat(" ", maxBody-len(list))
	overCap := atCap + " "

	t.Run("at the cap", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		if got := f.do(t, request{secret: f.reader, body: atCap}).Code; got != http.StatusOK {
			t.Fatalf("status = %d, want %d", got, http.StatusOK)
		}
	})

	t.Run("over the cap", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		w := f.do(t, request{secret: f.writer, body: overCap})
		if w.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want %d", w.Code, http.StatusRequestEntityTooLarge)
		}
		var env struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
			t.Fatalf("body %q is not the guard's JSON answer: %v", w.Body, err)
		}
		if env.Error.Code != govueapi.CodeRequestTooLarge {
			t.Fatalf("code = %q, want %q", env.Error.Code, govueapi.CodeRequestTooLarge)
		}
		if got := f.rec.all(); len(got) != 0 {
			t.Fatalf("audit = %+v, want no entry: no tool may run", got)
		}
	})
}

// TestEndpoint_budgetsFollowTheClock fails when a limiter reads the wall clock
// instead of Options.Now. It also keeps the budget tests above independent of
// how fast the machine runs.
func TestEndpoint_budgetsFollowTheClock(t *testing.T) {
	t.Parallel()

	var offset atomic.Int64
	f := newFixture(t, func(o *Options) {
		o.Now = func() time.Time { return testNow.Add(time.Duration(offset.Load())) }
	})
	list := rpc(t, "tools/list", map[string]any{})
	wrong, _ := mintSecret(t)

	for range CallsPerMinute {
		f.do(t, request{secret: f.reader, body: list})
	}
	if got := f.do(t, request{secret: f.reader, body: list}).Code; got != http.StatusTooManyRequests {
		t.Fatalf("call budget spent: status = %d, want %d", got, http.StatusTooManyRequests)
	}
	for range api.FailedAttemptsPerMinute {
		if got := f.do(t, request{secret: wrong, body: list}).Code; got != http.StatusUnauthorized {
			t.Fatalf("failed token within budget: status = %d, want %d", got, http.StatusUnauthorized)
		}
	}
	if got := f.do(t, request{secret: wrong, body: list}).Code; got != http.StatusTooManyRequests {
		t.Fatalf("failure budget spent: status = %d, want %d", got, http.StatusTooManyRequests)
	}

	offset.Add(int64(2 * time.Minute))
	if got := f.do(t, request{secret: f.reader, body: list}).Code; got != http.StatusOK {
		t.Fatalf("call after the window: status = %d, want %d", got, http.StatusOK)
	}
	if got := f.do(t, request{secret: wrong, body: list}).Code; got != http.StatusUnauthorized {
		t.Fatalf("failed token after the window: status = %d, want %d", got, http.StatusUnauthorized)
	}
}

func TestTools_list(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	w := f.do(t, request{secret: f.reader, body: rpc(t, "tools/list", map[string]any{})})
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", w.Code, w.Body)
	}
	var env struct {
		Result struct {
			Tools []struct {
				Name        string          `json:"name"`
				InputSchema json.RawMessage `json:"inputSchema"`
				Annotations struct {
					ReadOnlyHint bool `json:"readOnlyHint"`
				} `json:"annotations"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, tl := range env.Result.Tools {
		got[tl.Name] = true
		if !json.Valid(tl.InputSchema) || !bytes.Contains(tl.InputSchema, []byte(`"type"`)) {
			t.Errorf("%s: input schema %s", tl.Name, tl.InputSchema)
		}
		if !tl.Annotations.ReadOnlyHint {
			t.Errorf("%s: readOnlyHint is not set", tl.Name)
		}
	}
	for _, name := range []string{toolListKinds, toolCreateCode, toolCreateCodes} {
		if !got[name] {
			t.Errorf("tool %s is not listed", name)
		}
	}
	if len(got) != 3 {
		t.Errorf("%d tools listed, want 3", len(got))
	}
}

func TestTool_listGuidedKinds(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	res := f.tool(t, f.reader, toolListKinds, map[string]any{})
	if res.IsError || len(res.Content) != 1 {
		t.Fatalf("result = %+v", res)
	}
	var body struct {
		Kinds []struct {
			Kind   string `json:"kind"`
			Fields []struct {
				Key string `json:"key"`
			} `json:"fields"`
		} `json:"kinds"`
		Formats  []string `json:"formats"`
		MaxCodes int      `json:"maxCodes"`
	}
	if err := json.Unmarshal([]byte(res.Content[0].Text), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Kinds) != 5 || body.MaxCodes != MaxCodes || len(body.Formats) != 2 {
		t.Fatalf("answer = %+v", body)
	}
	for _, k := range body.Kinds {
		if len(k.Fields) == 0 {
			t.Errorf("kind %q has no fields", k.Kind)
		}
	}
	// A reader and a writer may both list.
	if res := f.tool(t, f.writer, toolListKinds, map[string]any{}); res.IsError {
		t.Errorf("writer: %+v", res)
	}
	got := f.rec.all()
	if len(got) != 2 || got[0].Action != toolListKinds || got[0].Subject != "ok" || got[0].TokenID != "reader" {
		t.Errorf("audit = %+v", got)
	}
}

func TestTool_create(t *testing.T) {
	t.Parallel()

	wifi := map[string]any{"kind": "wifi", "fields": map[string]any{"ssid": "Home", "security": "WPA", "password": "secret123"}}
	tests := []struct {
		name        string
		tool        string
		args        any
		wantErr     string
		wantImages  int
		wantSVGs    int
		wantOutcome string
		wantDetails []string
	}{
		{
			name: "free text png", tool: toolCreateCode, args: map[string]any{"text": "https://example.com"},
			wantImages: 1, wantOutcome: "ok",
		},
		{
			name: "free text svg", tool: toolCreateCode, args: map[string]any{"text": "https://example.com", "format": "svg"},
			wantSVGs: 1, wantOutcome: "ok",
		},
		{
			name: "guided wifi", tool: toolCreateCode, args: wifi,
			wantImages: 1, wantOutcome: "ok",
		},
		{
			name: "styled", tool: toolCreateCode,
			args:       map[string]any{"text": "x", "style": map[string]any{"shape": "round", "foreground": "#112233", "background": ""}},
			wantImages: 1, wantOutcome: "ok",
		},
		{
			name: "unknown format", tool: toolCreateCode, args: map[string]any{"text": "x", "format": "gif"},
			wantErr: codeUnsupportedFmt, wantOutcome: "refused:" + codeUnsupportedFmt,
		},
		{
			name: "guided fields missing", tool: toolCreateCode, args: map[string]any{"kind": "wifi", "fields": map[string]any{}},
			wantErr: "invalid_fields", wantOutcome: "refused:invalid_fields",
		},
		{
			name: "no text", tool: toolCreateCode, args: map[string]any{},
			wantErr: "text_required", wantOutcome: "refused:text_required",
		},
		{
			name: "low contrast", tool: toolCreateCode,
			args:    map[string]any{"text": "x", "style": map[string]any{"foreground": "#101010", "background": "#111111"}},
			wantErr: "invalid_configuration", wantOutcome: "refused:invalid_configuration",
		},
		{
			name: "three codes", tool: toolCreateCodes,
			args:       map[string]any{"codes": []any{map[string]any{"text": "a"}, wifi, map[string]any{"text": "c"}}},
			wantImages: 3, wantOutcome: "ok:3",
		},
		{
			name: "three svg codes", tool: toolCreateCodes,
			args:     map[string]any{"codes": []any{map[string]any{"text": "a"}, map[string]any{"text": "b"}}, "format": "svg"},
			wantSVGs: 2, wantOutcome: "ok:2",
		},
		{
			name: "no codes", tool: toolCreateCodes, args: map[string]any{"codes": []any{}},
			wantErr: codeNoCodes, wantOutcome: "refused:" + codeNoCodes,
		},
		{
			name: "too many codes", tool: toolCreateCodes, args: map[string]any{"codes": manyCodes(MaxCodes + 1)},
			wantErr: codeTooManyCodes, wantOutcome: "refused:" + codeTooManyCodes,
		},
		{
			name: "the most codes", tool: toolCreateCodes, args: map[string]any{"codes": manyCodes(MaxCodes), "format": "svg"},
			wantSVGs: MaxCodes, wantOutcome: "ok:20",
		},
		{
			name: "one bad code stops all", tool: toolCreateCodes,
			args:    map[string]any{"codes": []any{map[string]any{"text": "a"}, map[string]any{"kind": "wifi"}, map[string]any{}}},
			wantErr: codeInvalidCodes, wantOutcome: "refused:" + codeInvalidCodes, wantDetails: []string{"1", "2"},
		},
		{
			name: "unknown format for many", tool: toolCreateCodes,
			args:    map[string]any{"codes": []any{map[string]any{"text": "a"}}, "format": "pdf"},
			wantErr: codeUnsupportedFmt, wantOutcome: "refused:" + codeUnsupportedFmt,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			res := f.tool(t, f.writer, tt.tool, tt.args)

			if tt.wantErr != "" {
				r := refusalOf(t, res)
				if r.Code != tt.wantErr {
					t.Fatalf("code = %q (%s), want %q", r.Code, r.Message, tt.wantErr)
				}
				var keys []string
				for k := range r.Details {
					keys = append(keys, k)
				}
				if len(tt.wantDetails) > 0 && len(keys) != len(tt.wantDetails) {
					t.Fatalf("details = %v, want keys %v", r.Details, tt.wantDetails)
				}
				for _, k := range tt.wantDetails {
					if _, ok := r.Details[k]; !ok {
						t.Fatalf("details = %v, want key %q", r.Details, k)
					}
				}
			} else {
				if res.IsError {
					t.Fatalf("result = %+v", res)
				}
				var images, svgs int
				for _, c := range res.Content[1:] {
					switch {
					case c.Type == "image" && c.MIMEType == "image/png":
						raw, err := base64.StdEncoding.DecodeString(c.Data)
						if err != nil || !bytes.HasPrefix(raw, []byte("\x89PNG\r\n\x1a\n")) {
							t.Fatalf("image is not a PNG: %v", err)
						}
						images++
					case c.Type == "text" && strings.Contains(c.Text, "<svg"):
						svgs++
					default:
						t.Fatalf("unexpected content %+v", c)
					}
				}
				if images != tt.wantImages || svgs != tt.wantSVGs {
					t.Fatalf("images, svgs = %d, %d, want %d, %d", images, svgs, tt.wantImages, tt.wantSVGs)
				}
				var note struct {
					Codes []struct {
						Index int    `json:"index"`
						Level string `json:"level"`
					} `json:"codes"`
				}
				if err := json.Unmarshal([]byte(res.Content[0].Text), &note); err != nil {
					t.Fatalf("note %q: %v", res.Content[0].Text, err)
				}
				if len(note.Codes) != images+svgs {
					t.Fatalf("note lists %d codes, answer holds %d", len(note.Codes), images+svgs)
				}
			}

			got := f.rec.all()
			if len(got) != 1 || got[0].Action != tt.tool || got[0].Subject != tt.wantOutcome || got[0].TokenID != "writer" {
				t.Fatalf("audit = %+v, want one %s entry of the writer with outcome %q", got, tt.tool, tt.wantOutcome)
			}
		})
	}
}

func manyCodes(n int) []any {
	codes := make([]any, n)
	for i := range codes {
		codes[i] = map[string]any{"text": "code " + strings.Repeat("x", i)}
	}
	return codes
}

// TestScopes fails when the scope check is removed: a reader must not create.
func TestScopes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		secret      func(*fixture) string
		tool        string
		args        any
		wantDenied  bool
		wantOutcome string
	}{
		{"reader lists", func(f *fixture) string { return f.reader }, toolListKinds, map[string]any{}, false, "ok"},
		{"reader creates one", func(f *fixture) string { return f.reader }, toolCreateCode, map[string]any{"text": "x"}, true, "denied"},
		{"reader creates many", func(f *fixture) string { return f.reader }, toolCreateCodes, map[string]any{"codes": manyCodes(2)}, true, "denied"},
		{"writer lists", func(f *fixture) string { return f.writer }, toolListKinds, map[string]any{}, false, "ok"},
		{"writer creates one", func(f *fixture) string { return f.writer }, toolCreateCode, map[string]any{"text": "x"}, false, "ok"},
		{"writer creates many", func(f *fixture) string { return f.writer }, toolCreateCodes, map[string]any{"codes": manyCodes(2)}, false, "ok:2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			res := f.tool(t, tt.secret(f), tt.tool, tt.args)
			if tt.wantDenied {
				if r := refusalOf(t, res); r.Code != codePermissionDenied {
					t.Fatalf("code = %q, want %q", r.Code, codePermissionDenied)
				}
				for _, c := range res.Content {
					if c.Type == "image" || strings.Contains(c.Text, "<svg") {
						t.Fatalf("a denied call answered with a code: %+v", c)
					}
				}
			} else if res.IsError {
				t.Fatalf("result = %+v", res)
			}
			got := f.rec.all()
			if len(got) != 1 || got[0].Subject != tt.wantOutcome {
				t.Fatalf("audit = %+v, want one entry with outcome %q", got, tt.wantOutcome)
			}
		})
	}
}

// TestAudit_failure fails when the audit is removed or ignores its error: a
// call that cannot be recorded is answered with no code.
func TestAudit_failure(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.rec.err = errors.New("the audit sink is down")
	for _, tl := range []struct {
		name   string
		secret string
		args   any
	}{
		{toolListKinds, f.reader, map[string]any{}},
		{toolCreateCode, f.writer, map[string]any{"text": "x"}},
		{toolCreateCodes, f.writer, map[string]any{"codes": manyCodes(2)}},
		{toolCreateCode, f.reader, map[string]any{"text": "x"}},
	} {
		res := f.tool(t, tl.secret, tl.name, tl.args)
		if r := refusalOf(t, res); r.Code != codeAuditUnavailable {
			t.Errorf("%s: code = %q, want %q", tl.name, r.Code, codeAuditUnavailable)
		}
		if strings.Contains(res.Content[0].Text, "the audit sink is down") {
			t.Errorf("%s: the answer quotes the recorder's error", tl.name)
		}
	}
}

// TestAudit_everyCall: every call is recorded once, the denied ones too, and a
// request the guard refused is not a call. A refused token has its own line,
// see TestAudit_refusedToken.
func TestAudit_everyCall(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.tool(t, f.reader, toolListKinds, map[string]any{})
	f.tool(t, f.reader, toolCreateCode, map[string]any{"text": "x"})
	f.tool(t, f.writer, toolCreateCode, map[string]any{"text": "x"})
	f.do(t, request{body: callBody(t, toolCreateCode, map[string]any{"text": "x"})})

	want := []mcpauth.AuditEntry{
		{TokenID: "reader", Owner: "reader", Action: toolListKinds, Subject: "ok"},
		{TokenID: "reader", Owner: "reader", Action: toolCreateCode, Subject: "denied"},
		{TokenID: "writer", Owner: "writer", Action: toolCreateCode, Subject: "ok"},
	}
	got := f.rec.all()
	if len(got) != len(want) {
		t.Fatalf("audit = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

// TestAudit_beforeTheBody fails when the audit moves back into the tool body:
// the SDK answers a call to an unknown tool, arguments that break the input
// schema and arguments that do not unmarshal before any body runs, and each is
// still one audit line, with no argument in it.
func TestAudit_beforeTheBody(t *testing.T) {
	t.Parallel()

	secretText := "payload-" + randomHex(t, 16)
	tests := []struct {
		name        string
		tool        string
		args        any
		wantTool    string
		wantOutcome string
	}{
		{"unknown tool", "no_such_" + secretText, map[string]any{}, toolUnknown, outcomeUnknownTool},
		{"text of the wrong type", toolCreateCode, map[string]any{"text": 5}, toolCreateCode, outcomeInvalidArguments},
		{"field of the wrong type", toolCreateCode, map[string]any{"fields": map[string]any{"ssid": 5}}, toolCreateCode, outcomeInvalidArguments},
		{"unknown argument", toolCreateCode, map[string]any{"text": secretText, "extra": secretText}, toolCreateCode, outcomeInvalidArguments},
		{"codes missing", toolCreateCodes, map[string]any{"format": "png"}, toolCreateCodes, outcomeInvalidArguments},
		{"codes of the wrong type", toolCreateCodes, map[string]any{"codes": secretText}, toolCreateCodes, outcomeInvalidArguments},
		{"arguments of the wrong type", toolListKinds, []any{secretText}, toolListKinds, outcomeInvalidArguments},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			w := f.do(t, request{secret: f.writer, body: callBody(t, tt.tool, tt.args)})
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, body %s", w.Code, w.Body)
			}
			got := f.rec.all()
			want := mcpauth.AuditEntry{TokenID: "writer", Owner: "writer", Action: tt.wantTool, Subject: tt.wantOutcome}
			if len(got) != 1 || got[0] != want {
				t.Fatalf("audit = %+v, want exactly %+v", got, want)
			}
		})
	}
}

// TestAudit_onceWhenTheBodyRuns: a call that reaches its body is recorded by
// the middleware alone, so a second line would show as a second entry.
func TestAudit_onceWhenTheBodyRuns(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.tool(t, f.writer, toolCreateCodes, map[string]any{"codes": manyCodes(3)})
	f.tool(t, f.writer, toolCreateCode, map[string]any{"text": "x", "format": "gif"})
	want := []mcpauth.AuditEntry{
		{TokenID: "writer", Owner: "writer", Action: toolCreateCodes, Subject: "ok:3"},
		{TokenID: "writer", Owner: "writer", Action: toolCreateCode, Subject: "refused:" + codeUnsupportedFmt},
	}
	got := f.rec.all()
	if len(got) != len(want) {
		t.Fatalf("audit = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

// TestAudit_beforeTheBodyFailure: a call the SDK answered is not answered
// with its own result when the audit is down either.
func TestAudit_beforeTheBodyFailure(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.rec.err = errors.New("the audit sink is down")
	res := f.tool(t, f.writer, toolCreateCode, map[string]any{"text": 5})
	if r := refusalOf(t, res); r.Code != codeAuditUnavailable {
		t.Fatalf("code = %q, want %q", r.Code, codeAuditUnavailable)
	}
}

// TestAudit_logLine runs the real recorder and reads the line back. It holds no
// token, no text of the request and no client address.
func TestAudit_logLine(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	f := newFixture(t, func(o *Options) {
		o.Recorder = nil
		o.Logger = logger
	})
	text := "payload-" + randomHex(t, 16)
	if res := f.tool(t, f.writer, toolCreateCode, map[string]any{"text": text}); res.IsError {
		t.Fatalf("result = %+v", res)
	}

	var line map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatalf("log line %q: %v", raw, err)
		}
		if m["audit"] == true {
			line = m
		}
	}
	if line == nil {
		t.Fatalf("no audit line in %s", buf.String())
	}
	if line["token"] != "writer" || line["tool"] != toolCreateCode || line["outcome"] != "ok" {
		t.Errorf("line = %v", line)
	}
	all := buf.String()
	for what, secret := range map[string]string{
		"the payload":    text,
		"the token":      f.writer,
		"the token hash": sum(f.writer),
		"the address":    "192.0.2.1",
	} {
		if strings.Contains(all, secret) {
			t.Errorf("the log holds %s", what)
		}
	}
}

// infoLogger is a logger that keeps the audit line, in a buffer nobody reads.
// slog.DiscardHandler would not do: it reports every level as disabled.
func infoLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
}

// errorsOnly is a logger that drops the info line of the audit.
func errorsOnly() *slog.Logger {
	return slog.New(slog.NewTextHandler(&bytes.Buffer{}, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestLogRecorder(t *testing.T) {
	t.Parallel()

	entry := mcpauth.AuditEntry{TokenID: "a", Owner: "a", Action: toolCreateCode, Subject: "ok"}
	tests := []struct {
		name string
		rec  LogRecorder
		want error
	}{
		{name: "info", rec: LogRecorder{Logger: infoLogger()}},
		{name: "no logger", rec: LogRecorder{}, want: ErrAuditDisabled},
		{
			name: "error level drops the line",
			rec:  LogRecorder{Logger: errorsOnly()},
			want: ErrAuditDisabled,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := tt.rec.Record(context.Background(), entry); !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

func oneToken(t *testing.T) *Tokens {
	t.Helper()
	_, hash := mintSecret(t)
	set, err := ParseTokens("agent read " + tokenExpiry + " " + hash)
	if err != nil {
		t.Fatal(err)
	}
	return set
}

func TestNew(t *testing.T) {
	t.Parallel()

	quiet := errorsOnly()
	loud := infoLogger()
	tests := []struct {
		name    string
		opts    Options
		wantErr error
		anyErr  bool
	}{
		{name: "no logger", opts: Options{}, anyErr: true},
		{name: "logger drops info", opts: Options{Logger: quiet, Tokens: oneToken(t)}, wantErr: ErrAuditDisabled},
		{name: "logger drops info and no token", opts: Options{Logger: quiet}},
		{name: "own recorder on a quiet logger", opts: Options{Logger: quiet, Recorder: &fakeRecorder{}}},
		{name: "defaults", opts: Options{Logger: loud}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := New(tt.opts)
			switch {
			case tt.anyErr:
				if err == nil {
					t.Fatal("error = nil")
				}
			case !errors.Is(err, tt.wantErr):
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestRegister(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	mux := http.NewServeMux()
	f.srv.Register(mux)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, Path, strings.NewReader(rpc(t, "tools/list", map[string]any{})))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+f.reader)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if !strings.HasPrefix(Path, "/api/") {
		t.Fatalf("Path = %q, want a path under /api/ so the page view counter skips it", Path)
	}
}
