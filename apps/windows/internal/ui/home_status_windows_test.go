package ui

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"runtime/debug"
	"sync"
	"testing"

	"golang.org/x/sys/windows"
)

func TestHomeStatusUsesExistingAuthenticatedAnalyticsIngress(t *testing.T) {
	fixture := newLocalAuthorityFixture()
	server := fixture.server()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/ai/analytics", server.handleAIAnalytics)
	handler := localIngressWithAuthority(mux, ingressTestPort, fixture.a.authorized)
	url := "/api/ai/analytics?view=home-status"
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, authorityRequest("GET", url, ""))
	if w.Code != 401 {
		t.Fatalf("unauthenticated telemetry: %d", w.Code)
	}
	session := fixture.session(t)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, authorityRequest("GET", url, session.Token))
	if w.Code != 200 {
		t.Fatalf("authenticated telemetry: %d", w.Code)
	}
	var data map[string]any
	if json.Unmarshal(w.Body.Bytes(), &data) != nil || data["build_version"] == nil {
		t.Fatal("missing real telemetry envelope")
	}
	for _, key := range []string{"peers", "ollama_models", "provider", "model"} {
		if _, exists := data[key]; exists {
			t.Fatal("Home telemetry invoked unrelated analytics")
		}
	}
	if data["network_source"] != "windows_default_route" {
		t.Fatal("missing fixed passive network source")
	}
	kind, ok := data["network_type"].(string)
	allowed := map[string]string{"ethernet": "Ethernet", "wifi": "Wi-Fi", "cellular": "Cellular", "bluetooth": "Bluetooth"}
	if !ok || kind != "unknown" && allowed[kind] == "" {
		t.Fatal("untrusted network type")
	}
	if kind == "unknown" {
		if data["network_label"] != nil || data["network_state"] != "unknown" {
			t.Fatal("unknown physical route invented a label")
		}
	} else if data["network_label"] != allowed[kind] || data["network_state"] != "observed" {
		t.Fatal("inconsistent fixed network label")
	}
}

func homeNetworkFixture(routeRows []windows.MibIpForwardRow2) homeNetworkPorts {
	return homeNetworkPorts{
		routes: func() ([]windows.MibIpForwardRow2, error) { return routeRows, nil },
		ip: func(row *windows.MibIpInterfaceRow) error {
			row.Connected, row.Metric = 1, 10
			return nil
		},
		adapter: func(row *windows.MibIfRow2) error {
			row.Type = windows.IF_TYPE_ETHERNET_CSMACD
			row.OperStatus, row.AdminStatus, row.MediaConnectState = windows.IfOperStatusUp, 1, 1
			row.InterfaceAndOperStatusFlags = 1
			return nil
		},
	}
}

func homeDefaultRoute(family uint16, id uint64, metric uint32) windows.MibIpForwardRow2 {
	return windows.MibIpForwardRow2{InterfaceLuid: id, DestinationPrefix: windows.IpAddressPrefix{Prefix: windows.RawSockaddrInet{Family: family}}, ValidLifetime: 3600, Metric: metric}
}

func TestHomeNetworkUsesFixedStandardTypesWithoutNames(t *testing.T) {
	for _, test := range []struct {
		name     string
		kind     string
		label    string
		ifType   uint32
		physical uint32
	}{
		{"Ethernet type", "ethernet", "Ethernet", windows.IF_TYPE_ETHERNET_CSMACD, 0},
		{"NDIS Ethernet", "ethernet", "Ethernet", windows.IF_TYPE_ETHERNET_CSMACD, 14},
		{"Wi-Fi type", "wifi", "Wi-Fi", windows.IF_TYPE_IEEE80211, 0},
		{"Legacy WLAN medium", "wifi", "Wi-Fi", windows.IF_TYPE_ETHERNET_CSMACD, 1},
		{"Native WLAN medium", "wifi", "Wi-Fi", windows.IF_TYPE_IEEE80211, 9},
		{"Cellular medium", "cellular", "Cellular", 243, 8},
		{"Cellular GSM type", "cellular", "Cellular", 243, 0},
		{"Cellular CDMA type", "cellular", "Cellular", 244, 0},
		{"Bluetooth network medium", "bluetooth", "Bluetooth", windows.IF_TYPE_ETHERNET_CSMACD, 10},
	} {
		t.Run(test.name, func(t *testing.T) {
			ports := homeNetworkFixture([]windows.MibIpForwardRow2{homeDefaultRoute(windows.AF_INET, 1, 10)})
			ports.adapter = func(row *windows.MibIfRow2) error {
				row.Type, row.PhysicalMediumType = test.ifType, test.physical
				row.OperStatus, row.AdminStatus, row.MediaConnectState, row.InterfaceAndOperStatusFlags = windows.IfOperStatusUp, 1, 1, 1
				copy(row.Alias[:], []uint16{'P', 'R', 'I', 'V', 'A', 'T', 'E'})
				row.PhysicalAddress = [32]uint8{1, 2, 3, 4, 5, 6}
				return nil
			}
			got := homeDefaultNetwork(ports)
			if got.kind != test.kind || got.label == nil || *got.label != test.label || got.state != "observed" {
				t.Fatal("incorrect fixed physical network projection", got.kind)
			}
		})
	}
}

