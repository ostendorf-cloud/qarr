// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/ostendorf-cloud/qarr/internal/api"
	"github.com/ostendorf-cloud/qarr/internal/config"
	"github.com/ostendorf-cloud/qarr/internal/qr"
)

const (
	goodKey  = "good-key-good-key-good-key-good-key-0001"
	otherKey = "good-key-good-key-good-key-good-key-0002"
	wrongKey = "wrong-key-wrong-key-wrong-key-wrong-0000"
	peer     = "198.51.100.7:4000"
)

// clock is a time that only moves when a test moves it.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// harness is an API with a fake clock, IDs that count up and a log it keeps.
type harness struct {
	t     *testing.T
	api   *api.API
	clock *clock
	logs  *bytes.Buffer
	reg   *prometheus.Registry
}

type setup struct {
	keys    []string
	proxies []string
	render  func(qr.Config) (*qr.Result, error)
	// tokens is the text of a token file, origins the allowed MCP origins.
	tokens  string
	origins []string
}

func newHarness(t *testing.T, s setup) *harness {
	t.Helper()
	keys := config.Keys{}
	if len(s.keys) > 0 {
		var err error
		if keys, err = config.ParseKeys(strings.Join(s.keys, "\n")); err != nil {
			t.Fatal(err)
		}
	}
	var tokens config.Tokens
	if s.tokens != "" {
		var err error
		if tokens, err = config.ParseTokens(s.tokens); err != nil {
			t.Fatal(err)
		}
	}
	var proxies []netip.Prefix
	for _, p := range s.proxies {
		proxies = append(proxies, netip.MustParsePrefix(p))
	}
	h := &harness{
		t:     t,
		clock: &clock{t: time.Date(2026, time.December, 20, 12, 0, 0, 0, time.UTC)},
		logs:  &bytes.Buffer{},
		reg:   prometheus.NewRegistry(),
	}
	var (
		mu sync.Mutex
		n  int
	)
	h.api = api.New(api.Options{
		Keys:           keys,
		MCPTokens:      tokens,
		MCPOrigins:     s.origins,
		TrustedProxies: proxies,
		Logger:         slog.New(slog.NewJSONHandler(h.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
		Metrics:        api.NewMetrics(h.reg),
		Now:            h.clock.now,
		NewID: func() string {
			mu.Lock()
			defer mu.Unlock()
			n++
			return fmt.Sprintf("req-%d", n)
		},
		Render: s.render,
	})
	return h
}

type call struct {
	method  string
	path    string
	key     string
	body    string
	headers map[string]string
	peer    string
}

func (h *harness) do(c call) *httptest.ResponseRecorder {
	method, path := c.method, c.path
	if method == "" {
		method = http.MethodPost
	}
	if path == "" {
		path = "/v1/codes"
	}
	r := httptest.NewRequestWithContext(h.t.Context(), method, path, strings.NewReader(c.body))
	r.RemoteAddr = peer
	if c.peer != "" {
		r.RemoteAddr = c.peer
	}
	if method == http.MethodPost {
		r.Header.Set("Content-Type", "application/json")
	}
	if c.key != "" {
		r.Header.Set("Authorization", "Bearer "+c.key)
	}
	for name, value := range c.headers {
		r.Header.Set(name, value)
	}
	w := httptest.NewRecorder()
	h.api.Handler().ServeHTTP(w, r)
	return w
}

const hello = `{"v":1,"text":"hello"}`

func problemOf(t *testing.T, w *httptest.ResponseRecorder) api.Problem {
	t.Helper()
	if got := w.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("Content-Type = %q, want application/problem+json (body %q)", got, w.Body.String())
	}
	var p api.Problem
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatalf("the problem is not JSON: %v", err)
	}
	if p.Status != w.Code {
		t.Fatalf("problem status = %d, response status = %d", p.Status, w.Code)
	}
	if p.RequestId == "" || p.RequestId != w.Header().Get("X-Request-ID") {
		t.Fatalf("request_id = %q, header = %q", p.RequestId, w.Header().Get("X-Request-ID"))
	}
	if p.Type != api.AboutBlank {
		t.Fatalf("type = %q", p.Type)
	}
	return p
}

