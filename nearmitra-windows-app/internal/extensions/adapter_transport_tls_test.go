package extensions

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestAdapterTransportReissuedSameSPKICertificateRequiresValidLifetime(t *testing.T) {
	sim, err := NewExternalSimulator(filepath.Join(t.TempDir(), "temporary-identity"), "online", nil)
	if err != nil {
		t.Fatal(err)
	}
	// Reissue certificates with the same test key in memory. No certificate is
	// installed or trusted by the OS, and no ConnectionState is fabricated.
	signer, ok := sim.TLSConfig().Certificates[0].PrivateKey.(crypto.Signer)
	if !ok {
		t.Fatal("temporary simulator key cannot sign a fixture certificate")
	}
	at := time.Now().UTC()
	for i, tc := range []struct {
		name          string
		before, after time.Time
		valid         bool
	}{
		{name: "renewed valid certificate", before: at.Add(-time.Hour), after: at.Add(time.Hour), valid: true},
		{name: "expired certificate", before: at.Add(-2 * time.Hour), after: at.Add(-time.Hour)},
		{name: "not yet valid certificate", before: at.Add(time.Hour), after: at.Add(2 * time.Hour)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			template := &x509.Certificate{SerialNumber: big.NewInt(int64(i + 1)), Subject: pkix.Name{CommonName: "temporary reissued TLS fixture"}, NotBefore: tc.before, NotAfter: tc.after, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
			der, err := x509.CreateCertificate(rand.Reader, template, template, signer.Public(), signer)
			if err != nil {
				t.Fatal(err)
			}
			certificate, err := x509.ParseCertificate(der)
			if err != nil || fingerprint(certificate) != sim.Fingerprint() {
				t.Fatal("reissued fixture did not retain its SPKI pin", err)
			}
			var requests atomic.Int32
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Method != http.MethodGet || r.URL.Path != externalPrefix+"manifest" {
					t.Errorf("unexpected fixture request %s %s", r.Method, r.URL)
				}
				manifest := ExternalManifest()
				_ = json.NewEncoder(w).Encode(externalReply{Version: 1, InstanceID: sim.Identity(), OperationID: ExternalTemperatureID, Manifest: &manifest})
			}))
			server.Config.ErrorLog = log.New(io.Discard, "", 0)
			server.TLS = &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: signer}}}
			server.StartTLS()
			defer server.Close()
			host, portText, err := net.SplitHostPort(server.Listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			port, err := strconv.Atoi(portText)
			if err != nil {
				t.Fatal(err)
			}
			request := newAdapterRequest(externalConfig{Version: 1, Host: host, Port: port, Pin: sim.Fingerprint(), OperationID: ExternalTemperatureID}, "manifest", nil)
			result, err := externalCall(context.Background(), request)
			if !tc.valid {
				if err == nil || err.Error() != "identity_mismatch" || result.binding != nil || !reflect.DeepEqual(result.reply, externalReply{}) || requests.Load() != 0 {
					t.Fatalf("invalid certificate lifetime obtained evidence or reached HTTP: err=%v requests=%d", err, requests.Load())
				}
				if _, err := result.accept(request); !errors.Is(err, errInvalidTransportResult) {
					t.Fatal("failed certificate exchange remained acceptable")
				}
				return
			}
			if err != nil {
				t.Fatal("valid reissued same-key certificate was rejected", err)
			}
			reply, err := result.accept(request)
			if err != nil || result.binding == nil || reply.InstanceID != sim.Identity() || reply.Manifest == nil || requests.Load() != 1 {
				t.Fatal("completed real TLS exchange did not supply one acceptable result", err)
			}
		})
	}
}

func TestAdapterPairMissingTransportBindingCannotEnableOrSaveGrant(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-saved-access.dpapi")
	manager := NewExternalManager(path)
	var calls atomic.Int32
	manager.call = func(_ context.Context, request adapterRequest) (adapterCallResult, error) {
		calls.Add(1)
		manifest := ExternalManifest()
		// A syntactically correct wire claim/token has no transport evidence.
		return adapterCallResult{reply: externalReply{Version: 1, InstanceID: adapterInstanceID(request.config.Pin, selectedOperation(request.config)), OperationID: ExternalTemperatureID, Manifest: &manifest, GrantToken: strings.Repeat("d", 64)}}, nil
	}
	state, err := manager.Pair(context.Background(), "127.0.0.1", 43917, strings.Repeat("a", 64), strings.Repeat("c", 64))
	if err != nil || calls.Load() != 1 || state.Enabled || state.Pairing != "unpaired" || state.LastCheck.Status != "failed" || state.LastObservation != nil || state.LastObservationReceivedAt != nil || manager.config.Token != "" || manager.config.Pin != "" || len(manager.Capabilities()) != 0 {
		t.Fatalf("wire-only pair response enabled access or saved a grant: state=%+v err=%v", state, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("rejected pairing wrote protected grant configuration", err)
	}
}

func TestAdapterTransportCorrectTLSWithWrongMetadataScopeRetainsStaleHistory(t *testing.T) {
	for _, mode := range []string{"wrong reply operation", "wrong manifest operation"} {
		t.Run(mode, func(t *testing.T) {
			sim, server, configuration := startExternal(t, filepath.Join(t.TempDir(), "temporary-server"), "online", "")
			manager := NewExternalManager(filepath.Join(t.TempDir(), "temporary-access"))
			pairExternal(t, manager, sim, configuration)
			saved, err := manager.Read(context.Background())
			if err != nil || saved.LastObservation == nil || saved.LastObservationReceivedAt == nil || saved.Stale || saved.LastCheck.Status != "success" {
				t.Fatal("fixture did not save the initial authenticated observation", err)
			}
			token := manager.config.Token
			before := sim.Counts()
			var metadataRequests atomic.Int32
			server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				metadataRequests.Add(1)
				if r.Method != http.MethodGet || r.URL.Path != externalPrefix+"manifest" {
					t.Errorf("metadata check performed another operation: %s %s", r.Method, r.URL)
				}
				manifest := ExternalManifest()
				operation := ExternalTemperatureID
				if mode == "wrong reply operation" {
					operation = LabJobReadID
				} else {
					manifest.Capabilities[0].OperationID = LabJobReadID
				}
				_ = json.NewEncoder(w).Encode(externalReply{Version: 1, InstanceID: sim.Identity(), OperationID: operation, Manifest: &manifest})
			})
			state, err := manager.Test(context.Background())
			if err != nil || metadataRequests.Load() != 1 || state.LastCheck.Status != "failed" || state.Pairing != "paired" || !state.Enabled || !state.Stale || state.Availability != "unknown" || state.LastObservation == nil || !reflect.DeepEqual(state.LastObservation, saved.LastObservation) || state.LastObservationReceivedAt == nil || !state.LastObservationReceivedAt.Equal(*saved.LastObservationReceivedAt) || manager.config.Token != token || sim.Counts().Reads != before.Reads {
				t.Fatalf("correct TLS identity bypassed operation/manifest scope or refreshed saved data: %+v err=%v", state, err)
			}
			caps := manager.Capabilities()
			if len(caps) != 1 || !caps[0].Stale || caps[0].Readiness == "available" || caps[0].LastObservation == nil || !reflect.DeepEqual(caps[0].LastObservation, saved.LastObservation) || metadataRequests.Load() != 1 {
				t.Fatal("cached capability lookup promoted invalid metadata or queried the adapter")
			}
		})
	}
}
