// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Command qarr serves the qarr single page application: QR codes with your
// own content, colours and logo, generated in the browser. This milestone
// serves the static SPA shell only; see AGENTS.md for what comes later.
package main

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ostendorf-cloud/govue/clientip"
	"github.com/ostendorf-cloud/govue/health"
	"github.com/ostendorf-cloud/govue/httpserver"
	"github.com/ostendorf-cloud/govue/metrics"
	"github.com/ostendorf-cloud/qarr/internal/api"
	"github.com/ostendorf-cloud/qarr/internal/config"
	"github.com/ostendorf-cloud/qarr/internal/logos"
	"github.com/ostendorf-cloud/qarr/internal/mcpserver"
	"github.com/ostendorf-cloud/qarr/internal/qr"
	"github.com/ostendorf-cloud/qarr/internal/webapp"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}

	level, err := parseLevel(cfg.LogLevel)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))

	dist, err := fs.Sub(distFS, "dist")
	if err != nil {
		return fmt.Errorf("qarr: %w", err)
	}

	// No check is registered: the preset logos are a soft dependency. A page
	// without them still encodes, draws and takes an uploaded logo, so a
	// bucket outage must not take the pod out of rotation. A source that is
	// unreadable at startup stops the server below instead.
	healthRegistry := health.New()
	metricsRegistry := metrics.NewRegistry()

	views, err := webapp.NewViews(cfg, logger, metricsRegistry, nil)
	if err != nil {
		return fmt.Errorf("qarr: %w", err)
	}
	// govue logs only failures, so the one startup line is ours. It names
	// no URL, which an operator may have put a secret into.
	if views.Enabled() {
		logger.Info("page view counting is on", "site_host", cfg.SiteURL.Hostname())
	} else {
		logger.Info("page view counting is off: UMAMI_URL and UMAMI_WEBSITE_ID are not set")
	}

	// The read of the source needs the signal context too, so a SIGTERM
	// during a slow bucket does not wait for the startup timeout.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	presets, err := logos.Open(ctx, cfg.Logos, logger)
	if err != nil {
		return fmt.Errorf("qarr: %w", err)
	}

	// Without API_KEYS or API_KEYS_FILE the set is empty and the API refuses
	// every request, and api.New says so in one log line. The page never
	// calls the API, so it is unaffected.
	keys := cfg.APIKeys
	// One set of code counters serves both surfaces. The surface label tells
	// them apart.
	codes := qr.NewMetrics(metricsRegistry)
	surface, err := api.New(api.Options{
		Codes:          codes,
		Keys:           keys,
		Limiter:        api.NewLimiter(keys),
		FailureLimiter: api.NewFailureLimiter(),
		ClientIP:       clientip.NewResolver(cfg.TrustedProxies),
		Registry:       metricsRegistry,
		Logger:         logger,
	})
	if err != nil {
		return fmt.Errorf("qarr: %w", err)
	}

	// Without MCP_TOKENS_FILE the set is empty and the MCP endpoint refuses
	// every request, and mcpserver.New says so in one log line.
	mcp, err := mcpserver.New(mcpserver.Options{
		Tokens:   cfg.MCPTokens,
		Origins:  cfg.MCPOrigins,
		ClientIP: clientip.NewResolver(cfg.TrustedProxies),
		Logger:   logger,
		Codes:    codes,
		Calls:    mcpserver.NewMetrics(metricsRegistry),
	})
	if err != nil {
		return fmt.Errorf("qarr: %w", err)
	}

	handler, err := webapp.Handler(dist, cfg.SiteURL, cfg.Operator, logger, views, presets,
		webapp.WithAPI(surface), webapp.WithMCP(mcp), webapp.WithHTTPMetrics(metrics.NewHTTP(metricsRegistry)))
	if err != nil {
		return fmt.Errorf("qarr: %w", err)
	}
	metricsHandler := webapp.MetricsHandler(healthRegistry, metricsRegistry, logger)

	runErr := httpserver.RunMetrics(ctx, httpserver.Config{
		Addr:    cfg.Addr,
		Handler: handler,
		Logger:  logger,
		// Failing the readiness probe before the drain delay starts is what
		// lets a load balancer stop sending new requests before the server
		// stops accepting connections at all.
		BeforeShutdown: healthRegistry.Drain,
	}, httpserver.MetricsConfig{
		Addr:    cfg.MetricsAddr,
		Handler: metricsHandler,
	})

	// The server has stopped: send the views still queued, within a bound.
	closeCtx, cancel := context.WithTimeout(context.Background(), analyticsCloseTimeout)
	defer cancel()
	if err := views.Close(closeCtx); err != nil {
		logger.Warn("page views still queued at shutdown were not all sent")
	}
	if err := mcp.Close(closeCtx); err != nil {
		logger.Warn("refused MCP tokens still queued at shutdown were not all recorded")
	}
	return runErr
}

// analyticsCloseTimeout bounds how long shutdown waits for queued page
// views to reach Umami.
const analyticsCloseTimeout = 5 * time.Second

// parseLevel maps config's own level names onto slog.Level. config.Load
// already rejects any value other than the four below, so the default case
// here is unreachable in practice; it still returns an error rather than
// silently falling back, in case that validation is ever loosened.
func parseLevel(level string) (slog.Level, error) {
	switch level {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("qarr: unknown log level %q", level)
	}
}
