package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

var _ resource.ReadOnlyProvider = (*JobFileProvider)(nil)
var _ AdapterProvider = resource.ReadOnlyProviderFunc(nil)

func TestPortableProviderContractUsesExistingTypedAdapters(t *testing.T) {
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	t.Run("temperature", func(t *testing.T) {
		definition, err := TemperatureAdapter("online")
		if err != nil {
			t.Fatal(err)
		}
		var provider resource.ReadOnlyProvider = definition.Provider
		value, err := provider.Read(context.Background())
		if err != nil || value.Number == nil || *value.Number != 22.5 || value.Job != nil || !validateAdapterValue(definition.Manifest, value) {
			t.Fatal("existing temperature provider changed its typed result", value, err)
		}
		if _, err := provider.Read(cancelled); !errors.Is(err, context.Canceled) {
			t.Fatal("temperature provider lost context cancellation", err)
		}
	})
	t.Run("zero_and_function_alias", func(t *testing.T) {
		calls := 0
		provider := AdapterProviderFunc(func(ctx context.Context) (AdapterValue, error) {
			calls++
			if err := ctx.Err(); err != nil {
				return AdapterValue{}, err
			}
			zero := 0.0
			return AdapterValue{Number: &zero}, nil
		})
		var portable resource.ReadOnlyProvider = provider
		value, err := portable.Read(context.Background())
		if err != nil || calls != 1 || value.Number == nil || *value.Number != 0 || value.Job != nil || !validateAdapterValue(ExternalManifest(), value) {
			t.Fatal("legacy function alias lost valid numeric zero", value, calls, err)
		}
		if _, err := portable.Read(cancelled); !errors.Is(err, context.Canceled) || calls != 2 {
			t.Fatal("function adapter did not pass context through exactly once", calls, err)
		}
	})
	t.Run("local_job_file", func(t *testing.T) {
		at := time.Now().UTC().Truncate(time.Millisecond)
		file := filepath.Join(t.TempDir(), "status.json")
		body, err := json.Marshal(map[string]any{"schema_version": 1, "job_id": "portable-job-001", "status": "completed", "source_timestamp": at})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, body, 0600); err != nil {
			t.Fatal(err)
		}
		definition, err := NewJobFileAdapter(file)
		if err != nil {
			t.Fatal(err)
		}
		var provider resource.ReadOnlyProvider = definition.Provider
		value, err := provider.Read(context.Background())
		if err != nil || value.Number != nil || value.Job == nil || value.Job.JobID != "portable-job-001" || value.Job.Status != "completed" || !value.Job.SourceTimestamp.Equal(at) || !validateAdapterValue(definition.Manifest, value) {
			t.Fatal("existing file provider changed its typed job result", value, err)
		}
		if _, err := provider.Read(cancelled); !errors.Is(err, context.Canceled) {
			t.Fatal("job provider lost context cancellation", err)
		}
	})
}
