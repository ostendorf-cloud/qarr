// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package qr

import (
	"bytes"
	"encoding/xml"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/qarr/internal/qr/guided"
)

func TestParse_fieldErrors(t *testing.T) {
	t.Parallel()

	_, err := Parse([]byte(`{"v":1,"kind":"wifi","fields":{"ssid":"secret-network\n","password":"short"}}`))
	var refused guided.Errors
	if !errors.As(err, &refused) {
		t.Fatalf("error = %v, want guided field errors", err)
	}
	want := guided.Errors{
		"ssid":     {Code: guided.CodeControl},
		"password": {Code: guided.CodeTooShort, Min: 8},
	}
	if len(refused) != len(want) || refused["ssid"] != want["ssid"] || refused["password"] != want["password"] {
		t.Fatalf("field errors = %v, want %v", refused, want)
	}
	if strings.Contains(err.Error(), "secret-network") || strings.Contains(err.Error(), "short") {
		t.Fatalf("the error repeats the input: %v", err)
	}
}

func TestRender_maxLevel(t *testing.T) {
	t.Parallel()

	res, err := Render(Config{Text: "x", Style: DefaultStyle(), MaxLevel: "M"})
	if err != nil || res.Level != "M" {
		t.Fatalf("Render at M: level %v, error %v", res, err)
	}
	if _, err := Render(Config{Text: "x", Style: DefaultStyle(), MaxLevel: "X"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("an unknown level: error = %v, want ErrInvalid", err)
	}
	if _, err := Render(Config{Text: "x", Style: DefaultStyle(), MaxLevel: "L"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("a level below M: error = %v, want ErrInvalid", err)
	}
}

func TestParse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    Config
		wantErr error
	}{
		{
			name:  "full configuration",
			input: `{"v":1,"text":"hello","style":{"shape":"round","foreground":"#112233","background":"#ffeedd"}}`,
			want:  Config{Text: "hello", Kind: KindFree, Style: Style{Shape: ShapeRound, Foreground: "#112233", Background: "#ffeedd"}},
		},
		{
			name:  "style left out falls back to the default",
			input: `{"v":1,"text":"hello"}`,
			want:  Config{Text: "hello", Kind: KindFree, Style: DefaultStyle()},
		},
		{
			name:  "unknown shape falls back, other fields stay",
			input: `{"v":1,"text":"hello","style":{"shape":"hexagon","foreground":"#112233"}}`,
			want:  Config{Text: "hello", Kind: KindFree, Style: Style{Shape: ShapeSquare, Foreground: "#112233", Background: "#ffffff"}},
		},
		{
			name:  "wrong typed field falls back",
			input: `{"v":1,"text":"hello","style":{"foreground":7}}`,
			want:  Config{Text: "hello", Kind: KindFree, Style: DefaultStyle()},
		},
		{
			name:  "empty background means transparent",
			input: `{"v":1,"text":"hello","style":{"background":""}}`,
			want:  Config{Text: "hello", Kind: KindFree, Style: Style{Shape: ShapeSquare, Foreground: "#000000"}},
		},
		{
			name:  "an unknown kind is read as free text, as the page does",
			input: `{"v":1,"kind":"poem","text":"hello"}`,
			want:  Config{Text: "hello", Kind: KindFree, Style: DefaultStyle()},
		},
		{
			name:  "a guided kind builds its text from its fields",
			input: `{"v":1,"kind":"wifi","fields":{"ssid":"Home","security":"WPA","password":"secret123"}}`,
			want:  Config{Text: "WIFI:T:WPA;S:Home;P:secret123;;", Kind: "wifi", Style: DefaultStyle()},
		},
		{
			name:  "a guided kind beside a text ignores the text, as the page does",
			input: `{"v":1,"kind":"tel","text":"other","fields":{"number":"+49 (0) 151 123456"}}`,
			want:  Config{Text: "tel:+49151123456", Kind: "tel", Style: DefaultStyle()},
		},
		{
			name:  "a guided kind keeps its style",
			input: `{"v":1,"kind":"tel","fields":{"number":"123"},"style":{"shape":"round","foreground":"#112233"}}`,
			want:  Config{Text: "tel:123", Kind: "tel", Style: Style{Shape: ShapeRound, Foreground: "#112233", Background: "#ffffff"}},
		},
		{
			name:  "a field of another type or an unknown field is as if left out",
			input: `{"v":1,"kind":"wifi","fields":{"ssid":"Home","security":"nopass","password":5,"extra":"x"}}`,
			want:  Config{Text: "WIFI:T:nopass;S:Home;;", Kind: "wifi", Style: DefaultStyle()},
		},
		{
			name:  "a SEPA code is held at level M",
			input: `{"v":1,"kind":"sepa","fields":{"name":"Max","iban":"DE89 3704 0044 0532 0130 00"}}`,
			want: Config{
				Text:     "BCD\n002\n1\nSCT\n\nMax\nDE89370400440532013000",
				Kind:     "sepa",
				Style:    DefaultStyle(),
				MaxLevel: "M",
			},
		},
		{
			name:  "an appointment is stamped with the clock",
			input: `{"v":1,"kind":"event","fields":{"title":"Call","start":"2026-12-01T09:00"}}`,
			want: Config{
				Text: "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//qarr//EN\r\nBEGIN:VEVENT\r\nUID:4a9e7c12@qarr\r\n" +
					"DTSTAMP:20261119T100000Z\r\nDTSTART:20261201T090000\r\nSUMMARY:Call\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n",
				Kind:  "event",
				Style: DefaultStyle(),
			},
		},
		{name: "guided fields the page refuses", input: `{"v":1,"kind":"wifi","fields":{"ssid":"x"}}`, wantErr: ErrFields},
		{name: "a guided kind without fields", input: `{"v":1,"kind":"tel"}`, wantErr: ErrFields},
		{name: "guided fields that are not an object", input: `{"v":1,"kind":"tel","fields":"+49"}`, wantErr: ErrFields},
		{name: "unknown version", input: `{"v":2,"text":"hello"}`, wantErr: ErrVersion},
		{name: "missing version", input: `{"text":"hello"}`, wantErr: ErrVersion},
		{name: "version as text", input: `{"v":"1","text":"hello"}`, wantErr: ErrVersion},
		{name: "no text", input: `{"v":1}`, wantErr: ErrEmpty},
		{name: "empty text", input: `{"v":1,"text":""}`, wantErr: ErrEmpty},
		{name: "text of the wrong type", input: `{"v":1,"text":5}`, wantErr: ErrEmpty},
		{name: "not json", input: `nope`, wantErr: ErrInvalid},
		{name: "json null", input: `null`, wantErr: ErrInvalid},
		{name: "json array", input: `[1]`, wantErr: ErrInvalid},
		{name: "empty input", input: ``, wantErr: ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseAt([]byte(tt.input), time.Date(2026, time.November, 19, 10, 0, 0, 0, time.UTC))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && got != tt.want {
				t.Fatalf("config = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRender(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		style func(*Style)
		text  string
	}{
		{name: "default style", text: "https://qarr.example/s/sommerfest?tisch=14"},
		{name: "round modules", text: "round", style: func(s *Style) { s.Shape = ShapeRound }},
		{name: "transparent ground", text: "transparent", style: func(s *Style) { s.Background = "" }},
		{name: "coloured", text: "colour", style: func(s *Style) { s.Foreground = "#0f766e" }},
		{name: "short colour notation", text: "short", style: func(s *Style) { s.Foreground = "#000" }},
		{name: "upper case colour", text: "upper", style: func(s *Style) { s.Foreground = "#0F766E" }},
		{name: "non ASCII text", text: "Grüße aus Köln – 日本語"},
		{name: "digits", text: "0123456789"},
		{name: "a long text", text: strings.Repeat("qarr ", 120)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg := Config{Text: tt.text, Style: DefaultStyle()}
			if tt.style != nil {
				tt.style(&cfg.Style)
			}
			res, err := Render(cfg)
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			// The claim the whole package rests on, read back from the PNG
			// a caller would receive and not from the buffer it was drawn in.
			data, err := res.PNG()
			if err != nil {
				t.Fatalf("PNG: %v", err)
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("decode png: %v", err)
			}
			got, err := Decode(img)
			if err != nil || got != tt.text {
				t.Fatalf("read back %q (%v), want %q", got, err, tt.text)
			}
		})
	}
}

func TestRender_refusals(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cfg     Config
		wantErr error
	}{
		{name: "no text", cfg: Config{Style: DefaultStyle()}, wantErr: ErrEmpty},
		{
			name:    "unknown shape",
			cfg:     Config{Text: "x", Style: Style{Shape: "hexagon", Foreground: "#000000", Background: "#ffffff"}},
			wantErr: ErrInvalid,
		},
		{
			name:    "foreground is not a colour",
			cfg:     Config{Text: "x", Style: Style{Shape: ShapeSquare, Foreground: "red", Background: "#ffffff"}},
			wantErr: ErrInvalid,
		},
		{
			name:    "background is not a colour",
			cfg:     Config{Text: "x", Style: Style{Shape: ShapeSquare, Foreground: "#000000", Background: "#12"}},
			wantErr: ErrInvalid,
		},
		{
			name:    "markup in a colour",
			cfg:     Config{Text: "x", Style: Style{Shape: ShapeSquare, Foreground: `#000000"/><script>`, Background: "#ffffff"}},
			wantErr: ErrInvalid,
		},
		{
			name:    "modules do not stand out",
			cfg:     Config{Text: "x", Style: Style{Shape: ShapeSquare, Foreground: "#777777", Background: "#888888"}},
			wantErr: ErrInvalid,
		},
		{
			name:    "light code on a transparent ground, which prints on white",
			cfg:     Config{Text: "x", Style: Style{Shape: ShapeSquare, Foreground: "#eeeeee", Background: ""}},
			wantErr: ErrInvalid,
		},
		{
			name:    "text too long for any code",
			cfg:     Config{Text: strings.Repeat("a", 4000), Style: DefaultStyle()},
			wantErr: ErrInvalid,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res, err := Render(tt.cfg)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if res != nil {
				t.Fatal("a refused configuration returned a result")
			}
		})
	}
}

