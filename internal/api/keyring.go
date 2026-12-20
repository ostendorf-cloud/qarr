// SPDX-License-Identifier: Apache-2.0

package api

import (
	"crypto/sha256"
	"crypto/subtle"

	"github.com/ostendorf-cloud/qarr/internal/config"
)

// Keyring checks a presented key against the digests of the configured keys. It holds only
// digests, so a leaked memory dump of the process does not give a caller. The zero value and a
// nil *Keyring are empty: nobody may call.
type Keyring struct {
	digests []config.Digest
}

// NewKeyring builds the ring from the digests of a key list.
func NewKeyring(keys config.Keys) *Keyring {
	return &Keyring{digests: keys.Digests()}
}

// Len is the number of keys.
func (k *Keyring) Len() int {
	if k == nil {
		return 0
	}
	return len(k.digests)
}

// Lookup checks a presented key and returns its position in the list. The presented key is
// hashed first, so what is compared are two digests of equal length. Every digest is compared
// with subtle.ConstantTimeCompare and there is no early exit: the time taken does not depend on
// which entry matched or on how many leading bytes were right.
func (k *Keyring) Lookup(presented string) (int, bool) {
	if k == nil {
		return 0, false
	}
	sum := sha256.Sum256([]byte(presented))
	position, found := 0, 0
	for i, digest := range k.digests {
		match := subtle.ConstantTimeCompare(sum[:], digest[:])
		if match == 1 {
			position = i
		}
		found |= match
	}
	return position, found == 1
}
