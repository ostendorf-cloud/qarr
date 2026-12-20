// SPDX-License-Identifier: Apache-2.0

package api

import (
	"strconv"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/ostendorf-cloud/qarr/internal/qr"
	"github.com/ostendorf-cloud/qarr/internal/qr/guided"
)

// The values of the label route. A route is a template and never a path, so the label has as
// many values as the API has routes.
const (
	routeCodes   = "/v1/codes"
	routeV1      = "/v1/"
	routeHealthz = "/healthz"
	routeReadyz  = "/readyz"
	routeOther   = "other"
)

var (
	routes = []string{routeCodes, routeV1, routeHealthz, routeReadyz, routeOther}
	// statuses are the statuses the API answers with. Any other is counted as "other".
	statuses = []int{200, 400, 401, 404, 405, 406, 413, 415, 422, 429, 500, 503}
	formats  = []string{"png", "svg"}
)

// Metrics holds the counters of the API. Every label has a fixed set of values: a route
// template, a status, a kind, a format or an error code. A key, an address or any text of a
// request is never a label.
type Metrics struct {
	requests *prometheus.CounterVec
	duration *prometheus.HistogramVec
	codes    *prometheus.CounterVec
	refused  *prometheus.CounterVec
}

// NewMetrics registers the metrics of the API with registry and starts every series at zero.
func NewMetrics(registry prometheus.Registerer) *Metrics {
	m := &Metrics{
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "qarr_api_requests_total",
			Help: "Requests answered by the API, by route template and status code.",
		}, []string{"route", "code"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "qarr_api_request_duration_seconds",
			Help:    "Time to answer a request, by route template.",
			Buckets: prometheus.DefBuckets,
		}, []string{"route"}),
		codes: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "qarr_codes_total",
			Help: "Codes drawn, by kind and format.",
		}, []string{"kind", "format"}),
		refused: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "qarr_codes_refused_total",
			Help: "Requests refused after the key check, by error code.",
		}, []string{"code"}),
	}
	registry.MustRegister(m.requests, m.duration, m.codes, m.refused)
	for _, route := range routes {
		m.duration.WithLabelValues(route)
	}
	for _, kind := range kinds() {
		for _, format := range formats {
			m.codes.WithLabelValues(kind, format)
		}
	}
	for code := range problems {
		m.refused.WithLabelValues(string(code))
	}
	return m
}

func kinds() []string {
	return []string{
		qr.KindFree, string(guided.WiFi), string(guided.VCard), string(guided.Event),
		string(guided.Tel), string(guided.SEPA),
	}
}

func (m *Metrics) request(route string, status int, seconds float64) {
	if m == nil {
		return
	}
	code := "other"
	for _, known := range statuses {
		if known == status {
			code = strconv.Itoa(status)
		}
	}
	m.requests.WithLabelValues(route, code).Inc()
	m.duration.WithLabelValues(route).Observe(seconds)
}

func (m *Metrics) drawn(kind, format string) {
	if m != nil {
		m.codes.WithLabelValues(kind, format).Inc()
	}
}

func (m *Metrics) refusal(code ErrorCode) {
	if m != nil {
		m.refused.WithLabelValues(string(code)).Inc()
	}
}
