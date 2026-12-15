package chat

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

var (
	benchmarkHistoryOwner *HistoryManager
	benchmarkHistoryRows  []models.ChatMessage
)

const historyBenchmarkTextBytes = 64

// This measures the current JSON implementation on generated temporary data.
// File-cache effects are retained; writes use the existing unsynced writer.
// Results are not durable-storage throughput or a supported capacity limit.
func BenchmarkHistoryStorage(b *testing.B) {
	for _, rows := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("rows=%d", rows), func(b *testing.B) {
			// Build/write each dataset once rather than growing it through N
			// complete-history writes. Leaf benchmark timers exclude this setup.
			path, jsonBytes, existing := historyBenchmarkFixture(b, rows)
			reportDataset := func(b *testing.B) {
				b.ReportAllocs()
				b.ReportMetric(float64(rows), "rows")
				b.ReportMetric(float64(jsonBytes), "json-B")
				b.ReportMetric(historyBenchmarkTextBytes, "text-B/row")
			}

			b.Run("NewHistory", func(b *testing.B) {
				b.StopTimer()
				b.ResetTimer()
				b.StartTimer()
				for i := 0; i < b.N; i++ {
					benchmarkHistoryOwner = NewHistory(path)
					if benchmarkHistoryOwner.StorageError() != nil {
						b.Fatal("generated history could not be loaded")
					}
				}
				b.StopTimer()
				reportDataset(b)
				if len(benchmarkHistoryOwner.messages) != rows {
					b.Fatal("loaded fixture row count changed")
				}
			})

			b.Run("Snapshot", func(b *testing.B) {
				b.StopTimer()
				owner := NewHistory(path)
				if owner.StorageError() != nil {
					b.Fatal("generated snapshot fixture could not be loaded")
				}
				b.ResetTimer()
				b.StartTimer()
				for i := 0; i < b.N; i++ {
					var err error
					benchmarkHistoryRows, err = owner.Snapshot()
					if err != nil {
						b.Fatal("generated snapshot failed")
					}
				}
				b.StopTimer()
				reportDataset(b)
				if len(benchmarkHistoryRows) != rows {
					b.Fatal("snapshot row count changed")
				}
			})

			b.Run("UpdateExisting", func(b *testing.B) {
				b.StopTimer()
				owner := NewHistory(path)
				if owner.StorageError() != nil {
					b.Fatal("generated update fixture could not be loaded")
				}
				text := [2]string{strings.Repeat("a", historyBenchmarkTextBytes), strings.Repeat("b", historyBenchmarkTextBytes)}
				first := 0
				if owner.messages[rows-1].Text == text[0] {
					first = 1 // Even the first measured operation changes its row.
				}
				b.ResetTimer()
				b.StartTimer()
				for i := 0; i < b.N; i++ {
					existing.Text = text[(i+first)&1]
					if err := owner.AddMessage(existing); err != nil {
						b.Fatal("generated existing-row update failed")
					}
				}
				b.StopTimer()
				reportDataset(b)
				// Verify the actual persistence path without charging another
				// complete read/decode or row copy to the update measurement.
				saved := NewHistory(path)
				if saved.StorageError() != nil || len(saved.messages) != rows || saved.messages[rows-1].Text != existing.Text {
					b.Fatal("update appended a row or failed to persist its value")
				}
			})
		})
	}
}

func historyBenchmarkFixture(b *testing.B, rows int) (string, int, models.ChatMessage) {
	b.Helper()
	messages := make([]models.ChatMessage, rows)
	at := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	text := strings.Repeat("x", historyBenchmarkTextBytes)
	for i := range messages {
		messages[i] = models.ChatMessage{
			ID: fmt.Sprintf("message-%08d", i), PeerID: "benchmark-peer", Sender: "Synthetic",
			Text: text, Mine: true, At: at, Kind: "text", Status: "Sent",
		}
	}
	data, err := json.MarshalIndent(messages, "", "  ")
	if err != nil {
		b.Fatal("cannot encode generated history fixture")
	}
	path := filepath.Join(b.TempDir(), "history.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		b.Fatal("cannot write generated temporary history fixture")
	}
	return path, len(data), messages[rows-1]
}
