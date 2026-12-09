// NearMitra Desktop Application (Windows 11 Fluent UI Engine)
// Ultra-fast P2P File & Folder Transfer, Emoji Chat, Live CCTV, Dual-Tier AI Mesh, IoT Peripherals
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"nearmitra-windows-app/internal/ai"
	"nearmitra-windows-app/internal/calling"
	"nearmitra-windows-app/internal/chat"
	"nearmitra-windows-app/internal/config"
	"nearmitra-windows-app/internal/iot"
	"nearmitra-windows-app/internal/network"
	"nearmitra-windows-app/internal/streaming"
	"nearmitra-windows-app/internal/transfer"
	"nearmitra-windows-app/internal/ui"
	"nearmitra-windows-app/internal/wan"
)

type syncWriter struct {
	file *os.File
}

func (s *syncWriter) Write(p []byte) (n int, err error) {
	n, err = s.file.Write(p)
	_ = s.file.Sync()
	return
}

func main() {
	controlOptions, controlErr := parseNearbyControlOptions(os.Args[1:])
	if controlErr != nil {
		fmt.Fprintln(os.Stderr, controlErr)
		os.Exit(2)
	}
	controlDeps := defaultNearbyControlDependencies()
	if handled, code := runControlMaintenance(context.Background(), controlOptions, controlDeps, os.Stdout, os.Stderr); handled {
		if code != 0 {
			os.Exit(code)
		}
		return // Maintenance never starts desktop, discovery or live providers.
	}

	// Setup persistent logging
	logDir := filepath.Join(os.Getenv("LOCALAPPDATA"), "NearMitra")
	_ = os.MkdirAll(logDir, 0755)
	logFile, err := os.OpenFile(filepath.Join(logDir, "app.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err == nil {
		log.SetOutput(&syncWriter{file: logFile})
		defer logFile.Close()
	}

	defer func() {
		if r := recover(); r != nil {
			log.Println("[Main] Fatal panic recovered; private diagnostic details omitted.")
		}
	}()

	log.Println("=== NearMitra Windows 11 Fluent App Starting ===")

	// 0. Single Instance Check: if already running, just focus GUI window and exit
	if appURL, bootstrapErr := ui.ExistingAppURL(context.Background()); bootstrapErr == nil {
		if controlOptions != nil {
			fmt.Fprintln(os.Stderr, "NearMitra is already running; new Nearby control options were not applied. Restart explicitly to apply them.")
			log.Println("[Main] Existing instance; Nearby control startup options were not applied.")
			os.Exit(1)
		}
		log.Println("[Main] Verified same-user NearMitra instance; opening its authenticated local window.")
		ui.LaunchStandaloneWindow(appURL)
		return
	}
	conn, err := net.DialTimeout("tcp", "127.0.0.1:43880", 250*time.Millisecond)
	if err == nil {
		conn.Close()
		log.Println("[Main] Local port is occupied but authenticated bootstrap is unavailable. Close or update the existing instance before retrying.")
		if controlOptions != nil {
			fmt.Fprintln(os.Stderr, "Nearby control options were not applied: the existing local service must be resolved first.")
			os.Exit(1)
		}
		return
	}

	// Read and validate saved settings before any new control listener, history,
	// network, AI or hardware owner is initialized. Existing-instance focus and
	// explicit metadata maintenance above do not initialize a desktop runtime.
	log.Println("[Main] Initializing Config...")
	cfgMgr := config.Get()
	controlOwner, controlErr := startConfiguredControlRuntime(context.Background(), cfgMgr, controlOptions, controlDeps)
	if controlErr != nil {
		fmt.Fprintln(os.Stderr, controlErr)
		log.Println("[Main] Desktop startup refused before runtime initialization; no fallback attempted.")
		os.Exit(1)
	}
	if controlOwner != nil {
		defer controlOwner.Close()
		log.Println("[Main] Opt-in Nearby control metadata channel active with a bounded RAM approval.")
	}

	// 2. Initialize Chat History
	log.Println("[Main] Initializing Chat...")
	chatMgr := chat.GetHistory(config.NewLocalFileStore)

	// 3. Initialize AI Service
	log.Println("[Main] Initializing AI...")
	aiService := ai.Get()

	// 4. Initialize Network Discovery Service
	log.Println("[Main] Initializing Discovery...")
	discovery := network.GetDiscovery()
	discovery.Start()
	defer discovery.Stop()

	// 5. Initialize TCP Transfer Server
	log.Println("[Main] Initializing TCP Transfer Server...")
	server := transfer.GetServer()
	if err := server.Start(); err != nil {
		log.Printf("Warning: TCP Transfer server start error: %v", err)
	}
	defer server.Stop()

	// 6. Initialize CCTV Streamer & WebRTC Calling Signaling
	log.Println("[Main] Initializing CCTV and Signaling...")
	cctv := streaming.GetStream()
	signaling := calling.GetCall()

	// 7. Initialize IoT & Hardware Peripherals Hub
	log.Println("[Main] Initializing IoT...")
	if err := configureIOTGatewayStore(); err != nil {
		log.Println("[Main] Hardware settings storage binding failed; no legacy fallback was attempted.")
		return
	}
	iotMgr := iot.NewManager()
	defer iotMgr.Close()

	// 8. Initialize Internet / WAN Remote Discovery & Cloud Mesh
	log.Println("[Main] Initializing WAN Remote Discovery & Cloud Mesh...")
	wanService := wan.GetWanService()
	if err := configureWANPreferences(wanService); err != nil {
		log.Println("[Main] WAN preference storage binding failed; no legacy fallback was attempted.")
		return
	}
	if err := configureWANTrusted(wanService); err != nil {
		log.Println("[Main] WAN trusted-device storage binding failed; no legacy fallback was attempted.")
		return
	}
	wanService.Init()
	defer wanService.Shutdown()

	var appLauncher *ui.AppLauncher
	iotAuto := iot.NewAutomationEngine(iotMgr, func(eventLog string) {
		if appLauncher != nil {
			log.Printf("[IoT Event] %s", eventLog)
		}
	})
	defer iotAuto.Close()

	// 8. Launch Windows 11 Fluent Application Launcher
	log.Println("[Main] Creating App Launcher...")
	appLauncher = ui.NewAppLauncher(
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
	if controlOwner != nil {
		appLauncher.SetBeforeExitHook(func() { _ = controlOwner.Close() })
	}

	log.Println("[Main] Starting Application Launcher Run()...")
	if err := appLauncher.Run(); err != nil {
		if controlOwner != nil {
			_ = controlOwner.Close() // log.Fatalf bypasses deferred cleanup.
		}
		log.Fatalf("Application runtime error: %v", err)
		_ = os.WriteFile(filepath.Join(logDir, "panic.log"), []byte(fmt.Sprintf("%v", err)), 0644)
	}
}
