// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guided

import (
	"strings"
	"testing"
)

const testIBAN = "DE89 3704 0044 0532 0130 00"

// The vectors are those of web/src/qr/guided/sepa.test.ts.
func TestEncode_sepa(t *testing.T) {
	t.Parallel()

	const compactIBAN = "DE89370400440532013000"
	format := func(key string) Errors { return Errors{key: {Code: CodeFormat}} }
	check(t, SEPA, []vector{
		{
			name:   "every line of the EPC code, UTF-8 and version 002",
			fields: fields("name", "Max Müller", "iban", testIBAN, "bic", "cobadeffxxx", "amount", "12,5", "remittance", "Rechnung 42"),
			want:   "BCD\n002\n1\nSCT\nCOBADEFFXXX\nMax Müller\n" + compactIBAN + "\nEUR12.50\n\n\nRechnung 42",
		},
		{
			name:   "the empty trailing lines are left out and no BIC is needed",
			fields: fields("name", "Max", "iban", testIBAN),
			want:   "BCD\n002\n1\nSCT\n\nMax\n" + compactIBAN,
		},
		{
			name:   "an empty amount line stays when a reference follows",
			fields: fields("name", "Max", "iban", testIBAN, "remittance", "x"),
			want:   "BCD\n002\n1\nSCT\n\nMax\n" + compactIBAN + "\n\n\n\nx",
		},
		{
			name:   "an amount without a reference",
			fields: fields("name", "Max", "iban", testIBAN, "amount", "5"),
			want:   "BCD\n002\n1\nSCT\n\nMax\n" + compactIBAN + "\nEUR5.00",
		},
		{
			name:   "an IBAN with spaces and in lower case",
			fields: fields("name", "Max", "iban", "de89 3704 0044 0532 0130 00"),
			want:   "BCD\n002\n1\nSCT\n\nMax\n" + compactIBAN,
		},
		{
			name:   "an IBAN with Unicode spaces",
			fields: fields("name", "Max", "iban", "DE89"+nbsp+"3704"+ideoSpace+"0044"+bom+"0532 0130 00"),
			want:   "BCD\n002\n1\nSCT\n\nMax\n" + compactIBAN,
		},
		{name: "a next line character is no space of an IBAN", fields: fields("name", "Max", "iban", "DE89\u00853704 0044 0532 0130 00"), wantErr: format("iban")},
		{
			name:    "a wrong checksum, at the IBAN field",
			fields:  fields("name", "Max", "iban", "DE89 3704 0044 0532 0130 01"),
			wantErr: Errors{"iban": {Code: CodeIBANChecksum}},
		},
		{name: "an IBAN that is too short", fields: fields("name", "Max", "iban", "1234"), wantErr: format("iban")},
		{name: "an IBAN of a country code and two digits", fields: fields("name", "Max", "iban", "DE89"), wantErr: format("iban")},
		{
			name:    "an IBAN that is too long",
			fields:  fields("name", "Max", "iban", "DE89 3704 0044 0532 0130 00 99999999999999999"),
			wantErr: format("iban"),
		},
		{
			name:    "a sharp s reads as SS before the shape is checked, as for the page",
			fields:  fields("name", "Max", "iban", "ß89 3704 0044 0532 0130 00"),
			wantErr: Errors{"iban": {Code: CodeIBANChecksum}, "bic": {Code: CodeRequired}},
		},
		{
			name:    "a ligature reads as its letters before the shape is checked",
			fields:  fields("name", "Max", "iban", "ﬁ89 3704 0044 0532 0130 00"),
			wantErr: Errors{"iban": {Code: CodeIBANChecksum}},
		},
		{
			name:   "a dotless i reads as I",
			fields: fields("name", "Max", "iban", "ıT60 X054 2811 1010 0000 0123 456"),
			want:   "BCD\n002\n1\nSCT\n\nMax\nIT60X0542811101000000123456",
		},
		{
			name:    "a missing name and a missing IBAN",
			fields:  nil,
			wantErr: Errors{"name": {Code: CodeRequired}, "iban": {Code: CodeRequired}},
		},
		{
			name:    "a BIC is needed outside the EEA",
			fields:  fields("name", "Max", "iban", "CH93 0076 2011 6238 5295 7"),
			wantErr: Errors{"bic": {Code: CodeRequired}},
		},
		{
			name:   "a BIC given outside the EEA",
			fields: fields("name", "Max", "iban", "CH93 0076 2011 6238 5295 7", "bic", "UBSWCHZH80A"),
			want:   "BCD\n002\n1\nSCT\nUBSWCHZH80A\nMax\nCH9300762011623852957",
		},
		{
			name:   "a BIC of eight characters",
			fields: fields("name", "Max", "iban", testIBAN, "bic", "COBADEFF"),
			want:   "BCD\n002\n1\nSCT\nCOBADEFF\nMax\n" + compactIBAN,
		},
		{name: "a BIC of the wrong shape", fields: fields("name", "Max", "iban", testIBAN, "bic", "ABC"), wantErr: format("bic")},
		{name: "a BIC with a sharp s", fields: fields("name", "Max", "iban", testIBAN, "bic", "ßßßß1234"), wantErr: format("bic")},
		{name: "an amount with a comma", fields: fields("name", "a", "iban", testIBAN, "amount", "0,5"), want: "BCD\n002\n1\nSCT\n\na\n" + compactIBAN + "\nEUR0.50"},
		{name: "an amount with a dot", fields: fields("name", "a", "iban", testIBAN, "amount", "1234.5"), want: "BCD\n002\n1\nSCT\n\na\n" + compactIBAN + "\nEUR1234.50"},
		{name: "the largest amount", fields: fields("name", "a", "iban", testIBAN, "amount", "999999999.99"), want: "BCD\n002\n1\nSCT\n\na\n" + compactIBAN + "\nEUR999999999.99"},
		{name: "an amount with leading zeros", fields: fields("name", "a", "iban", testIBAN, "amount", "0007,1"), want: "BCD\n002\n1\nSCT\n\na\n" + compactIBAN + "\nEUR7.10"},
		{name: "an amount with an inner space", fields: fields("name", "a", "iban", testIBAN, "amount", "1 234"), want: "BCD\n002\n1\nSCT\n\na\n" + compactIBAN + "\nEUR1234.00"},
		{name: "an amount with a no-break space", fields: fields("name", "a", "iban", testIBAN, "amount", "1"+nbsp+"234,5"), want: "BCD\n002\n1\nSCT\n\na\n" + compactIBAN + "\nEUR1234.50"},
		{name: "a thousands separator", fields: fields("name", "a", "iban", testIBAN, "amount", "1.234,56"), wantErr: format("amount")},
		{name: "three decimals", fields: fields("name", "a", "iban", testIBAN, "amount", "12,345"), wantErr: format("amount")},
		{name: "a trailing dot", fields: fields("name", "a", "iban", testIBAN, "amount", "12."), wantErr: format("amount")},
		{name: "a negative amount", fields: fields("name", "a", "iban", testIBAN, "amount", "-5"), wantErr: format("amount")},
		{name: "letters as an amount", fields: fields("name", "a", "iban", testIBAN, "amount", "abc"), wantErr: format("amount")},
		{name: "an amount of ten digits", fields: fields("name", "a", "iban", testIBAN, "amount", "1000000000"), wantErr: format("amount")},
		{name: "an amount of zero", fields: fields("name", "a", "iban", testIBAN, "amount", "0"), wantErr: Errors{"amount": {Code: CodeAmountRange}}},
		{name: "an amount of zero with decimals", fields: fields("name", "a", "iban", testIBAN, "amount", "0,00"), wantErr: Errors{"amount": {Code: CodeAmountRange}}},
		{
			name:   "a name of 70 characters and a reference of 140",
			fields: fields("name", strings.Repeat("a", 70), "iban", testIBAN, "remittance", strings.Repeat("b", 140)),
			want:   "BCD\n002\n1\nSCT\n\n" + strings.Repeat("a", 70) + "\n" + compactIBAN + "\n\n\n\n" + strings.Repeat("b", 140),
		},
		{
			name:    "a name of 71 characters",
			fields:  fields("name", strings.Repeat("a", 71), "iban", testIBAN),
			wantErr: Errors{"name": {Code: CodeTooLong, Max: 70}},
		},
		{
			name:   "a name of 70 characters outside the first plane counts characters",
			fields: fields("name", strings.Repeat("😀", 70), "iban", testIBAN),
			want:   "BCD\n002\n1\nSCT\n\n" + strings.Repeat("😀", 70) + "\n" + compactIBAN,
		},
		{
			name:    "a reference of 141 characters",
			fields:  fields("name", "a", "iban", testIBAN, "remittance", strings.Repeat("b", 141)),
			wantErr: Errors{"remittance": {Code: CodeTooLong, Max: 140}},
		},
		{
			name: "the 331 bytes of the whole text, so a long non ASCII text is refused",
			fields: fields(
				"name", strings.Repeat("ü", 70), "iban", testIBAN, "bic", "COBADEFFXXX",
				"amount", "999999999.99", "remittance", strings.Repeat("b", 140),
			),
			wantErr: Errors{"remittance": {Code: CodePayloadTooBig, Max: 331}},
		},
		{
			name:    "a line break would shift every following line",
			fields:  fields("name", "a\nb", "iban", testIBAN),
			wantErr: Errors{"name": {Code: CodeControl}},
		},
		{
			name:    "a tab in the reference",
			fields:  fields("name", "a", "iban", testIBAN, "remittance", "a\tb"),
			wantErr: Errors{"remittance": {Code: CodeControl}},
		},
		{
			name:   "non ASCII names as they are",
			fields: fields("name", "Zoë Łukasz 日本", "iban", testIBAN),
			want:   "BCD\n002\n1\nSCT\n\nZoë Łukasz 日本\n" + compactIBAN,
		},
		{
			name:   "name and reference are trimmed, the Unicode spaces too",
			fields: fields("name", nbsp+"Max"+bom, "iban", testIBAN, "remittance", " "+ideoSpace+"x "),
			want:   "BCD\n002\n1\nSCT\n\nMax\n" + compactIBAN + "\n\n\n\nx",
		},
	})
}

