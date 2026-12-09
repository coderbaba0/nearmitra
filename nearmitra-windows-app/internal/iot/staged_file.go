package iot

import (
	"io"
	"os"
	"path/filepath"
)

// writeStagedFile reserves only this save's same-directory scratch file. A
// pre-existing predictable .tmp path is neither opened nor removed. Callers
// retain validation, directory policy, serialization and RAM publication.
// This is not a revision-aware or recoverable store; rename errors do not
// establish rollback or power-loss guarantees.
func writeStagedFile(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".iot-settings-*")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name) // Best-effort cleanup of only this reserved name.
	n, err := file.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(name, path)
}
