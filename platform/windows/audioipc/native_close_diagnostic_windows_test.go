package audioipc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	winio "github.com/Microsoft/go-winio"
)

// This proxy observes the existing native listener. It does not replace native
// acceptance, cancellation, closure or the snapshot owner's drain policy.
type nativeCloseDiagnosticListener struct {
	net.Listener
	acceptEntered  atomic.Int32
	acceptReturned atomic.Int32
	closeEntered   atomic.Int32
	closeReturned  atomic.Int32
	mu             sync.Mutex
	events         []nativeCloseDiagnosticEvent
}

type nativeCloseDiagnosticEvent struct {
	Phase          string `json:"phase"`
	ErrorType      string `json:"errorType,omitempty"`
	Errno          uint32 `json:"errno,omitempty"`
	ListenerClosed bool   `json:"listenerClosed,omitempty"`
	FileClosed     bool   `json:"fileClosed,omitempty"`
}

func nativeCloseDiagnosticError(phase string, err error) nativeCloseDiagnosticEvent {
	event := nativeCloseDiagnosticEvent{Phase: phase}
	if err != nil {
		event.ErrorType = fmt.Sprintf("%T", err)
		var errno syscall.Errno
		if errors.As(err, &errno) {
			event.Errno = uint32(errno)
		}
		event.ListenerClosed = errors.Is(err, winio.ErrPipeListenerClosed)
		event.FileClosed = errors.Is(err, winio.ErrFileClosed)
	}
	return event
}

func (l *nativeCloseDiagnosticListener) record(phase string, err error) {
	event := nativeCloseDiagnosticError(phase, err)
	l.mu.Lock()
	if len(l.events) < 16 {
		l.events = append(l.events, event)
	}
	l.mu.Unlock()
}

func (l *nativeCloseDiagnosticListener) Accept() (net.Conn, error) {
	l.acceptEntered.Add(1)
	l.record("accept-enter", nil)
	conn, err := l.Listener.Accept()
	l.record("accept-return", err)
	l.acceptReturned.Add(1)
	return conn, err
}

func (l *nativeCloseDiagnosticListener) Close() error {
	l.closeEntered.Add(1)
	l.record("close-enter", nil)
	err := l.Listener.Close()
	l.record("close-return", err)
	l.closeReturned.Add(1)
	return err
}

func nativeCloseDiagnosticClosed(done <-chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}

func (l *nativeCloseDiagnosticListener) observation(owner *snapshotListener, round int, scenario string, callbacks uint32) string {
	l.mu.Lock()
	events := append([]nativeCloseDiagnosticEvent(nil), l.events...)
	l.mu.Unlock()
	value := struct {
		Round          int                          `json:"round"`
		Scenario       string                       `json:"scenario"`
		AcceptEntered  int32                        `json:"acceptEntered"`
		AcceptReturned int32                        `json:"acceptReturned"`
		CloseEntered   int32                        `json:"closeEntered"`
		CloseReturned  int32                        `json:"closeReturned"`
		AcceptDone     bool                         `json:"acceptDone"`
		Drained        bool                         `json:"drained"`
		Callbacks      uint32                       `json:"callbacks"`
		Events         []nativeCloseDiagnosticEvent `json:"events"`
	}{round, scenario, l.acceptEntered.Load(), l.acceptReturned.Load(), l.closeEntered.Load(), l.closeReturned.Load(),
		nativeCloseDiagnosticClosed(owner.acceptDone), nativeCloseDiagnosticClosed(owner.drained), callbacks, events}
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

// Keep each actual native owner's original two-second IPC shutdown observation
// budget. A pending native Close is a failure and retains its goroutine/owner;
// this diagnostic never retries Close or substitutes a timeout for completion.
func TestSnapshotListenerNativeImmediateReadCloseDiagnostics(t *testing.T) {
	const rounds = 128
	for round := 0; round < rounds; round++ {
		for _, scenario := range []string{"available_invalid", "unavailable_with_ticket", "unavailable_valid"} {
			sid, path := uiBootstrapTestPath(t)
			var proxy *nativeCloseDiagnosticListener
			var callbacks atomic.Uint32
			owner, err := startSnapshotListener(context.Background(), func() (net.Listener, error) {
				raw, listenErr := listenSnapshotPipe(path, sid)
				if raw == nil {
					return nil, listenErr
				}
				proxy = &nativeCloseDiagnosticListener{Listener: raw}
				return proxy, listenErr
			}, func() any {
				callbacks.Add(1)
				value := uiBootstrapFixture(time.Now())
				switch scenario {
				case "available_invalid":
					value.Origin = "http://192.0.2.4:43880"
				case "unavailable_with_ticket":
					value.Available, value.Reason = false, "not ready"
				case "unavailable_valid":
					value = unavailableUIBootstrap("The desktop UI is not ready.")
				}
				if !validUIBootstrap(value, time.Now()) {
					return unavailableUIBootstrap("The desktop UI attachment is unavailable or invalid.")
				}
				return value
			})
			if err != nil || owner == nil || proxy == nil {
				t.Fatalf("native diagnostic startup failed: %+v", nativeCloseDiagnosticError("listen", err))
			}
			data, reason := readJSONAt(context.Background(), path, sid, maximumSnapshot)
			var value UIBootstrap
			valid := reason == "" && json.Unmarshal(data, &value) == nil && !value.Available && value.Reason != "" && value.Origin == "" && value.Ticket == "" && value.ExpiresAt.IsZero()
			stop, cancelStop := context.WithTimeout(context.Background(), ipcTimeout)
			closeErr := owner.Shutdown(stop)
			cancelStop()
			if closeErr != nil {
				// The fixture is failed, not cleaned up. Its owned test process
				// must retain/report native pending work until process exit.
				stack := make([]byte, 8*1024)
				n := runtime.Stack(stack, true)
				t.Logf("native close diagnostic: %s", proxy.observation(owner, round, scenario, callbacks.Load()))
				t.Logf("native close diagnostic stack:\n%s", stack[:n])
				t.Fatalf("actual native shutdown did not complete: %+v", nativeCloseDiagnosticError("shutdown", closeErr))
			}
			if !valid || callbacks.Load() != 1 || proxy.closeEntered.Load() != 1 || proxy.closeReturned.Load() != 1 || !nativeCloseDiagnosticClosed(owner.acceptDone) || !nativeCloseDiagnosticClosed(owner.drained) {
				t.Fatalf("native diagnostic lost response or actual cleanup: %s", proxy.observation(owner, round, scenario, callbacks.Load()))
			}
		}
	}
	t.Logf("native close diagnostic completed: rounds=%d scenarios=3 actual_native_owners=%d", rounds, rounds*3)
}
