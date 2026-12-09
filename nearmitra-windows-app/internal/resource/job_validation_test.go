package resource

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestValidJobStatusPreservesReportedStatusWhitelist(t *testing.T) {
	now := time.Date(2100, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, status := range []string{"queued", "running", "completed", "failed", "cancelled"} {
		t.Run(status, func(t *testing.T) {
			job := &JobStatus{JobID: "job-001", Status: status, SourceTimestamp: now}
			if !ValidJobStatus(job, now) {
				t.Fatal("existing reported status was rejected", status)
			}
		})
	}
	for name, status := range map[string]string{
		"missing":          "",
		"unknown":          "success",
		"command":          "execute-command",
		"capitalized":      "Running",
		"uppercase":        "COMPLETED",
		"leading_space":    " running",
		"trailing_space":   "running ",
		"trailing_newline": "running\n",
	} {
		t.Run(name, func(t *testing.T) {
			job := &JobStatus{JobID: "job-001", Status: status, SourceTimestamp: now}
			if ValidJobStatus(job, now) {
				t.Fatal("unsupported reported status was accepted or normalized")
			}
		})
	}
}

func TestValidJobStatusPreservesASCIIIdentifierBoundaries(t *testing.T) {
	now := time.Date(2100, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, test := range []struct {
		name, id string
		want     bool
	}{
		{"one_lowercase", "a", true},
		{"one_uppercase", "Z", true},
		{"one_digit", "0", true},
		{"supported_suffixes", "A0.job_name-1", true},
		{"64_characters", "a" + strings.Repeat("-", 63), true},
		{"65_characters", "a" + strings.Repeat("-", 64), false},
		{"empty", "", false},
		{"leading_dot", ".job", false},
		{"leading_underscore", "_job", false},
		{"leading_hyphen", "-job", false},
		{"leading_space", " job", false},
		{"trailing_space", "job ", false},
		{"interior_space", "job one", false},
		{"trailing_newline", "job\n", false},
		{"interior_newline", "job\none", false},
		{"carriage_return", "job\r", false},
		{"tab", "job\t", false},
		{"slash", "job/one", false},
		{"backslash", "job\\one", false},
		{"colon", "job:one", false},
		{"leading_unicode", "éjob", false},
		{"interior_unicode", "jobé", false},
		{"unicode_digit", "١job", false},
		{"nul", "job\x00one", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			job := &JobStatus{JobID: test.id, Status: "running", SourceTimestamp: now}
			if got := ValidJobStatus(job, now); got != test.want {
				t.Fatalf("identifier acceptance changed: got=%v want=%v", got, test.want)
			}
		})
	}
}

func TestValidJobStatusUsesExplicitClockAndKeepsSourceTimePolicy(t *testing.T) {
	now := time.Date(2100, 1, 2, 3, 4, 5, 0, time.UTC)
	if ValidJobStatus(nil, now) {
		t.Fatal("missing job payload was accepted")
	}
	for _, test := range []struct {
		name        string
		now, source time.Time
		want        bool
	}{
		{"zero_source", now, time.Time{}, false},
		{"at_now", now, now, true},
		{"one_nanosecond_old", now, now.Add(-time.Nanosecond), true},
		{"one_minute_old", now, now.Add(-time.Minute), true},
		{"year_2000_declaration", now, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), true},
		{"oldest_nonzero_declaration", now, time.Time{}.Add(time.Nanosecond), true},
		{"just_below_future_limit", now, now.Add(5*time.Second - time.Nanosecond), true},
		{"at_future_limit", now, now.Add(5 * time.Second), true},
		{"just_above_future_limit", now, now.Add(5*time.Second + time.Nanosecond), false},
		{"distant_future", now, time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), false},
		{"zero_clock_adds_no_new_rule", time.Time{}, time.Time{}.Add(5 * time.Second), true},
	} {
		t.Run(test.name, func(t *testing.T) {
			job := &JobStatus{JobID: "job-001", Status: "running", SourceTimestamp: test.source}
			if got := ValidJobStatus(job, test.now); got != test.want {
				t.Fatalf("source timestamp policy changed: got=%v want=%v", got, test.want)
			}
		})
	}
}

func TestValidJobStatusPreservesPayloadAndExistingJSONShape(t *testing.T) {
	now := time.Date(2100, 1, 2, 3, 4, 5, 0, time.UTC)
	base := JobStatus{JobID: "job-001", Status: "running", SourceTimestamp: now}
	for _, test := range []struct {
		name   string
		change func(*JobStatus)
	}{
		{"valid", func(*JobStatus) {}},
		{"invalid_id", func(job *JobStatus) { job.JobID = " invalid " }},
		{"invalid_status", func(job *JobStatus) { job.Status = "Running" }},
		{"zero_source", func(job *JobStatus) { job.SourceTimestamp = time.Time{} }},
		{"future_source", func(job *JobStatus) { job.SourceTimestamp = now.Add(6 * time.Second) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			job := base
			test.change(&job)
			before := job
			ValidJobStatus(&job, now)
			if job != before {
				t.Fatal("validation mutated or normalized its reported payload")
			}
		})
	}
	data, err := json.Marshal(base)
	if err != nil || string(data) != `{"job_id":"job-001","status":"running","source_timestamp":"2100-01-02T03:04:05Z"}` {
		t.Fatal("existing reported-job JSON shape changed", string(data), err)
	}
}
