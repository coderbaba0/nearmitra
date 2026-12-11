package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type diagnosticReviewOwner struct {
	ctx      context.Context
	id       int
	finished *[]int
}

func (o *diagnosticReviewOwner) Shutdown(context.Context) error {
	*o.finished = append(*o.finished, o.id)
	return nil
}

func TestDiagnosticRuntimeReviewFinalStarterCancellationRetainsBothOwners(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	var finished []int
	first, last := &diagnosticReviewOwner{id: 1, finished: &finished}, &diagnosticReviewOwner{id: 2, finished: &finished}
	runtime, err := startDiagnosticOwners(parent,
		func(ctx context.Context) (diagnosticOwner, error) { first.ctx = ctx; return first, nil },
		func(ctx context.Context) (diagnosticOwner, error) { last.ctx = ctx; cancel(); return last, nil },
	)
	if runtime == nil || !errors.Is(err, context.Canceled) || len(runtime.owners) != 2 {
		t.Fatal("final-starter cancellation was reported as success or lost partial owners", err)
	}
	if first.ctx.Err() == nil || last.ctx.Err() == nil {
		t.Fatal("composition did not cancel every admitted diagnostics owner")
	}
	if err := runtime.Shutdown(context.Background()); err != nil || !reflect.DeepEqual(finished, []int{2, 1}) {
		t.Fatal("cancelled composition did not retain reverse cleanup", err)
	}
}
