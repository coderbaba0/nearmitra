// NearMitra-Core is the independent per-user Windows resource composition.
// It uses the same ResourceHost, catalog and authenticated CLI implementation as
// the existing desktop entry; it links no desktop, transfer or WAN packages.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"

	"nearmitra-windows-app/integrations/cli/runtimeclient"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/runtime/extensions"
	"nearmitra-windows-app/runtime/resourcehost"
	"nearmitra-windows-app/runtime/runtimeoptions"
)

type coreHost interface {
	SetShutdownRequest(func())
	Run(context.Context) error
}

// Dependencies adapt the one real composition. They introduce no alternate
// authority, provider registry, stores, policy or public configuration surface.
type dependencies struct {
	bootstrap func(context.Context) audioipc.UIBootstrap
	profiles  func([]string, []string) (*extensions.LocalAdapterCatalog, error)
	newHost   func(*extensions.LocalAdapterCatalog) (coreHost, error)
	command   func(context.Context, string, *extensions.ExternalSelection, io.Writer, io.Writer) int
}

func defaults() dependencies {
	return dependencies{
		bootstrap: audioipc.ReadUIBootstrap,
		profiles:  extensions.LoadLocalAdapterCatalog,
		newHost: func(catalog *extensions.LocalAdapterCatalog) (coreHost, error) {
			return resourcehost.New(catalog)
		},
		command: runtimeclient.Run,
	}
}

func main() {
	log.SetOutput(os.Stderr)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr, defaults())
	cancel()
	os.Exit(code)
}

// An empty invocation is headless. The exact existing runtime/profile parsers
// reject unrelated desktop/control flags before IPC, settings or construction.
func run(ctx context.Context, args []string, out, diagnostics io.Writer, deps dependencies) (code int) {
	options, err := runtimeoptions.ParseRuntime(args)
	if err == nil && options.Command == "" && !options.Headless {
		args = append([]string{"--headless"}, args...)
		options, err = runtimeoptions.ParseRuntime(args)
	}
	if err != nil {
		fmt.Fprintln(diagnostics, err)
		return 2
	}
	if ctx == nil {
		fmt.Fprintln(diagnostics, "Resource-only runtime requires a context.")
		return 1
	}
	if options.Command != "" {
		return deps.command(ctx, options.Command, options.Selection, out, diagnostics)
	}
	httpProfiles, composites, err := runtimeoptions.ParseExternalProfiles(args)
	if err != nil {
		fmt.Fprintln(diagnostics, err)
		return 2
	}
	if err := ctx.Err(); err != nil {
		return 0
	}
	if deps.bootstrap(ctx).Available {
		fmt.Fprintln(diagnostics, "NearMitra is already running; no new resource runtime was started.")
		return 1
	}
	catalog, err := deps.profiles(httpProfiles, composites)
	if err != nil {
		fmt.Fprintln(diagnostics, "External profiles could not be loaded; resource-only startup refused.")
		return 2
	}
	host, err := deps.newHost(catalog)
	if err != nil {
		fmt.Fprintln(diagnostics, "Resource-only runtime composition failed; no other providers were initialized.")
		return 1
	}
	root, stop := context.WithCancel(ctx)
	defer stop()
	host.SetShutdownRequest(stop)
	// Only pure root cancellation is clean. A joined cleanup error must remain
	// a failed run, even when it also contains context.Canceled.
	if err := host.Run(root); err != nil && err != context.Canceled {
		fmt.Fprintln(diagnostics, "Resource-only runtime failed or cleanup remains pending.")
		return 1
	}
	return 0
}
