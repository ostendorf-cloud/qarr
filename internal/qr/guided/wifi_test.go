// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guided

import (
	"strings"
	"testing"
)

// The vectors are those of web/src/qr/guided/wifi.test.ts.
func TestEncode_wifi(t *testing.T) {
	t.Parallel()

	check(t, WiFi, []vector{
		{
			name:   "the plain form",
			fields: fields("ssid", "Home", "security", "WPA", "password", "secret123"),
			want:   "WIFI:T:WPA;S:Home;P:secret123;;",
		},
		{
			name:   "backslash, semicolon, comma, colon and quote are escaped in both values",
			fields: fields("ssid", "Caf;e", "security", "WPA", "password", `pa;ss"wo:rd,\`),
			want:   `WIFI:T:WPA;S:Caf\;e;P:pa\;ss\"wo\:rd\,\\;;`,
		},
		{
			name:   "a hidden network",
			fields: fields("ssid", "Home", "security", "WPA", "password", "secret123", "hidden", "true"),
			want:   "WIFI:T:WPA;S:Home;P:secret123;H:true;;",
		},
		{
			name:   "hidden is only true for the string true",
			fields: fields("ssid", "Home", "security", "WPA", "password", "secret123", "hidden", "yes"),
			want:   "WIFI:T:WPA;S:Home;P:secret123;;",
		},
		{
			name:   "an open network drops a typed password",
			fields: fields("ssid", "Guest", "security", "nopass", "password", "ignored"),
			want:   "WIFI:T:nopass;S:Guest;;",
		},
		{
			name:   "a WEP key of any length and a non ASCII name",
			fields: fields("ssid", "Büro", "security", "WEP", "password", "abc"),
			want:   "WIFI:T:WEP;S:Büro;P:abc;;",
		},
		{
			name:   "an unknown security reads as WPA",
			fields: fields("ssid", "Home", "security", "bogus", "password", "secret123"),
			want:   "WIFI:T:WPA;S:Home;P:secret123;;",
		},
		{
			name:   "no security reads as WPA",
			fields: fields("ssid", "Home", "password", "secret123"),
			want:   "WIFI:T:WPA;S:Home;P:secret123;;",
		},
		{
			name:    "a missing name and a missing password, each at its own field",
			fields:  fields("security", "WPA"),
			wantErr: Errors{"ssid": {Code: CodeRequired}, "password": {Code: CodeRequired}},
		},
		{
			name:    "no field at all reads as WPA",
			fields:  nil,
			wantErr: Errors{"ssid": {Code: CodeRequired}, "password": {Code: CodeRequired}},
		},
		{
			name:   "an open network needs no password",
			fields: fields("ssid", "Guest", "security", "nopass"),
			want:   "WIFI:T:nopass;S:Guest;;",
		},
		{
			name:    "a WPA passphrase of 7 bytes",
			fields:  fields("ssid", "a", "security", "WPA", "password", "1234567"),
			wantErr: Errors{"password": {Code: CodeTooShort, Min: 8}},
		},
		{
			name:    "a WPA passphrase of 64 bytes",
			fields:  fields("ssid", "a", "security", "WPA", "password", strings.Repeat("x", 64)),
			wantErr: Errors{"password": {Code: CodeTooLongBytes, Max: 63}},
		},
		{
			name:   "a WPA passphrase of 63 bytes",
			fields: fields("ssid", "a", "security", "WPA", "password", strings.Repeat("x", 63)),
			want:   "WIFI:T:WPA;S:a;P:" + strings.Repeat("x", 63) + ";;",
		},
		{
			name:   "a name of 32 bytes",
			fields: fields("ssid", strings.Repeat("a", 32), "security", "nopass"),
			want:   "WIFI:T:nopass;S:" + strings.Repeat("a", 32) + ";;",
		},
		{
			name:    "17 two byte letters are 34 bytes",
			fields:  fields("ssid", strings.Repeat("ü", 17), "security", "nopass"),
			wantErr: Errors{"ssid": {Code: CodeTooLongBytes, Max: 32}},
		},
		{
			name:    "a line break in a value would end the field early",
			fields:  fields("ssid", "a\nb", "security", "nopass"),
			wantErr: Errors{"ssid": {Code: CodeControl}},
		},
		{
			name:    "a control character in the password",
			fields:  fields("ssid", "a", "security", "WEP", "password", "ab\x7fc"),
			wantErr: Errors{"password": {Code: CodeControl}},
		},
		{
			name:    "both values refused at once",
			fields:  fields("ssid", "a\tb", "security", "WEP", "password", "a\nb"),
			wantErr: Errors{"ssid": {Code: CodeControl}, "password": {Code: CodeControl}},
		},
	})
}