func TestAuth(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		keys  []string
		key   string
		query string
		want  int
	}{
		{"no key", []string{goodKey}, "", "", http.StatusUnauthorized},
		{"wrong key", []string{goodKey}, wrongKey, "", http.StatusUnauthorized},
		{"a prefix of the key", []string{goodKey}, goodKey[:20], "", http.StatusUnauthorized},
		{"right key", []string{goodKey}, goodKey, "", http.StatusOK},
		{"the second of two keys", []string{goodKey, otherKey}, otherKey, "", http.StatusOK},
		{"closed: no key at all", nil, "", "", http.StatusUnauthorized},
		{"closed: a key that looks right", nil, goodKey, "", http.StatusUnauthorized},
		{"a key in the query is never read", []string{goodKey}, "", "?key=" + goodKey, http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t, setup{keys: tt.keys})
			w := h.do(call{path: "/v1/codes" + tt.query, key: tt.key, body: hello})
			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d (%s)", w.Code, tt.want, w.Body.String())
			}
			if tt.want == http.StatusUnauthorized {
				if got := problemOf(t, w).Code; got != api.ErrorCodeUnauthenticated {
					t.Fatalf("code = %q", got)
				}
				if w.Header().Get("WWW-Authenticate") != "Bearer" {
					t.Fatalf("WWW-Authenticate = %q", w.Header().Get("WWW-Authenticate"))
				}
			}
		})
	}
}

func TestAuth_missingAndWrongAreAlike(t *testing.T) {
	t.Parallel()

	for _, keys := range [][]string{{goodKey}, nil} {
		h := newHarness(t, setup{keys: keys})
		missing := h.do(call{body: hello})
		wrong := h.do(call{key: wrongKey, body: hello})
		normalize := func(w *httptest.ResponseRecorder) string {
			return strings.ReplaceAll(w.Body.String(), w.Header().Get("X-Request-ID"), "ID")
		}
		if missing.Code != wrong.Code || normalize(missing) != normalize(wrong) {
			t.Fatalf("a missing and a wrong key differ:\n%d %s\n%d %s", missing.Code, missing.Body, wrong.Code, wrong.Body)
		}
	}
}

func TestAuth_otherSchemes(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{keys: []string{goodKey}})
	for _, header := range []string{"Basic " + goodKey, goodKey, "Bearer", "Bearer  "} {
		w := h.do(call{headers: map[string]string{"Authorization": header}, body: hello})
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Authorization %q: status = %d, want 401", header, w.Code)
		}
	}
	if w := h.do(call{headers: map[string]string{"Authorization": "bearer " + goodKey}, body: hello}); w.Code != http.StatusOK {
		t.Errorf("a lower case scheme: status = %d, want 200", w.Code)
	}
}

func TestKeyLimit(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{keys: []string{goodKey, otherKey}})
	for i := range api.CallsPerMinute {
		if w := h.do(call{key: goodKey, body: hello}); w.Code != http.StatusOK {
			t.Fatalf("call %d: status = %d", i+1, w.Code)
		}
	}
	w := h.do(call{key: goodKey, body: hello})
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("call 61: status = %d, want 429", w.Code)
	}
	if got := problemOf(t, w).Code; got != api.ErrorCodeTooManyRequests {
		t.Fatalf("code = %q", got)
	}
	if wait, err := strconv.Atoi(w.Header().Get("Retry-After")); err != nil || wait < 1 {
		t.Fatalf("Retry-After = %q", w.Header().Get("Retry-After"))
	}
	// Another key has a bucket of its own, and a key that is over its limit is not a failure.
	if w := h.do(call{key: otherKey, body: hello}); w.Code != http.StatusOK {
		t.Fatalf("the second key: status = %d", w.Code)
	}
	if w := h.do(call{key: wrongKey, body: hello}); w.Code != http.StatusUnauthorized {
		t.Fatalf("a wrong key: status = %d, want 401", w.Code)
	}
	h.clock.advance(time.Second)
	if w := h.do(call{key: goodKey, body: hello}); w.Code != http.StatusOK {
		t.Fatalf("a second later: status = %d, want 200", w.Code)
	}
}

