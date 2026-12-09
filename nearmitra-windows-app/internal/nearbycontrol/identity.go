package nearbycontrol

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"time"

	"nearmitra-windows-app/internal/identity"
)

var errInvalidIdentity = errors.New("nearby control identity invalid")

// Identity is local key material for the opt-in control channel. Its fields are
// private so JSON projections cannot serialize the key. Log only redacted
// errors/public fingerprints, never this object or its fields. Possessing this
// local object grants no peer trust or resource permission.
type Identity struct {
	certificate tls.Certificate
	pin         string
}

// Fingerprint identifies the local public key, not a connected/authenticated
// peer, approval or operation grant.
func (local *Identity) Fingerprint() string {
	if local == nil {
		return ""
	}
	return local.pin
}

func validatePeerCertificate(cert *x509.Certificate, now time.Time) error {
	if cert == nil || cert.IsCA || len(cert.UnhandledCriticalExtensions) != 0 ||
		now.Before(cert.NotBefore) || now.After(cert.NotAfter) ||
		cert.KeyUsage != x509.KeyUsageDigitalSignature || len(cert.ExtKeyUsage) != 2 || len(cert.UnknownExtKeyUsage) != 0 ||
		!bytes.Equal(cert.RawIssuer, cert.RawSubject) {
		return errInvalidIdentity
	}
	public, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok || public.Curve != elliptic.P256() || public.X == nil || public.Y == nil || !public.Curve.IsOnCurve(public.X, public.Y) {
		return errInvalidIdentity
	}
	server, client := false, false
	for _, usage := range cert.ExtKeyUsage {
		server = server || usage == x509.ExtKeyUsageServerAuth
		client = client || usage == x509.ExtKeyUsageClientAuth
	}
	if !server || !client || cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature) != nil {
		return errInvalidIdentity
	}
	return nil
}

func validateIdentity(local *Identity, now time.Time) error {
	if local == nil || len(local.certificate.Certificate) != 1 {
		return errInvalidIdentity
	}
	cert, err := x509.ParseCertificate(local.certificate.Certificate[0])
	if err != nil || validatePeerCertificate(cert, now) != nil {
		return errInvalidIdentity
	}
	key, ok := local.certificate.PrivateKey.(*ecdsa.PrivateKey)
	if !ok || key == nil || key.Curve != elliptic.P256() || key.D == nil || key.X == nil || key.Y == nil ||
		!key.PublicKey.Equal(cert.PublicKey) {
		return errInvalidIdentity
	}
	// Use the standard-library conversion to check that the scalar derives the
	// declared public key, rather than trusting an in-memory PublicKey field.
	derived, err := key.ECDH()
	if err != nil || !bytes.Equal(derived.PublicKey().Bytes(), elliptic.Marshal(elliptic.P256(), key.X, key.Y)) ||
		local.pin != identity.FingerprintSPKI(cert.RawSubjectPublicKeyInfo) {
		return errInvalidIdentity
	}
	return nil
}
