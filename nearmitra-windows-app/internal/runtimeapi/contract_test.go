package runtimeapi

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/resource"
)

var contractTestID = strings.Repeat("a", 64)
var contractTestIncarnation = strings.Repeat("b", 64)

const contractTestReference = `{"ExtensionID":"extension.one","OperationID":"temperature.read","DeviceID":"device.one","SourceID":"source.one"}`

func contractTestSelection(reference, incarnation, generation string) string {
	return `{"operation":` + reference + `,"incarnation":` + incarnation + `,"pairing_generation":` + generation + `}`
}

func contractTestCommand(operation, selection string) string {
	command := `{"version":1,"request_id":"` + contractTestID + `","operation":` + strconv.Quote(operation)
	if selection != "" {
		command += `,"selection":` + selection
	}
	return command + `}`
}

func contractValidSelection() string {
	return contractTestSelection(contractTestReference, strconv.Quote(contractTestIncarnation), "7")
}

func TestDecodeRequestAcceptsSupportedExactCommands(t *testing.T) {
	for _, operation := range []string{"status", "read_cached", "read_selected", "revoke_selected", "shutdown", "detach"} {
		t.Run(operation, func(t *testing.T) {
			selection := ""
			needsSelection := operation == "read_selected" || operation == "revoke_selected"
			if needsSelection {
				selection = contractValidSelection()
			}
			got, err := DecodeRequest([]byte(contractTestCommand(operation, selection)))
			if err != nil || got.Version != 1 || got.RequestID != contractTestID || got.Operation != operation || (got.Selection != nil) != needsSelection {
				t.Fatal("valid exact command rejected or changed", err)
			}
			if needsSelection {
				want := extensions.ExternalSelection{Operation: resource.OperationRef{ExtensionID: "extension.one", OperationID: "temperature.read", DeviceID: "device.one", SourceID: "source.one"}, Incarnation: contractTestIncarnation, PairingGeneration: 7}
				if *got.Selection != want {
					t.Fatal("complete selected reference or generation changed during decoding")
				}
			}
		})
	}
}

func TestDecodeRequestRejectsInvalidEnvelopeAndAmbiguousKeys(t *testing.T) {
	valid := contractTestCommand("status", "")
	tests := []struct {
		name string
		data string
	}{
		{"empty", ""},
		{"null", "null"},
		{"array", "[]"},
		{"scalar", `"status"`},
		{"malformed", `{"version":`},
		{"empty_object", `{}`},
		{"missing_version", strings.Replace(valid, `"version":1,`, "", 1)},
		{"missing_id", strings.Replace(valid, `"request_id":"`+contractTestID+`",`, "", 1)},
		{"missing_operation", strings.Replace(valid, `,"operation":"status"`, "", 1)},
		{"null_version", strings.Replace(valid, `"version":1`, `"version":null`, 1)},
		{"null_id", strings.Replace(valid, `"request_id":"`+contractTestID+`"`, `"request_id":null`, 1)},
		{"null_operation", strings.Replace(valid, `"operation":"status"`, `"operation":null`, 1)},
		{"version_two", strings.Replace(valid, `"version":1`, `"version":2`, 1)},
		{"version_string", strings.Replace(valid, `"version":1`, `"version":"1"`, 1)},
		{"version_fraction", strings.Replace(valid, `"version":1`, `"version":1.0`, 1)},
		{"short_id", strings.Replace(valid, contractTestID, "a", 1)},
		{"uppercase_id", strings.Replace(valid, contractTestID, strings.Repeat("A", 64), 1)},
		{"id_number", strings.Replace(valid, `"request_id":"`+contractTestID+`"`, `"request_id":1`, 1)},
		{"unknown_operation", contractTestCommand("read", "")},
		{"operation_case", contractTestCommand("Status", "")},
		{"operation_space", contractTestCommand("status ", "")},
		{"unknown_field", strings.Replace(valid, `"version":1`, `"version":1,"url":"http://example.invalid"`, 1)},
		{"case_alias", strings.Replace(valid, `"version"`, `"Version"`, 1)},
		{"duplicate_version", strings.Replace(valid, `"version":1`, `"version":1,"version":1`, 1)},
		{"duplicate_id", strings.Replace(valid, `"request_id":"`+contractTestID+`"`, `"request_id":"`+contractTestID+`","request_id":"`+contractTestID+`"`, 1)},
		{"duplicate_operation", strings.Replace(valid, `"operation":"status"`, `"operation":"status","operation":"shutdown"`, 1)},
		{"escaped_duplicate", strings.Replace(valid, `"version":1`, `"version":1,"\u0076ersion":1`, 1)},
		{"escaped_case_alias", strings.Replace(valid, `"version"`, `"\u0056ersion"`, 1)},
		{"trailing_object", valid + `{}`},
		{"trailing_null", valid + ` null`},
		{"trailing_garbage", valid + ` x`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := DecodeRequest([]byte(tt.data)); !errors.Is(err, ErrRequest) {
				t.Fatal("ambiguous or invalid command accepted", err)
			}
		})
	}
}

