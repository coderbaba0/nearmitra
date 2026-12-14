package audioipc

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	winio "github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

func uiBootstrapFixture(now time.Time) UIBootstrap {
	return UIBootstrap{Version: 1, Available: true, Origin: "http://127.0.0.1:43880", Ticket: strings.Repeat("a", 64), ExpiresAt: now.Add(30 * time.Second)}
}

func uiBootstrapTestPath(t *testing.T) (string, string) {
	t.Helper()
	sid, err := identity()
	if err != nil {
		t.Fatal(err)
	}
	return sid, uiBootstrapPipePath(sid) + fmt.Sprintf(".test.%d", time.Now().UnixNano())
}

func TestUIBootstrapMetadataValidation(t *testing.T) {
	now := time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC)
	if !validUIBootstrap(uiBootstrapFixture(now), now) || !validUIBootstrap(unavailableUIBootstrap("The desktop app is closed."), now) {
		t.Fatal("valid bootstrap metadata rejected")
	}
	for _, port := range []string{"1", "65535"} {
		v := uiBootstrapFixture(now)
		v.Origin = "http://127.0.0.1:" + port
		if !validUIBootstrap(v, now) {
			t.Fatal("valid boundary port rejected", port)
		}
	}
	for _, origin := range []string{
		"https://127.0.0.1:43880", "http://localhost:43880", "http://127.0.0.2:43880", "http://[::1]:43880", "http://192.0.2.4:43880",
		"http://127.0.0.1", "http://127.0.0.1:0", "http://127.0.0.1:65536", "http://127.0.0.1:043880", "http://127.0.0.1:+43880",
		"http://127.0.0.1:43880/", "http://127.0.0.1:43880/path", "http://user@127.0.0.1:43880", "http:127.0.0.1:43880",
		"http://127.0.0.1:43880?", "http://127.0.0.1:43880?q=1", "http://127.0.0.1:43880#", "http://127.0.0.1:43880#f", "",
	} {
		t.Run("origin/"+origin, func(t *testing.T) {
			v := uiBootstrapFixture(now)
			v.Origin = origin
			if validUIBootstrap(v, now) {
				t.Fatal("noncanonical or nonlocal bootstrap origin accepted", origin)
			}
		})
	}
	tests := []struct {
		name   string
		change func(*UIBootstrap)
	}{
		{"version", func(v *UIBootstrap) { v.Version = 2 }},
		{"ticket_short", func(v *UIBootstrap) { v.Ticket = strings.Repeat("a", 63) }},
		{"ticket_long", func(v *UIBootstrap) { v.Ticket = strings.Repeat("a", 65) }},
		{"ticket_uppercase", func(v *UIBootstrap) { v.Ticket = strings.Repeat("A", 64) }},
		{"ticket_nonhex", func(v *UIBootstrap) { v.Ticket = strings.Repeat("g", 64) }},
		{"ticket_whitespace", func(v *UIBootstrap) { v.Ticket = strings.Repeat("a", 63) + " " }},
		{"expires_zero", func(v *UIBootstrap) { v.ExpiresAt = time.Time{} }},
		{"expires_now", func(v *UIBootstrap) { v.ExpiresAt = now }},
		{"expires_past", func(v *UIBootstrap) { v.ExpiresAt = now.Add(-time.Second) }},
		{"expires_unbounded", func(v *UIBootstrap) { v.ExpiresAt = now.Add(time.Minute + time.Nanosecond) }},
		{"available_with_reason", func(v *UIBootstrap) { v.Reason = "failure" }},
		{"unavailable_with_secrets", func(v *UIBootstrap) { v.Available = false; v.Reason = "closed" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := uiBootstrapFixture(now)
			tt.change(&v)
			if validUIBootstrap(v, now) {
				t.Fatal("invalid bootstrap metadata accepted", tt.name)
			}
		})
	}
	for _, v := range []UIBootstrap{
		{Version: 1}, {Version: 1, Reason: " "}, {Version: 1, Reason: strings.Repeat("x", 513)},
		{Version: 1, Reason: "closed", Ticket: strings.Repeat("a", 64)},
		{Version: 1, Reason: "closed", Origin: "http://127.0.0.1:43880"},
		{Version: 1, Reason: "closed", ExpiresAt: now.Add(time.Second)},
	} {
		if validUIBootstrap(v, now) {
			t.Fatal("unavailable result leaked attachment metadata or omitted reason")
		}
	}
}

