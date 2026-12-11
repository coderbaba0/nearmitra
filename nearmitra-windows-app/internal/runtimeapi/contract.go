// Package runtimeapi defines the internal local runtime command contract.
// It is not a public SDK or a resource permission grant.
package runtimeapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"unicode/utf8"

	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/resource"
)

const CommandPath = "/api/runtime/v1/command"
const SessionHeader = "X-NearMitra-Session"
const RequestLimit = 4096
const ResponseLimit = 32768

type Request struct {
	Version   int                           `json:"version"`
	RequestID string                        `json:"request_id"`
	Operation string                        `json:"operation"`
	Selection *extensions.ExternalSelection `json:"selection,omitempty"`
}

// Status describes this command, not proof of hardware readiness or inference.
// Workspace is the same saved projection used by existing IPC/MCP consumers.
type Response struct {
	Version     int                           `json:"version"`
	RequestID   string                        `json:"request_id,omitempty"`
	Mode        string                        `json:"mode"`
	Status      string                        `json:"status"`
	Reason      string                        `json:"reason"`
	Workspace   *resource.ResourceWorkspace   `json:"workspace,omitempty"`
	Selection   *extensions.ExternalSelection `json:"selection,omitempty"`
	Observation *resource.Observation         `json:"observation,omitempty"`
}

var ErrRequest = errors.New("invalid runtime command: use version 1, a unique 64-character request ID and a supported operation with its exact selection")

func ValidRequestID(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func SupportedOperation(op string) bool {
	switch op {
	case "status", "read_cached", "read_selected", "revoke_selected", "shutdown", "detach":
		return true
	}
	return false
}

func Mutating(op string) bool {
	return op == "read_selected" || op == "revoke_selected" || op == "shutdown"
}

func strictObject(data []byte, keys ...string) (map[string]json.RawMessage, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return nil, ErrRequest
	}
	out := make(map[string]json.RawMessage)
	for d.More() {
		token, err := d.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return nil, ErrRequest
		}
		allowed := false
		for _, candidate := range keys {
			allowed = allowed || key == candidate
		}
		if _, duplicate := out[key]; !allowed || duplicate {
			return nil, ErrRequest
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return nil, ErrRequest
		}
		out[key] = value
	}
	if token, err = d.Token(); err != nil || token != json.Delim('}') {
		return nil, ErrRequest
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return nil, ErrRequest
	}
	return out, nil
}

func DecodeRequest(data []byte) (Request, error) {
	var request Request
	if len(data) == 0 || len(data) > RequestLimit || !utf8.Valid(data) {
		return request, ErrRequest
	}
	fields, err := strictObject(data, "version", "request_id", "operation", "selection")
	if err != nil || len(fields) < 3 {
		return request, ErrRequest
	}
	if json.Unmarshal(data, &request) != nil || request.Version != 1 || !ValidRequestID(request.RequestID) || !SupportedOperation(request.Operation) {
		return Request{}, ErrRequest
	}
	needsSelection := request.Operation == "read_selected" || request.Operation == "revoke_selected"
	_, hasSelection := fields["selection"]
	if needsSelection != hasSelection || needsSelection && request.Selection == nil {
		return Request{}, ErrRequest
	}
	if needsSelection {
		selection, err := strictObject(fields["selection"], "operation", "incarnation", "pairing_generation")
		if err != nil || len(selection) != 3 {
			return Request{}, ErrRequest
		}
		generation := bytes.TrimSpace(selection["pairing_generation"])
		if len(generation) == 0 || generation[0] < '0' || generation[0] > '9' {
			return Request{}, ErrRequest
		}
		reference, err := strictObject(selection["operation"], "ExtensionID", "OperationID", "DeviceID", "SourceID")
		if err != nil || len(reference) != 4 {
			return Request{}, ErrRequest
		}
		if !ValidRequestID(request.Selection.Incarnation) {
			return Request{}, ErrRequest
		}
		for _, value := range []string{request.Selection.Operation.ExtensionID, request.Selection.Operation.OperationID, request.Selection.Operation.DeviceID, request.Selection.Operation.SourceID} {
			if value == "" || len(value) > 512 {
				return Request{}, ErrRequest
			}
		}
	}
	return request, nil
}
