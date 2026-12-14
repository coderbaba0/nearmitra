//go:build windows

package config

import (
	"errors"
	"os"
	"path/filepath"
)

// PrepareLocalFileParent explicitly prepares a supported local parent before a
// repository's first read. Existing store factories still perform no I/O or
// directory creation. This checks the location before and after MkdirAll; it
// does not provide atomic namespace or hostile-directory protection. Opened
// file restrictions, revisions and recovery remain the store's responsibility.
func PrepareLocalFileParent(path string, mode os.FileMode) error {
	if path == "" {
		return errConfigStorage
	}
	lexical := path
	if !filepath.IsAbs(path) {
		if filepath.VolumeName(path) != "" {
			return errUnsupportedConfigLocation
		}
		current, err := os.Getwd()
		if err != nil {
			return errConfigStorage
		}
		if os.IsPathSeparator(path[0]) {
			current = filepath.VolumeName(current) + string(os.PathSeparator)
		}
		lexical = filepath.Join(current, path)
	}
	// Windows absolute-path expansion may remove trailing dots/spaces. Check
	// the caller's lexical components before that normalization can hide them.
	if err := localConfigPath(lexical); err != nil {
		return localParentError(err)
	}
	absolute, err := filepath.Abs(lexical)
	if err != nil {
		return errConfigStorage
	}
	if err := localConfigPath(absolute); err != nil {
		return localParentError(err)
	}
	if err := os.MkdirAll(filepath.Dir(absolute), mode); err != nil {
		return errConfigStorage
	}
	if err := localConfigPath(absolute); err != nil {
		return localParentError(err)
	}
	return nil
}

func localParentError(err error) error {
	if errors.Is(err, errUnsupportedConfigLocation) {
		return errUnsupportedConfigLocation
	}
	return errConfigStorage
}
