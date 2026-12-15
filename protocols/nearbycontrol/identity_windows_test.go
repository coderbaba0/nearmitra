package nearbycontrol

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"nearmitra-windows-app/platform/windows/usersecret"
)

func TestNearbyIdentityExplicitProvisionLoadAndRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new-namespace", "identity.dpapi")
	if local, err := LoadIdentity(path); err == nil || local != nil {
		t.Fatal("missing identity was silently provisioned")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("load wrote a missing identity file", err)
	}
	pin, err := ProvisionIdentity(path)
	if err != nil || len(pin) != 64 {
		t.Fatal("explicit synthetic provisioning failed", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for restart := 0; restart < 3; restart++ {
		local, err := LoadIdentity(path)
		if err != nil || local.Fingerprint() != pin || validateIdentity(local, time.Now()) != nil {
			t.Fatal("restart changed the local key or returned invalid identity", err)
		}
		encoded, err := json.Marshal(local)
		if err != nil || string(encoded) != "{}" {
			t.Fatal("identity JSON exposed key material or certificate", err)
		}
	}
	if _, err := ProvisionIdentity(path); err == nil {
		t.Fatal("explicit second provision replaced an existing identity")
	}
	identityAssertFileUnchanged(t, path, before)
	if (&Identity{}).Fingerprint() != "" || (*Identity)(nil).Fingerprint() != "" {
		t.Fatal("empty identity fabricated a fingerprint")
	}
}

func TestNearbyIdentityConcurrentExplicitCreateHasOneWinner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "identity.dpapi")
	start := make(chan struct{})
	results := make(chan string, 4)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			pin, err := ProvisionIdentity(path)
			if err != nil {
				results <- ""
				return
			}
			results <- pin
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	winners, pin := 0, ""
	for result := range results {
		if result != "" {
			winners++
			pin = result
		}
	}
	local, err := LoadIdentity(path)
	if winners != 1 || err != nil || local.Fingerprint() != pin {
		t.Fatal("exclusive create admitted competing identities", winners, err)
	}
}

func TestNearbyIdentityCorruptExistingFilesAreNeverRepaired(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"empty", nil}, {"unrelated ciphertext", []byte("synthetic damaged data")},
		{"oversized", bytes.Repeat([]byte{'x'}, identityFileLimit+1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "identity.dpapi")
			if err := os.WriteFile(path, tc.data, 0600); err != nil {
				t.Fatal(err)
			}
			if local, err := LoadIdentity(path); err == nil || local != nil {
				t.Fatal("invalid existing file produced an identity")
			}
			if _, err := ProvisionIdentity(path); err == nil {
				t.Fatal("existing invalid identity was replaced")
			}
			identityAssertFileUnchanged(t, path, tc.data)
		})
	}
	t.Run("truncated native ciphertext", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "identity.dpapi")
		if _, err := ProvisionIdentity(path); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		data = data[:len(data)/2]
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		if local, err := LoadIdentity(path); err == nil || local != nil {
			t.Fatal("truncated identity was accepted")
		}
		if _, err := ProvisionIdentity(path); err == nil {
			t.Fatal("truncated identity was regenerated")
		}
		identityAssertFileUnchanged(t, path, data)
	})
	t.Run("existing directory", func(t *testing.T) {
		path := t.TempDir()
		if _, err := ProvisionIdentity(path); err == nil {
			t.Fatal("existing directory was replaced")
		}
		if local, err := LoadIdentity(path); err == nil || local != nil {
			t.Fatal("directory was accepted as identity data")
		}
	})
	t.Run("inaccessible existing file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "identity.dpapi")
		before := []byte("synthetic locked fixture")
		if err := os.WriteFile(path, before, 0600); err != nil {
			t.Fatal(err)
		}
		wide, err := windows.UTF16PtrFromString(path)
		if err != nil {
			t.Fatal(err)
		}
		handle, err := windows.CreateFile(wide, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if handle != windows.InvalidHandle {
				windows.CloseHandle(handle)
			}
		}()
		if local, err := LoadIdentity(path); err == nil || local != nil {
			t.Fatal("locked file was accepted")
		}
		if _, err := ProvisionIdentity(path); err == nil {
			t.Fatal("locked existing identity was replaced")
		}
		if err := windows.CloseHandle(handle); err != nil {
			t.Fatal(err)
		}
		handle = windows.InvalidHandle
		identityAssertFileUnchanged(t, path, before)
	})
}

