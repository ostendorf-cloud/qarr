// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"bytes"
	"encoding/json"
	"image/png"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	govueapi "github.com/ostendorf-cloud/govue/api"
	"github.com/ostendorf-cloud/govue/clientip"
	"github.com/ostendorf-cloud/govue/middleware"
	"github.com/ostendorf-cloud/govue/ratelimit"
	"github.com/ostendorf-cloud/qarr/internal/api"
	"github.com/ostendorf-cloud/qarr/internal/qr"
	"github.com/prometheus/client_golang/prometheus"
)

const goodBody = `{"v":1,"text":"https://example.test/a?b=c"}`

// rig is an API behind a real mux and govue's RequestID, with its logs and
// metrics in reach.
type rig struct {
	handler http.Handler
	key     string
	other   string
	logs    *bytes.Buffer
	reg     *prometheus.Registry
	surface *api.API
}

// rigOptions is what a test changes about the API of a rig.
type rigOptions struct {
	limiter  *ratelimit.Limiter
	failures *ratelimit.Limiter
	resolver *clientip.Resolver
	noKeys   bool
}

func newRig(t *testing.T, limiter *ratelimit.Limiter, withKeys bool) *rig {
	t.Helper()
	return newRigWith(t, rigOptions{limiter: limiter, noKeys: !withKeys})
}

func newRigWith(t *testing.T, o rigOptions) *rig {
	t.Helper()
	r := &rig{key: newKey(t), other: newKey(t), logs: &bytes.Buffer{}, reg: prometheus.NewRegistry()}
	var digests []string
	if !o.noKeys {
		digests = []string{api.Digest(r.key), api.Digest(r.other)}
	}
	keys, err := api.NewKeys(digests)
	if err != nil {
		t.Fatalf("NewKeys: %v", err)
	}
	logger := slog.New(slog.NewJSONHandler(r.logs, nil))
	a, err := api.New(api.Options{
		Keys:           keys,
		Limiter:        o.limiter,
		FailureLimiter: o.failures,
		ClientIP:       o.resolver,
		Registry:       r.reg,
		Logger:         logger,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	r.surface = a
	mux := http.NewServeMux()
	a.Register(mux)
	r.handler = middleware.Chain(mux, middleware.Recover(logger), middleware.RequestID(logger))
	return r
}

// call sends a request and returns the recorded answer.
func (r *rig) call(t *testing.T, method, target, body string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	return r.callFrom(t, "", method, target, body, header)
}

// callFrom is call from a client address, "" for the default of httptest.
func (r *rig) callFrom(t *testing.T, remote, method, target, body string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	if remote != "" {
		req.RemoteAddr = remote
	}
	for name, values := range header {
		req.Header[name] = values
	}
	rec := httptest.NewRecorder()
	r.handler.ServeHTTP(rec, req)
	return rec
}

func bearer(key string) http.Header {
	return http.Header{"Authorization": {"Bearer " + key}, "Content-Type": {"application/json"}}
}

// envelope is govue's one error shape.
type envelope struct {
	Error struct {
		Code      string         `json:"code"`
		Message   string         `json:"message"`
		Details   map[string]any `json:"details"`
		RequestID string         `json:"request_id"`
	} `json:"error"`
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) envelope {
	t.Helper()
	var body envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("the error body is not JSON: %v", err)
	}
	return body
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	return decodeError(t, rec).Error.Code
}

var requestIDField = regexp.MustCompile(`"request_id":"[^"]+"`)

// withoutRequestID is an error body with the one field that differs between
// two requests removed, so two refusals can be compared byte for byte.
func withoutRequestID(rec *httptest.ResponseRecorder) string {
	return requestIDField.ReplaceAllString(rec.Body.String(), `"request_id":""`)
}

func TestAPI_refusesWithoutAValidKey(t *testing.T) {
	t.Parallel()

	r := newRig(t, nil, true)
	wrong := newKey(t)

	tests := []struct {
		name   string
		target string
		header http.Header
	}{
		{name: "no header", target: api.CodesPath, header: http.Header{"Content-Type": {"application/json"}}},
		{name: "wrong key", target: api.CodesPath, header: bearer(wrong)},
		{name: "empty key", target: api.CodesPath, header: http.Header{"Authorization": {"Bearer "}}},
		{name: "another scheme", target: api.CodesPath, header: http.Header{"Authorization": {"Basic " + r.key}}},
		{name: "no scheme", target: api.CodesPath, header: http.Header{"Authorization": {r.key}}},
		{name: "a right key in the query is not read", target: api.CodesPath + "?key=" + r.key, header: http.Header{}},
		{name: "a right key in another header is not read", target: api.CodesPath, header: http.Header{"X-Api-Key": {r.key}}},
		{name: "an unknown path below the prefix", target: "/api/v1/nothing", header: bearer(wrong)},
		{name: "the prefix itself", target: "/api/", header: http.Header{}},
	}
	var want *httptest.ResponseRecorder
	for _, tt := range tests {
		rec := r.call(t, http.MethodPost, tt.target, goodBody, tt.header)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want 401", tt.name, rec.Code)
			continue
		}
		if code := errorCode(t, rec); code != govueapi.CodeUnauthenticated {
			t.Errorf("%s: code = %q", tt.name, code)
		}
		if rec.Header().Get("WWW-Authenticate") != "Bearer" {
			t.Errorf("%s: no Bearer challenge", tt.name)
		}
		// A missing and a wrong key must look the same to the caller. Only
		// the id of the request differs.
		if want == nil {
			want = rec
			continue
		}
		if withoutRequestID(rec) != withoutRequestID(want) || rec.Header().Get("Content-Type") != want.Header().Get("Content-Type") {
			t.Errorf("%s: answers differently from %s", tt.name, tests[0].name)
		}
	}
}

