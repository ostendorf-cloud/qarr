// SPDX-License-Identifier: Apache-2.0

package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ostendorf-cloud/qarr/internal/config"
	"github.com/ostendorf-cloud/qarr/internal/qr"
)

const (
	// maxBody bounds a request. A configuration is a few hundred bytes of JSON, and the longest
	// text a code can hold is under 3 KB.
	maxBody = 64 << 10

	mimePNG  = "image/png"
	mimeSVG  = "image/svg+xml"
	mimeJSON = "application/json"

	// svgCSP lets an SVG opened on its own address run nothing and load nothing.
	svgCSP = "default-src 'none'; sandbox"
)

var errPanic = errors.New("a handler panicked")

// Options is what an API is built from.
type Options struct {
	// Keys are the keys that may call. An empty list closes the API: every call gets 401.
	Keys config.Keys
	// MCPTokens are the tokens that may call /v1/mcp. An empty list closes the endpoint: every call
	// gets 401.
	MCPTokens config.Tokens
	// MCPOrigins are the browser origins that may call /v1/mcp. A call without an Origin header is
	// not from a page and is not checked against them.
	MCPOrigins []string
	// TrustedProxies are the peers whose X-Forwarded-For and X-Request-ID are believed.
	TrustedProxies []netip.Prefix
	// Logger receives the log lines. It never receives a key, a token, a digest or the text of a
	// request.
	Logger *slog.Logger
	// Metrics counts the calls. Nil counts nothing.
	Metrics *Metrics
	// Now is the clock of the limits and of the guided kinds that stamp a time. Nil is the
	// system clock.
	Now func() time.Time
	// NewID makes a request ID. Nil makes 16 random hex digits.
	NewID func() string
	// Render draws a configuration. Nil is qr.Render. A test makes it fail.
	Render func(qr.Config) (*qr.Result, error)
}

// API is the HTTP side of qarr-api: the route that draws a code, behind a key, the MCP endpoint,
// behind a token, and the health endpoints.
type API struct {
	keyring  *Keyring
	limiter  *keyLimiter
	failures *failureBudget
	// The MCP endpoint has tokens, a limit and a failure budget of its own, so a failed key does
	// not spend from the budget of a token and the reverse.
	mcpTokens   []config.Token
	mcpRing     *Keyring
	mcpLimiter  *keyLimiter
	mcpFailures *failureBudget
	mcpOrigins  []string
	mcpSchemas  *mcp.SchemaCache
	trusted     []netip.Prefix
	logger      *slog.Logger
	metrics     *Metrics
	now         func() time.Time
	newID       func() string
	render      func(qr.Config) (*qr.Result, error)
	ready       atomic.Bool
	handler     http.Handler
}

// New builds the API and says in one log line whether it is open. The line holds the number of
// keys and never a key.
func New(opts Options) *API {
	a := &API{
		keyring:  NewKeyring(opts.Keys),
		failures: newFailureBudget(MaxAddresses),
		trusted:  opts.TrustedProxies,

		mcpTokens:   opts.MCPTokens.List(),
		mcpRing:     newMCPRing(opts.MCPTokens),
		mcpFailures: newFailureBudget(MaxAddresses),
		mcpOrigins:  opts.MCPOrigins,
		mcpSchemas:  mcp.NewSchemaCache(),

		logger:  opts.Logger,
		metrics: opts.Metrics,
		now:     opts.Now,
		newID:   opts.NewID,
		render:  opts.Render,
	}
	a.limiter = newKeyLimiter(a.keyring.Len())
	a.mcpLimiter = newKeyLimiter(a.mcpRing.Len())
	if a.logger == nil {
		a.logger = slog.New(slog.DiscardHandler)
	}
	if a.now == nil {
		a.now = time.Now
	}
	if a.newID == nil {
		a.newID = newRequestID
	}
	if a.render == nil {
		a.render = qr.Render
	}
	a.ready.Store(true)
	if a.keyring.Len() == 0 {
		a.logger.Info("the API is closed: no key is configured, every call is refused")
	} else {
		a.logger.Info("the API is open to its keys", "keys", a.keyring.Len())
	}
	if a.mcpRing.Len() == 0 {
		a.logger.Info("the MCP endpoint is closed: no token is configured, every call is refused")
	} else {
		a.logger.Info("the MCP endpoint is open to its tokens", "tokens", a.mcpRing.Len())
	}
	a.handler = a.routes()
	return a
}

