// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/qarr/internal/config"
)

// randomKey returns a key made at run time: no key is a literal in a test.
func randomKey(t *testing.T) string {
	t.Helper()
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		t.Fatalf("random key: %v", err)
	}
	return hex.EncodeToString(raw)
}

func TestLoad_APIKeys(t *testing.T) {
	t.Parallel()

	one, two := randomKey(t), randomKey(t)
	short := strings.Repeat("s", 12)

	tests := []struct {
		name    string
		env     func(t *testing.T) map[string]string
		wantLen int
		wantErr string
	}{
		{name: "none set keeps the API closed", env: func(*testing.T) map[string]string { return nil }, wantLen: 0},
		{name: "one key in the variable", env: func(*testing.T) map[string]string { return map[string]string{"API_KEYS": one} }, wantLen: 1},
		{name: "two keys in the variable", env: func(*testing.T) map[string]string { return map[string]string{"API_KEYS": one + "," + two} }, wantLen: 2},
		{name: "two keys in the file", env: func(t *testing.T) map[string]string {
			return map[string]string{"API_KEYS_FILE": writeSecret(t, one+"\n"+two+"\n")}
		}, wantLen: 2},
		{name: "the variable and the file", env: func(t *testing.T) map[string]string {
			return map[string]string{"API_KEYS": one, "API_KEYS_FILE": writeSecret(t, two)}
		}, wantErr: "API_KEYS"},
		{name: "a short key", env: func(*testing.T) map[string]string { return map[string]string{"API_KEYS": one + "," + short} }, wantErr: "API_KEYS"},
		{name: "a duplicate", env: func(*testing.T) map[string]string { return map[string]string{"API_KEYS": one + "\n" + one} }, wantErr: "API_KEYS"},
		{name: "an empty file", env: func(t *testing.T) map[string]string {
			return map[string]string{"API_KEYS_FILE": writeSecret(t, "\n")}
		}, wantErr: "API_KEYS"},
		{name: "a file that is not there", env: func(t *testing.T) map[string]string {
			return map[string]string{"API_KEYS_FILE": t.TempDir() + "/missing"}
		}, wantErr: "API_KEYS"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			values := tt.env(t)
			cfg, err := config.Load(env(values))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Load() error = %v, want one naming %s", err, tt.wantErr)
				}
				// The error names the setting and never a key or a path.
				for _, secret := range []string{one, two, short, values["API_KEYS_FILE"]} {
					if secret != "" && strings.Contains(err.Error(), secret) {
						t.Fatalf("the error repeats a key or a path: %v", err)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if got := cfg.APIKeys.Len(); got != tt.wantLen {
				t.Fatalf("APIKeys.Len() = %d, want %d", got, tt.wantLen)
			}
			if tt.wantLen > 0 {
				if _, ok := cfg.APIKeys.Lookup(one); !ok {
					t.Fatal("the first key is not in the set")
				}
			}
		})
	}
}
