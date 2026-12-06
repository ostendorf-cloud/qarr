// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package webapp_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/govue/analytics"
	"github.com/ostendorf-cloud/govue/metrics"
	"github.com/ostendorf-cloud/qarr/internal/config"
	"github.com/ostendorf-cloud/qarr/internal/mcpserver"
	"github.com/ostendorf-cloud/qarr/internal/webapp"
)

// mcpHandler builds the real public handler with counting on and the MCP
// endpoint mounted for one random token, which it returns.
func mcpHandler(t *testing.T, fake *fakeUmami) (http.Handler, string, *analytics.Client) {
	t.Helper()

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	secret := mcpserver.TokenPrefix + base64.RawURLEncoding.EncodeToString(raw)
	digest := sha256.Sum256([]byte(secret))
	tokens, err := mcpserver.ParseTokens("agent read 2999-01-01T00:00:00Z " + hex.EncodeToString(digest[:]))
	if err != nil {
		t.Fatalf("ParseTokens: %v", err)
	}
	server, err := mcpserver.New(mcpserver.Options{Tokens: tokens, Logger: slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))})
	if err != nil {
		t.Fatalf("mcpserver.New: %v", err)
	}
	t.Cleanup(func() { _ = server.Close(context.Background()) })

	siteURL := &url.URL{Scheme: "https", Host: "qarr.test"}
	views, err := webapp.NewViews(config.Config{
		Umami:   analytics.Config{URL: "https://umami.example.test", WebsiteID: umamiID},
		SiteURL: siteURL,
	}, testLogger(), metrics.NewRegistry(), &http.Client{Transport: fake})
	if err != nil {
		t.Fatalf("NewViews: %v", err)
	}
	h, err := webapp.Handler(siteFS(), siteURL, fixtureOperator, testLogger(), views, nil, webapp.WithMCP(server))
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}
	return h, secret, views
}

func postMCP(t *testing.T, h http.Handler, token string) *httptest.ResponseRecorder {
	t.Helper()

	body := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, mcpserver.Path, strings.NewReader(body))
	req.RemoteAddr = "203.0.113.7:4000"
	req.Header.Set("User-Agent", visitorUA)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHandler_ServesTheMCPEndpointBehindItsTokenAndCountsNoView(t *testing.T) {
	t.Parallel()

	fake := &fakeUmami{}
	h, token, views := mcpHandler(t, fake)

	if rec := postMCP(t, h, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("without a token: status = %d, want 401", rec.Code)
	}
	if rec := postMCP(t, h, token); rec.Code != http.StatusOK {
		t.Fatalf("with a token: status = %d, want 200", rec.Code)
	}
	if rec := visit(t, h, "/de/", nil); rec.Code != http.StatusOK {
		t.Fatalf("GET /de/ status = %d, want 200", rec.Code)
	}
	closeViews(t, views)

	urls := urlsOf(t, fake.bodies())
	if len(urls) != 1 || urls[0] != "/de/" {
		t.Fatalf("reported views = %v, want only /de/", urls)
	}
}

func TestHandler_WithoutMCPItsPathIsNotFound(t *testing.T) {
	t.Parallel()

	h := newHandler(t, siteFS())
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, mcpserver.Path, strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("POST %s status = %d, want 404", mcpserver.Path, rec.Code)
	}
}
