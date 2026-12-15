package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Separate from model questions: the operator requests, reviews and approves one
// scoped read. The model cannot create approvals or execute this action.
func (hs *HTTPServer) handleAgentJobRead(w http.ResponseWriter, r *http.Request) {
	if !resourceAction(w, r) {
		return
	}
	var body struct {
		Identity   string `json:"identity"`
		ApprovalID string `json:"approval_id"`
		Approved   bool   `json:"approved"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	d.DisallowUnknownFields()
	if d.Decode(&body) != nil {
		http.Error(w, "Invalid fresh read action", 400)
		return
	}
	m := hs.extensionCenter().External()
	switch r.URL.Path {
	case "/api/agents/job-read/prepare":
		a, err := m.PrepareJobRead(body.Identity)
		if err != nil {
			agentJSON(w, 409, map[string]any{"error": err.Error()})
			return
		}
		agentJSON(w, 200, map[string]any{"approval": a})
	case "/api/agents/job-read/cancel":
		m.CancelJobRead(body.ApprovalID)
		agentJSON(w, 200, map[string]any{"cancelled": true})
	case "/api/agents/job-read/execute":
		if !body.Approved {
			m.CancelJobRead(body.ApprovalID)
			agentJSON(w, 403, map[string]any{"error": "Explicit approval required; no read sent."})
			return
		}
		s, err := m.ReadApprovedJob(r.Context(), body.ApprovalID)
		if err != nil {
			agentJSON(w, 409, map[string]any{"error": err.Error()})
			return
		}
		if s.Stale || s.LastCheck.Status != "success" || s.LastObservation == nil || s.LastObservation.Job == nil {
			agentJSON(w, 200, map[string]any{"fresh": false, "reason": s.LastCheck.Reason, "answer": "No fresh reported job status accepted. Any previous observation is stale.", "extension": s})
			return
		}
		o := s.LastObservation
		agentJSON(w, 200, map[string]any{"fresh": true, "answer": fmt.Sprintf("Reported job status: %s is %s. Source: %s. Adapter observation: %s. Source timestamp: %s.", o.Job.JobID, o.Job.Status, o.SourceID, o.ObservedAt.Format("2006-01-02T15:04:05Z07:00"), o.Job.SourceTimestamp.Format("2006-01-02T15:04:05Z07:00")), "extension": s, "access": "one_approved_read_no_model_request"})
	default:
		http.NotFound(w, r)
	}
}