func TestDecodeRequestRequiresSelectionOnlyForSelectedOperations(t *testing.T) {
	for _, operation := range []string{"status", "read_cached", "shutdown", "detach"} {
		for _, selection := range []string{"null", contractValidSelection()} {
			if _, err := DecodeRequest([]byte(contractTestCommand(operation, selection))); !errors.Is(err, ErrRequest) {
				t.Fatal("unselected operation accepted a selection", operation)
			}
		}
	}
	for _, operation := range []string{"read_selected", "revoke_selected"} {
		for _, selection := range []string{"", "null", `{}`, `[]`, `"selected"`} {
			if _, err := DecodeRequest([]byte(contractTestCommand(operation, selection))); !errors.Is(err, ErrRequest) {
				t.Fatal("selected operation accepted missing or malformed selection", operation)
			}
		}
	}
}

func TestDecodeRequestRejectsIncompleteOrAmbiguousSelection(t *testing.T) {
	valid := contractValidSelection()
	tests := []struct {
		name      string
		selection string
	}{
		{"missing_operation", strings.Replace(valid, `"operation":`+contractTestReference+`,`, "", 1)},
		{"missing_incarnation", strings.Replace(valid, `"incarnation":"`+contractTestIncarnation+`",`, "", 1)},
		{"missing_generation", strings.Replace(valid, `,"pairing_generation":7`, "", 1)},
		{"null_operation", strings.Replace(valid, contractTestReference, "null", 1)},
		{"null_incarnation", contractTestSelection(contractTestReference, "null", "7")},
		{"empty_incarnation", contractTestSelection(contractTestReference, `""`, "7")},
		{"uppercase_incarnation", contractTestSelection(contractTestReference, strconv.Quote(strings.Repeat("B", 64)), "7")},
		{"unknown_field", strings.Replace(valid, `"pairing_generation":7`, `"pairing_generation":7,"token":"untrusted"`, 1)},
		{"case_alias", strings.Replace(valid, `"operation"`, `"Operation"`, 1)},
		{"duplicate_operation", strings.Replace(valid, `"operation":`+contractTestReference, `"operation":`+contractTestReference+`,"operation":`+contractTestReference, 1)},
		{"duplicate_incarnation", strings.Replace(valid, `"incarnation":"`+contractTestIncarnation+`"`, `"incarnation":"`+contractTestIncarnation+`","incarnation":"`+contractTestIncarnation+`"`, 1)},
		{"duplicate_generation", strings.Replace(valid, `"pairing_generation":7`, `"pairing_generation":7,"pairing_generation":7`, 1)},
		{"escaped_duplicate", strings.Replace(valid, `"pairing_generation":7`, `"pairing_generation":7,"pairing_\u0067eneration":7`, 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := DecodeRequest([]byte(contractTestCommand("read_selected", tt.selection))); !errors.Is(err, ErrRequest) {
				t.Fatal("incomplete or ambiguous selection accepted", err)
			}
		})
	}
	validCommand := contractTestCommand("read_selected", valid)
	duplicate := strings.Replace(validCommand, `"selection":`+valid, `"selection":`+valid+`,"selection":`+valid, 1)
	if _, err := DecodeRequest([]byte(duplicate)); !errors.Is(err, ErrRequest) {
		t.Fatal("duplicate selection envelope accepted", err)
	}
}

