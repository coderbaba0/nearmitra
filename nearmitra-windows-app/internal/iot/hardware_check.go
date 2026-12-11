// Package iot provides diagnostic functions to probe local Windows hardware capabilities without spawning console subprocesses.
package iot

import (
	"context"
	"net"
	"strings"
	"time"

	"nearmitra-windows-app/internal/pollcache"
)

var hardwareDiagnostics = pollcache.New(30*time.Second, func(context.Context) HardwareSupportMatrix {
	return observeHardwareDiagnostics()
})

// StartHardwareDiagnostics binds lazy diagnostic refresh to the desktop root. It starts no
// hardware query; the returned handle owns exactly this run through cleanup.
func StartHardwareDiagnostics(ctx context.Context) (*pollcache.Runtime, error) {
	return hardwareDiagnostics.Start(ctx)
}

// ProbeHardwareCapabilities waits for the first observation, then returns the cache.
// A managed stopped owner returns its last observation without starting work.
func ProbeHardwareCapabilities() HardwareSupportMatrix { return hardwareDiagnostics.Get() }

func observeHardwareDiagnostics() HardwareSupportMatrix {
	matrix := HardwareSupportMatrix{
		InternetModeEnabled: false, // Strictly OFF by default as requested
		LastDiagnostic:      time.Now(),
		NFCStatusReason:     "No NFC reader detected on this PC",
	}

	// 1. Probe Network Interfaces (Wi-Fi & LAN) via native net.Interfaces()
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			nameLower := strings.ToLower(iface.Name)
			isUp := (iface.Flags & net.FlagUp) != 0
			isLoopback := (iface.Flags & net.FlagLoopback) != 0

			if isLoopback {
				continue
			}

			if strings.Contains(nameLower, "wi-fi") || strings.Contains(nameLower, "wireless") || strings.Contains(nameLower, "wlan") {
				matrix.WiFiSupported = true
				if isUp {
					matrix.WiFiActive = true
					matrix.WiFiAdapterName = iface.Name
				}
			} else if strings.Contains(nameLower, "ethernet") || strings.Contains(nameLower, "lan") || strings.Contains(nameLower, "local") {
				matrix.LANSupported = true
				if isUp {
					matrix.LANActive = true
					matrix.LANAdapterName = iface.Name
				}
			}
		}
	}

	// 2. Bluetooth & NFC Native Flags
	hwSummaryMu.RLock()
	hw := hwSummaryCache
	hwSummaryMu.RUnlock()
	matrix.BluetoothSupported = hw.BluetoothRadio != ""
	matrix.BluetoothActive = hw.BluetoothBLE
	matrix.BluetoothRadioName = hw.BluetoothRadio
	matrix.NFCSupported = hw.NFCSupported
	matrix.NFCActive = hw.NFCActive
	matrix.ScannersCount = len(hw.ScannerDevices)

	if matrix.NFCSupported {
		matrix.NFCStatusReason = hw.NFCReaderName
	}

	return matrix
}
