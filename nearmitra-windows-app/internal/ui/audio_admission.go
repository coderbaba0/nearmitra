package ui

import (
	"context"
	"net/http"

	"nearmitra-windows-app/internal/resource"
)

// Preserve the existing single HOST-wide slot, including default and explicit
// endpoint requests across HTTPServer instances. This replaces loopbackMu;
// native handles and live observations retain their existing owners.
var systemAudioAdmission = resource.NewExclusiveAdmission()

type localOperationContextKey struct{}

// Called only after the existing local authority has accepted the request.
// A header, IP, Origin or discovery claim alone cannot create this context.
// The hashed bearer is a per-process local-client reference, not a remote peer
// identity, OS attestation, resource-wide grant or public diagnostic field.
func withLocalOperationAuthority(r *http.Request) *http.Request {
	values := r.Header.Values(localSessionHeader)
	if len(values) != 1 {
		return r
	}
	key, valid := localTokenKey(values[0])
	if !valid {
		return r
	}
	principal := resource.PrincipalRef{Namespace: "same_user_local_session", Key: key}
	return r.WithContext(context.WithValue(r.Context(), localOperationContextKey{}, principal))
}

func localOperationPrincipal(r *http.Request) (resource.PrincipalRef, bool) {
	principal, ok := r.Context().Value(localOperationContextKey{}).(resource.PrincipalRef)
	return principal, ok && principal.Namespace == "same_user_local_session" && principal.Key != [32]byte{}
}

func acquireSystemAudio(r *http.Request) (*resource.AdmissionLease, error) {
	principal, valid := localOperationPrincipal(r)
	if !valid {
		return nil, resource.ErrAdmissionDenied
	}
	scope := resource.AdmissionScope{
		Principal: principal, RequestID: randomLocalToken(),
		OperationID: systemAudioCaptureID, Action: "stream",
		RequestedResourceID: r.URL.Query().Get("device"),
	}
	// This compatible local operation was explicitly requested through the
	// authenticated local interface. No new remote/peer permission is inferred.
	decision := resource.AdmissionDecision{Outcome: resource.AdmissionAllow, Scope: scope}
	return systemAudioAdmission.Acquire(r.Context(), scope, decision)
}
