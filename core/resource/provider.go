package resource

import "context"

// ProviderValue is the existing typed adapter output. Presence is explicit:
// numeric zero is a reading, while a job value carries no numeric reading.
type ProviderValue struct {
	Number *float64
	Job    *JobStatus
}

// ReadOnlyProvider is the current one-operation adapter port. Its owner must
// authorize an explicit read before invoking it; this interface grants no
// permission and accepts no remote paths, commands or other operation arguments.
type ReadOnlyProvider interface {
	Read(context.Context) (ProviderValue, error)
}

type ReadOnlyProviderFunc func(context.Context) (ProviderValue, error)

func (f ReadOnlyProviderFunc) Read(ctx context.Context) (ProviderValue, error) {
	return f(ctx)
}
