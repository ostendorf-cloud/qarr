// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package qr draws a QR code in Go from the same versioned configuration the
// page URL carries, so a style built in the page can be reproduced by a
// script. It mirrors web/src/qr: the same style rules, the same drawing and
// the same decode check. See docs/adr/0001 and docs/adr/0002.
//
// The two renderers do not produce equal bytes. They use different encoders
// that may pick different masks. What holds them together is that a code
// from either one reads back as the text it was made from.
package qr

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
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

// Fixed by the page's default style: the standard asks for four modules of
// margin, and a raster is drawn at eight pixels per module.
const (
	quietZone    = 4
	modulePixels = 8
)

var (
	// ErrInvalid wraps every problem with the shape of a configuration.
	ErrInvalid = errors.New("invalid configuration")
	// ErrVersion is a configuration whose version this package does not read.
	ErrVersion = fmt.Errorf("%w: unknown version", ErrInvalid)
	// ErrGuided is a configuration with a guided kind. The page builds the
	// text of a guided kind from its form fields. This package does not
	// rebuild those texts, so it refuses them instead of drawing something
	// else.
	ErrGuided = fmt.Errorf("%w: guided kinds are not supported", ErrInvalid)
	// ErrEmpty is a configuration without text.
	ErrEmpty = fmt.Errorf("%w: nothing to encode", ErrInvalid)
)

// guidedKinds are the kinds web/src/qr/guided knows. Any other value is read
// as free text, the same way the page reads it.
var guidedKinds = map[string]bool{
	"wifi": true, "vcard": true, "event": true, "tel": true, "sepa": true,
}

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
}

// DefaultStyle is a code that scans everywhere: black on white, square.
func DefaultStyle() Style {
	return Style{Shape: ShapeSquare, Foreground: "#000000", Background: "#ffffff"}
}

// Parse reads a configuration the way the page reads its fragment: a field
// that is missing or of the wrong type falls back to its default, so a
// configuration written before a field existed keeps working. Only a
// document that is not an object, an unknown version and a guided kind are
// refused. The returned error wraps ErrInvalid.
func Parse(data []byte) (Config, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil || raw == nil {
		return Config{}, fmt.Errorf("%w: not a JSON object", ErrInvalid)
	}
	var version float64
	if err := json.Unmarshal(raw["v"], &version); err != nil || version != Version {
		return Config{}, ErrVersion
	}
	if kind, ok := stringOf(raw["kind"]); ok && guidedKinds[kind] {
		return Config{}, ErrGuided
	}

	cfg := Config{Style: DefaultStyle()}
	cfg.Text, _ = stringOf(raw["text"])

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
