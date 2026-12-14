// Package localapi adapts the existing local HTTP contracts to their authoritative
// backend owners. It creates no authority, grant, provider or listener.
package localapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/runtime/localauthority"
)

func Bootstrap(authority *localauthority.Authority) audioipc.UIBootstrap {
	ticket, available := authority.IssueTicket()
	if !available {
		return audioipc.UIBootstrap{Version: 1, Reason: "Local bootstrap is unavailable; reopen the app from its trusted launcher."}
	}
	return audioipc.UIBootstrap{Version: 1, Available: true, Origin: ticket.Origin, Ticket: ticket.Value, ExpiresAt: ticket.ExpiresAt}
}

type Session struct {
	Version   int       `json:"version"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

type SessionRequest struct {
	Ticket  string
	Purpose string
}

func (input *SessionRequest) UnmarshalJSON(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	opening, err := d.Token()
	if err != nil {
		return err
	}
	// Preserve the existing null-body behavior: it reaches ticket validation.
	if opening == nil {
		return nil
	}
	if opening != json.Delim('{') {
		return errors.New("Invalid local bootstrap request")
	}
	purposeSeen := false
	for d.More() {
		field, err := d.Token()
		if err != nil {
			return err
		}
		var value json.RawMessage
		if err := d.Decode(&value); err != nil {
			return err
		}
		name, ok := field.(string)
		if !ok {
			return errors.New("Invalid local bootstrap request")
		}
		switch {
		case name == "purpose":
			if purposeSeen || len(value) == 0 || value[0] != '"' || json.Unmarshal(value, &input.Purpose) != nil || input.Purpose != localauthority.CommandPurpose {
				return errors.New("Invalid local session purpose")
			}
			purposeSeen = true
		case strings.EqualFold(name, "ticket"):
			if err := json.Unmarshal(value, &input.Ticket); err != nil {
				return err
			}
		default:
			return errors.New("Invalid local bootstrap request field")
		}
	}
	_, err = d.Token()
	return err
}

func HandleSession(w http.ResponseWriter, r *http.Request, authority func() *localauthority.Authority) {
	var input SessionRequest
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	d.DisallowUnknownFields()
	if d.Decode(&input) != nil {
		http.Error(w, "Invalid local bootstrap request", http.StatusBadRequest)
		return
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		http.Error(w, "Expected one local bootstrap request", http.StatusBadRequest)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	session, err := authority().ExchangeForPurpose(input.Ticket, "http://"+r.Host, input.Purpose)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, Session{Version: 1, Token: session.Value, ExpiresAt: session.ExpiresAt})
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}
