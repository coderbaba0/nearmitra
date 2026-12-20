package localingress

import (
	"net/http"
	"strings"
)

// Explicit compatibility inventory. GET is NOT a statement of read-only
// semantics: legacy scan/picker/open/scale/poll routes have side effects.
// These constraints are defense in depth, not local-user authentication.
var apiMethods = func() map[string]string {
	m := make(map[string]string)
	groups := map[string]string{
		"GET": `
/api/audio/devices /api/resources/workspace /api/extensions
/api/extensions/external /api/extensions/nearby /api/agents/settings
/api/state /api/discovery/rescan /api/lan/scan /api/send-file /api/send-folder
/api/chat/folder-archive /api/chat/forward-file /api/open-recordings /api/cctv/poll-signals
/api/ai/get-config /api/ai/selected-sharing /api/ai/analytics
/api/iot/reprobe /api/iot/sensors/poll /api/iot/poll
/api/open-save-dir /api/open-file /api/recents/files /api/recents/show-in-folder
/api/wan/state /api/wan/session/get /api/wan/session/incoming`,
		"GET, POST": `
/api/audio/activity-workflow /api/streaming/security /api/iot/config
/api/iot/scale /api/iot/hardware-scan /api/settings/autostart
/api/settings/notifications`,
		"GET, POST, DELETE": `/api/iot/schedule`,
		"POST": `
/api/local/session /api/runtime/v1/command
/api/audio/loopback /api/resources/select /api/resources/check
/api/resources/replay-result /api/extensions/nearby/find
/api/extensions/external/pair /api/extensions/external/test
/api/extensions/external/read /api/extensions/external/remove
/api/extensions/enabled /api/extensions/mode /api/extensions/test
/api/agents/pick-mcp /api/agents/test-mcp /api/agents/context /api/agents/ask
/api/agents/job-read/prepare /api/agents/job-read/cancel /api/agents/job-read/execute
/api/resources/scale/read /api/manual-pair /api/profile/update /api/profile/reset
/api/send-file-upload /api/send-folder-upload /api/chat/transfer/cancel /api/chat/send /api/chat/receive-file
/api/chat/cache-attachment /api/chat/react /api/chat/forward
/api/chat/typing /api/chat/clear /api/cctv/filter
/api/cctv/box-crossing /api/cctv/record /api/cctv/upload-recording
/api/cctv/upload-snapshot /api/cctv/snapshot /api/cctv/remote-ctrl
/api/cctv/signal /api/cctv/incoming-media /api/streaming/trust-device
/api/call/invite /api/call/answer /api/call/decline /api/call/end
/api/voice/end /api/voice/mute /api/voice/ptt /api/ai/set-model
/api/ai/set-config /api/ai/query /api/ai/nearby-query /api/ai/share-toggle
/api/ai/peer-permission /api/iot/audio-cast /api/iot/sensors/trigger
/api/iot/remote-mic /api/iot/remote-cam /api/iot/nfc-read
/api/iot/print-gatepass /api/iot/toggle /api/iot/print /api/iot/scan
/api/logs/clear /api/set-theme /api/wan/toggle /api/wan/mode
/api/wan/pair-code/generate /api/wan/pair-code/cancel /api/wan/pair-code/claim
/api/wan/request/send /api/wan/request/respond /api/wan/trusted/remove
/api/wan/session/create /api/wan/session/accept /api/wan/session/candidate
/api/wan/session/delete`,
	}
	for methods, paths := range groups {
		for _, path := range strings.Fields(paths) {
			if _, exists := m[path]; exists {
				panic("duplicate local API policy: " + path)
			}
			m[path] = methods
		}
	}
	// Existing unsupported raw-audio route is a GET; it still returns 501.
	m["/api/iot/live-audio-stream"] = http.MethodGet
	return m
}()

// Methods returns the established exact-path method policy; an empty value is unknown.
func Methods(path string) string { return apiMethods[path] }

func bulkBody(path string) bool {
	switch path {
	case "/api/send-file-upload", "/api/send-folder-upload", "/api/chat/receive-file", "/api/chat/cache-attachment",
		"/api/cctv/upload-recording", "/api/cctv/upload-snapshot":
		return true
	}
	return false
}
