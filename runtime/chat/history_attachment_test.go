package chat

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

func attachmentFixture() map[string]interface{} {
	return map[string]interface{}{
		"items":    []interface{}{map[string]interface{}{"name": "original", "zero": float64(0)}, "tail"},
		"metadata": map[string]interface{}{"source": "fixture"},
	}
}

func mutateAttachmentFixture(value interface{}) {
	attachment := value.(map[string]interface{})
	items := attachment["items"].([]interface{})
	items[0].(map[string]interface{})["name"] = "caller mutation"
	items[1] = "changed tail"
	attachment["metadata"].(map[string]interface{})["source"] = "changed source"
	attachment["added"] = true
}

func attachmentMessage(value interface{}) models.ChatMessage {
	return models.ChatMessage{ID: "attachment-fixture", PeerID: "fixture-peer", Mine: true,
		At: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Attachment: value}
}

func assertAttachmentUnchanged(t *testing.T, history *HistoryManager) {
	t.Helper()
	rows, err := history.Snapshot()
	if err != nil || len(rows) != 1 || !reflect.DeepEqual(rows[0].Attachment, attachmentFixture()) {
		t.Fatalf("caller changed the owner attachment: status=%v rows=%#v", err, rows)
	}
}

func TestHistoryAttachmentDetachesInsertAndRefreshInputs(t *testing.T) {
	for _, refresh := range []bool{false, true} {
		t.Run(map[bool]string{false: "insert", true: "refresh"}[refresh], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			history := NewHistory(path)
			input := attachmentFixture()
			if refresh {
				if err := history.AddMessage(attachmentMessage(nil)); err != nil {
					t.Fatal(err)
				}
			}
			if err := history.AddMessage(attachmentMessage(input)); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			mutateAttachmentFixture(input)
			assertAttachmentUnchanged(t, history)
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatal("caller mutation changed saved bytes")
			}
			if changed, err := history.SetReactionWithError("attachment-fixture", "fixture-reaction"); err != nil || !changed {
				t.Fatal("later explicit reaction failed", changed, err)
			}
			reloaded := NewHistory(path)
			assertAttachmentUnchanged(t, reloaded)
			if reloaded.GetMessages()[0].Reaction != "fixture-reaction" {
				t.Fatal("explicit reaction no longer persists")
			}
		})
	}
}

func TestHistoryAttachmentDetachesEveryPublicQuery(t *testing.T) {
	queries := map[string]func(*testing.T, *HistoryManager) models.ChatMessage{
		"snapshot": func(t *testing.T, h *HistoryManager) models.ChatMessage {
			rows, err := h.Snapshot()
			if err != nil {
				t.Fatal(err)
			}
			return rows[0]
		},
		"all messages": func(_ *testing.T, h *HistoryManager) models.ChatMessage { return h.GetMessages()[0] },
		"find": func(t *testing.T, h *HistoryManager) models.ChatMessage {
			row, found := h.FindMessageByID("attachment-fixture")
			if !found {
				t.Fatal("fixture row not found")
			}
			return row
		},
		"peer messages": func(_ *testing.T, h *HistoryManager) models.ChatMessage {
			return h.GetMessagesForPeer("fixture-peer", "", false)[0]
		},
	}
	for name, query := range queries {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			initial := NewHistory(path)
			if err := initial.AddMessage(attachmentMessage(attachmentFixture())); err != nil {
				t.Fatal(err)
			}
			// Include graphs decoded from disk, rather than only insertion copies.
			history := NewHistory(path)
			retained := query(t, history)
			mutateAttachmentFixture(retained.Attachment)
			assertAttachmentUnchanged(t, history)
			if changed, err := history.SetReactionWithError("attachment-fixture", "explicit"); err != nil || !changed {
				t.Fatal("reaction failed", changed, err)
			}
			assertAttachmentUnchanged(t, NewHistory(path))
			if retained.Reaction != "" {
				t.Fatal("owner update mutated a retained query result")
			}
		})
	}
}

func TestHistoryAttachmentPreservesJSONShapesAndScalarTypes(t *testing.T) {
	var nilMap map[string]interface{}
	var nilSlice []interface{}
	for name, value := range map[string]interface{}{
		"nil":         nil,
		"nil map":     nilMap,
		"empty map":   map[string]interface{}{},
		"nil slice":   nilSlice,
		"empty slice": []interface{}{},
		"nested scalars": map[string]interface{}{"nilMap": nilMap, "nilSlice": nilSlice,
			"emptyMap": map[string]interface{}{}, "emptySlice": []interface{}{},
			"false": false, "zero": int32(0), "number": json.Number("1.25"),
			"array": []interface{}{nil, float64(0), "", true}},
	} {
		t.Run(name, func(t *testing.T) {
			history := NewHistory(filepath.Join(t.TempDir(), "history.json"))
			message := attachmentMessage(value)
			if err := history.AddMessage(message); err != nil {
				t.Fatal(err)
			}
			got := history.GetMessages()[0]
			if !reflect.DeepEqual(got, message) {
				t.Fatalf("concrete attachment shape/type changed: got=%#v want=%#v", got.Attachment, value)
			}
			before, err := json.Marshal(message)
			if err != nil {
				t.Fatal(err)
			}
			after, err := json.Marshal(got)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatal("attachment public JSON shape changed")
			}
		})
	}
}

