// SPDX-License-Identifier: Apache-2.0

// Package qr draws a QR code in Go from the same versioned configuration the
// page URL carries, so a style built in the page can be reproduced by a
// script. It mirrors apps/site/app/utils/qr: the same style rules, the same drawing and
// the same decode check. See decisions/0001 and decisions/0002.
//
// A guided kind (WiFi, contact, appointment, telephone number, SEPA) is
// turned into its text by package guided, a port of apps/site/app/utils/qr/guided that
// gives the same text for the same fields.
//
// The two renderers do not produce equal bytes in the picture. They use
// different encoders that may pick different masks. What holds them together
// is that a code from either one reads back as the text it was made from.
package qr

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ostendorf-cloud/qarr/internal/qr/guided"
)

// Version is the one configuration version this package reads. It is the
// page's CURRENT_VERSION. A later version gets its own branch in Parse and
// an already released version's branch is never edited.
const Version = 1

// Shape is how a single dark module is drawn.
type Shape string

// The shapes a configuration can name.
const (
	ShapeSquare Shape = "square"
	ShapeRound  Shape = "round"
)

// KindFree is the kind of a code made from free text. The guided kinds carry
// the name of their guided.Kind.
const KindFree = "free"

// Fixed by the page's default style: the standard asks for four modules of
// margin, and a raster is drawn at eight pixels per module.
const (
	quietZone    = 4
	modulePixels = 8
)

var (
	// ErrInvalid wraps every problem with the shape of a configuration.
	ErrInvalid = errors.New("invalid configuration")
	// ErrNotJSON is a body that is not a JSON object.
	ErrNotJSON = fmt.Errorf("%w: not a JSON object", ErrInvalid)
	// ErrVersion is a configuration whose version this package does not read.
	ErrVersion = fmt.Errorf("%w: unknown version", ErrInvalid)
	// ErrFields is a guided kind whose fields the page would refuse. The
	// error also wraps a guided.Errors, the code of each refused field, and
	// never carries a value.
	ErrFields = fmt.Errorf("%w: guided fields refused", ErrInvalid)
	// ErrEmpty is a configuration without text.
	ErrEmpty = fmt.Errorf("%w: nothing to encode", ErrInvalid)
)

// Style is what a drawn code looks like, apart from what it says. The page
// carries no logo in its link, so there is none here.
type Style struct {
	Shape Shape `json:"shape"`
	// Foreground is the colour of a dark module, as #rrggbb or #rgb.
	Foreground string `json:"foreground"`
	// Background is the colour behind the code. Empty means transparent.
	Background string `json:"background"`
}

// Config is the configuration the page URL fragment carries, written as JSON.
type Config struct {
	Text  string
	Style Style
	// Kind is the guided kind the text was built from, or KindFree. It labels
	// a metric and changes nothing about the drawing.
	Kind string
	// MaxLevel is the highest error correction level a repair may reach.
	// Empty means H. A SEPA code is held at M, as on the page.
	MaxLevel Level
}

// DefaultStyle is a code that scans everywhere: black on white, square.
func DefaultStyle() Style {
	return Style{Shape: ShapeSquare, Foreground: "#000000", Background: "#ffffff"}
}

// Parse reads a configuration the way the page reads its fragment: a field
// that is missing or of the wrong type falls back to its default, so a
// configuration written before a field existed keeps working. Only a
// document that is not an object, an unknown version and guided fields the
// page would refuse are refused. The returned error wraps ErrInvalid.
func Parse(data []byte) (Config, error) {
	return ParseAt(data, time.Now())
}

// ParseAt is Parse with the clock a guided appointment stamps itself with.
func ParseAt(data []byte, now time.Time) (Config, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil || raw == nil {
		return Config{}, ErrNotJSON
	}
	var version float64
	if err := json.Unmarshal(raw["v"], &version); err != nil || version != Version {
		return Config{}, ErrVersion
	}
	cfg := Config{Style: DefaultStyle(), Kind: KindFree}
	// A guided kind builds its own text and the page then ignores any text
	// beside it. Any other kind is read as free text.
	kind, _ := stringOf(raw["kind"])
	if guided.Known(kind) {
		text, err := guidedText(kind, raw["fields"], now)
		if err != nil {
			return Config{}, err
		}
		cfg.Text = text
		cfg.Kind = kind
		if kind == string(guided.SEPA) {
			cfg.MaxLevel = "M"
		}
	} else {
		cfg.Text, _ = stringOf(raw["text"])
	}

	var style map[string]json.RawMessage
	if err := json.Unmarshal(raw["style"], &style); err == nil {
		if shape, ok := stringOf(style["shape"]); ok && (shape == string(ShapeSquare) || shape == string(ShapeRound)) {
			cfg.Style.Shape = Shape(shape)
		}
		if foreground, ok := stringOf(style["foreground"]); ok {
			cfg.Style.Foreground = foreground
		}
		if background, ok := stringOf(style["background"]); ok {
			cfg.Style.Background = background
		}
	}
	if cfg.Text == "" {
		return Config{}, ErrEmpty
	}
	return cfg, nil
}

// guidedText builds the text of a guided kind from the fields object. As the
// page restores a link, only string values count and anything else is as if
// the field were left empty.
func guidedText(kind string, rawFields json.RawMessage, now time.Time) (string, error) {
	var generic map[string]json.RawMessage
	if err := json.Unmarshal(rawFields, &generic); err != nil {
		generic = nil
	}
	fields := make(map[string]string, len(generic))
	for key, value := range generic {
		if s, ok := stringOf(value); ok {
			fields[key] = s
		}
	}
	text, err := guided.Encode(kind, fields, now)
	if err != nil {
		var refused guided.Errors
		if errors.As(err, &refused) {
			return "", fmt.Errorf("%w: %w", ErrFields, refused)
		}
		return "", fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	return text, nil
}

// stringOf reads a JSON string. ok is false for a missing field and for any
// other JSON type.
func stringOf(raw json.RawMessage) (string, bool) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return "", false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", false
	}
	return s, true
}
