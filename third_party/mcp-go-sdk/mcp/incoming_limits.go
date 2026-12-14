// Copyright 2026 The NearMitra Authors. All rights reserved.
// Use of this source code is governed by the license in LICENSE.

package mcp

import (
	"errors"
	"github.com/modelcontextprotocol/go-sdk/internal/jsonrpc2"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"sync"
)

// IncomingLimits bounds admitted inbound work on an opted-in stream connection.
// These are retained input/work limits, not a process RAM or CPU limit. The
// transport's separate MaxLineLength still bounds a frame being decoded.
type IncomingLimits struct {
	MaxMessages int
	MaxBytes    int64
}

func (t *ioConn) admitFrame(raw []byte, msgs []jsonrpc.Message, batch bool) (*incomingFrame, error) {
	// A standalone cancellation notification is consumed synchronously by the existing
	// canceller before another Read. It uses the frame-limited parser's transient
	// storage, never an ordinary queue slot or an asynchronous bypass queue.
	if !batch && len(msgs) == 1 {
		if req, ok := msgs[0].(*jsonrpc.Request); ok && !req.IsCall() && req.Method == notificationCancelled {
			return t.budget.reserve(0, 0, raw)
		}
	}
	charge := int64(cap(raw))
	for _, msg := range msgs {
		switch msg := msg.(type) {
		case *jsonrpc.Request:
			charge += int64(cap(msg.Params) + len(msg.Method))
			if id, ok := msg.ID.Raw().(string); ok {
				charge += int64(len(id))
			}
		case *jsonrpc.Response:
			charge += int64(cap(msg.Result))
			if id, ok := msg.ID.Raw().(string); ok {
				charge += int64(len(id))
			}
			if err, ok := msg.Error.(*jsonrpc2.WireError); ok {
				charge += int64(len(err.Message) + cap(err.Data))
			}
		}
	}
	return t.budget.reserve(len(msgs), charge, raw)
}

// ErrIncomingLimit is deliberately static: peer data must not enter this error.
var ErrIncomingLimit = errors.New("MCP incoming admission limit exceeded")

type incomingBudget struct {
	mu       sync.Mutex
	limits   IncomingLimits
	messages int
	bytes    int64
	closed   bool
	retire   map[jsonrpc.Message]func()
}

func (t *ioConn) attachIncoming(msg jsonrpc.Message, done func()) {
	b := t.budget
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.retire == nil {
		b.retire = make(map[jsonrpc.Message]func())
	}
	b.retire[msg] = done
}

func (t *ioConn) retireIncoming(msg jsonrpc.Message) {
	if t.budget == nil {
		return
	}
	b := t.budget
	b.mu.Lock()
	done := b.retire[msg]
	delete(b.retire, msg)
	b.mu.Unlock()
	if done != nil {
		done()
	}
}

type incomingFrame struct {
	budget   *incomingBudget
	messages int
	bytes    int64
	refs     int
	backing  []byte
}

func newIncomingBudget(limits IncomingLimits) (*incomingBudget, error) {
	if limits.MaxMessages <= 0 || limits.MaxBytes <= 0 {
		return nil, errors.New("invalid MCP incoming admission limits")
	}
	return &incomingBudget{limits: limits}, nil
}

func (b *incomingBudget) reserve(messages int, bytes int64, backing []byte) (*incomingFrame, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed || messages < 0 || bytes < 0 || messages > b.limits.MaxMessages-b.messages || bytes > b.limits.MaxBytes-b.bytes {
		return nil, ErrIncomingLimit
	}
	b.messages += messages
	b.bytes += bytes
	return &incomingFrame{budget: b, messages: messages, bytes: bytes, refs: 1, backing: backing}, nil
}

// A shared frame stays charged until its last actual owner retires. In
// particular, finishing one batch worker does not finish its response writer.
func (f *incomingFrame) retain() func() {
	b := f.budget
	b.mu.Lock()
	defer b.mu.Unlock()
	if f.refs == 0 {
		panic("MCP incoming frame already retired")
	}
	f.refs++
	return sync.OnceFunc(f.release)
}

func (f *incomingFrame) release() {
	b := f.budget
	b.mu.Lock()
	defer b.mu.Unlock()
	if f.refs == 0 {
		panic("MCP incoming frame retired twice")
	}
	f.refs--
	if f.refs == 0 {
		b.messages -= f.messages
		b.bytes -= f.bytes
		f.backing = nil
	}
}

func (b *incomingBudget) stop() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
}
