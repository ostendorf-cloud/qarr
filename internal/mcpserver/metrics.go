// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"strings"

	"github.com/ostendorf-cloud/govue/metrics"
	"github.com/prometheus/client_golang/prometheus"
)

// The outcomes a call is counted under. The audit keeps the finer outcome.
const (
	callOK      = "ok"
	callDenied  = "denied"
	callRefused = "refused"
)

// CallRecorder is what the endpoint reports every tool call to. The server
// holds this interface and never the metrics library.
type CallRecorder interface {
	// Call counts one tool call. A tool or an outcome outside the declared set
	// is counted as "other".
	Call(tool, outcome string)
}

type nopCalls struct{}

// Call counts nothing.
func (nopCalls) Call(string, string) {}

// Metrics is the CallRecorder that exports `qarr_mcp_calls_total`.
type Metrics struct {
	calls *metrics.CounterVec
}

// NewMetrics registers the call metric into registry. A second call with the
// same registry panics, like every registration of govue's metrics package.
func NewMetrics(registry prometheus.Registerer) *Metrics {
	return &Metrics{
		calls: metrics.NewCounterVec(registry, "qarr_mcp_calls_total",
			"MCP tool calls, by tool and outcome. A name that is no tool is counted as unknown.",
			metrics.Label{Name: "tool", Values: []string{toolListKinds, toolCreateCode, toolCreateCodes, toolUnknown}},
			metrics.Label{Name: "outcome", Values: []string{callOK, callDenied, callRefused}},
		),
	}
}

// Call counts one tool call.
func (m *Metrics) Call(tool, outcome string) {
	m.calls.Inc(tool, outcome)
}

// callLabel maps the outcome of the audit, `ok`, `ok:<n>`, `denied` or
// `refused:<code>`, onto the label of a call. Anything else is "other" in the
// metric, so a new outcome is visible and never lost.
func callLabel(outcome string) string {
	switch {
	case outcome == callDenied:
		return callDenied
	case outcome == callOK, strings.HasPrefix(outcome, callOK+":"):
		return callOK
	case strings.HasPrefix(outcome, callRefused+":"):
		return callRefused
	default:
		return outcome
	}
}