func TestIBANChecksumOK(t *testing.T) {
	t.Parallel()

	tests := []struct {
		iban string
		want bool
	}{
		{"DE89370400440532013000", true},
		{"GB82WEST12345698765432", true},
		{"FR1420041010050500013M02606", true},
		{"DE89370400440532013001", false},
		{"DE89370400445032013000", false},
	}
	for _, tt := range tests {
		t.Run(tt.iban, func(t *testing.T) {
			t.Parallel()
			if got := ibanChecksumOK(tt.iban); got != tt.want {
				t.Fatalf("ibanChecksumOK(%q) = %v, want %v", tt.iban, got, tt.want)
			}
		})
	}
}

func TestParseAmount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		{"0007,1", "7.10", true},
		{"19.99", "19.99", true},
		{"1 234", "1234.00", true},
		{"0", "0.00", true},
		{"", "", false},
		{"1,", "", false},
		{",5", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			got, ok := parseAmount(tt.in)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("parseAmount(%q) = %q, %v, want %q, %v", tt.in, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestEEACountries(t *testing.T) {
	t.Parallel()

	if got := len(eeaCountries); got != 30 {
		t.Errorf("%d countries, the page lists 30", got)
	}
	for _, code := range []string{"CH", "GB", "MC", "SM", "AD", "VA"} {
		for _, in := range eeaCountries {
			if in == code {
				t.Errorf("%s is in the EEA list", code)
			}
		}
	}
}
