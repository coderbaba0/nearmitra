// Package ui provides system tray integration and notifications for NearMitra.
package ui

import (
	_ "embed"
	"encoding/binary"
	"log"
	"sync"
	"syscall"
	"unsafe"
)

//go:embed web/favicon.ico
var embeddedTrayIcon []byte

const (
	TrayUID     = 1001
	WM_TRAYICON = 0x8000 + 7
)

type TrayManager struct {
	mu     sync.Mutex
	hwnd   uintptr
	hIcon  uintptr
	nid    NOTIFYICONDATA
	active bool
	closed bool
	notify trayNotifyFunc // called with mu held; does not reenter the manager
}

type trayNotifyFunc func(uintptr, *NOTIFYICONDATA) (bool, error)

func shellTrayNotify(operation uintptr, data *NOTIFYICONDATA) (bool, error) {
	result, _, err := pShellNotifyIcon.Call(operation, uintptr(unsafe.Pointer(data)))
	return result != 0, err
}

// NewTrayManager creates a system tray manager bound to the main window.
func NewTrayManager(hwnd uintptr, hIcon uintptr) *TrayManager {
	return newTrayManager(hwnd, hIcon, shellTrayNotify)
}

func newTrayManager(hwnd uintptr, hIcon uintptr, notify trayNotifyFunc) *TrayManager {
	tm := &TrayManager{
		hwnd:   hwnd,
		hIcon:  hIcon,
		notify: notify,
	}

	tm.nid.CbSize = uint32(unsafe.Sizeof(tm.nid))
	tm.nid.HWnd = hwnd
	tm.nid.UID = TrayUID
	tm.nid.UFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP
	tm.nid.UCallbackMessage = WM_TRAYICON
	tm.nid.HIcon = hIcon

	copyTrayText(tm.nid.SzTip[:], "NearMitra - Local AI & P2P Transfer")
	tm.Add()
	return tm
}

// ShowNotification displays a Windows balloon notification from the tray icon.
func (tm *TrayManager) ShowNotification(title, message string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if tm.closed || !tm.active {
		return
	}
	tm.nid.UFlags = NIF_INFO
	copyTrayText(tm.nid.SzInfoTitle[:], title)
	copyTrayText(tm.nid.SzInfo[:], message)
	tm.nid.DwInfoFlags = NIIF_INFO

	tm.notify(NIM_MODIFY, &tm.nid)
}

// Remove temporarily removes the icon. Legacy callers may register it again.
func (tm *TrayManager) Remove() {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.removeLocked()
}

func (tm *TrayManager) removeLocked() {
	if tm.active {
		tm.notify(NIM_DELETE, &tm.nid)
		tm.active = false
	}
}

// Close retires this manager. Explorer restart, timer and notification callbacks
// cannot register or modify its icon after terminal cleanup completes.
func (tm *TrayManager) Close() {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if tm.closed {
		return
	}
	tm.closed = true
	// A failed re-registration does not prove an older Shell icon vanished.
	// Terminal cleanup attempts deletion once even when active is uncertain.
	tm.notify(NIM_DELETE, &tm.nid)
	tm.active = false
}

func (tm *TrayManager) Active() bool {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.active
}

// ShowContextMenu renders the right-click tray context menu.
func (tm *TrayManager) ShowContextMenu(onOpen, onSaveFolder, onToggleTheme, onExit func()) {
	hwnd, ok := tm.menuWindow()
	if !ok {
		return
	}
	hMenu, _, _ := pCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer pDestroyMenu.Call(hMenu)

	pAppendMenu.Call(hMenu, MF_STRING, 1, uintptr(unsafe.Pointer(UTF16Ptr("Open NearMitra"))))
	pAppendMenu.Call(hMenu, MF_STRING, 2, uintptr(unsafe.Pointer(UTF16Ptr("Open Downloads Folder"))))
	pAppendMenu.Call(hMenu, MF_STRING, 3, uintptr(unsafe.Pointer(UTF16Ptr("Toggle Dark / Light Theme"))))
	pAppendMenu.Call(hMenu, MF_SEPARATOR, 0, 0)
	pAppendMenu.Call(hMenu, MF_STRING, 4, uintptr(unsafe.Pointer(UTF16Ptr("Exit NearMitra"))))

	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(hwnd)

	// TrackPopupMenu runs a nested message loop, including terminal cleanup.
	// Neither it nor application callbacks may run with the manager lock held.
	ret, _, _ := pTrackPopupMenu.Call(hMenu, TPM_RIGHTBUTTON|0x0100, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0) // TPM_RETURNCMD = 0x0100
	tm.dispatchMenuSelection(ret, onOpen, onSaveFolder, onToggleTheme, onExit)
}

func (tm *TrayManager) menuWindow() (uintptr, bool) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.hwnd, !tm.closed
}

func (tm *TrayManager) dispatchMenuSelection(selection uintptr, onOpen, onSaveFolder, onToggleTheme, onExit func()) {
	tm.mu.Lock()
	if tm.closed {
		tm.mu.Unlock()
		return
	}
	var callback func()
	switch selection {
	case 1:
		callback = onOpen
	case 2:
		callback = onSaveFolder
	case 3:
		callback = onToggleTheme
	case 4:
		callback = onExit
	}
	// This is callback admission, not a callback drain: a callback admitted
	// before Close may finish afterward and may itself call Remove or Close.
	tm.mu.Unlock()
	if callback != nil {
		callback()
	}
}

func copyTrayText(destination []uint16, text string) {
	clear(destination)
	value := syscall.StringToUTF16(text)
	if len(value) > len(destination) {
		value = value[:len(destination)-1]
	}
	copy(destination, value)
}

// Add is called at creation, on Explorer restart, and while registration retries.
func (tm *TrayManager) Add() bool {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if tm.closed {
		return false
	}
	tm.nid.UFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP
	active, err := tm.notify(NIM_ADD, &tm.nid)
	tm.active = active
	if !tm.active {
		log.Printf("[Tray] Shell_NotifyIcon registration failed: %v (window=%x icon=%x)", err, tm.hwnd, tm.hIcon)
	} else {
		log.Printf("[Tray] Notification icon registered")
	}
	return tm.active
}
func loadEmbeddedTrayIcon() uintptr {
	data := embeddedTrayIcon
	if len(data) < 22 || binary.LittleEndian.Uint16(data[2:4]) != 1 {
		return 0
	}
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	best := -1
	for i := 0; i < count; i++ {
		offset := 6 + 16*i
		if offset+16 > len(data) {
			break
		}
		if best < 0 || data[offset] == 32 {
			best = offset
			if data[offset] == 32 {
				break
			}
		}
	}
	if best < 0 {
		return 0
	}
	size := int(binary.LittleEndian.Uint32(data[best+8 : best+12]))
	offset := int(binary.LittleEndian.Uint32(data[best+12 : best+16]))
	if size <= 0 || offset < 0 || offset > len(data)-size {
		return 0
	}
	icon, _, _ := user32.NewProc("CreateIconFromResourceEx").Call(uintptr(unsafe.Pointer(&data[offset])), uintptr(size), 1, 0x00030000, 32, 32, 0)
	return icon
}
