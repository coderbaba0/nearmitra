// Package ui provides modern native Windows 11 standalone application launcher.
package ui

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
	"nearmitra-windows-app/providers/calling"
	"nearmitra-windows-app/providers/iot"
	"nearmitra-windows-app/providers/streaming"
	"nearmitra-windows-app/runtime/chat"
	"nearmitra-windows-app/runtime/extensions"
	"nearmitra-windows-app/transports/lan/network"
	"nearmitra-windows-app/transports/lan/transfer"
)

// AppLauncher coordinates the backend services, local embedded HTTP server, and Windows 11 App Window.
type AppLauncher struct {
	httpServer      *HTTPServer
	cfgMgr          *config.ConfigManager
	server          *transfer.TransferServer
	chatMgr         *chat.HistoryManager
	cctv            *streaming.StreamState
	signaling       *calling.CallState
	tray            *TrayManager
	trayMu          sync.RWMutex
	exitHook        launcherExitHook
	shutdownRequest launcherExitHook
}

var globalLauncher *AppLauncher

// NewAppLauncher creates the application orchestrator.
func NewAppLauncher(
	cfgMgr *config.ConfigManager,
	discovery *network.DiscoveryService,
	server *transfer.TransferServer,
	chatMgr *chat.HistoryManager,
	aiService *ai.AIService,
	cctv *streaming.StreamState,
	signaling *calling.CallState,
	iotMgr *iot.Manager,
	iotAuto *iot.AutomationEngine,
) *AppLauncher {
	httpServer := NewHTTPServer(
		cfgMgr,
		discovery,
		server,
		chatMgr,
		aiService,
		cctv,
		signaling,
		iotMgr,
		iotAuto,
	)
	return newAppLauncher(httpServer, cfgMgr, server, chatMgr, cctv, signaling)
}

// NewAppLauncherWithCatalog installs explicit local profile metadata before the
// HTTP server or its extension owner starts. Invalid metadata never falls back.
func NewAppLauncherWithCatalog(
	cfgMgr *config.ConfigManager,
	discovery *network.DiscoveryService,
	server *transfer.TransferServer,
	chatMgr *chat.HistoryManager,
	aiService *ai.AIService,
	cctv *streaming.StreamState,
	signaling *calling.CallState,
	iotMgr *iot.Manager,
	iotAuto *iot.AutomationEngine,
	catalog *extensions.LocalAdapterCatalog,
) (*AppLauncher, error) {
	httpServer, err := NewHTTPServerWithCatalog(cfgMgr, discovery, server, chatMgr, aiService, cctv, signaling, iotMgr, iotAuto, catalog)
	if err != nil {
		return nil, err
	}
	return newAppLauncher(httpServer, cfgMgr, server, chatMgr, cctv, signaling), nil
}

func newAppLauncher(httpServer *HTTPServer, cfgMgr *config.ConfigManager, server *transfer.TransferServer, chatMgr *chat.HistoryManager, cctv *streaming.StreamState, signaling *calling.CallState) *AppLauncher {

	al := &AppLauncher{
		httpServer: httpServer,
		cfgMgr:     cfgMgr,
		server:     server,
		chatMgr:    chatMgr,
		cctv:       cctv,
		signaling:  signaling,
	}
	globalLauncher = al
	return al
}

// Run retains the existing desktop entry point. Root composition uses RunContext.
func (al *AppLauncher) Run() error { return al.RunContext(context.Background()) }

// RunContext attaches the existing desktop presentation to a cancellable local
// service host. Minimized/tray mode is still not an independent headless mode.
func (al *AppLauncher) RunContext(ctx context.Context) (runErr error) {
	if ctx == nil || al.httpServer == nil {
		return errors.New("invalid local runtime composition")
	}
	var trayOwner *trayRun
	host, err := al.startLocalServices(ctx)
	if host != nil {
		defer func() {
			// On startup/runtime failure, root siblings must be cancelled before a
			// slow local callback or tray drain. Standalone mode has no root hook;
			// never take the legacy process-exit fallback from cleanup.
			if al.shutdownRequest.fn != nil {
				al.shutdownRequest.once.Do(al.shutdownRequest.fn)
			}
			stopCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			host.RequestStop()
			var cleanupErr error
			if trayOwner != nil {
				cleanupErr = trayOwner.Shutdown(stopCtx)
			}
			cleanupErr = errors.Join(cleanupErr, host.Shutdown(stopCtx))
			if cleanupErr != nil {
				log.Println("[Launcher] Local cleanup failed or remains pending; complete shutdown is not established.")
				runErr = errors.Join(runErr, cleanupErr)
			}
		}()
	}
	if err != nil {
		return err
	}
	al.setupCallbacks()
	if err := host.Context().Err(); err != nil {
		return err
	}
	appURL := fmt.Sprintf("http://127.0.0.1:%d", al.httpServer.port)
	trayOwner = al.startTrayContext(host.Context(), appURL)
	isMinimized := false
	for _, arg := range os.Args[1:] {
		if arg == "--minimized" || arg == "--tray" || arg == "--startup" {
			isMinimized = true
			break
		}
	}
	if !isMinimized {
		al.OpenAppWindow(appURL)
	} else {
		log.Println("[Launcher] Started in background System Tray on Windows startup.")
	}
	log.Println("[Launcher] Local services ready; waiting for root cancellation or HTTP termination.")
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-al.httpServer.localHTTPRun().ServeDone():
		if err := ctx.Err(); err != nil {
			return err
		}
		return errLocalHTTPStopped
	}
}

