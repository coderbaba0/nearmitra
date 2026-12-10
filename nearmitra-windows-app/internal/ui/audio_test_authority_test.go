package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"nearmitra-windows-app/internal/resource"
)

// Handler-unit fixtures explicitly supply the trusted context. Separate
// production-ingress tests exercise real bootstrap/session validation; an
// HTTP header alone cannot construct this private context value.
func authorizedAudioFixtureRequest(r *http.Request) *http.Request {
	principal := resource.PrincipalRef{Namespace: "same_user_local_session", Key: [32]byte{1}}
	return r.WithContext(context.WithValue(r.Context(), localOperationContextKey{}, principal))
}

func reserveSystemAudioFixture(t *testing.T) *resource.AdmissionLease {
	t.Helper()
	r := authorizedAudioFixtureRequest(httptest.NewRequest(http.MethodPost, "/api/audio/loopback", nil))
	lease, err := acquireSystemAudio(r)
	if err != nil {
		t.Fatal("fixture could not reserve the host capture slot")
	}
	t.Cleanup(lease.Release)
	return lease
}
