package chat

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"nearmitra-windows-app/protocols/models"
)

func TestHistoryFindMessageByIDReadsOnlyAnUnambiguousRow(t *testing.T) {
	for _, test := range []struct {
		name, json, id, wantText string
		found                    bool
	}{
		{"unique", `[{"id":"m","peer_id":"a","text":"saved"}]`, "m", "saved", true},
		{"missing", `[{"id":"m","text":"saved"}]`, "missing", "", false},
		{"empty history", `[]`, "m", "", false},
		{"exact case", `[{"id":"m","text":"lower"},{"id":"M","text":"upper"}]`, "M", "upper", true},
		{"unique legacy empty ID", `[{"text":"legacy"}]`, "", "legacy", true},
		{"distinct duplicate", `[{"id":"m","peer_id":"a","text":"first"},{"id":"m","peer_id":"b","text":"second"}]`, "m", "", false},
		{"identical duplicate", `[{"id":"m","text":"same"},{"id":"m","text":"same"}]`, "m", "", false},
		{"duplicate after unique intervening row", `[{"id":"m","text":"first"},{"id":"other"},{"id":"m","text":"last"}]`, "m", "", false},
		{"duplicate empty ID", `[{"text":"first"},{"text":"last"}]`, "", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			original := []byte(test.json)
			if err := os.WriteFile(path, original, 0600); err != nil {
				t.Fatal(err)
			}
			h := NewHistory(path)
			before := h.GetMessages()
			for i := 0; i < 3; i++ {
				got, found := h.FindMessageByID(test.id)
				if found != test.found || got.Text != test.wantText || !found && !reflect.DeepEqual(got, models.ChatMessage{}) {
					t.Fatalf("query selected an ambiguous/missing row or lost unique data: %+v %v", got, found)
				}
				got.Text = "caller edit"
			}
			if !reflect.DeepEqual(h.GetMessages(), before) {
				t.Fatal("lookup changed stored rows")
			}
			data, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(data, original) {
				t.Fatal("read-only lookup rewrote the legacy JSON", err)
			}
		})
	}
}
