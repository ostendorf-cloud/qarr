// SPDX-License-Identifier: Apache-2.0

package server_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/qarr/internal/config"
	"github.com/ostendorf-cloud/qarr/internal/server"
)

const key = "server-key-server-key-server-key-0001"

func start(t *testing.T, keys string) (*server.Server, context.CancelFunc, <-chan error) {
	t.Helper()
	parsed := config.Keys{}
	if keys != "" {
		var err error
		if parsed, err = config.ParseKeys(keys); err != nil {
			t.Fatal(err)
		}
	}
	srv, err := server.New(config.Config{ListenAddr: "127.0.0.1:0", MetricsAddr: "127.0.0.1:0", Keys: parsed},
		slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx) }()
	return srv, cancel, done
}

func get(t *testing.T, method, url string, headers map[string]string, body string) (int, string) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	data, _ := io.ReadAll(response.Body)
	return response.StatusCode, string(data)
}

func TestServe(t *testing.T) {
	t.Parallel()

	srv, cancel, done := start(t, key)
	api, metrics := "http://"+srv.APIAddr().String(), "http://"+srv.MetricsAddr().String()

	for _, path := range []string{"/healthz", "/readyz"} {
		if status, _ := get(t, http.MethodGet, api+path, nil, ""); status != http.StatusOK {
			t.Errorf("%s: status = %d, want 200", path, status)
		}
	}
	if status, _ := get(t, http.MethodPost, api+"/v1/codes", map[string]string{"Content-Type": "application/json"}, `{"v":1,"text":"x"}`); status != http.StatusUnauthorized {
		t.Errorf("a call without a key: status = %d, want 401", status)
	}
	headers := map[string]string{"Content-Type": "application/json", "Authorization": "Bearer " + key}
	if status, _ := get(t, http.MethodPost, api+"/v1/codes", headers, `{"v":1,"text":"x"}`); status != http.StatusOK {
		t.Errorf("a call with a key: status = %d, want 200", status)
	}
	// The metrics are on their own listener, and the API listener does not serve them.
	status, text := get(t, http.MethodGet, metrics+"/metrics", nil, "")
	if status != http.StatusOK || !strings.Contains(text, `qarr_api_requests_total{code="200",route="/v1/codes"} 1`) {
		t.Errorf("/metrics: status = %d, body has the counter = %v", status, strings.Contains(text, "qarr_api_requests_total"))
	}
	if strings.Contains(text, key) {
		t.Error("/metrics holds a key")
	}
	if status, _ := get(t, http.MethodGet, api+"/metrics", nil, ""); status != http.StatusNotFound {
		t.Errorf("/metrics on the API listener: status = %d, want 404", status)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Serve after cancel = %v, want nil", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("Serve did not return after cancel")
	}
	request, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, api+"/healthz", http.NoBody)
	if response, err := http.DefaultClient.Do(request); err == nil {
		_ = response.Body.Close()
		t.Fatal("the API still answers after the stop")
	}
}

func TestNew_addressTaken(t *testing.T) {
	t.Parallel()

	first, cancel, done := start(t, "")
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	_, err := server.New(config.Config{ListenAddr: first.APIAddr().String(), MetricsAddr: "127.0.0.1:0"}, slog.New(slog.DiscardHandler))
	if err == nil || !strings.Contains(err.Error(), config.EnvListenAddr) {
		t.Fatalf("error = %v, want one that names %s", err, config.EnvListenAddr)
	}
}

func TestHealthcheck(t *testing.T) {
	t.Parallel()

	srv, cancel, done := start(t, "")
	t.Cleanup(cancel)
	cfg := config.Config{ListenAddr: srv.APIAddr().String()}
	if err := server.Healthcheck(t.Context(), cfg); err != nil {
		t.Fatalf("Healthcheck of a running server = %v", err)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := server.Healthcheck(t.Context(), cfg); err == nil {
		t.Fatal("Healthcheck of a stopped server succeeded")
	}
}

func TestStartLogsNoKey(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	keys, _ := config.ParseKeys(key)
	srv, err := server.New(config.Config{ListenAddr: "127.0.0.1:0", MetricsAddr: "127.0.0.1:0", Keys: keys},
		slog.New(slog.NewJSONHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx) }()
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if strings.Contains(logs.String(), key) || !strings.Contains(logs.String(), `"keys":1`) {
		t.Fatalf("log = %s", logs.String())
	}
}
