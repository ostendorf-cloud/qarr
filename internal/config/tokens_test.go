// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/qarr/internal/config"
)

const (
	tokenA = "qarr_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	tokenB = "qarr_bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func hashOf(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func TestParseTokens(t *testing.T) {
	t.Parallel()

	file := "# the agents\n\n" +
		"agent write 2027-06-30T00:00:00Z " + hashOf(tokenA) + "\n" +
		"  reader.1_x-y\tread\t2027-01-01T12:00:00+02:00   " + hashOf(tokenB) + "  \r\n"
	got, err := config.ParseTokens(file)
	if err != nil {
		t.Fatalf("ParseTokens: %v", err)
	}
	if got.Len() != 2 {
		t.Fatalf("Len = %d, want 2", got.Len())
	}
	list := got.List()
	if list[0].Name != "agent" || list[0].Scope != config.ScopeWrite ||
		!list[0].Expires.Equal(time.Date(2027, 6, 30, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("first token = %+v", list[0])
	}
	if want := sha256.Sum256([]byte(tokenA)); list[0].Digest != config.Digest(want) {
		t.Fatal("the digest of the first token is not the SHA-256 of the token")
	}
	if list[1].Name != "reader.1_x-y" || list[1].Scope != config.ScopeRead ||
		!list[1].Expires.Equal(time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("second token = %+v", list[1])
	}
	list[0].Name = "changed"
	if got.List()[0].Name != "agent" {
		t.Fatal("List hands out the inside of the list")
	}
}

func TestParseTokens_errors(t *testing.T) {
	t.Parallel()

	good := hashOf(tokenA)
	tests := []struct {
		name string
		text string
		want string
	}{
		{"nothing", "", "the list of tokens is empty"},
		{"only comments", "# a\n\n   \n", "the list of tokens is empty"},
		{"three fields", "agent write 2027-06-30T00:00:00Z\n", "line 1: want four fields"},
		{"five fields", "agent write 2027-06-30T00:00:00Z " + good + " extra\n", "line 1: want four fields"},
		{"empty name is a missing field", "write 2027-06-30T00:00:00Z " + good + "\n", "line 1: want four fields"},
		{"name too long", strings.Repeat("a", 65) + " write 2027-06-30T00:00:00Z " + good, "line 1: the name must be"},
		{"name with a bad character", "ag:ent write 2027-06-30T00:00:00Z " + good, "line 1: the name must be"},
		{"name not ASCII", "ägent write 2027-06-30T00:00:00Z " + good, "line 1: the name must be"},
		{"unknown scope", "agent admin 2027-06-30T00:00:00Z " + good, "line 1: the scope must be read or write"},
		{"scope in capitals", "agent WRITE 2027-06-30T00:00:00Z " + good, "line 1: the scope must be read or write"},
		{"expiry is a date", "agent write 2027-06-30 " + good, "line 1: the expiry must be an RFC 3339 time"},
		{"expiry has no zone", "agent write 2027-06-30T00:00:00 " + good, "line 1: the expiry must be an RFC 3339 time"},
		{"hash too short", "agent write 2027-06-30T00:00:00Z " + good[:62], "line 1: the hash must be the 64 hex digits"},
		{"hash too long", "agent write 2027-06-30T00:00:00Z " + good + "00", "line 1: the hash must be the 64 hex digits"},
		{"hash not hex", "agent write 2027-06-30T00:00:00Z " + strings.Repeat("g", 64), "line 1: the hash must be the 64 hex digits"},
		{"token pasted unhashed", "agent write 2027-06-30T00:00:00Z " + tokenA, "line 1: the hash must be the 64 hex digits"},
		{
			"name twice",
			"agent write 2027-06-30T00:00:00Z " + good + "\n# c\nagent read 2027-06-30T00:00:00Z " + hashOf(tokenB),
			"line 3: the name is listed twice",
		},
		{
			"hash twice",
			"agent write 2027-06-30T00:00:00Z " + good + "\nother read 2027-06-30T00:00:00Z " + good,
			"line 2: the hash is listed twice",
		},
		{
			"hash twice in another case",
			"agent write 2027-06-30T00:00:00Z " + good + "\nother read 2027-06-30T00:00:00Z " + strings.ToUpper(good),
			"line 2: the hash is listed twice",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := config.ParseTokens(tt.text)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want one with %q", err, tt.want)
			}
			// No value of the line is repeated: not the token, not a part of the hash, not the
			// expiry and not the name.
			for _, secret := range []string{tokenA, "aaaaaaaa", good[:16], "2027-06-30 ", "agent", "ägent", "ag:ent", "admin", "WRITE"} {
				if strings.Contains(err.Error(), secret) {
					t.Fatalf("the error repeats %q: %v", secret, err)
				}
			}
		})
	}
	if _, err := config.ParseTokens(""); !errors.Is(err, config.ErrNoTokens) {
		t.Fatalf("an empty file gave %v, want ErrNoTokens", err)
	}
}

func TestScope_Covers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		held, need config.Scope
		want       bool
	}{
		{config.ScopeRead, config.ScopeRead, true},
		{config.ScopeRead, config.ScopeWrite, false},
		{config.ScopeWrite, config.ScopeRead, true},
		{config.ScopeWrite, config.ScopeWrite, true},
		{"", config.ScopeRead, false},
	}
	for _, tt := range tests {
		if got := tt.held.Covers(tt.need); got != tt.want {
			t.Errorf("%q covers %q = %v, want %v", tt.held, tt.need, got, tt.want)
		}
	}
}

