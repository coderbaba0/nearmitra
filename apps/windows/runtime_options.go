package main

import (
	"nearmitra-windows-app/runtime/extensions"
	"nearmitra-windows-app/runtime/runtimeoptions"
)

type runtimeOptions struct {
	headless  bool
	command   string
	selection *extensions.ExternalSelection
}

var errRuntimeOptions = runtimeoptions.ErrOptions

func parseRuntimeOptions(args []string) (runtimeOptions, error) {
	parsed, err := runtimeoptions.ParseRuntime(args)
	return runtimeOptions{headless: parsed.Headless, command: parsed.Command, selection: parsed.Selection}, err
}

func selectionArgument(selection *extensions.ExternalSelection) string {
	return runtimeoptions.SelectionArgument(selection)
}