func TestNearbyIdentityRejectsMalformedEncryptedNamespaceAndKeys(t *testing.T) {
	now := time.Now()
	valid := identityStoredFixture(t, elliptic.P256(), now.Add(-time.Hour), now.Add(time.Hour))
	for _, tc := range []struct {
		name   string
		mutate func(*testing.T, *storedIdentity)
		suffix string
	}{
		{"wrong namespace", func(t *testing.T, s *storedIdentity) { s.Namespace = "legacy.adapter.identity" }, ""},
		{"wrong version", func(t *testing.T, s *storedIdentity) { s.Version = 2 }, ""},
		{"missing namespace", func(t *testing.T, s *storedIdentity) { s.Namespace = "" }, ""},
		{"missing certificate", func(t *testing.T, s *storedIdentity) { s.CertificateDER = nil }, ""},
		{"missing private key", func(t *testing.T, s *storedIdentity) { s.PrivateKeyPKCS8 = nil }, ""},
		{"invalid certificate DER", func(t *testing.T, s *storedIdentity) { s.CertificateDER = []byte{0x30, 0} }, ""},
		{"trailing certificate bytes", func(t *testing.T, s *storedIdentity) {
			s.CertificateDER = append(append([]byte(nil), s.CertificateDER...), 0)
		}, ""},
		{"invalid PKCS8", func(t *testing.T, s *storedIdentity) { s.PrivateKeyPKCS8 = []byte{0x30, 0} }, ""},
		{"trailing PKCS8 bytes", func(t *testing.T, s *storedIdentity) {
			s.PrivateKeyPKCS8 = append(append([]byte(nil), s.PrivateKeyPKCS8...), 0)
		}, ""},
		{"different private key", func(t *testing.T, s *storedIdentity) {
			other := identityStoredFixture(t, elliptic.P256(), now.Add(-time.Hour), now.Add(time.Hour))
			s.PrivateKeyPKCS8 = other.PrivateKeyPKCS8
		}, ""},
		{"expired certificate", func(t *testing.T, s *storedIdentity) {
			*s = identityStoredFixture(t, elliptic.P256(), now.Add(-2*time.Hour), now.Add(-time.Hour))
		}, ""},
		{"future certificate", func(t *testing.T, s *storedIdentity) {
			*s = identityStoredFixture(t, elliptic.P256(), now.Add(time.Hour), now.Add(2*time.Hour))
		}, ""},
		{"unsupported curve", func(t *testing.T, s *storedIdentity) {
			*s = identityStoredFixture(t, elliptic.P384(), now.Add(-time.Hour), now.Add(time.Hour))
		}, ""},
		{"unsupported RSA private key", func(t *testing.T, s *storedIdentity) {
			key, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				t.Fatal(err)
			}
			s.PrivateKeyPKCS8, err = x509.MarshalPKCS8PrivateKey(key)
			if err != nil {
				t.Fatal(err)
			}
		}, ""},
		{"extra JSON value", nil, "{}"},
		{"trailing malformed JSON", nil, "x"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved := valid
			saved.CertificateDER = append([]byte(nil), valid.CertificateDER...)
			saved.PrivateKeyPKCS8 = append([]byte(nil), valid.PrivateKeyPKCS8...)
			if tc.mutate != nil {
				tc.mutate(t, &saved)
			}
			plain, err := json.Marshal(saved)
			if err != nil {
				t.Fatal(err)
			}
			identityRejectEncryptedFixture(t, append(plain, tc.suffix...))
		})
	}
	t.Run("unknown JSON field", func(t *testing.T) {
		plain, err := json.Marshal(valid)
		if err != nil {
			t.Fatal(err)
		}
		plain = append(plain[:len(plain)-1], []byte(`,"unexpected":true}`)...)
		identityRejectEncryptedFixture(t, plain)
	})
	t.Run("invalid JSON", func(t *testing.T) { identityRejectEncryptedFixture(t, []byte("{")) })
}

func TestNearbyIdentityUnavailablePathsStayRedacted(t *testing.T) {
	for _, path := range []string{"", "relative-identity.dpapi", filepath.Join(t.TempDir(), "private-path-marker", "missing.dpapi")} {
		local, err := LoadIdentity(path)
		if err == nil || local != nil || strings.Contains(err.Error(), path) && path != "" {
			t.Fatal("unavailable identity error exposes a path or returns identity")
		}
	}
	parent := filepath.Join(t.TempDir(), "private-path-marker")
	if err := os.WriteFile(parent, []byte("synthetic parent file"), 0600); err != nil {
		t.Fatal(err)
	}
	if pin, err := ProvisionIdentity(filepath.Join(parent, "identity.dpapi")); err == nil || pin != "" || strings.Contains(err.Error(), "private-path-marker") {
		t.Fatal("inaccessible provisioning path was accepted or exposed")
	}
	identityAssertFileUnchanged(t, parent, []byte("synthetic parent file"))
}

