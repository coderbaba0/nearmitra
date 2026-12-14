package main

import (
	"context"
	"io"
	"net/http"

	"nearmitra-windows-app/integrations/cli/runtimeclient"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/protocols/runtimeapi"
)

var errRuntimeUnavailable = runtimeclient.ErrUnavailable

// The existing desktop/test seam adapts to the single shared CLI implementation.
type runtimeClient struct {
	bootstrap func(context.Context) audioipc.UIBootstrap
	origin    string
	client    *http.Client
}

func newRuntimeClient() *runtimeClient {
	ports := runtimeclient.DefaultPorts()
	return &runtimeClient{bootstrap: ports.Bootstrap, origin: ports.Origin, client: ports.HTTP}
}

func commandID() (string, error) { return runtimeclient.NewRequestID() }

func (c *runtimeClient) execute(ctx context.Context, request runtimeapi.Request) (runtimeapi.Response, error) {
	return runtimeclient.NewWithPorts(runtimeclient.Ports{Bootstrap: c.bootstrap, Origin: c.origin, HTTP: c.client}).Execute(ctx, request)
}

func runRuntimeCommand(ctx context.Context, options runtimeOptions, out, diagnostics io.Writer) int {
	return runtimeclient.Run(ctx, options.command, options.selection, out, diagnostics)
}

func commandSucceeded(status string) bool { return runtimeclient.CommandSucceeded(status) }
