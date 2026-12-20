package wan

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestWANIncomingProjectionStableRequestAndRetirement(t *testing.T) {
	var mu sync.Mutex
	body := `{"fixture-request":{"status":"pending","fromDeviceId":"fixture-sender","fromDeviceName":"Fixture laptop","fromPlatform":"windows","toDeviceId":"fixture-pc","isDirectRadar":true}}`
	ws, _, _ := wanFixture(t, true, func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		defer mu.Unlock()
		if strings.Contains(r.URL.Path, "/pairRequests/") {
			return wanResponse(body), nil
		}
		return wanResponse("null"), nil
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer wanStop(t, h)
	ws.pollIncomingRequests()
	ws.mu.RLock()
	first := *ws.pendingRequests["fixture-request"]
	ws.mu.RUnlock()
	time.Sleep(time.Millisecond)
	ws.pollIncomingRequests()
	ws.mu.RLock()
	second := *ws.pendingRequests["fixture-request"]
	ws.mu.RUnlock()
	if !first.CreatedAt.Equal(second.CreatedAt) {
		t.Error("unchanged request timestamp replaced on each poll; live review would retire")
	}
	mu.Lock()
	body = "null"
	mu.Unlock()
	ws.pollIncomingRequests()
	ws.mu.RLock()
	count := len(ws.pendingRequests)
	ws.mu.RUnlock()
	if count != 0 {
		t.Fatal("removed backend request retained as actionable pending consent")
	}
}
