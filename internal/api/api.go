// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package api

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	govueapi "github.com/ostendorf-cloud/govue/api"
	"github.com/ostendorf-cloud/govue/clientip"
	"github.com/ostendorf-cloud/govue/logging"
	"github.com/ostendorf-cloud/govue/metrics"
	"github.com/ostendorf-cloud/govue/ratelimit"
	"github.com/ostendorf-cloud/qarr/internal/qr"
	"github.com/ostendorf-cloud/qarr/internal/qr/guided"
	"github.com/prometheus/client_golang/prometheus"
)

const (
	// PathPrefix is the subtree every API route lives in. The page view
	// counter skips it.
	PathPrefix = "/api/"
	// CodesPath is the route that draws a code.
	CodesPath = "/api/v1/codes"

	// maxBody bounds a request. A configuration is a few hundred bytes of
	// JSON, and the longest text a code can hold is under 3 KB.
	maxBody = 64 << 10

	mimePNG  = "image/png"
	mimeSVG  = "image/svg+xml"
	mimeJSON = "application/json"

	// svgCSP lets an SVG opened on its own address run nothing and load
	// nothing.
	svgCSP = "default-src 'none'; sandbox"

	// Codes of refusals govue's api package has no constant for.
	codeMethodNotAllowed = "method_not_allowed"
	codeNotAcceptable    = "not_acceptable"
	// codeInvalidFields is a guided kind whose fields the page would refuse.
	// Its details hold one entry per field key.
	codeInvalidFields = "invalid_fields"
)

const (
	// CallsPerMinute is how many calls one key may make in a minute, and how
	// many it may make at once from a full bucket.
	CallsPerMinute = 60
	// minLimiterKeys keeps the limiter from being built with no room at all
	// for a closed API.
	minLimiterKeys = 1

	// FailedAttemptsPerMinute is how many calls with a missing or a wrong key
	// one client address may make in a minute, and how many it may make at
	// once from a full bucket. A key a caller holds is never counted here.
	FailedAttemptsPerMinute = 10
	// FailedAttemptAddresses caps how many client addresses the limiter of
	// failed attempts tracks. A flood of distinct addresses evicts old buckets
	// at the cap instead of growing the map.
	FailedAttemptAddresses = 10_000
)

// NewLimiter returns the per key limiter of the API. It has room for every
// key of the set, so no key's bucket is evicted for another's.
func NewLimiter(keys *Keys) *ratelimit.Limiter {
	return ratelimit.New(CallsPerMinute, time.Minute, max(keys.Len(), minLimiterKeys))
}

// NewFailureLimiter returns the limiter of failed key attempts, one bucket per
// client address. Its map is capped at FailedAttemptAddresses. The gate reads
// it with Peek and spends from it with Take only after a key failed.
func NewFailureLimiter() *ratelimit.Limiter {
	return ratelimit.New(FailedAttemptsPerMinute, time.Minute, FailedAttemptAddresses)
}

// Options is what an API is built from.
type Options struct {
	// Keys is the set of keys that may call. A nil or empty set closes the
	// API: every request is answered 401.
	Keys *Keys
	// Limiter limits calls per key. Nil means no limit.
	Limiter *ratelimit.Limiter
	// FailureLimiter limits the calls with a missing or a wrong key per client
	// address, and refuses every call of an address whose budget is used up.
	// Nil means no limit. See NewFailureLimiter.
	FailureLimiter *ratelimit.Limiter
	// ClientIP resolves the client address for FailureLimiter. Behind a
	// reverse proxy it must trust that proxy, or every caller shares the
	// proxy's address and one bad caller locks out all of them. Nil resolves
	// to the TCP peer.
	ClientIP *clientip.Resolver
	// Registry receives the API's own metrics. Nil registers none.
	Registry prometheus.Registerer
	// Codes counts the codes made and the requests refused. Nil counts
	// nothing. See qr.NewMetrics.
	Codes qr.Recorder
	// Logger receives the line at start. A server side failure is logged
	// through the logger of the request, which carries its request id. It
	// never receives a key, a digest or the text of a request.
	Logger *slog.Logger
}

// API serves the routes of the second surface.
type API struct {
	keys     *Keys
	limiter  *ratelimit.Limiter
	failures *ratelimit.Limiter
	clients  *clientip.Resolver
	logger   *slog.Logger
	m        *metricSet
	rec      qr.Recorder
	// render draws a configuration. It is a field so a test can make it fail.
	render func(qr.Config) (*qr.Result, error)
}

