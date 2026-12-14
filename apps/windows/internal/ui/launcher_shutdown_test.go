package ui

import (
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
)

func TestOptionalControlClosesBeforeLegacyExit(t *testing.T) {
	al := &AppLauncher{}
	var order []string
	al.SetBeforeExitHook(func() { order = append(order, "control-close") })
	al.exitProcess(func() { order = append(order, "wan-stop") }, func(code int) {
		if code != 0 {
			t.Error("exit code changed")
		}
		order = append(order, "process-exit")
	})
	if !reflect.DeepEqual(order, []string{"control-close", "wan-stop", "process-exit"}) {
		t.Fatal("optional owner cleanup did not precede legacy exit", order)
	}
}

func TestOptionalControlCloseIsOnceAndDefaultExitStillWorks(t *testing.T) {
	al := &AppLauncher{}
	var closed atomic.Int32
	al.SetBeforeExitHook(func() { closed.Add(1) })
	var workers sync.WaitGroup
	for i := 0; i < 20; i++ {
		workers.Add(1)
		go func() { defer workers.Done(); al.exitProcess(func() {}, func(int) {}) }()
	}
	workers.Wait()
	if closed.Load() != 1 {
		t.Fatal("optional owner closed repeatedly")
	}
	defaultLauncher := &AppLauncher{}
	called := false
	defaultLauncher.exitProcess(func() { called = true }, func(int) {})
	if !called {
		t.Fatal("default legacy exit stopped working")
	}
}
