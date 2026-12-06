// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ostendorf-cloud/qarr/internal/api"
	"github.com/ostendorf-cloud/qarr/internal/qr"
	"github.com/ostendorf-cloud/qarr/internal/qr/guided"
	"github.com/prometheus/client_golang/prometheus"
)

// fakeCodes keeps what the API reported, one entry per call in order.
type fakeCodes struct {
	mu    sync.Mutex
	calls []string
}

func (f *fakeCodes) Created(surface, format, kind string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "created "+surface+" "+format+" "+kind)
}

func (f *fakeCodes) Refused(surface, reason string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "refused "+surface+" "+reason)
}

func (f *fakeCodes) all() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

func TestAPI_reportsCodesMadeAndRefused(t *testing.T) {
	t.Parallel()

	wifi := `{"v":1,"kind":"wifi","fields":{"ssid":"Home","security":"WPA","password":"secret123"}}`
	tests := []struct {
		name   string
		method string
		body   string
		header func(key string) http.Header
		want   []string
	}{
		{
			name: "free text as png", method: http.MethodPost, body: goodBody,
			header: bearer,
			want:   []string{"created api png free"},
		},
		{
			name: "guided kind as svg", method: http.MethodPost, body: wifi,
			header: func(key string) http.Header {
				h := bearer(key)
				h.Set("Accept", "image/svg+xml")
				return h
			},
			want: []string{"created api svg wifi"},
		},
		{
			name: "guided fields refused", method: http.MethodPost, body: `{"v":1,"kind":"wifi","fields":{}}`,
			header: bearer,
			want:   []string{"refused api invalid_fields"},
		},
		{
			name: "unsupported version", method: http.MethodPost, body: `{"v":2,"text":"x"}`,
			header: bearer,
			want:   []string{"refused api unsupported_version"},
		},
		{
			name: "no text", method: http.MethodPost, body: `{"v":1}`,
			header: bearer,
			want:   []string{"refused api text_required"},
		},
		{
			name: "invalid configuration", method: http.MethodPost, body: `{"v":1,"text":"x","style":{"foreground":"#101010","background":"#111111"}}`,
			header: bearer,
			want:   []string{"refused api invalid_configuration"},
		},
		{
			name: "not a json document", method: http.MethodPost, body: `nope`,
			header: bearer,
			want:   []string{"refused api invalid_configuration"},
		},
		{
			name: "wrong method is other", method: http.MethodGet, body: "",
			header: bearer,
			want:   []string{"refused api method_not_allowed"},
		},
		{
			name: "wrong content type is other", method: http.MethodPost, body: goodBody,
			header: func(key string) http.Header {
				return http.Header{"Authorization": {"Bearer " + key}, "Content-Type": {"text/plain"}}
			},
			want: []string{"refused api unsupported_media_type"},
		},
		{
			name: "no key reports nothing", method: http.MethodPost, body: goodBody,
			header: func(string) http.Header { return http.Header{"Content-Type": {"application/json"}} },
			want:   nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeCodes{}
			r := newRigWith(t, rigOptions{codes: fake})
			r.call(t, tt.method, api.CodesPath, tt.body, tt.header(r.key))
			if got := fake.all(); !slices.Equal(got, tt.want) {
				t.Fatalf("reported = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAPI_reportsAnInternalFailure(t *testing.T) {
	t.Parallel()

	fake := &fakeCodes{}
	r := newRigWith(t, rigOptions{codes: fake})
	r.surface.SetRender(func(qr.Config) (*qr.Result, error) { return nil, errors.New("broken") })
	r.call(t, http.MethodPost, api.CodesPath, goodBody, bearer(r.key))
	if want := []string{"refused api internal"}; !slices.Equal(fake.all(), want) {
		t.Fatalf("reported = %q, want %q", fake.all(), want)
	}
}

func TestAPI_reportsEveryGuidedKind(t *testing.T) {
	t.Parallel()

	bodies := map[guided.Kind]string{
		guided.WiFi:  `{"v":1,"kind":"wifi","fields":{"ssid":"Home","security":"WPA","password":"secret123"}}`,
		guided.VCard: `{"v":1,"kind":"vcard","fields":{"given":"Ada","family":"Lovelace"}}`,
		guided.Event: `{"v":1,"kind":"event","fields":{"title":"Call","start":"2026-12-01T09:00"}}`,
		guided.Tel:   `{"v":1,"kind":"tel","fields":{"number":"123"}}`,
		guided.SEPA:  `{"v":1,"kind":"sepa","fields":{"name":"Max","iban":"DE89 3704 0044 0532 0130 00"}}`,
	}
	for kind, body := range bodies {
		t.Run(string(kind), func(t *testing.T) {
			t.Parallel()
			fake := &fakeCodes{}
			r := newRigWith(t, rigOptions{codes: fake})
			rec := r.call(t, http.MethodPost, api.CodesPath, body, bearer(r.key))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
			}
			if want := []string{"created api png " + string(kind)}; !slices.Equal(fake.all(), want) {
				t.Fatalf("reported = %q, want %q", fake.all(), want)
			}
		})
	}
}

// TestClassify_codesAreCountedReasons fails when Classify answers a code the
// metrics fold into other, so the declared reasons follow Classify.
func TestClassify_codesAreCountedReasons(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{name: "guided fields", err: guided.Errors{"ssid": {Code: guided.CodeControl}}},
		{name: "version", err: qr.ErrVersion},
		{name: "empty", err: qr.ErrEmpty},
		{name: "invalid", err: qr.ErrInvalid},
		{name: "unreadable", err: qr.ErrUnreadable},
		{name: "anything else", err: errors.New("broken")},
	}
	seen := map[string]bool{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			code := api.Classify(tt.err).Code
			if !slices.Contains(qr.Reasons(), code) {
				t.Fatalf("code %q is not a declared reason %v", code, qr.Reasons())
			}
		})
		seen[api.Classify(tt.err).Code] = true
	}
	for _, reason := range qr.Reasons() {
		if !seen[reason] {
			t.Errorf("no error of Classify gives the declared reason %q", reason)
		}
	}
}

// TestAPI_codeMetricsEndToEnd runs the real metrics through the API and reads
// the series back, so a label that is not declared fails here.
func TestAPI_codeMetricsEndToEnd(t *testing.T) {
	t.Parallel()

	reg := prometheus.NewRegistry()
	r := newRigWith(t, rigOptions{codes: qr.NewMetrics(reg)})
	r.call(t, http.MethodPost, api.CodesPath, goodBody, bearer(r.key))
	r.call(t, http.MethodPost, api.CodesPath, `{"v":1}`, bearer(r.key))

	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	var got []string
	for _, family := range families {
		for _, metric := range family.GetMetric() {
			parts := []string{family.GetName()}
			for _, label := range metric.GetLabel() {
				parts = append(parts, label.GetName()+"="+label.GetValue())
			}
			got = append(got, strings.Join(parts, " "))
		}
	}
	slices.Sort(got)
	want := []string{
		"qarr_codes_created_total format=png kind=free surface=api",
		"qarr_codes_refused_total reason=text_required surface=api",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("series = %q, want %q", got, want)
	}
}