func TestAPI_closedWithoutKeys(t *testing.T) {
	t.Parallel()

	r := newRig(t, nil, false)
	for _, key := range []string{r.key, "", newKey(t)} {
		rec := r.call(t, http.MethodPost, api.CodesPath, goodBody, bearer(key))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401 for every caller of a closed API", rec.Code)
		}
	}
	// Said once at start, not once per refused call.
	if got := strings.Count(r.logs.String(), "closed"); got != 1 {
		t.Fatalf("the log says the API is closed %d times, want once: %q", got, r.logs.String())
	}
}

func TestNewLimiter(t *testing.T) {
	t.Parallel()

	keys, err := api.NewKeys([]string{api.Digest(newKey(t)), api.Digest(newKey(t))})
	if err != nil {
		t.Fatalf("NewKeys: %v", err)
	}
	tests := []struct {
		name string
		keys *api.Keys
	}{
		{name: "two keys", keys: keys},
		{name: "no keys", keys: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			limiter := api.NewLimiter(tt.keys)
			for i := range api.CallsPerMinute {
				if ok, _ := limiter.Take("id"); !ok {
					t.Fatalf("call %d of %d was refused", i+1, api.CallsPerMinute)
				}
			}
			if ok, wait := limiter.Take("id"); ok || wait <= 0 {
				t.Fatalf("the call over the limit: allowed = %v, wait = %v, want refused with a wait", ok, wait)
			}
			if ok, _ := limiter.Take("other"); !ok {
				t.Fatal("one key's calls used up another key's")
			}
		})
	}
}

func TestAPI_drawsACode(t *testing.T) {
	t.Parallel()

	r := newRig(t, nil, true)
	const wantText = "https://example.test/a?b=c"

	tests := []struct {
		name     string
		accept   string
		wantType string
	}{
		{name: "no Accept header", accept: "", wantType: "image/png"},
		{name: "any type", accept: "*/*", wantType: "image/png"},
		{name: "png", accept: "image/png", wantType: "image/png"},
		{name: "any image", accept: "image/*", wantType: "image/png"},
		{name: "svg", accept: "image/svg+xml", wantType: "image/svg+xml"},
		{name: "svg after something it cannot serve", accept: "text/html, image/svg+xml", wantType: "image/svg+xml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			header := bearer(r.key)
			if tt.accept != "" {
				header.Set("Accept", tt.accept)
			}
			rec := r.call(t, http.MethodPost, api.CodesPath, goodBody, header)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200, body %q", rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Content-Type"); got != tt.wantType {
				t.Fatalf("Content-Type = %q, want %q", got, tt.wantType)
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Error("an answer to a POST is stored")
			}
			if tt.wantType == "image/svg+xml" {
				if !strings.HasPrefix(rec.Body.String(), "<svg ") {
					t.Fatalf("not an SVG: %.40q", rec.Body.String())
				}
				if rec.Header().Get("Content-Security-Policy") == "" {
					t.Error("an SVG carries no CSP")
				}
				return
			}
			// What a script gets must read back as what it asked for.
			img, err := png.Decode(rec.Body)
			if err != nil {
				t.Fatalf("not a PNG: %v", err)
			}
			if got, err := qr.Decode(img); err != nil || got != wantText {
				t.Fatalf("read back %q (%v), want %q", got, err, wantText)
			}
		})
	}
}

