package extensions

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"nearmitra-windows-app/internal/resource"
)

type simulatorIdentity struct {
	Version        int
	Key            []byte
	Certificate    []byte
	GrantOperation string
	GrantHash      string
}
type SimulatorCounts struct {
	Requests     uint64 `json:"total_requests"`
	Connections  uint64 `json:"accepted_connections"`
	PairAttempts uint64 `json:"pair_attempts"`
	Metadata     uint64 `json:"metadata_requests"`
	Reads        uint64 `json:"read_requests"`
	Revokes      uint64 `json:"revoke_requests"`
}
type AdapterServer struct {
	mu                     sync.Mutex
	path                   string
	identity               simulatorIdentity
	code                   string
	pin                    string
	definition             AdapterDefinition
	counts                 SimulatorCounts
	countObserver          *adapterCountObserver
	runtime                *adapterRuntime
	identityStore          adapterIdentityRepository
	identityStorageWarning string
	readAdmission          *resource.ExclusiveAdmission
	grantEpoch             *adapterGrantEpoch
	activeRead             *adapterReadSession
	registeredCatalog      *adapterCatalog
}

func randomSecret() string {
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		panic(err)
	}
	return hex.EncodeToString(data)
}
func tokenHash(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}

// ExternalSimulator and its constructor remain source/wire compatible.
type ExternalSimulator = AdapterServer

func NewExternalSimulator(path, mode string, onCount func(SimulatorCounts)) (*ExternalSimulator, error) {
	definition, err := TemperatureAdapter(mode)
	if err != nil {
		return nil, err
	}
	return NewAdapterServer(path, definition, onCount)
}
func NewAdapterServer(path string, definition AdapterDefinition, onCount func(SimulatorCounts)) (*AdapterServer, error) {
	return newAdapterServerWithIdentityRepository(path, definition, onCount, nil)
}

func newAdapterServerWithIdentityRepository(path string, definition AdapterDefinition, onCount func(SimulatorCounts), repository adapterIdentityRepository) (*AdapterServer, error) {
	catalog, catalogErr := catalogForAdapterDefinition(definition)
	if catalogErr != nil || definition.Provider == nil || catalog.validate(&definition.Manifest) != nil {
		return nil, errors.New("Unsupported read-only adapter definition")
	}
	definition.Manifest = resource.CloneExtensionManifest(definition.Manifest)
	s := &AdapterServer{registeredCatalog: catalog, path: path, definition: definition, code: randomSecret(), countObserver: newAdapterCountObserver(onCount), runtime: newAdapterRuntime(), identityStore: repository, readAdmission: resource.NewExclusiveAdmission(), grantEpoch: &adapterGrantEpoch{1}}
	loaded, err := s.identityRepository().Load()
	s.identity = cloneRepositoryIdentity(loaded)
	if errors.Is(err, os.ErrNotExist) {
		pub, key, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, err
		}
		serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
		if err != nil {
			return nil, err
		}
		template := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "NearMitra external simulator"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(5, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
		der, err := x509.CreateCertificate(rand.Reader, template, template, pub, key)
		if err != nil {
			return nil, err
		}
		s.identity = simulatorIdentity{Version: 1, Key: key, Certificate: der}
		if err = s.saveIdentity(s.identity); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, errors.New("Cannot load simulator identity for this Windows user; refusing to replace it")
	}
	cert, err := validateAdapterIdentity(s.identity)
	if err != nil {
		return nil, err
	}
	if s.identityStorageWarning != "" {
		return nil, errors.New("Adapter identity was saved, but storage cleanup requires review; refusing startup before listening")
	}
	s.pin = fingerprint(cert)
	return s, nil
}

// Keep the existing v1/key/certificate checks shared by both storage paths;
// this adds no TLS profile, grant validation or certificate trust rule.
func validateAdapterIdentity(value simulatorIdentity) (*x509.Certificate, error) {
	if value.Version != 1 || len(value.Key) != ed25519.PrivateKeySize {
		return nil, errors.New("Invalid simulator identity")
	}
	cert, err := x509.ParseCertificate(value.Certificate)
	if err != nil {
		return nil, err
	}
	key := ed25519.PrivateKey(value.Key)
	if !key.Public().(ed25519.PublicKey).Equal(cert.PublicKey) {
		return nil, errors.New("Simulator certificate/key mismatch")
	}
	return cert, nil
}

