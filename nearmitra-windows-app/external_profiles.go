package main

import (
	"errors"
	"path/filepath"
	"strings"
)

const maxExternalHTTPProfiles = 30 // Two existing compiled adapters retain their slots.

var errExternalHTTPProfileOptions = errors.New("invalid external HTTP profile options: repeat --external-http-profile with one distinct local file per profile, at most 30; restart explicitly to apply changes")
var errExternalCompositeProfileOptions = errors.New("invalid external composite profile options: repeat --external-composite-profile with one distinct local file per profile; restart explicitly to apply changes")
var errExternalProfileOptions = errors.New("external profiles require at most 30 distinct local files in total across HTTP and composite options; restart explicitly to apply changes")

// Parse only this opt-in namespace. Existing tray and Nearby control options
// retain their own parser and behavior. Parsing never opens a file or socket.
func parseExternalHTTPProfileOptions(args []string) ([]string, error) {
	return parseExternalProfileFlag(args, "external-http-profile", "external-http", errExternalHTTPProfileOptions)
}

// The older HTTP-only parser remains compatible. Desktop startup uses this
// combined parser so profile kinds cannot bypass the shared count/identity cap.
func parseExternalProfileOptions(args []string) (httpPaths, compositePaths []string, err error) {
	httpPaths, err = parseExternalHTTPProfileOptions(args)
	if err != nil {
		return nil, nil, err
	}
	compositePaths, err = parseExternalProfileFlag(args, "external-composite-profile", "external-composite", errExternalCompositeProfileOptions)
	if err != nil {
		return nil, nil, err
	}
	if len(httpPaths)+len(compositePaths) > maxExternalHTTPProfiles {
		return nil, nil, errExternalProfileOptions
	}
	seen := make(map[string]bool)
	for _, paths := range [][]string{httpPaths, compositePaths} {
		for _, path := range paths {
			absolute, e := filepath.Abs(path)
			if e != nil {
				return nil, nil, errExternalProfileOptions
			}
			key := strings.ToLower(filepath.Clean(absolute))
			if seen[key] {
				return nil, nil, errExternalProfileOptions
			}
			seen[key] = true
		}
	}
	return httpPaths, compositePaths, nil
}

func parseExternalProfileFlag(args []string, name, namespace string, invalid error) ([]string, error) {
	var paths []string
	seen := make(map[string]bool)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") || !strings.HasPrefix(strings.TrimLeft(arg, "-"), namespace) {
			continue
		}
		parts := strings.SplitN(arg, "=", 2)
		if parts[0] != "--"+name && parts[0] != "-"+name {
			return nil, invalid
		}
		var path string
		if len(parts) == 2 {
			path = parts[1]
		} else if i+1 < len(args) {
			i++
			path = args[i]
		}
		if path == "" || len(path) > 32767 || path != strings.TrimSpace(path) || strings.HasPrefix(path, "-") || strings.ContainsAny(path, "\x00\r\n") || len(paths) >= maxExternalHTTPProfiles {
			return nil, invalid
		}
		absolute, err := filepath.Abs(path)
		if err != nil {
			return nil, invalid
		}
		key := strings.ToLower(filepath.Clean(absolute))
		if seen[key] {
			return nil, invalid
		}
		seen[key] = true
		paths = append(paths, path)
	}
	return paths, nil
}
