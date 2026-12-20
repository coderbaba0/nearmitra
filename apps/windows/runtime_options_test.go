package main

import (
	"encoding/base64"
	"strings"
	"testing"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/runtime/extensions"
)

func TestRuntimeOptionsModesAndBoundSelection(t *testing.T) {
	selection := &extensions.ExternalSelection{Operation: resource.OperationRef{ExtensionID: "extension", OperationID: "temperature.read", DeviceID: "key", SourceID: "sensor"}, Incarnation: strings.Repeat("a", 64), PairingGeneration: 2}
	for _, args := range [][]string{nil, {"--tray"}, {"--headless"}, {"--headless", "--external-http-profile", "fixture.json"}, {"--runtime-command=status"}, {"--runtime-command", "read_selected", "--selection", selectionArgument(selection)}, {"--runtime-command=revoke_selected", "--selection=" + selectionArgument(selection)}} {
		if _, err := parseRuntimeOptions(args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	for _, args := range [][]string{{"--headless=true"}, {"--headless", "--headless"}, {"--headless", "--tray"}, {"--headless", "--runtime-command=status"}, {"--runtime-command=status", "--tray"}, {"--runtime-command=status", "--external-http-profile=x"}, {"--runtime-command"}, {"--runtime-command=detach"}, {"--runtime-command=pull_model"}, {"--runtime-command=status", "--selection=bad"}, {"--runtime-command=read_selected"}, {"--selection", selectionArgument(selection)}, {"--runtime-typo"}, {"--runtime-command=status", "--runtime-command=status"}, {"--runtime-command=read_selected", "--selection", base64.RawURLEncoding.EncodeToString([]byte(`{"operation":null}`))}} {
		if _, err := parseRuntimeOptions(args); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}

func TestP8HomeOptionIsWindowsPresentationOnly(t *testing.T) {
	options, err := parseRuntimeOptions([]string{"--p8-home"})
	if err != nil || !options.p8Home || options.headless || options.command != "" {
		t.Fatal("explicit Home entry was not selected")
	}
	for _, args := range [][]string{{"--p8-home=true"}, {"--p8-home", "--p8-home"}, {"--p8-home", "--headless"}, {"--p8-home", "--runtime-command=status"}} {
		if _, err := parseRuntimeOptions(args); err == nil {
			t.Fatalf("ambiguous P8 mode accepted: %v", args)
		}
	}
}
