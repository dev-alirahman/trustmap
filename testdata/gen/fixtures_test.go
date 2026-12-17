// Package gen creates synthetic public certificates inside Go tests only.
package gen

import (
	"bytes"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const host = "api.trustmap.test"

var asOf = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

func parse(t *testing.T, data []byte) []*x509.Certificate {
	t.Helper()
	var certs []*x509.Certificate
	for len(data) > 0 {
		b, rest := pem.Decode(data)
		if b == nil || b.Type != "CERTIFICATE" || !bytes.Equal(pem.EncodeToMemory(b), data[:len(data)-len(rest)]) {
			t.Fatal("expected only canonical public PEM certificates")
		}
		c, err := x509.ParseCertificate(b.Bytes)
		if err != nil {
			t.Fatal(err)
		}
		certs = append(certs, c)
		data = rest
	}
	if len(certs) == 0 {
		t.Fatal("empty bundle")
	}
	return certs
}

func TestCases(t *testing.T) {
	files := generate(t)
	root := parse(t, files["root.pem"])[0]
	roots := x509.NewCertPool()
	roots.AddCert(root)
	if !root.IsCA || root.CheckSignatureFrom(root) != nil {
		t.Fatal("invalid root")
	}
	for _, tc := range []struct{ name, want string }{
		{"valid", "ok"}, {"expired", "expired"}, {"wrong-san", "name"}, {"missing-intermediate", "issuer"}, {"sha1", "sha1"}, {"small-rsa", "weak"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chain := parse(t, files[tc.name+".pem"])
			leaf := chain[0]
			inter := x509.NewCertPool()
			for _, c := range chain[1:] {
				inter.AddCert(c)
			}
			paths, err := leaf.Verify(x509.VerifyOptions{Roots: roots, Intermediates: inter, CurrentTime: asOf, DNSName: host})
			var invalid x509.CertificateInvalidError
			var mismatch x509.HostnameError
			var unknown x509.UnknownAuthorityError
			var insecure x509.InsecureAlgorithmError
			switch tc.want {
			case "ok", "weak":
				if err != nil || len(paths) != 1 || len(paths[0]) != 3 {
					t.Fatalf("unexpected path: %v", err)
				}
				if tc.want == "weak" && leaf.PublicKey.(*rsa.PublicKey).N.BitLen() != 1024 {
					t.Fatal("expected a 1024-bit key")
				}
				if tc.want == "ok" && !bytes.Equal(leaf.Raw, files["valid.der"]) {
					t.Fatal("DER mismatch")
				}
			case "expired":
				if !errors.As(err, &invalid) || invalid.Reason != x509.Expired || !leaf.NotAfter.Before(asOf) {
					t.Fatalf("expected expiration, got %v", err)
				}
			case "name":
				if !errors.As(err, &mismatch) {
					t.Fatalf("expected SAN mismatch, got %v", err)
				}
			case "issuer":
				if len(chain) != 1 || !errors.As(err, &unknown) {
					t.Fatalf("expected missing issuer, got %v", err)
				}
			case "sha1":
				if len(chain) != 2 || leaf.SignatureAlgorithm != x509.SHA1WithRSA || err == nil || !errors.As(leaf.CheckSignatureFrom(chain[1]), &insecure) {
					t.Fatalf("expected rejected SHA-1 signature, got %v", err)
				}
			}
		})
	}
}

func TestGolden(t *testing.T) {
	files := generate(t)
	entries, err := os.ReadDir("../fixtures")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if _, ok := files[entry.Name()]; !ok || !entry.Type().IsRegular() {
			t.Fatal("unexpected file or symlink in fixtures")
		}
	}

	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	var manifest strings.Builder
	for _, n := range names {
		data := files[n]
		fmt.Fprintf(&manifest, "%x  %s\n", sha256.Sum256(data), n)
		compare(t, "fixtures", n, data)
	}
	compare(t, "golden", "SHA256SUMS", []byte(manifest.String()))
}

func compare(t *testing.T, dir, name string, want []byte) {
	t.Helper()
	root, err := os.OpenRoot(filepath.Join("..", dir))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	if os.Getenv("TRUSTMAP_UPDATE") == dir || os.Getenv("TRUSTMAP_UPDATE") == "all" {
		if err := root.WriteFile(name, want, 0600); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := root.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from regenerated output. Check .go-version and review the fixture change", name)
	}
}
