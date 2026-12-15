package runtimecontrol

import (
	"sync"
	"time"
)

// Fence owns only the existing bounded one-minute command duplicate window.
// It is not a resource grant or a provider/session owner.
type Fence struct {
	mu   sync.Mutex
	used map[string]time.Time
	now  func() time.Time
}

func NewFence(now func() time.Time) *Fence {
	if now == nil {
		now = time.Now
	}
	return &Fence{used: make(map[string]time.Time), now: now}
}

// Consume admits one attempt, including failed attempts, with duplicate
// precedence over capacity. Request validation remains at the command boundary.
func (c *Fence) Consume(id string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	for id, until := range c.used {
		if !now.Before(until) {
			delete(c.used, id)
		}
	}
	if _, exists := c.used[id]; exists {
		return "duplicate_request"
	}
	if len(c.used) >= 64 {
		return "busy"
	}
	c.used[id] = now.Add(time.Minute)
	return ""
}
