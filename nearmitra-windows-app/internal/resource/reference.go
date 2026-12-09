package resource

// OperationRef identifies an operation on one provider instance and source in
// an extension namespace. Its fields are opaque, case-sensitive values; it is
// not a route, authenticated identity, permission or registry entry.
type OperationRef struct {
	ExtensionID string
	OperationID string
	DeviceID    string
	SourceID    string
}

func (o Observation) OperationRef() OperationRef {
	return OperationRef{
		ExtensionID: o.ExtensionID,
		OperationID: o.OperationID,
		DeviceID:    o.DeviceID,
		SourceID:    o.SourceID,
	}
}

type ReferenceErrorKind uint8

const (
	ReferenceMissingObservation ReferenceErrorKind = iota + 1
	ReferenceIncompleteExpected
	ReferenceMismatch
)

type ReferenceField uint8

const (
	ReferenceFieldNone ReferenceField = iota
	ReferenceFieldExtensionID
	ReferenceFieldOperationID
	ReferenceFieldDeviceID
	ReferenceFieldSourceID
)

// ReferenceError carries only a fixed kind and field. Neither the error value
// nor its text contains expected/received identifiers or observation payloads.
// Callers retain their existing public failure and permission semantics.
type ReferenceError struct {
	Kind  ReferenceErrorKind
	Field ReferenceField
}

func (*ReferenceError) Error() string { return "invalid observation reference" }

// ValidateObservationReference accepts only a complete expected reference and
// an exact match of all four independent fields. Payload, timestamp, provenance
// and authorization checks remain the responsibility of their existing owners.
func ValidateObservationReference(expected OperationRef, observation *Observation) error {
	if observation == nil {
		return &ReferenceError{Kind: ReferenceMissingObservation, Field: ReferenceFieldNone}
	}
	for _, field := range [...]struct {
		id    ReferenceField
		value string
	}{
		{ReferenceFieldExtensionID, expected.ExtensionID},
		{ReferenceFieldOperationID, expected.OperationID},
		{ReferenceFieldDeviceID, expected.DeviceID},
		{ReferenceFieldSourceID, expected.SourceID},
	} {
		if field.value == "" {
			return &ReferenceError{Kind: ReferenceIncompleteExpected, Field: field.id}
		}
	}
	actual := observation.OperationRef()
	switch {
	case expected.ExtensionID != actual.ExtensionID:
		return &ReferenceError{Kind: ReferenceMismatch, Field: ReferenceFieldExtensionID}
	case expected.OperationID != actual.OperationID:
		return &ReferenceError{Kind: ReferenceMismatch, Field: ReferenceFieldOperationID}
	case expected.DeviceID != actual.DeviceID:
		return &ReferenceError{Kind: ReferenceMismatch, Field: ReferenceFieldDeviceID}
	case expected.SourceID != actual.SourceID:
		return &ReferenceError{Kind: ReferenceMismatch, Field: ReferenceFieldSourceID}
	}
	return nil
}
