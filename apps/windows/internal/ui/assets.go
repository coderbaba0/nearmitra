package ui

// New assets use the same explicit embed and HTTP whitelist as existing pages.

import (
	"embed"
	"net/http"
)

//go:embed web/adapters/chat-wan-protocol.js web/adapters/chat-folder-archive.js web/adapters/wan-controller.js web/adapters/wan-channel.js web/pages/connect/chat/wan-dialog.js web/pages/connect/chat/wan-dialog.css
//go:embed web/adapters/transfer-observations.js
//go:embed web/adapters/chat-tools.js web/pages/connect/chat/tools-dialog.js web/pages/connect/chat/tools-dialog.css
//go:embed web/adapters/notifications-page.js web/pages/global/notifications/presentation.js web/pages/global/notifications/view.js web/pages/global/notifications/view.css
//go:embed web/components/markdown.js web/components/markdown.css
//go:embed web/adapters/security-wan.js web/adapters/security-controller.js web/pages/system/security/presentation.js web/pages/system/security/view.js web/pages/system/security/view.css
//go:embed web/adapters/health-controller.js web/pages/system/health/presentation.js web/pages/system/health/view.js web/pages/system/health/view.css
//go:embed web/adapters/rules-controller.js web/pages/orchestrate/rules/presentation.js web/pages/orchestrate/rules/view.js web/pages/orchestrate/rules/view.css
//go:embed web/adapters/tasks-controller.js web/adapters/tasks-replay.js web/pages/orchestrate/tasks/presentation.js web/pages/orchestrate/tasks/view.js web/pages/orchestrate/tasks/view.css web/pages/orchestrate/tasks/replay-dialog.js web/pages/orchestrate/tasks/replay-dialog.css
//go:embed web/adapters/sessions-controller.js web/pages/orchestrate/sessions/presentation.js web/pages/orchestrate/sessions/view.js web/pages/orchestrate/sessions/view.css
//go:embed web/adapters/ai-conversation.js web/adapters/agent-controller.js web/pages/orchestrate/agent/presentation.js web/pages/orchestrate/agent/view.js web/pages/orchestrate/agent/view.css
//go:embed web/assets/icons/custom/nearmitra-send.svg
//go:embed web/assets/icons/custom/nearmitra-copy.svg
//go:embed web/assets/icons/custom/nearmitra-reply.svg
//go:embed web/assets/icons/custom/nearmitra-attach.svg
//go:embed web/assets/icons/custom/nearmitra-emoji.svg
//go:embed web/assets/icons/custom/nearmitra-delete.svg
//go:embed web/assets/icons/custom/nearmitra-mic.svg
//go:embed web/components/message-tools.js web/components/message-tools.css
//go:embed web/adapters/device-presentation.js web/adapters/chat-drop.js
//go:embed web/components/chat-composer.js web/assets/patterns/chat-doodles.svg
//go:embed web/adapters/chat-controller.js
//go:embed web/pages/connect/chat/presentation.js
//go:embed web/pages/connect/chat/view.js
//go:embed web/pages/connect/chat/view.css
//go:embed web/pages/connect/groups/presentation.js
//go:embed web/pages/connect/groups/view.js
//go:embed web/pages/connect/groups/view.css
//go:embed web/components/sidebar-wave.js web/components/sidebar-wave.css
//go:embed web/shell/desktop.js
//go:embed web/layouts/presentation-layout.js
//go:embed web/layouts/presentation-layout.css
//go:embed web/pages/connect/devices/presentation.js
//go:embed web/pages/connect/devices/view.js
//go:embed web/pages/connect/devices/view.css
//go:embed web/framework/schema/contracts.js
//go:embed web/framework/registry/widgets.js
//go:embed web/framework/renderer/page.js
//go:embed web/widgets/home-summary.js
//go:embed web/widgets/home-panels.js
//go:embed web/layouts/home-layout.js
//go:embed web/layouts/home-layout.css
//go:embed web/layouts/home-editor.js
//go:embed web/layouts/home-editor.css
//go:embed web/workspaces/home-workspace.js
//go:embed web/adapters/home-runtime.js
//go:embed web/pages/connect/home/presentation.js
//go:embed web/pages/connect/home/app.js

//go:embed web/adapters/home-controller.js
//go:embed web/adapters/legacy-navigation.js
//go:embed web/framework/actions/dispatcher.js
//go:embed web/pages/connect/home/actions.css

//go:embed web/components/incoming-consent.js

//go:embed web/adapters/logs-controller.js web/pages/system/logs/presentation.js
//go:embed web/pages/system/logs/view.js web/pages/system/logs/view.css

//go:embed web/workspaces/presentation-workspaces.js web/adapters/workspace-controller.js
//go:embed web/pages/orchestrate/workspace/presentation.js web/pages/orchestrate/workspace/view.js web/pages/orchestrate/workspace/view.css

