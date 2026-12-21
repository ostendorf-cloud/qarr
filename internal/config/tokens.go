// SPDX-License-Identifier: Apache-2.0

package config

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"
)

// MaxTokenNameLength bounds the name of a token, which is written into every audit line.
const MaxTokenNameLength = 64

// Scope is what a token may do. Write covers read.
type Scope string

// The two scopes of a token.
const (
	ScopeRead  Scope = "read"
	ScopeWrite Scope = "write"
)

// Covers reports whether a token of this scope may do what need asks for.
func (s Scope) Covers(need Scope) bool {
	return s == need || s == ScopeWrite && need == ScopeRead
}

// ErrNoTokens is returned when a token file holds no token.
var ErrNoTokens = errors.New("the list of tokens is empty")

// Token is one line of the token file: who, what it may do, until when, and the digest of its
// secret. It never holds the secret.
type Token struct {
	Name    string
	Scope   Scope
	Expires time.Time
	Digest  Digest
}

// Tokens is the list of tokens that may call the MCP endpoint. It is a secret list: it prints as
// [redacted] in every form, so a log line or an error that carries it leaks nothing. The zero
// value is an empty list, and an empty list closes the endpoint.
type Tokens struct {
	list []Token
}

// Len is the number of tokens.
func (t Tokens) Len() int { return len(t.list) }

// List returns a copy of the tokens, in the order of the file.
func (t Tokens) List() []Token { return append([]Token(nil), t.list...) }

// String returns [redacted].
func (Tokens) String() string { return redacted }

// GoString returns [redacted].
func (Tokens) GoString() string { return redacted }

// MarshalText returns [redacted].
func (Tokens) MarshalText() ([]byte, error) { return []byte(redacted), nil }

// LogValue returns [redacted] for slog.
func (Tokens) LogValue() slog.Value { return slog.StringValue(redacted) }

// ParseTokens reads the token file. A line holds four fields separated by white space:
//
//	name scope expires sha256
//
// A blank line and a line that starts with # are skipped. The name is 1 to 64 letters, digits,
// dots, hyphens and underscores. The scope is read or write. The expiry is an RFC 3339 time. The
// last field is the 64 hex digits of the SHA-256 of the whole token, prefix included. A name or
// a digest listed twice is an error, and so is a file with no token. An error names the line and
// never repeats a value, because a malformed digest may be a token pasted unhashed.
func ParseTokens(text string) (Tokens, error) {
	var tokens Tokens
	names := map[string]bool{}
	digests := map[Digest]bool{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		token, err := parseTokenLine(line)
		if err != nil {
			return Tokens{}, fmt.Errorf("line %d: %w", i+1, err)
		}
		if names[token.Name] {
			return Tokens{}, fmt.Errorf("line %d: the name is listed twice", i+1)
		}
		if digests[token.Digest] {
			return Tokens{}, fmt.Errorf("line %d: the hash is listed twice", i+1)
		}
		names[token.Name] = true
		digests[token.Digest] = true
		tokens.list = append(tokens.list, token)
	}
	if len(tokens.list) == 0 {
		return Tokens{}, ErrNoTokens
	}
	return tokens, nil
}

// parseTokenLine reads one line. Its errors carry no part of the line.
func parseTokenLine(line string) (Token, error) {
	fields := strings.Fields(line)
	if len(fields) != 4 {
		return Token{}, errors.New("want four fields: name scope expires sha256")
	}
	name, scope, expires, hash := fields[0], Scope(fields[1]), fields[2], fields[3]
	if !validTokenName(name) {
		return Token{}, fmt.Errorf("the name must be 1 to %d letters, digits, dots, hyphens and underscores", MaxTokenNameLength)
	}
	if scope != ScopeRead && scope != ScopeWrite {
		return Token{}, errors.New("the scope must be read or write")
	}
	at, err := time.Parse(time.RFC3339, expires)
	if err != nil {
		// Not wrapped: the parse error quotes the value.
		return Token{}, errors.New("the expiry must be an RFC 3339 time, for example 2027-06-30T00:00:00Z")
	}
	raw, err := hex.DecodeString(hash)
	if err != nil || len(raw) != sha256.Size {
		return Token{}, errors.New("the hash must be the 64 hex digits of a SHA-256")
	}
	token := Token{Name: name, Scope: scope, Expires: at}
	copy(token.Digest[:], raw)
	return token, nil
}

func validTokenName(name string) bool {
	if name == "" || len(name) > MaxTokenNameLength {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

// ParseOrigins reads a comma separated list of browser origins, each scheme://host[:port] with
// the scheme http or https. A path, a query, a fragment, a user, the word null and a wildcard are
// refused, so an entry names exactly one origin. Entries are lower cased, as a browser sends
// them. White space and empty entries are dropped. An error names the position of the entry.
func ParseOrigins(list string) ([]string, error) {
	var origins []string
	position := 0
	for _, text := range strings.Split(list, ",") {
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		position++
		origin, err := parseOrigin(text)
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", position, err)
		}
		origins = append(origins, origin)
	}
	return origins, nil
}

func parseOrigin(text string) (string, error) {
	errForm := errors.New("an origin has the form scheme://host[:port] with http or https, no path and no wildcard")
	if strings.ContainsAny(text, "*") {
		return "", errForm
	}
	u, err := url.Parse(text)
	if err != nil || u.Host == "" || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
		u.Path != "" || u.RawPath != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.User != nil || u.Opaque != "" {
		return "", errForm
	}
	return strings.ToLower(u.Scheme + "://" + u.Host), nil
}