func TestResult_SVG(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		shape      Shape
		background string
	}{
		{name: "square", shape: ShapeSquare, background: "#ffffff"},
		{name: "round", shape: ShapeRound, background: "#ffffff"},
		{name: "transparent", shape: ShapeSquare, background: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			style := DefaultStyle()
			style.Shape, style.Background = tt.shape, tt.background
			res, err := Render(Config{Text: "https://qarr.example/", Style: style})
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			svg := res.SVG()

			dark, finder := 0, 0
			for y := range res.size {
				for x := range res.size {
					if res.isDark(x, y) {
						dark++
						if inFinder(res.size, x, y) {
							finder++
						}
					}
				}
			}
			wantCircles := 0
			if tt.shape == ShapeRound {
				wantCircles = dark - finder
			}
			ground := 0
			if tt.background != "" {
				ground = 1
			}
			if got := strings.Count(svg, "<circle"); got != wantCircles {
				t.Errorf("circles = %d, want %d", got, wantCircles)
			}
			if got := strings.Count(svg, "<rect"); got != dark-wantCircles+ground {
				t.Errorf("rects = %d, want %d", got, dark-wantCircles+ground)
			}
			if hasGround := strings.Contains(svg, `<rect width=`); hasGround != (tt.background != "") {
				t.Errorf("ground rect present = %v, want %v", hasGround, tt.background != "")
			}
			if err := xml.Unmarshal([]byte(svg), new(struct{ XMLName xml.Name })); err != nil {
				t.Errorf("svg is not well formed: %v", err)
			}
		})
	}
}

