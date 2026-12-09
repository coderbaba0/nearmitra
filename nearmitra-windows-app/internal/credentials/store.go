// Package credentials defines the internal credential repository boundary.
// References are local metadata, never a peer identity or permission grant.
package credentials

import "errors"

const Version = 1

// Match the existing one-MiB local control body ceiling. The record ceiling
// also permits JSON escaping and the DPAPI envelope without shrinking that
// existing input boundary. These are per-record limits, not retention quotas.
const MaxKeyBytes = 1 << 20
const MaxRecordBytes = 8 << 20

var ErrUnavailable = errors.New("The selected provider's saved credential is unavailable; review My AI credentials before retrying.")
var ErrSave = errors.New("The credential update was not confirmed; this runtime kept its previous credential state.")

type Reference struct {
	Version int    `json:"version"`
	ID      string `json:"id"`
}

// Stage creates a new immutable record. Resolve verifies its schema, provider,
// local-profile binding and exact reference without changing saved state.
// Implementations must return static errors without paths or secret data.
type Store interface {
	Stage(binding, provider, key string) (Reference, error)
	Resolve(binding, provider string, ref Reference) (string, error)
}

func ValidProvider(provider string) bool {
	return provider == "gemini" || provider == "openai" || provider == "groq"
}

func ValidReference(ref Reference) bool {
	return ref.Version == Version && ValidHex(ref.ID, 32)
}

func ValidHex(value string, length int) bool {
	if len(value) != length {
		return false
	}
	for _, char := range value {
		if !(char >= '0' && char <= '9' || char >= 'a' && char <= 'f') {
			return false
		}
	}
	return true
}
