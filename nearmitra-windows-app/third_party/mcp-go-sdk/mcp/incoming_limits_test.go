// Copyright 2026 The NearMitra Authors. All rights reserved.
// Use of this source code is governed by the license in LICENSE.

package mcp

import (
	"errors"
	"math"
	"sync"
	"testing"
)

func testIncomingBudget(t *testing.T, messages int, bytes int64) *incomingBudget {
	t.Helper()
	b, err := newIncomingBudget(IncomingLimits{MaxMessages: messages, MaxBytes: bytes})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func assertIncomingBudget(t *testing.T, b *incomingBudget, messages int, bytes int64) {
	t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.messages != messages || b.bytes != bytes {
		t.Fatalf("retained work = %d/%d, want %d/%d", b.messages, b.bytes, messages, bytes)
	}
}

func TestIncomingBudgetExactAndOverflow(t *testing.T) {
	for _, tc := range []struct {
		name     string
		messages int
		bytes    int64
	}{
		{"message count", 16, 1},
		{"retained bytes", 1, 32 << 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := testIncomingBudget(t, 16, 32<<20)
			f, err := b.reserve(tc.messages, tc.bytes, nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := b.reserve(1, 1, nil); !errors.Is(err, ErrIncomingLimit) {
				t.Fatalf("overload = %v", err)
			}
			assertIncomingBudget(t, b, tc.messages, tc.bytes)
			f.release()
			assertIncomingBudget(t, b, 0, 0)
			f, err = b.reserve(16, 32<<20, nil)
			if err != nil {
				t.Fatal(err)
			}
			f.release()
		})
	}
}

func TestIncomingBudgetSharedWorkerAndWriteOwnership(t *testing.T) {
	b := testIncomingBudget(t, 16, 100)
	// Full encoded frame and unknown fields are retained even if params are tiny.
	f, err := b.reserve(2, 100, make([]byte, 100))
	if err != nil {
		t.Fatal(err)
	}
	worker1, worker2, batchWrite := f.retain(), f.retain(), f.retain()
	f.release()
	worker1()
	worker1()
	assertIncomingBudget(t, b, 2, 100)
	worker2()
	assertIncomingBudget(t, b, 2, 100)
	if _, err := b.reserve(1, 1, nil); !errors.Is(err, ErrIncomingLimit) {
		t.Fatalf("blocked writer admission = %v", err)
	}
	if f.backing == nil {
		t.Fatal("shared input released before response write completion")
	}
	batchWrite()
	assertIncomingBudget(t, b, 0, 0)
	if f.backing != nil {
		t.Fatal("completed frame still retained")
	}
}

func TestIncomingBudgetStopRetainsActualWork(t *testing.T) {
	b := testIncomingBudget(t, 16, 100)
	f, err := b.reserve(1, 100, nil)
	if err != nil {
		t.Fatal(err)
	}
	worker := f.retain()
	f.release()
	b.stop()
	b.stop()
	assertIncomingBudget(t, b, 1, 100)
	if _, err := b.reserve(0, 0, nil); !errors.Is(err, ErrIncomingLimit) {
		t.Fatalf("stopped owner admitted work: %v", err)
	}
	worker()
	assertIncomingBudget(t, b, 0, 0)
}

func TestIncomingBudgetConcurrentRetirement(t *testing.T) {
	b := testIncomingBudget(t, 16, 100)
	f, err := b.reserve(16, 100, nil)
	if err != nil {
		t.Fatal(err)
	}
	retire := make([]func(), 16)
	for i := range retire {
		retire[i] = f.retain()
	}
	f.release()
	var wg sync.WaitGroup
	for _, fn := range retire {
		wg.Add(1)
		go func() { defer wg.Done(); fn(); fn() }()
	}
	wg.Wait()
	assertIncomingBudget(t, b, 0, 0)
}

func TestIncomingBudgetInvalidAndIntegerOverflow(t *testing.T) {
	for _, limits := range []IncomingLimits{{}, {MaxMessages: -1, MaxBytes: 1}, {MaxMessages: 1, MaxBytes: -1}} {
		if _, err := newIncomingBudget(limits); err == nil {
			t.Fatal("invalid limits accepted")
		}
	}
	b := testIncomingBudget(t, math.MaxInt, math.MaxInt64)
	f, err := b.reserve(1, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		n     int
		bytes int64
	}{{-1, 0}, {0, -1}, {math.MaxInt, 0}, {0, math.MaxInt64}} {
		if _, err := b.reserve(tc.n, tc.bytes, nil); !errors.Is(err, ErrIncomingLimit) {
			t.Fatalf("unsafe charge accepted: %v", err)
		}
	}
	assertIncomingBudget(t, b, 1, 1)
	f.release()
}
