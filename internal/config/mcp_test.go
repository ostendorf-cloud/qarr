// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/qarr/internal/config"
)

func TestLoad_MCP(t *testing.T) {
	t.Parallel()

	secret := "qarr_" + randomKey(t)
	digest := sha256.Sum256([]byte(secret))
	hash := hex.EncodeToString(digest[:])
	line := "agent write 2027-06-30T00:00:00Z " + hash

	tests := []struct {
		name        string
		env         func(t *testing.T) map[string]string
		wantTokens  int
		wantOrigins []string
		wantErr     string
	}{
		{name: "none set keeps the endpoint closed", env: func(*testing.T) map[string]string { return nil }},
		{name: "one token in the file", env: func(t *testing.T) map[string]string {
			return map[string]string{"MCP_TOKENS_FILE": writeSecret(t, "# tokens\n"+line+"\n")}
		}, wantTokens: 1},
		{name: "origins", env: func(*testing.T) map[string]string {
			return map[string]string{"MCP_ORIGINS": "https://a.example, https://b.example,"}
		}, wantOrigins: []string{"https://a.example", "https://b.example"}},
		{name: "a malformed line", env: func(t *testing.T) map[string]string {
			return map[string]string{"MCP_TOKENS_FILE": writeSecret(t, "agent write soon "+hash+"\n")}
		}, wantErr: "MCP_TOKENS_FILE: mcp tokens: line 1"},
		{name: "a secret pasted unhashed", env: func(t *testing.T) map[string]string {
			return map[string]string{"MCP_TOKENS_FILE": writeSecret(t, "agent write 2027-06-30T00:00:00Z "+secret+"\n")}
		}, wantErr: "MCP_TOKENS_FILE"},
		{name: "an empty file", env: func(t *testing.T) map[string]string {
			return map[string]string{"MCP_TOKENS_FILE": writeSecret(t, "\n")}
		}, wantErr: "MCP_TOKENS_FILE"},
		{name: "a file that is not there", env: func(t *testing.T) map[string]string {
			return map[string]string{"MCP_TOKENS_FILE": t.TempDir() + "/missing"}
		}, wantErr: "MCP_TOKENS_FILE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			values := tt.env(t)
			cfg, err := config.Load(env(values))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Load() error = %v, want one containing %q", err, tt.wantErr)
				}
				for _, leaked := range []string{secret, hash, values["MCP_TOKENS_FILE"]} {
					if leaked != "" && strings.Contains(err.Error(), leaked) {
						t.Fatalf("the error repeats a secret, a hash or a path: %v", err)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if got := cfg.MCPTokens.Len(); got != tt.wantTokens {
				t.Fatalf("MCPTokens.Len() = %d, want %d", got, tt.wantTokens)
			}
			if !slices.Equal(cfg.MCPOrigins, tt.wantOrigins) {
				t.Fatalf("MCPOrigins = %v, want %v", cfg.MCPOrigins, tt.wantOrigins)
			}
		})
	}
}
