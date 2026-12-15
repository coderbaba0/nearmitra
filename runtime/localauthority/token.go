package localauthority

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

// RandomToken preserves the existing 32-byte lower-case hexadecimal token
// format. A token's format alone establishes no session, identity or grant.
func RandomToken() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(b[:])
}

// TokenKey accepts only the existing canonical token format and returns its
// storage digest. Authorization still requires an issued, unexpired session.
func TokenKey(token string) ([32]byte, bool) {
	if len(token) != 64 {
		return [32]byte{}, false
	}
	for _, c := range token {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return [32]byte{}, false
		}
	}
	return sha256.Sum256([]byte(token)), true
}