func TestNearbyIdentityRejectsNonlocalPathsBeforeFilesystem(t *testing.T) {
	for _, path := range []string{
		"", "relative-fixture.dpapi", `C:relative-fixture.dpapi`, `\rooted-fixture.dpapi`,
		`\\fixture-host\share\identity.dpapi`, `//fixture-host/share/identity.dpapi`,
		`\\?\C:\fixture\identity.dpapi`, `//?/C:/fixture/identity.dpapi`,
		`\\.\C:\fixture\identity.dpapi`, `//./C:/fixture/identity.dpapi`,
		`\\?\UNC\fixture-host\share\identity.dpapi`, "file://fixture-host/share/identity.dpapi",
	} {
		// Stop before calling the entry points if the pure guard regresses;
		// these names must never be resolved or used as network probes.
		if localIdentityPath(path) {
			t.Fatal("pure identity path guard accepted a nonlocal namespace")
		}
		if pin, err := ProvisionIdentity(path); err != errIdentityUnavailable || pin != "" {
			t.Fatal("provisioning did not reject before local file creation")
		}
		if local, err := LoadIdentity(path); err != errIdentityUnavailable || local != nil {
			t.Fatal("loading did not reject before local file access")
		}
	}
	for _, path := range []string{filepath.Join(t.TempDir(), "identity.dpapi"), `C:\fixture\identity.dpapi`, `c:/fixture/identity.dpapi`} {
		if !localIdentityPath(path) {
			t.Fatal("pure guard rejected an ordinary absolute drive path")
		}
	}
}

func identityStoredFixture(t *testing.T, curve elliptic.Curve, before, after time.Time) storedIdentity {
	t.Helper()
	key, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "temporary identity fixture"},
		NotBefore: before, NotAfter: after, KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	privateDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return storedIdentity{Namespace: identityNamespace, Version: 1, CertificateDER: der, PrivateKeyPKCS8: privateDER}
}

func identityRejectEncryptedFixture(t *testing.T, plain []byte) {
	t.Helper()
	ciphertext, err := usersecret.Protect(plain)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "identity.dpapi")
	if err := os.WriteFile(path, ciphertext, 0600); err != nil {
		t.Fatal(err)
	}
	if local, err := LoadIdentity(path); err == nil || local != nil {
		t.Fatal("invalid encrypted identity accepted")
	}
	if _, err := ProvisionIdentity(path); err == nil {
		t.Fatal("existing encrypted invalid identity was regenerated")
	}
	identityAssertFileUnchanged(t, path, ciphertext)
}

func identityAssertFileUnchanged(t *testing.T, path string, before []byte) {
	t.Helper()
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("identity file bytes changed after a failed load/provision", err)
	}
}

func TestNearbyIdentityValidationRejectsInMemoryKeyAndPinMismatch(t *testing.T) {
	now := time.Now()
	saved := identityStoredFixture(t, elliptic.P256(), now.Add(-time.Hour), now.Add(time.Hour))
	plain, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	local, err := decodeIdentity(plain, now)
	if err != nil {
		t.Fatal(err)
	}
	pin := local.pin
	local.pin = strings.Repeat("0", 64)
	if validateIdentity(local, now) == nil {
		t.Fatal("pin not derived from local key was accepted")
	}
	key := local.certificate.PrivateKey.(*ecdsa.PrivateKey)
	cert, err := x509.ParseCertificate(saved.CertificateDER)
	if err != nil {
		t.Fatal(err)
	}
	other, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	other.PublicKey = key.PublicKey // Declared public key still matches the cert.
	local = &Identity{certificate: tls.Certificate{Certificate: [][]byte{saved.CertificateDER}, PrivateKey: other}, pin: pin}
	if validateIdentity(local, now) == nil || validatePeerCertificate(cert, now.Add(2*time.Hour)) == nil {
		t.Fatal("scalar/public mismatch or expired live revalidation was accepted")
	}
}

func TestNearbyIdentityPeerCertificateRequirements(t *testing.T) {
	now := time.Now()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		mutate func(*x509.Certificate, *x509.Certificate)
	}{
		{"missing client role", func(cert, _ *x509.Certificate) { cert.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth} }},
		{"extra any role", func(cert, _ *x509.Certificate) { cert.ExtKeyUsage = append(cert.ExtKeyUsage, x509.ExtKeyUsageAny) }},
		{"missing signing usage", func(cert, _ *x509.Certificate) { cert.KeyUsage = 0 }},
		{"extra CA usage", func(cert, _ *x509.Certificate) { cert.KeyUsage |= x509.KeyUsageCertSign }},
		{"CA identity", func(cert, _ *x509.Certificate) { cert.IsCA, cert.BasicConstraintsValid = true, true }},
		{"different issuer", func(_, parent *x509.Certificate) { parent.Subject = pkix.Name{CommonName: "different fixture issuer"} }},
		{"unknown critical extension", func(cert, _ *x509.Certificate) {
			cert.ExtraExtensions = []pkix.Extension{{Id: asn1.ObjectIdentifier{1, 2, 3, 4}, Critical: true, Value: []byte{5, 0}}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "temporary peer fixture"},
				NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature,
				ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}
			parent := *template
			tc.mutate(template, &parent)
			der, err := x509.CreateCertificate(rand.Reader, template, &parent, &key.PublicKey, key)
			if err != nil {
				t.Fatal(err)
			}
			cert, err := x509.ParseCertificate(der)
			if err != nil {
				t.Fatal(err)
			}
			if validatePeerCertificate(cert, now) == nil {
				t.Fatal("unsupported peer certificate was accepted")
			}
		})
	}
}