func TestFailureBudget(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{keys: []string{goodKey}})
	// A valid key spends nothing, however often it is used.
	for range 5 {
		h.do(call{key: goodKey, body: hello})
	}
	for i := range api.FailuresPerMinute {
		if w := h.do(call{key: wrongKey, body: hello}); w.Code != http.StatusUnauthorized {
			t.Fatalf("failed call %d: status = %d, want 401", i+1, w.Code)
		}
	}
	w := h.do(call{key: wrongKey, body: hello})
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("failed call 11: status = %d, want 429", w.Code)
	}
	wait, err := strconv.Atoi(w.Header().Get("Retry-After"))
	if err != nil || wait < 1 {
		t.Fatalf("Retry-After = %q", w.Header().Get("Retry-After"))
	}
	// A missing key and a valid key from the same address get the same answer.
	for _, c := range []call{{body: hello}, {key: goodKey, body: hello}, {key: goodKey, path: "/v1/other"}} {
		if w := h.do(c); w.Code != http.StatusTooManyRequests {
			t.Fatalf("call %+v from the empty address: status = %d, want 429", c, w.Code)
		}
	}
	// Another address is not affected.
	if w := h.do(call{key: goodKey, body: hello, peer: "198.51.100.8:1"}); w.Code != http.StatusOK {
		t.Fatalf("another address: status = %d, want 200", w.Code)
	}
	// Until a call is back.
	h.clock.advance(time.Duration(wait)*time.Second - time.Millisecond)
	if w := h.do(call{key: goodKey, body: hello}); w.Code != http.StatusTooManyRequests {
		t.Fatalf("just before the wait is over: status = %d, want 429", w.Code)
	}
	h.clock.advance(time.Millisecond)
	if w := h.do(call{key: goodKey, body: hello}); w.Code != http.StatusOK {
		t.Fatalf("after the wait: status = %d, want 200", w.Code)
	}
}

func TestFailureBudget_behindProxy(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{keys: []string{goodKey}, proxies: []string{"10.0.0.0/8"}})
	forwarded := func(client string) call {
		return call{key: wrongKey, body: hello, peer: "10.1.1.1:5000", headers: map[string]string{"X-Forwarded-For": client}}
	}
	for range api.FailuresPerMinute {
		h.do(forwarded("203.0.113.1"))
	}
	if w := h.do(forwarded("203.0.113.1")); w.Code != http.StatusTooManyRequests {
		t.Fatalf("the client behind the proxy: status = %d, want 429", w.Code)
	}
	// Another client behind the same proxy has a budget of its own.
	if w := h.do(forwarded("203.0.113.2")); w.Code != http.StatusUnauthorized {
		t.Fatalf("another client: status = %d, want 401", w.Code)
	}
	// A caller that is no proxy cannot pick its address.
	for range api.FailuresPerMinute {
		h.do(call{key: wrongKey, body: hello, headers: map[string]string{"X-Forwarded-For": "203.0.113.50"}})
	}
	if w := h.do(call{key: wrongKey, body: hello, headers: map[string]string{"X-Forwarded-For": "203.0.113.51"}}); w.Code != http.StatusTooManyRequests {
		t.Fatalf("a forged header changed the address: status = %d, want 429", w.Code)
	}
}

func TestErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		call       call
		render     func(qr.Config) (*qr.Result, error)
		wantStatus int
		wantCode   api.ErrorCode
		wantFields map[string]api.FieldError
	}{
		{"unauthenticated", call{body: hello}, nil, 401, api.ErrorCodeUnauthenticated, nil},
		{"not found below the prefix", call{path: "/v1/nope", key: goodKey}, nil, 404, api.ErrorCodeNotFound, nil},
		{"not found elsewhere", call{path: "/nope"}, nil, 404, api.ErrorCodeNotFound, nil},
		{"method not allowed", call{method: http.MethodGet, key: goodKey}, nil, 405, api.ErrorCodeMethodNotAllowed, nil},
		{"not acceptable", call{key: goodKey, body: hello, headers: map[string]string{"Accept": "text/html"}}, nil, 406, api.ErrorCodeNotAcceptable, nil},
		{"unsupported media type", call{key: goodKey, body: hello, headers: map[string]string{"Content-Type": "text/plain"}}, nil, 415, api.ErrorCodeUnsupportedMediaType, nil},
		{"no content type", call{key: goodKey, body: hello, headers: map[string]string{"Content-Type": ""}}, nil, 415, api.ErrorCodeUnsupportedMediaType, nil},
		{"request too large", call{key: goodKey, body: `{"v":1,"text":"` + strings.Repeat("a", 64<<10) + `"}`}, nil, 413, api.ErrorCodeRequestTooLarge, nil},
		{"not JSON", call{key: goodKey, body: "text=hello"}, nil, 400, api.ErrorCodeInvalidArgument, nil},
		{"a JSON array", call{key: goodKey, body: `[1]`}, nil, 400, api.ErrorCodeInvalidArgument, nil},
		{"an empty body", call{key: goodKey, body: ``}, nil, 400, api.ErrorCodeInvalidArgument, nil},
		{"unsupported version", call{key: goodKey, body: `{"v":2,"text":"hi"}`}, nil, 400, api.ErrorCodeUnsupportedVersion, nil},
		{"no version", call{key: goodKey, body: `{"text":"hi"}`}, nil, 400, api.ErrorCodeUnsupportedVersion, nil},
		{"text required", call{key: goodKey, body: `{"v":1}`}, nil, 400, api.ErrorCodeTextRequired, nil},
		{"low contrast", call{key: goodKey, body: `{"v":1,"text":"hi","style":{"foreground":"#cccccc","background":"#ffffff"}}`}, nil, 400, api.ErrorCodeInvalidConfiguration, nil},
		{"not a color", call{key: goodKey, body: `{"v":1,"text":"hi","style":{"foreground":"red"}}`}, nil, 400, api.ErrorCodeInvalidConfiguration, nil},
		{"text too long for a code", call{key: goodKey, body: `{"v":1,"text":"` + strings.Repeat("a", 3000) + `"}`}, nil, 400, api.ErrorCodeInvalidConfiguration, nil},
		{
			"invalid fields",
			call{key: goodKey, body: `{"v":1,"kind":"sepa","fields":{"name":"Verein","iban":"DE00123456781234567890"}}`},
			nil, 400, api.ErrorCodeInvalidFields,
			map[string]api.FieldError{"iban": {Code: api.IbanChecksum}},
		},
		{
			"invalid fields with a bound",
			call{key: goodKey, body: `{"v":1,"kind":"wifi","fields":{"ssid":"Home","security":"WPA","password":"short"}}`},
			nil, 400, api.ErrorCodeInvalidFields,
			map[string]api.FieldError{"password": {Code: api.TooShort, Min: ptr(8)}},
		},
		{
			"unreadable",
			call{key: goodKey, body: hello},
			func(qr.Config) (*qr.Result, error) { return nil, fmt.Errorf("render: %w", qr.ErrUnreadable) },
			422, api.ErrorCodeUnreadable, nil,
		},
		{
			"internal",
			call{key: goodKey, body: hello},
			func(qr.Config) (*qr.Result, error) { return nil, errors.New("disk on fire, secret-detail") },
			500, api.ErrorCodeInternal, nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t, setup{keys: []string{goodKey}, render: tt.render})
			w := h.do(tt.call)
			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (%s)", w.Code, tt.wantStatus, w.Body)
			}
			p := problemOf(t, w)
			if p.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", p.Code, tt.wantCode)
			}
			var got map[string]api.FieldError
			if p.Fields != nil {
				got = *p.Fields
			}
			if diff := cmp.Diff(tt.wantFields, got); diff != "" {
				t.Fatalf("fields mismatch (-want +got):\n%s", diff)
			}
			// An error never repeats the request, a key or the cause.
			for _, secret := range []string{"hello", goodKey, wrongKey, "secret-detail", "DE00123456781234567890", "Verein"} {
				if strings.Contains(w.Body.String(), secret) {
					t.Fatalf("the error repeats %q: %s", secret, w.Body)
				}
			}
			if tt.wantStatus == http.StatusMethodNotAllowed && w.Header().Get("Allow") != "POST" {
				t.Fatalf("Allow = %q", w.Header().Get("Allow"))
			}
		})
	}
}

func ptr(n int) *int { return &n }

