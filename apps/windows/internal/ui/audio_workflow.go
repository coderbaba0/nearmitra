package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
)

type audioWorkflowEvent struct {
	EndpointID string    `json:"endpoint_id"`
	SessionID  string    `json:"session_id"`
	Sequence   uint64    `json:"event_sequence"`
	EventAt    time.Time `json:"event_at"`
}

type audioWorkflowDecision struct {
	audioWorkflowEvent
	WorkflowID  string    `json:"workflow_id"`
	EvaluatedAt time.Time `json:"evaluated_at"`
	Outcome     string    `json:"outcome"`
	Reason      string    `json:"reason"`
	Model       string    `json:"model,omitempty"`
}

// One worker and at most one pending event. No network/config work runs under
// this mutex or on the PCM path. The runtime-only opt-in starts false.
type audioReadinessWorkflow struct {
	mu        sync.Mutex
	lifeMu    sync.Mutex
	managed   bool
	owner     *audioWorkflowRuntime
	activeOps int
	// Immutable cancellation target, published under lifeMu after state changes.
	// Cleanup can signal it without waiting for state or ordinary capacity.
	cancelBinding *audioWorkflowSessionBinding
	enabled       bool
	session       string
	sessionOwner  *audioWorkflowRuntime
	epoch         uint64
	lastSequence  uint64
	ctx           context.Context
	cancel        context.CancelFunc
	running       bool
	worker        *audioWorkflowOperation
	pending       *audioWorkflowEvent
	readConfig    func() models.AIConfig
	probe         func(context.Context, models.AIConfig) ai.LocalOllamaObservation
	emit          func(audioWorkflowDecision)
}

func (w *audioReadinessWorkflow) enabledState() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.enabled
}

func (w *audioReadinessWorkflow) renewLocked() {
	if w.cancel != nil {
		w.cancel()
	}
	w.epoch++
	w.pending = nil
	w.ctx, w.cancel = context.WithCancel(context.Background())
}

func (w *audioReadinessWorkflow) setEnabled(enabled bool) bool {
	var expectedOwner []*audioWorkflowRuntime
	if !enabled {
		_, owner := w.cancelCurrentSession("", true)
		expectedOwner = []*audioWorkflowRuntime{owner}
	}
	op, err := w.beginOperation(expectedOwner...)
	if err != nil {
		return false
	}
	defer op.finish()
	w.mu.Lock()
	defer w.mu.Unlock()
	if !op.alive() {
		return false
	}
	if w.enabled == enabled {
		return true
	}
	w.enabled = enabled
	w.renewLocked()
	w.publishSessionCancellationLocked()
	return true
}

func (w *audioReadinessWorkflow) startSession(id string) {
	op, err := w.beginOperation()
	if err != nil {
		return
	}
	defer op.finish()
	w.mu.Lock()
	defer w.mu.Unlock()
	if !op.alive() {
		return
	}
	w.renewLocked()
	w.session = id
	w.sessionOwner = op.run
	w.lastSequence = 0
	w.publishSessionCancellationLocked()
}

func (w *audioReadinessWorkflow) endSession(id string) {
	binding, owner := w.cancelCurrentSession(id, false)
	op, err := w.beginOperation(owner)
	if err != nil {
		return
	}
	defer op.finish()
	w.mu.Lock()
	defer w.mu.Unlock()
	if !op.alive() || binding == nil || w.session != id || w.sessionOwner != op.run || w.epoch != binding.epoch {
		return
	}
	w.renewLocked()
	w.session = ""
	w.sessionOwner = nil
	// An ended session needs no retained cancellation context.
	w.cancel()
	w.publishSessionCancellationLocked()
}

func (w *audioReadinessWorkflow) submit(event audioWorkflowEvent) {
	op, err := w.beginOperation()
	if err != nil {
		return
	}
	handedOff := false
	defer func() {
		p := recover()
		if p != nil {
			op.fault()
		}
		if !handedOff {
			op.done()
		}
		if p != nil {
			panic(p)
		}
	}()
	w.mu.Lock()
	defer w.mu.Unlock()
	if !op.alive() || w.sessionOwner != op.run || event.SessionID != w.session || event.Sequence == 0 || event.Sequence <= w.lastSequence {
		return
	}
	w.lastSequence = event.Sequence
	if !w.enabled {
		return
	}
	if w.pending != nil {
		if op.alive() {
			w.emit(audioWorkflowDecision{audioWorkflowEvent: event, EvaluatedAt: time.Now(), Outcome: "readiness_unknown", Reason: "Workflow capacity is occupied; this event was not evaluated."})
		}
		return
	}
	copy := event
	w.pending = &copy
	if !w.running {
		w.running = true
		w.worker = op
		handedOff = true
		go w.run(op)
	}
}

