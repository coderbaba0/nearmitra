package audioipc

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	winio "github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

func testIdentity(t *testing.T) (string, string) {
	t.Helper()
	sid, err := identity()
	if err != nil {
		t.Fatal(err)
	}
	return sid, pipePath(sid) + fmt.Sprintf(".test.%d", time.Now().UnixNano())
}

func TestPipeSnapshotsAndActualUserACL(t *testing.T) {
	sid, path := testIdentity(t)
	var state State
	listener, err := listenAt(path, sid, state.Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx := context.Background()
	if got := readAt(ctx, path, sid); !got.Available || got.Active || got.Session != nil {
		t.Fatalf("idle: %+v", got)
	}
	token := state.Start("endpoint", time.Now())
	if got := readAt(ctx, path, sid); !got.Active || got.Session.Activity != Unknown || got.Session.LatestTransitionAt != nil {
		t.Fatalf("before classification: %+v", got)
	}
	for _, signal := range []Signal{Active, Quiet} {
		state.Transition(token, signal, time.Now())
		got := readAt(ctx, path, sid)
		if !got.Available || got.Session.Activity != signal || got.Session.LatestTransitionAt == nil {
			t.Fatalf("transition: %+v", got)
		}
	}
	state.End(token)
	if got := readAt(ctx, path, sid); !got.Available || got.Active || got.Session != nil {
		t.Fatalf("cleanup: %+v", got)
	}
	state.Start("endpoint", time.Now())
	if got := readAt(ctx, path, sid); got.Session.Activity != Unknown || got.Session.LatestTransitionAt != nil {
		t.Fatalf("new same-endpoint session inherited data: %+v", got)
	}
	conn, err := winio.DialPipeContext(ctx, path)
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
		t.Fatalf("pipe ACL is not exclusively current-user/local: %s", text)
	}
	if got := readAt(ctx, path, "S-1-5-18"); got.Available {
		t.Fatal("client accepted an unexpected pipe owner")
	}
	t.Logf("actual Windows pipe security descriptor: %s", text)
}

func TestUnavailableAndBoundedInvalidPipeResponses(t *testing.T) {
	sid, path := testIdentity(t)
	if got := readAt(context.Background(), path, sid); got.Available || got.Reason == "" {
		t.Fatalf("closed desktop: %+v", got)
	}
	for _, scenario := range []string{"invalid", "oversized", "timeout", "version"} {
		t.Run(scenario, func(t *testing.T) {
			_, path := testIdentity(t)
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
				conn.SetDeadline(time.Now().Add(time.Second))
				switch scenario {
				case "invalid":
					fmt.Fprint(conn, "invalid")
				case "oversized":
					fmt.Fprint(conn, strings.Repeat("x", maximumSnapshot+1))
				case "version":
					fmt.Fprint(conn, `{"version":2,"available":true}`)
				case "timeout":
					var b [1]byte
					conn.Read(b[:])
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			defer cancel()
			got := readAt(ctx, path, sid)
			if got.Available || got.Reason == "" {
				t.Fatalf("bad IPC trusted: %+v", got)
			}
			<-done
		})
	}
}

func TestStateTokensAndConcurrentSnapshots(t *testing.T) {
	var state State
	first := state.Start("same", time.Now())
	if state.Start("busy", time.Now()) != 0 || state.Snapshot().Session.EndpointID != "same" {
		t.Fatal("busy attempt overwrote session")
	}
	state.End(first)
	second := state.Start("same", time.Now())
	state.Transition(first, Active, time.Now())
	state.End(first)
	if snapshot := state.Snapshot(); !snapshot.Active || snapshot.Session.Activity != Unknown {
		t.Fatal("old session overwrote new one")
	}
	var workers sync.WaitGroup
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for n := 0; n < 1000; n++ {
				s := state.Snapshot()
				if !validSnapshot(s) {
					t.Error("incoherent snapshot")
					return
				}
				s.Session.EndpointID = "caller mutation"
			}
		}()
	}
	for i := 0; i < 1000; i++ {
		state.Transition(second, Quiet, time.Now())
		state.Transition(second, Active, time.Now())
	}
	workers.Wait()
	if state.Snapshot().Session.EndpointID != "same" {
		t.Fatal("snapshot leaked mutable state")
	}
}
