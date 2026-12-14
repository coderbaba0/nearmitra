package ui

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"nearmitra-windows-app/transports/wan"
)

// StartTray preserves the legacy standalone entry. The root uses the retained
// context-aware owner below and supplies its own shutdown-request callback.
func (al *AppLauncher) StartTray(appURL string) {
	al.startTrayContext(context.Background(), appURL)
}

func (al *AppLauncher) startTrayContext(ctx context.Context, appURL string) *trayRun {
	if ctx == nil {
		r := newTrayRun(context.Background(), nil)
		r.finish(errTrayNative)
		return r
	}
	r := newTrayRun(ctx, func(hwnd, cookie uintptr) bool {
		ok, _, _ := user32.NewProc("PostMessageW").Call(hwnd, wmTrayStop, cookie, 0)
		return ok != 0
	})
	go func() {
		var nativeErr error
		defer func() { r.finish(nativeErr) }()
		if ctx.Err() != nil {
			return
		}
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		className := UTF16Ptr("NearMitraTrayWindowClass")
		windowName := UTF16Ptr("NearMitra Tray")
		hInstance, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
		var hwnd, hIcon, timer uintptr
		var classOwned, iconOwned, windowAlive, quitConsumed bool
		var tray *TrayManager
		killTimer := func() {
			if timer != 0 {
				if ok, _, _ := user32.NewProc("KillTimer").Call(hwnd, timer); ok == 0 {
					nativeErr = errTrayNative
				}
				timer = 0
			}
		}
		defer func() {
			r.detachWindow()
			killTimer()
			if tray != nil {
				tray.Close()
				al.publishTray(nil)
			}
			if windowAlive {
				if ok, _, _ := pDestroyWindow.Call(hwnd); ok == 0 {
					nativeErr = errTrayNative
				}
			}
			if classOwned {
				if ok, _, _ := user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(className)), hInstance); ok == 0 {
					nativeErr = errTrayNative
				}
			}
			if iconOwned && hIcon != 0 {
				if ok, _, _ := user32.NewProc("DestroyIcon").Call(hIcon); ok == 0 {
					nativeErr = errTrayNative
				}
			}
			if !quitConsumed {
				// Error/early cleanup can post WM_QUIT without entering the loop.
				// Do not leave that message on an OS thread returned to Go.
				var message MSG
				user32.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&message)), 0, 0x0012, 0x0012, 1)
			}
		}()
		taskbarCreated, _, _ := user32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(UTF16Ptr("TaskbarCreated"))))
		var wc WNDCLASSEX
		wc.CbSize = uint32(unsafe.Sizeof(wc))
		wc.LpfnWndProc = syscall.NewCallback(func(messageWindow, msg, wParam, lParam uintptr) uintptr {
			if msg == wmTrayStop && wParam == r.cookie {
				r.detachWindow()
				killTimer()
				if tray != nil {
					tray.Close()
				}
				if ok, _, _ := pDestroyWindow.Call(messageWindow); ok == 0 {
					nativeErr = errTrayNative
				}
				return 0
			}
			if msg == WM_DESTROY {
				windowAlive = false
				r.detachWindow()
				killTimer()
				if tray != nil {
					tray.Close()
				}
				pPostQuitMessage.Call(0)
				return 0
			}
			if ctx.Err() != nil && (msg == WM_TIMER || msg == WM_TRAYICON || msg == taskbarCreated) {
				return 0
			}
			if msg == taskbarCreated && taskbarCreated != 0 {
				if tray != nil {
					tray.Add()
				}
				return 0
			}
			switch msg {
			case WM_TIMER:
				if tray != nil && !tray.Active() {
					tray.Add()
				}
				return 0
			case WM_TRAYICON:
				if appURL == "" {
					return 0 // no window/menu actions without a configured UI target
				}
				if lParam == 0x0202 || lParam == 0x0203 {
					al.OpenAppWindow(appURL)
				} else if lParam == 0x0205 && tray != nil {
					tray.ShowContextMenu(
						func() {
							if ctx.Err() == nil {
								al.OpenAppWindow(appURL)
							}
						},
						func() {
							if ctx.Err() == nil {
								OpenFolderInExplorer(al.cfgMgr.GetConfig().SaveDirectory)
							}
						},
						func() {
							if ctx.Err() != nil {
								return
							}
							theme := "dark"
							if al.cfgMgr.GetConfig().ThemeMode == "dark" {
								theme = "light"
							}
							al.cfgMgr.SetThemeMode(theme)
						},
						func() { go al.requestProcessExit(func() { wan.GetWanService().Shutdown() }, os.Exit) },
					)
				}
				return 0
			}
			value, _, _ := pDefWindowProc.Call(messageWindow, msg, wParam, lParam)
			return value
		})
		hIcon = loadEmbeddedTrayIcon()
		iconOwned = hIcon != 0
		if hIcon == 0 {
			hIcon, _, _ = user32.NewProc("LoadIconW").Call(hInstance, 1) // shared
		}
		if hIcon == 0 {
			hIcon, _, _ = user32.NewProc("LoadImageW").Call(0, uintptr(unsafe.Pointer(UTF16Ptr(filepath.Join(filepath.Dir(mustExecutable()), "nearmitra.ico")))), 1, 32, 32, 0x0010)
			iconOwned = hIcon != 0 // LR_LOADFROMFILE, not LR_SHARED
		}
		if hIcon == 0 {
			hIcon, _, _ = user32.NewProc("LoadIconW").Call(0, 32512) // shared
		}
		wc.HInstance, wc.HIcon, wc.HIconSm, wc.LpszClassName = hInstance, hIcon, hIcon, className
		if ok, _, _ := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); ok == 0 {
			nativeErr = errTrayNative
			log.Println("[Tray] Notification window class unavailable.")
			return
		}
		classOwned = true
		hwnd, _, _ = pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(windowName)), 0, 0, 0, 0, 0, 0, 0, hInstance, 0)
		if hwnd == 0 {
			nativeErr = errTrayNative
			log.Println("[Tray] Notification window unavailable.")
			return
		}
		windowAlive = true
		tray = NewTrayManager(hwnd, hIcon)
		al.publishTray(tray)
		timer, _, _ = user32.NewProc("SetTimer").Call(hwnd, 1, 5000, 0)
		r.publishWindow(hwnd)
		var message MSG
		for {
			value, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
			if value == 0 {
				quitConsumed = true
				break
			}
			if int32(value) == -1 {
				nativeErr = errTrayNative
				break
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&message)))
			pDispatchMessage.Call(uintptr(unsafe.Pointer(&message)))
		}
	}()
	return r
}
