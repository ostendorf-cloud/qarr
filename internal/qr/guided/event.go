// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guided

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// An appointment as an iCalendar VEVENT, RFC 5545, the way a phone reads it
// from a QR code. Times are floating local times, as the page's inputs have
// no zone. A whole day has an exclusive end, the day after the last one.

var (
	eventTimed = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})$`)
	eventDay   = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})$`)
)

// eventEscaper escapes a backslash, a semicolon and a comma, and writes a
// line break as \n. Line breaks are made one LF first.
var eventEscaper = strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, "\n", `\n`)

func escapeText(value string) string {
	return eventEscaper.Replace(normaliseNewlines(value))
}

// realDay reports whether the date exists. The page asks Date.UTC, which reads
// a year from 0 to 99 as 1900 to 1999, so those years are never real there.
func realDay(y, m, d int) bool {
	if y < 100 {
		return false
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	return t.Year() == y && int(t.Month()) == m && t.Day() == d
}

// parseTime reads the value of a date or a date time input as the compact
// form of iCalendar. It is false for another shape and for a date that does
// not exist.
func parseTime(value string, allDay bool) (string, bool) {
	if allDay {
		m := eventDay.FindStringSubmatch(value)
		if m == nil || !realDay(atoi(m[1]), atoi(m[2]), atoi(m[3])) {
			return "", false
		}
		return m[1] + m[2] + m[3], true
	}
	m := eventTimed.FindStringSubmatch(value)
	if m == nil || !realDay(atoi(m[1]), atoi(m[2]), atoi(m[3])) || atoi(m[4]) > 23 || atoi(m[5]) > 59 {
		return "", false
	}
	return m[1] + m[2] + m[3] + "T" + m[4] + m[5] + "00", true
}

func atoi(digits string) int {
	n, _ := strconv.Atoi(digits) // the callers matched \d+ of at most four digits
	return n
}

// nextDay is the day after a compact date. The page writes it with
// toISOString, which writes a year after 9999 as "+010000-01-01". It then cuts
// ten characters and drops the hyphens, so the day after 9999-12-31 is
// "+01000001". The same text is kept here, so the two answers stay equal.
func nextDay(compact string) string {
	t := time.Date(atoi(compact[:4]), time.Month(atoi(compact[4:6])), atoi(compact[6:8])+1, 0, 0, 0, 0, time.UTC)
	if t.Year() > 9999 {
		return fmt.Sprintf("+%06d%02d", t.Year(), int(t.Month()))
	}
	return t.Format("20060102")
}

func encodeEvent(fields map[string]string, now time.Time) (string, Errors) {
	title := trim(fields["title"])
	location := trim(fields["location"])
	description := trim(fields["description"])
	allDay := fields["allDay"] == "true"
	errs := Errors{}

	switch {
	case title == "":
		errs["title"] = FieldError{Code: CodeRequired}
	case hasControl(title, false):
		errs["title"] = FieldError{Code: CodeControl}
	}
	if hasControl(location, false) {
		errs["location"] = FieldError{Code: CodeControl}
	}
	if hasControl(description, true) {
		errs["description"] = FieldError{Code: CodeControl}
	}

	// The inputs give a value in an exact shape, so a space around it is a
	// format error and no trimming is done here, as on the page.
	start, startOK := parseTime(fields["start"], allDay)
	switch {
	case fields["start"] == "":
		errs["start"] = FieldError{Code: CodeRequired}
	case !startOK:
		errs["start"] = FieldError{Code: CodeFormat}
	}

	var end string
	if fields["end"] != "" {
		var endOK bool
		end, endOK = parseTime(fields["end"], allDay)
		switch {
		case !endOK:
			errs["end"] = FieldError{Code: CodeFormat}
		case startOK && end < start:
			errs["end"] = FieldError{Code: CodeEndBeforeStart}
		}
	}
	if len(errs) > 0 {
		return "", errs
	}

	uid := fnv1a(strings.Join([]string{title, fields["start"], fields["end"], location, description}, "\n"))
	lines := []string{
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:-//qarr//EN",
		"BEGIN:VEVENT",
		"UID:" + uid + "@qarr",
		"DTSTAMP:" + now.UTC().Format("20060102T150405Z"),
	}
	if allDay {
		lines = append(lines, "DTSTART;VALUE=DATE:"+start)
		if end != "" {
			lines = append(lines, "DTEND;VALUE=DATE:"+nextDay(end))
		}
	} else {
		lines = append(lines, "DTSTART:"+start)
		if end != "" {
			lines = append(lines, "DTEND:"+end)
		}
	}
	lines = append(lines, "SUMMARY:"+escapeText(title))
	if location != "" {
		lines = append(lines, "LOCATION:"+escapeText(location))
	}
	if description != "" {
		lines = append(lines, "DESCRIPTION:"+escapeText(description))
	}
	lines = append(lines, "END:VEVENT", "END:VCALENDAR")
	return foldLines(lines), nil
}
