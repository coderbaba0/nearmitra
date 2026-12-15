package extensions

import (
	"bytes"
	"crypto/x509"
	"crypto/x509/pkix"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	identityContractABC   = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	identityContractEmpty = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
)

// Synthetic wrappers characterize the existing key-byte hash only. They are
// deliberately not parsed certificates, TLS sessions or proof of private-key
// possession. Certificate and pin validation remain separate runtime checks.
func TestIdentityContractFingerprintUsesOnlySPKIBytes(t *testing.T) {
	at := time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC)
	first := &x509.Certificate{RawSubjectPublicKeyInfo: []byte("abc"), Raw: []byte("synthetic-first"), Subject: pkix.Name{CommonName: "first"}, NotBefore: at, NotAfter: at.Add(time.Hour)}
	before := *first
	before.RawSubjectPublicKeyInfo = bytes.Clone(first.RawSubjectPublicKeyInfo)
	before.Raw = bytes.Clone(first.Raw)
	if got := fingerprint(first); got != identityContractABC {
		t.Fatalf("SPKI fingerprint=%q want known SHA256(abc)", got)
	}
	second := &x509.Certificate{RawSubjectPublicKeyInfo: []byte("abc"), Raw: []byte("different-synthetic-certificate"), Subject: pkix.Name{CommonName: "different subject"}, NotBefore: at.Add(-time.Hour), NotAfter: at.Add(-time.Minute)}
	if fingerprint(second) != identityContractABC || fingerprint(second) != fingerprint(first) {
		t.Fatal("certificate metadata or dates changed the key-byte hash")
	}
	other := &x509.Certificate{RawSubjectPublicKeyInfo: []byte("abd")}
	if fingerprint(other) == fingerprint(first) {
		t.Fatal("different SPKI bytes produced the fixture's fingerprint")
	}
	if !reflect.DeepEqual(*first, before) {
		t.Fatal("fingerprinting modified the certificate wrapper or byte slices")
	}
	// Formatting accepts a well-formed hash even when the synthetic certificate
	// is expired/unparsed: neither operation independently authenticates it.
	if !validPin(fingerprint(second)) {
		t.Fatal("pin-format validation acquired certificate validity semantics")
	}
}

func TestIdentityContractEmptySPKIIsStillOnlyAHash(t *testing.T) {
	for _, spki := range [][]byte{nil, {}} {
		certificate := &x509.Certificate{RawSubjectPublicKeyInfo: spki}
		if got := fingerprint(certificate); got != identityContractEmpty || !validPin(got) {
			t.Fatalf("empty SPKI hashing/format contract changed: %q", got)
		}
		if spki == nil && certificate.RawSubjectPublicKeyInfo != nil || spki != nil && certificate.RawSubjectPublicKeyInfo == nil {
			t.Fatal("hashing changed nil/empty source bytes")
		}
	}
}

func TestIdentityContractNilCertificateStillPanics(t *testing.T) {
	defer func() {
		failure := recover()
		if failure == nil {
			t.Error("nil synthetic certificate unexpectedly acquired a fingerprint")
		} else if reason, ok := failure.(string); !ok || reason != "nil extension certificate" {
			t.Errorf("nil certificate must use an explicit Go panic, got %T", failure)
		}
	}()
	fingerprint(nil)
}

func TestIdentityContractPinFormattingIsExactLowercase32ByteHex(t *testing.T) {
	for _, tc := range []struct {
		name, pin string
		valid     bool
	}{
		{name: "known hash", pin: identityContractABC, valid: true},
		{name: "all zero bytes are format valid only", pin: strings.Repeat("00", 32), valid: true},
		{name: "all ff bytes", pin: strings.Repeat("ff", 32), valid: true},
		{name: "empty hash is format valid only", pin: identityContractEmpty, valid: true},
		{name: "uppercase", pin: strings.ToUpper(identityContractABC)},
		{name: "mixed case", pin: "B" + identityContractABC[1:]},
		{name: "leading space", pin: " " + identityContractABC},
		{name: "trailing space", pin: identityContractABC + " "},
		{name: "newline", pin: identityContractABC + "\n"},
		{name: "colon prefix", pin: "sha256:" + identityContractABC},
		{name: "hex prefix", pin: "0x" + identityContractABC},
		{name: "odd length", pin: identityContractABC[:63]},
		{name: "nonhex", pin: strings.Repeat("z", 64)},
		{name: "31 bytes", pin: strings.Repeat("ab", 31)},
		{name: "33 bytes", pin: strings.Repeat("ab", 33)},
		{name: "empty"},
		{name: "unknown", pin: "unknown"},
		{name: "separated hex", pin: strings.Repeat("ab:", 31) + "ab"},
		{name: "Unicode hex lookalike", pin: strings.Repeat("ａ", 64)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := tc.pin
			for i := 0; i < 3; i++ {
				if got := validPin(tc.pin); got != tc.valid {
					t.Fatalf("pin format result=%v want%v", got, tc.valid)
				}
			}
			if tc.pin != before {
				t.Fatal("pin formatting normalized or modified the input")
			}
		})
	}
}

func TestIdentityContractSecretFormattingRemainsIndependent(t *testing.T) {
	// The existing secret validator has a separate protocol role. This does not
	// turn a valid fingerprint into a secret, grant or authenticated identity.
	for _, tc := range []struct {
		value string
		valid bool
	}{
		{strings.Repeat("ab", 32), true},
		{strings.Repeat("AB", 32), false},
		{" " + strings.Repeat("ab", 32), false},
		{strings.Repeat("ab", 31), false},
		{"", false},
	} {
		if got := validSecret(tc.value); got != tc.valid {
			t.Errorf("independent secret-format behavior changed: %v want%v", got, tc.valid)
		}
	}
}
