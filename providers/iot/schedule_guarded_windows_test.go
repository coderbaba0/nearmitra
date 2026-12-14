//go:build windows

package iot

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
)

type scheduleNativeCounts struct{ factories, reads, writes int }

type scheduleNativeStore struct {
	localfile.Store
	counts *scheduleNativeCounts
}

func (s scheduleNativeStore) Read() (localfile.ReadResult, error) {
	s.counts.reads++
	return s.Store.Read()
}

func (s scheduleNativeStore) Write(data []byte) localfile.WriteResult {
	s.counts.writes++
	return s.Store.Write(data)
}

func scheduleNativeRepository(t *testing.T, path string) (*guardedRelayScheduleRepository, *scheduleNativeCounts) {
	t.Helper()
	counts := new(scheduleNativeCounts)
	return &guardedRelayScheduleRepository{path: path, factory: func(got string) (localfile.Store, error) {
		counts.factories++
		if got != path {
			t.Error("native schedule path changed")
		}
		if err := config.PrepareLocalFileParent(got, 0700); err != nil {
			return nil, err
		}
		return scheduleNativeStore{config.NewBoundedLocalFileStore(got, RelayScheduleMaxBytes), counts}, nil
	}}, counts
}

func TestScheduleGuardedNativeFirstUseAndRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new-parent", "relay-schedules.json")
	r, counts := scheduleNativeRepository(t, path)
	if rows, found, err := r.Load(path, nil); err != nil || found || rows != nil || !r.ready() {
		t.Fatal("missing native file did not establish first use")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("read created canonical schedules")
	}
	rows := scheduleLoadRows(time.Now().UTC())
	if r.Save(path, rows) != nil || counts.factories != 1 || counts.reads != 1 || counts.writes != 1 {
		t.Fatal("native first-use save failed or replaced store")
	}
	info := gatewayNativeInfo(t, path)
	lock := gatewayNativeInfo(t, path+".lock-v1")
	r2, c2 := scheduleNativeRepository(t, path)
	loaded, found, err := r2.Load(path, nil)
	if err != nil || !found || !reflect.DeepEqual(loaded, rows) || c2.writes != 0 {
		t.Fatal("native restart failed to recover saved rows")
	}
	if !os.SameFile(info, gatewayNativeInfo(t, path)) || !os.SameFile(lock, gatewayNativeInfo(t, path+".lock-v1")) {
		t.Fatal("read replaced canonical file or stable lock")
	}
}

func TestScheduleGuardedNativeNullEmptyAndLegacyWarmDecode(t *testing.T) {
	for _, data := range []string{"null", "[]", `[{"id":"first","id":"last","future":true}]`} {
		t.Run(data, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "relay-schedules.json")
			gatewayNativeSeed(t, path, []byte(data))
			prior := scheduleLoadRows(time.Now().UTC())
			prior[0].Status, prior[1].Status = "completed", "completed"
			want, err := decodeRelaySchedules([]byte(data), prior)
			if err != nil {
				t.Fatal("fixture decode failed")
			}
			r, _ := scheduleNativeRepository(t, path)
			got, found, err := r.Load(path, prior)
			if err != nil || !found || !reflect.DeepEqual(got, want) {
				t.Fatal("native guard changed legacy decoding")
			}
			if r.Save(path, got) != nil {
				t.Fatal("native legacy rows failed to save")
			}
			r2, _ := scheduleNativeRepository(t, path)
			again, found, err := r2.Load(path, nil)
			if err != nil || !found || !reflect.DeepEqual(again, got) {
				t.Fatal("native legacy roundtrip changed rows")
			}
		})
	}
}

func TestScheduleGuardedNativeCorruptAndPendingPreserveEvidence(t *testing.T) {
	for _, kind := range []string{"malformed", "type error", "pending"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "relay-schedules.json")
			body := []byte("[{")
			if kind == "type error" {
				body = []byte(`[{"id":"valid-prefix"},{"channel":"wrong"}]`)
			}
			if kind == "pending" {
				body = scheduleGuardJSON(t, scheduleLoadRows(time.Now().UTC()))
			}
			gatewayNativeSeed(t, path, body)
			info := gatewayNativeInfo(t, path)
			marker := []byte("generated schedule pending evidence")
			if kind == "pending" {
				gatewayNativeSeed(t, path+".pending-v1", marker)
			}
			r, counts := scheduleNativeRepository(t, path)
			if rows, found, err := r.Load(path, nil); err == nil || found || len(rows) != 0 || r.ready() {
				t.Fatal("corrupt/pending file supplied operations")
			}
			if r.Save(path, nil) == nil || counts.writes != 0 {
				t.Fatal("refused load allowed rewrite")
			}
			gatewayNativeBytes(t, path, body)
			if !os.SameFile(info, gatewayNativeInfo(t, path)) {
				t.Fatal("refused input identity changed")
			}
			if kind == "pending" {
				gatewayNativeBytes(t, path+".pending-v1", marker)
			}
		})
	}
}

