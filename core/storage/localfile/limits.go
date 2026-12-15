package localfile

import "errors"

// These are approved encoded-file byte ceilings, not transfer limits, record
// retention quotas or whole-process memory guarantees.
const MaxSettingsBytes int64 = 8 << 20
const MaxHistoryBytes int64 = 32 << 20

// ErrSizeLimit identifies rejected oversized metadata without exposing stored
// content or paths. Write outcomes still determine whether publication occurred.
var ErrSizeLimit = errors.New("saved metadata exceeds its supported size limit")
