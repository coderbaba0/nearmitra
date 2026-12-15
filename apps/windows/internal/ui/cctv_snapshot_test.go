package ui

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"nearmitra-windows-app/providers/streaming"
)

func TestCCTVStatusSnapshotPreservesPublicShapeAndExcludesFrames(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(map[bool]string{false: "inactive", true: "active"}[enabled], func(t *testing.T) {
			stream := &streaming.StreamState{Active: enabled, IsRecording: enabled, TorchOn: enabled, SelectedFilter: streaming.CVFilter("<operator-filter>"), FrameBytes: []byte("PRIVATE-FRAME-BYTES"), OnFrameReady: func([]byte) { t.Error("status invoked the frame callback") }}
			hs := &HTTPServer{cctv: stream}
			body, err := json.Marshal(hs.cctvStatusSnapshot())
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if json.Unmarshal(body, &got) != nil || !reflect.DeepEqual(got, map[string]any{"active": enabled, "is_recording": enabled, "torch_on": enabled, "selected_filter": "<operator-filter>"}) || strings.Contains(string(body), "PRIVATE-FRAME") {
				t.Fatal("CCTV public keys/values changed or frame bytes leaked", string(body))
			}
		})
	}
}

func TestCCTVStatusSnapshotDoesNotTakeUnrelatedServerLock(t *testing.T) {
	hs := &HTTPServer{cctv: &streaming.StreamState{SelectedFilter: streaming.CVFilterNone}}
	hs.mu.Lock()
	done := make(chan struct{})
	go func() { hs.cctvStatusSnapshot(); close(done) }()
	select {
	case <-done:
		hs.mu.Unlock()
	case <-time.After(time.Second):
		hs.mu.Unlock()
		<-done
		t.Fatal("CCTV snapshot nested the unrelated server mutex")
	}
}

func TestCCTVStatusSnapshotDuringExistingFilterWrites(t *testing.T) {
	stream := &streaming.StreamState{SelectedFilter: streaming.CVFilterNone}
	hs := &HTTPServer{cctv: stream}
	var workers sync.WaitGroup
	workers.Add(1)
	go func() {
		defer workers.Done()
		for i := 0; i < 1000; i++ {
			stream.SetFilter(streaming.CVFilterMotionDetection)
			stream.SetFilter(streaming.CVFilterCropHealth)
		}
	}()
	for i := 0; i < 1000; i++ {
		got := hs.cctvStatusSnapshot()
		filter := got["selected_filter"]
		if filter != streaming.CVFilterNone && filter != streaming.CVFilterMotionDetection && filter != streaming.CVFilterCropHealth {
			t.Fatal("status read an invalid filter")
		}
		if got["active"] != false || got["is_recording"] != false || got["torch_on"] != false {
			t.Fatal("snapshot fabricated a camera/control state")
		}
	}
	workers.Wait()
}

// Native drawing is not invoked: these source guards verify that actual
// readers delegate to the snapshot, without opening any Windows UI/hardware.
func TestCCTVSnapshotProductionReadersUseOwnerSnapshot(t *testing.T) {
	set := token.NewFileSet()
	server, err := parser.ParseFile(set, "server.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var snapshot, lock token.Pos
	for _, decl := range server.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "handleState" {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if selector.Sel.Name == "cctvStatusSnapshot" {
				snapshot = call.Pos()
			}
			if selector.Sel.Name == "RLock" && !lock.IsValid() {
				lock = call.Pos()
			}
			return true
		})
	}
	if !snapshot.IsValid() || !lock.IsValid() || snapshot >= lock {
		t.Fatal("actual HTTP status must snapshot CCTV before the server mutex")
	}
	for _, file := range []string{"server.go", "views.go", "window.go"} {
		root, err := parser.ParseFile(set, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(root, func(n ast.Node) bool {
			x, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			forbidden := map[string]bool{"Active": true, "SelectedFilter": true, "IsRecording": true, "TorchOn": true, "MotionScore": true, "CropHealthStatus": true}
			if !forbidden[x.Sel.Name] {
				return true
			}
			owner := false
			if id, ok := x.X.(*ast.Ident); ok && id.Name == "streamState" {
				owner = true
			}
			if parent, ok := x.X.(*ast.SelectorExpr); ok && parent.Sel.Name == "cctv" {
				owner = true
			}
			if owner {
				t.Errorf("%s still reads a mutable CCTV scalar without its owner's snapshot", file)
			}
			return true
		})
	}
}
