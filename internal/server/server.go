// SPDX-License-Identifier: Apache-2.0

// Package server runs the two listeners of qarr-api: the API with its health endpoints, and the
// metrics. It starts them and, on cancel of its context, drains them within a deadline.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/ostendorf-cloud/qarr/internal/api"
	"github.com/ostendorf-cloud/qarr/internal/config"
)

// DrainTimeout is how long a stop waits for running requests.
const DrainTimeout = 10 * time.Second

// The timeouts of the listeners. A body is at most 64 KiB and a code is drawn in milliseconds,
// so a slow client is a bad client.
const (
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 2 * time.Minute
	maxHeaderBytes    = 16 << 10
)

// Server is the API and the metrics, bound to their addresses.
type Server struct {
	api         *api.API
	logger      *slog.Logger
	apiServer   *http.Server
	apiListener net.Listener
	metrics     *http.Server
	metricsLn   net.Listener
	drain       time.Duration
}

// New binds both listeners, so an address that is taken is an error at start and not later. It
// serves nothing until Serve.
func New(cfg config.Config, logger *slog.Logger) (*Server, error) {
	registry := prometheus.NewRegistry()
	registry.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	s := &Server{logger: logger, drain: DrainTimeout}
	if cfg.KeysFileEmpty {
		logger.Warn("the keys file holds no key", "setting", config.EnvAPIKeysFile)
	}
	if cfg.MCPTokensFileEmpty {
		logger.Warn("the MCP tokens file holds no token", "setting", config.EnvMCPTokensFile)
	}
	s.api = api.New(api.Options{
		Keys:           cfg.Keys,
		MCPTokens:      cfg.MCPTokens,
		MCPOrigins:     cfg.MCPOrigins,
		TrustedProxies: cfg.TrustedProxies,
		Logger:         logger,
		Metrics:        api.NewMetrics(registry),
	})
	s.apiServer = newServer(s.api.Handler())

	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	s.metrics = newServer(mux)

	var lc net.ListenConfig
	var err error
	if s.apiListener, err = lc.Listen(context.Background(), "tcp", cfg.ListenAddr); err != nil {
		return nil, fmt.Errorf("listen on %s: %w", config.EnvListenAddr, err)
	}
	if s.metricsLn, err = lc.Listen(context.Background(), "tcp", cfg.MetricsAddr); err != nil {
		_ = s.apiListener.Close()
		return nil, fmt.Errorf("listen on %s: %w", config.EnvMetricsAddr, err)
	}
	return s, nil
}

func newServer(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
	}
}

// APIAddr is the address the API listens on.
func (s *Server) APIAddr() net.Addr { return s.apiListener.Addr() }

// MetricsAddr is the address the metrics listen on.
func (s *Server) MetricsAddr() net.Addr { return s.metricsLn.Addr() }

// Serve serves until ctx is done. Then it stops accepting, answers /readyz with 503, lets running
// requests finish within DrainTimeout and returns nil. It returns an error when a listener fails
// or the deadline passes.
func (s *Server) Serve(ctx context.Context) error {
	failed := make(chan error, 2)
	serve := func(name string, server *http.Server, listener net.Listener) {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			failed <- fmt.Errorf("%s listener: %w", name, err)
		}
	}
	sweepCtx, stopSweep := context.WithCancel(ctx)
	defer stopSweep()
	go s.api.Run(sweepCtx)
	go serve("api", s.apiServer, s.apiListener)
	go serve("metrics", s.metrics, s.metricsLn)
	s.logger.Info("listening", "api", s.apiListener.Addr().String(), "metrics", s.metricsLn.Addr().String())

	select {
	case err := <-failed:
		_ = s.apiServer.Close()
		_ = s.metrics.Close()
		return err
	case <-ctx.Done():
	}

	s.logger.Info("stopping", "deadline", s.drain.String())
	s.api.SetReady(false)
	drainCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.drain)
	defer cancel()
	err := errors.Join(s.apiServer.Shutdown(drainCtx), s.metrics.Shutdown(drainCtx))
	if err != nil {
		_ = s.apiServer.Close()
		_ = s.metrics.Close()
		return fmt.Errorf("drain: %w", err)
	}
	s.logger.Info("stopped")
	return nil
}

// Healthcheck asks the API listener of the settings whether the process lives. It is what
// `qarr-api healthcheck` runs, because the image has no shell and no curl.
func Healthcheck(ctx context.Context, cfg config.Config) error {
	host, port, err := net.SplitHostPort(cfg.ListenAddr)
	if err != nil {
		return fmt.Errorf("%s: %w", config.EnvListenAddr, err)
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort(host, port)+"/healthz", http.NoBody)
	if err != nil {
		return fmt.Errorf("build the request: %w", err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("ask /healthz: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("/healthz answered %d", response.StatusCode)
	}
	return nil
}
