// Package adapterhost runs the existing authenticated adapter transport and discovery.
package adapterhost

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/network"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"time"
)

type Options struct {
	Mode        string
	StatusFile  string
	HTTPProfile string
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
	flag.Parse()
	if *httpProfile != "" && *profile == "" {
		return fmt.Errorf("--http-profile requires an explicit separate --profile identity directory")
	}
	definition, err := factory(Options{Mode: *mode, StatusFile: *statusFile, HTTPProfile: *httpProfile})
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
	counts := func(c extensions.SimulatorCounts) {
		if *stats != "" {
			b, _ := json.MarshalIndent(c, "", "  ")
			tmp := *stats + ".tmp"
			if os.WriteFile(tmp, b, 0600) == nil {
				os.Rename(tmp, *stats)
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
	counts(sim.Counts())
	// Pairing secret is shown only on the local owner's console, never an HTTP endpoint.
	label := definition.SourceDescription()
	fmt.Printf("%s; read-only extension contract v1\nListen: %s\nInstance: %s\nFingerprint: %s\nOne-time pairing secret: %s\n", label, listener.Addr(), sim.Identity(), sim.Fingerprint(), sim.PairingCode())
	fmt.Printf("Extension: %s\nOperation: %s\nRequested access: %s\n", definition.Manifest.ID, definition.Manifest.Capabilities[0].OperationID, definition.Manifest.RequestedPermissions[0])
	handler := withIdentityStorageNotice(sim, func(notice string) { fmt.Fprintln(os.Stderr, notice) })
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 4 * time.Second, WriteTimeout: 4 * time.Second, IdleTimeout: 4 * time.Second, MaxHeaderBytes: 8192}
	server.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			sim.ConnectionObserved()
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	announceError := make(chan error, 1)
	if *announceIP != "" {
		fmt.Printf("Discovery requested on %s only; candidate announcements are not authentication.\n", *announceIP)
		go func() {
			err := network.AnnounceExtension(ctx, *announceIP, host, network.ExtensionAnnouncement{Type: network.ExtensionAnnouncementType, Version: 1, InstanceClaim: sim.Identity(), Name: *name, Port: port})
			if err != nil {
				announceError <- err
				stop()
			}
		}()
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		server.Shutdown(shutdown)
	}()
	err = server.Serve(tls.NewListener(listener, sim.TLSConfig()))
	select {
	case announceErr := <-announceError:
		return announceErr
	default:
	}
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}
