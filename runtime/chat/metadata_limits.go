package chat

import (
	"errors"
	"io"
	"os"

	"nearmitra-windows-app/core/storage/localfile"
)

var ErrHistorySizeLimit = errors.New("Chat history exceeds the 32 MiB metadata limit; existing saved data was kept.")

// Tests may lower the ceiling on their own temporary owner before use. No
// caller can increase the production ceiling through this private field.
func (hm *HistoryManager) metadataLimitUnsafe() int64 {
	if hm.metadataLimit > 0 && hm.metadataLimit < localfile.MaxHistoryBytes {
		return hm.metadataLimit
	}
	return localfile.MaxHistoryBytes
}

func historyReadError(err error) error {
	if errors.Is(err, localfile.ErrSizeLimit) || errors.Is(err, ErrHistorySizeLimit) {
		return ErrHistorySizeLimit
	}
	return ErrHistoryStorage
}

// Legacy fixture reads keep their old path/missing/link behavior while bounding
// the same opened file before decoding. Production uses its injected native
// store, with a second byte-count check in the repository.
func readHistoryMetadata(path string, limit int64) (data []byte, resultErr error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > limit {
		return nil, localfile.ErrSizeLimit
	}
	data, err = io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, localfile.ErrSizeLimit
	}
	return data, nil
}
