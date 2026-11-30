// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/qarr/internal/api"
)

// newKey returns a random key. No key is ever written into a test as a
// literal: a fixture in clear text is what the rule against it is about.
func newKey(t *testing.T) string {
	t.Helper()
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		t.Fatalf("random key: %v", err)
	}
	return hex.EncodeToString(raw)
}

func TestDigest(t *testing.T) {
	t.Parallel()

	key := newKey(t)
	got := api.Digest(key)
	if len(got) != 64 || got != strings.ToLower(got) {
		t.Fatalf("digest has %d characters, want 64 lower case hex digits", len(got))
	}
	if got == key {
		t.Fatal("the digest is the key")
	}
	if got != api.Digest(key) {
		t.Fatal("the digest of one key changes between calls")
	}
	if got == api.Digest(newKey(t)) {
		t.Fatal("two keys share a digest")
	}
}

func TestNewKeys(t *testing.T) {
	t.Parallel()

	good := api.Digest(newKey(t))
	other := api.Digest(newKey(t))
	tests := []struct {
		name    string
		input   []string
		wantLen int
		wantErr error
	}{
		{name: "none", input: nil, wantLen: 0},
		{name: "one", input: []string{good}, wantLen: 1},
		{name: "two", input: []string{good, other}, wantLen: 2},
		{name: "upper case digits are the same digest", input: []string{strings.ToUpper(good)}, wantLen: 1},
		{name: "empty entry", input: []string{""}, wantErr: api.ErrDigest},
		{name: "too short", input: []string{good[:63]}, wantErr: api.ErrDigest},
		{name: "too long", input: []string{good + "0"}, wantErr: api.ErrDigest},
		{name: "not hex", input: []string{strings.Repeat("zz", 32)}, wantErr: api.ErrDigest},
		{name: "a bad entry after a good one", input: []string{good, "x"}, wantErr: api.ErrDigest},
		{name: "listed twice", input: []string{good, good}, wantErr: api.ErrDuplicate},
		{name: "listed twice in two spellings", input: []string{good, strings.ToUpper(good)}, wantErr: api.ErrDuplicate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			keys, err := api.NewKeys(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				for _, in := range tt.input {
					// A one letter entry is a substring of any message.
					if len(in) > 8 && strings.Contains(err.Error(), in) {
						t.Fatalf("the error repeats an entry: %v", err)
					}
				}
				return
			}
			if keys.Len() != tt.wantLen {
				t.Fatalf("Len = %d, want %d", keys.Len(), tt.wantLen)
			}
		})
	}
}

func TestKeys_Lookup(t *testing.T) {
	t.Parallel()

	first, second := newKey(t), newKey(t)
	keys, err := api.NewKeys([]string{api.Digest(first), api.Digest(second)})
	if err != nil {
		t.Fatalf("NewKeys: %v", err)
	}
	var empty api.Keys

	tests := []struct {
		name   string
		keys   *api.Keys
		key    string
		wantOK bool
	}{
		{name: "first key", keys: keys, key: first, wantOK: true},
		{name: "second key", keys: keys, key: second, wantOK: true},
		{name: "unknown key", keys: keys, key: newKey(t)},
		{name: "empty key", keys: keys, key: ""},
		{name: "a prefix of a key", keys: keys, key: first[:len(first)-1]},
		{name: "a key with a suffix", keys: keys, key: first + "0"},
		{name: "a key in other case", keys: keys, key: strings.ToUpper(first)},
		{name: "the digest of a key is not the key", keys: keys, key: api.Digest(first)},
		{name: "nil set", keys: nil, key: first},
		{name: "zero set", keys: &empty, key: first},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			id, ok := tt.keys.Lookup(tt.key)
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if !ok && id != "" {
				t.Fatalf("a refused key got the id %q", id)
			}
			if ok && (id == "" || strings.Contains(tt.key, id) || strings.Contains(id, tt.key)) {
				t.Fatalf("id %q is empty or part of the key", id)
			}
		})
	}

	idFirst, _ := keys.Lookup(first)
	idSecond, _ := keys.Lookup(second)
	if idFirst == idSecond {
		t.Fatal("two keys got one id")
	}
	if again, _ := keys.Lookup(first); again != idFirst {
		t.Fatal("the id of a key changes between lookups")
	}
}
