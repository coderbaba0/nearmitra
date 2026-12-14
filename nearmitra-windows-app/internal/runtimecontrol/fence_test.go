package runtimecontrol

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestFenceBoundsExpiryAndConcurrency(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	c := NewFence(func() time.Time { return now })
	for i := 0; i < 64; i++ {
		if status := c.Consume(fmt.Sprintf("%064x", i)); status != "" {
			t.Fatal("bounded command fence rejected an unused slot", status)
		}
	}
	if c.Consume(fmt.Sprintf("%064x", 64)) != "busy" || c.Consume(fmt.Sprintf("%064x", 0)) != "duplicate_request" || len(c.used) != 64 {
		t.Fatal("mutation fence capacity or duplicate precedence changed")
	}
	now = now.Add(time.Minute)
	var accepted atomic.Int32
	var workers sync.WaitGroup
	for i := 0; i < 16; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if c.Consume(fmt.Sprintf("%064x", 64)) == "" {
				accepted.Add(1)
			}
		}()
	}
	workers.Wait()
	if accepted.Load() != 1 || len(c.used) != 1 {
		t.Fatal("expiry failed to purge or simultaneous duplicate mutations were admitted")
	}
}

func TestFenceDefaultClockAndExpiryBoundary(t *testing.T) {
	defaultClock := NewFence(nil)
	if defaultClock.Consume("attempt") != "" || defaultClock.Consume("attempt") != "duplicate_request" {
		t.Fatal("nil clock did not retain the existing wall-clock behavior")
	}
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	fence := NewFence(func() time.Time { return now })
	fence.Consume("attempt")
	now = now.Add(time.Minute - time.Nanosecond)
	if fence.Consume("attempt") != "duplicate_request" {
		t.Fatal("attempt expired before one minute")
	}
	now = now.Add(time.Nanosecond)
	if fence.Consume("attempt") != "" || len(fence.used) != 1 {
		t.Fatal("attempt did not expire at its exact boundary")
	}
}
