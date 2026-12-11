package extensions

import (
	"context"
	"crypto/sha256"
	"errors"
	"strconv"
	"time"

	"nearmitra-windows-app/internal/resource"
)

// A non-zero-sized, process-local generation token cannot alias an old token
// while an in-flight read still retains it. It is not persisted or advertised.
type adapterGrantEpoch struct{ marker byte }

type adapterReadResult struct {
	value      AdapterValue
	err        error
	observedAt time.Time
}

// Only the installed cached factory can supply this provenance. Old providers
// keep Read semantics and timestamps; no domain/public wire fields are added.
type cachedAdapterProvider interface {
	ReadCached(context.Context) (AdapterValue, time.Time, error)
}

type adapterReadSession struct {
	ctx         context.Context
	cancel      context.CancelFunc
	lease       *resource.AdmissionLease
	grant       string
	operation   string
	source      string
	epoch       *adapterGrantEpoch
	provider    AdapterProvider
	result      chan adapterReadResult
	done        chan struct{}
	cachedInput bool
}

var (
	errAdapterRead          = errors.New("adapter read did not complete")
	errAdapterReadOffline   = errors.New("simulated_offline")
	errAdapterReadSimulated = errors.New("simulated_read_error")
)

// Error formatting is also provider code. Normalize it inside the bounded
// worker, so a blocking or panicking Error method cannot retain s.mu.
func normalizeAdapterReadError(err error) error {
	if err == nil {
		return nil
	}
	switch err.Error() {
	case "simulated_offline":
		return errAdapterReadOffline
	case "simulated_read_error":
		return errAdapterReadSimulated
	default:
		return errAdapterRead
	}
}

// The caller has already verified possession of the current capability bearer.
// It is not an authenticated remote peer key or a general device permission.
func (s *AdapterServer) beginAdapterReadLocked(parent context.Context, token string) (*adapterReadSession, error) {
	ctx, cancel := context.WithTimeout(parent, externalTimeout)
	operation := s.definition.Manifest.Capabilities[0].OperationID
	source := s.Identity() + s.sourceSuffix(operation)
	scope := resource.AdmissionScope{
		Principal: resource.PrincipalRef{Namespace: "external_capability_grant", Key: sha256.Sum256([]byte(token))},
		RequestID: strconv.FormatUint(s.counts.Requests, 10), OperationID: operation, Action: "read", RequestedResourceID: source,
	}
	decision := resource.AdmissionDecision{Outcome: resource.AdmissionAllow, Scope: scope}
	lease, err := s.readAdmission.Acquire(ctx, scope, decision)
	if err != nil {
		cancel()
		return nil, err
	}
	read := &adapterReadSession{
		ctx: ctx, cancel: cancel, lease: lease, grant: s.identity.GrantHash,
		operation: operation, source: source, epoch: s.grantEpoch, provider: s.definition.Provider,
		result: make(chan adapterReadResult, 1), done: make(chan struct{}),
		cachedInput: s.catalog().requiresCachedInput(operation),
	}
	s.activeRead = read
	return read, nil
}

// Only a successful saved identity publication retires a grant. Save errors,
// including failed revoke/reset, preserve the old RAM grant and its read.
func (s *AdapterServer) publishAdapterIdentityLocked(next simulatorIdentity) {
	s.identity = next
	s.grantEpoch = &adapterGrantEpoch{1}
	if s.activeRead != nil {
		s.activeRead.lease.RequestCancel()
		s.activeRead.cancel()
	}
}

func (s *AdapterServer) adapterReadGrantCurrentLocked(read *adapterReadSession) bool {
	operation := s.identity.GrantOperation
	if operation == "" {
		operation = ExternalTemperatureID // Existing legacy temperature grant.
	}
	return read.epoch == s.grantEpoch && read.grant != "" && read.grant == s.identity.GrantHash &&
		read.operation == operation && read.operation == s.definition.Manifest.Capabilities[0].OperationID &&
		read.source == s.Identity()+s.sourceSuffix(read.operation)
}

func (s *AdapterServer) executeAdapterRead(read *adapterReadSession) (AdapterValue, time.Time, error) {
	go func() {
		result := adapterReadResult{err: errAdapterRead}
		completed := false
		defer func() {
			// Moving a provider out of net/http's goroutine must not turn its
			// panic into a process crash or disclose the provider panic value.
			if !completed {
				_ = recover()
				result = adapterReadResult{err: errAdapterRead}
			}
			s.mu.Lock()
			// Publish cleanup completion before retiring the retained owner.
			// Close observes this pointer under the same mutex, so it cannot
			// miss a worker whose admission/done acknowledgement is pending.
			read.lease.Release()
			close(read.done)
			if s.activeRead == read {
				s.activeRead = nil
			}
			s.mu.Unlock()
			// Release before publishing completion, so a successful response
			// cannot race a subsequent sequential read into a false busy error.
			read.result <- result // One bounded result; never waits on the client.
		}()
		if err := read.lease.Activate(read.source, time.Now()); err != nil {
			result.err = err
			completed = true
			return
		}
		if read.cachedInput {
			provider, ok := read.provider.(cachedAdapterProvider)
			if !ok {
				completed = true
				return
			}
			result.value, result.observedAt, result.err = provider.ReadCached(read.ctx)
			if result.err == nil && (result.observedAt.IsZero() || time.Since(result.observedAt) >= time.Minute || time.Until(result.observedAt) > 0) {
				result.err = errAdapterRead
			}
		} else {
			result.value, result.err = read.provider.Read(read.ctx)
		}
		result.err = normalizeAdapterReadError(result.err)
		// Preserve the existing typed payload, detached from provider-owned
		// pointers before it crosses the worker/result boundary.
		if result.value.Number != nil {
			number := *result.value.Number
			result.value.Number = &number
		}
		if result.value.Job != nil {
			job := *result.value.Job
			result.value.Job = &job
		}
		completed = true
	}()
	select {
	case <-read.ctx.Done():
		read.lease.RequestCancel()
		return AdapterValue{}, time.Time{}, read.ctx.Err()
	case result := <-read.result:
		return result.value, result.observedAt, result.err
	}
}
