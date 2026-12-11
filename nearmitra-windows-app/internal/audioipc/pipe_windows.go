package audioipc

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"time"

	winio "github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

const ipcTimeout = 2 * time.Second
const maximumSnapshot = 4096

func identity() (string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	return user.User.Sid.String(), nil
}

func pipePath(sid string) string { return `\\.\pipe\NearMitra.AudioActivity.v1.` + sid }
func pipeSecurity(sid string) string {
	return "O:" + sid + "G:" + sid + "D:P(D;;GA;;;NU)(A;;GA;;;" + sid + ")"
}

// Listen publishes one small snapshot then closes each connection. go-winio
// v0.6.2 sets FILE_PIPE_REJECT_REMOTE_CLIENTS. The protected DACL additionally
// denies network logons and grants only the current process user's SID.
func Listen(snapshot func() Snapshot) (net.Listener, error) {
	return ListenContext(context.Background(), snapshot)
}

// ListenContext retains accepted work until it has actually finished. Parent
// cancellation stops ingress and closes accepted connections without invoking
// the snapshot callback.
func ListenContext(ctx context.Context, snapshot func() Snapshot) (net.Listener, error) {
	if err := snapshotListenerContextError(ctx); err != nil {
		return nil, err
	}
	if snapshot == nil {
		return nil, errSnapshotListenerStart
	}
	sid, err := identity()
	if err != nil {
		return nil, err
	}
	return listenJSONAtContext(ctx, pipePath(sid), sid, func() any { return snapshot() })
}

func listenAt(path, sid string, snapshot func() Snapshot) (net.Listener, error) {
	return listenJSONAt(path, sid, func() any { return snapshot() })
}

func listenJSONAt(path, sid string, snapshot func() any) (net.Listener, error) {
	return listenJSONAtContext(context.Background(), path, sid, snapshot)
}

func listenJSONAtContext(ctx context.Context, path, sid string, snapshot func() any) (net.Listener, error) {
	owner, err := startSnapshotListener(ctx, func() (net.Listener, error) {
		return winio.ListenPipe(path, &winio.PipeConfig{SecurityDescriptor: pipeSecurity(sid), InputBufferSize: maximumSnapshot, OutputBufferSize: maximumSnapshot})
	}, snapshot)
	if owner == nil {
		return nil, err
	}
	return owner, err
}

// Read never starts the desktop. It queries only a local SID-scoped pipe and
// verifies its owner before accepting any bytes (rather than trusting its name).
func Read(ctx context.Context) Snapshot {
	sid, err := identity()
	if err != nil {
		return unavailable("The current Windows user could not be identified.")
	}
	return readAt(ctx, pipePath(sid), sid)
}

func readAt(ctx context.Context, path, sid string) Snapshot {
	data, reason := readJSONAt(ctx, path, sid, maximumSnapshot)
	if reason != "" {
		return unavailable(reason)
	}
	var result Snapshot
	if json.Unmarshal(data, &result) != nil || !validSnapshot(result) {
		return unavailable("The desktop returned an invalid or unsupported audio snapshot.")
	}
	return result
}

func readJSONAt(ctx context.Context, path, sid string, limit int) ([]byte, string) {
	ctx, cancel := context.WithTimeout(ctx, ipcTimeout)
	defer cancel()
	conn, err := winio.DialPipeContext(ctx, path)
	if err != nil {
		return nil, "The desktop observation is unavailable: the app is closed, unreachable, or access was denied."
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	conn.SetDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	if err := verifyOwner(conn, sid); err != nil {
		return nil, "The desktop pipe owner could not be verified as the current Windows user."
	}
	data, err := io.ReadAll(io.LimitReader(conn, int64(limit+1)))
	if err != nil || len(data) > limit {
		return nil, "The desktop snapshot could not be read within its size/time limit."
	}
	return data, ""
}

// Workspace snapshots reuse the identical user ACL, owner check, remote-client
// rejection and timeout on a separate versioned pipe. Audio v1 is unchanged.
func ListenResourceWorkspace(snapshot func() any) (net.Listener, error) {
	return ListenResourceWorkspaceContext(context.Background(), snapshot)
}

func ListenResourceWorkspaceContext(ctx context.Context, snapshot func() any) (net.Listener, error) {
	if err := snapshotListenerContextError(ctx); err != nil {
		return nil, err
	}
	sid, err := identity()
	if err != nil {
		return nil, err
	}
	return listenJSONAtContext(ctx, `\\.\pipe\NearMitra.ResourceWorkspace.v1.`+sid, sid, snapshot)
}
func ReadResourceWorkspace(ctx context.Context) ([]byte, string) {
	sid, err := identity()
	if err != nil {
		return nil, "The current Windows user could not be identified."
	}
	return readJSONAt(ctx, `\\.\pipe\NearMitra.ResourceWorkspace.v1.`+sid, sid, 16384)
}

func ListenReplayResult(snapshot func() ReplaySnapshot) (net.Listener, error) {
	return ListenReplayResultContext(context.Background(), snapshot)
}

func ListenReplayResultContext(ctx context.Context, snapshot func() ReplaySnapshot) (net.Listener, error) {
	if err := snapshotListenerContextError(ctx); err != nil {
		return nil, err
	}
	if snapshot == nil {
		return nil, errSnapshotListenerStart
	}
	sid, err := identity()
	if err != nil {
		return nil, err
	}
	return listenJSONAtContext(ctx, `\\.\pipe\NearMitra.ReplayResult.v1.`+sid, sid, func() any { return snapshot() })
}
func ReadReplayResult(ctx context.Context) ReplaySnapshot {
	fail := func(reason string) ReplaySnapshot {
		return ReplaySnapshot{Version: 1, Status: "desktop_unavailable", Reason: reason}
	}
	sid, err := identity()
	if err != nil {
		return fail("The current Windows user could not be identified.")
	}
	data, reason := readJSONAt(ctx, `\\.\pipe\NearMitra.ReplayResult.v1.`+sid, sid, maximumSnapshot)
	if reason != "" {
		return fail(reason)
	}
	var snapshot ReplaySnapshot
	if json.Unmarshal(data, &snapshot) != nil || snapshot.Version != 1 || !snapshot.Available || (snapshot.Status != "no_completed_replay" && snapshot.Status != "completed") || snapshot.Status == "completed" && (snapshot.Result == nil || !ValidReplayResult(*snapshot.Result)) || snapshot.Status == "no_completed_replay" && snapshot.Result != nil {
		return fail("The desktop returned an invalid or unsupported replay snapshot.")
	}
	return snapshot
}

func verifyOwner(conn net.Conn, sid string) error {
	file, ok := conn.(interface{ Fd() uintptr })
	if !ok {
		return fmt.Errorf("pipe handle unavailable")
	}
	sd, err := windows.GetSecurityInfo(windows.Handle(file.Fd()), windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return err
	}
	if owner.String() != sid {
		return fmt.Errorf("unexpected owner")
	}
	return nil
}

func validSnapshot(s Snapshot) bool {
	if s.Version != 1 || !s.Available || s.ObservedAt.IsZero() {
		return false
	}
	if !s.Active {
		return s.Session == nil
	}
	if s.Session == nil || s.Session.EndpointID == "" || s.Session.StartedAt.IsZero() {
		return false
	}
	if s.Session.Activity == Unknown {
		return s.Session.LatestTransitionAt == nil
	}
	return (s.Session.Activity == Quiet || s.Session.Activity == Active) && s.Session.LatestTransitionAt != nil && !s.Session.LatestTransitionAt.IsZero()
}
