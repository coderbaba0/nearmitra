package ui

import (
	"fmt"
	"strings"
)

// Legacy analytics shows reported metadata only. These labels never establish
// GPU API support, physical core count, model loading or successful inference.
func analyticsMetadataName(output []byte, err error, unknown string) string {
	if err != nil {
		return unknown
	}
	name := strings.TrimSpace(string(output))
	if name == "" {
		return unknown
	}
	return name
}

func analyticsMemoryLabel(totalGB float64, usedPct int, freeGB float64) string {
	if totalGB <= 0 {
		return "Memory metadata unavailable"
	}
	return fmt.Sprintf("%.1f GB Total • %d%% Used (%.1f GB Free)", totalGB, usedPct, freeGB)
}

func analyticsOllamaLabel(executableFound bool, models []string) string {
	if !executableFound {
		return "Ollama executable not found in checked paths"
	}
	if len(models) == 0 {
		// The legacy helper returns the same empty list for failed and empty
		// enumeration. Neither case establishes loaded-model state or readiness.
		return "Ollama executable found; model metadata unavailable"
	}
	return fmt.Sprintf("Ollama metadata lists %d model(s); inference unverified", len(models))
}
