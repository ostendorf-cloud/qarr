// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package webapp_test

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ostendorf-cloud/qarr/internal/config"
	"github.com/ostendorf-cloud/qarr/internal/webapp"
)

// sitemapOf builds a sitemap listing the given locs.
func sitemapOf(locs ...string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for _, loc := range locs {
		b.WriteString("<url><loc>" + loc + "</loc></url>")
	}
	b.WriteString("</urlset>")
	return b.String()
}

var allLocs = []string{
	"https://qarr.test/de/", "https://qarr.test/en/",
	"https://qarr.test/de/imprint", "https://qarr.test/en/imprint",
	"https://qarr.test/de/privacy", "https://qarr.test/en/privacy",
}

// siteFS is a stand-in for the prerendered dist: the pages and the sitemap
// the build writes, plus an asset. Every HTML file carries the operator
// placeholder, as every file made from web/index.html does.
func siteFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html":              {Data: []byte("<!doctype html><title>template</title>" + placeholderTag)},
		"sitemap.xml":             {Data: []byte(sitemapOf(allLocs...))},
		"de/index.html":           {Data: []byte("page de home" + placeholderTag)},
		"en/index.html":           {Data: []byte("page en home" + placeholderTag)},
		"de/imprint/index.html":   {Data: []byte("page de imprint" + legalTokens + placeholderTag)},
		"en/imprint/index.html":   {Data: []byte("page en imprint" + legalTokens + placeholderTag)},
		"de/privacy/index.html":   {Data: []byte("page de privacy" + legalTokens + placeholderTag)},
		"en/privacy/index.html":   {Data: []byte("page en privacy" + legalTokens + placeholderTag)},
		"assets/app.js":           {Data: []byte("console.log(2)")},
		"de/secret/index.html":    {Data: []byte("not in the sitemap" + placeholderTag)},
		"de/imprint/other.html":   {Data: []byte("other" + placeholderTag)},
		"assets/nested/file.json": {Data: []byte("{}")},
	}
}

func newHandler(t *testing.T, dist fs.FS) http.Handler {
	t.Helper()
	return handlerFor(t, dist, fixtureOperator)
}

// TestHandler_ReplacesTheBakedInOriginBySiteURL proves the canonical and
// hreflang links and the sitemap carry SITE_URL, not the origin of the build.
func TestHandler_ReplacesTheBakedInOriginBySiteURL(t *testing.T) {
	t.Parallel()

	built := config.DefaultSiteURL
	page := `<link rel="canonical" href="` + built + `/de/"><link rel="alternate" hreflang="en" href="` + built + `/en/">`
	dist := siteFS()
	dist["sitemap.xml"] = &fstest.MapFile{Data: []byte(sitemapOf(
		built+"/de/", built+"/en/", built+"/de/imprint", built+"/en/imprint", built+"/de/privacy", built+"/en/privacy"))}
	dist["de/index.html"] = &fstest.MapFile{Data: []byte(page + placeholderTag)}
	served := page + injectedTag(t, fixtureOperator)

	site := &url.URL{Scheme: "https", Host: "staging.example.test:8443"}
	h, err := webapp.Handler(dist, site, fixtureOperator, testLogger(), nil, nil)
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}

	body := get(t, h, "/de/", nil).Body.String()
	want := `<link rel="canonical" href="https://staging.example.test:8443/de/"><link rel="alternate" hreflang="en" href="https://staging.example.test:8443/en/">` + injectedTag(t, fixtureOperator)
	if body != want {
		t.Errorf("page = %q, want %q", body, want)
	}
	sitemap := get(t, h, "/sitemap.xml", nil).Body.String()
	if strings.Contains(sitemap, built) || !strings.Contains(sitemap, "<loc>https://staging.example.test:8443/de/privacy</loc>") {
		t.Errorf("sitemap = %q, want every loc under SITE_URL", sitemap)
	}

	// The default origin leaves the files as built.
	h, err = webapp.Handler(dist, &url.URL{Scheme: "https", Host: "qarr.de"}, fixtureOperator, testLogger(), nil, nil)
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}
	if got := get(t, h, "/de/", nil).Body.String(); got != served {
		t.Errorf("page with the default origin = %q, want it unchanged", got)
	}
}