func TestHomeNetworkChoosesCombinedMetricRatherThanEnumerationOrName(t *testing.T) {
	ports := homeNetworkFixture([]windows.MibIpForwardRow2{homeDefaultRoute(windows.AF_INET, 1, 1), homeDefaultRoute(windows.AF_INET, 2, 10)})
	ports.ip = func(row *windows.MibIpInterfaceRow) error {
		row.Connected, row.Metric = 1, 1
		if row.InterfaceLuid == 1 {
			row.Metric = 100
		}
		return nil
	}
	base := ports.adapter
	ports.adapter = func(row *windows.MibIfRow2) error {
		_ = base(row)
		if row.InterfaceLuid == 2 {
			row.Type = windows.IF_TYPE_IEEE80211
		}
		return nil
	}
	if got := homeDefaultNetwork(ports); got.kind != "wifi" {
		t.Fatal("did not use route offset plus interface metric", got.kind)
	}
}

func TestHomeNetworkEqualCostAndSplitFamiliesRemainUnknown(t *testing.T) {
	for _, routes := range [][]windows.MibIpForwardRow2{
		{homeDefaultRoute(windows.AF_INET, 1, 10), homeDefaultRoute(windows.AF_INET, 2, 10)},
		{homeDefaultRoute(windows.AF_INET, 1, 10), homeDefaultRoute(windows.AF_INET6, 2, 1)},
	} {
		got := homeDefaultNetwork(homeNetworkFixture(routes))
		if got.kind != "unknown" || got.label != nil {
			t.Fatal("ambiguous default routes invented a physical owner")
		}
	}
	ports := homeNetworkFixture([]windows.MibIpForwardRow2{homeDefaultRoute(windows.AF_INET, 1, 10), homeDefaultRoute(windows.AF_INET6, 1, 1), homeDefaultRoute(windows.AF_INET, 1, 10)})
	if got := homeDefaultNetwork(ports); got.kind != "ethernet" {
		t.Fatal("same interface across both families became ambiguous")
	}
}

func TestHomeNetworkRejectsVirtualAndInvalidMediaWithoutFallingBack(t *testing.T) {
	for _, alter := range []func(*windows.MibIfRow2){
		func(row *windows.MibIfRow2) { row.InterfaceAndOperStatusFlags = 0 },
		func(row *windows.MibIfRow2) { row.InterfaceAndOperStatusFlags |= 2 },
		func(row *windows.MibIfRow2) { row.InterfaceAndOperStatusFlags |= 8 },
		func(row *windows.MibIfRow2) { row.InterfaceAndOperStatusFlags |= 16 },
		func(row *windows.MibIfRow2) { row.InterfaceAndOperStatusFlags |= 32 },
		func(row *windows.MibIfRow2) { row.InterfaceAndOperStatusFlags |= 64 },
		func(row *windows.MibIfRow2) { row.InterfaceAndOperStatusFlags |= 128 },
		func(row *windows.MibIfRow2) { row.TunnelType = 1 },
		func(row *windows.MibIfRow2) { row.Type = windows.IF_TYPE_TUNNEL },
		func(row *windows.MibIfRow2) { row.Type = windows.IF_TYPE_SOFTWARE_LOOPBACK },
		func(row *windows.MibIfRow2) { row.PhysicalMediumType = 999 },
		func(row *windows.MibIfRow2) { row.AdminStatus = 2 },
		func(row *windows.MibIfRow2) { row.MediaConnectState = 0 },
	} {
		ports := homeNetworkFixture([]windows.MibIpForwardRow2{homeDefaultRoute(windows.AF_INET, 1, 1), homeDefaultRoute(windows.AF_INET, 2, 100)})
		base := ports.adapter
		ports.adapter = func(row *windows.MibIfRow2) error {
			_ = base(row)
			if row.InterfaceLuid == 1 {
				alter(row)
			}
			return nil
		}
		if got := homeDefaultNetwork(ports); got.kind != "unknown" || got.label != nil {
			t.Fatal("virtual/uncertain winning route fell through to a physical backup")
		}
	}
}

