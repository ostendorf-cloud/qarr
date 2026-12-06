// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ostendorf-cloud/govue/clientip"
	"github.com/ostendorf-cloud/govue/mcpauth"
	"github.com/ostendorf-cloud/govue/ratelimit"
	"github.com/ostendorf-cloud/qarr/internal/api"
	"github.com/ostendorf-cloud/qarr/internal/qr"
)

const (
	// Path is the endpoint. It sits under the API's prefix, so the page view
	// counter skips it.
	Path = api.PathPrefix + "v1/mcp"

	// CallsPerMinute is how many requests one token may make in a minute, and
	// how many it may make at once from a full bucket.
	CallsPerMinute = 60

	// maxBody bounds a request. A batch of MaxCodes texts of the longest size a
	// code can hold stays far below it.
	maxBody = 128 << 10

	// minLimiterKeys keeps the limiter from being built with no room at all
	// for a closed endpoint.
	minLimiterKeys = 1
)

// Options is what a Server is built from.
type Options struct {
	// Tokens is the set of tokens that may call. A nil or empty set closes the
	// endpoint: every request is answered 401.
	Tokens *Tokens
	// Origins lists the browser origins that may call, each as
	// scheme://host[:port]. Empty means no browser origin. A request without an
	// Origin header is not from a page and passes to the token check.
	Origins []string
	// ClientIP resolves the client address of the failure budget. Behind a
	// reverse proxy it must trust that proxy. Nil resolves to the TCP peer.
	ClientIP *clientip.Resolver
	// Logger receives the line at start, and the audit when Recorder is nil. It
	// is required. With a token it must log at info level, or the default
	// audit has nowhere to write.
	Logger *slog.Logger
	// Recorder is the audit. Nil is a LogRecorder on Logger.
	Recorder mcpauth.Recorder
	// Codes counts the codes the tools make and the requests they refuse. Nil
	// counts nothing. See qr.NewMetrics.
	Codes qr.Recorder
	// Calls counts every tool call. Nil counts nothing. See NewMetrics.
	Calls CallRecorder
	// Version is what the server reports as its own. Empty is "dev".
	Version string
	// Now is the clock of the token expiry and of an appointment's time stamp.
	// Nil is time.Now.
	Now func() time.Time
}

// Server is the MCP endpoint behind its guard.
type Server struct {
	guard    *mcpauth.Guard
	handler  http.Handler
	recorder mcpauth.Recorder
	logger   *slog.Logger
	codes    qr.Recorder
	calls    CallRecorder
	schemas  *mcp.SchemaCache
	version  string
	now      func() time.Time

	// The audit of refused tokens: the hook queues, drain writes.
	refusals  chan mcpauth.Refusal
	dropped   atomic.Uint64
	blocked   atomic.Uint64
	stop      chan struct{}
	drained   chan struct{}
	closeOnce sync.Once
}

// New builds the server and says in one log line whether it is open.
func New(opts Options) (*Server, error) {
	if opts.Logger == nil {
		return nil, errors.New("mcpserver: Logger is required")
	}
	s := &Server{
		recorder: opts.Recorder,
		logger:   opts.Logger,
		codes:    opts.Codes,
		calls:    opts.Calls,
		schemas:  mcp.NewSchemaCache(),
		version:  opts.Version,
		now:      opts.Now,

		refusals: make(chan mcpauth.Refusal, refusalQueueSize),
		stop:     make(chan struct{}),
		drained:  make(chan struct{}),
	}
	if s.recorder == nil {
		// The audit is a log line, so a level that drops it stops the start
		// instead of failing every call. A closed endpoint makes no call, so it
		// starts at any level.
		if opts.Tokens.Len() > 0 && !opts.Logger.Enabled(context.Background(), slog.LevelInfo) {
			return nil, fmt.Errorf("mcpserver: %w", ErrAuditDisabled)
		}
		s.recorder = LogRecorder{Logger: opts.Logger}
	}
	if s.codes == nil {
		s.codes = qr.Nop{}
	}
	if s.calls == nil {
		s.calls = nopCalls{}
	}
	if s.version == "" {
		s.version = "dev"
	}
	if s.now == nil {
		s.now = time.Now
	}

	// Both limiters read the same clock as the token expiry, so a test that
	// fixes Now gets budgets that never refill instead of ones that follow
	// the wall clock.
	failures := api.NewFailureLimiter()
	failures.Now = s.now
	calls := ratelimit.New(CallsPerMinute, time.Minute, max(opts.Tokens.Len(), minLimiterKeys))
	calls.Now = s.now

	guard, err := mcpauth.New(mcpauth.Config{
		Store:          opts.Tokens,
		Logger:         opts.Logger,
		Prefix:         TokenPrefix,
		FailedAttempts: failures,
		ClientIP:       opts.ClientIP,
		Calls:          calls,
		MaxBodyBytes:   maxBody,
		Origins:        opts.Origins,
		Covers:         covers,
		OnRefusal:      s.onRefusal,
		Now:            s.now,
	})
	if err != nil {
		return nil, fmt.Errorf("mcpserver: %w", err)
	}
	s.guard = guard
	go s.drain()

	protocol := mcp.NewStreamableHTTPHandler(s.serverFor, &mcp.StreamableHTTPOptions{
		// Each call stands alone: no session id, no stream, no state between
		// two requests. The answer is one JSON body.
		Stateless:           true,
		JSONResponse:        true,
		MaxRequestBodyBytes: maxBody,
	})
	s.handler = guard.Middleware(oneMessage(protocol))

	if opts.Tokens.Len() == 0 {
		s.logger.Info("the MCP endpoint is closed: no token is configured, every request is refused")
	} else {
		s.logger.Info("the MCP endpoint is open to its tokens", "tokens", opts.Tokens.Len())
	}
	return s, nil
}

// oneMessage refuses a body that is a JSON array before the protocol handler
// reads it. The call budget counts requests, and the protocol handler runs
// every message of an array, so an array would run more calls than it costs.
// Whether the handler accepts an array depends on a request header the caller
// sets, so the check does not read that header. An array of one message is
// refused too: a client sends its messages one by one.
func oneMessage(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				http.Error(w, "the request body is too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "the request body could not be read", http.StatusBadRequest)
			return
		}
		if trimmed := bytes.TrimLeft(body, " \t\r\n"); len(trimmed) > 0 && trimmed[0] == '[' {
			http.Error(w, "a request must hold one JSON-RPC message", http.StatusBadRequest)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}

// Register adds the endpoint to mux.
func (s *Server) Register(mux *http.ServeMux) {
	mux.Handle(Path, s.handler)
}

// ServeHTTP serves the endpoint. A test uses it without a mux.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

// serverFor builds the protocol server of one request. The tools close over the
// token the guard found, so a call never reads who is calling from anywhere
// else. A request that did not pass the guard has no token and gets none.
func (s *Server) serverFor(r *http.Request) *mcp.Server {
	token, ok := mcpauth.FromContext(r.Context())
	if !ok {
		return nil
	}
	srv := mcp.NewServer(&mcp.Implementation{Name: "qarr", Version: s.version}, &mcp.ServerOptions{
		Instructions: instructions,
		SchemaCache:  s.schemas,
	})
	s.addTools(srv, token)
	return srv
}
