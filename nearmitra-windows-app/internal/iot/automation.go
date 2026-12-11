// Package iot provides AI automation scheduling and timer execution for connected peripherals.
package iot

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

type AutomationEngine struct {
	mu        sync.RWMutex
	mgr       *Manager
	schedules map[string]*AITaskSchedule
	onEvent   func(string)
	worker    *serialWorker
	ports     automationWorkerPorts
}

// NewAutomationEngine initializes the scheduling and timer controller.
func NewAutomationEngine(mgr *Manager, onEvent func(string)) *AutomationEngine {
	engine, _ := NewAutomationEngineContext(context.Background(), mgr, onEvent)
	return engine
}

type automationWorkerPorts struct {
	now         func() time.Time
	toggleRelay func(string) (bool, error)
	testPrint   func(string) error
	ticks       workerTickerFactory
}

// NewAutomationEngineContext binds one serial scheduling worker to ctx.
func NewAutomationEngineContext(ctx context.Context, mgr *Manager, onEvent func(string)) (*AutomationEngine, error) {
	return newAutomationEngineContext(ctx, mgr, onEvent, automationWorkerPorts{})
}

func newAutomationEngineContext(ctx context.Context, mgr *Manager, onEvent func(string), ports automationWorkerPorts) (*AutomationEngine, error) {
	if err := workerContextError(ctx); err != nil {
		return nil, err
	}
	if ports.now == nil {
		ports.now = time.Now
	}
	if ports.toggleRelay == nil {
		ports.toggleRelay = mgr.ToggleRelay
	}
	if ports.testPrint == nil {
		ports.testPrint = mgr.TriggerTestPrint
	}
	engine := &AutomationEngine{
		mgr:       mgr,
		schedules: make(map[string]*AITaskSchedule),
		onEvent:   onEvent,
		ports:     ports,
	}

	// Seed default smart agricultural schedules
	// Schedules are created only when explicitly configured.

	// Start schedule evaluation loop
	worker, err := startSerialWorker(ctx, 5*time.Second, ports.ticks, func(ctx context.Context, _ time.Time) {
		engine.evaluate(ctx, ports.now())
	})
	engine.worker = worker
	if err != nil {
		return engine, err
	}
	if err := ctx.Err(); err != nil {
		return engine, err
	}

	return engine, nil
}

// GetSchedules returns all active or configured automation timers.
func (ae *AutomationEngine) GetSchedules() []AITaskSchedule {
	ae.mu.RLock()
	defer ae.mu.RUnlock()
	list := make([]AITaskSchedule, 0, len(ae.schedules))
	for _, s := range ae.schedules {
		list = append(list, *s)
	}
	return list
}

// AddSchedule registers a new timer or AI-driven schedule.
func (ae *AutomationEngine) AddSchedule(task AITaskSchedule) {
	ae.mu.Lock()
	defer ae.mu.Unlock()
	if task.ID == "" {
		task.ID = fmt.Sprintf("sched_%d", time.Now().UnixNano())
	}
	task.IsActive = true
	ae.schedules[task.ID] = &task
	if ae.onEvent != nil {
		ae.onEvent(fmt.Sprintf("New AI Schedule Added: %s for %s (%d mins)", task.Action, task.DeviceName, task.DurationMinutes))
	}
}

// ToggleSchedule toggles active state of a schedule.
func (ae *AutomationEngine) ToggleSchedule(id string) bool {
	ae.mu.Lock()
	defer ae.mu.Unlock()
	if s, ok := ae.schedules[id]; ok {
		s.IsActive = !s.IsActive
		return s.IsActive
	}
	return false
}

// ParseAIPromptSchedule creates a structured schedule from a natural language prompt.
func (ae *AutomationEngine) ParseAIPromptSchedule(prompt string) (*AITaskSchedule, error) {
	return nil, fmt.Errorf("use the IoT relay timer to select a configured channel, start time and duration")
}

func (ae *AutomationEngine) evaluate(ctx context.Context, now time.Time) {
	if workerContextError(ctx) != nil {
		return
	}
	ae.mu.Lock()
	defer ae.mu.Unlock()
	if ctx.Err() != nil {
		return
	}
	for _, s := range ae.schedules {
		if ctx.Err() != nil {
			return
		}
		if s.IsActive && now.After(s.ScheduledAt) {
			// Once admitted, retain the action and its existing event/reschedule
			// result even if cancellation arrives during the action.
			if s.Action == "turn_on_timer" {
				_, err := ae.ports.toggleRelay(s.DeviceID)
				if ae.onEvent != nil && err != nil {
					ae.onEvent("Automation failed: " + err.Error())
				}
			} else if s.Action == "test_print" {
				_ = ae.ports.testPrint(s.DeviceID)
			}
			s.ScheduledAt = now.Add(24 * time.Hour)
		}
	}
}

// Close terminates scheduler worker.
func (ae *AutomationEngine) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := ae.Shutdown(ctx); err != nil {
		log.Println("[IoT] Automation worker cleanup remains pending.")
	}
}

// Shutdown joins only this engine's worker, including its admitted action and
// synchronous event callback. Explicit AddSchedule remains caller-owned.
func (ae *AutomationEngine) Shutdown(ctx context.Context) error {
	var worker *serialWorker
	if ae != nil {
		worker = ae.worker
	}
	return worker.shutdown(ctx)
}
