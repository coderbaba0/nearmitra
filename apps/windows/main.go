// NearMitra Desktop Application (Windows 11 Fluent UI Engine)
// Ultra-fast P2P File & Folder Transfer, Emoji Chat, Live CCTV, Dual-Tier AI Mesh, IoT Peripherals
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"time"

	"nearmitra-windows-app/apps/windows/internal/ui"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/runtimeapi"
	"nearmitra-windows-app/providers/ai"
	"nearmitra-windows-app/providers/calling"
	"nearmitra-windows-app/providers/iot"
	"nearmitra-windows-app/providers/streaming"
	"nearmitra-windows-app/runtime/chat"
	"nearmitra-windows-app/runtime/extensions"
	"nearmitra-windows-app/runtime/resourcehost"
	"nearmitra-windows-app/transports/lan/network"
	"nearmitra-windows-app/transports/lan/transfer"
	"nearmitra-windows-app/transports/wan"
)

func main() { os.Exit(runApplication()) }

// Return through this frame so startup errors and root cancellation run cleanup.
func runApplication() (exitCode int) {
	runtimeOptions, runtimeErr := parseRuntimeOptions(os.Args[1:])
	if runtimeErr != nil {
		fmt.Fprintln(os.Stderr, runtimeErr)
		return 2
	}
	if runtimeOptions.command != "" {
		commandCtx, cancelCommand := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancelCommand()
		return runRuntimeCommand(commandCtx, runtimeOptions, os.Stdout, os.Stderr)
	}
	httpProfilePaths, compositeProfilePaths, profileErr := parseExternalProfileOptions(os.Args[1:])
	if profileErr != nil {
		fmt.Fprintln(os.Stderr, profileErr)
		return 2
	}
	controlOptions, controlErr := parseNearbyControlOptions(os.Args[1:])
	if controlErr != nil {
		fmt.Fprintln(os.Stderr, controlErr)
		return 2
	}
	hasProfiles := len(httpProfilePaths)+len(compositeProfilePaths) != 0
	if hasProfiles && controlOptions != nil && controlOptions.mode != "listen" {
		fmt.Fprintln(os.Stderr, "External profiles are desktop startup options and cannot be combined with Nearby maintenance commands.")
		return 2
	}
	controlDeps := defaultNearbyControlDependencies()
	if handled, code := runControlMaintenance(context.Background(), controlOptions, controlDeps, os.Stdout, os.Stderr); handled {
		if code != 0 {
			return code
		}
		return 0 // Maintenance never starts desktop, discovery or live providers.
	}

	// Diagnostics are separate from saved resource data. Full or unsupported
	// files are kept; no rotation, truncation or unsafe fallback is performed.
	diagnostics := openDesktopDiagnostics(os.Getenv("LOCALAPPDATA"), os.Stderr)
	log.SetOutput(diagnostics.output())
	defer diagnostics.close()

	defer func() {
		if r := recover(); r != nil {
			exitCode = 1
			diagnostics.recordPanic()
			log.Println("[Main] Fatal panic recovered; private diagnostic details omitted.")
		}
	}()

	rootCtx, cancelRoot := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancelRoot()

	log.Println("=== NearMitra Windows 11 Fluent App Starting ===")

	// 0. Single Instance Check: if already running, just focus GUI window and exit
	if bootstrap := audioipc.ReadUIBootstrap(rootCtx); bootstrap.Available {
		if controlOptions != nil || hasProfiles || runtimeOptions.headless {
			fmt.Fprintln(os.Stderr, "NearMitra is already running; new control or external-profile options were not applied. Restart explicitly to apply them.")
			log.Println("[Main] Existing instance; explicit startup options were not applied.")
			return 1
		}
		// A resource-only host has no desktop page. Do not launch a browser or
		// transfer its attachment ticket into a non-existent UI.
		id, _ := commandID()
		probeCtx, stopProbe := context.WithTimeout(rootCtx, 3*time.Second)
		client := newRuntimeClient()
		client.bootstrap = func(context.Context) audioipc.UIBootstrap { return bootstrap }
		probe, probeErr := client.execute(probeCtx, runtimeapi.Request{Version: 1, RequestID: id, Operation: "status"})
		stopProbe()
		if probeErr == nil && probe.Mode == "headless" {
			fmt.Fprintln(os.Stderr, "NearMitra resource-only runtime is already running. Stop it explicitly before opening the desktop.")
			return 0
		}
		appURL, bootstrapErr := ui.ExistingAppURL(rootCtx)
		if bootstrapErr != nil {
			fmt.Fprintln(os.Stderr, "Existing runtime attachment failed; no new runtime was started.")
			return 1
		}
		log.Println("[Main] Verified same-user NearMitra instance; opening its authenticated local window.")
		if runtimeOptions.p8Home {
			appURL, bootstrapErr = ui.P8HomeURL(appURL)
			if bootstrapErr != nil {
				fmt.Fprintln(os.Stderr, "P8 Home attachment URL was invalid; no window opened.")
				return 1
			}
		}
		ui.LaunchStandaloneWindow(appURL)
		return 0
	}
	conn, err := net.DialTimeout("tcp", "127.0.0.1:43880", 250*time.Millisecond)
	if err == nil {
		conn.Close()
		log.Println("[Main] Local port is occupied but authenticated bootstrap is unavailable. Close or update the existing instance before retrying.")
		if controlOptions != nil || hasProfiles || runtimeOptions.headless {
			fmt.Fprintln(os.Stderr, "Explicit startup options were not applied: the existing local service must be resolved first.")
			return 1
		}
		return 0
	}
	// Explicit local profiles supply metadata only. Validate all files before
	// starting desktop providers; no remote manifest or discovery can register one.
	profileCatalog, profileErr := extensions.LoadLocalAdapterCatalog(httpProfilePaths, compositeProfilePaths)
	if profileErr != nil {
		fmt.Fprintln(os.Stderr, "External profiles could not be loaded; startup refused. Review the explicit local files and restart.")
		log.Println("[Main] Invalid local extension profiles; no desktop providers were initialized.")
		return 2
	}
	if runtimeOptions.headless {
		host, err := resourcehost.New(profileCatalog)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Resource-only runtime composition failed; no legacy providers were initialized.")
			return 1
		}
		host.SetShutdownRequest(cancelRoot)
		if err := host.Run(rootCtx); err != nil && err != context.Canceled {
			fmt.Fprintln(os.Stderr, "Resource-only runtime failed or cleanup remains pending.")
			return 1
		}
		return 0
	}

	// Read and validate saved settings before any new control listener, history,
	// network, AI or hardware owner is initialized. Existing-instance focus and
	// explicit metadata maintenance above do not initialize a desktop runtime.
	log.Println("[Main] Initializing Config...")
	cfgMgr := config.Get()
	controlOwner, controlErr := startConfiguredControlRuntime(rootCtx, cfgMgr, controlOptions, controlDeps)
	if controlErr != nil {
		fmt.Fprintln(os.Stderr, controlErr)
		log.Println("[Main] Desktop startup refused before runtime initialization; no fallback attempted.")
		return 1
	}
	if controlOwner != nil {
		defer func() {
			if err := stopRootOwner(cancelRoot, func(context.Context) error { return controlOwner.Close() }); err != nil {
				exitCode = 1
				log.Println("[Main] Optional control cleanup failed or remains pending.")
			}
		}()
		log.Println("[Main] Opt-in Nearby control metadata channel active with a bounded RAM approval.")
	}

	// Bind lazy diagnostics before any desktop getter. The headless branch above
	// never initializes these owners. Install cleanup even for partial startup.
	diagnosticRuntime, diagnosticErr := startDesktopDiagnostics(rootCtx)
	defer func() {
		if err := stopRootOwner(cancelRoot, diagnosticRuntime.Shutdown); err != nil {
			exitCode = 1
			log.Println("[Main] Diagnostic refresh cleanup failed or remains pending.")
		}
	}()
	if diagnosticErr != nil {
		if rootCtx.Err() != nil {
			return 0
		}
		log.Println("[Main] Diagnostic refresh owner could not start.")
		return 1
	}
	if rootCtx.Err() != nil {
		return 0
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
	if err := discovery.StartContext(rootCtx); err != nil {
		if rootCtx.Err() != nil {
			return 0
		}
		log.Println("[Main] Discovery owner could not start.")
		return 1
	}
	defer func() {
		if err := stopRootOwner(cancelRoot, discovery.Shutdown); err != nil {
			exitCode = 1
			log.Println("[Main] Discovery cleanup failed or remains pending.")
		}
	}()

	// Bind call timer/control ownership before incoming transfer can dispatch.
	signaling := calling.GetCall()
	callRuntime, callErr := signaling.StartContext(rootCtx)
	if callRuntime != nil {
		defer func() {
			if err := stopRootOwner(cancelRoot, callRuntime.Shutdown); err != nil {
				exitCode = 1
				log.Println("[Main] Call timer/control cleanup failed or remains pending.")
			}
		}()
	}
	if callErr != nil {
		if rootCtx.Err() != nil {
			return 0
		}
		log.Println("[Main] Call timer/control owner could not start.")
		return 1
	}
	if rootCtx.Err() != nil {
		return 0
	}

	// 5. Initialize TCP Transfer Server
	log.Println("[Main] Initializing TCP Transfer Server...")
	server := transfer.GetServer()
	transferOwner, transferErr := server.StartOwnedContext(rootCtx)
	if transferErr != nil {
		log.Println("[Main] TCP transfer runtime unavailable; no fallback listener started.")
		if transferOwner == nil {
			if rootCtx.Err() != nil {
				return 0
			}
			return 1
		}
	}
	if transferOwner != nil {
		defer func() {
			if err := stopRootOwner(cancelRoot, transferOwner.Shutdown); err != nil {
				exitCode = 1
				log.Println("[Main] Incoming transfer cleanup failed or remains pending.")
			}
		}()
	}
	if rootCtx.Err() != nil {
		return 0
	}

	// 6. Initialize CCTV Streamer & WebRTC Calling Signaling
	log.Println("[Main] Initializing CCTV and Signaling...")
	cctv := streaming.GetStream()

	// 7. Initialize IoT & Hardware Peripherals Hub
	log.Println("[Main] Initializing IoT...")
	if err := configureIOTGatewayStore(); err != nil {
		log.Println("[Main] Hardware settings storage binding failed; no legacy fallback was attempted.")
		return 1
	}
	if err := configureIOTScheduleStore(); err != nil {
		log.Println("[Main] Relay schedule storage binding failed; no legacy fallback was attempted.")
		return 1
	}
	iotMgr, iotErr := iot.NewManagerContext(rootCtx)
	if iotMgr != nil {
		defer func() {
			if err := stopRootOwner(cancelRoot, iotMgr.Shutdown); err != nil {
				exitCode = 1
				log.Println("[Main] IoT schedule cleanup failed or remains pending.")
			}
		}()
	}
	if iotErr != nil {
		if rootCtx.Err() != nil {
			return 0
		}
		log.Println("[Main] IoT schedule owner could not start.")
		return 1
	}
	if rootCtx.Err() != nil {
		return 0
	}

	// 8. Initialize Internet / WAN Remote Discovery & Cloud Mesh
	log.Println("[Main] Initializing WAN Remote Discovery & Cloud Mesh...")
	wanService := wan.GetWanService()
	if err := configureWANPreferences(wanService); err != nil {
		log.Println("[Main] WAN preference storage binding failed; no legacy fallback was attempted.")
		return 1
	}
	if err := configureWANTrusted(wanService); err != nil {
		log.Println("[Main] WAN trusted-device storage binding failed; no legacy fallback was attempted.")
		return 1
	}
	if rootCtx.Err() != nil {
		return 0
	}
	wanRuntime, wanErr := wanService.InitContext(rootCtx)
	if wanRuntime != nil {
		defer func() {
			if err := stopRootOwner(cancelRoot, wanRuntime.Shutdown); err != nil {
				exitCode = 1
				log.Println("[Main] WAN cleanup failed or remains pending.")
			}
		}()
	}
	if wanErr != nil {
		if rootCtx.Err() != nil {
			return 0
		}
		log.Println("[Main] WAN lifetime could not start.")
		return 1
	}
	if rootCtx.Err() != nil {
		return 0
	}

	var appLauncher *ui.AppLauncher
	iotAuto, automationErr := iot.NewAutomationEngineContext(rootCtx, iotMgr, func(eventLog string) {
		if appLauncher != nil {
			log.Printf("[IoT Event] %s", eventLog)
		}
	})
	if iotAuto != nil {
		defer func() {
			if err := stopRootOwner(cancelRoot, iotAuto.Shutdown); err != nil {
				exitCode = 1
				log.Println("[Main] IoT automation cleanup failed or remains pending.")
			}
		}()
	}
	if automationErr != nil {
		if rootCtx.Err() != nil {
			return 0
		}
		log.Println("[Main] IoT automation owner could not start.")
		return 1
	}
	if rootCtx.Err() != nil {
		return 0
	}

	// 8. Launch Windows 11 Fluent Application Launcher
	log.Println("[Main] Creating App Launcher...")
	appLauncher, err = ui.NewAppLauncherWithCatalog(
		cfgMgr,
		discovery,
		server,
		chatMgr,
		aiService,
		cctv,
		signaling,
		iotMgr,
		iotAuto,
		profileCatalog,
	)
	if err != nil {
		log.Println("[Main] Local extension composition refused; no fallback was attempted.")
		return 1
	}
	appLauncher.SetShutdownRequest(cancelRoot)
	appLauncher.SetP8Home(runtimeOptions.p8Home)
	appLauncher.ConfigureRuntimeCommands(cancelRoot)
	if controlOwner != nil {
		appLauncher.SetBeforeExitHook(func() { _ = controlOwner.Close() })
	}

	log.Println("[Main] Starting Application Launcher Run()...")
	if err := appLauncher.RunContext(rootCtx); err != nil {
		if rootCtx.Err() != nil && err == context.Canceled {
			log.Println("[Main] Root cancellation requested; returning through runtime cleanup.")
			return 0
		}
		diagnostics.recordPanic()
		log.Println("[Main] Application runtime failed or cleanup remains pending; private details omitted.")
		return 1
	}
	return 0
}