func TestUIBootstrapSameUserPipeAndOnDemandTickets(t *testing.T) {
	sid, path := uiBootstrapTestPath(t)
	var callbacks atomic.Uint64
	listener, err := listenUIBootstrapAt(path, sid, func() UIBootstrap {
		v := uiBootstrapFixture(time.Now())
		v.Ticket = fmt.Sprintf("%064x", callbacks.Add(1))
		return v
	})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if callbacks.Load() != 0 {
		t.Fatal("starting bootstrap IPC invoked the attachment provider")
	}
	first := readUIBootstrapAt(context.Background(), path, sid)
	second := readUIBootstrapAt(context.Background(), path, sid)
	if !first.Available || !second.Available || first.Ticket == second.Ticket || callbacks.Load() != 2 {
		t.Fatal("explicit attachments did not receive independent provider tickets")
	}
	if !strings.HasPrefix(path, `\\.\pipe\NearMitra.UIBootstrap.v1.`+sid+".test.") || path == pipePath(sid) {
		t.Fatal("bootstrap reused a public resource snapshot pipe")
	}
	conn, err := winio.DialPipeContext(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	fd := conn.(interface{ Fd() uintptr }).Fd()
	sd, err := windows.GetSecurityInfo(windows.Handle(fd), windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	text := sd.String()
	if !strings.Contains(text, "D:P") || strings.Count(text, "(A;") != 1 || !strings.Contains(text, ";;;"+sid+")") || !(strings.Contains(text, "(D;;GA;;;NU)") || strings.Contains(text, "(D;;FA;;;NU)")) {
		t.Fatalf("bootstrap pipe lacks current-user-only/network-denied DACL: %s", text)
	}
	if err := verifyOwner(conn, sid); err != nil {
		t.Fatal("current user pipe owner rejected", err)
	}
	wrongOwner := "S-1-5-18"
	if sid == wrongOwner {
		wrongOwner = "S-1-5-19"
	}
	if got := readUIBootstrapAt(context.Background(), path, wrongOwner); got.Available || got.Reason == "" || got.Ticket != "" || got.Origin != "" {
		t.Fatal("bootstrap client accepted a different pipe owner or leaked its ticket")
	}
	t.Logf("actual bootstrap pipe security descriptor: %s", text)
}

func TestUIBootstrapInvalidProviderResultsAreSanitized(t *testing.T) {
	for _, scenario := range []string{"available_invalid", "unavailable_with_ticket", "unavailable_valid"} {
		t.Run(scenario, func(t *testing.T) {
			sid, path := uiBootstrapTestPath(t)
			listener, err := listenUIBootstrapAt(path, sid, func() UIBootstrap {
				v := uiBootstrapFixture(time.Now())
				switch scenario {
				case "available_invalid":
					v.Origin = "http://192.0.2.4:43880"
				case "unavailable_with_ticket":
					v.Available = false
					v.Reason = "not ready"
				case "unavailable_valid":
					return unavailableUIBootstrap("The desktop UI is not ready.")
				}
				return v
			})
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			data, reason := readJSONAt(context.Background(), path, sid, maximumSnapshot)
			if reason != "" {
				t.Fatal(reason)
			}
			var got UIBootstrap
			if json.Unmarshal(data, &got) != nil || got.Available || got.Reason == "" || got.Origin != "" || got.Ticket != "" || !got.ExpiresAt.IsZero() {
				t.Fatal("invalid callback output exposed a usable bootstrap")
			}
			if strings.Contains(string(data), strings.Repeat("a", 64)) {
				t.Fatal("invalid callback ticket leaked on the wire")
			}
		})
	}
	if _, err := listenUIBootstrapAt("unused", "unused", nil); err == nil {
		t.Fatal("nil attachment callback accepted")
	}
}

func TestUIBootstrapUnavailableAndBoundedWireResponses(t *testing.T) {
	sid, path := uiBootstrapTestPath(t)
	if got := readUIBootstrapAt(context.Background(), path, sid); got.Available || got.Reason == "" || got.Ticket != "" {
		t.Fatal("closed desktop did not return clear unavailable state")
	}
	for _, scenario := range []string{"invalid", "oversized", "timeout", "version", "extra_field", "trailing", "remote_origin", "expired", "unavailable_secret"} {
		t.Run(scenario, func(t *testing.T) {
			sid, path := uiBootstrapTestPath(t)
			listener, err := winio.ListenPipe(path, &winio.PipeConfig{SecurityDescriptor: pipeSecurity(sid)})
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			done := make(chan struct{})
			go func() {
				defer close(done)
				conn, err := listener.Accept()
				if err != nil {
					return
				}
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(time.Second))
				v := uiBootstrapFixture(time.Now())
				switch scenario {
				case "invalid":
					_, _ = fmt.Fprint(conn, "invalid")
				case "oversized":
					_, _ = fmt.Fprint(conn, strings.Repeat("x", maximumSnapshot+1))
				case "timeout":
					var b [1]byte
					_, _ = conn.Read(b[:])
				case "extra_field":
					data, _ := json.Marshal(v)
					_, _ = fmt.Fprint(conn, strings.TrimSuffix(string(data), "}")+`,"unexpected":"hidden"}`)
				case "trailing":
					_ = json.NewEncoder(conn).Encode(v)
					_, _ = fmt.Fprint(conn, `{}`)
				default:
					switch scenario {
					case "version":
						v.Version = 2
					case "remote_origin":
						v.Origin = "http://192.0.2.4:43880"
					case "expired":
						v.ExpiresAt = time.Now().Add(-time.Second)
					case "unavailable_secret":
						v.Available = false
						v.Reason = "closed"
					}
					_ = json.NewEncoder(conn).Encode(v)
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 75*time.Millisecond)
			defer cancel()
			started := time.Now()
			got := readUIBootstrapAt(ctx, path, sid)
			if got.Available || got.Reason == "" || got.Ticket != "" || got.Origin != "" || !got.ExpiresAt.IsZero() {
				t.Fatal("invalid IPC response was accepted or leaked attachment fields")
			}
			if time.Since(started) > time.Second {
				t.Fatal("caller cancellation did not bound bootstrap IPC")
			}
			<-done
		})
	}
}
