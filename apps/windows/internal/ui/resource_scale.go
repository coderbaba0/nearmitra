package ui

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"

	"nearmitra-windows-app/providers/capabilities"
	"nearmitra-windows-app/providers/iot"
)

var errScaleBusy = errors.New("A scale read is already pending")

const scaleReadTimeout = 5 * time.Second

// Independent of peer selection and the phone/Ollama check. Snapshot performs
// no gateway request; only read can fetch weight, using captured configuration.
type workspaceScale struct {
	mu         sync.Mutex
	config     func() iot.ScaleConfiguration
	readWeight func(context.Context, iot.ScaleConfiguration) (map[string]interface{}, error)
	timeout    time.Duration
	current    iot.ScaleConfiguration
	state      capabilities.ScaleResource
	busy       bool
}

func newWorkspaceScale() *workspaceScale {
	return &workspaceScale{config: iot.GetScaleConfiguration, readWeight: iot.ReadScale, timeout: scaleReadTimeout}
}

// Resource Workspace snapshots and the explicit read action share one owner.
// Construction performs no configuration lookup or gateway request.
func (hs *HTTPServer) resourceScale() *workspaceScale {
	hs.resourceScaleOnce.Do(func() { hs.resourceScaleState = newWorkspaceScale() })
	return hs.resourceScaleState
}

func (s *workspaceScale) refreshLocked() {
	cfg := s.config()
	if s.state.OperationID == "" || cfg != s.current {
		s.current = cfg
		revision := s.state.Revision + 1
		s.state = capabilities.ScaleResource{OperationID: capabilities.ScaleReadWeightID, Owner: "gateway", Consumer: "windows", Provider: "http_gateway", Configured: cfg.Endpoint != "", Readiness: "unknown", Revision: revision, FreshForSeconds: int(capabilities.ScaleFreshFor.Seconds()), LatestAttempt: capabilities.ScaleAttempt{Status: "not_requested", Reason: "No weight requested for this configuration. Measurement time and stability are unknown."}}
		if cfg.Endpoint == "" {
			s.state.LatestAttempt.Reason = "Configure the scale gateway in IoT settings."
		}
	}
}

func (s *workspaceScale) snapshotLocked() capabilities.ScaleResource {
	s.refreshLocked()
	view := s.state
	view.Pending = s.busy
	view.Stale = view.LastSuccess != nil && (view.LatestAttempt.Status != "success" || time.Since(view.LastSuccess.ReceivedAt) > capabilities.ScaleFreshFor)
	if view.Stale {
		view.Readiness = "unknown"
	}
	if view.LastSuccess != nil {
		copy := *view.LastSuccess
		view.LastSuccess = &copy
	}
	return view
}

func (s *workspaceScale) snapshot() capabilities.ScaleResource {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshotLocked()
}

func (s *workspaceScale) read(parent context.Context) (capabilities.ScaleResource, error) {
	s.mu.Lock()
	s.refreshLocked()
	if s.busy {
		view := s.snapshotLocked()
		s.mu.Unlock()
		return view, errScaleBusy
	}
	if !s.state.Configured {
		s.state.Revision++
		s.state.LatestAttempt = capabilities.ScaleAttempt{Status: "not_configured", Reason: "Configure the scale gateway in IoT settings."}
		view := s.snapshotLocked()
		s.mu.Unlock()
		return view, nil
	}
	cfg := s.current
	s.busy = true
	at := time.Now()
	s.state.Revision++
	s.state.Readiness = "unknown"
	s.state.LatestAttempt = capabilities.ScaleAttempt{Status: "pending", Reason: "Reading gateway weight; stability is unknown.", StartedAt: &at}
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(parent, s.timeout)
	defer cancel()
	data, err := s.readWeight(ctx, cfg)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.busy = false
	s.refreshLocked()
	if cfg != s.current {
		// A changed configuration is a new resource, including A -> B -> A.
		// Neither the old success nor failure belongs to that resource.
		s.state.Revision++
		s.state.LatestAttempt.Reason = "Scale configuration changed; the previous read was discarded. Read the configured scale again."
		return s.snapshotLocked(), nil
	}
	finished := time.Now()
	s.state.Revision++
	attempt := &s.state.LatestAttempt
	attempt.CompletedAt = &finished
	attempt.Status, attempt.Reason = "gateway_failure", "The gateway read failed; no new weight was accepted."
	var network net.Error
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded), errors.Is(err, context.DeadlineExceeded), errors.As(err, &network) && network.Timeout():
		attempt.Status, attempt.Reason = "timeout", "The scale gateway read timed out; no new weight was accepted."
	case errors.Is(ctx.Err(), context.Canceled), errors.Is(err, context.Canceled):
		attempt.Status, attempt.Reason = "cancelled", "The scale read was cancelled; no new weight was accepted."
	case iot.IsInvalidGatewayData(err):
		attempt.Status, attempt.Reason = "invalid_data", "The gateway did not return a valid non-negative weight_kg."
	case err == nil:
		// ReadScale has validated this value; no raw gateway data escapes.
		weight, ok := data["weight_kg"].(float64)
		if !ok {
			attempt.Status, attempt.Reason = "invalid_data", "The gateway returned no weight_kg."
			break
		}
		s.state.LastSuccess = &capabilities.ScaleReading{WeightKG: weight, ReceivedAt: finished}
		s.state.Readiness = "available_at_observation"
		attempt.Status, attempt.Reason = "success", "Weight received by Windows. Measurement time and stability are unknown."
	}
	return s.snapshotLocked(), nil
}