// IdentityStorageWarning is a static local host diagnostic, never key material
// or a provider response. The host reads it after releasing request ownership.
func (s *AdapterServer) IdentityStorageWarning() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.identityStorageWarning
}
func (s *AdapterServer) Identity() string {
	prefix, _, ok := s.catalog().recipe(s.definition.Manifest.Capabilities[0].OperationID)
	if !ok {
		return ""
	}
	return prefix + s.pin
}
func (s *AdapterServer) Fingerprint() string { return s.pin }

// PairingCode is only for the owner's local console/out-of-band transfer.
func (s *AdapterServer) PairingCode() string { return s.code }
func (s *AdapterServer) TLSConfig() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{s.identity.Certificate}, PrivateKey: ed25519.PrivateKey(s.identity.Key)}}}
}
func (s *AdapterServer) Counts() SimulatorCounts {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counts
}
func (s *AdapterServer) ConnectionObserved() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counts.Connections++
	s.notifyCountsLocked()
}
func (s *AdapterServer) ResetAccess() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.identity
	next.GrantHash = ""
	if err := s.saveIdentity(next); err != nil {
		return err
	}
	s.publishAdapterIdentityLocked(next)
	return nil
}
func (s *AdapterServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	status, reply := s.prepareHTTPReply(r)
	// Response composition is the authorization linearization point. A later
	// revoke cannot retract already composed/delivered bytes; the desktop's
	// existing cancellation/epoch owner rejects its own late completions.
	// Network backpressure must never retain the authoritative state mutex.
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(reply)
}

