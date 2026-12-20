package main

import (
	"nearmitra-windows-app/runtime/extensions"
	"nearmitra-windows-app/runtime/runtimeoptions"
	"strings"
)

type runtimeOptions struct {
	headless  bool
	command   string
	selection *extensions.ExternalSelection
	p8Home    bool
}

var errRuntimeOptions = runtimeoptions.ErrOptions

func parseRuntimeOptions(args []string) (runtimeOptions, error) {
	parsed, err := runtimeoptions.ParseRuntime(args)
	options := runtimeOptions{headless: parsed.Headless, command: parsed.Command, selection: parsed.Selection}
	if err != nil {
		return options, err
	}
	for _, arg := range args {
		if strings.HasPrefix(arg, "--p8") {
			if arg != "--p8-home" || options.p8Home || parsed.Headless || parsed.Command != "" {
				return options, errRuntimeOptions
			}
			options.p8Home = true
		}
	}
	return options, nil
}

func selectionArgument(selection *extensions.ExternalSelection) string {
	return runtimeoptions.SelectionArgument(selection)
}
