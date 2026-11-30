// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guided

// Field is one entry of a guided form, by the key the page's own form uses.
// It mirrors a FieldSpec of web/src/qr/guided/index.ts.
type Field struct {
	Key string `json:"key"`
	// Required is set for a field that every text needs. A field that is only
	// sometimes needed carries its rule in Note instead.
	Required bool `json:"required,omitempty"`
	// Options are the values a field accepts, when it accepts a fixed set.
	Options []string `json:"options,omitempty"`
	// Note says what a key alone does not: a default or a condition.
	Note string `json:"note,omitempty"`
}

// KindInfo is a guided kind and its fields.
type KindInfo struct {
	Kind   Kind    `json:"kind"`
	Fields []Field `json:"fields"`
}

// Kinds lists every guided kind with its fields, in the order of the page. A
// caller that wants to describe the kinds uses it instead of keeping its own
// list. TestKinds holds it to the encoders and to the page's vectors.
func Kinds() []KindInfo {
	return []KindInfo{
		{Kind: WiFi, Fields: []Field{
			{Key: "ssid", Required: true},
			{Key: "security", Options: []string{"WPA", "WEP", "nopass"}, Note: "defaults to WPA"},
			{Key: "password", Note: "required unless security is nopass"},
			{Key: "hidden", Options: []string{"true"}, Note: "any other value means not hidden"},
		}},
		{Kind: VCard, Fields: []Field{
			{Key: "given", Note: "given or family name is required"},
			{Key: "family", Note: "given or family name is required"},
			{Key: "org"},
			{Key: "title"},
			{Key: "phone"},
			{Key: "email"},
			{Key: "url"},
			{Key: "street"},
			{Key: "postal"},
			{Key: "city"},
			{Key: "country"},
			{Key: "note"},
		}},
		{Kind: Event, Fields: []Field{
			{Key: "title", Required: true},
			{Key: "allDay", Options: []string{"true"}, Note: "any other value means a timed event"},
			{Key: "start", Required: true, Note: "a local date and time, a date only with allDay"},
			{Key: "end"},
			{Key: "location"},
			{Key: "description"},
		}},
		{Kind: Tel, Fields: []Field{
			{Key: "number", Required: true},
		}},
		{Kind: SEPA, Fields: []Field{
			{Key: "name", Required: true},
			{Key: "iban", Required: true},
			{Key: "bic"},
			{Key: "amount", Note: "decimal, for example 12,50"},
			{Key: "remittance"},
		}},
	}
}
