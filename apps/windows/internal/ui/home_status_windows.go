package ui

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Desktop presentation telemetry only. No provider, model, network probe or
// resource authority is constructed. Each Home shares its existing serial feed.
type homeStatusSampler struct {
	mu       sync.Mutex
	previous [3]uint64
	ready    bool
}

// These facts describe the system's current default-route interface, not a
// selected peer route, a network probe or proof of Internet reachability.
// Alias/description, addresses, hardware IDs and routes never leave this owner.
type homeNetworkObservation struct {
	kind  string
	label *string
	state string
}

type homeNetworkPorts struct {
	routes  func() ([]windows.MibIpForwardRow2, error)
	ip      func(*windows.MibIpInterfaceRow) error
	adapter func(*windows.MibIfRow2) error
}

func homeUnknownNetwork() homeNetworkObservation {
	return homeNetworkObservation{kind: "unknown", state: "unknown"}
}

func homeNetworkLabel(adapter windows.MibIfRow2) homeNetworkObservation {
	// MIB_IF_ROW2 flags are defined by netioapi.h. A logical/filter/tunnel or
	// disconnected interface cannot establish its underlying physical medium.
	const hardware, filter, notAuthenticated, notConnected, paused, lowPower, endpoint = 1, 2, 8, 16, 32, 64, 128
	flags := adapter.InterfaceAndOperStatusFlags
	if flags&hardware == 0 || flags&(filter|notAuthenticated|notConnected|paused|lowPower|endpoint) != 0 ||
		adapter.OperStatus != windows.IfOperStatusUp || adapter.AdminStatus != 1 || adapter.MediaConnectState != 1 || adapter.TunnelType != 0 {
		return homeUnknownNetwork()
	}
	// Standard NDIS_PHYSICAL_MEDIUM values, not adapter-name heuristics.
	// Older Ethernet/WLAN drivers may legitimately report unspecified physical
	// medium, so their authoritative IANA interface type is the fallback.
	kind, label := "unknown", ""
	switch adapter.PhysicalMediumType {
	case 1, 9: // WirelessLan / Native802_11
		kind, label = "wifi", "Wi-Fi"
	case 8: // WirelessWan
		kind, label = "cellular", "Cellular"
	case 10: // Bluetooth network interface
		kind, label = "bluetooth", "Bluetooth"
	case 14: // 802_3
		kind, label = "ethernet", "Ethernet"
	case 0: // Unspecified; preserve only a known standardized interface type.
		switch adapter.Type {
		case windows.IF_TYPE_ETHERNET_CSMACD:
			kind, label = "ethernet", "Ethernet"
		case windows.IF_TYPE_IEEE80211:
			kind, label = "wifi", "Wi-Fi"
		case 243, 244: // WWANPP / WWANPP2
			kind, label = "cellular", "Cellular"
		}
	}
	if label == "" || adapter.Type == windows.IF_TYPE_SOFTWARE_LOOPBACK || adapter.Type == windows.IF_TYPE_TUNNEL {
		return homeUnknownNetwork()
	}
	return homeNetworkObservation{kind: kind, label: &label, state: "observed"}
}

func homeDefaultNetwork(ports homeNetworkPorts) homeNetworkObservation {
	unknown := homeUnknownNetwork()
	if ports.routes == nil || ports.ip == nil || ports.adapter == nil {
		return unknown
	}
	routes, err := ports.routes()
	if err != nil || len(routes) > 16384 {
		return unknown
	}
	type adapterID struct {
		luid  uint64
		index uint32
	}
	type choice struct {
		id        adapterID
		metric    uint64
		adapter   windows.MibIfRow2
		ambiguous bool
	}
	best := make(map[uint16]choice, 2)
	candidates := 0
	// Only default-route candidates need per-interface metadata. Retain no raw
	// names, IP addresses, gateway, MAC, GUID or persistent identifier in output.
	for _, route := range routes {
		prefix, family := route.DestinationPrefix, route.DestinationPrefix.Prefix.Family
		if family != windows.AF_INET && family != windows.AF_INET6 || prefix.PrefixLength != 0 || route.Loopback != 0 || route.ValidLifetime == 0 {
			continue
		}
		if prefix.Prefix.Port != 0 || prefix.Prefix.Data != [6]uint32{} || route.InterfaceLuid == 0 && route.InterfaceIndex == 0 {
			return unknown
		}
		candidates++
		if candidates > 256 || route.Metric == ^uint32(0) {
			return unknown
		}
		ip := windows.MibIpInterfaceRow{Family: family, InterfaceLuid: route.InterfaceLuid, InterfaceIndex: route.InterfaceIndex}
		if ports.ip(&ip) != nil {
			return unknown // Unknown interface metric could change the winner.
		}
		if ip.Family != family || ip.Metric == ^uint32(0) {
			return unknown
		}
		if ip.Connected == 0 || ip.DisableDefaultRoutes != 0 {
			continue
		}
		adapter := windows.MibIfRow2{InterfaceLuid: route.InterfaceLuid, InterfaceIndex: route.InterfaceIndex}
		if ports.adapter(&adapter) != nil {
			return unknown
		}
		if adapter.OperStatus != windows.IfOperStatusUp {
			continue
		}
		if route.InterfaceLuid != 0 && (adapter.InterfaceLuid != route.InterfaceLuid || ip.InterfaceLuid != route.InterfaceLuid) ||
			route.InterfaceLuid == 0 && (adapter.InterfaceIndex != route.InterfaceIndex || ip.InterfaceIndex != route.InterfaceIndex) {
			return unknown // Concurrent interface replacement is not continuity.
		}
		id := adapterID{luid: adapter.InterfaceLuid}
		if id.luid == 0 {
			id.index = adapter.InterfaceIndex
		}
		metric := uint64(route.Metric) + uint64(ip.Metric)
		previous, found := best[family]
		if !found || metric < previous.metric {
			best[family] = choice{id: id, metric: metric, adapter: adapter}
		} else if metric == previous.metric && id != previous.id {
			previous.ambiguous = true
			best[family] = previous
		}
	}
	var selected choice
	found := false
	for _, candidate := range best {
		if candidate.ambiguous || found && candidate.id != selected.id {
			return unknown // Equal-cost or split-family defaults have no sole medium.
		}
		selected, found = candidate, true
	}
	if !found {
		return unknown
	}
	return homeNetworkLabel(selected.adapter)
}

