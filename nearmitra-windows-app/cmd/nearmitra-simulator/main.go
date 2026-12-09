package main

import (
	"fmt"
	"nearmitra-windows-app/internal/adapterhost"
	"nearmitra-windows-app/internal/extensions"
	"os"
)

func main() {
	if err := adapterhost.Run("NearMitraSimulator", "127.0.0.1:43917", func(o adapterhost.Options) (extensions.AdapterDefinition, error) {
		if o.StatusFile != "" {
			return extensions.AdapterDefinition{}, fmt.Errorf("--status-file is only supported by the Lab Job Status adapter")
		}
		return extensions.TemperatureAdapter(o.Mode)
	}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
