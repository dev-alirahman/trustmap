package gen

import (
	"crypto/sha1" // #nosec G505 -- Required by the JKS v2 wire format.
	"encoding/asn1"
	"encoding/binary"
	"testing"
)

// jks emits one trusted certificate, a fixed timestamp and an empty-password
// integrity digest. ASCII aliases are also valid modified UTF-8.
func jks(cert []byte) []byte {
	b := binary.BigEndian
	var out []byte
	for _, v := range []uint32{0xfeedfeed, 2, 1, 2} {
		out = b.AppendUint32(out, v)
	}
	out = b.AppendUint16(out, 4)
	out = append(out, "root"...)
	out = b.AppendUint64(out, 0)
	out = b.AppendUint16(out, 5)
	out = append(out, "X.509"...)
	size := len(cert)
	if size <= 0 || size > 1<<20 {
		return nil
	}
	out = b.AppendUint32(out, uint32(size))
	out = append(out, cert...)
	digest := sha1.Sum(append([]byte("Mighty Aphrodite"), out...)) // #nosec G401 -- JKS v2 checksum for a public, synthetic anchor only.
	return append(out, digest[:]...)
}

// pfx emits the unencrypted, no-MAC subset of RFC 7292 for public test
// anchors. No key bags, password-based encryption or production encoder.
func pfx(t *testing.T, cert []byte) []byte {
	t.Helper()
	type oid = asn1.ObjectIdentifier
	type data struct {
		Type  oid
		Bytes []byte `asn1:"explicit,tag:0"`
	}
	type attribute struct {
		Type   oid
		Values []oid `asn1:"set"`
	}
	type bag struct {
		Type       oid
		Value      data        `asn1:"explicit,tag:0"`
		Attributes []attribute `asn1:"set"`
	}
	marshal := func(v any) []byte {
		b, err := asn1.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	wrap := func(b []byte) data { return data{oid{1, 2, 840, 113549, 1, 7, 1}, b} }
	safe := marshal([]bag{{
		Type:       oid{1, 2, 840, 113549, 1, 12, 10, 1, 3},
		Value:      data{oid{1, 2, 840, 113549, 1, 9, 22, 1}, cert},
		Attributes: []attribute{{oid{2, 16, 840, 1, 113894, 746875, 1, 1}, []oid{{2, 5, 29, 37, 0}}}},
	}})
	return marshal(struct {
		Version  int
		AuthSafe data
	}{3, wrap(marshal([]data{wrap(safe)}))})
}
