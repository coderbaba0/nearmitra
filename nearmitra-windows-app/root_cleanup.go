package main

import (
	"context"
	"time"
)

// Signal every root sibling before joining any individual owner, including on
// partial startup failure. The existing owners retain actual native completion;
// each existing two-second caller budget is not a forced-stop guarantee.
func stopRootOwner(cancelRoot context.CancelFunc, stop func(context.Context) error) error {
	cancelRoot()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return stop(ctx)
}
