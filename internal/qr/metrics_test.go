// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package qr

import (
	"slices"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

// series reads the counter family name from registry as "label=value,..." to
// its count, labels in name order. A family that is not registered is empty.
func series(t *testing.T, registry *prometheus.Registry, name string) map[string]float64 {
	t.Helper()
	families, err := registry.Gather()
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	out := map[string]float64{}
	for _, family := range families {
		if family.GetName() != name {
			continue
		}
		for _, m := range family.GetMetric() {
			var parts []string
			for _, l := range m.GetLabel() {
				parts = append(parts, l.GetName()+"="+l.GetValue())
			}
			slices.Sort(parts)
			out[strings.Join(parts, ",")] = m.GetCounter().GetValue()
		}
	}
	return out
}

func TestMetrics_createdCountsEveryLabelValue(t *testing.T) {
	t.Parallel()

	registry := prometheus.NewRegistry()
	m := NewMetrics(registry)

	want := map[string]float64{}
	for _, surface := range []string{SurfaceAPI, SurfaceMCP} {
		for _, format := range []string{FormatPNG, FormatSVG} {
			for _, kind := range []string{"wifi", "vcard", "event", "tel", "sepa", KindFree} {
				m.Created(surface, format, kind)
				want["format="+format+",kind="+kind+",surface="+surface] = 1
			}
		}
	}

	got := series(t, registry, "qarr_codes_created_total")
	if len(got) != len(want) {
		t.Fatalf("series = %d, want %d: %v", len(got), len(want), got)
	}
	for key, count := range want {
		if got[key] != count {
			t.Errorf("%s = %v, want %v", key, got[key], count)
		}
	}
}

func TestMetrics_refusedCountsEveryReason(t *testing.T) {
	t.Parallel()

	registry := prometheus.NewRegistry()
	m := NewMetrics(registry)

	reasons := []string{
		"invalid_fields", "unsupported_version", "text_required",
		"invalid_configuration", "unreadable", "internal", "other",
	}
	want := map[string]float64{}
	for _, surface := range []string{SurfaceAPI, SurfaceMCP} {
		for _, reason := range reasons {
			m.Refused(surface, reason)
			want["reason="+reason+",surface="+surface] = 1
		}
	}

	got := series(t, registry, "qarr_codes_refused_total")
	if len(got) != len(want) {
		t.Fatalf("series = %d, want %d: %v", len(got), len(want), got)
	}
	for key, count := range want {
		if got[key] != count {
			t.Errorf("%s = %v, want %v", key, got[key], count)
		}
	}
}

func TestReasons(t *testing.T) {
	t.Parallel()

	want := []string{
		"invalid_fields", "unsupported_version", "text_required",
		"invalid_configuration", "unreadable", "internal",
	}
	got := Reasons()
	if !slices.Equal(got, want) {
		t.Fatalf("Reasons = %v, want %v", got, want)
	}
	// The caller gets a copy: changing it must not change the declaration.
	got[0] = "changed"
	if Reasons()[0] != want[0] {
		t.Fatal("Reasons hands out its own slice")
	}
}

func TestMetrics_valueOutsideTheSetIsOther(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		do   func(*Metrics)
		want string
		in   string
	}{
		{
			name: "unknown kind",
			do:   func(m *Metrics) { m.Created(SurfaceAPI, FormatPNG, "poem") },
			in:   "qarr_codes_created_total",
			want: "format=png,kind=other,surface=api",
		},
		{
			name: "empty kind",
			do:   func(m *Metrics) { m.Created(SurfaceMCP, FormatSVG, "") },
			in:   "qarr_codes_created_total",
			want: "format=svg,kind=other,surface=mcp",
		},
		{
			name: "unknown format",
			do:   func(m *Metrics) { m.Created(SurfaceAPI, "gif", KindFree) },
			in:   "qarr_codes_created_total",
			want: "format=other,kind=free,surface=api",
		},
		{
			name: "unknown surface",
			do:   func(m *Metrics) { m.Created("cli", FormatPNG, KindFree) },
			in:   "qarr_codes_created_total",
			want: "format=png,kind=free,surface=other",
		},
		{
			name: "a code that is no reason",
			do:   func(m *Metrics) { m.Refused(SurfaceAPI, "method_not_allowed") },
			in:   "qarr_codes_refused_total",
			want: "reason=other,surface=api",
		},
		{
			name: "free text as a reason",
			do:   func(m *Metrics) { m.Refused(SurfaceMCP, "the text of the request") },
			in:   "qarr_codes_refused_total",
			want: "reason=other,surface=mcp",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			registry := prometheus.NewRegistry()
			tt.do(NewMetrics(registry))
			got := series(t, registry, tt.in)
			if len(got) != 1 || got[tt.want] != 1 {
				t.Fatalf("series = %v, want only %s", got, tt.want)
			}
		})
	}
}

// TestMetrics_labelNamesAreAllowed fails when a metric gains a label that is
// not on the list. A label that holds a user, a path, a token or a text is
// never on it.
func TestMetrics_labelNamesAreAllowed(t *testing.T) {
	t.Parallel()

	allowed := []string{"surface", "format", "kind", "reason"}
	registry := prometheus.NewRegistry()
	m := NewMetrics(registry)
	m.Created(SurfaceAPI, FormatPNG, KindFree)
	m.Refused(SurfaceAPI, "internal")

	families, err := registry.Gather()
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	if len(families) != 2 {
		t.Fatalf("families = %d, want 2", len(families))
	}
	for _, family := range families {
		for _, metric := range family.GetMetric() {
			for _, label := range metric.GetLabel() {
				if !slices.Contains(allowed, label.GetName()) {
					t.Errorf("%s has the label %q, which is not allowed", family.GetName(), label.GetName())
				}
			}
		}
	}
}

func TestMetrics_secondRegistrationPanics(t *testing.T) {
	t.Parallel()

	registry := prometheus.NewRegistry()
	NewMetrics(registry)
	defer func() {
		if recover() == nil {
			t.Fatal("a second NewMetrics in one registry was accepted")
		}
	}()
	NewMetrics(registry)
}

func TestNop(t *testing.T) {
	t.Parallel()

	var r Recorder = Nop{}
	r.Created(SurfaceAPI, FormatPNG, KindFree)
	r.Refused(SurfaceAPI, "internal")
}

func TestRender_carriesTheKind(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "free text", input: `{"v":1,"text":"hello"}`, want: KindFree},
		{name: "unknown kind is free text", input: `{"v":1,"kind":"poem","text":"hello"}`, want: KindFree},
		{name: "wifi", input: `{"v":1,"kind":"wifi","fields":{"ssid":"Home","security":"WPA","password":"secret123"}}`, want: "wifi"},
		{name: "tel", input: `{"v":1,"kind":"tel","fields":{"number":"123"}}`, want: "tel"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg, err := Parse([]byte(tt.input))
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			res, err := Render(cfg)
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			if res.Kind != tt.want {
				t.Fatalf("Kind = %q, want %q", res.Kind, tt.want)
			}
		})
	}
}
