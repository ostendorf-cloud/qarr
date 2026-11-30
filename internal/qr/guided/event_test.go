// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guided

import (
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The vectors are those of web/src/qr/guided/event.test.ts. The UID is a hash
// of the entries, so a vector names it as the page computed it.
func TestEncode_event(t *testing.T) {
	t.Parallel()

	event := func(uid string, lines ...string) string {
		head := []string{
			"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//qarr//EN", "BEGIN:VEVENT",
			"UID:" + uid + "@qarr", "DTSTAMP:20261119T100000Z",
		}
		tail := []string{"END:VEVENT", "END:VCALENDAR"}
		return strings.Join(append(append(head, lines...), tail...), "\r\n") + "\r\n"
	}
	format := func(key string) Errors { return Errors{key: {Code: CodeFormat}} }
	check(t, Event, []vector{
		{
			name: "a timed event with floating times and escaped text",
			fields: fields(
				"title", "Meet, plan; go", "start", "2026-12-01T14:30", "end", "2026-12-01T15:30",
				"location", "Room 1", "description", "a\nb\\c",
			),
			want: event("2c31fb39",
				"DTSTART:20261201T143000", "DTEND:20261201T153000",
				`SUMMARY:Meet\, plan\; go`, "LOCATION:Room 1", `DESCRIPTION:a\nb\\c`),
		},
		{
			name:   "no DTEND, LOCATION and DESCRIPTION when empty",
			fields: fields("title", "Call", "start", "2026-12-01T09:00"),
			want:   event("4a9e7c12", "DTSTART:20261201T090000", "SUMMARY:Call"),
		},
		{
			name:   "a whole day with an exclusive end, across a month and a year",
			fields: fields("title", "Holiday", "allDay", "true", "start", "2026-12-30", "end", "2026-12-31"),
			want:   event("fec6ad3c", "DTSTART;VALUE=DATE:20261230", "DTEND;VALUE=DATE:20270101", "SUMMARY:Holiday"),
		},
		{
			name:   "the day after a leap day",
			fields: fields("title", "x", "allDay", "true", "start", "2028-02-28", "end", "2028-02-29"),
			want:   event("55cca104", "DTSTART;VALUE=DATE:20280228", "DTEND;VALUE=DATE:20280301", "SUMMARY:x"),
		},
		{
			name:    "the title and the start are needed, at their own fields",
			fields:  nil,
			wantErr: Errors{"title": {Code: CodeRequired}, "start": {Code: CodeRequired}},
		},
		{name: "an impossible date", fields: fields("title", "x", "start", "2026-02-30T10:00"), wantErr: format("start")},
		{name: "hour 25", fields: fields("title", "x", "start", "2026-12-01T25:00"), wantErr: format("start")},
		{name: "minute 60", fields: fields("title", "x", "start", "2026-12-01T10:60"), wantErr: format("start")},
		{name: "month 13", fields: fields("title", "x", "start", "2026-13-01T10:00"), wantErr: format("start")},
		{name: "month 0", fields: fields("title", "x", "start", "2026-00-10T10:00"), wantErr: format("start")},
		{name: "day 0", fields: fields("title", "x", "start", "2026-01-00T10:00"), wantErr: format("start")},
		{
			name:    "the time of a timed event in the mode of a whole day",
			fields:  fields("title", "x", "allDay", "true", "start", "2026-12-01T10:00"),
			wantErr: format("start"),
		},
		{name: "a date in the mode of a timed event", fields: fields("title", "x", "start", "2026-12-01"), wantErr: format("start")},
		{name: "a space before the start is no format", fields: fields("title", "x", "start", " 2026-12-01T10:00"), wantErr: format("start")},
		{
			name:    "an end that is not a time",
			fields:  fields("title", "x", "start", "2026-12-01T10:00", "end", "tomorrow"),
			wantErr: format("end"),
		},
		{
			name:    "an end before the start, at the end field",
			fields:  fields("title", "x", "start", "2026-12-01T10:00", "end", "2026-12-01T09:59"),
			wantErr: Errors{"end": {Code: CodeEndBeforeStart}},
		},
		{
			name:    "a whole day end before the start",
			fields:  fields("title", "x", "allDay", "true", "start", "2026-12-02", "end", "2026-12-01"),
			wantErr: Errors{"end": {Code: CodeEndBeforeStart}},
		},
		{
			name:    "the year 99 is no year, as for the page's Date.UTC",
			fields:  fields("title", "x", "start", "0099-01-01T10:00"),
			wantErr: format("start"),
		},
		{
			name:    "the year 0",
			fields:  fields("title", "x", "allDay", "true", "start", "0000-01-01"),
			wantErr: format("start"),
		},
		{
			name:    "a line break in the title",
			fields:  fields("title", "a\nb", "start", "2026-12-01T10:00"),
			wantErr: Errors{"title": {Code: CodeControl}},
		},
		{
			name:    "a line break in the location",
			fields:  fields("title", "x", "start", "2026-12-01T10:00", "location", "a\r\nb"),
			wantErr: Errors{"location": {Code: CodeControl}},
		},
		{
			name:    "a control character in the description",
			fields:  fields("title", "x", "start", "2026-12-01T10:00", "description", "a\x07b"),
			wantErr: Errors{"description": {Code: CodeControl}},
		},
	})
}

func TestEncode_eventText(t *testing.T) {
	t.Parallel()

	uid := regexp.MustCompile(`\r\nUID:([^\r]+)\r\n`)
	build := func(t *testing.T, f map[string]string) string {
		t.Helper()
		got, err := Encode("event", f, now)
		if err != nil {
			t.Fatalf("Encode: %v", err)
		}
		return got
	}
	uidOf := func(text string) string {
		m := uid.FindStringSubmatch(text)
		if m == nil {
			return ""
		}
		return m[1]
	}

	t.Run("the UID is eight hex digits of the entries", func(t *testing.T) {
		t.Parallel()
		got := uidOf(build(t, fields("title", "A", "start", "2026-12-01T09:00")))
		if !regexp.MustCompile(`^[0-9a-f]{8}@qarr$`).MatchString(got) {
			t.Fatalf("UID = %q", got)
		}
	})
	t.Run("the same event keeps its UID and another changes it", func(t *testing.T) {
		t.Parallel()
		a := uidOf(build(t, fields("title", "A", "start", "2026-12-01T09:00")))
		if again := uidOf(build(t, fields("title", "A", "start", "2026-12-01T09:00"))); again != a {
			t.Fatalf("UID changed from %q to %q for the same event", a, again)
		}
		if other := uidOf(build(t, fields("title", "B", "start", "2026-12-01T09:00"))); other == a {
			t.Fatalf("UID %q is the same for another title", a)
		}
	})
	t.Run("the time stamp is the clock in UTC", func(t *testing.T) {
		t.Parallel()
		zone := time.FixedZone("CET", 3600)
		got, err := Encode("event", fields("title", "A", "start", "2026-12-01T09:00"), time.Date(2026, 11, 19, 11, 0, 5, 0, zone))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "\r\nDTSTAMP:20261119T100005Z\r\n") {
			t.Fatalf("no UTC stamp in %q", got)
		}
	})
	t.Run("the last day of the largest year keeps the page's text", func(t *testing.T) {
		t.Parallel()
		got := build(t, fields("title", "x", "allDay", "true", "start", "9999-12-30", "end", "9999-12-31"))
		if !strings.Contains(got, "\r\nDTEND;VALUE=DATE:+01000001\r\n") {
			t.Fatalf("no page text for the day after 9999-12-31 in %q", got)
		}
	})
	t.Run("a long title folds at 75 octets", func(t *testing.T) {
		t.Parallel()
		got := build(t, fields("title", strings.Repeat("x", 100), "start", "2026-12-01T10:00"))
		for _, line := range strings.Split(got, "\r\n") {
			if len(line) > 75 {
				t.Fatalf("a line of %d octets: %q", len(line), line)
			}
		}
	})
	t.Run("non ASCII text is carried", func(t *testing.T) {
		t.Parallel()
		got := build(t, fields("title", "Müller-Treffen 日本", "start", "2026-12-01T10:00"))
		if !strings.Contains(got, "SUMMARY:Müller-Treffen 日本\r\n") {
			t.Fatalf("no title in %q", got)
		}
	})
	t.Run("a refused form gives errors, not a text", func(t *testing.T) {
		t.Parallel()
		var errs Errors
		if _, err := Encode("event", nil, now); !errors.As(err, &errs) {
			t.Fatalf("error = %v", err)
		}
	})
}
