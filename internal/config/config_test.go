// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/qarr/internal/config"
)

const (
	keyA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	keyB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func env(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func files(content map[string]string) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		text, ok := content[path]
		if !ok {
			return nil, fmt.Errorf("open %s: %w", path, os.ErrNotExist)
		}
		return []byte(text), nil
	}
}

func TestLoad(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		env      map[string]string
		files    map[string]string
		wantKeys int
		want     config.Config
		wantErr  string
	}{
		{
			name: "defaults",
			want: config.Config{ListenAddr: ":8080", MetricsAddr: ":9090", LogLevel: slog.LevelInfo},
		},
		{
			name: "own addresses and level",
			env: map[string]string{
				"QARR_LISTEN_ADDR": "127.0.0.1:1", "QARR_METRICS_ADDR": "127.0.0.1:2", "QARR_LOG_LEVEL": "debug",
			},
			want: config.Config{ListenAddr: "127.0.0.1:1", MetricsAddr: "127.0.0.1:2", LogLevel: slog.LevelDebug},
		},
		{
			name:    "bad level",
			env:     map[string]string{"QARR_LOG_LEVEL": "loud"},
			wantErr: "QARR_LOG_LEVEL",
		},
		{
			name:    "same address twice",
			env:     map[string]string{"QARR_LISTEN_ADDR": ":1", "QARR_METRICS_ADDR": ":1"},
			wantErr: "QARR_LISTEN_ADDR and QARR_METRICS_ADDR must differ",
		},
		{
			name:     "keys in the environment",
			env:      map[string]string{"QARR_API_KEYS": keyA + "," + keyB},
			wantKeys: 2,
		},
		{
			name:     "keys in a file, one per line",
			env:      map[string]string{"QARR_API_KEYS_FILE": "/keys"},
			files:    map[string]string{"/keys": keyA + "\n\n" + keyB + "\n"},
			wantKeys: 2,
		},
		{
			name:    "both settings",
			env:     map[string]string{"QARR_API_KEYS": keyA, "QARR_API_KEYS_FILE": "/keys"},
			files:   map[string]string{"/keys": keyB},
			wantErr: "not both",
		},
		{
			name:    "a file that is missing",
			env:     map[string]string{"QARR_API_KEYS_FILE": "/nope"},
			wantErr: "QARR_API_KEYS_FILE: cannot read the file",
		},
		{
			name:  "a file without a key closes the API",
			env:   map[string]string{"QARR_API_KEYS_FILE": "/keys"},
			files: map[string]string{"/keys": "\n \n"},
			want:  config.Config{ListenAddr: ":8080", MetricsAddr: ":9090", LogLevel: slog.LevelInfo, KeysFileEmpty: true},
		},
		{
			name:    "an environment list without a key is not a list",
			env:     map[string]string{"QARR_API_KEYS": " , ,\n"},
			wantErr: "QARR_API_KEYS: the list of keys is empty",
		},
		{
			name:    "a short key names its position",
			env:     map[string]string{"QARR_API_KEYS": keyA + ",short-key-short-key"},
			wantErr: "QARR_API_KEYS: entry 2: a key has fewer than 32 characters",
		},
		{
			name:    "a duplicate",
			env:     map[string]string{"QARR_API_KEYS": keyA + "," + keyB + "," + keyA},
			wantErr: "entry 3: a key is listed twice",
		},
		{
			name: "trusted proxies",
			env:  map[string]string{"QARR_TRUSTED_PROXIES": "10.0.0.0/8, 192.168.1.7 ,fd00::/8"},
			want: config.Config{
				ListenAddr: ":8080", MetricsAddr: ":9090", LogLevel: slog.LevelInfo,
				TrustedProxies: []netip.Prefix{
					netip.MustParsePrefix("10.0.0.0/8"),
					netip.MustParsePrefix("192.168.1.7/32"),
					netip.MustParsePrefix("fd00::/8"),
				},
			},
		},
		{
			name:    "a proxy that is no address",
			env:     map[string]string{"QARR_TRUSTED_PROXIES": "10.0.0.0/8,proxy"},
			wantErr: "QARR_TRUSTED_PROXIES: entry 2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := config.Load(env(tt.env), files(tt.files))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want one with %q", err, tt.wantErr)
				}
				for _, key := range []string{keyA, keyB} {
					if strings.Contains(err.Error(), key) {
						t.Fatalf("the error repeats a key: %v", err)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if got.Keys.Len() != tt.wantKeys {
				t.Fatalf("keys = %d, want %d", got.Keys.Len(), tt.wantKeys)
			}
			got.Keys = config.Keys{}
			got.MCPTokens = config.Tokens{}
			if tt.want.ListenAddr == "" {
				tt.want = config.Config{ListenAddr: ":8080", MetricsAddr: ":9090", LogLevel: slog.LevelInfo}
			}
			if diff := cmp.Diff(tt.want, got, cmp.AllowUnexported(config.Keys{}, config.Tokens{}), cmp.Comparer(func(a, b netip.Prefix) bool { return a == b })); diff != "" {
				t.Fatalf("config mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseKeys_errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		list string
		want error
	}{
		{"empty", "", config.ErrNoKeys},
		{"short", "abc", config.ErrKeyShort},
		{"a space inside", strings.Repeat("a", 20) + " " + strings.Repeat("b", 20), config.ErrKeyCharacters},
		{"not ASCII", strings.Repeat("ä", 40), config.ErrKeyCharacters},
		{"twice", keyA + "\n" + keyA, config.ErrKeyDuplicate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := config.ParseKeys(tt.list)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

// A secret never prints its content, in any form a log line or an error can take it.
func TestKeys_neverPrints(t *testing.T) {
	t.Parallel()

	keys, err := config.ParseKeys(keyA)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	logger.Info("loaded", "keys", keys, "config", config.Config{Keys: keys})
	text, _ := keys.MarshalText()
	forms := []string{
		keys.String(), keys.GoString(), string(text), buf.String(),
		fmt.Sprint(keys), fmt.Sprintf("%v %+v %#v %s", keys, keys, keys, keys),
		fmt.Sprintf("%+v", config.Config{Keys: keys}),
	}
	digest := keys.Digests()[0]
	for _, form := range forms {
		if strings.Contains(form, keyA) || strings.Contains(form, fmt.Sprintf("%x", digest[:4])) {
			t.Fatalf("a form of Keys holds the key or its digest: %s", form)
		}
	}
	if keys.String() != "[redacted]" {
		t.Fatalf("String = %q", keys.String())
	}
}