func TestHomeNetworkIgnoresNonDefaultExpiredDisconnectedAndLoopbackRoutes(t *testing.T) {
	for _, alter := range []func(*windows.MibIpForwardRow2){
		func(row *windows.MibIpForwardRow2) { row.DestinationPrefix.PrefixLength = 24 },
		func(row *windows.MibIpForwardRow2) { row.ValidLifetime = 0 },
		func(row *windows.MibIpForwardRow2) { row.Loopback = 1 },
		func(row *windows.MibIpForwardRow2) { row.DestinationPrefix.Prefix.Family = 999 },
	} {
		route := homeDefaultRoute(windows.AF_INET, 1, 1)
		alter(&route)
		ports := homeNetworkFixture([]windows.MibIpForwardRow2{route, homeDefaultRoute(windows.AF_INET, 2, 100)})
		if got := homeDefaultNetwork(ports); got.kind != "ethernet" {
			t.Fatal("irrelevant route prevented a valid physical default")
		}
	}
	for _, disconnected := range []bool{true, false} {
		ports := homeNetworkFixture([]windows.MibIpForwardRow2{homeDefaultRoute(windows.AF_INET, 1, 1)})
		ports.ip = func(row *windows.MibIpInterfaceRow) error {
			if disconnected {
				row.Connected = 0
			} else {
				row.Connected, row.DisableDefaultRoutes = 1, 1
			}
			return nil
		}
		if got := homeDefaultNetwork(ports); got.kind != "unknown" {
			t.Fatal("disconnected or disabled IP default became active")
		}
	}
}

func TestHomeNetworkFailsClosedOnMetadataErrorsAndConcurrentReplacement(t *testing.T) {
	for _, fail := range []string{"routes", "ip", "adapter", "replace-luid", "replace-family", "invalid-prefix", "missing-owner", "unknown-metric"} {
		t.Run(fail, func(t *testing.T) {
			route := homeDefaultRoute(windows.AF_INET, 1, 1)
			ports := homeNetworkFixture([]windows.MibIpForwardRow2{route})
			switch fail {
			case "routes":
				ports.routes = func() ([]windows.MibIpForwardRow2, error) { return nil, errors.New("private route error") }
			case "ip":
				ports.ip = func(*windows.MibIpInterfaceRow) error { return errors.New("private interface error") }
			case "adapter":
				ports.adapter = func(*windows.MibIfRow2) error { return errors.New("private adapter error") }
			case "replace-luid":
				base := ports.adapter
				ports.adapter = func(row *windows.MibIfRow2) error { _ = base(row); row.InterfaceLuid = 2; return nil }
			case "replace-family":
				base := ports.ip
				ports.ip = func(row *windows.MibIpInterfaceRow) error { _ = base(row); row.Family = windows.AF_INET6; return nil }
			case "invalid-prefix":
				route.DestinationPrefix.Prefix.Data[0] = 1
				ports.routes = func() ([]windows.MibIpForwardRow2, error) { return []windows.MibIpForwardRow2{route}, nil }
			case "missing-owner":
				route.InterfaceLuid = 0
				ports.routes = func() ([]windows.MibIpForwardRow2, error) { return []windows.MibIpForwardRow2{route}, nil }
			case "unknown-metric":
				base := ports.ip
				ports.ip = func(row *windows.MibIpInterfaceRow) error { _ = base(row); row.Metric = ^uint32(0); return nil }
			}
			got := homeDefaultNetwork(ports)
			if got.kind != "unknown" || got.label != nil || got.state != "unknown" {
				t.Fatal("incomplete/concurrently changed metadata was trusted")
			}
		})
	}
}