// Tokens print as [redacted] in every form a log line or an error can take them.
func TestTokens_neverPrints(t *testing.T) {
	t.Parallel()

	tokens, err := config.ParseTokens("agent write 2027-06-30T00:00:00Z " + hashOf(tokenA))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("loaded", "tokens", tokens, "config", config.Config{MCPTokens: tokens})
	text, _ := tokens.MarshalText()
	forms := []string{
		tokens.String(), tokens.GoString(), string(text), buf.String(),
		fmt.Sprintf("%v %+v %#v %s", tokens, tokens, tokens, tokens),
		fmt.Sprintf("%+v", config.Config{MCPTokens: tokens}),
	}
	for _, form := range forms {
		if strings.Contains(form, hashOf(tokenA)[:8]) || strings.Contains(form, "agent") {
			t.Fatalf("a form of Tokens holds a digest or a name: %s", form)
		}
	}
	if tokens.String() != "[redacted]" {
		t.Fatalf("String = %q", tokens.String())
	}
}

func TestParseOrigins(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		list    string
		want    []string
		wantErr string
	}{
		{"none", "", nil, ""},
		{"blanks", " , ,", nil, ""},
		{"one", "https://qarr.de", []string{"https://qarr.de"}, ""},
		{
			"several with a port, a case and spaces",
			" https://Qarr.de , http://localhost:3000,,https://[::1]:8443 ",
			[]string{"https://qarr.de", "http://localhost:3000", "https://[::1]:8443"},
			"",
		},
		{"null", "null", nil, "entry 1"},
		{"a path", "https://qarr.de/app", nil, "entry 1"},
		{"a slash", "https://qarr.de/", nil, "entry 1"},
		{"a query", "https://qarr.de?x=1", nil, "entry 1"},
		{"a fragment", "https://qarr.de#x", nil, "entry 1"},
		{"a user", "https://user@qarr.de", nil, "entry 1"},
		{"a wildcard", "https://*.qarr.de", nil, "entry 1"},
		{"a lone wildcard", "*", nil, "entry 1"},
		{"no scheme", "qarr.de", nil, "entry 1"},
		{"another scheme", "ftp://qarr.de", nil, "entry 1"},
		{"no host", "https://", nil, "entry 1"},
		{"the second entry is bad", "https://qarr.de,null", nil, "entry 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := config.ParseOrigins(tt.list)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want one with %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseOrigins: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("origins mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLoad_mcp(t *testing.T) {
	t.Parallel()

	line := "agent write 2027-06-30T00:00:00Z " + hashOf(tokenA) + "\n"
	tests := []struct {
		name        string
		env         map[string]string
		files       map[string]string
		wantTokens  int
		wantEmpty   bool
		wantOrigins []string
		wantErr     string
	}{
		{name: "nothing set"},
		{
			name: "a file with a token", env: map[string]string{"QARR_MCP_TOKENS_FILE": "/t"},
			files: map[string]string{"/t": line}, wantTokens: 1,
		},
		{
			name: "a file with no token closes the endpoint", env: map[string]string{"QARR_MCP_TOKENS_FILE": "/t"},
			files: map[string]string{"/t": "# none\n\n"}, wantEmpty: true,
		},
		{
			name: "a file that is missing", env: map[string]string{"QARR_MCP_TOKENS_FILE": "/nope"},
			wantErr: "QARR_MCP_TOKENS_FILE: cannot read the file",
		},
		{
			name: "a bad line names the line and not the value", env: map[string]string{"QARR_MCP_TOKENS_FILE": "/t"},
			files: map[string]string{"/t": "# c\nagent write soon " + tokenA + "\n"}, wantErr: "QARR_MCP_TOKENS_FILE: line 2: the expiry",
		},
		{
			name: "origins", env: map[string]string{"QARR_MCP_ORIGINS": "https://a.example, http://b.example:81"},
			wantOrigins: []string{"https://a.example", "http://b.example:81"},
		},
		{name: "a bad origin", env: map[string]string{"QARR_MCP_ORIGINS": "*"}, wantErr: "QARR_MCP_ORIGINS: entry 1"},
		{
			name:  "tokens at the level info",
			env:   map[string]string{"QARR_MCP_TOKENS_FILE": "/t", "QARR_LOG_LEVEL": "info"},
			files: map[string]string{"/t": line}, wantTokens: 1,
		},
		{
			name:  "tokens at the level debug",
			env:   map[string]string{"QARR_MCP_TOKENS_FILE": "/t", "QARR_LOG_LEVEL": "debug"},
			files: map[string]string{"/t": line}, wantTokens: 1,
		},
		{
			name:  "tokens at the level warn",
			env:   map[string]string{"QARR_MCP_TOKENS_FILE": "/t", "QARR_LOG_LEVEL": "warn"},
			files: map[string]string{"/t": line}, wantErr: "QARR_LOG_LEVEL must be info or lower",
		},
		{
			name:  "tokens at the level error",
			env:   map[string]string{"QARR_MCP_TOKENS_FILE": "/t", "QARR_LOG_LEVEL": "error"},
			files: map[string]string{"/t": line}, wantErr: "QARR_LOG_LEVEL must be info or lower",
		},
		{
			name:  "no token at the level warn",
			env:   map[string]string{"QARR_MCP_TOKENS_FILE": "/t", "QARR_LOG_LEVEL": "warn"},
			files: map[string]string{"/t": "\n"}, wantEmpty: true,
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
				if strings.Contains(err.Error(), tokenA) {
					t.Fatalf("the error repeats a token: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if got.MCPTokens.Len() != tt.wantTokens || got.MCPTokensFileEmpty != tt.wantEmpty {
				t.Fatalf("tokens = %d, empty = %v; want %d, %v", got.MCPTokens.Len(), got.MCPTokensFileEmpty, tt.wantTokens, tt.wantEmpty)
			}
			if diff := cmp.Diff(tt.wantOrigins, got.MCPOrigins); diff != "" {
				t.Fatalf("origins mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
