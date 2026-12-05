package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

const JobFileLimit = 4096

var jobIdentifier = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

func validJob(j *JobStatus) bool {
	if j == nil || !jobIdentifier.MatchString(j.JobID) || j.SourceTimestamp.IsZero() || time.Until(j.SourceTimestamp) > 5*time.Second {
		return false
	}
	switch j.Status {
	case "queued", "running", "completed", "failed", "cancelled":
		return true
	}
	return false
}

type JobFileProvider struct{ path string }

func NewJobFileAdapter(path string) (AdapterDefinition, error) {
	abs, err := filepath.Abs(path)
	if err != nil || path == "" || strings.HasPrefix(abs, `\\`) {
		return AdapterDefinition{}, errors.New("Configure one local status JSON file at launch")
	}
	root, err := windows.UTF16PtrFromString(filepath.VolumeName(abs) + `\`)
	if err != nil {
		return AdapterDefinition{}, errors.New("Invalid local status file")
	}
	drive := windows.GetDriveType(root)
	if drive != windows.DRIVE_FIXED && drive != windows.DRIVE_REMOVABLE && drive != windows.DRIVE_RAMDISK {
		return AdapterDefinition{}, errors.New("Status file must be on a local drive")
	}
	return AdapterDefinition{Manifest: LabJobManifest(), Provider: &JobFileProvider{path: abs}}, nil
}
func (p *JobFileProvider) Read(ctx context.Context) (AdapterValue, error) {
	fail := func() (AdapterValue, error) { return AdapterValue{}, errors.New("status_file_unavailable_or_invalid") }
	if ctx.Err() != nil {
		return AdapterValue{}, ctx.Err()
	}
	// Resolve again per read so replacing the configured file with a symlink or
	// redirecting a parent directory cannot expand the configured resource.
	resolved, err := filepath.EvalSymlinks(p.path)
	if err != nil || !strings.EqualFold(filepath.Clean(resolved), p.path) {
		return fail()
	}
	info, err := os.Lstat(p.path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > JobFileLimit {
		return fail()
	}
	f, err := os.Open(p.path)
	if err != nil {
		return fail()
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return fail()
	}
	data, err := io.ReadAll(io.LimitReader(f, JobFileLimit+1))
	if err != nil || len(data) > JobFileLimit || ctx.Err() != nil {
		return fail()
	}
	var input struct {
		Version         int       `json:"schema_version"`
		JobID           string    `json:"job_id"`
		Status          string    `json:"status"`
		SourceTimestamp time.Time `json:"source_timestamp"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || input.Version != 1 {
		return fail()
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return fail()
	}
	job := &JobStatus{JobID: input.JobID, Status: input.Status, SourceTimestamp: input.SourceTimestamp}
	if !validJob(job) {
		return fail()
	}
	return AdapterValue{Job: job}, nil
}
