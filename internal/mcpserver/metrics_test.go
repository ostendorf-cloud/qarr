// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"slices"
	"sync"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

// fakeMetrics keeps what the server reported, one entry per call in order. It
// is both recorders of the server.
type fakeMetrics struct {
	mu    sync.Mutex
	codes []string
	calls []string
}

func (f *fakeMetrics) Created(surface, format, kind string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.codes = append(f.codes, "created "+surface+" "+format+" "+kind)
}

func (f *fakeMetrics) Refused(surface, reason string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.codes = append(f.codes, "refused "+surface+" "+reason)
}

func (f *fakeMetrics) Call(tool, outcome string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, tool+" "+outcome)
}

func (f *fakeMetrics) snapshot() (codes, calls []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.codes), slices.Clone(f.calls)
}

func withFake(f *fakeMetrics) func(*Options) {
	return func(o *Options) {
		o.Codes = f
		o.Calls = f
	}
}

func TestMetrics_callsCountEveryToolAndOutcome(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		run  func(t *testing.T, f *fixture)
		want string
	}{
		{
			name: "list ok",
			run:  func(t *testing.T, f *fixture) { f.tool(t, f.reader, toolListKinds, map[string]any{}) },
			want: "list_guided_kinds ok",
		},
		{
			name: "create_code denied",
			run:  func(t *testing.T, f *fixture) { f.tool(t, f.reader, toolCreateCode, map[string]any{"text": "x"}) },
			want: "create_code denied",
		},
		{
			name: "create_code ok",
			run:  func(t *testing.T, f *fixture) { f.tool(t, f.writer, toolCreateCode, map[string]any{"text": "x"}) },
			want: "create_code ok",
		},
		{
			name: "create_code refused",
			run:  func(t *testing.T, f *fixture) { f.tool(t, f.writer, toolCreateCode, map[string]any{}) },
			want: "create_code refused",
		},
		{
			name: "create_codes ok",
			run: func(t *testing.T, f *fixture) {
				f.tool(t, f.writer, toolCreateCodes, map[string]any{"codes": manyCodes(2)})
			},
			want: "create_codes ok",
		},
		{
			name: "create_codes denied",
			run: func(t *testing.T, f *fixture) {
				f.tool(t, f.reader, toolCreateCodes, map[string]any{"codes": manyCodes(2)})
			},
			want: "create_codes denied",
		},
		{
			name: "create_codes refused",
			run: func(t *testing.T, f *fixture) {
				f.tool(t, f.writer, toolCreateCodes, map[string]any{"codes": []any{}})
			},
			want: "create_codes refused",
		},
		{
			name: "unknown tool",
			run: func(t *testing.T, f *fixture) {
				f.do(t, request{secret: f.writer, body: callBody(t, "no_such_tool", map[string]any{})})
			},
			want: "unknown refused",
		},
		{
			name: "arguments the schema refuses",
			run: func(t *testing.T, f *fixture) {
				f.do(t, request{secret: f.writer, body: callBody(t, toolCreateCode, map[string]any{"text": 5})})
			},
			want: "create_code refused",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeMetrics{}
			f := newFixture(t, withFake(fake))
			tt.run(t, f)
			_, calls := fake.snapshot()
			if want := []string{tt.want}; !slices.Equal(calls, want) {
				t.Fatalf("calls = %q, want %q", calls, want)
			}
		})
	}
}

func TestMetrics_requestWithoutATokenIsNoCall(t *testing.T) {
	t.Parallel()

	fake := &fakeMetrics{}
	f := newFixture(t, withFake(fake))
	f.do(t, request{body: callBody(t, toolCreateCode, map[string]any{"text": "x"})})
	f.do(t, request{secret: f.expired, body: callBody(t, toolCreateCode, map[string]any{"text": "x"})})
	codes, calls := fake.snapshot()
	if len(codes) != 0 || len(calls) != 0 {
		t.Fatalf("a refused token counted codes %q and calls %q", codes, calls)
	}
}

