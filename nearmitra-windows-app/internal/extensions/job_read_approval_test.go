package extensions

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestJobApprovalOneUseAndNoReadOnCancelOrInvalidApproval(t *testing.T) {
	file := filepath.Join(t.TempDir(), "status.json")
	writeJob(t, file, "running")
	server, _, c := startJob(t, file, filepath.Join(t.TempDir(), "identity"), "")
	m := NewExternalManager(filepath.Join(t.TempDir(), "client"))
	s, err := m.PairForOperation(context.Background(), c.Host, c.Port, c.Pin, server.PairingCode(), LabJobReadID)
	if err != nil || !s.Enabled {
		t.Fatal(s, err)
	}
	m.Read(context.Background())
	writeJob(t, file, "completed")
	identity := m.Snapshot().VerifiedIdentity
	before := server.Counts()
	a, err := m.PrepareJobRead(identity)
	if err != nil {
		t.Fatal(err)
	}
	m.CancelJobRead(a.ID)
	if _, err = m.ReadApprovedJob(context.Background(), a.ID); err == nil {
		t.Fatal("cancel accepted")
	}
	for _, mode := range []string{"expired", "wrong_id", "cancelled_context", "changed_identity", "disabled", "revoked"} {
		t.Run(mode, func(t *testing.T) {
			a, err := m.PrepareJobRead(identity)
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			id := a.ID
			m.mu.Lock()
			switch mode {
			case "expired":
				m.approval.ExpiresAt = time.Now().Add(-time.Second)
			case "wrong_id":
				id = "wrong"
			case "changed_identity":
				m.state.VerifiedIdentity = "replacement"
			case "disabled":
				m.state.Enabled = false
			case "revoked":
				m.state.Pairing = "access_rejected"
			}
			m.mu.Unlock()
			if mode == "cancelled_context" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			if _, err = m.ReadApprovedJob(ctx, id); err == nil {
				t.Fatal("invalid approval accepted")
			}
			m.mu.Lock()
			m.state.VerifiedIdentity = identity
			m.state.Enabled = true
			m.state.Pairing = "paired"
			m.mu.Unlock()
		})
	}
	if server.Counts() != before {
		t.Fatal("review/cancel/invalid approval contacted adapter", server.Counts(), before)
	}
	a, err = m.PrepareJobRead(identity)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); m.ReadApprovedJob(context.Background(), a.ID) }()
	}
	wg.Wait()
	s = m.Snapshot()
	if server.Counts().Reads != before.Reads+1 || s.LastObservation.Job.Status != "completed" || s.Stale {
		t.Fatal("not exactly one fresh read", s, server.Counts())
	}
	if _, err = m.ReadApprovedJob(context.Background(), a.ID); err == nil {
		t.Fatal("retry reused approval")
	}
	a, _ = m.PrepareJobRead(identity)
	m.Remove(context.Background())
	before = server.Counts()
	if _, err = m.ReadApprovedJob(context.Background(), a.ID); err == nil || server.Counts() != before {
		t.Fatal("removed grant used")
	}
}

func TestApprovedReadFailureKeepsOldValueStaleAndReplacementSendsNoRead(t *testing.T) {
	file := filepath.Join(t.TempDir(), "status.json")
	writeJob(t, file, "running")
	server, http, c := startJob(t, file, filepath.Join(t.TempDir(), "identity"), "")
	m := NewExternalManager(filepath.Join(t.TempDir(), "client"))
	m.PairForOperation(context.Background(), c.Host, c.Port, c.Pin, server.PairingCode(), LabJobReadID)
	m.Read(context.Background())
	id := m.Snapshot().VerifiedIdentity
	a, _ := m.PrepareJobRead(id)
	http.Close()
	s, err := m.ReadApprovedJob(context.Background(), a.ID)
	if err != nil || !s.Stale || s.LastObservation.Job.Status != "running" || s.LastCheck.Status != "offline" {
		t.Fatal(s, err)
	}
	a, _ = m.PrepareJobRead(id)
	replacement, _, _ := startJob(t, file, filepath.Join(t.TempDir(), "replacement"), http.Listener.Addr().String())
	s, err = m.ReadApprovedJob(context.Background(), a.ID)
	if err != nil || s.Pairing != "identity_mismatch" || !s.Stale || replacement.Counts().Reads != 0 || replacement.Counts().Requests != 0 {
		t.Fatal(s, err, replacement.Counts())
	}
}