func TestScheduleGuardedNativeReadBoundary(t *testing.T) {
	for _, extra := range []int{0, 1} {
		t.Run(map[int]string{0: "exact 8 MiB", 1: "one byte above"}[extra], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "relay-schedules.json")
			body := append([]byte("[]"), bytes.Repeat([]byte(" "), RelayScheduleMaxBytes-2+extra)...)
			gatewayNativeSeed(t, path, body)
			info := gatewayNativeInfo(t, path)
			r, counts := scheduleNativeRepository(t, path)
			rows, found, err := r.Load(path, nil)
			if extra == 0 {
				if err != nil || !found || rows == nil || len(rows) != 0 {
					t.Fatal("exact admitted native boundary refused")
				}
			} else {
				if err == nil || found || r.ready() || r.Save(path, nil) == nil || counts.writes != 0 {
					t.Fatal("oversized native input became writable")
				}
			}
			gatewayNativeBytes(t, path, body)
			if !os.SameFile(info, gatewayNativeInfo(t, path)) {
				t.Fatal("read boundary changed input identity")
			}
		})
	}
}

func TestScheduleGuardedNativeStaleOwnerCannotOverwriteSavedPlan(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay-schedules.json")
	rows := scheduleLoadRows(time.Now().UTC())
	gatewayNativeSeed(t, path, scheduleGuardJSON(t, rows))
	first, _ := scheduleNativeRepository(t, path)
	stale, counts := scheduleNativeRepository(t, path)
	if _, _, err := first.Load(path, nil); err != nil {
		t.Fatal("first native load failed")
	}
	if _, _, err := stale.Load(path, nil); err != nil {
		t.Fatal("second native load failed")
	}
	if first.Save(path, nil) != nil {
		t.Fatal("first native publish failed")
	}
	info := gatewayNativeInfo(t, path)
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("cannot inspect saved plan")
	}
	if stale.Save(path, rows) == nil || stale.ready() || counts.writes != 1 {
		t.Fatal("stale owner overwrote new plan")
	}
	if stale.Save(path, rows) == nil || counts.writes != 1 {
		t.Fatal("stale owner retried native write")
	}
	gatewayNativeBytes(t, path, saved)
	if !os.SameFile(info, gatewayNativeInfo(t, path)) {
		t.Fatal("stale write changed saved identity")
	}
}

func TestScheduleGuardedNativeUnsupportedAndWarmReadonly(t *testing.T) {
	for _, kind := range []string{"hardlink", "directory", "readonly load", "readonly after load"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "relay-schedules.json")
			body := []byte("[]")
			if kind == "directory" {
				if os.Mkdir(path, 0700) != nil {
					t.Fatal("cannot prepare generated directory")
				}
			} else {
				gatewayNativeSeed(t, path, body)
			}
			if kind == "hardlink" {
				if os.Link(path, path+"-alias") != nil {
					t.Fatal("cannot prepare generated hardlink")
				}
			}
			if kind == "readonly load" {
				if os.Chmod(path, 0400) != nil {
					t.Fatal("cannot prepare generated readonly file")
				}
				t.Cleanup(func() { _ = os.Chmod(path, 0600) })
			}
			r, counts := scheduleNativeRepository(t, path)
			_, _, err := r.Load(path, nil)
			if kind == "readonly after load" {
				if err != nil {
					t.Fatal("valid native load refused")
				}
				if os.Chmod(path, 0400) != nil {
					t.Fatal("cannot prepare generated readonly change")
				}
				t.Cleanup(func() { _ = os.Chmod(path, 0600) })
				if r.Save(path, nil) == nil || r.ready() || counts.writes != 1 {
					t.Fatal("warm readonly save accepted")
				}
			} else {
				if err == nil || r.ready() {
					t.Fatal("unsupported native target accepted")
				}
			}
			before := counts.writes
			if r.Save(path, nil) == nil || counts.writes != before {
				t.Fatal("blocked native owner rewrote target")
			}
			if kind != "directory" {
				gatewayNativeBytes(t, path, body)
			}
		})
	}
}

func TestScheduleGuardedNativePreOnRevalidatesStoredPlan(t *testing.T) {
	for _, kind := range []string{"changed revision", "readonly", "pending marker"} {
		t.Run(kind, func(t *testing.T) {
			path := scheduleGuardFixture(t)
			now := time.Now().UTC()
			body := scheduleGuardJSON(t, scheduleLoadRows(now.Add(-time.Hour)))
			gatewayNativeSeed(t, path, body)
			r, counts := scheduleNativeRepository(t, path)
			if ConfigureRelayScheduleStore(path, r.factory) != nil || LoadRelaySchedules(path) != nil {
				t.Fatal("valid bound native plan failed")
			}
			switch kind {
			case "changed revision":
				other, _ := scheduleNativeRepository(t, path)
				if _, _, err := other.Load(path, nil); err != nil || other.Save(path, nil) != nil {
					t.Fatal("cannot prepare newer native revision")
				}
				body = []byte("null")
			case "readonly":
				if os.Chmod(path, 0400) != nil {
					t.Fatal("cannot prepare generated readonly plan")
				}
				t.Cleanup(func() { _ = os.Chmod(path, 0600) })
			case "pending marker":
				gatewayNativeSeed(t, path+".pending-v1", []byte("generated pending evidence"))
			}
			info := gatewayNativeInfo(t, path)
			var powers []bool
			hardwareHTTP = &http.Client{Transport: scheduleGuardTransport{t: t, powers: &powers}}
			RunRelaySchedules(now)
			if len(powers) != 0 || counts.writes != 1 || scheduleAdmissionErrorLocked() == nil {
				t.Fatal("cached readiness bypassed changed native state before ON")
			}
			gatewayNativeBytes(t, path, body)
			if !os.SameFile(info, gatewayNativeInfo(t, path)) {
				t.Fatal("refused pre-ON commit replaced newer/preserved plan")
			}
		})
	}
}
