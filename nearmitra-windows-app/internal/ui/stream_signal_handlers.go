package ui

import "net/http"

// CallState remains the existing call owner. The dispatch fence prevents a
// delayed local control from overlapping a replacement delivery flow. Legacy
// wire calls still have no session ID or authenticated peer identity.
func (hs *HTTPServer) beginCurrentCallDelivery(w http.ResponseWriter, r *http.Request, kind string, selectedPeer ...string) (func(), bool) {
	peer := ""
	if len(selectedPeer) > 0 {
		peer = selectedPeer[0]
	} else if hs.signaling != nil {
		peer, _ = hs.signaling.Snapshot()["peer_ip"].(string)
	}
	return hs.beginStreamSignalDispatch(w, r, peer, kind, "")
}
