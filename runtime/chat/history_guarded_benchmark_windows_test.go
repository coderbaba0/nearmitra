//go:build windows

package chat_test

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
)

var guardedBenchmarkOwner *chat.HistoryManager

// Unlike the legacy unsynced benchmark, this uses the actual Windows store,
// including its locks, inspections, recovery marker, sync and native replace.
// Temporary synthetic data and warm filesystem caches are deliberate. A short
// benchmark measures allocated bytes/time, not peak RAM, disk-full or durability.
func BenchmarkHistoryGuardedStore(b *testing.B) {
	for _, count := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("rows=%d", count), func(b *testing.B) {
			messages := make([]models.ChatMessage, count)
			for i := range messages {
				messages[i] = models.ChatMessage{
					ID: fmt.Sprintf("message-%08d", i), PeerID: "benchmark-peer", Sender: "Synthetic",
					Text: strings.Repeat("x", 64), Mine: true,
					At: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC), Kind: "text", Status: "Sent",
				}
			}
			data, err := json.MarshalIndent(messages, "", "  ")
			if err != nil {
				b.Fatal(err)
			}
			path := filepath.Join(b.TempDir(), "history.json")
			seed := config.NewLocalFileStore(path)
			if _, err := seed.Read(); err != nil {
				b.Fatal("temporary guarded store could not be opened")
			}
			if result := seed.Write(data); result.Outcome != localfile.Committed || result.Err != nil || result.Warning != nil {
				b.Fatal("temporary guarded store could not be seeded")
			}
			report := func(b *testing.B) {
				b.ReportAllocs()
				b.ReportMetric(float64(count), "rows")
				b.ReportMetric(float64(len(data)), "json-B")
			}
			b.Run("Load", func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					guardedBenchmarkOwner = chat.NewHistoryWithStorage(path, config.NewLocalFileStore(path))
					if guardedBenchmarkOwner.StorageError() != nil {
						b.Fatal("temporary native history load failed")
					}
				}
				b.StopTimer()
				report(b)
				if rows, err := guardedBenchmarkOwner.Snapshot(); err != nil || len(rows) != count {
					b.Fatal("guarded load changed the fixture")
				}
			})
			b.Run("UpdateExisting", func(b *testing.B) {
				owner := chat.NewHistoryWithStorage(path, config.NewLocalFileStore(path))
				if owner.StorageError() != nil {
					b.Fatal("temporary update fixture could not be loaded")
				}
				message := messages[count-1]
				text := [2]string{strings.Repeat("a", 64), strings.Repeat("b", 64)}
				first := 0
				if rows := owner.GetMessages(); rows[count-1].Text == text[0] {
					first = 1
				}
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					message.Text = text[(first+i)&1]
					if err := owner.AddMessage(message); err != nil {
						b.Fatal("temporary native update failed")
					}
				}
				b.StopTimer()
				report(b)
				reloaded := chat.NewHistoryWithStorage(path, config.NewLocalFileStore(path))
				rows, err := reloaded.Snapshot()
				if err != nil || len(rows) != count || rows[count-1].Text != message.Text {
					b.Fatal("native update did not survive reload")
				}
			})
		})
	}
}
