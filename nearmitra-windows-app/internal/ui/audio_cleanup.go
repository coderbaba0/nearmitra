package ui

// Stop acknowledgment is an IAudioClient API result, not a measurement of
// audible audio, physical-device power, future readiness or a released lease.
type loopbackStopStatus string

const (
	loopbackStopUnknown      loopbackStopStatus = "unknown"
	loopbackStopNotAttempted loopbackStopStatus = "not_attempted"
	loopbackStopAcknowledged loopbackStopStatus = "acknowledged"
	loopbackStopFailed       loopbackStopStatus = "failed"
)

type loopbackCleanupOutcome struct {
	Stop                    loopbackStopStatus
	HRESULT                 uint32
	LocalReferencesReleased bool
}

func (n *nativeLoopback) closeWithOutcome() loopbackCleanupOutcome {
	return n.closeWithOps(func(client *audioCOM) uintptr { return client.Call(11) }, audioRelease)
}

// closeWithOps retains the existing request-owned COM-thread lifetime. The
// narrow callbacks allow native-result tests without real COM objects or media.
// They do not introduce a concurrent/native cancellation path.
func (n *nativeLoopback) closeWithOps(stop func(*audioCOM) uintptr, release func(*audioCOM)) loopbackCleanupOutcome {
	if n == nil {
		return loopbackCleanupOutcome{Stop: loopbackStopUnknown}
	}
	if n.cleanupClaimed {
		return n.cleanupOutcome
	}
	// Detach owned pointers before callbacks and retain an uncertain result
	// until every release call has returned. Repeated cleanup never retries an
	// HRESULT failure or releases the same COM reference a second time.
	wasStarted := n.started
	capture, client, device := n.capture, n.client, n.device
	n.capture, n.client, n.device = nil, nil, nil
	n.started, n.cleanupClaimed = false, true
	n.cleanupOutcome = loopbackCleanupOutcome{Stop: loopbackStopUnknown}
	out := loopbackCleanupOutcome{Stop: loopbackStopNotAttempted}
	if wasStarted {
		out.Stop = loopbackStopUnknown
		if client != nil && stop != nil {
			out.HRESULT = uint32(stop(client))
			if int32(out.HRESULT) < 0 {
				out.Stop = loopbackStopFailed
			} else {
				out.Stop = loopbackStopAcknowledged
			}
		}
	}
	// IUnknown::Release returns a reference count, not an HRESULT. The boolean
	// records completion of our owned-reference release calls only; it does not
	// establish destruction of other references or physical stopping.
	out.LocalReferencesReleased = true
	for _, object := range []*audioCOM{capture, client, device} {
		if object == nil {
			continue
		}
		if release == nil {
			out.LocalReferencesReleased = false
			continue
		}
		release(object)
	}
	n.cleanupOutcome = out
	return out
}
