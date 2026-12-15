package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/protocols/runtimeapi"
)

func TestRuntimeClientTwoClientsDetachAndNoResourceRetry(t *testing.T) {
	var mu sync.Mutex
	attached, detached, commands, active := 0, 0, 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path == "/api/local/session" {
			var input map[string]string
			_ = json.NewDecoder(r.Body).Decode(&input)
			if input["purpose"] != "command" {
				t.Error("not command-scoped")
			}
			attached++
			active++
			_ = json.NewEncoder(w).Encode(map[string]any{"version": 1, "token": strings.Repeat("b", 64), "expires_at": time.Now().Add(30 * time.Second)})
			return
		}
		if r.Header.Get(runtimeapi.SessionHeader) != strings.Repeat("b", 64) {
			t.Error("missing bearer")
		}
		var request runtimeapi.Request
		_ = json.NewDecoder(r.Body).Decode(&request)
		status := "ok"
		if request.Operation == "detach" {
			active--
			detached++
			status = "detached"
		} else {
			commands++
		}
		if request.Operation == "read_selected" {
			w.WriteHeader(409)
			status = "approval_required"
		}
		_ = json.NewEncoder(w).Encode(runtimeapi.Response{Version: 1, RequestID: request.RequestID, Mode: "headless", Status: status, Reason: "fixture"})
	}))
	defer server.Close()
	newClient := func() *runtimeClient {
		c := newRuntimeClient()
		c.origin = server.URL
		c.bootstrap = func(context.Context) audioipc.UIBootstrap {
			return audioipc.UIBootstrap{Version: 1, Available: true, Origin: server.URL, Ticket: strings.Repeat("a", 64), ExpiresAt: time.Now().Add(20 * time.Second)}
		}
		return c
	}
	var wg sync.WaitGroup
	for worker := 0; worker < 2; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := newClient()
			for i := 0; i < 65; i++ {
				id, _ := commandID()
				if _, err := c.execute(context.Background(), runtimeapi.Request{Version: 1, RequestID: id, Operation: "read_cached"}); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	wg.Wait()
	if attached != 130 || detached != 130 || commands != 130 || active != 0 {
		t.Fatalf("attached=%d detached=%d commands=%d active=%d", attached, detached, commands, active)
	}
}

func TestRuntimeClientUnavailableAndBoundaryFailures(t *testing.T) {
	for _, scenario := range []string{"unavailable", "foreign_origin", "expired", "redirect", "malformed_command", "timeout"} {
		t.Run(scenario, func(t *testing.T) {
			calls, detached, foreign := 0, 0, 0
			foreignServer := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { foreign++ }))
			defer foreignServer.Close()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if scenario == "redirect" {
					http.Redirect(w, r, foreignServer.URL, 307)
					return
				}
				if r.URL.Path == "/api/local/session" {
					_ = json.NewEncoder(w).Encode(map[string]any{"version": 1, "token": strings.Repeat("b", 64), "expires_at": time.Now().Add(30 * time.Second)})
					return
				}
				var request runtimeapi.Request
				_ = json.NewDecoder(r.Body).Decode(&request)
				if request.Operation == "detach" {
					detached++
					_ = json.NewEncoder(w).Encode(runtimeapi.Response{Version: 1})
					return
				}
				if scenario == "timeout" {
					<-r.Context().Done()
					return
				}
				_, _ = w.Write([]byte(`{"malformed":true}`))
			}))
			defer server.Close()
			c := newRuntimeClient()
			c.origin = server.URL
			c.bootstrap = func(context.Context) audioipc.UIBootstrap {
				b := audioipc.UIBootstrap{Version: 1, Available: scenario != "unavailable", Origin: server.URL, Ticket: strings.Repeat("a", 64), ExpiresAt: time.Now().Add(20 * time.Second)}
				if scenario == "foreign_origin" {
					b.Origin = foreignServer.URL
				}
				if scenario == "expired" {
					b.ExpiresAt = time.Now().Add(-time.Second)
				}
				return b
			}
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			id, _ := commandID()
			if _, err := c.execute(ctx, runtimeapi.Request{Version: 1, RequestID: id, Operation: "status"}); err == nil {
				t.Fatal("accepted failure")
			}
			if foreign != 0 {
				t.Fatal("followed foreign redirect")
			}
			if scenario == "malformed_command" || scenario == "timeout" {
				if calls != 3 || detached != 1 {
					t.Fatalf("command retry/leaked session: calls%d detach%d", calls, detached)
				}
			} else if scenario == "redirect" {
				if calls != 1 {
					t.Fatal(calls)
				}
			} else if calls != 0 {
				t.Fatal("contacted invalid bootstrap")
			}
		})
	}
}

func TestRuntimeClientRejectsInputBeforeIPC(t *testing.T) {
	c := newRuntimeClient()
	c.bootstrap = func(context.Context) audioipc.UIBootstrap {
		t.Fatal("invalid input opened IPC")
		return audioipc.UIBootstrap{}
	}
	if _, err := c.execute(context.Background(), runtimeapi.Request{Version: 1, RequestID: "bad", Operation: "status"}); err == nil {
		t.Fatal("accepted")
	}
}