func currentHomeNetwork() homeNetworkObservation {
	return homeDefaultNetwork(homeNetworkPorts{
		routes: func() ([]windows.MibIpForwardRow2, error) {
			var table *windows.MibIpForwardTable2
			if err := windows.GetIpForwardTable2(windows.AF_UNSPEC, &table); err != nil {
				return nil, err
			}
			if table == nil {
				return nil, windows.ERROR_INVALID_DATA
			}
			defer windows.FreeMibTable(unsafe.Pointer(table))
			if table.NumEntries > 16384 {
				return nil, windows.ERROR_INVALID_DATA
			}
			return append([]windows.MibIpForwardRow2(nil), table.Rows()...), nil
		},
		ip: windows.GetIpInterfaceEntry,
		adapter: func(row *windows.MibIfRow2) error {
			return windows.GetIfEntry2Ex(windows.MibIfEntryNormalWithoutStatistics, row)
		},
	})
}

func homeCPUPercent(previous, current [3]uint64) *float64 {
	for i := range current {
		if current[i] < previous[i] {
			return nil
		}
	}
	idle, kernel, user := current[0]-previous[0], current[1]-previous[1], current[2]-previous[2]
	total := float64(kernel) + float64(user)
	if total <= 0 || float64(idle) > total {
		return nil
	}
	value := (total - float64(idle)) * 100 / total
	return &value
}

func homeBuildVersion(info *debug.BuildInfo) string {
	if info == nil {
		return "Development"
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	revision, modified := "", false
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" && len(setting.Value) >= 7 {
			revision = setting.Value[:7]
		}
		if setting.Key == "vcs.modified" {
			modified = setting.Value == "true"
		}
	}
	if revision == "" {
		return "Development"
	}
	if modified {
		return "dev " + revision + "+"
	}
	return "dev " + revision
}

func (hs *HTTPServer) handleHomeStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	if hs.resourceMode {
		http.NotFound(w, r)
		return
	}
	info, _ := debug.ReadBuildInfo()
	data := map[string]any{"version": 1, "build_version": homeBuildVersion(info), "observed_at": time.Now().UTC(), "cpu_used_pct": nil, "ram_used_pct": nil, "disk_used_pct": nil, "disk_label": "Application volume"}
	network := currentHomeNetwork()
	data["network_type"], data["network_label"], data["network_state"] = network.kind, network.label, network.state
	data["network_source"] = "windows_default_route"
	// Reuse the existing memory projection; zero load remains a real value.
	total, used, _ := getRealMemoryInfo()
	if total > 0 && used >= 0 && used <= 100 {
		data["ram_used_pct"], data["ram_total_gb"] = used, total
	}
	var idle, kernel, user windows.Filetime
	getTimes := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetSystemTimes")
	ok, _, _ := getTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	if ok != 0 {
		counter := func(v windows.Filetime) uint64 { return uint64(v.HighDateTime)<<32 | uint64(v.LowDateTime) }
		current := [3]uint64{counter(idle), counter(kernel), counter(user)}
		hs.homeStatus.mu.Lock()
		monotonic := true
		if hs.homeStatus.ready {
			data["cpu_used_pct"] = homeCPUPercent(hs.homeStatus.previous, current)
			for i := range current {
				if current[i] < hs.homeStatus.previous[i] {
					monotonic = false
				}
			}
		}
		// Concurrent clients may finish their OS read out of order. Never move
		// the shared sampling baseline backwards or attribute an old interval.
		if monotonic {
			hs.homeStatus.previous, hs.homeStatus.ready = current, true
		}
		hs.homeStatus.mu.Unlock()
	}
	if exe, err := os.Executable(); err == nil {
		if volume := filepath.VolumeName(exe); volume != "" {
			root, err := windows.UTF16PtrFromString(volume + `\`)
			var available, capacity, free uint64
			if err == nil && windows.GetDiskFreeSpaceEx(root, &available, &capacity, &free) == nil && capacity > 0 && free <= capacity {
				data["disk_used_pct"] = float64(capacity-free) * 100 / float64(capacity)
				data["disk_free_gb"] = float64(free) / (1 << 30)
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(data)
}
