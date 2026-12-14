package ui

import (
	"context"
	"encoding/json"
	"net/http"

	"nearmitra-windows-app/transports/wan"
)

// The existing sole WAN service backs this typed request port in production.
type wanRequestService interface {
	GeneratePairCodeContext(context.Context) (*wan.WanPairCode, error)
	CancelPairCodeContext(context.Context) error
	ClaimPairCodeContext(context.Context, string) (*wan.WanDevice, error)
	SendDirectPairRequestContext(context.Context, string, string, string, string) (*wan.WanDevice, error)
	RespondPairRequestContext(context.Context, string, string, string, string, string, bool) error
	RemoveTrustedDeviceContext(context.Context, string) error
	CreateSignalingSessionContext(context.Context, string, string, map[string]interface{}) (string, error)
	AcceptSignalingSessionContext(context.Context, string, map[string]interface{}) error
	AddIceCandidateContext(context.Context, string, string, map[string]interface{}) error
	GetSessionContext(context.Context, string) (map[string]interface{}, error)
	GetIncomingSessionsContext(context.Context) ([]map[string]interface{}, error)
	DeleteSessionContext(context.Context, string) error
	TrustedStorageHealth() (string, string)
}

func (hs *HTTPServer) wanRequestService() wanRequestService {
	if hs.wanRequests != nil {
		return hs.wanRequests
	}
	return wan.GetWanService()
}
func wanRequestCancelled(r *http.Request, err error) bool {
	return r.Context().Err() != nil || wan.IsOperationCancellation(err)
}
func wanActionUnavailable(w http.ResponseWriter, err error) bool {
	if !wan.IsOperationBusy(err) {
		return false
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
	return true
}
