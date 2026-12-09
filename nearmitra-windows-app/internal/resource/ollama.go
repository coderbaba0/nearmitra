package resource

import "time"

const LocalOllamaInferenceID = "windows.ollama.inference"

// LocalOllamaObservation describes a metadata check only. It does not load a
// model or establish successful inference, GPU execution or permission to share.
type LocalOllamaObservation struct {
	OperationID     string    `json:"operation_id"`
	Owner           string    `json:"owner"`
	Provider        string    `json:"provider"`
	Model           string    `json:"model"`
	ObservedAt      time.Time `json:"observed_at"`
	Status          string    `json:"status"`
	Reason          string    `json:"reason"`
	LocalEndpoint   bool      `json:"local_endpoint"`
	RuntimeAnswered bool      `json:"runtime_answered"`
	ModelFound      bool      `json:"model_found"`
}
