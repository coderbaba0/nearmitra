package main

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestExternalCompositeProfilesCombineExplicitLocalSelections(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		args, http, composite []string
	}{
		{"ordinary", []string{"--tray", "--nearby-control-init"}, nil, nil},
		{"composite", []string{"--external-composite-profile", "saved-temperature.json"}, nil, []string{"saved-temperature.json"}},
		{"combined", []string{"--external-http-profile=http.json", "--external-composite-profile=derived.json"}, []string{"http.json"}, []string{"derived.json"}},
		{"space_and_repeat", []string{"--external-composite-profile", `C:\Research Lab\first.json`, "-external-composite-profile=second.json"}, nil, []string{`C:\Research Lab\first.json`, "second.json"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			http, composite, err := parseExternalProfileOptions(tc.args)
			if err != nil || !reflect.DeepEqual(http, tc.http) || !reflect.DeepEqual(composite, tc.composite) {
				t.Fatal("explicit profile kinds changed or a file was selected implicitly", err)
			}
		})
	}
}

func TestExternalCompositeProfilesRejectAmbiguityAndCombinedQuota(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"missing", []string{"--external-composite-profile"}},
		{"empty", []string{"--external-composite-profile="}},
		{"unknown", []string{"--external-composite-profiles=PRIVATE_INPUT.json"}},
		{"nextflag", []string{"--external-composite-profile", "--tray"}},
		{"duplicate", []string{"--external-composite-profile=a.json", "--external-composite-profile=A.JSON"}},
		{"crosskind", []string{"--external-http-profile=PRIVATE_INPUT.json", "--external-composite-profile=.\\PRIVATE_INPUT.JSON"}},
		{"newline", []string{"--external-composite-profile=PRIVATE_INPUT\n.json"}},
		{"oversize", []string{"--external-composite-profile=" + strings.Repeat("x", 32768)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			http, composite, err := parseExternalProfileOptions(tc.args)
			if err == nil || http != nil || composite != nil || strings.Contains(err.Error(), "PRIVATE_INPUT") {
				t.Fatal("ambiguous profiles did not fail closed with static diagnostics")
			}
		})
	}
	var args []string
	for i := 0; i < 15; i++ {
		args = append(args, fmt.Sprintf("--external-http-profile=http-%d.json", i), fmt.Sprintf("--external-composite-profile=cached-%d.json", i))
	}
	if http, composite, err := parseExternalProfileOptions(args); err != nil || len(http) != 15 || len(composite) != 15 {
		t.Fatal("shared 30-profile quota was not usable", err)
	}
	args = append(args, "--external-composite-profile=overflow.json")
	if _, _, err := parseExternalProfileOptions(args); !errors.Is(err, errExternalProfileOptions) {
		t.Fatal("two flag namespaces bypassed the shared 30-profile limit")
	}
}