// LaunchStandaloneWindow opens or focuses the standalone app window.
func LaunchStandaloneWindow(appURL string) {
	edgePath := findEdgeExecutable()
	if edgePath != "" {
		args := []string{
			fmt.Sprintf("--app=%s", appURL),
			"--new-window",
			"--window-size=1200,780",
			"--no-first-run",
			"--no-default-browser-check",
		}

		// Browser arguments contain a one-use bootstrap ticket; never log them.
		log.Println("[Launcher] Spawning standalone app window.")
		cmd := exec.Command(edgePath, args...)
		err := cmd.Start()
		if err == nil {
			log.Println("[Launcher] Standalone GUI window process launched successfully.")
			return
		}
		log.Println("[Launcher] App window launch failed; trying existing browser fallback.")
	}

	chromePath := findChromeExecutable()
	if chromePath != "" {
		args := []string{
			fmt.Sprintf("--app=%s", appURL),
			"--new-window",
			"--window-size=1200,780",
		}
		cmd := exec.Command(chromePath, args...)
		if err := cmd.Start(); err == nil {
			log.Println("[Launcher] Chrome standalone window launched successfully.")
			return
		}
	}

	// Direct Windows ShellExecute to open in default browser in foreground
	verb := UTF16Ptr("open")
	path := UTF16Ptr(appURL)
	pShellExecute.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(path)), 0, 0, 1)
}

// OpenAppWindow launches or brings to foreground the Microsoft Edge/Chrome Standalone App Window.
func (al *AppLauncher) OpenAppWindow(appURL string) {
	authenticatedURL, err := al.httpServer.bootstrapURL()
	if err != nil {
		log.Println("[Launcher] Local session unavailable; no unauthenticated window was opened.")
		return
	}
	LaunchStandaloneWindow(authenticatedURL)
}

// receiveIncomingChat is the active transfer callback. History errors must
// reach the delivery ACK before any successful-save diagnostic/notification.
func (al *AppLauncher) receiveIncomingChat(msg models.ChatMessage) error {
	if err := al.chatMgr.AddMessage(msg); err != nil {
		return err
	}
	// Activity Logs are diagnostics, not a second copy of chat payloads.
	al.httpServer.AddLog("[CHAT] Incoming message saved.")
	if tray := al.currentTray(); tray != nil && al.cfgMgr.IsNotificationsEnabled() {
		tray.ShowNotification("NearMitra - New Message", fmt.Sprintf("%s: %s", msg.Sender, msg.Text))
	}
	return nil
}

func (al *AppLauncher) receiveCallInvite(_ string, senderName string, isVideo bool) {
	callType := "Voice"
	if isVideo {
		callType = "Video"
	}
	al.httpServer.AddLog(fmt.Sprintf("Incoming %s Call invitation received.", callType))
	if tray := al.currentTray(); tray != nil && al.cfgMgr.IsNotificationsEnabled() {
		tray.ShowNotification("NearMitra - Incoming Call", fmt.Sprintf("%s is calling (%s)", senderName, callType))
	}
}

func (al *AppLauncher) setupCallbacks() {
	if al.server != nil {
		al.server.SetCallbacks(transfer.TransferCallbacks{
			OnIncomingMessage: al.receiveIncomingChat,
			OnIncomingReaction: func(id, emoji, peerID string) {
				aliases := []string{peerID}
				for _, p := range al.httpServer.discovery.GetPeers() {
					if p.ID == peerID || p.InternetDeviceID == peerID {
						aliases = append(aliases, p.ID, p.InternetDeviceID, p.IP)
					}
				}
				if _, err := al.chatMgr.SetPeerReactionWithError(id, emoji, aliases...); err != nil {
					al.httpServer.AddLog("[CHAT] Incoming reaction could not be saved; chat history requires review.")
				}
			},
			OnTypingStatus: func(peerID string, isTyping bool) {
				al.httpServer.SetPeerTyping(peerID, isTyping)
			},
			OnCallInvite: al.receiveCallInvite,
			OnTransferProgress: func(prog models.TransferProgress) {
				al.httpServer.mu.Lock()
				updated := false
				for i, t := range al.httpServer.transfers {
					if (prog.ID != "" && t.ID == prog.ID && t.PeerID == prog.PeerID) || (prog.ID == "" && t.ID == "" && t.FileName == prog.FileName && t.PeerIP == prog.PeerIP) {
						al.httpServer.transfers[i] = prog
						updated = true
						break
					}
				}
				if !updated {
					al.httpServer.transfers = append(al.httpServer.transfers, prog)
				}
				al.httpServer.mu.Unlock()

				if tray := al.currentTray(); prog.Complete && tray != nil && al.cfgMgr.IsNotificationsEnabled() {
					tray.ShowNotification("NearMitra - Transfer Complete", fmt.Sprintf("Finished receiving %s", prog.FileName))
				}
			},
			OnStreamSignal: func(peerIP string, header models.WireHeader) {
				al.httpServer.PushStreamSignal(peerIP, header)
			},
		})
	}
}

func findEdgeExecutable() string {
	paths := []string{
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		filepath.Join(os.Getenv("LOCALAPPDATA"), `Microsoft\Edge\Application\msedge.exe`),
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}

	if runtime.GOOS == "windows" {
		if out, err := exec.Command("where", "msedge.exe").Output(); err == nil && len(out) > 0 {
			return filepath.Clean(string(out))
		}
	}

	return ""
}

func findChromeExecutable() string {
	paths := []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		filepath.Join(os.Getenv("LOCALAPPDATA"), `Google\Chrome\Application\chrome.exe`),
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}

	if runtime.GOOS == "windows" {
		if out, err := exec.Command("where", "chrome.exe").Output(); err == nil && len(out) > 0 {
			return filepath.Clean(string(out))
		}
	}

	return ""
}

func mustExecutable() string {
	path, err := os.Executable()
	if err != nil {
		return "."
	}
	return path
}