// TestAgreement is the Go half of the agreement with the browser, see
// web/src/qr/agreement.test.ts. For each configuration both renderers drew
// a code. Both PNGs are decoded and must say the text the configuration
// holds.
func TestAgreement(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob(filepath.Join("testdata", "agreement", "*.json"))
	if err != nil || len(files) < 6 {
		t.Fatalf("agreement configurations = %d, %v", len(files), err)
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := Parse(data)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}

			res, err := Render(cfg)
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			goPNG, err := res.PNG()
			if err != nil {
				t.Fatal(err)
			}
			browserPNG, err := os.ReadFile(strings.TrimSuffix(file, ".json") + ".png")
			if err != nil {
				t.Fatal(err)
			}

			// The sizes may differ: the Go encoder picks the densest mode for
			// digits, the page's encoder writes bytes. Only the text and the
			// shape of the picture are held.
			for i, raw := range [][]byte{goPNG, browserPNG} {
				who := []string{"go", "browser"}[i]
				img, err := png.Decode(bytes.NewReader(raw))
				if err != nil {
					t.Fatalf("%s: decode png: %v", who, err)
				}
				got, err := Decode(img)
				if err != nil {
					t.Fatalf("%s: read back: %v", who, err)
				}
				if got != cfg.Text {
					t.Errorf("%s: read back %q, want %q", who, got, cfg.Text)
				}
				if b := img.Bounds(); b.Dx() != b.Dy() {
					t.Errorf("%s: image is %dx%d, want a square", who, b.Dx(), b.Dy())
				}
			}
		})
	}
}
