// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guided

import (
	"regexp"
	"strings"
)

// A contact as vCard 3.0, RFC 2426, in a QR code the way phones read it.
// Lines end in CRLF and are folded at 75 octets (RFC 2425 section 5.8.1).
// Only a first or a last name is required. A line break in a single line field
// would start a new property, so it is refused.

var (
	// The classes name the white space JavaScript knows, so an address with
	// a no-break space is refused as on the page.
	vcardPhone = regexp.MustCompile(`^\+?[0-9 ()./\-]{3,30}$`)
	vcardEmail = regexp.MustCompile(`^[^` + jsSpace + `@]+@[^` + jsSpace + `@]+\.[^` + jsSpace + `@]+$`)
	// The scheme is spelled out in both cases: a case insensitive match would
	// also take the long s and the Kelvin sign, which the page does not.
	vcardURL = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.\-]*://[^` + jsSpace + `]+$`)
)

// vcardEscaper escapes a backslash, a semicolon and a comma, and writes a
// line break as \n. Line breaks are made one LF first.
var vcardEscaper = strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, "\n", `\n`)

func escapeVCard(value string) string {
	return vcardEscaper.Replace(normaliseNewlines(value))
}

func encodeVCard(fields map[string]string) (string, Errors) {
	v := func(key string) string { return trim(fields[key]) }
	given, family := v("given"), v("family")
	errs := Errors{}

	for _, key := range []string{
		"given", "family", "org", "title", "email", "phone", "url",
		"street", "postal", "city", "country",
	} {
		if hasControl(v(key), false) {
			errs[key] = FieldError{Code: CodeControl}
		}
	}
	if hasControl(fields["note"], true) {
		errs["note"] = FieldError{Code: CodeControl}
	}

	if given == "" && family == "" {
		errs["given"] = FieldError{Code: CodeNameRequired}
		errs["family"] = FieldError{Code: CodeNameRequired}
	}
	phone, phoneOK := normalisePhone(v("phone"))
	if _, bad := errs["phone"]; v("phone") != "" && !bad && (!vcardPhone.MatchString(v("phone")) || !phoneOK) {
		errs["phone"] = FieldError{Code: CodeFormat}
	}
	if _, bad := errs["email"]; v("email") != "" && !bad && !vcardEmail.MatchString(v("email")) {
		errs["email"] = FieldError{Code: CodeFormat}
	}
	if _, bad := errs["url"]; v("url") != "" && !bad && !vcardURL.MatchString(v("url")) {
		errs["url"] = FieldError{Code: CodeFormat}
	}
	if len(errs) > 0 {
		return "", errs
	}

	names := make([]string, 0, 2)
	for _, name := range []string{given, family} {
		if name != "" {
			names = append(names, name)
		}
	}
	lines := []string{
		"BEGIN:VCARD",
		"VERSION:3.0",
		"N:" + escapeVCard(family) + ";" + escapeVCard(given) + ";;;",
		"FN:" + escapeVCard(strings.Join(names, " ")),
	}
	if org := v("org"); org != "" {
		lines = append(lines, "ORG:"+escapeVCard(org))
	}
	if title := v("title"); title != "" {
		lines = append(lines, "TITLE:"+escapeVCard(title))
	}
	if phone != "" {
		lines = append(lines, "TEL;TYPE=VOICE:"+phone)
	}
	if email := v("email"); email != "" {
		lines = append(lines, "EMAIL;TYPE=INTERNET:"+escapeVCard(email))
	}
	if url := v("url"); url != "" {
		lines = append(lines, "URL:"+url)
	}
	if v("street") != "" || v("postal") != "" || v("city") != "" || v("country") != "" {
		parts := []string{"", "", v("street"), v("city"), "", v("postal"), v("country")}
		for i, part := range parts {
			parts[i] = escapeVCard(part)
		}
		lines = append(lines, "ADR;TYPE=WORK:"+strings.Join(parts, ";"))
	}
	if note := trim(fields["note"]); note != "" {
		lines = append(lines, "NOTE:"+escapeVCard(note))
	}
	lines = append(lines, "END:VCARD")
	return foldLines(lines), nil
}
