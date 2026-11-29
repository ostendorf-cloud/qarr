// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guided

import (
	"regexp"
	"strings"
)

// A telephone number as a tel: URI, RFC 3966. E.164 allows 15 digits. A
// number of fewer than 3 digits is no number anyone dials.
const (
	phoneMinDigits = 3
	phoneMaxDigits = 15
)

var (
	phoneSeparators = regexp.MustCompile(`[` + jsSpace + `.\-/]`)
	phoneGlobal     = regexp.MustCompile(`^(\+|00)`)
	phoneCountry    = regexp.MustCompile(`^(\+|00)\d{1,3}\(0\)`)
	phoneDigits     = regexp.MustCompile(`^\+?\d+$`)
)

// normalisePhone is the number as the digits a dialler takes: no separators,
// no zero in parentheses that follows a country code, and a leading plus kept.
// It is false for a zero in parentheses it cannot place and for anything
// else than digits.
func normalisePhone(value string) (string, bool) {
	compact := phoneSeparators.ReplaceAllString(value, "")
	global := phoneGlobal.MatchString(compact)
	if phoneCountry.MatchString(compact) {
		compact = strings.Replace(compact, "(0)", "", 1)
	}
	// What is left of a zero in parentheses is not decidable here.
	if global && strings.Contains(compact, "(0") || !global && strings.Contains(compact, "(0)") {
		return "", false
	}
	compact = strings.NewReplacer("(", "", ")", "").Replace(compact)
	if !phoneDigits.MatchString(compact) {
		return "", false
	}
	return compact, true
}

func encodeTel(fields map[string]string) (string, Errors) {
	raw := trim(fields["number"])
	compact, ok := normalisePhone(raw)
	errs := Errors{}

	switch {
	case raw == "":
		errs["number"] = FieldError{Code: CodeRequired}
	case !ok:
		errs["number"] = FieldError{Code: CodeFormat}
	default:
		digits := len(strings.Replace(compact, "+", "", 1))
		switch {
		case digits < phoneMinDigits:
			errs["number"] = FieldError{Code: CodeTooShort, Min: phoneMinDigits}
		case digits > phoneMaxDigits:
			errs["number"] = FieldError{Code: CodeTooLong, Max: phoneMaxDigits}
		}
	}
	if len(errs) > 0 {
		return "", errs
	}
	return "tel:" + compact, nil
}
