package agentconnections

import (
	"context"
	"encoding/json"
	"errors"
	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/providers/capabilities"
	"time"
)

type Selection struct {
	Extensions bool `json:"extensions"`
	Readings   bool `json:"readings"`
	Audio      bool `json:"audio"`
}
type Sensor struct {
	Job         *resource.JobStatus `json:"job,omitempty"`
	ValueType   string              `json:"value_type,omitempty"`
	SourceKind  string              `json:"source_kind,omitempty"`
	ExtensionID string              `json:"extension_id"`
	DeviceID    string              `json:"device_id"`
	SourceID    string              `json:"source_id,omitempty"`
	Readiness   string              `json:"readiness"`
	Value       *float64            `json:"value,omitempty"`
	Unit        string              `json:"unit,omitempty"`
	ObservedAt  *time.Time          `json:"observed_at,omitempty"`
	Simulated   bool                `json:"simulated"`
	Stale       bool                `json:"stale"`
}
type SavedReading struct {
	Source        string     `json:"source"`
	Configured    bool       `json:"configured"`
	Value         *float64   `json:"value,omitempty"`
	Unit          string     `json:"unit"`
	ObservedAt    *time.Time `json:"observed_at,omitempty"`
	Stale         bool       `json:"stale"`
	LatestAttempt string     `json:"latest_attempt"`
}
type Audio struct {
	Source   string `json:"source"`
	Active   bool   `json:"active"`
	Activity string `json:"activity"`
}
type Context struct {
	Source     string        `json:"source"`
	Extensions []Sensor      `json:"enabled_extensions,omitempty"`
	Phone      *SavedReading `json:"phone_battery,omitempty"`
	Scale      *SavedReading `json:"scale,omitempty"`
	Audio      *Audio        `json:"audio,omitempty"`
}

func ReadWorkspace(ctx context.Context) (capabilities.ResourceWorkspace, error) {
	data, reason := audioipc.ReadResourceWorkspace(ctx)
	if reason != "" {
		return capabilities.ResourceWorkspace{}, errors.New("Same-user desktop Workspace is unavailable. Start NearMitra under this Windows user.")
	}
	var view capabilities.ResourceWorkspace
	if json.Unmarshal(data, &view) != nil || view.Version != 1 || !view.Available {
		return view, errors.New("Same-user desktop Workspace snapshot is unavailable or invalid.")
	}
	return view, nil
}

// Project only selected saved fields. No peer names/IPs, gateway URLs,
// credentials, raw media, replay payloads or previous AI conversation enter it.
func Project(view capabilities.ResourceWorkspace, selection Selection) Context {
	c := Context{Source: "same_user_desktop_resource_workspace"}
	if selection.Extensions {
		c.Extensions = []Sensor{}
		for _, cap := range view.ExtensionCapabilities {
			s := Sensor{ExtensionID: cap.ExtensionID, DeviceID: cap.Device.ID, Readiness: cap.Readiness, Simulated: cap.Simulated, Stale: cap.Stale}
			if o := cap.LastObservation; o != nil {
				s.ValueType = o.ValueType
				s.SourceKind = o.SourceKind
				s.SourceID = o.SourceID
				s.Unit = o.Unit
				observedAt := o.ObservedAt
				s.ObservedAt = &observedAt
				s.Simulated = cap.Simulated && o.Simulated
				if !cap.Stale && cap.Readiness == "available" {
					if o.ValueType == "job_status" {
						if o.Job != nil {
							copy := *o.Job
							s.Job = &copy
						}
					} else {
						v := o.Value
						s.Value = &v
					}
				}
			}
			c.Extensions = append(c.Extensions, s)
		}
	}
	if selection.Readings {
		b := view.Battery
		c.Phone = &SavedReading{Source: "owner_approved_selected_phone_saved_snapshot", Configured: view.SelectedPeer != nil, Unit: "percent", Stale: b.Stale, LatestAttempt: b.LatestAttempt.Status}
		if b.LastSuccess != nil {
			value := float64(b.LastSuccess.Percent)
			c.Phone.Value = &value
			observedAt := b.LastSuccess.ObservedAt
			c.Phone.ObservedAt = &observedAt
		}
		s := view.Scale
		c.Scale = &SavedReading{Source: "configured_scale_gateway_saved_windows_receipt", Configured: s.Configured, Unit: "kg", Stale: s.Stale, LatestAttempt: s.LatestAttempt.Status}
		if s.LastSuccess != nil {
			value := s.LastSuccess.WeightKG
			c.Scale.Value = &value
			observedAt := s.LastSuccess.ReceivedAt
			c.Scale.ObservedAt = &observedAt
		}
	}
	if selection.Audio {
		c.Audio = &Audio{Source: "desktop_wasapi_session_status_only", Active: view.Audio.Active, Activity: "unknown"}
		if view.Audio.Session != nil {
			c.Audio.Activity = string(view.Audio.Session.Activity)
		}
	}
	return c
}