func TestMetrics_codesMadeAndRefused(t *testing.T) {
	t.Parallel()

	wifi := map[string]any{"kind": "wifi", "fields": map[string]any{"ssid": "Home", "security": "WPA", "password": "secret123"}}
	tests := []struct {
		name string
		tool string
		args any
		want []string
	}{
		{
			name: "free text png", tool: toolCreateCode, args: map[string]any{"text": "x"},
			want: []string{"created mcp png free"},
		},
		{
			name: "guided svg", tool: toolCreateCode, args: map[string]any{"kind": "wifi", "format": "svg", "fields": wifi["fields"]},
			want: []string{"created mcp svg wifi"},
		},
		{
			name: "a batch counts each code", tool: toolCreateCodes,
			args: map[string]any{"codes": []any{map[string]any{"text": "a"}, wifi, map[string]any{"text": "c"}}},
			want: []string{"created mcp png free", "created mcp png wifi", "created mcp png free"},
		},
		{
			name: "the guided fields are refused", tool: toolCreateCode, args: map[string]any{"kind": "wifi", "fields": map[string]any{}},
			want: []string{"refused mcp invalid_fields"},
		},
		{
			name: "no text", tool: toolCreateCode, args: map[string]any{},
			want: []string{"refused mcp text_required"},
		},
		{
			name: "invalid configuration", tool: toolCreateCode,
			args: map[string]any{"text": "x", "style": map[string]any{"foreground": "#101010", "background": "#111111"}},
			want: []string{"refused mcp invalid_configuration"},
		},
		{
			name: "unknown format is other", tool: toolCreateCode, args: map[string]any{"text": "x", "format": "gif"},
			want: []string{"refused mcp unsupported_format"},
		},
		{
			name: "no codes is other", tool: toolCreateCodes, args: map[string]any{"codes": []any{}},
			want: []string{"refused mcp no_codes"},
		},
		{
			name: "too many codes is other", tool: toolCreateCodes, args: map[string]any{"codes": manyCodes(MaxCodes + 1)},
			want: []string{"refused mcp too_many_codes"},
		},
		{
			name: "a batch with bad codes counts each refusal and no code",
			tool: toolCreateCodes,
			args: map[string]any{"codes": []any{map[string]any{"text": "a"}, map[string]any{"kind": "wifi"}, map[string]any{}}},
			want: []string{"refused mcp invalid_fields", "refused mcp text_required"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeMetrics{}
			f := newFixture(t, withFake(fake))
			f.tool(t, f.writer, tt.tool, tt.args)
			codes, _ := fake.snapshot()
			if !slices.Equal(codes, tt.want) {
				t.Fatalf("codes = %q, want %q", codes, tt.want)
			}
		})
	}
}

func TestMetrics_aReaderMakesNoCode(t *testing.T) {
	t.Parallel()

	fake := &fakeMetrics{}
	f := newFixture(t, withFake(fake))
	f.tool(t, f.reader, toolCreateCode, map[string]any{"text": "x"})
	if codes, _ := fake.snapshot(); len(codes) != 0 {
		t.Fatalf("a denied call counted %q", codes)
	}
}

func TestCallLabel(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"ok":                      "ok",
		"ok:3":                    "ok",
		"denied":                  "denied",
		"refused:invalid_fields":  "refused",
		"refused:unknown_tool":    "refused",
		"refused:invalid_codes":   "refused",
		"refused:":                "refused",
		"":                        "",
		"okay":                    "okay",
		"something the SDK added": "something the SDK added",
	}
	for in, want := range tests {
		if got := callLabel(in); got != want {
			t.Errorf("callLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

// series reads the counter family name from registry as "label=value,..." to
// its count, labels in name order.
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
			var key string
			for _, l := range m.GetLabel() {
				if key != "" {
					key += ","
				}
				key += l.GetName() + "=" + l.GetValue()
			}
			out[key] = m.GetCounter().GetValue()
		}
	}
	return out
}

func TestMetrics_everyLabelValueIsDeclared(t *testing.T) {
	t.Parallel()

	registry := prometheus.NewRegistry()
	m := NewMetrics(registry)
	want := map[string]float64{}
	for _, tool := range []string{"list_guided_kinds", "create_code", "create_codes", "unknown"} {
		for _, outcome := range []string{"ok", "denied", "refused"} {
			m.Call(tool, outcome)
			want["outcome="+outcome+",tool="+tool] = 1
		}
	}
	// Gather orders the labels by name, so the keys above are built in order.
	got := series(t, registry, "qarr_mcp_calls_total")
	if len(got) != len(want) {
		t.Fatalf("series = %d, want %d: %v", len(got), len(want), got)
	}
	for key, count := range want {
		if got[key] != count {
			t.Errorf("%s = %v, want %v", key, got[key], count)
		}
	}
}

func TestMetrics_valueOutsideTheSetIsOther(t *testing.T) {
	t.Parallel()

	registry := prometheus.NewRegistry()
	m := NewMetrics(registry)
	m.Call("a tool the caller named", "ok")
	m.Call("create_code", "ok:3")
	m.Call("create_code", "")

	got := series(t, registry, "qarr_mcp_calls_total")
	want := map[string]float64{
		"outcome=ok,tool=other":          1,
		"outcome=other,tool=create_code": 2,
	}
	if len(got) != len(want) {
		t.Fatalf("series = %v, want %v", got, want)
	}
	for key, count := range want {
		if got[key] != count {
			t.Errorf("%s = %v, want %v", key, got[key], count)
		}
	}
}

// TestMetrics_labelNamesAreAllowed fails when the metric gains a label that is
// not on the list. A label that holds a user, a token, a path or a text is
// never on it.
func TestMetrics_labelNamesAreAllowed(t *testing.T) {
	t.Parallel()

	allowed := []string{"tool", "outcome"}
	registry := prometheus.NewRegistry()
	NewMetrics(registry).Call("create_code", "ok")

	families, err := registry.Gather()
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	if len(families) != 1 {
		t.Fatalf("families = %d, want 1", len(families))
	}
	for _, metric := range families[0].GetMetric() {
		for _, label := range metric.GetLabel() {
			if !slices.Contains(allowed, label.GetName()) {
				t.Errorf("the label %q is not allowed", label.GetName())
			}
		}
	}
}

func TestMetrics_noRecorderCountsNothing(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	res := f.tool(t, f.writer, toolCreateCode, map[string]any{"text": "x"})
	if res.IsError {
		t.Fatalf("result = %+v", res)
	}
}
