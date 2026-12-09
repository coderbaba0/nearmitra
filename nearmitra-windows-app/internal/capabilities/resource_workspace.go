package capabilities

import "nearmitra-windows-app/internal/resource"

const PhoneBatterySnapshotID = resource.PhoneBatterySnapshotID

// Keep legacy source/wire names while saved data is independent of providers.
// No conversion, extra cache or mutable authority is introduced by aliases.
type WorkspacePeer = resource.WorkspacePeer
type BatteryReading = resource.BatteryReading
type BatteryAttempt = resource.BatteryAttempt
type PhoneBatteryResource = resource.PhoneBatteryResource
type DeviceCheckResult = resource.DeviceCheckResult
type ResourceWorkspace = resource.ResourceWorkspace
