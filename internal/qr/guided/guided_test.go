// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guided

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// now is the clock of the event tests, the same as in testdata/vectors.json.
var now = time.Date(2026, time.November, 19, 10, 0, 0, 0, time.UTC)

// The white space JavaScript knows and Go does not, or the other way round.
// They are built from their code points so that no invisible character sits
// in this file.
const (
	nbsp      = string(rune(0x00a0))
	emSpace   = string(rune(0x2003))
	zeroWidth = string(rune(0x200b))
	ideoSpace = string(rune(0x3000))
	bom       = string(rune(0xfeff))
)

// vector is one input and its answer: the text, or the error of each field.
type vector struct {
	name    string
	fields  map[string]string
	want    string
	wantErr Errors
}

// check runs the vectors of one kind. A vector with wantErr must be refused
// with exactly those field errors, any other must give exactly its text.
func check(t *testing.T, kind Kind, tests []vector) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Encode(string(kind), tt.fields, now)
			if tt.wantErr != nil {
				var errs Errors
				if !errors.As(err, &errs) {
					t.Fatalf("error = %v, want field errors %v (text %q)", err, tt.wantErr, got)
				}
				if !maps.Equal(errs, tt.wantErr) {
					t.Fatalf("field errors = %v, want %v", errs, tt.wantErr)
				}
				if got != "" {
					t.Fatalf("a refused form gave the text %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("error = %v, want none", err)
			}
			if got != tt.want {
				t.Fatalf("text = %q, want %q", got, tt.want)
			}
		})
	}
}

func fields(pairs ...string) map[string]string {
	m := make(map[string]string, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		m[pairs[i]] = pairs[i+1]
	}
	return m
}

func TestEncode_unknownKind(t *testing.T) {
	t.Parallel()

	for _, kind := range []string{"", "text", "WIFI", "other"} {
		if _, err := Encode(kind, fields("ssid", "x"), now); !errors.Is(err, ErrKind) {
			t.Errorf("Encode(%q) error = %v, want ErrKind", kind, err)
		}
		if Known(kind) {
			t.Errorf("Known(%q) = true", kind)
		}
	}
	for _, kind := range []Kind{WiFi, VCard, Event, Tel, SEPA} {
		if !Known(string(kind)) {
			t.Errorf("Known(%q) = false", kind)
		}
	}
}

func TestErrors_Error(t *testing.T) {
	t.Parallel()

	err := Errors{"password": {Code: CodeRequired}, "ssid": {Code: CodeTooLongBytes, Max: 32}}
	if got, want := err.Error(), "guided fields refused: password required, ssid tooLongBytes"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	// The message names fields and codes and never a value.
	_, got := Encode("wifi", fields("ssid", "secret-network-name\n"), now)
	if strings.Contains(got.Error(), "secret-network-name") {
		t.Fatalf("the message repeats the input: %v", got)
	}
}

func TestFold(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "short", in: "NOTE:abc", want: "NOTE:abc"},
		{name: "exactly 75 octets", in: strings.Repeat("a", 75), want: strings.Repeat("a", 75)},
		{name: "76 octets", in: strings.Repeat("a", 76), want: strings.Repeat("a", 75) + "\r\n a"},
		{
			name: "a continuation line holds 74 and a space",
			in:   strings.Repeat("a", 75+74+1),
			want: strings.Repeat("a", 75) + "\r\n " + strings.Repeat("a", 74) + "\r\n a",
		},
		{
			name: "no break inside a two byte letter",
			in:   strings.Repeat("a", 74) + "ä",
			want: strings.Repeat("a", 74) + "\r\n ä",
		},
		{
			name: "no break inside a four byte letter",
			in:   strings.Repeat("a", 72) + "😀",
			want: strings.Repeat("a", 72) + "\r\n 😀",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := fold(tt.in)
			if got != tt.want {
				t.Fatalf("fold = %q, want %q", got, tt.want)
			}
			if !utf8.ValidString(got) {
				t.Fatalf("fold broke a sequence: %q", got)
			}
			for _, line := range strings.Split(got, "\r\n") {
				if len(line) > 75 {
					t.Fatalf("a line of %d octets: %q", len(line), line)
				}
			}
		})
	}
}