func TestAccept(t *testing.T) {
	t.Parallel()

	tests := []struct {
		accept   string
		wantType string
		want     int
	}{
		{"", "image/png", 200},
		{"*/*", "image/png", 200},
		{"image/*", "image/png", 200},
		{"image/png", "image/png", 200},
		{"image/svg+xml", "image/svg+xml", 200},
		{"text/html, image/svg+xml;q=0.9", "image/svg+xml", 200},
		{"image/svg+xml, image/png", "image/svg+xml", 200},
		{"application/json", "", 406},
		{"text/html", "", 406},
	}
	h := newHarness(t, setup{keys: []string{goodKey}})
	for _, tt := range tests {
		t.Run(tt.accept, func(t *testing.T) {
			w := h.do(call{key: goodKey, body: hello, headers: map[string]string{"Accept": tt.accept}})
			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
			if tt.want == 200 && w.Header().Get("Content-Type") != tt.wantType {
				t.Fatalf("Content-Type = %q, want %q", w.Header().Get("Content-Type"), tt.wantType)
			}
		})
	}
}

func TestBodyLimit(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{keys: []string{goodKey}})
	// A body of exactly the limit is read. It is not a configuration the code can hold, so it is
	// refused later, and not as too large.
	pad := strings.Repeat(" ", 64<<10-len(hello))
	if w := h.do(call{key: goodKey, body: hello + pad}); w.Code != http.StatusOK {
		t.Fatalf("a body of 64 KiB: status = %d, want 200", w.Code)
	}
	if w := h.do(call{key: goodKey, body: hello + pad + " "}); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("a body of 64 KiB and a byte: status = %d, want 413", w.Code)
	}
}

func TestResponses(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{keys: []string{goodKey}})
	body := `{"v":1,"text":"Grüße aus Köln","style":{"shape":"round","foreground":"#0f766e","background":""}}`

	w := h.do(call{key: goodKey, body: body})
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("png: status = %d, type = %q", w.Code, w.Header().Get("Content-Type"))
	}
	for name, want := range map[string]string{
		"Cache-Control": "no-store", "X-Content-Type-Options": "nosniff", "Content-Length": strconv.Itoa(w.Body.Len()),
		"X-Request-ID": "req-1",
	} {
		if got := w.Header().Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	img, err := png.Decode(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatalf("the answer is no PNG: %v", err)
	}
	if text, err := qr.Decode(img); err != nil || text != "Grüße aus Köln" {
		t.Fatalf("the PNG reads back as %q, %v", text, err)
	}

	w = h.do(call{key: goodKey, body: body, headers: map[string]string{"Accept": "image/svg+xml"}})
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("svg: status = %d, type = %q", w.Code, w.Header().Get("Content-Type"))
	}
	if got := w.Header().Get("Content-Security-Policy"); got != "default-src 'none'; sandbox" {
		t.Errorf("Content-Security-Policy = %q", got)
	}
	// The SVG is well formed and has no style element, no style attribute and no script.
	decoder := xml.NewDecoder(bytes.NewReader(w.Body.Bytes()))
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("the SVG is not XML: %v", err)
		}
		if start, ok := token.(xml.StartElement); ok {
			if start.Name.Local == "style" || start.Name.Local == "script" {
				t.Fatalf("the SVG has a %s element", start.Name.Local)
			}
			for _, attr := range start.Attr {
				if attr.Name.Local == "style" || strings.HasPrefix(attr.Name.Local, "on") {
					t.Fatalf("the SVG has the attribute %s", attr.Name.Local)
				}
			}
		}
	}
}

func TestGuidedKinds(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{keys: []string{goodKey}})
	bodies := map[string]string{
		"wifi":  `{"v":1,"kind":"wifi","fields":{"ssid":"Home","security":"WPA","password":"correct horse"}}`,
		"vcard": `{"v":1,"kind":"vcard","fields":{"given":"Ada","family":"Lovelace"}}`,
		"event": `{"v":1,"kind":"event","fields":{"title":"Party","start":"2026-12-24T18:00"}}`,
		"tel":   `{"v":1,"kind":"tel","fields":{"number":"+49 30 1234567"}}`,
		"sepa":  `{"v":1,"kind":"sepa","fields":{"name":"Verein","iban":"DE89370400440532013000"}}`,
	}
	for kind, body := range bodies {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			w := h.do(call{key: goodKey, body: body})
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d: %s", w.Code, w.Body)
			}
		})
	}
}

