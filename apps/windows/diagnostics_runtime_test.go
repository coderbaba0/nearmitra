package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type diagnosticFixtureOwner struct{ shutdown func(context.Context) error }

func (f *diagnosticFixtureOwner) Shutdown(ctx context.Context) error { return f.shutdown(ctx) }

func TestDiagnosticRootCancelsAllBeforeReverseJoinAndKeepsPartialOwner(t *testing.T) {
	var contexts []context.Context
	var order []int
	failure := errors.New("fixture bind failed")
	starter := func(id int, err error) diagnosticStarter {
		return func(ctx context.Context) (diagnosticOwner, error) {
			contexts = append(contexts, ctx)
			return &diagnosticFixtureOwner{func(context.Context) error {
				for _, ownerCtx := range contexts {
					if ownerCtx.Err() == nil {
						t.Error("joined before all owners cancelled")
					}
				}
				order = append(order, id)
				return nil
			}}, err
		}
	}
	r, err := startDiagnosticOwners(context.Background(), starter(1, nil), starter(2, failure), starter(3, nil))
	if !errors.Is(err, failure) || len(r.owners) != 2 {
		t.Fatal("partial owner lost", err)
	}
	if err := stopDesktopDiagnostics(r); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(order, []int{2, 1}) {
		t.Fatal(order)
	}
}

func TestCancelledDiagnosticCompositionStartsNoOwner(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	r, err := startDiagnosticOwners(ctx, func(context.Context) (diagnosticOwner, error) { calls++; return nil, nil })
	if !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatal("cancelled startup", err, calls)
	}
	if err := stopDesktopDiagnostics(r); err != nil {
		t.Fatal(err)
	}
}
