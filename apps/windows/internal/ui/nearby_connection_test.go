package ui

import (
	"nearmitra-windows-app/protocols/models"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNearbyRecipientUsesIdentityAndRejectsReusedOrOfflineAddress(t *testing.T) {
	peers := []*models.Peer{{ID: "phone", InternetDeviceID: "stable", IP: "192.0.2.8", IsOnline: true}}
	p, err := nearbyRecipient(peers, "stable", "192.0.2.7")
	if err != nil || p.IP != "192.0.2.8" {
		t.Fatal(p, err)
	}
	if _, err = nearbyRecipient(peers, "previous-occupant", "192.0.2.8"); err == nil {
		t.Fatal("cached IP stole another identity's route")
	}
	peers[0].IsOnline = false
	if _, err = nearbyRecipient(peers, "phone", "192.0.2.8"); err == nil {
		t.Fatal("offline identity fell back to cached IP")
	}
}

func TestChatHandlerRejectsCachedAddressForDifferentIdentity(t *testing.T) {
	hs := isolatedChatServer(t)
	w := httptest.NewRecorder()
	hs.handleChatSend(w, httptest.NewRequest("POST", "/api/chat/send", strings.NewReader(`{"mine":true,"peer_id":"missing-old-identity","peer_ip":"192.0.2.8","text":"private history"}`)))
	if w.Code != 503 || len(hs.chatMgr.GetMessages()) != 0 {
		t.Fatal(w.Code, w.Body.String())
	}
}
