// NearMitra Home developer preview. This entry does not run desktop providers.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"nearmitra-windows-app/apps/windows/internal/ui"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if err := ui.RunHomePreview(ctx); err != nil && err != context.Canceled {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
