package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/protocols/runtimeapi"
)

func TestRuntimeReviewMalformedRuntimeFlagsCannotSelectDesktop(t *testing.T) {
	for _, args := range [][]string{
		{"-headless"},
		{"---headless"},
		{"-headless=true"},
		{"-runtime-command=status"},
		{"---runtime-command=status"},
		{"-runtime-command", "status"},
		{"-runtime-typo"},
		{"-selection=untrusted"},
		{"---selection=untrusted"},
	} {
		if _, err := parseRuntimeOptions(args); err == nil {
			t.Errorf("malformed runtime namespace fell through to desktop startup: %q", args)
		}
	}
}

func TestRuntimeReviewRejectsJSONRedirectsAndErrorSuccessClaims(t *testing.T) {
	for _, scenario := range []struct {
		name   string
		code   int
		status string
	}{
		{"redirect_301", http.StatusMovedPermanently, "ok"},
		{"redirect_307", http.StatusTemporaryRedirect, "ok"},
		{"redirect_308", http.StatusPermanentRedirect, "failed"},
		{"unauthorized_success", http.StatusUnauthorized, "ok"},
		{"conflict_success", http.StatusConflict, "observed"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			var commands, detached, foreign atomic.Int32
			foreignServer := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { foreign.Add(1) }))
			defer foreignServer.Close()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/local/session" {
					_ = json.NewEncoder(w).Encode(map[string]any{"version": 1, "token": strings.Repeat("b", 64), "expires_at": time.Now().Add(30 * time.Second)})
					return
				}
				var request runtimeapi.Request
				if json.NewDecoder(r.Body).Decode(&request) != nil {
					t.Error("fixture received invalid command")
					return
				}
				reply := runtimeapi.Response{Version: 1, RequestID: request.RequestID, Mode: "headless", Status: "detached", Reason: "fixture"}
				if request.Operation == "detach" {
					detached.Add(1)
				} else {
					commands.Add(1)
					w.Header().Set("Location", foreignServer.URL)
					w.WriteHeader(scenario.code)
					reply.Status = scenario.status
				}
				_ = json.NewEncoder(w).Encode(reply)
			}))
			defer server.Close()
			client := newRuntimeClient()
			client.origin = server.URL
			client.bootstrap = func(context.Context) audioipc.UIBootstrap {
				return audioipc.UIBootstrap{Version: 1, Available: true, Origin: server.URL, Ticket: strings.Repeat("a", 64), ExpiresAt: time.Now().Add(20 * time.Second)}
			}
			id, err := commandID()
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.execute(context.Background(), runtimeapi.Request{Version: 1, RequestID: id, Operation: "status"})
			if err == nil {
				t.Error("redirect or HTTP error was accepted as a valid command result")
			}
			if commands.Load() != 1 || detached.Load() != 1 || foreign.Load() != 0 {
				t.Fatalf("command boundary/retry/detach changed: commands=%d detach=%d foreign=%d", commands.Load(), detached.Load(), foreign.Load())
			}
		})
	}
}