func TestEventStampsTheClock(t *testing.T) {
	t.Parallel()

	var drawn string
	h := newHarness(t, setup{keys: []string{goodKey}, render: func(cfg qr.Config) (*qr.Result, error) {
		drawn = cfg.Text
		return qr.Render(cfg)
	}})
	h.do(call{key: goodKey, body: `{"v":1,"kind":"event","fields":{"title":"Party","start":"2026-12-24T18:00"}}`})
	if !strings.Contains(drawn, "DTSTAMP:20261220T120000Z") {
		t.Fatalf("the appointment holds no stamp of the injected clock: %q", drawn)
	}
}

func TestHealth(t *testing.T) {
	t.Parallel()

	for _, keys := range [][]string{{goodKey}, nil} {
		h := newHarness(t, setup{keys: keys})
		for _, path := range []string{"/healthz", "/readyz"} {
			if w := h.do(call{method: http.MethodGet, path: path}); w.Code != http.StatusOK {
				t.Errorf("%s: status = %d, want 200 without a key", path, w.Code)
			}
		}
		h.api.SetReady(false)
		if w := h.do(call{method: http.MethodGet, path: "/readyz"}); w.Code != http.StatusServiceUnavailable {
			t.Errorf("/readyz while shutting down: status = %d, want 503", w.Code)
		}
		if w := h.do(call{method: http.MethodGet, path: "/healthz"}); w.Code != http.StatusOK {
			t.Errorf("/healthz while shutting down: status = %d, want 200", w.Code)
		}
	}
}

func TestRequestID(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{keys: []string{goodKey}, proxies: []string{"10.0.0.0/8"}})
	tests := []struct {
		name string
		peer string
		id   string
		want string
	}{
		{"an untrusted peer cannot set it", peer, "client-chosen", "req-1"},
		{"a trusted proxy sets it", "10.1.1.1:1", "proxy-chosen", "proxy-chosen"},
		{"a trusted proxy that sends none", "10.1.1.1:1", "", "req-2"},
		{"a trusted proxy that sends junk", "10.1.1.1:1", "bad id\t\"", "req-3"},
		{"a trusted proxy that sends a long one", "10.1.1.1:1", strings.Repeat("a", 65), "req-4"},
	}
	for _, tt := range tests {
		// The IDs count up in the order of the calls, so the cases run one after the other.
		w := h.do(call{key: goodKey, body: hello, peer: tt.peer, headers: map[string]string{"X-Request-ID": tt.id}})
		if got := w.Header().Get("X-Request-ID"); got != tt.want {
			t.Errorf("%s: X-Request-ID = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestLogs(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{keys: []string{goodKey, otherKey}})
	h.do(call{key: goodKey, body: `{"v":1,"text":"private text"}`})
	h.do(call{key: wrongKey, body: `{"v":1,"text":"private text"}`})
	h.do(call{method: http.MethodGet, path: "/v1/codes?token=" + wrongKey, key: goodKey})
	h.api.Handler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", http.NoBody))

	logs := h.logs.String()
	for _, secret := range []string{
		goodKey, otherKey, wrongKey, "private text", "Bearer", "Authorization", peer, "198.51.100.7",
		config.Keys{}.String() + "x",
	} {
		if strings.Contains(logs, secret) {
			t.Fatalf("the log holds %q:\n%s", secret, logs)
		}
	}

	type line struct {
		Msg       string  `json:"msg"`
		Method    string  `json:"method"`
		Route     string  `json:"route"`
		Status    int     `json:"status"`
		DurationM float64 `json:"duration_ms"`
		RequestID string  `json:"request_id"`
		Keys      int     `json:"keys"`
	}
	var requests []line
	var startup []line
	for _, raw := range strings.Split(strings.TrimSpace(logs), "\n") {
		var l line
		if err := json.Unmarshal([]byte(raw), &l); err != nil {
			t.Fatalf("a log line is no JSON: %q", raw)
		}
		if l.Msg == "request" {
			requests = append(requests, l)
		} else {
			startup = append(startup, l)
		}
	}
	if len(startup) != 2 || startup[0].Keys != 2 || !strings.Contains(startup[1].Msg, "the MCP endpoint is closed") {
		t.Fatalf("start-up lines = %+v, want one that counts 2 keys and one that closes the MCP endpoint", startup)
	}
	want := []line{
		{Msg: "request", Method: "POST", Route: "/v1/codes", Status: 200, RequestID: "req-1"},
		{Msg: "request", Method: "POST", Route: "/v1/codes", Status: 401, RequestID: "req-2"},
		{Msg: "request", Method: "GET", Route: "/v1/codes", Status: 405, RequestID: "req-3"},
		{Msg: "request", Method: "GET", Route: "/healthz", Status: 200, RequestID: "req-4"},
	}
	for i := range requests {
		requests[i].DurationM = 0
	}
	if diff := cmp.Diff(want, requests); diff != "" {
		t.Fatalf("request lines mismatch (-want +got):\n%s", diff)
	}
}

func TestLogs_startUp(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{})
	logs := h.logs.String()
	if strings.Count(logs, "the API is closed") != 1 || strings.Count(logs, "the MCP endpoint is closed") != 1 ||
		strings.Count(logs, "\n") != 2 {
		t.Fatalf("a closed API and a closed MCP endpoint say so once each, got %q", h.logs)
	}
}

func TestLogs_internalErrorHasTheCauseAndNoInput(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{keys: []string{goodKey}, render: func(qr.Config) (*qr.Result, error) {
		return nil, errors.New("the encoder broke")
	}})
	w := h.do(call{key: goodKey, body: hello})
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}
	if !strings.Contains(h.logs.String(), "the encoder broke") || !strings.Contains(h.logs.String(), `"request_id":"req-1"`) {
		t.Fatalf("the log of a failure holds the cause and the request ID, got %s", h.logs)
	}
	if strings.Contains(h.logs.String(), goodKey) || strings.Contains(w.Body.String(), "encoder") {
		t.Fatalf("a key is in the log or the cause is in the answer")
	}
}

