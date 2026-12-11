// Minimal starter: the shared host owns TLS, pairing, grants, discovery and reads.
package main

import (
	"fmt"
	"nearmitra-windows-app/internal/adapterhost"
	"nearmitra-windows-app/internal/extensions"
	"os"
)

func main() {
	if err := adapterhost.Run("NearMitraLabJob", "127.0.0.1:43919", func(o adapterhost.Options) (extensions.AdapterDefinition, error) {
		if o.CompositeProfile != "" {
			return extensions.AdapterDefinition{}, fmt.Errorf("--composite-profile is only supported by the numeric simulator host")
		}
		if o.HTTPProfile != "" {
			return extensions.AdapterDefinition{}, fmt.Errorf("--http-profile is only supported by the numeric simulator host")
		}
		if o.Mode != "online" {
			return extensions.AdapterDefinition{}, fmt.Errorf("--mode is a temperature simulator option; Lab Job Status uses the configured file")
		}
		return extensions.NewJobFileAdapter(o.StatusFile)
	}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
