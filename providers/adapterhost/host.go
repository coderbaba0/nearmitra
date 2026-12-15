// Package adapterhost runs the existing authenticated adapter transport and discovery.
package adapterhost

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"nearmitra-windows-app/runtime/extensions"
	"nearmitra-windows-app/transports/lan/network"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
)

type Options struct {
	Mode             string
	StatusFile       string
	HTTPProfile      string
	CompositeProfile string
}

func Run(defaultProfile, defaultListen string, factory func(Options) (extensions.AdapterDefinition, error)) error {
	listen := flag.String("listen", defaultListen, "Explicit IPv4 bind address and port (use a LAN adapter IP for a second machine)")
	profile := flag.String("profile", "", "Stable identity/grant profile directory; keep it across restarts")
	mode := flag.String("mode", "online", "online, offline, read_error")
	stats := flag.String("stats-file", "", "Optional local numeric request-count evidence file; no secrets")
	reset := flag.Bool("reset-access", false, "Erase existing read grant before serving")
	announceIP := flag.String("announce-interface", "", "Opt-in Nearby multicast on this explicit LAN IPv4; must match --listen")
	name := flag.String("name", "", "Unverified discovery display name (does not define identity)")
	statusFile := flag.String("status-file", "", "Operator-configured local JSON file (software adapter only)")
	httpProfile := flag.String("http-profile", "", "Explicit local numeric HTTP profile JSON; no startup sensor read")
	compositeProfile := flag.String("composite-profile", "", "Explicit local cached composite profile JSON; no startup IPC or sensor read")
	flag.Parse()
	for _, arg := range flag.Args() {
		if strings.HasPrefix(arg, "-") && strings.TrimLeft(strings.SplitN(arg, "=", 2)[0], "-") == "composite-profile" {
			return fmt.Errorf("--composite-profile must be an explicit startup option before positional arguments")
		}
	}
	compositeFlags := 0
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		if !strings.HasPrefix(arg, "-") || arg == "--" {
			break
		}
		parts := strings.SplitN(arg, "=", 2)
		key := strings.TrimLeft(parts[0], "-")
		if key == "composite-profile" {
			compositeFlags++
		}
		// A value such as --name "--composite-profile" is ordinary display
		// text. Match flag.Parse's consumption instead of treating it as access.
		if option := flag.Lookup(key); option != nil && len(parts) == 1 {
			boolean, ok := option.Value.(interface{ IsBoolFlag() bool })
			if !ok || !boolean.IsBoolFlag() {
				i++
			}
		}
	}
	if compositeFlags > 1 || compositeFlags == 1 && *compositeProfile == "" {
		return fmt.Errorf("--composite-profile requires one explicit local file; duplicate or empty selections are not supported")
	}
	if *compositeProfile != "" && (*httpProfile != "" || *statusFile != "") {
		return fmt.Errorf("--composite-profile cannot be combined with --http-profile or --status-file")
	}
	if *compositeProfile != "" && *profile == "" {
		return fmt.Errorf("--composite-profile requires an explicit separate --profile identity directory")
	}
	if *compositeProfile != "" {
		host, portText, splitErr := net.SplitHostPort(*listen)
		port, portErr := strconv.Atoi(portText)
		ip := net.ParseIP(host)
		if splitErr != nil || portErr != nil || extensions.ValidateExternalEndpoint(host, port) != nil || ip == nil || !ip.IsLoopback() || *announceIP != "" {
			return fmt.Errorf("--composite-profile supports only an explicit loopback IPv4 listener without discovery; saved input belongs to this Windows desktop")
		}
	}
	if *httpProfile != "" && *profile == "" {
		return fmt.Errorf("--http-profile requires an explicit separate --profile identity directory")
	}
	definition, err := factory(Options{Mode: *mode, StatusFile: *statusFile, HTTPProfile: *httpProfile, CompositeProfile: *compositeProfile})
	if err != nil {
		return err
	}
	if *name == "" {
		*name = definition.Manifest.Name
	}
	if *profile == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		*profile = filepath.Join(dir, defaultProfile)
	}
	var counts func(extensions.SimulatorCounts)
	if *stats != "" {
		statsPath := *stats
		counts = func(c extensions.SimulatorCounts) {
			b, _ := json.MarshalIndent(c, "", "  ")
			tmp := statsPath + ".tmp"
			if os.WriteFile(tmp, b, 0600) == nil {
				os.Rename(tmp, statsPath)
			}
		}
	}
	sim, err := newHostedAdapter(filepath.Join(*profile, "identity.dpapi"), definition, counts)
	if err != nil {
		return err
	}
	if *reset {
		if err := sim.ResetAccess(); err != nil {
			return err
		}
	}
	if err := checkHostedIdentityStorage(sim); err != nil {
		return err
	}
	host, portText, err := net.SplitHostPort(*listen)
	port, parseErr := strconv.Atoi(portText)
	if err != nil || parseErr != nil || extensions.ValidateExternalEndpoint(host, port) != nil {
		return fmt.Errorf("use an explicit private-LAN/loopback IPv4 bind address and port 1024–65535; wildcard/public binds are disabled")
	}
	if *announceIP != "" {
		if err := network.ValidateExtensionAnnouncementInterface(*announceIP, host); err != nil {
			return err
		}
	}
	listener, err := net.Listen("tcp4", *listen)
	if err != nil {
		return err
	}
	defer listener.Close()
	sim.PublishCounts()
	// Pairing secret is shown only on the local owner's console, never an HTTP endpoint.
	label := definition.SourceDescription()
	fmt.Printf("%s; read-only extension contract v1\nListen: %s\nInstance: %s\nFingerprint: %s\nOne-time pairing secret: %s\n", label, listener.Addr(), sim.Identity(), sim.Fingerprint(), sim.PairingCode())
	fmt.Printf("Extension: %s\nOperation: %s\nRequested access: %s\n", definition.Manifest.ID, definition.Manifest.Capabilities[0].OperationID, definition.Manifest.RequestedPermissions[0])
	handler := withIdentityStorageNotice(sim, func(notice string) { fmt.Fprintln(os.Stderr, notice) })
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var announce func(context.Context) error
	if *announceIP != "" {
		fmt.Printf("Discovery requested on %s only; candidate announcements are not authentication.\n", *announceIP)
		announce = func(ctx context.Context) error {
			return network.AnnounceExtension(ctx, *announceIP, host, network.ExtensionAnnouncement{Type: network.ExtensionAnnouncementType, Version: 1, InstanceClaim: sim.Identity(), Name: *name, Port: port})
		}
	}
	return serveHostedAdapter(ctx, listener, sim, handler, announce)
}
