package extensions

import "context"

// simulatedVerifiedAdapterTransport is an explicitly SIMULATED trusted transport
// for non-network owner tests. Its private literal is not TLS evidence. Actual
// externalCall tests use real TLS fixtures and never call this test-only helper.
// It never fills or corrects wire InstanceID/OperationID/observation fields: a
// malformed fixture reply must still fail the production acceptance boundary.
func simulatedVerifiedAdapterTransport(read func(context.Context, externalConfig, string, any) (externalReply, error)) func(context.Context, adapterRequest) (adapterCallResult, error) {
	return func(ctx context.Context, request adapterRequest) (adapterCallResult, error) {
		reply, err := read(ctx, request.config, request.action, request.body)
		if err != nil {
			return adapterCallResult{}, err
		}
		return adapterCallResult{reply: reply, binding: &verifiedAdapterBinding{
			attempt:   request.attempt,
			host:      request.config.Host,
			port:      request.config.Port,
			pin:       request.config.Pin,
			operation: selectedOperation(request.config),
			action:    request.action,
			instance:  adapterInstanceID(request.config.Pin, selectedOperation(request.config)),
		}}, nil
	}
}
