package extensions

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"nearmitra-windows-app/platform/windows/usersecret"
)

const protectedFileMaxBytes = 64 << 10

// User-scoped DPAPI, never CRYPTPROTECT_LOCAL_MACHINE. These files are not
// portable identities/backups; do not print their decrypted contents.
func protectedSave(path string, value any) error {
	ciphertext, err := encodeProtectedValue(value)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".extension-secret-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	_, err = tmp.Write(ciphertext)
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(name, path)
}

// Both file adapters share one DPAPI/JSON format. The caller chooses storage,
// never a different protection scope, credential format or permission policy.
func encodeProtectedValue(value any) ([]byte, error) {
	plain, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	defer clear(plain)
	ciphertext, err := usersecret.Protect(plain)
	if err != nil {
		return nil, fmt.Errorf("protect extension credentials: %w", err)
	}
	// Never publish ciphertext that this format's existing reader rejects.
	// DPAPI overhead means a plaintext-only bound would not establish this.
	if len(ciphertext) == 0 || len(ciphertext) > protectedFileMaxBytes {
		return nil, fmt.Errorf("protected extension file exceeds the supported size")
	}
	return ciphertext, nil
}
func protectedLoad(path string, value any) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Open follows links: a damaged existing leaf is not first use.
			// Never wrap the missing error here; identity callers would then
			// mistake uncertain absence for permission to create a new key.
			if _, statErr := os.Lstat(path); !os.IsNotExist(statErr) {
				return fmt.Errorf("protected extension file absence could not be established")
			}
		}
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, protectedFileMaxBytes+1))
	if err != nil {
		return err
	}
	return decodeProtectedValue(data, value)
}

func decodeProtectedValue(data []byte, value any) error {
	if len(data) == 0 || len(data) > protectedFileMaxBytes {
		return fmt.Errorf("invalid protected extension file")
	}
	plain, err := usersecret.Unprotect(data)
	if err != nil {
		return fmt.Errorf("extension credentials unavailable for this Windows user")
	}
	defer clear(plain)
	return json.Unmarshal(plain, value)
}
