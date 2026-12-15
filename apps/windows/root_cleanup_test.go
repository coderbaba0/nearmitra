package main

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func TestP6RootCleanupCancelsSiblingsBeforeOwnerAndKeepsError(t *testing.T) {
	root, cancel := context.WithCancel(context.Background())
	defer cancel()
	a, stopA := context.WithCancel(root)
	defer stopA()
	b, stopB := context.WithCancel(root)
	defer stopB()
	failure := errors.New("synthetic cleanup pending")
	err := stopRootOwner(cancel, func(ctx context.Context) error {
		if root.Err() == nil || a.Err() == nil || b.Err() == nil {
			t.Fatal("join started before root/sibling cancellation")
		}
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) > 2*time.Second || ctx.Err() != nil {
			t.Fatal("cleanup caller budget changed")
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatal("cleanup fault hidden", err)
	}
}

func TestP6RootCleanupRetainsUncooperativeStopUntilActualReturn(t *testing.T) {
	root, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	var calls atomic.Int32
	go func() {
		done <- stopRootOwner(cancel, func(context.Context) error { calls.Add(1); close(entered); <-release; return nil })
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("cleanup did not begin")
	}
	if root.Err() == nil {
		t.Fatal("blocked stop prevented root signal")
	}
	select {
	case <-done:
		t.Fatal("claimed native stop without return")
	default:
	}
	close(release)
	if err := <-done; err != nil || calls.Load() != 1 {
		t.Fatal(err, calls.Load())
	}
}

// The behavioral helper is used by every actual deferred desktop provider join.
// This guards the active root composition, rather than a separate test graph.
func TestP6ActualRootCompositionUsesCancelFirstForAllEightOwners(t *testing.T) {
	data, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "main.go", data, 0)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "runApplication" {
			continue
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			deferred, ok := node.(*ast.DeferStmt)
			if !ok {
				return true
			}
			ast.Inspect(deferred.Call, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				ident, ok := call.Fun.(*ast.Ident)
				if ok && ident.Name == "stopRootOwner" {
					count++
					if len(call.Args) != 2 {
						t.Error("invalid root cleanup")
					}
					arg, ok := call.Args[0].(*ast.Ident)
					if !ok || arg.Name != "cancelRoot" {
						t.Error("cleanup lost actual root cancellation")
					}
				}
				return true
			})
			return false
		})
	}
	if count != 8 {
		t.Fatal("actual provider joins no longer use cancel-first helper", count)
	}
}
