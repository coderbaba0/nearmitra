package ui

import (
	"errors"
	"strings"
	"testing"
)

// These fixtures exercise only projection of existing metadata results. They do
// not call PowerShell, native memory APIs, an Ollama executable or a provider.
func TestAnalyticsMetadataNameDoesNotInventHardwareCapabilities(t *testing.T) {
	const unavailable = "GPU metadata unavailable"
	const private = "synthetic-private-provider-detail"
	for _, tc := range []struct {
		name   string
		output []byte
		err    error
		want   string
	}{
		{"failed output discarded", []byte(private), errors.New(private), unavailable},
		{"failed otherwise plausible name discarded", []byte("Fixture video controller"), errors.New(private), unavailable},
		{"empty metadata", nil, nil, unavailable},
		{"whitespace metadata", []byte(" \r\n\t "), nil, unavailable},
		{"reported name only", []byte(" \r\nFixture video controller\t "), nil, "Fixture video controller"},
		{"reported CPU name only", []byte(" Fixture processor \r\n"), nil, "Fixture processor"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := analyticsMetadataName(tc.output, tc.err, unavailable)
			if got != tc.want || strings.Contains(got, private) {
				t.Fatal("metadata projection invented a result or exposed a failed response", got)
			}
			if strings.Contains(got, "Direct3D") || strings.Contains(got, "CUDA") || strings.Contains(got, "Core CPU") {
				t.Fatal("reported metadata acquired an unobserved API/core capability", got)
			}
		})
	}
	if got := analyticsMetadataName(nil, nil, "CPU metadata unavailable"); got != "CPU metadata unavailable" {
		t.Fatal("CPU failure used a fabricated core count or the wrong static reason", got)
	}
}

func TestAnalyticsMemoryLabelSeparatesUnavailableFromZeroUsage(t *testing.T) {
	for _, total := range []float64{0, -1} {
		if got := analyticsMemoryLabel(total, 0, 0); got != "Memory metadata unavailable" {
			t.Fatal("failed native metadata was presented as a measured zero", got)
		}
	}
	got := analyticsMemoryLabel(16, 0, 16)
	for _, observed := range []string{"16.0 GB Total", "0% Used", "(16.0 GB Free)"} {
		if !strings.Contains(got, observed) {
			t.Fatal("valid zero usage or reported memory values were discarded", got)
		}
	}
	if strings.Contains(strings.ToLower(got), "unavailable") || strings.Contains(strings.ToLower(got), "stable") {
		t.Fatal("metadata label confused valid zero usage with unavailable/stability", got)
	}
	if got := analyticsMemoryLabel(8, 100, 0); !strings.Contains(got, "100% Used (0.0 GB Free)") {
		t.Fatal("zero free memory was discarded despite a valid total", got)
	}
}

func TestAnalyticsOllamaLabelSeparatesExecutableInventoryFromReadiness(t *testing.T) {
	const privateModel = "synthetic-private-model-name"
	for _, tc := range []struct {
		name   string
		found  bool
		models []string
		want   string
	}{
		{"not found in checked paths", false, nil, "Ollama executable not found in checked paths"},
		{"contradictory stale list does not establish executable", false, []string{privateModel}, "Ollama executable not found in checked paths"},
		{"failed enumeration remains unknown", true, nil, "Ollama executable found; model metadata unavailable"},
		{"empty enumeration remains unknown", true, []string{}, "Ollama executable found; model metadata unavailable"},
		{"listed model is metadata only", true, []string{privateModel}, "Ollama metadata lists 1 model(s); inference unverified"},
		{"multiple metadata entries", true, []string{privateModel, "fixture-model-two"}, "Ollama metadata lists 2 model(s); inference unverified"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := analyticsOllamaLabel(tc.found, tc.models)
			if got != tc.want || strings.Contains(got, privateModel) {
				t.Fatal("executable/model inventory became readiness or exposed model names", got)
			}
			lower := strings.ToLower(got)
			for _, unsupported := range []string{"not installed", "uninstalled", "loaded", "gpu", "cuda", "inference succeeded", "ready"} {
				if strings.Contains(lower, unsupported) {
					t.Fatal("metadata label asserted an unobserved execution detail", got)
				}
			}
		})
	}
}
