package gen

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"testing/cryptotest"
	"time"
)

// Synthetic signers exist only in this test process. Never install these roots.
func generate(t *testing.T) map[string][]byte {
	t.Helper()
	cryptotest.SetGlobalRandom(t, 20261217)
	key := func(bits int) *rsa.PrivateKey {
		k, err := rsa.GenerateKey(rand.Reader, bits)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	issue := func(serial int64, name string, subject *rsa.PublicKey, parent *x509.Certificate, signer *rsa.PrivateKey) *x509.Certificate {
		c := &x509.Certificate{
			SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: name},
			NotBefore: asOf.AddDate(-1, 0, 0), NotAfter: asOf.AddDate(2, 0, 0),
			BasicConstraintsValid: true, KeyUsage: x509.KeyUsageDigitalSignature,
		}
		if serial <= 2 {
			c.IsCA = true
			c.KeyUsage |= x509.KeyUsageCertSign
			c.NotBefore = asOf.AddDate(-5, 0, 0)
			c.NotAfter = asOf.AddDate(10, 0, 0)
		} else {
			c.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
			c.DNSNames = []string{name}
		}
		if serial == 4 {
			c.NotAfter = asOf.Add(-24 * time.Hour)
		}
		if serial == 6 {
			c.SignatureAlgorithm = x509.SHA1WithRSA
		}
		if parent == nil {
			parent = c
		}
		der, err := x509.CreateCertificate(rand.Reader, c, parent, subject, signer)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		return parsed
	}
	rootKey, issuerKey := key(2048), key(2048)
	root := issue(1, "TrustMap TEST Root", &rootKey.PublicKey, nil, rootKey)
	issuer := issue(2, "TrustMap TEST Intermediate", &issuerKey.PublicKey, root, rootKey)
	pub := &key(2048).PublicKey
	good := issue(3, host, pub, issuer, issuerKey)
	expired := issue(4, host, pub, issuer, issuerKey)
	wrong := issue(5, "other.trustmap.test", pub, issuer, issuerKey)
	weakSig := issue(6, host, pub, issuer, issuerKey)
	small := issue(7, host, &key(1024).PublicKey, issuer, issuerKey)
	return map[string][]byte{
		"root.pem": bundle(root), "intermediate.pem": bundle(issuer),
		"valid.der": good.Raw, "valid.pem": bundle(good, issuer),
		"expired.pem": bundle(expired, issuer), "wrong-san.pem": bundle(wrong, issuer),
		"missing-intermediate.pem": bundle(good), "sha1.pem": bundle(weakSig, issuer),
		"small-rsa.pem": bundle(small, issuer),
		"trust.jks":     jks(root.Raw), "trust.p12": pfx(t, root.Raw),
	}
}

func bundle(certs ...*x509.Certificate) []byte {
	var out bytes.Buffer
	for _, c := range certs {
		out.Write(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Raw}))
	}
	return out.Bytes()
}
