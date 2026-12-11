package extensions

import "errors"

var errInvalidTransportResult = errors.New("invalid_transport_result")

// These private values correlate results at a trusted internal call port. They
// are not an attestation against other code executing in this process.
type adapterRequest struct {
	config  externalConfig
	action  string
	body    any
	attempt *adapterAttempt
	catalog *adapterCatalog
}

// The nonzero size gives each live request a distinct attempt pointer.
type adapterAttempt struct {
	marker byte
}

func newAdapterRequest(c externalConfig, action string, body any) adapterRequest {
	return newAdapterRequestWithCatalog(c, action, body, nil)
}
func newAdapterRequestWithCatalog(c externalConfig, action string, body any, catalog *adapterCatalog) adapterRequest {
	return adapterRequest{config: c, action: action, body: body, attempt: &adapterAttempt{}, catalog: catalog}
}
func (request adapterRequest) approvedCatalog() *adapterCatalog {
	if request.catalog != nil {
		return request.catalog
	}
	return defaultAdapterCatalog
}

type adapterCallResult struct {
	reply   externalReply
	binding *verifiedAdapterBinding
}

type verifiedAdapterBinding struct {
	attempt   *adapterAttempt
	host      string
	port      int
	pin       string
	operation string
	action    string
	instance  string
}

func (result adapterCallResult) accept(request adapterRequest) (externalReply, error) {
	binding := result.binding
	operation := selectedOperation(request.config)
	expectedInstance := request.approvedCatalog().instanceID(request.config.Pin, operation)
	if expectedInstance == "" || request.attempt == nil || binding == nil || binding.attempt == nil || binding.attempt != request.attempt ||
		binding.host != request.config.Host || binding.port != request.config.Port || binding.pin != request.config.Pin ||
		binding.operation != operation || binding.action != request.action ||
		binding.instance != expectedInstance || result.reply.InstanceID != binding.instance {
		return externalReply{}, errInvalidTransportResult
	}
	return result.reply, nil
}
