package ui

import "sync"

type launcherExitHook struct {
	once sync.Once
	fn   func()
}

// Configure only at composition before RunContext starts. This signal-only root
// stop request is used by tray and RunContext cleanup, never as an exit fallback,
// IPC command, permission grant or arbitrary callback API.
func (al *AppLauncher) SetShutdownRequest(fn func()) { al.shutdownRequest.fn = fn }

func (al *AppLauncher) requestProcessExit(stopWAN func(), exit func(int)) {
	if al.shutdownRequest.fn != nil {
		al.shutdownRequest.once.Do(al.shutdownRequest.fn)
		return
	}
	al.exitProcess(stopWAN, exit) // unchanged legacy standalone fallback
}

func (al *AppLauncher) currentTray() *TrayManager {
	al.trayMu.RLock()
	defer al.trayMu.RUnlock()
	return al.tray
}

func (al *AppLauncher) publishTray(tray *TrayManager) {
	al.trayMu.Lock()
	al.tray = tray
	al.trayMu.Unlock()
}

// SetBeforeExitHook is a composition-only hook. Configure it before Run; it is
// not a remote command or permission API. The root supplies a bounded closer.
func (al *AppLauncher) SetBeforeExitHook(fn func()) { al.exitHook.fn = fn }

func (al *AppLauncher) exitProcess(stopWAN func(), exit func(int)) {
	al.exitHook.once.Do(func() {
		if al.exitHook.fn != nil {
			al.exitHook.fn()
		}
	})
	stopWAN()
	exit(0)
}
