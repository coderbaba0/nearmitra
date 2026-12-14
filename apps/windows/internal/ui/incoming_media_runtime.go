package ui

import (
	"context"
	"errors"
	"time"
)

type incomingMediaTimer interface {
	channel() <-chan time.Time
	stop() bool
}
type realIncomingMediaTimer struct{ *time.Timer }

func (t realIncomingMediaTimer) channel() <-chan time.Time { return t.C }
func (t realIncomingMediaTimer) stop() bool                { return t.Stop() }

type incomingMediaOwnedTimer struct {
	cancel context.CancelFunc
}

// Bind only at HTTP startup, before ingress. Existing legacy or retained owners
// are never adopted by a later root. The cleanup closure belongs to this owner.
func (m *incomingMediaManager) bindBackground(owner *localBackgroundRuntime) (func(), error) {
	if owner == nil || owner.ctx.Err() != nil {
		return nil, errLocalBackgroundStopped
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lifeMu.Lock()
	if m.owner != nil {
		m.lifeMu.Unlock()
		return nil, errors.New("incoming media owner is already bound")
	}
	m.managed = true
	m.owner = owner
	m.lifeMu.Unlock()
	cleanup := func() {
		m.mu.Lock()
		m.closeLocked("Local runtime stopped.", false)
		if m.request != nil && m.request.noticeCancel != nil {
			m.request.noticeCancel()
		}
		m.notice = nil
		m.uiID, m.uiUntil, m.eventVersion = "", time.Time{}, 0
		m.mu.Unlock()
		m.legacyTimers.Wait() // Binding fenced all future legacy Add calls.
	}
	legacy := m.uiID != "" || m.request != nil || m.ownedTimer != nil || m.legacyActive != 0
	if legacy {
		owner.cancel()
		return cleanup, errors.New("incoming media legacy state cannot be adopted")
	}
	return cleanup, nil
}

// Capture the owner before waiting for authorization state. A callback from an
// old owner cannot wake up under a successor and acquire its authority.
func (m *incomingMediaManager) lock() bool {
	m.lifeMu.Lock()
	owner, managed := m.owner, m.managed
	m.lifeMu.Unlock()
	m.mu.Lock()
	m.lifeMu.Lock()
	same := owner == m.owner && managed == m.managed
	m.lifeMu.Unlock()
	if !same || (managed && (owner == nil || owner.ctx.Err() != nil)) {
		m.mu.Unlock()
		return false
	}
	return true
}

func (m *incomingMediaManager) aliveLocked() bool {
	return !m.managed || m.owner != nil && m.owner.ctx.Err() == nil
}

func (m *incomingMediaManager) retireOwnedTimerLocked() {
	if m.ownedTimer != nil {
		m.ownedTimer.cancel() // Signal only; factory/Stop/callback stays retained.
		m.ownedTimer = nil
	}
}

func (m *incomingMediaManager) armOwnedTimerLocked(delay time.Duration) {
	m.retireOwnedTimerLocked()
	var lease *localBackgroundLease
	parent := context.Background()
	if m.managed {
		var err error
		lease, err = m.owner.acquire(localMediaTimerTask)
		if err != nil {
			m.closeLocked("Media authorization timer unavailable; approve a new request.", false)
			return
		}
		parent = lease.ctx
	} else {
		if m.legacyActive >= localBackgroundLimit {
			m.closeLocked("Media authorization timer unavailable; approve a new request.", false)
			return
		}
		m.legacyActive++
		m.legacyTimers.Add(1)
	}
	ctx, cancel := context.WithCancel(parent)
	owner := m.owner
	task := &incomingMediaOwnedTimer{cancel: cancel}
	m.ownedTimer = task
	request := m.request
	factory := m.timerFactory
	if factory == nil {
		factory = func(d time.Duration) incomingMediaTimer { return realIncomingMediaTimer{time.NewTimer(d)} }
	}
	go func() {
		defer func() {
			if lease != nil {
				lease.release()
			} else {
				m.mu.Lock()
				m.legacyActive--
				m.mu.Unlock()
				m.legacyTimers.Done()
			}
		}()
		defer cancel()
		defer func() {
			if p := recover(); p != nil {
				if lease != nil {
					lease.fault()
				} else {
					panic(p)
				}
			}
		}()
		if ctx.Err() != nil {
			return
		}
		timer := factory(delay) // No authorization or lifetime lock spans native work.
		if timer == nil {
			if lease != nil {
				lease.fault()
			} else {
				panic("nil incoming media timer")
			}
			return
		}
		defer timer.stop() // False means the channel may be ready; worker still joins.
		select {
		case <-ctx.Done():
			return
		case <-timer.channel():
		}
		if ctx.Err() != nil {
			return
		}
		m.mu.Lock()
		defer m.unlock()
		if ctx.Err() == nil && m.owner == owner && m.request == request && m.ownedTimer == task {
			m.checkLocked()
		}
	}()
}

// Rejections without an admitted request still use the captured root lifetime.
func (m *incomingMediaManager) sendRejection(ip, reason string, send func(context.Context, string, map[string]any) error) {
	m.lifeMu.Lock()
	owner, managed := m.owner, m.managed
	m.lifeMu.Unlock()
	ctx := context.Background()
	if managed {
		lease, err := owner.acquire(localMediaNoticeTask)
		if err != nil {
			return
		}
		defer lease.release()
		defer func() {
			if p := recover(); p != nil {
				lease.fault()
				panic(p)
			}
		}()
		ctx = lease.ctx
	}
	if ctx.Err() == nil {
		_ = send(ctx, ip, map[string]any{"type": "stream_rejected", "reason": reason})
	}
}
