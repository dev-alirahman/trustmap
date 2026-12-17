# Synthetic test estate

Do not install or deploy any of these certificates. The signing keys are
predictable and intentionally never exported. Validate at 2026-12-17T12:00:00Z
for api.trustmap.test using only root.pem as a trust anchor.

| File | Expected evidence |
| --- | --- |
| root.pem, intermediate.pem | Public issuing chain |
| valid.pem, valid.der | PEM leaf with intermediate and matching DER leaf |
| expired.pem | Leaf expired one day before the reference time |
| wrong-san.pem | Leaf names other.trustmap.test |
| missing-intermediate.pem | Same valid leaf without the intermediate |
| sha1.pem | SHA-1 leaf signature rejected by Go |
| small-rsa.pem | Valid path with a 1024-bit leaf key |
| trust.jks, trust.p12 | One trusted public root each, no key entries |

Run make test to compare all files against in-memory generation. Run
make verify-fixtures for external checks on Linux with keytool, OpenSSL
and sha256sum. Use make fixtures for intentional regeneration and make
golden to update the checksum list after comparison. Review every diff.
