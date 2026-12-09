package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	peeridentity "nearmitra-windows-app/internal/identity"
	"nearmitra-windows-app/internal/nearbycontrol"
	"nearmitra-windows-app/internal/nearbytransport"
)

// These private maintenance/startup options never change legacy configuration
// or grants. An ordinary desktop invocation does not touch this namespace.
type nearbyControlOptions struct {
	mode      string
	address   string
	peerPin   string
	serverPin string
	scope     string
	lifetime  time.Duration
	serial    nearbytransport.SerialEndpoint
	rfcomm    nearbytransport.RFCOMMEndpoint
}

func parseNearbyControlOptions(args []string) (*nearbyControlOptions, error) {
	var selected []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(strings.TrimLeft(arg, "-"), "nearby-control-") || !strings.HasPrefix(arg, "-") {
			continue // Preserve existing --tray/--startup/--minimized handling.
		}
		selected = append(selected, arg)
		if !strings.Contains(arg, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
			i++
			selected = append(selected, args[i])
		}
	}
	if len(selected) == 0 {
		return nil, nil
	}
	fs := flag.NewFlagSet("nearby-control", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // Do not echo arguments or local paths on errors.
	initialize := fs.Bool("nearby-control-init", false, "explicitly create a new control identity")
	check := fs.String("nearby-control-check", "", "check one approved control endpoint")
	serialCheck := fs.String("nearby-control-serial-check", "", "check an explicitly selected COM port (fixed 8N1)")
	baud := fs.Uint64("nearby-control-baud", 0, "explicit serial baud rate")
	rfcommCheck := fs.String("nearby-control-rfcomm-check", "", "check an explicitly selected OS-paired Bluetooth address")
	channel := fs.Uint64("nearby-control-channel", 0, "explicit RFCOMM service channel (1 through 30)")
	listen := fs.String("nearby-control-listen", "", "opt in for this process only")
	peerPin := fs.String("nearby-control-peer-pin", "", "approved client SPKI")
	serverPin := fs.String("nearby-control-server-pin", "", "approved server SPKI")
	scope := fs.String("nearby-control-scope", "", "exact metadata scope")
	lifetime := fs.Duration("nearby-control-lifetime", 0, "RAM approval lifetime, at most ten minutes")
	invalid := errors.New("invalid Nearby control options: choose init, check with server-pin, serial-check with baud and server-pin, rfcomm-check with channel and server-pin, or listen with peer-pin, exact scope and lifetime")
	if fs.Parse(selected) != nil || fs.NArg() != 0 {
		return nil, invalid
	}
	// Repeated options are mistakes, not implicit last-writer authorization.
	seen := map[string]bool{}
	duplicate := false
	for _, arg := range selected {
		if !strings.HasPrefix(arg, "-") {
			continue
		}
		key := strings.TrimLeft(strings.SplitN(arg, "=", 2)[0], "-")
		if seen[key] {
			duplicate = true
		}
		seen[key] = true
	}
	if duplicate {
		return nil, invalid
	}
	if *initialize {
		if len(seen) != 1 {
			return nil, invalid
		}
		return &nearbyControlOptions{mode: "init"}, nil
	}
	if *serialCheck != "" {
		if len(seen) != 3 || !seen["nearby-control-baud"] || !seen["nearby-control-server-pin"] || *baud > uint64(^uint32(0)) || !peeridentity.ValidSPKIPin(*serverPin) {
			return nil, invalid
		}
		endpoint := nearbytransport.SerialEndpoint{Port: *serialCheck, Baud: uint32(*baud)}
		if nearbytransport.ValidateSerialEndpoint(endpoint) != nil {
			return nil, invalid
		}
		return &nearbyControlOptions{mode: "serial-check", serverPin: *serverPin, serial: endpoint}, nil
	}
	if *rfcommCheck != "" {
		if len(seen) != 3 || !seen["nearby-control-channel"] || !seen["nearby-control-server-pin"] || *channel < 1 || *channel > 30 || !peeridentity.ValidSPKIPin(*serverPin) {
			return nil, invalid
		}
		endpoint := nearbytransport.RFCOMMEndpoint{Address: *rfcommCheck, Channel: uint8(*channel)}
		if nearbytransport.ValidateRFCOMMEndpoint(endpoint) != nil {
			return nil, invalid
		}
		return &nearbyControlOptions{mode: "rfcomm-check", serverPin: *serverPin, rfcomm: endpoint}, nil
	}
	if *check != "" {
		if len(seen) != 2 || !validControlAddress(*check) || !peeridentity.ValidSPKIPin(*serverPin) {
			return nil, invalid
		}
		return &nearbyControlOptions{mode: "check", address: *check, serverPin: *serverPin}, nil
	}
	if *listen == "" || len(seen) != 4 || !validControlAddress(*listen) || !peeridentity.ValidSPKIPin(*peerPin) || *scope != nearbycontrol.DescribeOperation || *lifetime <= 0 || *lifetime > 10*time.Minute {
		return nil, invalid
	}
	return &nearbyControlOptions{mode: "listen", address: *listen, peerPin: *peerPin, scope: *scope, lifetime: *lifetime}, nil
}

func validControlAddress(address string) bool {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.To4() == nil || strings.Contains(host, ":") || (!ip.IsPrivate() && !ip.IsLoopback()) {
		return false
	}
	n, err := strconv.Atoi(port)
	// Leave the existing desktop, discovery and transfer ports exclusively to
	// their current owners. This channel has no default/wildcard/public bind.
	return err == nil && n >= 1024 && n <= 65535 && n != 43880 && n != 43888 && n != 43889
}