func TestAPI_honoursTheStyle(t *testing.T) {
	t.Parallel()

	r := newRig(t, nil, true)
	body := `{"v":1,"text":"coloured","style":{"shape":"round","foreground":"#0f766e","background":"#ffffff"}}`
	header := bearer(r.key)
	header.Set("Accept", "image/svg+xml")
	rec := r.call(t, http.MethodPost, api.CodesPath, body, header)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	svg := rec.Body.String()
	if !strings.Contains(svg, `fill="#0f766e"`) || !strings.Contains(svg, "<circle") {
		t.Fatalf("the colour or the shape is missing: %.200q", svg)
	}
}

func TestAPI_refusesARequest(t *testing.T) {
	t.Parallel()

	r := newRig(t, nil, true)
	plain := func() http.Header { return bearer(r.key) }
	withType := func(contentType string) http.Header {
		h := bearer(r.key)
		h.Set("Content-Type", contentType)
		return h
	}
	withAccept := func(accept string) http.Header {
		h := bearer(r.key)
		h.Set("Accept", accept)
		return h
	}

	tests := []struct {
		name     string
		method   string
		body     string
		header   http.Header
		want     int
		wantCode string
	}{
		{name: "GET", method: http.MethodGet, header: plain(), want: http.StatusMethodNotAllowed, wantCode: "method_not_allowed"},
		{name: "PUT", method: http.MethodPut, body: goodBody, header: plain(), want: http.StatusMethodNotAllowed, wantCode: "method_not_allowed"},
		{name: "no content type", method: http.MethodPost, body: goodBody, header: http.Header{"Authorization": bearer(r.key)["Authorization"]}, want: http.StatusUnsupportedMediaType, wantCode: govueapi.CodeUnsupportedMediaType},
		{name: "form content type", method: http.MethodPost, body: goodBody, header: withType("application/x-www-form-urlencoded"), want: http.StatusUnsupportedMediaType, wantCode: govueapi.CodeUnsupportedMediaType},
		{name: "json with a charset", method: http.MethodPost, body: goodBody, header: withType("application/json; charset=utf-8"), want: http.StatusOK},
		{name: "html wanted", method: http.MethodPost, body: goodBody, header: withAccept("text/html"), want: http.StatusNotAcceptable, wantCode: "not_acceptable"},
		{name: "body too large", method: http.MethodPost, body: `{"v":1,"text":"` + strings.Repeat("a", 70<<10) + `"}`, header: plain(), want: http.StatusRequestEntityTooLarge, wantCode: govueapi.CodeRequestTooLarge},
		{name: "not json", method: http.MethodPost, body: "nope", header: plain(), want: http.StatusBadRequest, wantCode: "invalid_configuration"},
		{name: "empty body", method: http.MethodPost, body: "", header: plain(), want: http.StatusBadRequest, wantCode: "invalid_configuration"},
		{name: "unknown version", method: http.MethodPost, body: `{"v":2,"text":"x"}`, header: plain(), want: http.StatusBadRequest, wantCode: "unsupported_version"},
		{name: "no text", method: http.MethodPost, body: `{"v":1}`, header: plain(), want: http.StatusBadRequest, wantCode: "text_required"},
		{name: "a guided kind", method: http.MethodPost, body: `{"v":1,"kind":"wifi","fields":{"ssid":"n"}}`, header: plain(), want: http.StatusBadRequest, wantCode: "guided_kind_unsupported"},
		{name: "modules that do not stand out", method: http.MethodPost, body: `{"v":1,"text":"x","style":{"foreground":"#777777","background":"#888888"}}`, header: plain(), want: http.StatusBadRequest, wantCode: "invalid_configuration"},
		{name: "a text no code holds", method: http.MethodPost, body: `{"v":1,"text":"` + strings.Repeat("a", 5000) + `"}`, header: plain(), want: http.StatusBadRequest, wantCode: "invalid_configuration"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := r.call(t, tt.method, api.CodesPath, tt.body, tt.header)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d, body %.80q", rec.Code, tt.want, rec.Body.String())
			}
			if tt.wantCode == "" {
				return
			}
			if got := errorCode(t, rec); got != tt.wantCode {
				t.Fatalf("code = %q, want %q", got, tt.wantCode)
			}
			if tt.want == http.StatusMethodNotAllowed && rec.Header().Get("Allow") != http.MethodPost {
				t.Fatalf("Allow = %q", rec.Header().Get("Allow"))
			}
			// The reply never repeats what was sent.
			if tt.body != "" && strings.Contains(rec.Body.String(), "aaaa") {
				t.Fatal("the reply repeats the request")
			}
		})
	}
}