// New builds an API and says in one log line whether it is open.
func New(opts Options) (*API, error) {
	a := &API{
		keys:     opts.Keys,
		limiter:  opts.Limiter,
		failures: opts.FailureLimiter,
		clients:  opts.ClientIP,
		logger:   opts.Logger,
		rec:      opts.Codes,
		render:   qr.Render,
	}
	if a.rec == nil {
		a.rec = qr.Nop{}
	}
	if a.clients == nil {
		a.clients = clientip.NewResolver(nil)
	}
	if a.logger == nil {
		a.logger = slog.New(slog.DiscardHandler)
	}
	if opts.Registry != nil {
		a.m = newMetrics(opts.Registry)
	}
	if a.keys.Len() == 0 {
		a.logger.Info("the API is closed: no key is configured, every request is refused")
	} else {
		a.logger.Info("the API is open to its keys", "keys", a.keys.Len())
	}
	return a, nil
}

// Register adds the API routes to mux. The subtree is registered whole, so a
// request for any path below it meets the key check first and an unknown path
// does not tell a caller without a key what exists.
func (a *API) Register(mux *http.ServeMux) {
	mux.Handle(CodesPath, a.observe(a.gate(http.HandlerFunc(a.codes))))
	mux.Handle(PathPrefix, a.observe(a.gate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fail(w, r, govueapi.NotFound("unknown endpoint"))
	}))))
}

// gate refuses a request from an address with no failed attempts left, then
// one with no valid key, then one over the limit of its key. A missing and a
// wrong key are answered the same way, byte for byte apart from the request
// id, both under and over the budget of the client address.
//
// Only a call with no valid key spends from the budget of its address. A call
// from an address whose budget is used up is refused with 429 before its key
// is looked up, so a valid key gets the same answer there until the window
// has passed. The answer depends on the address and never on the key, so it
// tells a caller nothing about the keys.
func (a *API) gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var address string
		if a.failures != nil {
			address = clientip.Key(a.clients.Resolve(r))
			// Peek spends nothing and starts no bucket: a valid key from an
			// address with budget left costs it nothing.
			if allowed, wait := a.failures.Peek(address); !allowed {
				fail(w, r, govueapi.TooManyRequests(wholeSeconds(wait)))
				return
			}
		}
		id, ok := a.keys.Lookup(bearer(r))
		if !ok {
			a.refuseKey(w, r, address)
			return
		}
		if a.limiter != nil {
			if allowed, wait := a.limiter.Take(id); !allowed {
				fail(w, r, govueapi.TooManyRequests(wholeSeconds(wait)))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// refuseKey answers a call with no valid key and charges it to its address:
// 401, or 429 when a call that passed the gate at the same time has used up
// the last attempt.
func (a *API) refuseKey(w http.ResponseWriter, r *http.Request, address string) {
	if a.failures != nil {
		if allowed, wait := a.failures.Take(address); !allowed {
			fail(w, r, govueapi.TooManyRequests(wholeSeconds(wait)))
			return
		}
	}
	w.Header().Set("WWW-Authenticate", "Bearer")
	fail(w, r, govueapi.Unauthenticated("a valid API key is required"))
}

// wholeSeconds rounds a wait up to whole seconds, so a caller that waits
// exactly that long is not turned away again. govue's Retry-After rounds
// down.
func wholeSeconds(wait time.Duration) time.Duration {
	return time.Duration(math.Ceil(wait.Seconds())) * time.Second
}

// bearer returns the key of an "Authorization: Bearer <key>" header, or "".
// A key in the query or the body is never read: both end up in logs.
func bearer(r *http.Request) string {
	scheme, key, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return key
}

// codes draws the code of the posted configuration.
func (a *API) codes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		a.refuse(w, r, govueapi.New(http.StatusMethodNotAllowed, codeMethodNotAllowed, "use POST"))
		return
	}
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != mimeJSON {
		a.refuse(w, r, govueapi.New(http.StatusUnsupportedMediaType, govueapi.CodeUnsupportedMediaType, "content type must be application/json"))
		return
	}
	format, ok := negotiate(r.Header.Get("Accept"))
	if !ok {
		a.refuse(w, r, govueapi.New(http.StatusNotAcceptable, codeNotAcceptable, "Accept must allow image/png or image/svg+xml"))
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			a.refuse(w, r, govueapi.New(http.StatusRequestEntityTooLarge, govueapi.CodeRequestTooLarge,
				fmt.Sprintf("body must be at most %d bytes", maxBody)))
			return
		}
		a.refuse(w, r, govueapi.Invalid("the request body could not be read"))
		return
	}
	cfg, err := qr.Parse(body)
	if err == nil {
		var res *qr.Result
		if res, err = a.render(cfg); err == nil {
			a.write(w, r, res, format)
			return
		}
	}
	a.refuse(w, r, Classify(err))
}

// refuse counts a refused request of a code under the code of its error and
// answers it. A request that fails the key check or the budget never gets
// here: the status counter of the API holds those.
func (a *API) refuse(w http.ResponseWriter, r *http.Request, err *govueapi.Error) {
	a.rec.Refused(qr.SurfaceAPI, err.Code)
	fail(w, r, err)
}