func (w *audioReadinessWorkflow) run(op *audioWorkflowOperation) {
	defer func() {
		if recover() != nil {
			op.fault()
		}
		w.mu.Lock()
		if w.worker == op {
			w.worker = nil
			w.running = false
			w.pending = nil
		}
		w.mu.Unlock()
		op.done()
	}()
	for {
		w.mu.Lock()
		if !op.alive() || w.pending == nil {
			w.running = false
			w.worker = nil
			w.pending = nil
			w.mu.Unlock()
			return
		}
		event, epoch, parent := *w.pending, w.epoch, w.ctx
		w.pending = nil
		w.mu.Unlock()
		if !w.evaluate(op, event, epoch, parent) {
			return
		}
	}
}

func (w *audioReadinessWorkflow) evaluate(op *audioWorkflowOperation, event audioWorkflowEvent, epoch uint64, parent context.Context) bool {
	ctx, cancel := context.WithTimeout(op.ctx, 3*time.Second)
	bridge := audioWorkflowBridgeCancellation(parent, cancel)
	defer func() {
		cancel()
		bridge.join()
	}()
	if parent.Err() != nil {
		cancel()
	}
	if !op.alive() {
		return false
	}
	var observation ai.LocalOllamaObservation
	if ctx.Err() == nil {
		cfg := w.readConfig()
		if !op.alive() {
			return false
		}
		if ctx.Err() == nil {
			observation = w.probe(ctx, cfg)
		}
	}
	decision := audioWorkflowDecision{audioWorkflowEvent: event, EvaluatedAt: time.Now(), Outcome: "readiness_unknown", Reason: observation.Reason, Model: observation.Model}
	switch observation.Status {
	case "available":
		decision.Outcome = "metadata_checks_passed"
	case "unavailable":
		decision.Outcome = "local_runtime_or_model_unavailable"
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	// Publish under the same lock as disable/Stop, so neither can return
	// while an obsolete result is still able to become a decision.
	if op.alive() && w.enabled && w.sessionOwner == op.run && w.session == event.SessionID && w.epoch == epoch && parent.Err() == nil {
		if ctx.Err() != nil {
			decision.Outcome = "readiness_unknown"
			decision.Reason = "Readiness check was cancelled or timed out; no answer was established."
		}
		w.emit(decision)
	}
	return op.alive()
}

func (hs *HTTPServer) activityWorkflow() *audioReadinessWorkflow {
	hs.audioWorkflowOnce.Do(func() {
		hs.audioWorkflow = &audioReadinessWorkflow{
			readConfig: func() models.AIConfig {
				if hs.cfgMgr == nil {
					return models.AIConfig{}
				}
				return hs.cfgMgr.GetConfig().AIConfig
			},
			probe: ai.DiscoverLocalOllama,
			emit: func(decision audioWorkflowDecision) {
				decision.WorkflowID = "windows.audio_activity.local_ollama_metadata"
				data, _ := json.Marshal(decision)
				hs.AddLog("[WORKFLOW] " + string(data))
			},
		}
	})
	return hs.audioWorkflow
}

func (hs *HTTPServer) handleAudioActivityWorkflow(w http.ResponseWriter, r *http.Request) {
	workflow := hs.activityWorkflow()
	if r.Method == http.MethodPost {
		if r.Header.Get("X-NearMitra-Workflow") != "local-ollama" {
			http.Error(w, "Use the local audio workflow control", 403)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || !strings.EqualFold(u.Host, r.Host) {
				http.Error(w, "Use the local audio workflow control", 403)
				return
			}
		}
		var body struct {
			Enabled *bool `json:"enabled"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body) != nil || body.Enabled == nil {
			http.Error(w, "enabled is required", 400)
			return
		}
		if !workflow.setEnabled(*body.Enabled) {
			http.Error(w, "Audio workflow is busy or stopping; retry after the current operation finishes", http.StatusServiceUnavailable)
			return
		}
	} else if r.Method != http.MethodGet {
		http.Error(w, "GET or POST required", 405)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]bool{"enabled": workflow.enabledState()})
}

func audioWorkflowSessionID(token uint64, started time.Time) string {
	return fmt.Sprintf("%d@%s", token, started.Format(time.RFC3339Nano))
}
