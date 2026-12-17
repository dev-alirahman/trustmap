---
name: gen-pki-fixtures
description: Extend or reproduce the synthetic certificate corpus.
---
# Gen pki fixtures

1. Use the Go version in .go-version and change only the tests under testdata/gen. Use reserved names and fixed UTC times.
2. Run make fixtures twice. Inspect git diff and the manifest. Only certificates and certificate-only containers may be written.
3. Run make verify-fixtures and make check. Check the truststore entries with keytool and OpenSSL. Never install the test CA.
