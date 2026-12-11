package ui

import (
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func trayManagerTestWait(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("tray manager fixture did not settle")
	}
}

func TestTrayManagerConcurrentCloseFencesShellCalls(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releaseNotify := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseNotify()
	var notifyOnce sync.Once
	var calls, deletes, inFlight atomic.Int32
	var overlapping atomic.Bool
	manager := newTrayManager(101, 202, func(operation uintptr, data *NOTIFYICONDATA) (bool, error) {
		calls.Add(1)
		if inFlight.Add(1) != 1 {
			overlapping.Store(true)
		}
		defer inFlight.Add(-1)
		switch operation {
		case NIM_ADD:
			if data.UFlags != NIF_MESSAGE|NIF_ICON|NIF_TIP {
				t.Error("registration lost its icon, message or tooltip flags")
			}
		case NIM_MODIFY:
			notifyOnce.Do(func() { close(entered); <-release })
			title := syscall.UTF16ToString(data.SzInfoTitle[:])
			message := syscall.UTF16ToString(data.SzInfo[:])
			if data.UFlags != NIF_INFO || message != "message "+title {
				t.Error("concurrent notification mixed payloads or flags")
			}
		case NIM_DELETE:
			deletes.Add(1)
		}
		return true, nil
	})
	firstDone := make(chan struct{})
	go func() { defer close(firstDone); manager.ShowNotification("first", "message first") }()
	trayManagerTestWait(t, entered)
	closed, closing := make(chan struct{}), make(chan struct{})
	go func() { close(closing); manager.Close(); close(closed) }()
	trayManagerTestWait(t, closing)
	select {
	case <-closed:
		t.Fatal("terminal cleanup passed an actual in-flight Shell operation")
	default:
	}

	var workers sync.WaitGroup
	for i := 0; i < 24; i++ {
		workers.Add(1)
		go func(index int) {
			defer workers.Done()
			manager.Add()
			title := fmt.Sprint(index)
			manager.ShowNotification(title, "message "+title)
			manager.Active()
			manager.Close()
		}(i)
	}
	releaseNotify()
	trayManagerTestWait(t, firstDone)
	trayManagerTestWait(t, closed)
	workers.Wait()
	if manager.Active() || overlapping.Load() || deletes.Load() != 1 {
		t.Fatal("terminal cleanup did not serialize and retire its icon", deletes.Load())
	}
	before := calls.Load()
	for i := 0; i < 24; i++ {
		if manager.Add() {
			t.Fatal("terminal manager registered another icon")
		}
		manager.ShowNotification("late", "message late")
		manager.Remove()
		manager.Close()
	}
	if calls.Load() != before {
		t.Fatal("closed manager made another Shell call")
	}
}

func TestTrayManagerRemoveAllowsAddUntilClose(t *testing.T) {
	var operations []uintptr
	manager := newTrayManager(101, 202, func(operation uintptr, _ *NOTIFYICONDATA) (bool, error) {
		operations = append(operations, operation)
		return true, nil
	})
	if !manager.Active() {
		t.Fatal("constructor stopped registering the icon")
	}
	manager.ShowNotification("before", "remove")
	manager.Remove()
	manager.Remove()
	if manager.Active() {
		t.Fatal("temporary removal still reports active")
	}
	manager.ShowNotification("hidden", "must not notify")
	if !manager.Add() || !manager.Active() {
		t.Fatal("legacy temporary removal prevented re-registration")
	}
	manager.ShowNotification("after", "re-add")
	manager.Close()
	manager.Close()
	manager.Remove()
	if manager.Add() || manager.Active() {
		t.Fatal("terminal cleanup behaved like temporary removal")
	}
	manager.ShowNotification("closed", "must not notify")
	if !reflect.DeepEqual(operations, []uintptr{NIM_ADD, NIM_MODIFY, NIM_DELETE, NIM_ADD, NIM_MODIFY, NIM_DELETE}) {
		t.Fatal("registration, transient removal or terminal cleanup changed", operations)
	}
}

func TestTrayManagerCloseDeletesAfterFailedReadd(t *testing.T) {
	var operations []uintptr
	var adds int
	manager := newTrayManager(101, 202, func(operation uintptr, _ *NOTIFYICONDATA) (bool, error) {
		operations = append(operations, operation)
		if operation == NIM_ADD {
			adds++
			return adds == 1, nil
		}
		return true, nil
	})
	if !manager.Active() || manager.Add() || manager.Active() {
		t.Fatal("fixture did not retain the failed registration state")
	}
	manager.ShowNotification("unavailable", "must not notify")
	manager.Close()
	manager.Close()
	if !reflect.DeepEqual(operations, []uintptr{NIM_ADD, NIM_ADD, NIM_DELETE}) {
		t.Fatal("terminal cleanup omitted or repeated deletion after an uncertain registration", operations)
	}
}

func TestTrayManagerMenuSelectionRejectedAfterClose(t *testing.T) {
	manager := newTrayManager(101, 202, func(uintptr, *NOTIFYICONDATA) (bool, error) { return true, nil })
	if hwnd, ok := manager.menuWindow(); !ok || hwnd != 101 {
		t.Fatal("open menu lost its native window")
	}
	// Model terminal cleanup dispatched by TrackPopupMenu's nested message loop
	// before it returns the command selected by the user.
	manager.Close()
	if _, ok := manager.menuWindow(); ok {
		t.Fatal("terminal manager accepted a new menu")
	}
	callback := func() { t.Error("menu callback accepted after terminal cleanup") }
	for selection := uintptr(1); selection <= 4; selection++ {
		manager.dispatchMenuSelection(selection, callback, callback, callback, callback)
	}
	// This must return before creating or tracking a real native menu.
	manager.ShowContextMenu(callback, callback, callback, callback)
}

func TestTrayManagerMenuCallbacksMayReenterManager(t *testing.T) {
	manager := newTrayManager(101, 202, func(uintptr, *NOTIFYICONDATA) (bool, error) { return true, nil })
	var order []int
	done := make(chan struct{})
	go func() {
		defer close(done)
		callbacks := []func(){
			func() { order = append(order, 1); manager.Remove() },
			func() { order = append(order, 2); manager.Add() },
			func() { order = append(order, 3); manager.ShowNotification("title", "message") },
			func() { order = append(order, 4); manager.Close() },
		}
		manager.dispatchMenuSelection(0, callbacks[0], callbacks[1], callbacks[2], callbacks[3])
		manager.dispatchMenuSelection(1, nil, nil, nil, nil)
		for selection := uintptr(1); selection <= 4; selection++ {
			manager.dispatchMenuSelection(selection, callbacks[0], callbacks[1], callbacks[2], callbacks[3])
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("application callback ran with the tray lock held")
	}
	if !reflect.DeepEqual(order, []int{1, 2, 3, 4}) {
		t.Fatal("menu selection changed callback routing", order)
	}
}