func TestHomeNetworkMetadataWorkIsBoundedAndUsesNoProbePort(t *testing.T) {
	routes := make([]windows.MibIpForwardRow2, 257)
	for i := range routes {
		routes[i] = homeDefaultRoute(windows.AF_INET, uint64(i+1), uint32(i))
	}
	ports := homeNetworkFixture(routes)
	reads, base := 0, ports.ip
	ports.ip = func(row *windows.MibIpInterfaceRow) error { reads++; return base(row) }
	if got := homeDefaultNetwork(ports); got.kind != "unknown" || reads != 256 {
		t.Fatal("unbounded default-route metadata enumeration", reads)
	}
	ports.routes = func() ([]windows.MibIpForwardRow2, error) { return make([]windows.MibIpForwardRow2, 16385), nil }
	reads = 0
	if got := homeDefaultNetwork(ports); got.kind != "unknown" || reads != 0 {
		t.Fatal("unbounded route table was inspected")
	}
	if got := homeDefaultNetwork(homeNetworkPorts{}); got.kind != "unknown" {
		t.Fatal("missing passive metadata ports invented network state")
	}
}

func TestHomeStatusConcurrentReadOnlySnapshots(t *testing.T) {
	server := &HTTPServer{}
	var pending sync.WaitGroup
	for i := 0; i < 8; i++ {
		pending.Add(1)
		go func() {
			defer pending.Done()
			response := httptest.NewRecorder()
			server.handleHomeStatus(response, httptest.NewRequest("GET", "/api/ai/analytics?view=home-status", nil))
			if response.Code != 200 || response.Body.Len() > 1024 {
				t.Error("invalid bounded desktop status")
				return
			}
			var data map[string]any
			if json.Unmarshal(response.Body.Bytes(), &data) != nil || data["version"] != float64(1) {
				t.Error("invalid desktop status envelope")
				return
			}
			for _, key := range []string{"cpu_used_pct", "ram_used_pct", "disk_used_pct"} {
				if value, ok := data[key].(float64); ok && (value < 0 || value > 100) {
					t.Error("invalid utilization")
				}
			}
			for _, key := range []string{"path", "endpoint", "token", "peers", "model", "settings"} {
				if _, exists := data[key]; exists {
					t.Error("private payload in desktop telemetry")
				}
			}
		}()
	}
	pending.Wait()
}

func TestHomeCPURequiresValidMeasuredDeltas(t *testing.T) {
	for _, pair := range [][2][3]uint64{{{2, 4, 6}, {1, 5, 7}}, {{1, 1, 1}, {1, 1, 1}}, {{1, 2, 3}, {10, 3, 4}}} {
		if homeCPUPercent(pair[0], pair[1]) != nil {
			t.Fatal("invalid counters became a measurement")
		}
	}
	value := homeCPUPercent([3]uint64{10, 20, 10}, [3]uint64{20, 30, 10})
	if value == nil || *value != 0 {
		t.Fatal("real zero CPU load was lost")
	}
	value = homeCPUPercent([3]uint64{10, 20, 10}, [3]uint64{15, 30, 20})
	if value == nil || *value != 75 {
		t.Fatal("incorrect CPU utilization")
	}
}

func TestHomeBuildVersionUsesActualBuildMetadata(t *testing.T) {
	if homeBuildVersion(nil) != "Development" {
		t.Fatal("missing build invented a release")
	}
	info := &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}, Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "abcdef012345"}, {Key: "vcs.modified", Value: "true"}}}
	if got := homeBuildVersion(info); got != "dev abcdef0+" {
		t.Fatalf("unexpected development version %s", got)
	}
	info.Main.Version = "v2.1.23"
	if homeBuildVersion(info) != "v2.1.23" {
		t.Fatal("release build version lost")
	}
}

func TestHomeStatusRejectsMutationAndCoreMode(t *testing.T) {
	server := &HTTPServer{}
	w := httptest.NewRecorder()
	server.handleHomeStatus(w, httptest.NewRequest("POST", "/api/ai/analytics?view=home-status", nil))
	if w.Code != 405 {
		t.Fatal("mutation was accepted")
	}
	server.resourceMode = true
	w = httptest.NewRecorder()
	server.handleHomeStatus(w, httptest.NewRequest("GET", "/api/ai/analytics?view=home-status", nil))
	if w.Code != 404 {
		t.Fatal("desktop telemetry selected in Core facade")
	}
}
