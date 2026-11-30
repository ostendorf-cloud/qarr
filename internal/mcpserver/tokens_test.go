// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/govue/mcpauth"
)

// randomHex is n random bytes as hex. Tests never write a secret as a literal.
func randomHex(t *testing.T, n int) string {
	t.Helper()
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

func sum(secret string) string {
	h := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(h[:])
}

func TestParseTokens(t *testing.T) {
	t.Parallel()

	a, b := randomHex(t, 32), randomHex(t, 32)
	line := func(name, scope, expires, hash string) string {
		return strings.Join([]string{name, scope, expires, hash}, " ")
	}
	const later = "2027-06-30T00:00:00Z"

	tests := []struct {
		name    string
		data    string
		want    int
		wantErr string
	}{
		{name: "empty file", data: "", want: 0},
		{name: "comments and blank lines", data: "# tokens\n\n   \n# more\n", want: 0},
		{name: "two tokens", data: line("agent.one", "read", later, a) + "\n" + line("agent_two-2", "write", later, b) + "\n", want: 2},
		{name: "windows line ends", data: line("agent", "read", later, a) + "\r\n", want: 1},
		{name: "offset expiry", data: line("agent", "write", "2027-06-30T02:00:00+02:00", a), want: 1},
		{name: "three fields", data: "agent read " + later, wantErr: "line 1: want four fields"},
		{name: "five fields", data: line("agent", "read", later, a) + " extra", wantErr: "want four fields"},
		{name: "name with a space is a fifth field", data: "a b read " + later + " " + a, wantErr: "want four fields"},
		{name: "name with a slash", data: line("a/b", "read", later, a), wantErr: "the name must be"},
		{name: "name too long", data: line(strings.Repeat("a", maxNameLength+1), "read", later, a), wantErr: "the name must be"},
		{name: "unknown scope", data: line("agent", "admin", later, a), wantErr: "the scope must be read or write"},
		{name: "upper case scope", data: line("agent", "READ", later, a), wantErr: "the scope must be read or write"},
		{name: "date only expiry", data: line("agent", "read", "2027-06-30", a), wantErr: "the expiry must be an RFC 3339 time"},
		{name: "short hash", data: line("agent", "read", later, a[:63]), wantErr: "the hash must be the 64 hex digits"},
		{name: "not hex", data: line("agent", "read", later, strings.Repeat("z", 64)), wantErr: "the hash must be the 64 hex digits"},
		{name: "name twice", data: line("agent", "read", later, a) + "\n" + line("agent", "write", later, b), wantErr: "line 2: the name is listed twice"},
		{name: "hash twice", data: line("one", "read", later, a) + "\n" + line("two", "write", later, a), wantErr: "line 2: the hash is listed twice"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseTokens(tt.data)
			if tt.wantErr != "" {
				if !errors.Is(err, ErrTokens) {
					t.Fatalf("error = %v, want ErrTokens", err)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %q, want it to contain %q", err, tt.wantErr)
				}
				// A file with a pasted secret must not leak it through the error.
				for _, v := range []string{a, b} {
					if strings.Contains(err.Error(), v) {
						t.Fatalf("the error holds a hash from the file: %q", err)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("error = %v, want none", err)
			}
			if got.Len() != tt.want {
				t.Fatalf("Len = %d, want %d", got.Len(), tt.want)
			}
		})
	}
}

// TestParseTokens_secretIsNotEchoed pastes an unhashed secret where the hash
// belongs and checks that no error quotes it.
func TestParseTokens_secretIsNotEchoed(t *testing.T) {
	t.Parallel()

	secret := TokenPrefix + randomHex(t, 32)
	for _, data := range []string{
		"agent read 2027-06-30T00:00:00Z " + secret,
		"agent read " + secret + " " + sum(secret),
		"agent " + secret + " 2027-06-30T00:00:00Z " + sum(secret),
		secret + " read 2027-06-30T00:00:00Z " + sum(secret),
	} {
		_, err := ParseTokens(data)
		if err == nil {
			t.Fatalf("%q was accepted", "line with a pasted secret")
		}
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("the error quotes the secret: %q", err)
		}
	}
}

func TestTokens_FindByHash(t *testing.T) {
	t.Parallel()

	one, two := TokenPrefix+randomHex(t, 32), TokenPrefix+randomHex(t, 32)
	set, err := ParseTokens(
		"first read 2027-06-30T00:00:00Z " + sum(one) + "\n" +
			"second write 2027-07-01T00:00:00Z " + sum(two) + "\n")
	if err != nil {
		t.Fatal(err)
	}

	hashOf := func(s string) []byte { h := sha256.Sum256([]byte(s)); return h[:] }
	tests := []struct {
		name    string
		set     *Tokens
		hash    []byte
		wantID  string
		want    mcpauth.Scope
		wantErr error
	}{
		{name: "first", set: set, hash: hashOf(one), wantID: "first", want: ScopeRead},
		{name: "second", set: set, hash: hashOf(two), wantID: "second", want: ScopeWrite},
		{name: "unknown", set: set, hash: hashOf(TokenPrefix + randomHex(t, 32)), wantErr: mcpauth.ErrNotFound},
		{name: "wrong length", set: set, hash: hashOf(one)[:16], wantErr: mcpauth.ErrNotFound},
		{name: "no hash", set: set, wantErr: mcpauth.ErrNotFound},
		{name: "empty set", set: &Tokens{}, hash: hashOf(one), wantErr: mcpauth.ErrNotFound},
		{name: "nil set", set: nil, hash: hashOf(one), wantErr: mcpauth.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.set.FindByHash(context.Background(), tt.hash)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if got.ID != tt.wantID || got.Owner != tt.wantID || got.Scope != tt.want {
				t.Fatalf("token = %+v, want id and owner %q, scope %q", got, tt.wantID, tt.want)
			}
		})
	}
}