// Handler serves the API on its listener.
func (a *API) Handler() http.Handler { return a.handler }

// Run sweeps the table of failed addresses every few seconds until ctx is done, so an address
// leaves memory on time when no call comes. The server runs it next to its listeners.
func (a *API) Run(ctx context.Context) {
	ticker := time.NewTicker(sweepEvery)
	defer ticker.Stop()
	a.sweepOn(ctx, ticker.C)
}

// sweepOn sweeps on every tick until ctx is done.
func (a *API) sweepOn(ctx context.Context, ticks <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			now := a.now()
			a.failures.expire(now)
			a.mcpFailures.expire(now)
		}
	}
}

// SetReady sets what /readyz answers. A process that is shutting down sets it to false, so a
// load balancer stops sending calls before the listener closes.
func (a *API) SetReady(ready bool) { a.ready.Store(ready) }

// routeMux hands the routes that the generated code registers to a ServeMux and tells the
// observer which template each one has.
type routeMux struct{ mux *http.ServeMux }

func (m routeMux) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	_, route, found := strings.Cut(pattern, " ")
	if !found {
		route = pattern
	}
	m.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		setRoute(r.Context(), route)
		handler(w, r)
	})
}

func (m routeMux) ServeHTTP(w http.ResponseWriter, r *http.Request) { m.mux.ServeHTTP(w, r) }

func (a *API) routes() http.Handler {
	mux := http.NewServeMux()
	routed := routeMux{mux: mux}

	HandlerWithOptions(a, StdHTTPServerOptions{
		BaseRouter:  routed,
		Middlewares: []MiddlewareFunc{a.gate},
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, _ error) {
			writeProblem(w, r, refusal{code: ErrorCodeInvalidArgument})
		},
	})
	// The MCP endpoint is outside the key check: a token opens it and an API key does not. The
	// guard answers a wrong method itself, after the token check.
	routed.HandleFunc(routeMCP, a.mcpGuard(a.newMCPHandler()).ServeHTTP)
	// Every other method on the route and every other path below /v1/ meets the key check
	// first, so an unknown path does not tell a caller without a key what exists.
	routed.HandleFunc("/v1/codes", a.gate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", http.MethodPost)
		writeProblem(w, r, refusal{code: ErrorCodeMethodNotAllowed})
	})).ServeHTTP)
	routed.HandleFunc(routeV1, a.gate(http.HandlerFunc(notFound)).ServeHTTP)
	routed.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { plain(w, http.StatusOK, "ok\n") })
	routed.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !a.ready.Load() {
			plain(w, http.StatusServiceUnavailable, "shutting down\n")
			return
		}
		plain(w, http.StatusOK, "ok\n")
	})
	mux.HandleFunc("/", notFound)

	return a.withRequestID(a.observe(a.recoverPanic(mux)))
}

func plain(w http.ResponseWriter, status int, text string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, text)
}

func notFound(w http.ResponseWriter, r *http.Request) {
	writeProblem(w, r, refusal{code: ErrorCodeNotFound})
}

