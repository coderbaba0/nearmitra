// Package identity contains portable identifier primitives. Hashing or checking
// identifier syntax alone establishes no key possession, trust or access grant.
package identity

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// FingerprintSPKI returns the existing lowercase SHA-256 fingerprint of supplied
// SubjectPublicKeyInfo bytes. It neither parses a key/certificate nor verifies a
// signature, certificate lifetime, remote identity or possession of a private key.
func FingerprintSPKI(spki []byte) string {
	hash := sha256.Sum256(spki)
	return hex.EncodeToString(hash[:])
}

// ValidSPKIPin preserves the existing exact 32-byte lowercase hexadecimal format.
// It performs no normalization or trust decision and creates no saved pin/grant.
func ValidSPKIPin(pin string) bool {
	b, err := hex.DecodeString(pin)
	return err == nil && len(b) == 32 && pin == strings.ToLower(pin)
}
