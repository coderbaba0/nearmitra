// Copyright 2026 The NearMitra Authors. All rights reserved.
// Use of this source code is governed by the license in LICENSE.

package jsonrpc2

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
)

func TestIncomingResponseRetirementAfterDecode(t *testing.T) {
	var retired atomic.Int32
	resp := &Response{Result: []byte(`{"answer":42}`)}
	done := sync.OnceFunc(func() { retired.Add(1) })
	ac := &AsyncCall{ready: make(chan struct{}), onResponseDone: func(Message) { done() }}
	ac.retire(resp)
	if retired.Load() != 0 {
		t.Fatal("response released before consumer decoded")
	}
	var decoded struct {
		Answer int `json:"answer"`
	}
	if err := ac.Await(context.Background(), &decoded); err != nil || decoded.Answer != 42 {
		t.Fatalf("decode=%v/%v", decoded, err)
	}
	if retired.Load() != 0 {
		t.Fatal("Await alone claimed the caller's completion")
	}
	ac.Finish()
	ac.Finish()
	if retired.Load() != 1 || resp.Result != nil {
		t.Fatal("completed caller retained encoded response")
	}
}

func TestIncomingResponseRetirementAfterCancellation(t *testing.T) {
	for i := 0; i < 100; i++ {
		var retired atomic.Int32
		resp := &Response{Result: []byte(`{"answer":42}`)}
		done := sync.OnceFunc(func() { retired.Add(1) })
		ac := &AsyncCall{ready: make(chan struct{}), onResponseDone: func(Message) { done() }}
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); ac.Finish() }()
		go func() { defer wg.Done(); ac.retire(resp) }()
		wg.Wait()
		if retired.Load() != 1 || resp.Result != nil {
			t.Fatal("late response escaped abandoned caller ownership")
		}
	}
}

func TestIncomingErrorResponseRetirementDoesNotRemainOnCall(t *testing.T) {
	for _, late := range []bool{false, true} {
		var retired atomic.Int32
		wireErr := &WireError{Code: -32603, Message: "private peer error", Data: []byte(`{"private":"peer data"}`)}
		resp := &Response{ID: StringID("private-id"), Error: wireErr}
		done := sync.OnceFunc(func() { retired.Add(1) })
		ac := &AsyncCall{ready: make(chan struct{}), onResponseDone: func(Message) { done() }}
		if late {
			ac.Finish()
			ac.retire(resp)
		} else {
			ac.retire(resp)
			if err := ac.Await(context.Background(), nil); err != wireErr {
				t.Fatal("error response contract changed")
			}
			ac.Finish()
		}
		if retired.Load() != 1 || ac.response != nil || resp.Error != nil || resp.ID.IsValid() {
			t.Fatal("call retained consumed encoded error response")
		}
		if string(wireErr.Data) != `{"private":"peer data"}` {
			t.Fatal("retirement mutated caller-owned error")
		}
	}
}