// gate refuses a call from an address with no failed calls left, then a call with no valid key,
// then a call over the limit of its key. A missing and a wrong key get the same answer, byte for
// byte apart from the request ID.
//
// Only a call with no valid key spends from the budget of its address. A call from an address
// whose budget is used up gets 429 before its key is looked up, so a valid key gets the same
// answer there until a call is back. The answer depends on the address and never on the key.
func (a *API) gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		now := a.now()
		addr := clientAddr(r, a.trusted)
		if allowed, wait := a.failures.allowed(addr, now); !allowed {
			tooManyRequests(w, r, wait)
			return
		}
		position, ok := a.keyring.Lookup(bearer(r))
		if !ok {
			if allowed, wait := a.failures.spend(addr, now); !allowed {
				// A call that passed the check at the same time used up the last one.
				tooManyRequests(w, r, wait)
				return
			}
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeProblem(w, r, refusal{code: ErrorCodeUnauthenticated})
			return
		}
		if allowed, wait := a.limiter.take(position, now); !allowed {
			tooManyRequests(w, r, wait)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func tooManyRequests(w http.ResponseWriter, r *http.Request, wait time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(retryAfter(wait)))
	writeProblem(w, r, refusal{code: ErrorCodeTooManyRequests})
}

// bearer returns the key of an "Authorization: Bearer <key>" header, or "". A key in the query
// or the body is never read: both end up in logs.
func bearer(r *http.Request) string {
	scheme, key, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(key)
}

// CreateCode draws the code of the posted configuration.
func (a *API) CreateCode(w http.ResponseWriter, r *http.Request) {
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != mimeJSON {
		a.refuse(w, r, refusal{code: ErrorCodeUnsupportedMediaType})
		return
	}
	format, ok := negotiate(r.Header.Values("Accept"))
	if !ok {
		a.refuse(w, r, refusal{code: ErrorCodeNotAcceptable})
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			a.refuse(w, r, refusal{code: ErrorCodeRequestTooLarge})
			return
		}
		a.refuse(w, r, refusal{code: ErrorCodeInvalidArgument})
		return
	}
	cfg, err := qr.ParseAt(body, a.now())
	if err != nil {
		a.refuse(w, r, classify(err))
		return
	}
	res, err := a.render(cfg)
	if err != nil {
		a.refuse(w, r, classify(err))
		return
	}
	a.write(w, r, res, format)
}

// refuse counts a refusal after the key check and answers it.
func (a *API) refuse(w http.ResponseWriter, r *http.Request, refused refusal) {
	a.metrics.refusal(refused.code)
	writeProblem(w, r, refused)
}

// write sends the drawn code in the negotiated format.
func (a *API) write(w http.ResponseWriter, r *http.Request, res *qr.Result, format string) {
	var (
		body  []byte
		label = "png"
	)
	if format == mimeSVG {
		label = "svg"
		body = []byte(res.SVG())
		// An SVG opened on its own address must run no script. It has no style element and no
		// style attribute, so nothing needs style-src.
		w.Header().Set("Content-Security-Policy", svgCSP)
	} else {
		var err error
		if body, err = res.PNG(); err != nil {
			a.refuse(w, r, refusal{code: ErrorCodeInternal, cause: fmt.Errorf("encode png: %w", err)})
			return
		}
	}
	a.metrics.drawn(res.Kind, label)
	h := w.Header()
	h.Set("Content-Type", format)
	h.Set("Content-Length", strconv.Itoa(len(body)))
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	if _, err := w.Write(body); err != nil {
		loggerFrom(r.Context()).DebugContext(r.Context(), "the client went away")
	}
}

// negotiate picks the format of the answer from the Accept headers: PNG when there is none or
// when one accepts anything, SVG when one names it. Quality values are not weighed, the first
// range that names a format wins.
func negotiate(accept []string) (string, bool) {
	joined := strings.TrimSpace(strings.Join(accept, ","))
	if joined == "" {
		return mimePNG, true
	}
	for _, part := range strings.Split(joined, ",") {
		media, _, err := mime.ParseMediaType(strings.TrimSpace(part))
		if err != nil {
			continue
		}
		switch media {
		case mimePNG, "image/*", "*/*":
			return mimePNG, true
		case mimeSVG:
			return mimeSVG, true
		}
	}
	return "", false
}
