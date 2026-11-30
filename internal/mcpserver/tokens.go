// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package mcpserver serves qarr's tools over the Model Context Protocol. A
// token guard (govue's mcpauth) sits in front of the protocol handler, which
// comes from the official Go SDK. The tools only create codes: they call the
// same rule bodies as the HTTP API and store nothing.
package mcpserver

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ostendorf-cloud/govue/mcpauth"
)

// The two scopes of a token. Write covers read.
const (
	ScopeRead  mcpauth.Scope = "read"
	ScopeWrite mcpauth.Scope = "write"
)

// TokenPrefix starts every token of qarr, so a person and a secret scanner
// recognise one.
const TokenPrefix = "qarr_"

// maxNameLength bounds a token name, which is written into every audit line.
const maxNameLength = 64

var (
	// ErrTokens wraps every problem with the token file. An error names the
	// line and never the value.
	ErrTokens = errors.New("mcp tokens")
	// ErrReadOnly is what Create and Revoke return: the token set is a file
	// the chart mounts, not a table qarr writes to.
	ErrReadOnly = errors.New("mcp tokens: the token set is read only")
)

// entry is one token and the SHA-256 hash of its secret.
type entry struct {
	token mcpauth.Token
	hash  [sha256.Size]byte
}

// Tokens is the set of tokens that may call the endpoint. It is built from a
// file and never changes. It implements mcpauth.Store read only. A nil
// *Tokens is an empty set: nobody may call.
type Tokens struct {
	entries []entry
}

// ParseTokens reads the token file. A line holds four fields separated by
// white space, a blank line and a line starting with # are skipped:
//
//	name scope expires hash
//
// The name is 1 to 64 letters, digits, dots, hyphens and underscores, and it is
// the id and the owner of the token in every log line. The scope is read or
// write. The expiry is an RFC 3339 time. The hash is the 64 hex digits of the
// SHA-256 of the whole secret, prefix included. A name or a hash that is listed
// twice is an error. An error names the line and never the value, since a
// malformed hash may be a secret pasted unhashed. A file with no token is an
// empty set, not an error.
func ParseTokens(data string) (*Tokens, error) {
	set := &Tokens{}
	names := map[string]bool{}
	hashes := map[[sha256.Size]byte]bool{}
	for i, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		e, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("%w: line %d: %w", ErrTokens, i+1, err)
		}
		if names[e.token.ID] {
			return nil, fmt.Errorf("%w: line %d: the name is listed twice", ErrTokens, i+1)
		}
		if hashes[e.hash] {
			return nil, fmt.Errorf("%w: line %d: the hash is listed twice", ErrTokens, i+1)
		}
		names[e.token.ID] = true
		hashes[e.hash] = true
		set.entries = append(set.entries, e)
	}
	return set, nil
}

// parseLine reads one token line. Its errors carry no part of the line.
func parseLine(line string) (entry, error) {
	fields := strings.Fields(line)
	if len(fields) != 4 {
		return entry{}, errors.New("want four fields: name scope expires hash")
	}
	name, scope, expires, digest := fields[0], mcpauth.Scope(fields[1]), fields[2], fields[3]

	if !validName(name) {
		return entry{}, fmt.Errorf("the name must be 1 to %d letters, digits, dots, hyphens and underscores", maxNameLength)
	}
	if scope != ScopeRead && scope != ScopeWrite {
		return entry{}, errors.New("the scope must be read or write")
	}
	at, err := time.Parse(time.RFC3339, expires)
	if err != nil {
		// Not wrapped: the parse error quotes the value.
		return entry{}, errors.New("the expiry must be an RFC 3339 time, for example 2027-06-30T00:00:00Z")
	}
	raw, err := hex.DecodeString(digest)
	if err != nil || len(raw) != sha256.Size {
		return entry{}, errors.New("the hash must be the 64 hex digits of a SHA-256")
	}
	e := entry{token: mcpauth.Token{ID: name, Owner: name, Name: name, Scope: scope, ExpiresAt: at}}
	copy(e.hash[:], raw)
	return e, nil
}

func validName(name string) bool {
	if name == "" || len(name) > maxNameLength {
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

// Len is the number of tokens.
func (t *Tokens) Len() int {
	if t == nil {
		return 0
	}
	return len(t.entries)
}

// FindByHash returns the token of a secret's hash, whatever its state, and
// mcpauth.ErrNotFound for no match. It compares against every entry in
// constant time, as the keys of the HTTP API are.
func (t *Tokens) FindByHash(_ context.Context, hash []byte) (mcpauth.Token, error) {
	if t == nil {
		return mcpauth.Token{}, mcpauth.ErrNotFound
	}
	var found *entry
	for i := range t.entries {
		if subtle.ConstantTimeCompare(t.entries[i].hash[:], hash) == 1 {
			found = &t.entries[i]
		}
	}
	if found == nil {
		return mcpauth.Token{}, mcpauth.ErrNotFound
	}
	return found.token, nil
}

// Create always fails: tokens are minted outside qarr.
func (*Tokens) Create(context.Context, mcpauth.Token, []byte) (mcpauth.Token, error) {
	return mcpauth.Token{}, ErrReadOnly
}

// Revoke always fails: a token leaves by an edit of the file.
func (*Tokens) Revoke(context.Context, string, time.Time) error {
	return ErrReadOnly
}

// covers is the rule of the scopes: write may do what read may.
func covers(held, need mcpauth.Scope) bool {
	return held == need || held == ScopeWrite && need == ScopeRead
}