func TestFNV1a(t *testing.T) {
	t.Parallel()

	// The reference values of the algorithm: the offset basis of the empty
	// string, and the published vectors for "a" and "foobar".
	tests := map[string]string{"": "811c9dc5", "a": "e40c292c", "foobar": "bf9cf968"}
	for in, want := range tests {
		if got := fnv1a(in); got != want {
			t.Errorf("fnv1a(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestHasControl(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		in        string
		multiline bool
		want      bool
	}{
		{name: "plain", in: "abc ü", want: false},
		{name: "tab", in: "a\tb", want: true},
		{name: "line feed", in: "a\nb", want: true},
		{name: "carriage return", in: "a\rb", want: true},
		{name: "nul", in: "a\x00b", want: true},
		{name: "unit separator", in: "a\x1fb", want: true},
		{name: "delete", in: "a\x7fb", want: true},
		{name: "next line is no control here", in: "a\u0085b", want: false},
		{name: "multiline tab", in: "a\tb", multiline: true, want: false},
		{name: "multiline line feed", in: "a\nb", multiline: true, want: false},
		{name: "multiline carriage return", in: "a\rb", multiline: true, want: false},
		{name: "multiline vertical tab", in: "a\vb", multiline: true, want: true},
		{name: "multiline form feed", in: "a\fb", multiline: true, want: true},
		{name: "multiline bell", in: "a\ab", multiline: true, want: true},
		{name: "multiline delete", in: "a\x7fb", multiline: true, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := hasControl(tt.in, tt.multiline); got != tt.want {
				t.Fatalf("hasControl(%q, %v) = %v, want %v", tt.in, tt.multiline, got, tt.want)
			}
		})
	}
}

func TestTrim(t *testing.T) {
	t.Parallel()

	tests := []struct{ name, in, want string }{
		{name: "ascii", in: " \t\r\n a \v\f", want: "a"},
		{name: "no-break and ideographic space", in: nbsp + ideoSpace + "a" + emSpace, want: "a"},
		{name: "byte order mark is white space", in: bom + "a" + bom, want: "a"},
		{name: "next line is not white space", in: "\u0085a\u0085", want: "\u0085a\u0085"},
		{name: "zero width space is not white space", in: zeroWidth + "a", want: zeroWidth + "a"},
		{name: "the inside stays", in: " a  b ", want: "a  b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := trim(tt.in); got != tt.want {
				t.Fatalf("trim(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestUpper(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"de89":   "DE89",
		"ß":      "SS",
		"ﬁ":      "FI",
		"ﬃ":      "FFI",
		"ﬅ":      "ST",
		"ı":      "I",
		"ſ":      "S",
		"straße": "STRASSE",
	}
	for in, want := range tests {
		if got := upper(in); got != want {
			t.Errorf("upper(%q) = %q, want %q", in, got, want)
		}
	}
}

// vectorFile is testdata/vectors.json.
type vectorFile struct {
	Now   time.Time `json:"now"`
	Cases []struct {
		Name    string            `json:"name"`
		Kind    string            `json:"kind"`
		Fields  map[string]string `json:"fields"`
		Payload *string           `json:"payload"`
		Errors  Errors            `json:"errors"`
	} `json:"cases"`
}

// TestAgreement holds the Go encoders to what the page answers for the same
// input, byte for byte: the text, or the error code and numbers of each field.
// web/src/qr/guided/agreement.test.ts wrote the expectations.
func TestAgreement(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("testdata/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var file vectorFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}

	kinds := map[string]int{}
	for _, tt := range file.Cases {
		kinds[tt.Kind]++
		t.Run(tt.Kind+"/"+tt.Name, func(t *testing.T) {
			t.Parallel()
			got, err := Encode(tt.Kind, tt.Fields, file.Now)
			if tt.Payload != nil {
				if err != nil {
					t.Fatalf("error = %v, the page answers the text %q", err, *tt.Payload)
				}
				if got != *tt.Payload {
					t.Fatalf("text = %q\nwant   %q", got, *tt.Payload)
				}
				return
			}
			var errs Errors
			if !errors.As(err, &errs) {
				t.Fatalf("error = %v, text %q, the page answers %v", err, got, tt.Errors)
			}
			if !maps.Equal(errs, tt.Errors) {
				t.Fatalf("field errors = %v, want %v", errs, tt.Errors)
			}
		})
	}
	for _, kind := range []Kind{WiFi, VCard, Event, Tel, SEPA} {
		if kinds[string(kind)] == 0 {
			t.Errorf("testdata/vectors.json has no case for %s", kind)
		}
	}
}
