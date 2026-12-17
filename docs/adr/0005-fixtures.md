# 0005 · Reproducible public PKI samples

Accepted 2026-12-17. External CA files and real stores are excluded. Ordinary
OpenSSL and keytool generation may vary timestamps, randomness and salts.
Generate the corpus in a Go test with [testing/cryptotest](https://pkg.go.dev/testing/cryptotest).
Pin Go 1.26.12 for reproduction. The random stream can change across toolchain
versions. Revalidate the manifest and semantics before upgrading.

All signing material is synthetic, publicly reproducible and ephemeral.
No key is serialized. The CLI cannot import these test-only files. Test
a fixed UTC instant and a reserved .test hostname. Store public anchors
using a single JKS v2 trusted entry and an unencrypted, MAC-free
[PKCS#12](https://www.rfc-editor.org/rfc/rfc7292) certificate bag with a Java
trust attribute. Neither store needs a secret. The public PKCS#12 example
has no authenticity guarantee. Never use either for operational trust.

The two narrowly scoped gosec exceptions in stores_test.go allow the SHA-1
digest mandated by the legacy JKS format for these bytes. A separate test
certificate deliberately uses a SHA-1 signature and must fail validation.
Compare the two trust anchors with keytool and OpenSSL, then verify that
the CLI builds without the generator. These examples establish file
interoperability, not support for importing untrusted stores.
