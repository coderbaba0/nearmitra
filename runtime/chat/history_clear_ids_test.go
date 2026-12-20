package chat

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
)

type clearIDsStore struct {
	data    []byte
	writes  int
	fail    bool
	entered chan struct{}
	release chan struct{}
}

func (s *clearIDsStore) Read() (localfile.ReadResult, error) {
	return localfile.ReadResult{Data: append([]byte(nil), s.data...), Exists: true}, nil
}
func (s *clearIDsStore) Write(value []byte) localfile.WriteResult {
	s.writes++
	if s.entered != nil {
		entered, release := s.entered, s.release
		s.entered, s.release = nil, nil
		close(entered)
		<-release
	}
	if s.fail {
		return localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("synthetic storage refusal")}
	}
	s.data = append([]byte(nil), value...)
	return localfile.WriteResult{Outcome: localfile.Committed}
}
func clearIDsFixture(t *testing.T) (*HistoryManager, *clearIDsStore) {
	t.Helper()
	rows := []models.ChatMessage{
		{ID: "alpha", PeerID: "alpha", PeerIP: "192.0.2.1", Sender: "same name", Text: "generated alpha"},
		{ID: "beta", PeerID: "beta", PeerIP: "192.0.2.1", Sender: "same name", Text: "generated beta"},
		{ID: "other", PeerID: "other", PeerIP: "192.0.2.1", Sender: "same name", Text: "generated other"},
		{ID: "legacy", PeerIP: "192.0.2.1", Sender: "same name", Text: "generated legacy"},
	}
	data, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	store := &clearIDsStore{data: data}
	return NewHistoryWithStorage("not-accessed-clear-ids.json", store), store
}

func TestHistoryClearIDsExactBoundedSetAndSingleCommit(t *testing.T) {
	hm, store := clearIDsFixture(t)
	if err := hm.ClearChatIDs([]string{"alpha", "beta"}); err != nil {
		t.Fatal(err)
	}
	rows := hm.GetMessages()
	if store.writes != 1 || len(rows) != 2 || rows[0].ID != "other" || rows[1].ID != "legacy" {
		t.Fatal("identity set was broadened or not committed together", store.writes, rows)
	}
	var persisted []models.ChatMessage
	if json.Unmarshal(store.data, &persisted) != nil || !reflect.DeepEqual(rows, persisted) {
		t.Fatal("known committed disk and cache disagree")
	}
	for _, ids := range [][]string{nil, {}, {""}, {" "}, {"alpha", "alpha"}, {strings.Repeat("a", 513)}, {string([]byte{0xff})}, make([]string, 65)} {
		if err := hm.ClearChatIDs(ids); err != ErrHistorySelection || store.writes != 1 {
			t.Fatal("invalid identity set entered persistence", err)
		}
	}
}

func TestHistoryClearIDsFailedPublicationKeepsAllAliasesAndNeighbors(t *testing.T) {
	hm, store := clearIDsFixture(t)
	before := bytes.Clone(store.data)
	rows := hm.GetMessages()
	store.fail = true
	if err := hm.ClearChatIDs([]string{"alpha", "beta"}); err != ErrHistoryStorage || store.writes != 1 {
		t.Fatal("failed publication was not reported", err, store.writes)
	}
	if !bytes.Equal(store.data, before) || !reflect.DeepEqual(rows, hm.GetMessages()) {
		t.Fatal("failed set clear partially changed history")
	}
	if err := hm.ClearChatIDs([]string{"alpha"}); err != ErrHistoryStorage || store.writes != 1 {
		t.Fatal("failed store was retried by a successor clear")
	}
}

func TestHistoryClearIDsRetainsOwnerThroughOneNativePublication(t *testing.T) {
	hm, store := clearIDsFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	store.entered, store.release = entered, release
	done := make(chan error, 1)
	go func() { done <- hm.ClearChatIDs([]string{"alpha", "beta"}) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("clear never entered native publication")
	}
	snapshot := make(chan []models.ChatMessage, 1)
	go func() { snapshot <- hm.GetMessages() }()
	select {
	case <-snapshot:
		close(release)
		<-done
		t.Fatal("snapshot escaped while native publication was still pending")
	case <-time.After(10 * time.Millisecond):
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	select {
	case rows := <-snapshot:
		if len(rows) != 2 || rows[0].ID != "other" || rows[1].ID != "legacy" || store.writes != 1 {
			t.Fatal("snapshot observed partial alias removal", rows, store.writes)
		}
	case <-time.After(time.Second):
		t.Fatal("snapshot did not retire after publication")
	}
}

func TestHistoryClearIDsAllowsMaximumDistinctDeclaredSet(t *testing.T) {
	hm, store := clearIDsFixture(t)
	ids := make([]string, 64)
	for i := range ids {
		ids[i] = fmt.Sprintf("reviewed-%d", i)
	}
	if err := hm.ClearChatIDs(ids); err != nil || store.writes != 1 || len(hm.GetMessages()) != 4 {
		t.Fatal("valid bound or unrelated rows changed", err)
	}
}

func TestHistoryClearIDsRevisionIsComparedWithTheAtomicPublication(t *testing.T) {
	hm, store := clearIDsFixture(t)
	revision := hm.SnapshotIfChanged("").Revision
	entered, release := make(chan struct{}), make(chan struct{})
	store.entered, store.release = entered, release
	done := make(chan error, 1)
	go func() { done <- hm.ClearChatIDsAtRevision([]string{"alpha", "beta"}, revision) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("reviewed clear never entered publication")
	}
	arrival := make(chan error, 1)
	go func() {
		arrival <- hm.AddMessage(models.ChatMessage{ID: "fresh", PeerID: "alpha", Text: "generated later arrival"})
	}()
	select {
	case <-arrival:
		close(release)
		<-done
		t.Fatal("arrival published through a pending native clear")
	case <-time.After(10 * time.Millisecond):
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := <-arrival; err != nil {
		t.Fatal(err)
	}
	before := bytes.Clone(store.data)
	rows := hm.GetMessages()
	if err := hm.ClearChatIDsAtRevision([]string{"alpha", "beta"}, revision); err != ErrHistoryRevision {
		t.Fatal("replayed review did not reject changed content", err)
	}
	if store.writes != 2 || !bytes.Equal(before, store.data) || !reflect.DeepEqual(rows, hm.GetMessages()) || len(rows) != 3 || rows[2].ID != "fresh" {
		t.Fatal("stale revision erased the later arrival or changed its neighbors")
	}
}

func TestHistoryClearIDsRevisionRejectsMissingMalformedOrStaleBeforeWrite(t *testing.T) {
	hm, store := clearIDsFixture(t)
	before := bytes.Clone(store.data)
	for _, revision := range []string{"", "abc", strings.Repeat("A", 64), strings.Repeat("g", 64)} {
		if err := hm.ClearChatIDsAtRevision([]string{"alpha"}, revision); err != ErrHistorySelection {
			t.Fatal("malformed revision accepted", err)
		}
	}
	if err := hm.ClearChatIDsAtRevision([]string{"alpha"}, strings.Repeat("0", 64)); err != ErrHistoryRevision {
		t.Fatal("stale well-formed revision accepted", err)
	}
	if store.writes != 0 || !bytes.Equal(before, store.data) || len(hm.GetMessages()) != 4 {
		t.Fatal("unreviewed clear entered persistence")
	}
}
