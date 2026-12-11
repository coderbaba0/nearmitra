// Package iot manages multi-protocol peripherals, connection state, and hardware actions.
package iot

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Manager struct {
	mu          sync.RWMutex
	support     HardwareSupportMatrix
	devices     map[string]*IoTDevice
	subscribers []func(event string, dev *IoTDevice)
	autoRefresh bool
	worker      *serialWorker
}

// NewManager initializes hardware diagnostics without registering demo devices.
func NewManager() *Manager {
	mgr, _ := NewManagerContext(context.Background())
	return mgr
}

type managerWorkerPorts struct {
	support       func() HardwareSupportMatrix
	configDir     func() (string, error)
	loadGateway   func(string, bool)
	loadSchedules func(string, bool)
	runSchedules  func(context.Context, time.Time)
	ticks         workerTickerFactory
}

// NewManagerContext loads initial state synchronously, then owns one scheduling
// worker. Cancellation after initialization begins can return a partial manager.
func NewManagerContext(ctx context.Context) (*Manager, error) {
	return newManagerContext(ctx, managerWorkerPorts{})
}

func newManagerContext(ctx context.Context, ports managerWorkerPorts) (*Manager, error) {
	if err := workerContextError(ctx); err != nil {
		return nil, err
	}
	if ports.support == nil {
		ports.support = ProbeHardwareCapabilities
	}
	if ports.configDir == nil {
		ports.configDir = os.UserConfigDir
	}
	if ports.loadGateway == nil {
		ports.loadGateway = loadGatewayConfigForManager
	}
	if ports.loadSchedules == nil {
		ports.loadSchedules = loadRelaySchedulesForManager
	}
	if ports.runSchedules == nil {
		ports.runSchedules = runRelaySchedulesContext
	}
	mgr := &Manager{
		devices:     make(map[string]*IoTDevice),
		subscribers: make([]func(string, *IoTDevice), 0),
	}

	// Initial diagnostics and loads stay synchronous. Cancellation cannot claim
	// an uncooperative native step has returned; check before the next step.
	if err := ctx.Err(); err != nil {
		return mgr, err
	}
	mgr.support = ports.support()
	if err := ctx.Err(); err != nil {
		return mgr, err
	}
	dir, dirErr := ports.configDir()
	if err := ctx.Err(); err != nil {
		return mgr, err
	}
	gatewayPath, schedulesPath := "", ""
	if dirErr == nil {
		gatewayPath = filepath.Join(dir, "NearMitra", "hardware.json")
		schedulesPath = filepath.Join(dir, "NearMitra", "relay-schedules.json")
	}
	if err := ctx.Err(); err != nil {
		return mgr, err
	}
	ports.loadGateway(gatewayPath, dirErr == nil)
	if err := ctx.Err(); err != nil {
		return mgr, err
	}
	ports.loadSchedules(schedulesPath, dirErr == nil)
	if err := ctx.Err(); err != nil {
		return mgr, err
	}
	worker, err := startSerialWorker(ctx, time.Second, ports.ticks, ports.runSchedules)
	mgr.worker = worker
	if err != nil {
		return mgr, err
	}
	if err := ctx.Err(); err != nil {
		return mgr, err
	}

	// Device records and telemetry must come from configured hardware.

	return mgr, nil
}

// GetSupportMatrix returns live hardware diagnostics.
func (m *Manager) GetSupportMatrix() HardwareSupportMatrix {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.support
}

// RefreshDiagnostics re-probes host PC hardware.
func (m *Manager) RefreshDiagnostics() HardwareSupportMatrix {
	mat := ProbeHardwareCapabilities()
	m.mu.Lock()
	m.support = mat
	m.mu.Unlock()
	return mat
}

// GetDevices returns all registered and discovered IoT devices.
func (m *Manager) GetDevices() []IoTDevice {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]IoTDevice, 0, len(m.devices))
	for _, d := range m.devices {
		list = append(list, *d)
	}
	return list
}

// ToggleRelay switches power state of a relay/pump.
func (m *Manager) ToggleRelay(deviceID string) (bool, error) {
	return false, fmt.Errorf("no hardware relay transport configured for %s", deviceID)
}

// TriggerTestPrint executes a sample print job for receipt/dispatch printers.
func (m *Manager) TriggerTestPrint(printerID string) error {
	return fmt.Errorf("use a configured LAN printer for %s", printerID)
}

// TriggerScan starts document scanning.
func (m *Manager) TriggerScan(scannerID string) error {
	return fmt.Errorf("use Windows scanner for %s", scannerID)
}

// SetInternetMode toggles WAN connectivity.
func (m *Manager) SetInternetMode(enabled bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.support.InternetModeEnabled = enabled
}

// Close stops background routines.
func (m *Manager) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := m.Shutdown(ctx); err != nil {
		log.Println("[IoT] Relay schedule worker cleanup remains pending.")
	}
}

// Shutdown stops admission and waits for this manager's worker and ticker cleanup.
// Manual relay and diagnostic calls retain their caller's ownership.
func (m *Manager) Shutdown(ctx context.Context) error {
	var worker *serialWorker
	if m != nil {
		worker = m.worker
	}
	return worker.shutdown(ctx)
}
