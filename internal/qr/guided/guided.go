// SPDX-License-Identifier: Apache-2.0

// Package guided turns a kind and the strings of its form into the text a
// scanner reads. It is the Go side of apps/site/app/utils/qr/guided: the same fields, the
// same rules, the same error code per field and the same bytes for equal
// input. apps/site/tests/qr/guided/testdata/vectors.json holds the cases both sides answer, the page
// writes the expectations (apps/site/tests/qr/guided/agreement.test.ts) and this
// package must meet them.
//
// The rules follow JavaScript where JavaScript and Go differ, so the answers
// stay equal: String.trim and the \s class know other spaces than Go's, and
// toUpperCase writes some letters as two. Where the page has a quirk, the
// quirk is kept and named.
package guided

import (
	"errors"
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Kind is a guided form. Any other kind is free text.
type Kind string

// The guided kinds, the same as GUIDED_KINDS on the page.
const (
	WiFi  Kind = "wifi"
	VCard Kind = "vcard"
	Event Kind = "event"
	Tel   Kind = "tel"
	SEPA  Kind = "sepa"
)

// Known reports whether kind is a guided kind.
func Known(kind string) bool {
	switch Kind(kind) {
	case WiFi, VCard, Event, Tel, SEPA:
		return true
	default:
		return false
	}
}

// The codes a field can be refused with, the same as the page's ErrorCode.
const (
	CodeRequired       = "required"
	CodeNameRequired   = "nameRequired"
	CodeControl        = "control"
	CodeTooLong        = "tooLong"
	CodeTooLongBytes   = "tooLongBytes"
	CodeTooShort       = "tooShort"
	CodeFormat         = "format"
	CodeIBANChecksum   = "ibanChecksum"
	CodeAmountRange    = "amountRange"
	CodeEndBeforeStart = "endBeforeStart"
	CodePayloadTooBig  = "payloadTooBig"
)

// FieldError is why one field was refused. The code is stable, Min and Max
// give the numbers a message needs. It never holds what was typed.
type FieldError struct {
	Code string `json:"code"`
	Min  int    `json:"min,omitempty"`
	Max  int    `json:"max,omitempty"`
}

// Errors is the refusal of a form: one error per field key that blocks it.
type Errors map[string]FieldError

// Error lists the refused fields and their codes, never their values.
func (e Errors) Error() string {
	keys := make([]string, 0, len(e))
	for key := range e {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, key := range keys {
		parts[i] = key + " " + e[key].Code
	}
	return "guided fields refused: " + strings.Join(parts, ", ")
}

// ErrKind is a kind that is not a guided kind.
var ErrKind = errors.New("not a guided kind")

// Encode builds the text of a kind from its fields, the way the page does. A
// key the kind has no field for is ignored. The error is ErrKind, or Errors
// when a field blocks the text. now is the time stamp an event carries.
func Encode(kind string, fields map[string]string, now time.Time) (string, error) {
	var (
		text string
		errs Errors
	)
	switch Kind(kind) {
	case WiFi:
		text, errs = encodeWiFi(fields)
	case VCard:
		text, errs = encodeVCard(fields)
	case Event:
		text, errs = encodeEvent(fields, now)
	case Tel:
		text, errs = encodeTel(fields)
	case SEPA:
		text, errs = encodeSEPA(fields)
	default:
		return "", fmt.Errorf("%w: %q", ErrKind, kind)
	}
	if len(errs) > 0 {
		return "", errs
	}
	return text, nil
}

// jsSpace is what JavaScript's \s and String.trim call white space: the
// ASCII spaces, the no-break and the other Unicode space separators, the
// line and paragraph separators and the byte order mark. Go's \s knows only
// the ASCII ones, and unicode.IsSpace adds U+0085 and misses U+FEFF.
const jsSpace = `\t\n\v\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

func isSpace(r rune) bool {
	switch {
	case r == '\t', r == '\n', r == '\v', r == '\f', r == '\r', r == ' ',
		r == 0xa0, r == 0x1680, r >= 0x2000 && r <= 0x200a,
		r == 0x2028, r == 0x2029, r == 0x202f, r == 0x205f, r == 0x3000, r == 0xfeff:
		return true
	default:
		return false
	}
}

// trim is String.trim.
func trim(s string) string { return strings.TrimFunc(s, isSpace) }

// dropSpace removes every white space character, as replace(/\s+/g) with an empty string.
func dropSpace(s string) string {
	return strings.Map(func(r rune) rune {
		if isSpace(r) {
			return -1
		}
		return r
	}, s)
}

// upperExpansions are the letters whose toUpperCase is plain ASCII letters
// and which Go's simple case mapping leaves alone. An IBAN or a BIC that
// holds one passes the page's shape check as the letters it expands to.
var upperExpansions = strings.NewReplacer(
	"ß", "SS", "ﬀ", "FF", "ﬁ", "FI", "ﬂ", "FL", "ﬃ", "FFI", "ﬄ", "FFL", "ﬅ", "ST", "ﬆ", "ST",
)

// upper is toUpperCase for the values that are checked against an ASCII
// shape. A letter that expands to something else than ASCII fails that shape
// on both sides.
func upper(s string) string { return strings.ToUpper(upperExpansions.Replace(s)) }

// hasControl is any control character, including a line break. With
// multiline a tab and a line break are allowed.
func hasControl(s string, multiline bool) bool {
	for _, r := range s {
		if r > 0x1f && r != 0x7f {
			continue
		}
		if multiline && (r == '\t' || r == '\n' || r == '\r') {
			continue
		}
		return true
	}
	return false
}

var newlines = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// normalizeNewlines makes every line break one LF.
func normalizeNewlines(s string) string { return newlines.Replace(s) }

// fold folds a content line at 75 octets, a break being CRLF and one space,
// never inside a UTF-8 sequence (RFC 5545 section 3.1, RFC 2425 section
// 5.8.1). A continuation line starts with a space that counts against 75.
func fold(line string) string {
	var (
		parts   []string
		current strings.Builder
		size    int
		limit   = 75
	)
	for _, r := range line {
		width := utf8.RuneLen(r)
		if size+width > limit {
			parts = append(parts, current.String())
			current.Reset()
			size = 0
			limit = 74
		}
		current.WriteRune(r)
		size += width
	}
	parts = append(parts, current.String())
	return strings.Join(parts, "\r\n ")
}

// foldLines folds each line and ends the text with CRLF.
func foldLines(lines []string) string {
	folded := make([]string, len(lines))
	for i, line := range lines {
		folded[i] = fold(line)
	}
	return strings.Join(folded, "\r\n") + "\r\n"
}

// fnv1a is FNV-1a over 32 bits as eight hex digits: a stable id from a
// value, not a secret.
func fnv1a(s string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return fmt.Sprintf("%08x", h.Sum32())
}