func (s *AdapterServer) prepareHTTPReply(r *http.Request) (status int, reply externalReply) {
	reply = externalReply{Version: 1, InstanceID: s.Identity()}
	if s.isStopping() {
		reply.Error = "provider_read_error"
		return http.StatusServiceUnavailable, reply
	}
	s.mu.Lock()
	locked := true
	defer func() {
		// A panicking request body must not leave the state locked or cause
		// an unlock of an already-unlocked mutex during HTTP panic recovery.
		if !locked {
			s.mu.Lock()
		}
		if reply.Manifest != nil {
			manifest := resource.CloneExtensionManifest(*reply.Manifest)
			reply.Manifest = &manifest
		}
		reply.Observation = resource.CloneObservation(reply.Observation)
		s.notifyCountsLocked()
		s.mu.Unlock()
	}()
	s.counts.Requests++
	if s.isStopping() {
		reply.Error = "provider_read_error"
		return http.StatusServiceUnavailable, reply
	}
	if r.URL.RawQuery != "" || (r.Method == "GET" && (r.ContentLength > 0 || len(r.TransferEncoding) > 0)) {
		reply.Error = "invalid_request"
		return http.StatusBadRequest, reply
	}
	if r.URL.Path == externalPrefix+"pair" && r.Method == "POST" {
		s.counts.PairAttempts++
		attempt := s.counts.PairAttempts
		// Reserve the attempt ordinal before decoding. Later concurrent
		// attempts cannot retroactively exhaust this attempt's allowance.
		s.mu.Unlock()
		locked = false
		var request pairRequest
		decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 4096))
		decoder.DisallowUnknownFields()
		decodeErr := decoder.Decode(&request)
		s.mu.Lock()
		locked = true
		if s.isStopping() {
			reply.Error = "provider_read_error"
			return http.StatusServiceUnavailable, reply
		}
		if decodeErr != nil || r.Context().Err() != nil || request.Version != 1 || request.OperationID != s.definition.Manifest.Capabilities[0].OperationID || !validSecret(request.PairingCode) || attempt > 8 || s.code == "" || subtle.ConstantTimeCompare([]byte(request.PairingCode), []byte(s.code)) != 1 {
			reply.Error = "pairing_rejected"
			return http.StatusForbidden, reply
		}
		token := randomSecret()
		next := s.identity
		next.GrantHash = tokenHash(token)
		next.GrantOperation = request.OperationID
		if s.saveIdentity(next) != nil {
			reply.Error = "credential_storage_failed"
			return http.StatusInternalServerError, reply
		}
		s.publishAdapterIdentityLocked(next)
		s.code = ""
		// A completed durable save cannot safely be rolled back here. Keep RAM
		// and the consumed one-time code consistent with that committed record,
		// but do not acknowledge a fresh grant after known stop/cancellation.
		if s.isStopping() {
			reply.Error = "provider_read_error"
			return http.StatusServiceUnavailable, reply
		}
		if r.Context().Err() != nil {
			reply.Error = "pairing_rejected"
			return http.StatusForbidden, reply
		}
		manifest := s.definition.Manifest
		reply.Manifest = &manifest
		reply.GrantToken = token
		reply.OperationID = s.definition.Manifest.Capabilities[0].OperationID
		return http.StatusOK, reply
	}
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	grantOperation := s.identity.GrantOperation
	if grantOperation == "" {
		grantOperation = ExternalTemperatureID
	} // legacy temperature grant only

	if grantOperation != s.definition.Manifest.Capabilities[0].OperationID || !validSecret(token) || s.identity.GrantHash == "" || subtle.ConstantTimeCompare([]byte(tokenHash(token)), []byte(s.identity.GrantHash)) != 1 {
		reply.Error = "access_rejected"
		return http.StatusUnauthorized, reply
	}
	switch {
	case r.URL.Path == externalPrefix+"manifest" && r.Method == "GET":
		s.counts.Metadata++
		manifest := s.definition.Manifest
		reply.Manifest = &manifest
		reply.OperationID = s.definition.Manifest.Capabilities[0].OperationID
	case r.URL.Path == externalPrefix+"read" && r.Method == "GET":
		s.counts.Reads++
		if s.isStopping() {
			reply.Error = "provider_read_error"
			return http.StatusServiceUnavailable, reply
		}
		read, readErr := s.beginAdapterReadLocked(r.Context(), token)
		if readErr != nil {
			reply.Error = "provider_read_error"
			return http.StatusUnprocessableEntity, reply
		}
		defer read.cancel()
		// The trusted provider never executes under the server state mutex.
		// Even an uncooperative provider gets at most one retained worker.
		s.mu.Unlock()
		locked = false
		value, sourceObservedAt, readErr := s.executeAdapterRead(read)
		s.mu.Lock()
		locked = true
		if s.isStopping() {
			reply.Error = "provider_read_error"
			return http.StatusServiceUnavailable, reply
		}
		if read.ctx.Err() != nil || !s.adapterReadGrantCurrentLocked(read) {
			reply.Error = "provider_read_error"
			return http.StatusUnprocessableEntity, reply
		}
		if readErr != nil || !validateAdapterValue(s.definition.Manifest, value) {
			reply.Error = "provider_read_error"
			status := 422
			if readErr != nil && readErr.Error() == "simulated_offline" {
				reply.Error = "simulated_offline"
				status = 503
			}
			if readErr != nil && readErr.Error() == "simulated_read_error" {
				reply.Error = "simulated_read_error"
			}
			return status, reply
		}
		capability := s.definition.Manifest.Capabilities[0]
		observation := &Observation{ExtensionID: s.definition.Manifest.ID, OperationID: capability.OperationID, DeviceID: s.Identity(), SourceID: s.Identity() + s.sourceSuffix(capability.OperationID), ValueType: capability.ValueType, Unit: capability.Unit, ObservedAt: time.Now().UTC(), Simulated: capability.Simulated, Job: value.Job}
		if value.Number != nil {
			observation.Value = *value.Number
		}
		observation.SourceKind = s.sourceKind()
		if read.cachedInput {
			observation.ObservedAt = sourceObservedAt
		}
		reply.Observation = observation

	case r.URL.Path == externalPrefix+"revoke" && r.Method == "POST":
		s.counts.Revokes++
		next := s.identity
		next.GrantHash = ""
		if s.saveIdentity(next) != nil {
			reply.Error = "credential_storage_failed"
			return http.StatusInternalServerError, reply
		}
		s.publishAdapterIdentityLocked(next)
	default:
		reply.Error = "not_found"
		return http.StatusNotFound, reply
	}
	return http.StatusOK, reply
}
