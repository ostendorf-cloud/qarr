// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guided

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// A SEPA credit transfer as the EPC QR code, EPC069-12, version 002, UTF-8
// (character set 1), SCT. The text has at most 331 bytes, a name at most 70
// and a remittance text at most 140 characters.
const (
	sepaNameMax       = 70
	sepaRemittanceMax = 140
	sepaPayloadMax    = 331
)

// eeaCountries are the IBAN country codes of the EEA, where the BIC is
// optional. Monaco, San Marino, Andorra, the Vatican, Switzerland and the
// United Kingdom are in SEPA and outside the EEA, so they need one.
var eeaCountries = []string{
	"AT", "BE", "BG", "HR", "CY", "CZ", "DK", "EE", "FI", "FR", "DE", "GR", "HU", "IE",
	"IT", "LV", "LT", "LU", "MT", "NL", "PL", "PT", "RO", "SK", "SI", "ES", "SE",
	"IS", "LI", "NO",
}

var (
	ibanShape = regexp.MustCompile(`^[A-Z]{2}\d{2}[A-Z0-9]{11,30}$`)
	bicShape  = regexp.MustCompile(`^[A-Z]{6}[A-Z0-9]{2}([A-Z0-9]{3})?$`)
	amountRe  = regexp.MustCompile(`^(\d{1,9})(?:[.,](\d{1,2}))?$`)
)

// ibanChecksumOK is ISO 7064 mod 97-10 over the IBAN with its first four
// characters moved to the end and letters read as 10 to 35.
func ibanChecksumOK(iban string) bool {
	moved := iban[4:] + iban[:4]
	remainder := 0
	for _, c := range moved {
		digits := string(c)
		if c >= 'A' && c <= 'Z' {
			digits = strconv.Itoa(int(c) - 55)
		}
		for _, d := range digits {
			remainder = (remainder*10 + int(d-'0')) % 97
		}
	}
	return remainder == 1
}

// parseAmount reads an amount of at most nine whole digits and two decimals,
// with a dot or a comma, on the text and without rounding. It is false for
// anything else, which includes a thousands separator and a sign.
func parseAmount(value string) (string, bool) {
	m := amountRe.FindStringSubmatch(dropSpace(value))
	if m == nil {
		return "", false
	}
	whole, _ := strconv.Atoi(m[1]) // at most nine digits
	return strconv.Itoa(whole) + "." + m[2] + strings.Repeat("0", 2-len(m[2])), true
}

func encodeSEPA(fields map[string]string) (string, Errors) {
	name := trim(fields["name"])
	iban := upper(dropSpace(fields["iban"]))
	bic := upper(dropSpace(fields["bic"]))
	amountText := trim(fields["amount"])
	remittance := trim(fields["remittance"])
	errs := Errors{}

	switch {
	case name == "":
		errs["name"] = FieldError{Code: CodeRequired}
	case hasControl(name, false):
		errs["name"] = FieldError{Code: CodeControl}
	case utf8.RuneCountInString(name) > sepaNameMax:
		errs["name"] = FieldError{Code: CodeTooLong, Max: sepaNameMax}
	}

	shapeOK := ibanShape.MatchString(iban)
	switch {
	case iban == "":
		errs["iban"] = FieldError{Code: CodeRequired}
	case !shapeOK:
		errs["iban"] = FieldError{Code: CodeFormat}
	case !ibanChecksumOK(iban):
		errs["iban"] = FieldError{Code: CodeIBANChecksum}
	}

	switch {
	case bic != "" && !bicShape.MatchString(bic):
		errs["bic"] = FieldError{Code: CodeFormat}
	case bic == "" && shapeOK && !slices.Contains(eeaCountries, iban[:2]):
		errs["bic"] = FieldError{Code: CodeRequired}
	}

	amount := ""
	if amountText != "" {
		switch parsed, ok := parseAmount(amountText); {
		case !ok:
			errs["amount"] = FieldError{Code: CodeFormat}
		case parsed == "0.00":
			errs["amount"] = FieldError{Code: CodeAmountRange}
		default:
			amount = "EUR" + parsed
		}
	}

	switch {
	case hasControl(remittance, false):
		errs["remittance"] = FieldError{Code: CodeControl}
	case utf8.RuneCountInString(remittance) > sepaRemittanceMax:
		errs["remittance"] = FieldError{Code: CodeTooLong, Max: sepaRemittanceMax}
	}

	lines := []string{"BCD", "002", "1", "SCT", bic, name, iban, amount, "", "", remittance}
	for len(lines) > 7 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	text := strings.Join(lines, "\n")
	if len(errs) == 0 && len(text) > sepaPayloadMax {
		errs["remittance"] = FieldError{Code: CodePayloadTooBig, Max: sepaPayloadMax}
	}
	if len(errs) > 0 {
		return "", errs
	}
	return text, nil
}