func TestDecodeRequestRequiresUnsignedIntegerGeneration(t *testing.T) {
	for _, generation := range []string{"null", "-1", "-0", `"7"`, "7.0", "7e0", "true", "{}", "[]", "18446744073709551616"} {
		selection := contractTestSelection(contractTestReference, strconv.Quote(contractTestIncarnation), generation)
		if _, err := DecodeRequest([]byte(contractTestCommand("read_selected", selection))); !errors.Is(err, ErrRequest) {
			t.Fatal("invalid pairing generation accepted", generation)
		}
	}
	for _, generation := range []string{"0", "18446744073709551615"} {
		selection := contractTestSelection(contractTestReference, strconv.Quote(contractTestIncarnation), generation)
		if _, err := DecodeRequest([]byte(contractTestCommand("read_selected", selection))); err != nil {
			t.Fatal("valid uint64 pairing generation rejected", err)
		}
	}
}

func TestDecodeRequestRequiresCompleteExactOperationReference(t *testing.T) {
	for _, field := range []struct{ name, value string }{{"ExtensionID", "extension.one"}, {"OperationID", "temperature.read"}, {"DeviceID", "device.one"}, {"SourceID", "source.one"}} {
		for _, replacement := range []string{"null", `""`, "1", strconv.Quote(strings.Repeat("x", 513))} {
			reference := strings.Replace(contractTestReference, strconv.Quote(field.value), replacement, 1)
			selection := contractTestSelection(reference, strconv.Quote(contractTestIncarnation), "7")
			if _, err := DecodeRequest([]byte(contractTestCommand("read_selected", selection))); !errors.Is(err, ErrRequest) {
				t.Fatal("incomplete or malformed operation reference accepted", field.name)
			}
		}
	}
	for _, reference := range []string{
		`{"ExtensionID":"extension.one","OperationID":"temperature.read","DeviceID":"device.one"}`,
		strings.Replace(contractTestReference, `"ExtensionID"`, `"extension_id"`, 1),
		strings.Replace(contractTestReference, `"ExtensionID":"extension.one"`, `"ExtensionID":"extension.one","ExtensionID":"extension.one"`, 1),
		strings.Replace(contractTestReference, `"ExtensionID":"extension.one"`, `"ExtensionID":"extension.one","\u0045xtensionID":"extension.one"`, 1),
		strings.Replace(contractTestReference, `"ExtensionID":"extension.one"`, `"ExtensionID":"extension.one","Path":"untrusted"`, 1),
	} {
		selection := contractTestSelection(reference, strconv.Quote(contractTestIncarnation), "7")
		if _, err := DecodeRequest([]byte(contractTestCommand("revoke_selected", selection))); !errors.Is(err, ErrRequest) {
			t.Fatal("ambiguous or incomplete operation reference accepted", err)
		}
	}
}

func TestDecodeRequestEnforcesByteLimitUTF8AndSingleJSONValue(t *testing.T) {
	valid := contractTestCommand("status", "")
	exact := valid + strings.Repeat(" ", RequestLimit-len(valid))
	if _, err := DecodeRequest([]byte(exact)); err != nil {
		t.Fatal("valid request at exact byte boundary rejected", err)
	}
	if _, err := DecodeRequest([]byte(exact + " ")); !errors.Is(err, ErrRequest) {
		t.Fatal("request over byte boundary accepted", err)
	}
	invalidUTF8 := []byte(strings.Replace(valid, "status", "st\xffatus", 1))
	if _, err := DecodeRequest(invalidUTF8); !errors.Is(err, ErrRequest) {
		t.Fatal("invalid UTF-8 request accepted", err)
	}
	if _, err := DecodeRequest([]byte(" \n\t" + valid + " \r\n")); err != nil {
		t.Fatal("ordinary JSON whitespace rejected", err)
	}
}

func TestRuntimeOperationClassification(t *testing.T) {
	for operation, mutating := range map[string]bool{"status": false, "read_cached": false, "read_selected": true, "revoke_selected": true, "shutdown": true, "detach": false} {
		if !SupportedOperation(operation) || Mutating(operation) != mutating {
			t.Fatal("supported operation has incorrect duplicate-fence policy", operation)
		}
	}
	for _, operation := range []string{"", "read", "Status", "revoke", "open", "pair", "execute"} {
		if SupportedOperation(operation) || Mutating(operation) {
			t.Fatal("unknown operation admitted", operation)
		}
	}
}
