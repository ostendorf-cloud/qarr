// SPDX-License-Identifier: Apache-2.0

package config

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

// MinKeyLength is the fewest characters a key may have. A key made from 32 random bytes, for
// example `openssl rand -base64 32`, has 44.
const MinKeyLength = 32

// redacted is what a Keys value prints in place of its content.
const redacted = "[redacted]"

var (
	// ErrKeyShort is returned for a key under MinKeyLength characters.
	ErrKeyShort = errors.New("a key has fewer than 32 characters")
	// ErrKeyCharacters is returned for a key with a character a client cannot send in an
	// Authorization header: anything but printable ASCII.
	ErrKeyCharacters = errors.New("a key holds only printable ASCII characters, no spaces")
	// ErrKeyDuplicate is returned when a key is listed twice.
	ErrKeyDuplicate = errors.New("a key is listed twice")
	// ErrNoKeys is returned when a list of keys holds no key.
	ErrNoKeys = errors.New("the list of keys is empty")
)

// Digest is the SHA-256 of a key. The API compares digests and never holds a key.
type Digest [sha256.Size]byte

// Keys is the list of keys that may call the API, held as digests. It is a secret: it prints
// as [redacted] in every form, so a log line or an error that carries it leaks nothing. The
// zero value is an empty list, and an empty list closes the API.
type Keys struct {
	digests []Digest
}

// Len is the number of keys.
func (k Keys) Len() int { return len(k.digests) }

// Digests returns a copy of the digests, in the order of the list.
func (k Keys) Digests() []Digest { return append([]Digest(nil), k.digests...) }

// String returns [redacted].
func (Keys) String() string { return redacted }

// GoString returns [redacted].
func (Keys) GoString() string { return redacted }

// MarshalText returns [redacted].
func (Keys) MarshalText() ([]byte, error) { return []byte(redacted), nil }

// LogValue returns [redacted] for slog.
func (Keys) LogValue() slog.Value { return slog.StringValue(redacted) }

// ParseKeys reads a list of keys in clear text, separated by commas or line breaks, as an
// operator keeps them in a Secret. A key is hashed at once and the text is not kept. White
// space around an entry and empty entries are dropped. A key under MinKeyLength characters, a
// key with a character that is not printable ASCII, a key listed twice and a list with no key
// at all are errors. An error names the position of the entry, counted from 1 over the entries
// that are not empty, and never repeats a key.
func ParseKeys(list string) (Keys, error) {
	var keys Keys
	seen := map[Digest]bool{}
	for _, text := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == '\n' || r == '\r' }) {
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		position := len(keys.digests) + 1
		for _, r := range text {
			if r <= ' ' || r > '~' {
				return Keys{}, fmt.Errorf("entry %d: %w", position, ErrKeyCharacters)
			}
		}
		// Printable ASCII is one byte a character.
		if len(text) < MinKeyLength {
			return Keys{}, fmt.Errorf("entry %d: %w", position, ErrKeyShort)
		}
		digest := Digest(sha256.Sum256([]byte(text)))
		if seen[digest] {
			return Keys{}, fmt.Errorf("entry %d: %w", position, ErrKeyDuplicate)
		}
		seen[digest] = true
		keys.digests = append(keys.digests, digest)
	}
	if len(keys.digests) == 0 {
		return Keys{}, ErrNoKeys
	}
	return keys, nil
}
