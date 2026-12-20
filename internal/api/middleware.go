// SPDX-License-Identifier: Apache-2.0

package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strings"
)

type contextKey int

const (
	keyRequestID contextKey = iota
	keyLogger
	keyRoute
)

const (
	headerRequestID = "X-Request-ID"
	// maxIncomingIDLength bounds an ID taken from a trusted proxy.
	maxIncomingIDLength = 64
)

// newRequestID returns 16 random hex digits.
func newRequestID() string {
	var raw [8]byte
	_, _ = rand.Read(raw[:])
	return hex.EncodeToString(raw[:])
}

func requestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(keyRequestID).(string)
	return id
}

func loggerFrom(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value(keyLogger).(*slog.Logger); ok {
		return logger
	}
	return slog.New(slog.DiscardHandler)
}

// usableID reports whether an ID from a proxy is safe to put in a header and a log line.
func usableID(id string) bool {
	if id == "" || len(id) > maxIncomingIDLength {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
		default:
			return false
		}
	}
	return true
}

// withRequestID gives the request an ID, taken from X-Request-ID only when the peer is a trusted
// proxy, and puts it in the response header and in the logger of the request.
func (a *API) withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := ""
		if peerTrusted(r, a.trusted) {
			if incoming := strings.TrimSpace(r.Header.Get(headerRequestID)); usableID(incoming) {
				id = incoming
			}
		}
		if id == "" {
			id = a.newID()
		}
		w.Header().Set(headerRequestID, id)
		ctx := context.WithValue(r.Context(), keyRequestID, id)
		ctx = context.WithValue(ctx, keyLogger, a.logger.With("request_id", id))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// routeHolder carries the route template from the router to the observer outside it.
type routeHolder struct{ route string }

func setRoute(ctx context.Context, route string) {
	if holder, ok := ctx.Value(keyRoute).(*routeHolder); ok {
		holder.route = route
	}
}

// statusWriter records the status of a response.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Unwrap lets http.ResponseController reach the real writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// observe counts, times and logs a request. The log line has the method, the route template, the
// status, the duration and the request ID. It never holds a body, a key, an Authorization
// header, a path or an address. A call of a health endpoint is logged at debug.
func (a *API) observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := a.now()
		holder := &routeHolder{route: routeOther}
		recorder := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r.WithContext(context.WithValue(r.Context(), keyRoute, holder)))

		elapsed := a.now().Sub(start)
		a.metrics.request(holder.route, recorder.status, elapsed.Seconds())
		level := slog.LevelInfo
		if holder.route == routeHealthz || holder.route == routeReadyz {
			level = slog.LevelDebug
		}
		loggerFrom(r.Context()).Log(r.Context(), level, "request",
			"method", r.Method,
			"route", holder.route,
			"status", recorder.status,
			"duration_ms", float64(elapsed.Microseconds())/1000,
		)
	})
}

// recoverPanic answers a panic in a handler as an internal error.
func (a *API) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				if recovered == http.ErrAbortHandler { //nolint:errorlint // ErrAbortHandler is compared by identity, as net/http does
					panic(recovered)
				}
				writeProblem(w, r, refusal{code: ErrorCodeInternal, cause: errPanic})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