// write sends the drawn code in the negotiated format.
func (a *API) write(w http.ResponseWriter, r *http.Request, res *qr.Result, format string) {
	var (
		body  []byte
		label = qr.FormatPNG
	)
	switch format {
	case mimeSVG:
		label = qr.FormatSVG
		body = []byte(res.SVG())
		// An SVG opened on its own address must run no script. It has no
		// style element and no style attribute, so nothing needs
		// style-src: TestAPI_svgNeedsNoInlineStyle parses it to keep it so.
		w.Header().Set("Content-Security-Policy", svgCSP)
	default:
		png, err := res.PNG()
		if err != nil {
			a.refuse(w, r, govueapi.Internal(fmt.Errorf("encode png: %w", err)))
			return
		}
		body = png
	}
	a.rec.Created(qr.SurfaceAPI, label, res.Kind)
	h := w.Header()
	h.Set("Content-Type", format)
	h.Set("Content-Length", strconv.Itoa(len(body)))
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	if _, err := w.Write(body); err != nil {
		a.logger.Debug("the API client went away", "error", err)
	}
}

// Classify maps an error of qr onto an error of govue's envelope, with a
// stable code of its own for each refusal. The code and the message never
// carry the input. Anything unclassified is an internal error whose cause is
// logged and never sent. The MCP tools answer a refusal with the same codes.
func Classify(err error) *govueapi.Error {
	var refused guided.Errors
	switch {
	case errors.As(err, &refused):
		// Fields keyed by the form's field names, each with the page's own
		// error code and its numbers. Never a value the caller sent.
		details := make(map[string]any, len(refused))
		for key, field := range refused {
			details[key] = field
		}
		return govueapi.New(http.StatusBadRequest, codeInvalidFields, "the fields of the guided kind are not valid").
			WithDetails(details)
	case errors.Is(err, qr.ErrVersion):
		return govueapi.New(http.StatusBadRequest, "unsupported_version", "the version of the configuration is not supported")
	case errors.Is(err, qr.ErrEmpty):
		return govueapi.New(http.StatusBadRequest, "text_required", "the configuration has no text to encode")
	case errors.Is(err, qr.ErrInvalid):
		return govueapi.New(http.StatusBadRequest, "invalid_configuration", "the configuration is not valid")
	case errors.Is(err, qr.ErrUnreadable):
		return govueapi.New(http.StatusUnprocessableEntity, "unreadable", "no error correction level gives a code that reads back")
	default:
		return govueapi.Internal(err)
	}
}

// negotiate picks the format of the answer from an Accept header: PNG when
// the header is absent or accepts anything, SVG when it names it. Quality
// values are not weighed, the first range that names a format wins.
func negotiate(accept string) (string, bool) {
	if strings.TrimSpace(accept) == "" {
		return mimePNG, true
	}
	for _, part := range strings.Split(accept, ",") {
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

// fail answers in govue's one error shape, the same one its Recover answers a
// panic in. A server side failure is logged first, through the logger of the
// request so the line carries the request id the answer carries.
func fail(w http.ResponseWriter, r *http.Request, err *govueapi.Error) {
	if err.Status >= http.StatusInternalServerError {
		logging.FromContext(r.Context()).ErrorContext(r.Context(), "the API could not answer a request", "error", err)
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	govueapi.WriteError(w, r, err)
}

// metricSet is the API's own metrics, apart from anything the page counts.
type metricSet struct {
	requests *metrics.CounterVec
	duration func(seconds float64)
}

// answeredStatuses are the statuses the API answers with. Any other status is
// counted as "other".
var answeredStatuses = []string{"200", "400", "401", "404", "405", "406", "413", "415", "422", "429", "500"}

// newMetrics registers the API's metrics. A second call with the same
// registry panics, like every registration of govue's metrics package.
func newMetrics(reg prometheus.Registerer) *metricSet {
	return &metricSet{
		requests: metrics.NewCounterVec(reg, "qarr_api_requests_total",
			"API requests answered, by status. A key never labels a metric.",
			metrics.Label{Name: "status", Values: answeredStatuses, Wide: true}),
		duration: metrics.NewHistogram(reg, "qarr_api_request_duration_seconds",
			"Time to answer an API request.", nil),
	}
}

// observe counts and times what passes through it, refused requests
// included. The label is the status alone: the path is a fixed pattern or an
// unknown one, and a key or an id is never a label.
func (a *API) observe(next http.Handler) http.Handler {
	if a.m == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			// A panic is answered 500 by the Recover outside this handler,
			// so it is counted as that and passed on.
			p := recover()
			if p != nil {
				rec.status = http.StatusInternalServerError
			}
			a.m.requests.Inc(strconv.Itoa(rec.status))
			a.m.duration(time.Since(start).Seconds())
			if p != nil {
				panic(p)
			}
		}()
		next.ServeHTTP(rec, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

// WriteHeader records the status before passing it on.
func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Unwrap lets http.ResponseController reach the real writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
