// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package qr

import (
	"github.com/ostendorf-cloud/govue/metrics"
	"github.com/ostendorf-cloud/qarr/internal/qr/guided"
	"github.com/prometheus/client_golang/prometheus"
)

// The surfaces that make codes, the first label of both metrics below.
const (
	SurfaceAPI = "api"
	SurfaceMCP = "mcp"
)

// The formats a code is answered in.
const (
	FormatPNG = "png"
	FormatSVG = "svg"
)

// KindFree is the kind of a code made from free text. The guided kinds carry
// the name of their guided.Kind.
const KindFree = "free"

// refusalReasons are the codes of api.Classify, the only reasons a refusal is
// counted under. Any other code is counted as "other".
var refusalReasons = []string{
	"invalid_fields",
	"unsupported_version",
	"text_required",
	"invalid_configuration",
	"unreadable",
	"internal",
}

// Reasons returns the refusal reasons the metrics declare, apart from "other".
func Reasons() []string {
	return append([]string(nil), refusalReasons...)
}

// Recorder is what the surfaces report to. Domain code holds this interface
// and never the metrics library. A value outside a label's declared set is
// counted as "other", so a caller never needs to check what it passes.
type Recorder interface {
	// Created counts one rendered code that was answered.
	Created(surface, format, kind string)
	// Refused counts one refusal under the code of its error. Never pass a
	// message, a value of the request or a user.
	Refused(surface, reason string)
}

// Nop is a Recorder that counts nothing.
type Nop struct{}

// Created does nothing.
func (Nop) Created(string, string, string) {}

// Refused does nothing.
func (Nop) Refused(string, string) {}

// Metrics is the Recorder that exports `qarr_codes_created_total` and
// `qarr_codes_refused_total`.
type Metrics struct {
	created *metrics.CounterVec
	refused *metrics.CounterVec
}

// NewMetrics registers the code metrics into registry. A second call with the
// same registry panics, like every registration of govue's metrics package.
func NewMetrics(registry prometheus.Registerer) *Metrics {
	surface := metrics.Label{Name: "surface", Values: []string{SurfaceAPI, SurfaceMCP}}
	return &Metrics{
		created: metrics.NewCounterVec(registry, "qarr_codes_created_total",
			"Codes rendered and answered, by surface, format and kind.",
			surface,
			metrics.Label{Name: "format", Values: []string{FormatPNG, FormatSVG}},
			metrics.Label{Name: "kind", Values: []string{
				string(guided.WiFi), string(guided.VCard), string(guided.Event),
				string(guided.Tel), string(guided.SEPA), KindFree,
			}},
		),
		refused: metrics.NewCounterVec(registry, "qarr_codes_refused_total",
			"Requests to make a code that were refused, by surface and reason.",
			surface,
			metrics.Label{Name: "reason", Values: Reasons()},
		),
	}
}

// Created counts a rendered code.
func (m *Metrics) Created(surface, format, kind string) {
	m.created.Inc(surface, format, kind)
}

// Refused counts a refused request.
func (m *Metrics) Refused(surface, reason string) {
	m.refused.Inc(surface, reason)
}
