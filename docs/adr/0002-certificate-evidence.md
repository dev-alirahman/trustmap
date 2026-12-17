# Certificate readers, algorithm identifiers and TLS evidence

Accepted on 2026-12-17 for the M0 design review, PLAN §13.3 questions 1–4.
No external package is added by this decision. Review exact pins and transitive
dependencies again before integration.

## 1. Restrict input to public certificate material

The two candidates serve different formats. Prefer a certificate-only export
when a container requires credentials or may contain keys. Treat unsupported
input as an explicit coverage gap. A missing or unchecked integrity digest
must never count as verified provenance.

| Candidate reviewed | Evidence and decision |
| --- | --- |
| [keystore-go v4.6.0](https://pkg.go.dev/github.com/pavlo-v-chernykh/keystore-go/v4@v4.6.0), MIT, released 2026-12-04 | JKS only for this assessment. No verified JCEKS support. The [decoder](https://github.com/pavlo-v-chernykh/keystore-go/blob/v4.6.0/decoder.go) buffers encrypted private-key entries during Load, before the caller can select trusted certificates. Even the certificate-chain accessor cannot prevent that read. Reject mixed stores before loading. Prefer a bounded reader that stops at any unsupported entry tag before consuming the payload. Keep JCEKS disabled until a separate reader passes that test. |
| [SSLMate go-pkcs12 v0.8.0](https://pkg.go.dev/software.sslmate.com/src/go-pkcs12@v0.8.0#DecodeTrustStore), BSD-3-Clause, published 2026-12-04 | Preferred candidate for passwordless, certificate-only Java trust exports. DecodeTrustStore expects DER and a Java trust attribute (2.16.840.1.113894.746875.1.1) per certificate. It takes the entire input as bytes. Require a bounded structural check on the same immutable input before accepting it. Reject encrypted content, key bags, mixed or ambiguous containers and unsupported nesting. Never fall back to Decode, DecodeChain or ToPEM. |

The [keystore-go advisories](https://github.com/pavlo-v-chernykh/keystore-go/security/advisories)
cover a legacy v2 digest bypass (GHSA-j282-pjg5-j643), excessive allocations
in Load (GHSA-w88p-9hcw-qvm5) and a private-entry panic (GHSA-p2mm-jr8q-xx5q).
The last two were patched in v4.5.1. SSLMate's
[GO-2026-5052](https://pkg.go.dev/vuln/GO-2026-5052) affected v0.6.0 through
v0.7.1, including DecodeTrustStore. v0.7.2 fixed the authentication bypass.
Retain upstream notices on adoption. Require fuzzing, truncation and resource
limit tests, plus sentinel readers proving that rejected key payloads are
never consumed. No passwords from users or infrastructure belong in fixtures.

## 2. Keep OID classification separate from verification

Use the [NIST CSOR algorithm registry](https://csrc.nist.gov/Projects/Computer-Security-Objects-Register/Algorithm-Registration).
Append each suffix below to 2.16.840.1.101.3.4. Ranges map left-to-right
in the parameter order shown. Expand these into exact entries in tests.

| Suffix | Family | Parameters in order |
| --- | --- | --- |
| 4.1–4.3 | ML-KEM | 512, 768, 1024 |
| 3.17–3.19 | ML-DSA | 44, 65, 87 |
| 3.20–3.25 | SLH-DSA-SHA2 | 128s, 128f, 192s, 192f, 256s, 256f |
| 3.26–3.31 | SLH-DSA-SHAKE | 128s, 128f, 192s, 192f, 256s, 256f |
| 3.32–3.34 | HashML-DSA | 44, 65, 87 with SHA-512 |
| 3.35–3.40 | HashSLH-DSA-SHA2 | Same SLH order, SHA-256 at 128, SHA-512 otherwise |
| 3.41–3.46 | HashSLH-DSA-SHAKE | Same SLH order, SHAKE128 at 128, SHAKE256 otherwise |

Key records by full dotted OID. Store the canonical name, role (KEM or
signature), parameters, prehash and source. Preserve unknown OIDs verbatim
with UNKNOWN status. Keep TLS named groups in their own registry. Certificate
algorithm identifiers cannot establish which group a connection negotiated.

## 3. Prefer ordinary, explicitly authorized TLS handshakes

[RFC 8446 §4.2.8](https://www.rfc-editor.org/rfc/rfc8446.html#section-4.2.8)
permits an empty client share vector. The [uTLS v1.8.1 extension definitions](https://github.com/refraction-networking/utls/blob/v1.8.1/u_tls_extensions.go)
can represent one supported group and serialize an empty vector. This is a
source-level observation. No end-to-end retry behavior was tested. A
HelloRetryRequest selecting a group is provisional evidence only. A retry
may concern a cookie, and servers or intermediaries can reject unusual
handshakes. Timeouts and ambiguous alerts mean UNKNOWN. Use crypto/tls for
M2 and defer uTLS. Validate against loopback fixtures before considering an
exception. Retain explicit allowlists, timeouts and rate limits.

## 4. Use native ML-DSA support where available

[Go 1.27 shipped on 2026-08-19](https://go.dev/doc/devel/release#go1.27.0).
The [release notes](https://go.dev/doc/go1.27#crypto_mldsa) confirm public
crypto/mldsa, ML-DSA public keys and signatures in crypto/x509, and the
44, 65 and 87 signature schemes in TLS 1.3. This supersedes the proposal
status in PLAN §2. Prefer a patched 1.27 toolchain for native verification.
On Go 1.26 or for unsupported algorithms, use bounded metadata extraction
and mark verification UNKNOWN. Never convert a parse result into a trust
decision. Test signature recognition and trust verification independently.
