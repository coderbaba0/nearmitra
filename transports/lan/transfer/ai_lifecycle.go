package transfer

import (
	"context"
	"net"
	"sync"
	"time"
)

// A response owns both helpers. Close unblocks the monitor before Wait; the
// admitted handler (and its capacity) remain retained until these really return.
func startTransferAIChildren(ctx context.Context, cancel context.CancelFunc, conn net.Conn, send func(map[string]interface{}) error, interval time.Duration) func() {
	if interval <= 0 {
		interval = 10 * time.Second
	}
	var children sync.WaitGroup
	children.Add(2)
	go func() {
		defer children.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if ctx.Err() != nil {
					return
				}
				if send(map[string]interface{}{"type": "ai_stream", "status": "loading", "done": false}) != nil {
					cancel()
					return
				}
			}
		}
	}()
	go func() { defer children.Done(); var one [1]byte; _, _ = conn.Read(one[:]); cancel() }()
	return func() { cancel(); _ = conn.Close(); children.Wait() }
}
