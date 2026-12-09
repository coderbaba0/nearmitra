package ui

import "sync"

type launcherExitHook struct {
	once sync.Once
	fn   func()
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
