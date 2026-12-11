package main

import (
	"fmt"
	"nearmitra-windows-app/internal/adapterhost"
	"nearmitra-windows-app/internal/extensions"
	"os"
)

func main() {
	if err := adapterhost.Run("NearMitraSimulator", "127.0.0.1:43917", simulatorDefinition); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func simulatorDefinition(o adapterhost.Options) (extensions.AdapterDefinition, error) {
	if o.CompositeProfile != "" {
		if o.HTTPProfile != "" || o.StatusFile != "" || o.Mode != "online" {
			return extensions.AdapterDefinition{}, fmt.Errorf("--composite-profile requires online mode and cannot be combined with HTTP or status-file options")
		}
		return extensions.NewCachedCompositeAdapterFile(o.CompositeProfile, adapterhost.ReadCachedWorkspaceCapabilities)
	}
	if o.StatusFile != "" {
		return extensions.AdapterDefinition{}, fmt.Errorf("--status-file is only supported by the Lab Job Status adapter")
	}
	if o.HTTPProfile != "" {
		if o.Mode != "online" {
			return extensions.AdapterDefinition{}, fmt.Errorf("--http-profile cannot be combined with simulator failure modes")
		}
		return extensions.NewHTTPProfileAdapterFile(o.HTTPProfile)
	}
	return extensions.TemperatureAdapter(o.Mode)
}
