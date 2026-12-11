package main

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestExternalHTTPProfileOptionsAreExplicitAndSeparate(t *testing.T) {
	for _, test := range []struct {
		name       string
		args, want []string
	}{
		{"ordinary", []string{"--tray", "--startup", "--minimized"}, nil},
		{"other_namespace", []string{"--nearby-control-init", "unrelated"}, nil},
		{"repeat", []string{"--tray", "--external-http-profile", "temperature.json", "--external-http-profile=humidity.json"}, []string{"temperature.json", "humidity.json"}},
		{"single_hyphen", []string{"-external-http-profile=temperature.json"}, []string{"temperature.json"}},
		{"space_in_path", []string{"--external-http-profile", `C:\Research Lab\temperature.json`}, []string{`C:\Research Lab\temperature.json`}},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseExternalHTTPProfileOptions(test.args)
			if err != nil || !reflect.DeepEqual(got, test.want) {
				t.Fatalf("explicit profile options changed: got %d paths, error %v", len(got), err)
			}
		})
	}
}

func TestExternalHTTPProfileOptionsRejectAmbiguousAndUnboundedInput(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
	}{
		{"missing", []string{"--external-http-profile"}},
		{"empty", []string{"--external-http-profile="}},
		{"next_flag", []string{"--external-http-profile", "--tray"}},
		{"unknown", []string{"--external-http-profiles=private-file.json"}},
		{"namespace", []string{"--external-http"}},
		{"triple_hyphen", []string{"---external-http-profile=private-file.json"}},
		{"leading_space", []string{"--external-http-profile= private-file.json"}},
		{"line_break", []string{"--external-http-profile=private\nfile.json"}},
		{"nul", []string{"--external-http-profile=private\x00file.json"}},
		{"too_long", []string{"--external-http-profile=" + strings.Repeat("a", 32768)}},
		{"duplicate", []string{"--external-http-profile=private-file.json", "--external-http-profile=PRIVATE-FILE.JSON"}},
		{"equivalent_path", []string{"--external-http-profile=private-file.json", "--external-http-profile=.\\private-file.json"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			paths, err := parseExternalHTTPProfileOptions(test.args)
			if paths != nil || !errors.Is(err, errExternalHTTPProfileOptions) || strings.Contains(err.Error(), "private") {
				t.Fatal("invalid profile options did not fail closed with redacted diagnostics")
			}
		})
	}
	var args []string
	for i := 0; i < maxExternalHTTPProfiles; i++ {
		args = append(args, fmt.Sprintf("--external-http-profile=profile-%d.json", i))
	}
	if paths, err := parseExternalHTTPProfileOptions(args); err != nil || len(paths) != maxExternalHTTPProfiles {
		t.Fatal("thirty explicit paths were not accepted")
	}
	args = append(args, "--external-http-profile=over-limit.json")
	if paths, err := parseExternalHTTPProfileOptions(args); err == nil || paths != nil {
		t.Fatal("profile count exceeded its bound")
	}
}
