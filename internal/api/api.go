// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ostendorf-cloud/govue/ratelimit"
	"github.com/ostendorf-cloud/qarr/internal/qr"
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
)

const (
	// CallsPerMinute is how many calls one key may make in a minute, and how
	// many it may make at once from a full bucket.
	CallsPerMinute = 60
	// minLimiterKeys keeps the limiter from being built with no room at all
	// for a closed API.
	minLimiterKeys = 1
)

// NewLimiter returns the per key limiter of the API. It has room for every
// key of the set, so no key's bucket is evicted for another's.
func NewLimiter(keys *Keys) *ratelimit.Limiter {
	return ratelimit.New(CallsPerMinute, time.Minute, max(keys.Len(), minLimiterKeys))
}

// Options is what an API is built from.
type Options struct {
	// Keys is the set of keys that may call. A nil or empty set closes the
	// API: every request is answered 401.
	Keys *Keys
	// Limiter limits calls per key. Nil means no limit.
	Limiter *ratelimit.Limiter
	// Registry receives the API's own metrics. Nil registers none.
	Registry prometheus.Registerer
	// Logger receives one line at start and a line per server side failure.
	// It never receives a key, a digest or the text of a request.
	Logger *slog.Logger
}

// API serves the routes of the second surface.
type API struct {
	keys    *Keys
	limiter *ratelimit.Limiter
	logger  *slog.Logger
	m       *metricSet
}

// New builds an API and says in one log line whether it is open.
func New(opts Options) (*API, error) {
	a := &API{keys: opts.Keys, limiter: opts.Limiter, logger: opts.Logger}
	if a.logger == nil {
		a.logger = slog.New(slog.DiscardHandler)
	}
	if opts.Registry != nil {
		m, err := newMetrics(opts.Registry)
		if err != nil {
			return nil, err
		}
		a.m = m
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
	mux.Handle(PathPrefix, a.observe(a.gate(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found")
	}))))
}

// gate refuses a request with no valid key, then one over the limit of its
// key. A missing and a wrong key are answered the same way, byte for byte.
func (a *API) gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := a.keys.Lookup(bearer(r))
		if !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if a.limiter != nil {
			if allowed, wait := a.limiter.Take(id); !allowed {
				seconds := int(wait/time.Second) + 1
				w.Header().Set("Retry-After", strconv.Itoa(seconds))
				writeError(w, http.StatusTooManyRequests, "rate_limited")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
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
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed")
		return
	}
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != mimeJSON {
		writeError(w, http.StatusUnsupportedMediaType, "json_required")
		return
	}
	format, ok := negotiate(r.Header.Get("Accept"))
	if !ok {
		writeError(w, http.StatusNotAcceptable, "png_or_svg_only")
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "too_large")
			return
		}
		writeError(w, http.StatusBadRequest, "unreadable_body")
		return
	}
	cfg, err := qr.Parse(body)
	if err == nil {
		var res *qr.Result
		if res, err = qr.Render(cfg); err == nil {
			a.write(w, res, format)
			return
		}
	}
	status, code := classify(err)
	if status == http.StatusInternalServerError {
		a.logger.Error("the API could not draw a code", "error", err)
	}
	writeError(w, status, code)
}

// write sends the drawn code in the negotiated format.
func (a *API) write(w http.ResponseWriter, res *qr.Result, format string) {
	var body []byte
	switch format {
	case mimeSVG:
		body = []byte(res.SVG())
		// An SVG opened on its own address must run no script.
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	default:
		png, err := res.PNG()
		if err != nil {
			a.logger.Error("the API could not encode a code", "error", err)
			writeError(w, http.StatusInternalServerError, "internal")
			return
		}
		body = png
	}
	h := w.Header()
	h.Set("Content-Type", format)
	h.Set("Content-Length", strconv.Itoa(len(body)))
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	if _, err := w.Write(body); err != nil {
		a.logger.Debug("the API client went away", "error", err)
	}
}

// classify maps an error of qr onto a status and a stable code. The code
// never carries the input.
func classify(err error) (int, string) {
	switch {
	case errors.Is(err, qr.ErrGuided):
		return http.StatusBadRequest, "guided_kind_unsupported"
	case errors.Is(err, qr.ErrVersion):
		return http.StatusBadRequest, "unsupported_version"
	case errors.Is(err, qr.ErrEmpty):
		return http.StatusBadRequest, "text_required"
	case errors.Is(err, qr.ErrInvalid):
		return http.StatusBadRequest, "invalid_configuration"
	case errors.Is(err, qr.ErrUnreadable):
		return http.StatusUnprocessableEntity, "unreadable"
	default:
		return http.StatusInternalServerError, "internal"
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

func writeError(w http.ResponseWriter, status int, code string) {
	h := w.Header()
	h.Set("Content-Type", mimeJSON)
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	// The body is a map of two fixed strings, so it cannot fail to encode,
	// and a client that went away is not worth a line.
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
}

// metricSet is the API's own metrics, apart from anything the page counts.
type metricSet struct {
	requests *prometheus.CounterVec
	duration prometheus.Histogram
}

func newMetrics(reg prometheus.Registerer) (*metricSet, error) {
	m := &metricSet{
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "qarr_api_requests_total",
			Help: "API requests answered, by status. A key never labels a metric.",
		}, []string{"status"}),
		duration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "qarr_api_request_duration_seconds",
			Help:    "Time to answer an API request.",
			Buckets: prometheus.DefBuckets,
		}),
	}
	for _, c := range []prometheus.Collector{m.requests, m.duration} {
		if err := reg.Register(c); err != nil {
			return nil, fmt.Errorf("api: register metrics: %w", err)
		}
	}
	return m, nil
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
			a.m.requests.WithLabelValues(strconv.Itoa(rec.status)).Inc()
			a.m.duration.Observe(time.Since(start).Seconds())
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
