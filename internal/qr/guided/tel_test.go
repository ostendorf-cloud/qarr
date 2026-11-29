// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guided

import "testing"

// The vectors are those of web/src/qr/guided/tel.test.ts.
func TestEncode_tel(t *testing.T) {
	t.Parallel()

	format := Errors{"number": {Code: CodeFormat}}
	check(t, Tel, []vector{
		{name: "a global number without its separators", fields: fields("number", "+49 (151) 123-4567"), want: "tel:+491511234567"},
		{name: "a zero after the country code, spaced", fields: fields("number", "+49 (0) 151 123456"), want: "tel:+49151123456"},
		{name: "a zero after the country code, tight", fields: fields("number", "+49 (0)151 123456"), want: "tel:+49151123456"},
		{name: "a zero after the country code, no spaces", fields: fields("number", "+49(0)151123456"), want: "tel:+49151123456"},
		{name: "a zero after a 00 country code", fields: fields("number", "0049 (0) 151 123456"), want: "tel:0049151123456"},
		{name: "a zero after the country code, with a slash", fields: fields("number", "+49 (0)151/123456"), want: "tel:+49151123456"},
		{name: "a zero after a one digit country code", fields: fields("number", "+1 (0) 555 1234"), want: "tel:+15551234"},
		{name: "a zero in parentheses at the start", fields: fields("number", "(0) 151 123456"), wantErr: format},
		{name: "a zero with a digit in parentheses", fields: fields("number", "+49 (0151) 123456"), wantErr: format},
		{name: "a zero in parentheses in the middle", fields: fields("number", "+49 151 (0) 123456"), wantErr: format},
		{name: "an area code in parentheses of a local number", fields: fields("number", "(0151) 123456"), want: "tel:0151123456"},
		{name: "an area code in parentheses after a plus", fields: fields("number", "+49 (151) 123456"), want: "tel:+49151123456"},
		{name: "a local number as typed digits", fields: fields("number", "0151/1234567"), want: "tel:01511234567"},
		{name: "an empty number", fields: fields("number", "  "), wantErr: Errors{"number": {Code: CodeRequired}}},
		{name: "no number", fields: nil, wantErr: Errors{"number": {Code: CodeRequired}}},
		{name: "letters", fields: fields("number", "+49 151 abc"), wantErr: format},
		{name: "a plus in the middle", fields: fields("number", "49+151123"), wantErr: format},
		{name: "a plus alone", fields: fields("number", "+"), wantErr: format},
		{name: "separators alone", fields: fields("number", "-./"), wantErr: format},
		{name: "two digits", fields: fields("number", "12"), wantErr: Errors{"number": {Code: CodeTooShort, Min: 3}}},
		{name: "three digits", fields: fields("number", "123"), want: "tel:123"},
		{name: "16 digits", fields: fields("number", "+1234567890123456"), wantErr: Errors{"number": {Code: CodeTooLong, Max: 15}}},
		{name: "15 digits", fields: fields("number", "+123456789012345"), want: "tel:+123456789012345"},
		{name: "no-break spaces are separators, as for the page", fields: fields("number", "+49"+nbsp+"151"+nbsp+"123456"), want: "tel:+49151123456"},
		{name: "a byte order mark and an ideographic space", fields: fields("number", bom+"+49"+ideoSpace+"151 123456"), want: "tel:+49151123456"},
		{name: "a next line character is no separator", fields: fields("number", "+49\u0085151123456"), wantErr: format},
		{name: "arabic indic digits are no digits", fields: fields("number", "+٤٩١٥١١٢٣٤٥٦"), wantErr: format},
	})
}