// Exact runtime files only. Colocated fixtures/tests/private files are not bundled.
//
//go:embed web/assets/icons/custom/nearmitra-drive.svg
//go:embed web/assets/icons/custom/nearmitra-workflow.svg
//go:embed web/assets/icons/custom/nearmitra-phone-mic.svg
//go:embed web/assets/icons/custom/nearmitra-light.svg
//go:embed web/assets/icons/custom/nearmitra-play.svg
//go:embed web/assets/icons/custom/nearmitra-filter.svg
//go:embed web/assets/icons/custom/nearmitra-check-success.svg
//go:embed web/agent-connections.js web/app.js web/assets/icons/custom/devices-empty.svg
//go:embed web/assets/icons/custom/nearmitra-assistant.svg web/assets/icons/custom/nearmitra-chat.svg web/assets/icons/custom/nearmitra-connect.svg
//go:embed web/assets/icons/custom/nearmitra-device-pair.svg web/assets/icons/custom/nearmitra-mark.svg web/assets/icons/custom/nearmitra-memory.svg
//go:embed web/assets/icons/custom/nearmitra-nfc.svg web/assets/icons/custom/nearmitra-proximity.svg web/assets/icons/custom/nearmitra-terminal.svg
//go:embed web/assets/icons/custom/nearmitra-usb.svg web/assets/icons/custom/nearmitra-windows.svg web/assets/icons/custom/permission-review.svg
//go:embed web/assets/icons/custom/resources-empty.svg web/assets/icons/data.js web/assets/icons/fluent/add-regular.svg
//go:embed web/assets/icons/fluent/ai-filled.svg web/assets/icons/fluent/ai-regular.svg web/assets/icons/fluent/arrow-right-regular.svg
//go:embed web/assets/icons/fluent/audio-filled.svg web/assets/icons/fluent/audio-regular.svg web/assets/icons/fluent/bluetooth-regular.svg
//go:embed web/assets/icons/fluent/call-regular.svg web/assets/icons/fluent/camera-filled.svg web/assets/icons/fluent/camera-regular.svg
//go:embed web/assets/icons/fluent/chat-filled.svg web/assets/icons/fluent/chat-regular.svg web/assets/icons/fluent/check-regular.svg
//go:embed web/assets/icons/fluent/chevron-down-regular.svg web/assets/icons/fluent/chevron-left-regular.svg web/assets/icons/fluent/chevron-right-regular.svg
//go:embed web/assets/icons/fluent/chip-regular.svg web/assets/icons/fluent/circle-regular.svg web/assets/icons/fluent/clock-regular.svg
//go:embed web/assets/icons/fluent/close-regular.svg web/assets/icons/fluent/collapse-regular.svg web/assets/icons/fluent/devices-filled.svg
//go:embed web/assets/icons/fluent/devices-regular.svg web/assets/icons/fluent/document-regular.svg web/assets/icons/fluent/download-regular.svg
//go:embed web/assets/icons/fluent/edit-regular.svg web/assets/icons/fluent/error-regular.svg web/assets/icons/fluent/expand-regular.svg
//go:embed web/assets/icons/fluent/extensions-filled.svg web/assets/icons/fluent/extensions-regular.svg web/assets/icons/fluent/filter-regular.svg
//go:embed web/assets/icons/fluent/flashlight-regular.svg web/assets/icons/fluent/folder-regular.svg web/assets/icons/fluent/globe-regular.svg
//go:embed web/assets/icons/fluent/groups-filled.svg web/assets/icons/fluent/groups-regular.svg web/assets/icons/fluent/health-filled.svg
//go:embed web/assets/icons/fluent/health-regular.svg web/assets/icons/fluent/health-window-regular.svg web/assets/icons/fluent/help-regular.svg
//go:embed web/assets/icons/fluent/home-filled.svg web/assets/icons/fluent/home-regular.svg web/assets/icons/fluent/info-regular.svg
//go:embed web/assets/icons/fluent/key-regular.svg web/assets/icons/fluent/lab-regular.svg web/assets/icons/fluent/laptop-regular.svg
//go:embed web/assets/icons/fluent/link-regular.svg web/assets/icons/fluent/lock-regular.svg web/assets/icons/fluent/logs-filled.svg
//go:embed web/assets/icons/fluent/logs-regular.svg web/assets/icons/fluent/mcp-filled.svg web/assets/icons/fluent/mcp-regular.svg
//go:embed web/assets/icons/fluent/menu-regular.svg web/assets/icons/fluent/moon-regular.svg web/assets/icons/fluent/more-regular.svg
//go:embed web/assets/icons/fluent/notifications-filled.svg web/assets/icons/fluent/notifications-regular.svg web/assets/icons/fluent/phone-regular.svg
//go:embed web/assets/icons/fluent/pin-regular.svg web/assets/icons/fluent/protocols-filled.svg web/assets/icons/fluent/protocols-regular.svg
//go:embed web/assets/icons/fluent/redo-regular.svg web/assets/icons/fluent/refresh-regular.svg web/assets/icons/fluent/resources-filled.svg
//go:embed web/assets/icons/fluent/resources-regular.svg web/assets/icons/fluent/rules-filled.svg web/assets/icons/fluent/rules-regular.svg
//go:embed web/assets/icons/fluent/save-regular.svg web/assets/icons/fluent/search-regular.svg web/assets/icons/fluent/security-filled.svg
//go:embed web/assets/icons/fluent/security-regular.svg web/assets/icons/fluent/sessions-filled.svg web/assets/icons/fluent/sessions-regular.svg
//go:embed web/assets/icons/fluent/settings-filled.svg web/assets/icons/fluent/settings-regular.svg web/assets/icons/fluent/shield-check-regular.svg
//go:embed web/assets/icons/fluent/speaker-regular.svg web/assets/icons/fluent/sun-regular.svg web/assets/icons/fluent/target-regular.svg
//go:embed web/assets/icons/fluent/tasks-filled.svg web/assets/icons/fluent/tasks-regular.svg web/assets/icons/fluent/temperature-regular.svg
//go:embed web/assets/icons/fluent/undo-regular.svg web/assets/icons/fluent/upload-regular.svg web/assets/icons/fluent/warning-regular.svg
//go:embed web/assets/icons/fluent/workspace-filled.svg web/assets/icons/fluent/workspace-regular.svg web/assets/icons/registry.js
//go:embed web/audio-capture.js web/batch-replay-fixtures.js web/batch-replay-ui.js
//go:embed web/batch-replay.js web/box-counter.js web/box-pilot.js
//go:embed web/chat-routing.js web/chat-transfers.js web/components.html
//go:embed web/components/action-menu.js web/components/catalog-page.js web/components/catalog.css
//go:embed web/components/collection.css web/components/collection.js web/components/data-table.js
//go:embed web/components/dialog.js web/components/displays.js web/components/feedback.js
//go:embed web/components/forms.js web/components/library.css web/components/primitives.css
//go:embed web/components/brand-mark.js
//go:embed web/components/brand-mark.css
//go:embed web/components/header-controls.js
//go:embed web/components/header-controls.css
//go:embed web/components/viewport-guard.js
//go:embed web/components/primitives.js web/components/showcase.js web/components/support.js
//go:embed web/components/tabs.js web/extension-center.js web/favicon.ico
//go:embed web/framework/lifecycle/scope.js web/history-pages.js web/incoming-media.js
//go:embed web/index.html web/local-session.js web/logo.png
//go:embed web/native-audio-worklet.js web/native-audio.js web/native-pcm-buffer.js
//go:embed web/nearby-call.js web/p8.html web/pages/connect/home/chrome.css
//go:embed web/pages/connect/home/chrome.js web/pages/connect/home/entry.js web/pages/connect/home/panels.css
//go:embed web/pages/connect/home/panels.js web/pilot-replay-inputs.js web/replay-comparison-ui.js
//go:embed web/replay-comparison.js web/replay-experiment.js web/replay-publication.js
//go:embed web/resource-workspace.js web/shell/assistant.js web/shell/navigation.js
//go:embed web/shell/preview.js web/shell/shell.css web/shell/shell.js
//go:embed web/signal-feed.js web/style.css web/themes/tokens.css
//go:embed web/wireless-audio.js
//go:embed web/adapters/camera-artifacts.js web/adapters/camera-vision.js web/adapters/camera-media.js
//go:embed web/adapters/camera-controller.js web/pages/connect/camera/presentation.js web/pages/connect/camera/view.js web/pages/connect/camera/view.css
//go:embed web/adapters/resource-registry.js web/pages/build/resources/presentation.js web/pages/build/resources/view.js web/pages/build/resources/view.css
//go:embed web/adapters/extension-center.js web/pages/build/extensions/presentation.js web/pages/build/extensions/view.js web/pages/build/extensions/view.css
//go:embed web/adapters/audio-controller.js web/pages/connect/audio/presentation.js web/pages/connect/audio/view.js web/pages/connect/audio/view.css
//go:embed web/adapters/audio-media.js web/adapters/audio-wireless.js
//go:embed web/components/activity-visual.js web/components/activity-visual.css web/components/notification-center.js web/components/notification-center.css web/adapters/notification-controller.js
//go:embed web/adapters/protocols-controller.js web/pages/build/protocols/presentation.js web/pages/build/protocols/view.js web/pages/build/protocols/view.css web/pages/build/protocols/gateway-dialog.js
//go:embed web/themes/accent.js web/themes/accent.css web/components/profile-avatars.js
//go:embed web/adapters/settings-controller.js web/pages/system/settings/presentation.js web/pages/system/settings/view.js web/pages/system/settings/view.css
//go:embed web/adapters/mcp-controller.js web/pages/build/mcp/presentation.js web/pages/build/mcp/view.js web/pages/build/mcp/view.css
var webFS embed.FS

