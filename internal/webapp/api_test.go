// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package webapp_test

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/govue/analytics"
	"github.com/ostendorf-cloud/govue/metrics"
	"github.com/ostendorf-cloud/qarr/internal/api"
	"github.com/ostendorf-cloud/qarr/internal/config"
	"github.com/ostendorf-cloud/qarr/internal/webapp"
)

// apiHandler builds the real public handler with counting on and the API
// mounted for one random key, which it returns.
func apiHandler(t *testing.T, fake *fakeUmami) (http.Handler, string, *analytics.Client) {
	t.Helper()

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	key := hex.EncodeToString(raw)
	keys, err := api.NewKeys([]string{api.Digest(key)})
	if err != nil {
		t.Fatalf("NewKeys: %v", err)
	}
	registry := metrics.NewRegistry()
	surface, err := api.New(api.Options{Keys: keys, Registry: registry, Logger: testLogger()})
	if err != nil {
		t.Fatalf("api.New: %v", err)
	}

	siteURL := &url.URL{Scheme: "https", Host: "qarr.test"}
	views, err := webapp.NewViews(config.Config{
		Umami:   analytics.Config{URL: "https://umami.example.test", WebsiteID: umamiID},
		SiteURL: siteURL,
	}, testLogger(), registry, &http.Client{Transport: fake})
	if err != nil {
		t.Fatalf("NewViews: %v", err)
	}
	h, err := webapp.Handler(siteFS(), siteURL, fixtureOperator, testLogger(), views, nil, webapp.WithAPI(surface))
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}
	return h, key, views
}

func post(t *testing.T, h http.Handler, key string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, api.CodesPath, strings.NewReader(`{"v":1,"text":"hello"}`))
	req.RemoteAddr = "203.0.113.7:4000"
	req.Header.Set("User-Agent", visitorUA)
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHandler_ServesTheAPIBehindItsKeyAndCountsNoView(t *testing.T) {
	t.Parallel()

	fake := &fakeUmami{}
	h, key, views := apiHandler(t, fake)

	if rec := post(t, h, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("without a key: status = %d, want 401", rec.Code)
	}
	if rec := post(t, h, key); rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("with a key: status = %d, type %q, want a 200 PNG", rec.Code, rec.Header().Get("Content-Type"))
	}
	// The pages are still pages: one visit is counted, the API calls are not.
	if rec := visit(t, h, "/de/", nil); rec.Code != http.StatusOK {
		t.Fatalf("GET /de/ status = %d, want 200", rec.Code)
	}
	closeViews(t, views)

	urls := urlsOf(t, fake.bodies())
	if len(urls) != 1 || urls[0] != "/de/" {
		t.Fatalf("reported views = %v, want only /de/", urls)
	}
}

// TestHandler_HTTPMetricsDoNotCountTheAPITwice fails when a request lands more
// than once in a family, or when the route is the raw path. The route is the
// pattern of the mux, so a path never becomes a label value.
func TestHandler_HTTPMetricsDoNotCountTheAPITwice(t *testing.T) {
	t.Parallel()

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	key := hex.EncodeToString(raw)
	keys, err := api.NewKeys([]string{api.Digest(key)})
	if err != nil {
		t.Fatalf("NewKeys: %v", err)
	}
	registry := metrics.NewRegistry()
	surface, err := api.New(api.Options{Keys: keys, Registry: registry, Logger: testLogger()})
	if err != nil {
		t.Fatalf("api.New: %v", err)
	}
	h, err := webapp.Handler(siteFS(), &url.URL{Scheme: "https", Host: "qarr.test"}, fixtureOperator, testLogger(), nil, nil,
		webapp.WithAPI(surface), webapp.WithHTTPMetrics(metrics.NewHTTP(registry)))
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}

	post(t, h, key)
	post(t, h, key)
	post(t, h, "")
	visit(t, h, "/de/", nil)

	families, err := registry.Gather()
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	got := map[string]float64{}
	for _, family := range families {
		if family.GetName() != "http_requests_total" && family.GetName() != "qarr_api_requests_total" {
			continue
		}
		for _, m := range family.GetMetric() {
			key := family.GetName()
			for _, l := range m.GetLabel() {
				key += " " + l.GetName() + "=" + l.GetValue()
			}
			got[key] = m.GetCounter().GetValue()
		}
	}
	want := map[string]float64{
		"http_requests_total method=POST route=/api/v1/codes status=200": 2,
		"http_requests_total method=POST route=/api/v1/codes status=401": 1,
		"http_requests_total method=GET route=GET /de/{$} status=200":    1,
		"qarr_api_requests_total status=200":                             2,
		"qarr_api_requests_total status=401":                             1,
	}
	if len(got) != len(want) {
		t.Fatalf("series = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %v, want %v", k, got[k], v)
		}
	}
}

func TestHandler_WithoutTheAPIItsPrefixIsNotFound(t *testing.T) {
	t.Parallel()

	h := newHandler(t, siteFS())
	rec := post(t, h, "anything")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("POST %s status = %d, want 404", api.CodesPath, rec.Code)
	}
}
