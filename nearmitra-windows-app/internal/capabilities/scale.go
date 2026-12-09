package capabilities

import "nearmitra-windows-app/internal/resource"

const ScaleReadWeightID = resource.ScaleReadWeightID
const ScaleFreshFor = resource.ScaleFreshFor

// Receipt time is Windows' observation, not measurement time or stability.
type ScaleReading = resource.ScaleReading
type ScaleAttempt = resource.ScaleAttempt
type ScaleResource = resource.ScaleResource
