package resource

import "context"

// PhoneBatteryCompletion decodes an already-completed phone reply into allowed
// battery facts. It performs no I/O. The existing owner invokes it at most once
// after deadline and route/session admission, with the current check context.
// It is an internal trusted port value, never saved or serialized as a reading.
type PhoneBatteryCompletion func(context.Context) PhoneBatteryReply