func TestTokens_expiry(t *testing.T) {
	t.Parallel()

	secret := TokenPrefix + randomHex(t, 32)
	set, err := ParseTokens("agent read 2027-06-30T00:00:00Z " + sum(secret))
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256([]byte(secret))
	token, err := set.FindByHash(context.Background(), h[:])
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		now  time.Time
		want bool
	}{
		{name: "before", now: time.Date(2027, 6, 29, 23, 59, 59, 0, time.UTC), want: true},
		{name: "at the expiry", now: time.Date(2027, 6, 30, 0, 0, 0, 0, time.UTC), want: false},
		{name: "after", now: time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC), want: false},
	} {
		if got := token.Usable(tt.now); got != tt.want {
			t.Errorf("%s: Usable = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestTokens_readOnly(t *testing.T) {
	t.Parallel()

	set := &Tokens{}
	if _, err := set.Create(context.Background(), mcpauth.Token{ID: "x", Owner: "x"}, nil); !errors.Is(err, ErrReadOnly) {
		t.Errorf("Create error = %v, want ErrReadOnly", err)
	}
	if err := set.Revoke(context.Background(), "x", time.Now()); !errors.Is(err, ErrReadOnly) {
		t.Errorf("Revoke error = %v, want ErrReadOnly", err)
	}
}

func TestCovers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		held, need mcpauth.Scope
		want       bool
	}{
		{ScopeRead, ScopeRead, true},
		{ScopeRead, ScopeWrite, false},
		{ScopeWrite, ScopeRead, true},
		{ScopeWrite, ScopeWrite, true},
		{"", ScopeRead, false},
		{"admin", ScopeRead, false},
	}
	for _, tt := range tests {
		if got := covers(tt.held, tt.need); got != tt.want {
			t.Errorf("covers(%q, %q) = %v, want %v", tt.held, tt.need, got, tt.want)
		}
	}
}
