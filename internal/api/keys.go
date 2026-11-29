// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package api is the second surface of qarr: an HTTP interface for scripts
// that draws a code from the versioned configuration of ADR 0002 and answers
// it as a PNG or an SVG. It is separate from the page, which calls no API,
// and every route here needs a key.
package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// MinKeyLength is the fewest characters a key may have. A key made from 32
// random bytes, for example `openssl rand -base64 32`, has 44.
const MinKeyLength = 32

// ErrDigest is returned for a stored key digest that is not 64 hex digits.
var ErrDigest = errors.New("api: a key digest is the 64 hex digits of a SHA-256 hash")

// ErrDuplicate is returned when two stored digests are the same.
var ErrDuplicate = errors.New("api: a key digest is listed twice")

// ErrKeyShort is returned for a key under MinKeyLength characters.
var ErrKeyShort = errors.New("api: a key has fewer than 32 characters")

// ErrKeyCharacters is returned for a key with a character a client cannot
// send in an Authorization header: anything but printable ASCII.
var ErrKeyCharacters = errors.New("api: a key holds only printable ASCII characters, no spaces")

// ErrNoKeys is returned when a list of keys holds no key.
var ErrNoKeys = errors.New("api: the list of keys is empty")

// entry is one key of the set. The id is the full digest in hex: it is a
// one way function of the key and it keys the rate limiter, so two keys can
// never share a bucket. It never leaves the process.
type entry struct {
	digest [sha256.Size]byte
	id     string
}

// Keys is the set of keys that may call the API. It holds only SHA-256
// digests, never a key in clear text, so a leaked configuration or memory
// dump of this process does not give a caller. The zero value and a nil
// *Keys are an empty set: nobody may call.
type Keys struct {
	entries []entry
}

// Digest returns the lowercase hex SHA-256 of a key, the form NewKeys takes.
// A tool that issues a key uses it to produce the one value that is stored.
func Digest(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// NewKeys builds the set from hex encoded SHA-256 digests. A digest that is
// malformed or listed twice is an error that names its position and never
// echoes the value, since a malformed value may be a key pasted unhashed.
func NewKeys(digests []string) (*Keys, error) {
	k := &Keys{}
	seen := make(map[[sha256.Size]byte]bool, len(digests))
	for i, text := range digests {
		raw, err := hex.DecodeString(text)
		if err != nil || len(raw) != sha256.Size {
			return nil, fmt.Errorf("entry %d: %w", i+1, ErrDigest)
		}
		var d [sha256.Size]byte
		copy(d[:], raw)
		if seen[d] {
			return nil, fmt.Errorf("entry %d: %w", i+1, ErrDuplicate)
		}
		seen[d] = true
		k.entries = append(k.entries, entry{digest: d, id: hex.EncodeToString(d[:])})
	}
	return k, nil
}

// ParseKeys builds the set from a list of keys in clear text, separated by
// commas or line breaks, as an operator keeps them in a Secret. A key is
// hashed at once and the text is not kept. Surrounding white space and empty
// entries are dropped. A key under MinKeyLength characters, a key with a
// character that is not printable ASCII, a key listed twice and a list with no
// key at all are errors that name the position of the entry, counted from 1
// over the entries that are not empty, and never repeat the key.
func ParseKeys(list string) (*Keys, error) {
	var digests []string
	for _, text := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == '\n' || r == '\r' }) {
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		position := len(digests) + 1
		for _, r := range text {
			if r <= ' ' || r > '~' {
				return nil, fmt.Errorf("entry %d: %w", position, ErrKeyCharacters)
			}
		}
		if utf8.RuneCountInString(text) < MinKeyLength {
			return nil, fmt.Errorf("entry %d: %w", position, ErrKeyShort)
		}
		digests = append(digests, Digest(text))
	}
	if len(digests) == 0 {
		return nil, ErrNoKeys
	}
	return NewKeys(digests)
}

// Len is the number of keys in the set.
func (k *Keys) Len() int {
	if k == nil {
		return 0
	}
	return len(k.entries)
}

// Lookup checks a presented key. It returns the id of the key it matches.
//
// The presented key is hashed first, so what is compared are two digests of
// equal length, and every entry is compared with subtle.ConstantTimeCompare
// with no early exit. The time taken does not depend on which entry matched
// or on how many leading bytes were right.
func (k *Keys) Lookup(key string) (string, bool) {
	if k == nil || key == "" {
		return "", false
	}
	sum := sha256.Sum256([]byte(key))
	id, found := "", 0
	for _, e := range k.entries {
		match := subtle.ConstantTimeCompare(sum[:], e.digest[:])
		if match == 1 {
			id = e.id
		}
		found |= match
	}
	return id, found == 1
}