func TestPanicIsAnInternalError(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{keys: []string{goodKey}, render: func(qr.Config) (*qr.Result, error) { panic("boom") }})
	w := h.do(call{key: goodKey, body: hello})
	if w.Code != http.StatusInternalServerError || problemOf(t, w).Code != api.ErrorCodeInternal {
		t.Fatalf("status = %d, body %s", w.Code, w.Body)
	}
}

func TestMetrics(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{keys: []string{goodKey}})
	h.do(call{key: goodKey, body: hello})
	h.do(call{key: goodKey, body: hello, headers: map[string]string{"Accept": "image/svg+xml"}})
	h.do(call{key: goodKey, body: `{"v":1,"kind":"tel","fields":{"number":"+49301234567"}}`})
	h.do(call{key: goodKey, body: `{"v":1}`})
	h.do(call{key: wrongKey, body: hello})
	h.do(call{path: "/v1/anything/" + wrongKey})

	families, err := h.reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]float64{}
	for _, family := range families {
		for _, metric := range family.GetMetric() {
			var labels []string
			for _, label := range metric.GetLabel() {
				labels = append(labels, label.GetName()+"="+label.GetValue())
			}
			name := family.GetName() + "{" + strings.Join(labels, ",") + "}"
			if counter := metric.GetCounter(); counter != nil {
				got[name] = counter.GetValue()
			}
			if strings.Contains(name, wrongKey) || strings.Contains(name, goodKey) || strings.Contains(name, "198.51") {
				t.Fatalf("a label holds a key or an address: %s", name)
			}
		}
	}
	want := map[string]float64{
		"qarr_api_requests_total{code=200,route=/v1/codes}": 3,
		"qarr_api_requests_total{code=400,route=/v1/codes}": 1,
		"qarr_api_requests_total{code=401,route=/v1/codes}": 1,
		"qarr_api_requests_total{code=401,route=/v1/}":      1,
		"qarr_codes_total{format=png,kind=free}":            1,
		"qarr_codes_total{format=svg,kind=free}":            1,
		"qarr_codes_total{format=png,kind=tel}":             1,
		"qarr_codes_refused_total{code=text_required}":      1,
		"qarr_codes_refused_total{code=unauthenticated}":    0,
	}
	for name, value := range want {
		if got[name] != value {
			t.Errorf("%s = %v, want %v", name, got[name], value)
		}
	}
}
