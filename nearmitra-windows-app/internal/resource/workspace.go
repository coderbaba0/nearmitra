package resource

import "time"

const PhoneBatterySnapshotID = "phone.battery.snapshot"

// WorkspacePeer preserves the legacy selected-peer observation. Route/IP,
// reachability and claimed identity do not establish cryptographic trust.
type WorkspacePeer struct {
	DiscoveryID      string `json:"discovery_id"`
	IdentityID       string `json:"identity_id,omitempty"`
	IdentityScope    string `json:"identity_scope"`
	DiscoverySession uint64 `json:"discovery_session"`
	Name             string `json:"name"`
	RouteIP          string `json:"route_ip"`
	Reachable        bool   `json:"reachable"`
}

type BatteryReading struct {
	Percent    int       `json:"percent"`
	Charging   bool      `json:"charging"`
	ObservedAt time.Time `json:"observed_at"`
	TargetIP   string    `json:"target_ip"`
}

type BatteryAttempt struct {
	Status      string     `json:"status"`
	Permission  string     `json:"permission"`
	Reason      string     `json:"reason"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	TargetIP    string     `json:"target_ip"`
}

type PhoneBatteryResource struct {
	OperationID   string          `json:"operation_id"`
	Owner         string          `json:"owner"`
	Consumer      string          `json:"consumer"`
	Support       string          `json:"support"`
	Readiness     string          `json:"readiness"`
	LastSuccess   *BatteryReading `json:"last_success,omitempty"`
	LatestAttempt BatteryAttempt  `json:"latest_attempt"`
	Stale         bool            `json:"stale"`
}

type DeviceCheckResult struct {
	ID          uint64                 `json:"id"`
	CheckedPeer WorkspacePeer          `json:"checked_peer"`
	StartedAt   time.Time              `json:"started_at"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Status      string                 `json:"status"`
	Reason      string                 `json:"reason"`
	Ollama      LocalOllamaObservation `json:"ollama"`
	Battery     PhoneBatteryResource   `json:"battery"`
}

// ResourceWorkspace is the existing saved view, with no provider execution or
// mutable ownership. It contains no location, credential or authorization grant.
type ResourceWorkspace struct {
	Version               int                    `json:"version"`
	Available             bool                   `json:"available"`
	ObservedAt            time.Time              `json:"observed_at"`
	Reason                string                 `json:"reason,omitempty"`
	SelectedPeer          *WorkspacePeer         `json:"selected_peer,omitempty"`
	Battery               PhoneBatteryResource   `json:"battery"`
	Scale                 ScaleResource          `json:"scale"`
	Audio                 AudioSnapshot          `json:"audio"`
	Ollama                LocalOllamaObservation `json:"ollama"`
	Pending               bool                   `json:"pending"`
	Workflow              *DeviceCheckResult     `json:"workflow,omitempty"`
	ExtensionCapabilities []CapabilityView       `json:"extension_capabilities,omitempty"`
}
