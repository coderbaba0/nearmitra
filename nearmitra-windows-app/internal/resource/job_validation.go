package resource

import (
	"regexp"
	"time"
)

var jobIdentifier = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// ValidJobStatus validates the existing reported-job payload at the supplied
// time. An old source timestamp remains a declaration, not evidence of recent
// execution. File access, observation provenance and authorization are separate.
func ValidJobStatus(job *JobStatus, now time.Time) bool {
	if job == nil || !jobIdentifier.MatchString(job.JobID) || job.SourceTimestamp.IsZero() || job.SourceTimestamp.Sub(now) > 5*time.Second {
		return false
	}
	switch job.Status {
	case "queued", "running", "completed", "failed", "cancelled":
		return true
	}
	return false
}
