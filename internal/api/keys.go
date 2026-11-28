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
)

// ErrDigest is returned for a stored key digest that is not 64 hex digits.
var ErrDigest = errors.New("api: a key digest is the 64 hex digits of a SHA-256 hash")

// ErrDuplicate is returned when two stored digests are the same.
var ErrDuplicate = errors.New("api: a key digest is listed twice")

// idLength is how many hex digits of a digest name its key in logs, metrics
// and the rate limiter. A digest is a one way function of a key that is long
// and random, so a prefix tells nobody anything about the key, and eight
// digits tell two keys apart.
const idLength = 8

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
		k.entries = append(k.entries, entry{digest: d, id: hex.EncodeToString(d[:])[:idLength]})
	}
	return k, nil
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
