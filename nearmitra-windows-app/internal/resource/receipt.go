package resource

import "time"

// ReceiptFresh measures local elapsed age only. A source timestamp is not a
// receipt, and absent/future receipts do not establish a fresh observation.
func ReceiptFresh(now, received time.Time, maxAge time.Duration) bool {
	if now.IsZero() || received.IsZero() || maxAge <= 0 {
		return false
	}
	elapsed := now.Sub(received)
	return elapsed >= 0 && elapsed < maxAge
}
