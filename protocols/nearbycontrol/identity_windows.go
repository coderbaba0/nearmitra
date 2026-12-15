package nearbycontrol

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"time"

	"nearmitra-windows-app/core/identity"
	"nearmitra-windows-app/platform/windows/usersecret"
)

const identityNamespace = "nearmitra.nearby.control.identity.v1"
const identityFileLimit = 65536

var errIdentityUnavailable = errors.New("nearby control identity unavailable")
var errIdentityExists = errors.New("nearby control identity already exists; refusing to replace it")

type storedIdentity struct {
	Namespace       string `json:"namespace"`
	Version         int    `json:"version"`
	CertificateDER  []byte `json:"certificate_der"`
	PrivateKeyPKCS8 []byte `json:"private_key_pkcs8"`
}

// ProvisionIdentity explicitly creates a NEW current-user identity. The path is
// supplied only by trusted local composition/tests, never by a remote request.
// Existing or inaccessible files are never replaced, repaired or regenerated.
// A partial new file is retained and rejected if invalid on later load. A sync
// error can leave complete bytes; it does not return a successful provisioning.
// This is not a crash-recovery, portable-backup or directory-durability promise.
func ProvisionIdentity(path string) (string, error) {
	if !localIdentityPath(path) {
		return "", errIdentityUnavailable
	}
	if _, err := os.Lstat(path); err == nil {
		return "", errIdentityExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", errIdentityUnavailable
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", errIdentityUnavailable
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return "", errIdentityUnavailable
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: "NearMitra Nearby control identity"},
		NotBefore: now.Add(-5 * time.Minute), NotAfter: now.AddDate(1, 0, 0),
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return "", errIdentityUnavailable
	}
	privateDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return "", errIdentityUnavailable
	}
	defer clear(privateDER)
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return "", errInvalidIdentity
	}
	local := &Identity{certificate: tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: cert}, pin: identity.FingerprintSPKI(cert.RawSubjectPublicKeyInfo)}
	if validateIdentity(local, now) != nil {
		return "", errInvalidIdentity
	}
	plain, err := json.Marshal(storedIdentity{Namespace: identityNamespace, Version: 1, CertificateDER: der, PrivateKeyPKCS8: privateDER})
	if err != nil {
		return "", errIdentityUnavailable
	}
	defer clear(plain)
	ciphertext, err := usersecret.Protect(plain)
	if err != nil || len(ciphertext) == 0 || len(ciphertext) > identityFileLimit {
		return "", errIdentityUnavailable
	}
	if os.MkdirAll(filepath.Dir(path), 0700) != nil {
		return "", errIdentityUnavailable
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return "", errIdentityExists
		}
		return "", errIdentityUnavailable
	}
	n, writeErr := f.Write(ciphertext)
	if writeErr == nil && n != len(ciphertext) {
		writeErr = io.ErrShortWrite
	}
	if writeErr == nil {
		writeErr = f.Sync()
	}
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		return "", errIdentityUnavailable
	}
	return local.Fingerprint(), nil
}

// LoadIdentity loads only the new identity namespace. It does not generate a
// replacement or consult legacy device IDs, adapter identities or trust files.
func LoadIdentity(path string) (*Identity, error) {
	if !localIdentityPath(path) {
		return nil, errIdentityUnavailable
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, errIdentityUnavailable
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, identityFileLimit+1))
	if err != nil || len(data) == 0 || len(data) > identityFileLimit {
		return nil, errInvalidIdentity
	}
	plain, err := usersecret.Unprotect(data)
	if err != nil {
		return nil, errIdentityUnavailable
	}
	defer clear(plain)
	return decodeIdentity(plain, time.Now())
}

// Reject remote/device namespaces before filesystem access, including Windows
// UNC spelling with forward slashes. Absolute ordinary drive paths are the
// only accepted form; this check itself performs no filesystem/network lookup.
func localIdentityPath(path string) bool {
	volume := filepath.VolumeName(path)
	return filepath.IsAbs(path) && len(volume) == 2 && volume[1] == ':' &&
		(volume[0] >= 'A' && volume[0] <= 'Z' || volume[0] >= 'a' && volume[0] <= 'z')
}

func decodeIdentity(plain []byte, now time.Time) (*Identity, error) {
	var saved storedIdentity
	defer func() { clear(saved.PrivateKeyPKCS8) }()
	decoder := json.NewDecoder(bytes.NewReader(plain))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&saved) != nil || decoder.Decode(new(any)) != io.EOF ||
		saved.Namespace != identityNamespace || saved.Version != 1 || len(saved.CertificateDER) == 0 || len(saved.PrivateKeyPKCS8) == 0 {
		return nil, errInvalidIdentity
	}
	parsedKey, err := x509.ParsePKCS8PrivateKey(saved.PrivateKeyPKCS8)
	if err != nil {
		return nil, errInvalidIdentity
	}
	key, ok := parsedKey.(*ecdsa.PrivateKey)
	if !ok || key.Curve != elliptic.P256() {
		return nil, errInvalidIdentity
	}
	// The standard parser tolerates some noncanonical/trailing forms. New files
	// use exactly the canonical PKCS8 encoding that this provisioner writes.
	canonical, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, errInvalidIdentity
	}
	defer clear(canonical)
	if !bytes.Equal(canonical, saved.PrivateKeyPKCS8) {
		return nil, errInvalidIdentity
	}
	cert, err := x509.ParseCertificate(saved.CertificateDER)
	if err != nil {
		return nil, errInvalidIdentity
	}
	local := &Identity{certificate: tls.Certificate{Certificate: [][]byte{saved.CertificateDER}, PrivateKey: key, Leaf: cert}, pin: identity.FingerprintSPKI(cert.RawSubjectPublicKeyInfo)}
	if validateIdentity(local, now) != nil {
		return nil, errInvalidIdentity
	}
	return local, nil
}
