package main

import "nearmitra-windows-app/internal/runtimeoptions"

const maxExternalHTTPProfiles = runtimeoptions.MaxExternalProfiles

var errExternalHTTPProfileOptions = runtimeoptions.ErrExternalHTTPProfiles
var errExternalCompositeProfileOptions = runtimeoptions.ErrExternalCompositeProfiles
var errExternalProfileOptions = runtimeoptions.ErrExternalProfiles

func parseExternalHTTPProfileOptions(args []string) ([]string, error) {
	return runtimeoptions.ParseExternalHTTPProfiles(args)
}

func parseExternalProfileOptions(args []string) (httpPaths, compositePaths []string, err error) {
	return runtimeoptions.ParseExternalProfiles(args)
}