func get(t *testing.T, h http.Handler, target string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
	for k, v := range header {
		req.Header[k] = v
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHandler_ServesEveryPageOfTheSitemapAtItsExactPath(t *testing.T) {
	t.Parallel()

	h := newHandler(t, siteFS())
	tag := injectedTag(t, fixtureOperator)
	cases := map[string]string{
		"/de/":           "page de home" + tag,
		"/en/":           "page en home" + tag,
		"/de/imprint":    "page de imprint" + filledFixtureTokens + tag,
		"/en/imprint":    "page en imprint" + filledFixtureTokens + tag,
		"/de/privacy":    "page de privacy" + filledFixtureTokens + tag,
		"/en/privacy":    "page en privacy" + filledFixtureTokens + tag,
		"/assets/app.js": "console.log(2)",
	}
	for path, want := range cases {
		rec := get(t, h, path, nil)
		if rec.Code != http.StatusOK || rec.Body.String() != want {
			t.Errorf("GET %s = %d %q, want 200 %q", path, rec.Code, rec.Body.String(), want)
		}
	}
	if ct := get(t, h, "/en/privacy", nil).Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("page content type = %q", ct)
	}
	if rec := get(t, h, "/sitemap.xml", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/de/privacy") {
		t.Errorf("GET /sitemap.xml = %d, want the sitemap", rec.Code)
	}
}

func TestHandler_ServesNothingTheSitemapDoesNotList(t *testing.T) {
	t.Parallel()

	h := newHandler(t, siteFS())
	for _, path := range []string{
		"/de/secret",   // a file exists, the sitemap does not list it
		"/de/imprint/", // a trailing slash is not the page
		"/de/imprint/index.html",
		"/de/privacy/",
		"/de", // no trailing slash on the language root
		"/fr/",
		"/terms", // qarr has no terms page
		"/agb",
		"/de/terms",
		"/assets/",
		"/assets/nested/",
	} {
		rec := get(t, h, path, nil)
		if rec.Code == http.StatusOK {
			t.Errorf("GET %s = 200, want no page", path)
		}
	}
}

func TestHandler_RootRedirectsToTheLanguageOfTheVisitor(t *testing.T) {
	t.Parallel()

	h := newHandler(t, siteFS())
	cases := []struct {
		accept string
		want   string
	}{
		{"", "/de/"},
		{"en-GB,en;q=0.9", "/en/"},
		{"de-AT,de;q=0.9", "/de/"},
		{"fr", "/de/"},
	}
	for _, tc := range cases {
		rec := get(t, h, "/", http.Header{"Accept-Language": {tc.accept}})
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != tc.want {
			t.Errorf("GET / with %q = %d %q, want 302 %s", tc.accept, rec.Code, rec.Header().Get("Location"), tc.want)
		}
	}
}

func TestHandler_LegalRoutesRedirectToTheMatchingLocalePage(t *testing.T) {
	t.Parallel()

	h := newHandler(t, siteFS())
	en := http.Header{"Accept-Language": {"en"}}
	cases := []struct {
		path   string
		header http.Header
		want   string
	}{
		{"/imprint", en, "/en/imprint"},
		{"/imprint", nil, "/de/imprint"},
		{"/privacy", en, "/en/privacy"},
		{"/privacy/", en, "/en/privacy"},
		// The German aliases always go to the German page.
		{"/impressum", en, "/de/imprint"},
		{"/impressum", nil, "/de/imprint"},
		{"/datenschutz", en, "/de/privacy"},
		{"/datenschutzerklaerung", en, "/de/privacy"},
	}
	for _, tc := range cases {
		rec := get(t, h, tc.path, tc.header)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != tc.want {
			t.Errorf("GET %s = %d %q, want 302 %s", tc.path, rec.Code, rec.Header().Get("Location"), tc.want)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("GET %s Cache-Control = %q, want no-store", tc.path, rec.Header().Get("Cache-Control"))
		}
		// The target must be a page the server serves.
		if rec.Header().Get("Location") == "" {
			continue
		}
		if next := get(t, h, rec.Header().Get("Location"), nil); next.Code != http.StatusOK {
			t.Errorf("GET %s lands on %s = %d, want 200", tc.path, rec.Header().Get("Location"), next.Code)
		}
	}

	// Terms are off: the paths are not registered, so they answer 404.
	for _, path := range []string{"/terms", "/agb"} {
		if rec := get(t, h, path, nil); rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404, qarr has no terms", path, rec.Code)
		}
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/impressum", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /impressum = %d, want 405", rec.Code)
	}
}

func TestHandler_RootAnswers405ForEveryMethodButGetAndHead(t *testing.T) {
	t.Parallel()

	h := newHandler(t, siteFS())
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		req := httptest.NewRequestWithContext(t.Context(), method, "/", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, HEAD" {
			t.Errorf("%s / = %d Allow %q, want 405 with GET, HEAD", method, rec.Code, rec.Header().Get("Allow"))
		}
		if strings.Contains(rec.Body.String(), "template") {
			t.Errorf("%s / leaked the template: %q", method, rec.Body.String())
		}
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodHead, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Errorf("HEAD / = %d, want 302", rec.Code)
	}
}

func TestHandler_FailsWhenTheSiteIsIncomplete(t *testing.T) {
	t.Parallel()

	without := func(drop string) fstest.MapFS {
		fsys := siteFS()
		delete(fsys, drop)
		return fsys
	}
	withSitemap := func(locs ...string) fstest.MapFS {
		fsys := siteFS()
		fsys["sitemap.xml"] = &fstest.MapFile{Data: []byte(sitemapOf(locs...))}
		return fsys
	}
	cases := map[string]fstest.MapFS{
		"no sitemap":                without("sitemap.xml"),
		"a listed page missing":     without("en/privacy/index.html"),
		"no privacy page":           withSitemap(allLocs[:4]...),
		"no German privacy page":    withSitemap(append(append([]string{}, allLocs[:4]...), allLocs[5])...),
		"no imprint page":           withSitemap(append(append([]string{}, allLocs[:2]...), allLocs[4:]...)...),
		"no start page":             withSitemap(allLocs[2:]...),
		"no German start page":      withSitemap(allLocs[1:]...),
		"a path outside a language": withSitemap(append(append([]string{}, allLocs...), "https://qarr.test/de/a/b")...),
		"a loc with a query":        withSitemap(append(append([]string{}, allLocs...), "https://qarr.test/de/imprint?x=1")...),
		"an unknown language":       withSitemap(append(append([]string{}, allLocs...), "https://qarr.test/fr/")...),
		"a duplicate loc":           withSitemap(append(append([]string{}, allLocs...), allLocs[0])...),
	}
	for name, dist := range cases {
		if _, err := webapp.Handler(dist, &url.URL{Scheme: "https", Host: "qarr.test"}, fixtureOperator, testLogger(), nil, nil); err == nil {
			t.Errorf("%s: Handler returned no error", name)
		}
	}
}