func TestAPI_unknownPathBehindAKey(t *testing.T) {
	t.Parallel()

	r := newRig(t, nil, true)
	rec := r.call(t, http.MethodGet, "/api/v1/nothing", "", bearer(r.key))
	if rec.Code != http.StatusNotFound || errorCode(t, rec) != govueapi.CodeNotFound {
		t.Fatalf("status = %d, want 404 not_found", rec.Code)
	}
}

func TestAPI_limitsPerKey(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter := ratelimit.New(2, time.Minute, 10)
	limiter.Now = func() time.Time { return now }
	r := newRig(t, limiter, true)

	for i := range 2 {
		if rec := r.call(t, http.MethodPost, api.CodesPath, goodBody, bearer(r.key)); rec.Code != http.StatusOK {
			t.Fatalf("call %d: status = %d, want 200", i+1, rec.Code)
		}
	}
	rec := r.call(t, http.MethodPost, api.CodesPath, goodBody, bearer(r.key))
	if rec.Code != http.StatusTooManyRequests || errorCode(t, rec) != govueapi.CodeTooManyRequests {
		t.Fatalf("third call: status = %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("a refused call says nothing about when to come back")
	}
	// The limit is the key's own.
	if rec := r.call(t, http.MethodPost, api.CodesPath, goodBody, bearer(r.other)); rec.Code != http.StatusOK {
		t.Fatalf("another key: status = %d, want 200", rec.Code)
	}
	// And it refills.
	now = now.Add(time.Minute)
	if rec := r.call(t, http.MethodPost, api.CodesPath, goodBody, bearer(r.key)); rec.Code != http.StatusOK {
		t.Fatalf("after a minute: status = %d, want 200", rec.Code)
	}
}

func TestAPI_refusedCallersAreNotTracked(t *testing.T) {
	t.Parallel()

	limiter := ratelimit.New(1, time.Minute, 10)
	r := newRig(t, limiter, true)
	for range 5 {
		r.call(t, http.MethodPost, api.CodesPath, goodBody, bearer(newKey(t)))
	}
	if limiter.Len() != 0 {
		t.Fatalf("the limiter tracks %d keys of callers that were refused", limiter.Len())
	}
}

func TestAPI_metricsAndLogsCarryNoKey(t *testing.T) {
	t.Parallel()

	r := newRig(t, nil, true)
	wrong := newKey(t)
	r.call(t, http.MethodPost, api.CodesPath, goodBody, bearer(r.key))
	r.call(t, http.MethodPost, api.CodesPath, goodBody, bearer(wrong))
	r.call(t, http.MethodPost, api.CodesPath, `{"v":1}`, bearer(r.key))

	families, err := r.reg.Gather()
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	counted := map[string]float64{}
	var dump strings.Builder
	for _, family := range families {
		dump.WriteString(family.String())
		if family.GetName() != "qarr_api_requests_total" {
			continue
		}
		for _, m := range family.GetMetric() {
			counted[m.GetLabel()[0].GetValue()] = m.GetCounter().GetValue()
		}
	}
	for status, want := range map[string]float64{"200": 1, "401": 1, "400": 1} {
		if counted[status] != want {
			t.Errorf("requests with status %s = %v, want %v", status, counted[status], want)
		}
	}
	if !strings.Contains(dump.String(), "qarr_api_request_duration_seconds") {
		t.Error("no duration is observed")
	}
	for _, secret := range []string{r.key, r.other, wrong, api.Digest(r.key), api.Digest(r.other)} {
		if strings.Contains(dump.String(), secret) {
			t.Fatal("a key or a digest is in the metrics")
		}
		if strings.Contains(r.logs.String(), secret) {
			t.Fatal("a key or a digest is in the logs")
		}
	}
}

func TestNew_duplicateMetricsFail(t *testing.T) {
	t.Parallel()

	reg := prometheus.NewRegistry()
	if _, err := api.New(api.Options{Registry: reg}); err != nil {
		t.Fatalf("first New: %v", err)
	}
	if _, err := api.New(api.Options{Registry: reg}); err == nil {
		t.Fatal("a second API in one registry was accepted")
	}
}
