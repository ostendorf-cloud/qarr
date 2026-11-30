// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guided

import "strings"

// A WiFi network, in the format phones read from a QR code. Source: the ZXing
// project's "Barcode Contents" page, section "Wi-Fi Network config":
//
//	WIFI:T:<WPA|WEP|nopass>;S:<ssid>;P:<password>;H:<true|false>;;
//
// The characters \ ; , : and " in a value are escaped with a backslash. An
// SSID is at most 32 octets, a WPA passphrase 8 to 63 characters (IEEE 802.11).
const (
	ssidMaxBytes = 32
	wpaMin       = 8
	wpaMax       = 63
)

var wifiEscaper = strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, `:`, `\:`, `"`, `\"`)

func encodeWiFi(fields map[string]string) (string, Errors) {
	ssid := fields["ssid"]
	password := fields["password"]
	security := fields["security"]
	switch security {
	case "WPA", "WEP", "nopass":
	default:
		security = "WPA"
	}
	errs := Errors{}

	switch {
	case ssid == "":
		errs["ssid"] = FieldError{Code: CodeRequired}
	case hasControl(ssid, false):
		errs["ssid"] = FieldError{Code: CodeControl}
	case len(ssid) > ssidMaxBytes:
		errs["ssid"] = FieldError{Code: CodeTooLongBytes, Max: ssidMaxBytes}
	}

	if security != "nopass" {
		switch {
		case password == "":
			errs["password"] = FieldError{Code: CodeRequired}
		case hasControl(password, false):
			errs["password"] = FieldError{Code: CodeControl}
		case security == "WPA" && len(password) < wpaMin:
			errs["password"] = FieldError{Code: CodeTooShort, Min: wpaMin}
		case security == "WPA" && len(password) > wpaMax:
			errs["password"] = FieldError{Code: CodeTooLongBytes, Max: wpaMax}
		}
	}
	if len(errs) > 0 {
		return "", errs
	}

	out := "WIFI:T:" + security + ";S:" + wifiEscaper.Replace(ssid) + ";"
	if security != "nopass" {
		out += "P:" + wifiEscaper.Replace(password) + ";"
	}
	if fields["hidden"] == "true" {
		out += "H:true;"
	}
	return out + ";", nil
}
