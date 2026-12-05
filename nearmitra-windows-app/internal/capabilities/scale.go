package capabilities

import "time"

const ScaleReadWeightID = "gateway.scale.read_weight"
const ScaleFreshFor = time.Minute

// Receipt time is Windows' observation, not measurement time or stability.
type ScaleReading struct {
	WeightKG   float64   `json:"weight_kg"`
	ReceivedAt time.Time `json:"received_at"`
}

type ScaleAttempt struct {
	Status      string     `json:"status"`
	Reason      string     `json:"reason"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type ScaleResource struct {
	OperationID     string        `json:"operation_id"`
	Owner           string        `json:"owner"`
	Consumer        string        `json:"consumer"`
	Provider        string        `json:"provider"`
	Configured      bool          `json:"configured"`
	Readiness       string        `json:"readiness"`
	Pending         bool          `json:"pending"`
	Revision        uint64        `json:"revision"`
	FreshForSeconds int           `json:"fresh_for_seconds"`
	LastSuccess     *ScaleReading `json:"last_success,omitempty"`
	Stale           bool          `json:"stale"`
	LatestAttempt   ScaleAttempt  `json:"latest_attempt"`
}
