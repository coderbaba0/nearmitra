package resource

// CloneObservation returns a detached saved value with the same canonical
// fields as the existing JSON snapshot boundary. A structured value does not
// carry a numeric reading, and source times retain their instant, not a local
// monotonic clock reading. This helper performs no validation or provider read.
func CloneObservation(value *Observation) *Observation {
	if value == nil {
		return nil
	}
	copy := *value
	copy.ObservedAt = copy.ObservedAt.Round(0)
	if copy.ValueType != "number" {
		copy.Value = 0
	}
	if value.Job != nil {
		job := *value.Job
		job.SourceTimestamp = job.SourceTimestamp.Round(0)
		copy.Job = &job
	}
	return &copy
}
