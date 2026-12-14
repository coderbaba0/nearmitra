// Package localfile defines the internal byte-storage boundary used by local
// repositories. Platform implementations are supplied at runtime composition.
package localfile

// ReadResult distinguishes an absent first-use file from existing empty bytes.
type ReadResult struct {
	Data   []byte
	Exists bool
}

type Outcome uint8

const (
	NotCommitted Outcome = iota
	Committed
	RecoveryRequired
)

// WriteResult describes publication, independently of subsequent cleanup.
// A valid Committed result has nil Err; Warning means bytes were published but
// later writes may need recovery. Contradictory results cannot establish a
// commit. RecoveryRequired must not be interpreted as a successful commit.
type WriteResult struct {
	Outcome Outcome
	Err     error
	Warning error
}

// Store tracks the revision loaded by this repository owner. It must not be
// shared by independently loaded owners. Calls are serialized by the consumer.
// Errors must exclude stored content and credentials.
type Store interface {
	Read() (ReadResult, error)
	Write([]byte) WriteResult
}

type Factory func(path string) Store