func nearbyControlIdentityPath() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	volume := filepath.VolumeName(base)
	if base == "" || !filepath.IsAbs(base) || len(volume) != 2 || volume[1] != ':' || !((volume[0] >= 'A' && volume[0] <= 'Z') || (volume[0] >= 'a' && volume[0] <= 'z')) {
		return "", errors.New("Nearby control needs a local Windows user profile")
	}
	return filepath.Join(base, "NearMitra", "Identity", "nearby-control-v1.dpapi"), nil
}

type controlRuntime interface {
	Addr() net.Addr
	Close() error
}

// Composition seams are private and used by both real root startup and tests.
// They do not create a second identity/resource authority.
type nearbyControlDependencies struct {
	path           func() (string, error)
	provision      func(string) (string, error)
	load           func(string) (*nearbycontrol.Identity, error)
	start          func(context.Context, nearbycontrol.Config, *nearbycontrol.Identity) (controlRuntime, error)
	describe       func(context.Context, string, *nearbycontrol.Identity, string) (nearbycontrol.Description, error)
	describeSerial func(context.Context, nearbytransport.SerialEndpoint, *nearbycontrol.Identity, string) (nearbycontrol.Description, error)
	describeRFCOMM func(context.Context, nearbytransport.RFCOMMEndpoint, *nearbycontrol.Identity, string) (nearbycontrol.Description, error)
}

func defaultNearbyControlDependencies() nearbyControlDependencies {
	return nearbyControlDependencies{
		path: nearbyControlIdentityPath, provision: nearbycontrol.ProvisionIdentity, load: nearbycontrol.LoadIdentity,
		start: func(ctx context.Context, cfg nearbycontrol.Config, identity *nearbycontrol.Identity) (controlRuntime, error) {
			return nearbycontrol.Start(ctx, cfg, identity)
		},
		describe:       nearbycontrol.Describe,
		describeSerial: describeNearbySerial,
		describeRFCOMM: describeNearbyRFCOMM,
	}
}

func runControlMaintenance(ctx context.Context, options *nearbyControlOptions, deps nearbyControlDependencies, stdout, stderr io.Writer) (bool, int) {
	if options == nil || options.mode == "listen" {
		return false, 0
	}
	fail := func(message string) (bool, int) { fmt.Fprintln(stderr, message); return true, 1 }
	if ctx.Err() != nil {
		return fail("Nearby control operation cancelled")
	}
	path, err := deps.path()
	if err != nil {
		return fail("Nearby control identity unavailable: a local Windows user profile is required")
	}
	if options.mode == "init" {
		pin, err := deps.provision(path)
		if err != nil {
			return fail("Nearby control identity not created: existing or unavailable identities are never replaced automatically")
		}
		if _, err := fmt.Fprintln(stdout, pin); err != nil {
			return fail("Nearby control public fingerprint could not be written")
		}
		return true, 0
	}
	if options.mode != "check" && options.mode != "serial-check" && options.mode != "rfcomm-check" {
		return fail("Unsupported Nearby control maintenance operation")
	}
	if options.mode == "serial-check" && (nearbytransport.ValidateSerialEndpoint(options.serial) != nil || !peeridentity.ValidSPKIPin(options.serverPin)) {
		return fail("Nearby serial check needs an explicit valid COM port, baud rate and approved server fingerprint")
	}
	if options.mode == "rfcomm-check" && (nearbytransport.ValidateRFCOMMEndpoint(options.rfcomm) != nil || !peeridentity.ValidSPKIPin(options.serverPin)) {
		return fail("Nearby RFCOMM check needs an explicit valid Bluetooth address, service channel and approved server fingerprint")
	}
	identity, err := deps.load(path)
	if err != nil {
		return fail("Nearby control identity unavailable: initialize explicitly; corrupt identities are not regenerated")
	}
	checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var result nearbycontrol.Description
	if options.mode == "serial-check" {
		result, err = deps.describeSerial(checkCtx, options.serial, identity, options.serverPin)
	} else if options.mode == "rfcomm-check" {
		result, err = deps.describeRFCOMM(checkCtx, options.rfcomm, identity, options.serverPin)
	} else {
		result, err = deps.describe(checkCtx, options.address, identity, options.serverPin)
	}
	if err != nil {
		if options.mode == "rfcomm-check" {
			return fail(rfcommControlFailure(err))
		}
		return fail("Nearby control check failed: verify the endpoint, both approved fingerprints and unexpired metadata scope")
	}
	if json.NewEncoder(stdout).Encode(result) != nil {
		return fail("Nearby control description could not be written")
	}
	return true, 0
}

func startControlRuntime(ctx context.Context, options *nearbyControlOptions, deps nearbyControlDependencies) (controlRuntime, error) {
	if options == nil {
		return nil, nil // Zero path/identity/provider/listener work by default.
	}
	if options.mode != "listen" || ctx.Err() != nil {
		return nil, errors.New("Nearby control startup cancelled or not selected")
	}
	path, err := deps.path()
	if err != nil {
		return nil, errors.New("Nearby control needs a local Windows user profile")
	}
	identity, err := deps.load(path)
	if err != nil {
		return nil, errors.New("Nearby control identity unavailable; initialize explicitly without replacing old identities")
	}
	owner, err := deps.start(ctx, nearbycontrol.Config{Address: options.address, ApprovedPeerPin: options.peerPin, Scope: options.scope, Lifetime: options.lifetime}, identity)
	if err != nil {
		return nil, errors.New("Nearby control could not start; no legacy or plaintext fallback was attempted")
	}
	return owner, nil
}
