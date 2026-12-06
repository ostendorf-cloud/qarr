// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guided

import (
	"strings"
	"testing"
)

// The vectors are those of web/src/qr/guided/vcard.test.ts.
func TestEncode_vcard(t *testing.T) {
	t.Parallel()

	card := func(lines ...string) string {
		return strings.Join(append([]string{"BEGIN:VCARD", "VERSION:3.0"}, lines...), "\r\n") + "\r\nEND:VCARD\r\n"
	}
	check(t, VCard, []vector{
		{
			name: "a full card, separators and line breaks escaped",
			fields: fields(
				"given", "Anna", "family", "Schmidt", "org", "ACME; Inc", "title", "Head, Sales",
				"phone", "+49 151 1234567", "email", "anna@example.org", "url", "https://example.org/a",
				"note", "Line one\nLine, two\\",
			),
			want: card(
				"N:Schmidt;Anna;;;",
				"FN:Anna Schmidt",
				`ORG:ACME\; Inc`,
				`TITLE:Head\, Sales`,
				"TEL;TYPE=VOICE:+491511234567",
				"EMAIL;TYPE=INTERNET:anna@example.org",
				"URL:https://example.org/a",
				`NOTE:Line one\nLine\, two\\`,
			),
		},
		{name: "every empty optional field is left out", fields: fields("given", "Anna"), want: card("N:;Anna;;;", "FN:Anna")},
		{name: "a family name alone", fields: fields("family", "Schmidt"), want: card("N:Schmidt;;;;", "FN:Schmidt")},
		{
			name:   "the address is one value, each part escaped on its own",
			fields: fields("family", "X", "street", "Main St; 1", "postal", "12345", "city", "Exampletown", "country", "DE"),
			want:   card("N:X;;;;", "FN:X", `ADR;TYPE=WORK:;;Main St\; 1;Exampletown;;12345;DE`),
		},
		{
			name:   "an address of one part",
			fields: fields("family", "X", "city", "Exampletown"),
			want:   card("N:X;;;;", "FN:X", "ADR;TYPE=WORK:;;;Exampletown;;;"),
		},
		{
			name:   "a Windows line break in the note is one line break",
			fields: fields("given", "A", "note", "a\r\nb"),
			want:   card("N:;A;;;", "FN:A", `NOTE:a\nb`),
		},
		{
			name:   "a lone carriage return and a tab in the note",
			fields: fields("given", "A", "note", "a\rb\tc"),
			want:   card("N:;A;;;", "FN:A", "NOTE:a\\nb\tc"),
		},
		{
			name:   "a long line folds at 75 octets with a CRLF and a space",
			fields: fields("given", "A", "note", strings.Repeat("a", 100)),
			want:   card("N:;A;;;", "FN:A", "NOTE:"+strings.Repeat("a", 70)+"\r\n "+strings.Repeat("a", 30)),
		},
		{
			name:   "a fold never lands inside a multi byte character",
			fields: fields("given", "A", "note", strings.Repeat("ä", 50)),
			want:   card("N:;A;;;", "FN:A", "NOTE:"+strings.Repeat("ä", 35)+"\r\n "+strings.Repeat("ä", 15)),
		},
		{
			name:   "non ASCII names",
			fields: fields("given", "Zoë", "family", "Łukasz"),
			want:   card("N:Łukasz;Zoë;;;", "FN:Zoë Łukasz"),
		},
		{
			name:   "white space around a value is trimmed, the Unicode ones too",
			fields: fields("given", nbsp+"Anna"+bom, "family", " "+ideoSpace+"Schmidt"+emSpace),
			want:   card("N:Schmidt;Anna;;;", "FN:Anna Schmidt"),
		},
		{
			name:    "a first or a last name is needed, and said at both fields",
			fields:  fields("org", "ACME"),
			wantErr: Errors{"given": {Code: CodeNameRequired}, "family": {Code: CodeNameRequired}},
		},
		{
			name:    "a name of white space only",
			fields:  fields("given", " "+nbsp, "family", "\t"),
			wantErr: Errors{"given": {Code: CodeNameRequired}, "family": {Code: CodeNameRequired}},
		},
		{
			name:   "the zero after a country code leaves the telephone, as for tel",
			fields: fields("given", "A", "phone", "+49 (0) 151 123456"),
			want:   card("N:;A;;;", "FN:A", "TEL;TYPE=VOICE:+49151123456"),
		},
		{
			name:    "a no-break space is no character of the telephone shape, unlike for tel",
			fields:  fields("given", "A", "phone", "+49"+nbsp+"151"+nbsp+"1234567"),
			wantErr: Errors{"phone": {Code: CodeFormat}},
		},
		{
			name:    "a zero in parentheses it cannot place",
			fields:  fields("given", "A", "phone", "(0) 151 123456"),
			wantErr: Errors{"phone": {Code: CodeFormat}},
		},
		{
			name:    "a telephone of two characters",
			fields:  fields("given", "A", "phone", "12"),
			wantErr: Errors{"phone": {Code: CodeFormat}},
		},
		{
			name:   "telephone, email and website of the wrong shape",
			fields: fields("given", "A", "phone", "call me", "email", "a", "url", "example.org"),
			wantErr: Errors{
				"phone": {Code: CodeFormat}, "email": {Code: CodeFormat}, "url": {Code: CodeFormat},
			},
		},
		{
			name:    "an email with an ideographic space",
			fields:  fields("given", "A", "email", "a"+ideoSpace+"b@example.org"),
			wantErr: Errors{"email": {Code: CodeFormat}},
		},
		{
			name:    "an email without a dot in the domain",
			fields:  fields("given", "A", "email", "a@b"),
			wantErr: Errors{"email": {Code: CodeFormat}},
		},
		{
			name:   "a website with an upper case scheme",
			fields: fields("given", "A", "url", "HTTPS://Example.org/Path"),
			want:   card("N:;A;;;", "FN:A", "URL:HTTPS://Example.org/Path"),
		},
		{
			name:    "a website scheme with a long s is not a letter of the scheme",
			fields:  fields("given", "A", "url", "ſtp://example.org"),
			wantErr: Errors{"url": {Code: CodeFormat}},
		},
		{
			name:    "a website with a space",
			fields:  fields("given", "A", "url", "https://example.org/a b"),
			wantErr: Errors{"url": {Code: CodeFormat}},
		},
		{
			name:   "a website is written as typed, a comma and a semicolon included",
			fields: fields("given", "A", "url", "https://example.org/a,b;c"),
			want:   card("N:;A;;;", "FN:A", "URL:https://example.org/a,b;c"),
		},
		{
			name:    "a line break in a single line field would start a property",
			fields:  fields("given", "A\nEND:VCARD"),
			wantErr: Errors{"given": {Code: CodeControl}},
		},
		{
			name:    "a control character in the address",
			fields:  fields("given", "A", "street", "a\x00b"),
			wantErr: Errors{"street": {Code: CodeControl}},
		},
		{
			name:    "a control character other than a tab or a line break in the note",
			fields:  fields("given", "A", "note", "a\x01b"),
			wantErr: Errors{"note": {Code: CodeControl}},
		},
		{
			name:    "a malformed telephone with a control character says control only",
			fields:  fields("given", "A", "phone", "12\n3"),
			wantErr: Errors{"phone": {Code: CodeControl}},
		},
	})
}