// Keep this manifest in sync with exact embed entries and the trusted load order.
// Resource Registry runtime assets only; colocated tests stay private to development.
var embeddedAssetTypes = map[string]string{
	"/adapters/chat-wan-protocol.js":               "text/javascript; charset=utf-8",
	"/adapters/chat-folder-archive.js":             "text/javascript; charset=utf-8",
	"/adapters/wan-controller.js":                  "text/javascript; charset=utf-8",
	"/adapters/wan-channel.js":                     "text/javascript; charset=utf-8",
	"/pages/connect/chat/wan-dialog.js":            "text/javascript; charset=utf-8",
	"/pages/connect/chat/wan-dialog.css":           "text/css; charset=utf-8",
	"/adapters/chat-tools.js":                      "text/javascript; charset=utf-8",
	"/pages/connect/chat/tools-dialog.js":          "text/javascript; charset=utf-8",
	"/pages/connect/chat/tools-dialog.css":         "text/css; charset=utf-8",
	"/adapters/notifications-page.js":              "text/javascript; charset=utf-8",
	"/pages/global/notifications/presentation.js":  "text/javascript; charset=utf-8",
	"/pages/global/notifications/view.js":          "text/javascript; charset=utf-8",
	"/pages/global/notifications/view.css":         "text/css; charset=utf-8",
	"/adapters/security-wan.js":                    "text/javascript; charset=utf-8",
	"/adapters/security-controller.js":             "text/javascript; charset=utf-8",
	"/pages/system/security/presentation.js":       "text/javascript; charset=utf-8",
	"/pages/system/security/view.js":               "text/javascript; charset=utf-8",
	"/pages/system/security/view.css":              "text/css; charset=utf-8",
	"/adapters/health-controller.js":               "text/javascript; charset=utf-8",
	"/pages/system/health/presentation.js":         "text/javascript; charset=utf-8",
	"/pages/system/health/view.js":                 "text/javascript; charset=utf-8",
	"/pages/system/health/view.css":                "text/css; charset=utf-8",
	"/components/markdown.js":                      "application/javascript; charset=utf-8",
	"/components/markdown.css":                     "text/css; charset=utf-8",
	"/adapters/ai-conversation.js":                 "application/javascript; charset=utf-8",
	"/adapters/rules-controller.js":                "application/javascript; charset=utf-8",
	"/pages/orchestrate/rules/presentation.js":     "application/javascript; charset=utf-8",
	"/pages/orchestrate/rules/view.js":             "application/javascript; charset=utf-8",
	"/pages/orchestrate/rules/view.css":            "text/css; charset=utf-8",
	"/adapters/tasks-controller.js":                "application/javascript; charset=utf-8",
	"/adapters/tasks-replay.js":                    "application/javascript; charset=utf-8",
	"/pages/orchestrate/tasks/presentation.js":     "application/javascript; charset=utf-8",
	"/pages/orchestrate/tasks/view.js":             "application/javascript; charset=utf-8",
	"/pages/orchestrate/tasks/view.css":            "text/css; charset=utf-8",
	"/pages/orchestrate/tasks/replay-dialog.js":    "application/javascript; charset=utf-8",
	"/pages/orchestrate/tasks/replay-dialog.css":   "text/css; charset=utf-8",
	"/adapters/sessions-controller.js":             "application/javascript; charset=utf-8",
	"/pages/orchestrate/sessions/presentation.js":  "application/javascript; charset=utf-8",
	"/pages/orchestrate/sessions/view.js":          "application/javascript; charset=utf-8",
	"/pages/orchestrate/sessions/view.css":         "text/css; charset=utf-8",
	"/adapters/agent-controller.js":                "application/javascript; charset=utf-8",
	"/pages/orchestrate/agent/presentation.js":     "application/javascript; charset=utf-8",
	"/pages/orchestrate/agent/view.js":             "application/javascript; charset=utf-8",
	"/pages/orchestrate/agent/view.css":            "text/css; charset=utf-8",
	"/workspaces/presentation-workspaces.js":       "application/javascript; charset=utf-8",
	"/adapters/workspace-controller.js":            "application/javascript; charset=utf-8",
	"/pages/orchestrate/workspace/presentation.js": "application/javascript; charset=utf-8",
	"/pages/orchestrate/workspace/view.js":         "application/javascript; charset=utf-8",
	"/pages/orchestrate/workspace/view.css":        "text/css; charset=utf-8",

	"/adapters/logs-controller.js":           "application/javascript; charset=utf-8",
	"/pages/system/logs/presentation.js":     "application/javascript; charset=utf-8",
	"/pages/system/logs/view.js":             "application/javascript; charset=utf-8",
	"/pages/system/logs/view.css":            "text/css; charset=utf-8",
	"/themes/accent.js":                      "application/javascript; charset=utf-8",
	"/themes/accent.css":                     "text/css; charset=utf-8",
	"/components/profile-avatars.js":         "application/javascript; charset=utf-8",
	"/adapters/settings-controller.js":       "application/javascript; charset=utf-8",
	"/pages/system/settings/presentation.js": "application/javascript; charset=utf-8",
	"/pages/system/settings/view.js":         "application/javascript; charset=utf-8",
	"/pages/system/settings/view.css":        "text/css; charset=utf-8",
	"/adapters/mcp-controller.js":            "application/javascript; charset=utf-8",
	"/pages/build/mcp/presentation.js":       "application/javascript; charset=utf-8",
	"/pages/build/mcp/view.js":               "application/javascript; charset=utf-8",
	"/pages/build/mcp/view.css":              "text/css; charset=utf-8",

	"/adapters/protocols-controller.js":        "application/javascript; charset=utf-8",
	"/pages/build/protocols/presentation.js":   "application/javascript; charset=utf-8",
	"/pages/build/protocols/view.js":           "application/javascript; charset=utf-8",
	"/pages/build/protocols/gateway-dialog.js": "application/javascript; charset=utf-8",
	"/pages/build/protocols/view.css":          "text/css; charset=utf-8",

	"/adapters/extension-center.js":             "application/javascript; charset=utf-8",
	"/pages/build/extensions/presentation.js":   "application/javascript; charset=utf-8",
	"/pages/build/extensions/view.js":           "application/javascript; charset=utf-8",
	"/pages/build/extensions/view.css":          "text/css; charset=utf-8",
	"/adapters/resource-registry.js":            "application/javascript; charset=utf-8",
	"/pages/build/resources/presentation.js":    "application/javascript; charset=utf-8",
	"/pages/build/resources/view.js":            "application/javascript; charset=utf-8",
	"/pages/build/resources/view.css":           "text/css; charset=utf-8",
	"/components/activity-visual.js":            "application/javascript; charset=utf-8",
	"/components/activity-visual.css":           "text/css; charset=utf-8",
	"/components/notification-center.js":        "application/javascript; charset=utf-8",
	"/components/notification-center.css":       "text/css; charset=utf-8",
	"/adapters/notification-controller.js":      "application/javascript; charset=utf-8",
	"/adapters/audio-media.js":                  "application/javascript; charset=utf-8",
	"/adapters/audio-wireless.js":               "application/javascript; charset=utf-8",
	"/adapters/audio-controller.js":             "application/javascript; charset=utf-8",
	"/pages/connect/audio/presentation.js":      "application/javascript; charset=utf-8",
	"/pages/connect/audio/view.js":              "application/javascript; charset=utf-8",
	"/pages/connect/audio/view.css":             "text/css; charset=utf-8",
	"/adapters/camera-artifacts.js":             "application/javascript; charset=utf-8",
	"/adapters/camera-vision.js":                "application/javascript; charset=utf-8",
	"/adapters/camera-media.js":                 "application/javascript; charset=utf-8",
	"/adapters/camera-controller.js":            "application/javascript; charset=utf-8",
	"/pages/connect/camera/presentation.js":     "application/javascript; charset=utf-8",
	"/pages/connect/camera/view.js":             "application/javascript; charset=utf-8",
	"/pages/connect/camera/view.css":            "text/css; charset=utf-8",
	"/adapters/device-presentation.js":          "application/javascript; charset=utf-8",
	"/adapters/chat-drop.js":                    "application/javascript; charset=utf-8",
	"/components/chat-composer.js":              "application/javascript; charset=utf-8",
	"/assets/patterns/chat-doodles.svg":         "image/svg+xml",
	"/adapters/chat-controller.js":              "application/javascript; charset=utf-8",
	"/pages/connect/chat/presentation.js":       "application/javascript; charset=utf-8",
	"/pages/connect/chat/view.js":               "application/javascript; charset=utf-8",
	"/pages/connect/chat/view.css":              "text/css; charset=utf-8",
	"/pages/connect/groups/presentation.js":     "application/javascript; charset=utf-8",
	"/pages/connect/groups/view.js":             "application/javascript; charset=utf-8",
	"/pages/connect/groups/view.css":            "text/css; charset=utf-8",
	"/components/sidebar-wave.js":               "application/javascript; charset=utf-8",
	"/components/sidebar-wave.css":              "text/css; charset=utf-8",
	"/components/message-tools.js":              "application/javascript; charset=utf-8",
	"/components/message-tools.css":             "text/css; charset=utf-8",
	"/assets/icons/custom/nearmitra-send.svg":   "image/svg+xml",
	"/assets/icons/custom/nearmitra-copy.svg":   "image/svg+xml",
	"/assets/icons/custom/nearmitra-reply.svg":  "image/svg+xml",
	"/assets/icons/custom/nearmitra-attach.svg": "image/svg+xml",
	"/assets/icons/custom/nearmitra-emoji.svg":  "image/svg+xml",
	"/assets/icons/custom/nearmitra-delete.svg": "image/svg+xml",
	"/assets/icons/custom/nearmitra-mic.svg":    "image/svg+xml",
	"/shell/desktop.js":                         "application/javascript; charset=utf-8",
	"/layouts/presentation-layout.js":           "application/javascript; charset=utf-8",
	"/layouts/presentation-layout.css":          "text/css; charset=utf-8",
	"/pages/connect/devices/presentation.js":    "application/javascript; charset=utf-8",
	"/pages/connect/devices/view.js":            "application/javascript; charset=utf-8",
	"/pages/connect/devices/view.css":           "text/css; charset=utf-8",
	"/components/brand-mark.js":                 "application/javascript; charset=utf-8",
	"/components/brand-mark.css":                "text/css; charset=utf-8",
	"/components/header-controls.js":            "application/javascript; charset=utf-8",
	"/components/header-controls.css":           "text/css; charset=utf-8",
	"/components/viewport-guard.js":             "application/javascript; charset=utf-8",
	"/components/incoming-consent.js":           "application/javascript; charset=utf-8",
	"/adapters/transfer-observations.js":        "text/javascript; charset=utf-8",
	"/adapters/home-controller.js":              "application/javascript; charset=utf-8",
	"/adapters/legacy-navigation.js":            "application/javascript; charset=utf-8",
	"/framework/actions/dispatcher.js":          "application/javascript; charset=utf-8",
	"/pages/connect/home/actions.css":           "text/css; charset=utf-8",

	"/framework/schema/contracts.js":      "application/javascript; charset=utf-8",
	"/framework/registry/widgets.js":      "application/javascript; charset=utf-8",
	"/framework/renderer/page.js":         "application/javascript; charset=utf-8",
	"/widgets/home-summary.js":            "application/javascript; charset=utf-8",
	"/widgets/home-panels.js":             "application/javascript; charset=utf-8",
	"/layouts/home-layout.js":             "application/javascript; charset=utf-8",
	"/layouts/home-layout.css":            "text/css; charset=utf-8",
	"/layouts/home-editor.js":             "application/javascript; charset=utf-8",
	"/layouts/home-editor.css":            "text/css; charset=utf-8",
	"/workspaces/home-workspace.js":       "application/javascript; charset=utf-8",
	"/adapters/home-runtime.js":           "application/javascript; charset=utf-8",
	"/pages/connect/home/presentation.js": "application/javascript; charset=utf-8",
	"/pages/connect/home/app.js":          "application/javascript; charset=utf-8",

	"/assets/icons/custom/nearmitra-drive.svg":         "image/svg+xml",
	"/assets/icons/custom/nearmitra-workflow.svg":      "image/svg+xml",
	"/assets/icons/custom/nearmitra-phone-mic.svg":     "image/svg+xml",
	"/assets/icons/custom/nearmitra-light.svg":         "image/svg+xml",
	"/assets/icons/custom/nearmitra-play.svg":          "image/svg+xml",
	"/assets/icons/custom/nearmitra-filter.svg":        "image/svg+xml",
	"/assets/icons/custom/nearmitra-check-success.svg": "image/svg+xml",
	"/agent-connections.js":                            "application/javascript; charset=utf-8",
	"/app.js":                                          "application/javascript; charset=utf-8",
	"/assets/icons/custom/devices-empty.svg":           "image/svg+xml",
	"/assets/icons/custom/nearmitra-assistant.svg":     "image/svg+xml",
	"/assets/icons/custom/nearmitra-chat.svg":          "image/svg+xml",
	"/assets/icons/custom/nearmitra-connect.svg":       "image/svg+xml",
	"/assets/icons/custom/nearmitra-device-pair.svg":   "image/svg+xml",
	"/assets/icons/custom/nearmitra-mark.svg":          "image/svg+xml",
	"/assets/icons/custom/nearmitra-memory.svg":        "image/svg+xml",
	"/assets/icons/custom/nearmitra-nfc.svg":           "image/svg+xml",
	"/assets/icons/custom/nearmitra-proximity.svg":     "image/svg+xml",
	"/assets/icons/custom/nearmitra-terminal.svg":      "image/svg+xml",
	"/assets/icons/custom/nearmitra-usb.svg":           "image/svg+xml",
	"/assets/icons/custom/nearmitra-windows.svg":       "image/svg+xml",
	"/assets/icons/custom/permission-review.svg":       "image/svg+xml",
	"/assets/icons/custom/resources-empty.svg":         "image/svg+xml",
	"/assets/icons/data.js":                            "application/javascript; charset=utf-8",
	"/assets/icons/fluent/add-regular.svg":             "image/svg+xml",
	"/assets/icons/fluent/ai-filled.svg":               "image/svg+xml",
	"/assets/icons/fluent/ai-regular.svg":              "image/svg+xml",
	"/assets/icons/fluent/arrow-right-regular.svg":     "image/svg+xml",
	"/assets/icons/fluent/audio-filled.svg":            "image/svg+xml",
	"/assets/icons/fluent/audio-regular.svg":           "image/svg+xml",
	"/assets/icons/fluent/bluetooth-regular.svg":       "image/svg+xml",
	"/assets/icons/fluent/call-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/camera-filled.svg":           "image/svg+xml",
	"/assets/icons/fluent/camera-regular.svg":          "image/svg+xml",
	"/assets/icons/fluent/chat-filled.svg":             "image/svg+xml",
	"/assets/icons/fluent/chat-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/check-regular.svg":           "image/svg+xml",
	"/assets/icons/fluent/chevron-down-regular.svg":    "image/svg+xml",
	"/assets/icons/fluent/chevron-left-regular.svg":    "image/svg+xml",
	"/assets/icons/fluent/chevron-right-regular.svg":   "image/svg+xml",
	"/assets/icons/fluent/chip-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/circle-regular.svg":          "image/svg+xml",
	"/assets/icons/fluent/clock-regular.svg":           "image/svg+xml",
	"/assets/icons/fluent/close-regular.svg":           "image/svg+xml",
	"/assets/icons/fluent/collapse-regular.svg":        "image/svg+xml",
	"/assets/icons/fluent/devices-filled.svg":          "image/svg+xml",
	"/assets/icons/fluent/devices-regular.svg":         "image/svg+xml",
	"/assets/icons/fluent/document-regular.svg":        "image/svg+xml",
	"/assets/icons/fluent/download-regular.svg":        "image/svg+xml",
	"/assets/icons/fluent/edit-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/error-regular.svg":           "image/svg+xml",
	"/assets/icons/fluent/expand-regular.svg":          "image/svg+xml",
	"/assets/icons/fluent/extensions-filled.svg":       "image/svg+xml",
	"/assets/icons/fluent/extensions-regular.svg":      "image/svg+xml",
	"/assets/icons/fluent/filter-regular.svg":          "image/svg+xml",
	"/assets/icons/fluent/flashlight-regular.svg":      "image/svg+xml",
	"/assets/icons/fluent/folder-regular.svg":          "image/svg+xml",
	"/assets/icons/fluent/globe-regular.svg":           "image/svg+xml",
	"/assets/icons/fluent/groups-filled.svg":           "image/svg+xml",
	"/assets/icons/fluent/groups-regular.svg":          "image/svg+xml",
	"/assets/icons/fluent/health-filled.svg":           "image/svg+xml",
	"/assets/icons/fluent/health-regular.svg":          "image/svg+xml",
	"/assets/icons/fluent/health-window-regular.svg":   "image/svg+xml",
	"/assets/icons/fluent/help-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/home-filled.svg":             "image/svg+xml",
	"/assets/icons/fluent/home-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/info-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/key-regular.svg":             "image/svg+xml",
	"/assets/icons/fluent/lab-regular.svg":             "image/svg+xml",
	"/assets/icons/fluent/laptop-regular.svg":          "image/svg+xml",
	"/assets/icons/fluent/link-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/lock-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/logs-filled.svg":             "image/svg+xml",
	"/assets/icons/fluent/logs-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/mcp-filled.svg":              "image/svg+xml",
	"/assets/icons/fluent/mcp-regular.svg":             "image/svg+xml",
	"/assets/icons/fluent/menu-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/moon-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/more-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/notifications-filled.svg":    "image/svg+xml",
	"/assets/icons/fluent/notifications-regular.svg":   "image/svg+xml",
	"/assets/icons/fluent/phone-regular.svg":           "image/svg+xml",
	"/assets/icons/fluent/pin-regular.svg":             "image/svg+xml",
	"/assets/icons/fluent/protocols-filled.svg":        "image/svg+xml",
	"/assets/icons/fluent/protocols-regular.svg":       "image/svg+xml",
	"/assets/icons/fluent/redo-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/refresh-regular.svg":         "image/svg+xml",
	"/assets/icons/fluent/resources-filled.svg":        "image/svg+xml",
	"/assets/icons/fluent/resources-regular.svg":       "image/svg+xml",
	"/assets/icons/fluent/rules-filled.svg":            "image/svg+xml",
	"/assets/icons/fluent/rules-regular.svg":           "image/svg+xml",
	"/assets/icons/fluent/save-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/search-regular.svg":          "image/svg+xml",
	"/assets/icons/fluent/security-filled.svg":         "image/svg+xml",
	"/assets/icons/fluent/security-regular.svg":        "image/svg+xml",
	"/assets/icons/fluent/sessions-filled.svg":         "image/svg+xml",
	"/assets/icons/fluent/sessions-regular.svg":        "image/svg+xml",
	"/assets/icons/fluent/settings-filled.svg":         "image/svg+xml",
	"/assets/icons/fluent/settings-regular.svg":        "image/svg+xml",
	"/assets/icons/fluent/shield-check-regular.svg":    "image/svg+xml",
	"/assets/icons/fluent/speaker-regular.svg":         "image/svg+xml",
	"/assets/icons/fluent/sun-regular.svg":             "image/svg+xml",
	"/assets/icons/fluent/target-regular.svg":          "image/svg+xml",
	"/assets/icons/fluent/tasks-filled.svg":            "image/svg+xml",
	"/assets/icons/fluent/tasks-regular.svg":           "image/svg+xml",
	"/assets/icons/fluent/temperature-regular.svg":     "image/svg+xml",
	"/assets/icons/fluent/undo-regular.svg":            "image/svg+xml",
	"/assets/icons/fluent/upload-regular.svg":          "image/svg+xml",
	"/assets/icons/fluent/warning-regular.svg":         "image/svg+xml",
	"/assets/icons/fluent/workspace-filled.svg":        "image/svg+xml",
	"/assets/icons/fluent/workspace-regular.svg":       "image/svg+xml",
	"/assets/icons/registry.js":                        "application/javascript; charset=utf-8",
	"/audio-capture.js":                                "application/javascript; charset=utf-8",
	"/batch-replay-fixtures.js":                        "application/javascript; charset=utf-8",
	"/batch-replay-ui.js":                              "application/javascript; charset=utf-8",
	"/batch-replay.js":                                 "application/javascript; charset=utf-8",
	"/box-counter.js":                                  "application/javascript; charset=utf-8",
	"/box-pilot.js":                                    "application/javascript; charset=utf-8",
	"/chat-routing.js":                                 "application/javascript; charset=utf-8",
	"/chat-transfers.js":                               "application/javascript; charset=utf-8",
	"/components.html":                                 "text/html; charset=utf-8",
	"/components/action-menu.js":                       "application/javascript; charset=utf-8",
	"/components/catalog-page.js":                      "application/javascript; charset=utf-8",
	"/components/catalog.css":                          "text/css; charset=utf-8",
	"/components/collection.css":                       "text/css; charset=utf-8",
	"/components/collection.js":                        "application/javascript; charset=utf-8",
	"/components/data-table.js":                        "application/javascript; charset=utf-8",
	"/components/dialog.js":                            "application/javascript; charset=utf-8",
	"/components/displays.js":                          "application/javascript; charset=utf-8",
	"/components/feedback.js":                          "application/javascript; charset=utf-8",
	"/components/forms.js":                             "application/javascript; charset=utf-8",
	"/components/library.css":                          "text/css; charset=utf-8",
	"/components/primitives.css":                       "text/css; charset=utf-8",
	"/components/primitives.js":                        "application/javascript; charset=utf-8",
	"/components/showcase.js":                          "application/javascript; charset=utf-8",
	"/components/support.js":                           "application/javascript; charset=utf-8",
	"/components/tabs.js":                              "application/javascript; charset=utf-8",
	"/extension-center.js":                             "application/javascript; charset=utf-8",
	"/favicon.ico":                                     "image/x-icon",
	"/framework/lifecycle/scope.js":                    "application/javascript; charset=utf-8",
	"/history-pages.js":                                "application/javascript; charset=utf-8",
	"/incoming-media.js":                               "application/javascript; charset=utf-8",
	"/index.html":                                      "text/html; charset=utf-8",
	"/local-session.js":                                "application/javascript; charset=utf-8",
	"/logo.png":                                        "image/png",
	"/native-audio-worklet.js":                         "application/javascript; charset=utf-8",
	"/native-audio.js":                                 "application/javascript; charset=utf-8",
	"/native-pcm-buffer.js":                            "application/javascript; charset=utf-8",
	"/nearby-call.js":                                  "application/javascript; charset=utf-8",
	"/p8.html":                                         "text/html; charset=utf-8",
	"/pages/connect/home/chrome.css":                   "text/css; charset=utf-8",
	"/pages/connect/home/chrome.js":                    "application/javascript; charset=utf-8",
	"/pages/connect/home/entry.js":                     "application/javascript; charset=utf-8",
	"/pages/connect/home/panels.css":                   "text/css; charset=utf-8",
	"/pages/connect/home/panels.js":                    "application/javascript; charset=utf-8",
	"/pilot-replay-inputs.js":                          "application/javascript; charset=utf-8",
	"/replay-comparison-ui.js":                         "application/javascript; charset=utf-8",
	"/replay-comparison.js":                            "application/javascript; charset=utf-8",
	"/replay-experiment.js":                            "application/javascript; charset=utf-8",
	"/replay-publication.js":                           "application/javascript; charset=utf-8",
	"/resource-workspace.js":                           "application/javascript; charset=utf-8",
	"/shell/assistant.js":                              "application/javascript; charset=utf-8",
	"/shell/navigation.js":                             "application/javascript; charset=utf-8",
	"/shell/preview.js":                                "application/javascript; charset=utf-8",
	"/shell/shell.css":                                 "text/css; charset=utf-8",
	"/shell/shell.js":                                  "application/javascript; charset=utf-8",
	"/signal-feed.js":                                  "application/javascript; charset=utf-8",
	"/style.css":                                       "text/css; charset=utf-8",
	"/themes/tokens.css":                               "text/css; charset=utf-8",
	"/wireless-audio.js":                               "application/javascript; charset=utf-8",
}

// serveEmbeddedUI never converts an untrusted URL into a filesystem path.
func serveEmbeddedUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	path := r.URL.Path
	if path == "/" {
		path = "/index.html"
	}
	contentType, allowed := embeddedAssetTypes[path]
	if !allowed || r.URL.RawPath != "" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data, err := webFS.ReadFile("web" + path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	if contentType == "image/svg+xml" {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'none'; style-src 'none'; sandbox")
	}
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}