func TestHistoryAttachmentInvalidGraphsKeepValidationBeforeCopy(t *testing.T) {
	cycleMap := map[string]interface{}{}
	cycleMap["self"] = cycleMap
	cycleSlice := make([]interface{}, 1)
	cycleSlice[0] = cycleSlice
	for name, value := range map[string]interface{}{
		"map cycle": cycleMap, "slice cycle": cycleSlice,
		"function":  map[string]interface{}{"invalid": func() {}},
		"nonfinite": []interface{}{math.NaN()},
	} {
		t.Run(name, func(t *testing.T) {
			history := NewHistory(filepath.Join(t.TempDir(), "history.json"))
			if err := history.AddMessage(attachmentMessage(attachmentFixture())); err != nil {
				t.Fatal(err)
			}
			writes := 0
			history.writeFile = func(path string, body []byte, mode os.FileMode) error {
				writes++
				return os.WriteFile(path, body, mode)
			}
			invalid := attachmentMessage(value) // Refresh also must not clone before validation.
			if err := history.AddMessage(invalid); err != ErrHistoryCandidate || writes != 0 || history.StorageError() != nil {
				t.Fatal("invalid graph bypassed original validation", err, writes, history.StorageError())
			}
			assertAttachmentUnchanged(t, history)
			if err := history.AddMessage(attachmentMessage(attachmentFixture())); err != nil || writes != 1 {
				t.Fatal("rejected graph poisoned the healthy owner", err, writes)
			}
		})
	}
}

type attachmentNamedMap map[string]interface{}
type attachmentNamedSlice []interface{}
type attachmentMarshaler struct{ calls int }

func (m *attachmentMarshaler) MarshalJSON() ([]byte, error) {
	m.calls++
	return []byte(`{"custom":true}`), nil
}

func TestHistoryAttachmentPreservesCustomTypesWithoutExtraMarshaling(t *testing.T) {
	history := NewHistory(filepath.Join(t.TempDir(), "history.json"))
	custom := &attachmentMarshaler{}
	namedMap := attachmentNamedMap{"value": "original"}
	namedSlice := attachmentNamedSlice{"original"}
	input := map[string]interface{}{"custom": custom, "namedMap": namedMap, "namedSlice": namedSlice}
	if err := history.AddMessage(attachmentMessage(input)); err != nil || custom.calls != 1 {
		t.Fatal("insert changed custom marshaler behavior", err, custom.calls)
	}
	for _, row := range []models.ChatMessage{history.GetMessages()[0], history.GetMessagesForPeer("fixture-peer", "", false)[0]} {
		got := row.Attachment.(map[string]interface{})
		if got["custom"] != custom || reflect.TypeOf(got["namedMap"]) != reflect.TypeOf(namedMap) || reflect.TypeOf(got["namedSlice"]) != reflect.TypeOf(namedSlice) {
			t.Fatal("unknown concrete custom type was normalized or replaced")
		}
	}
	if _, ok := history.FindMessageByID("attachment-fixture"); !ok || custom.calls != 1 {
		t.Fatal("query marshaled a custom attachment")
	}
	if changed, err := history.SetReactionWithError("attachment-fixture", "explicit"); err != nil || !changed || custom.calls != 2 {
		t.Fatal("reaction changed existing single-marshal behavior", err, custom.calls)
	}
	// Named/custom reference types deliberately retain legacy semantics. The
	// ownership guarantee is limited to exact builtin JSON maps and slices.
	namedMap["value"] = "legacy alias"
	namedSlice[0] = "legacy alias"
	got := history.GetMessages()[0].Attachment.(map[string]interface{})
	if got["namedMap"].(attachmentNamedMap)["value"] != "legacy alias" || got["namedSlice"].(attachmentNamedSlice)[0] != "legacy alias" {
		t.Fatal("unknown named type semantics changed")
	}
}

func TestHistoryAttachmentDetachesBeforeWriterCallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	history := NewHistory(path)
	input := attachmentFixture()
	writes := 0
	history.writeFile = func(path string, body []byte, mode os.FileMode) error {
		writes++
		if len(history.messages) != 0 {
			t.Error("candidate was published before writer success")
		}
		mutateAttachmentFixture(input)
		return os.WriteFile(path, body, mode)
	}
	if err := history.AddMessage(attachmentMessage(input)); err != nil || writes != 1 {
		t.Fatal("insert failed", err, writes)
	}
	assertAttachmentUnchanged(t, history)
	assertAttachmentUnchanged(t, NewHistory(path))
}
