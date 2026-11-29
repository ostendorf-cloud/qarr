// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/qarr/internal/api"
)

func TestParseKeys(t *testing.T) {
	t.Parallel()

	one, two := newKey(t), newKey(t)
	justEnough := strings.Repeat("k", api.MinKeyLength)
	tooShort := strings.Repeat("k", api.MinKeyLength-1)

	tests := []struct {
		name    string
		input   string
		wantLen int
		wantErr error
	}{
		{name: "one key", input: one, wantLen: 1},
		{name: "two keys on lines", input: one + "\n" + two, wantLen: 2},
		{name: "two keys with a comma", input: one + "," + two, wantLen: 2},
		{name: "windows line breaks and a final one", input: one + "\r\n" + two + "\r\n", wantLen: 2},
		{name: "blanks and empty entries are dropped", input: "  " + one + " ,\n\n, " + two + "\n", wantLen: 2},
		{name: "exactly the minimum", input: justEnough, wantLen: 1},
		{name: "one under the minimum", input: tooShort, wantErr: api.ErrKeyShort},
		{name: "a short key among good ones", input: one + "\n" + tooShort, wantErr: api.ErrKeyShort},
		{name: "a space inside a key", input: one + " " + two, wantErr: api.ErrKeyCharacters},
		{name: "a non ASCII character", input: strings.Repeat("k", api.MinKeyLength) + "ä", wantErr: api.ErrKeyCharacters},
		{name: "a control character", input: one + "\t" + two, wantErr: api.ErrKeyCharacters},
		{name: "the same key twice", input: one + "\n" + one, wantErr: api.ErrDuplicate},
		{name: "the same key twice with blanks", input: one + ",  " + one, wantErr: api.ErrDuplicate},
		{name: "empty", input: "", wantErr: api.ErrNoKeys},
		{name: "only blanks", input: " \n , \r\n", wantErr: api.ErrNoKeys},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			keys, err := api.ParseKeys(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseKeys() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if keys != nil {
					t.Fatal("a refused list still returns a set")
				}
				// A refusal never repeats a key, not even a short one.
				for _, part := range strings.FieldsFunc(tt.input, func(r rune) bool { return r == ',' || r == '\n' || r == '\r' }) {
					if part = strings.TrimSpace(part); len(part) > 3 && strings.Contains(err.Error(), part) {
						t.Fatalf("the error repeats an entry of the list: %v", err)
					}
				}
				return
			}
			if keys.Len() != tt.wantLen {
				t.Fatalf("Len() = %d, want %d", keys.Len(), tt.wantLen)
			}
		})
	}
}

func TestParseKeys_matchesTheKeysOnly(t *testing.T) {
	t.Parallel()

	one, two := newKey(t), newKey(t)
	keys, err := api.ParseKeys(one + "\n" + two)
	if err != nil {
		t.Fatalf("ParseKeys: %v", err)
	}
	idOne, ok := keys.Lookup(one)
	if !ok {
		t.Fatal("the first key is refused")
	}
	idTwo, ok := keys.Lookup(two)
	if !ok || idOne == idTwo {
		t.Fatal("the second key is refused or shares the id of the first")
	}
	if _, ok := keys.Lookup(newKey(t)); ok {
		t.Fatal("an unknown key is accepted")
	}
	if _, ok := keys.Lookup(one + " "); ok {
		t.Fatal("a key with a trailing space is accepted")
	}
}

// Two keys whose digests start with the same bytes must not share a rate
// limit bucket, so the id is the whole digest, not a prefix of it.
func TestKeys_idIsTheWholeDigest(t *testing.T) {
	t.Parallel()

	key := newKey(t)
	keys, err := api.NewKeys([]string{api.Digest(key)})
	if err != nil {
		t.Fatalf("NewKeys: %v", err)
	}
	id, ok := keys.Lookup(key)
	if !ok {
		t.Fatal("the key is refused")
	}
	if id != api.Digest(key) {
		t.Fatalf("the id has %d characters, want the full 64 character digest", len(id))
	}

	// Two digests that agree on their first 16 hex digits stay two keys.
	a := api.Digest(key)
	b := a[:16] + strings.Repeat("0", 48)
	if a == b {
		t.Fatal("test setup: the digests are equal")
	}
	both, err := api.NewKeys([]string{a, b})
	if err != nil {
		t.Fatalf("NewKeys with a shared prefix: %v", err)
	}
	if both.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", both.Len())
	}
}
