#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C
cd "$(dirname "$0")/../fixtures"
sha256sum -c ../golden/SHA256SUMS
expected=$(openssl x509 -in root.pem -outform DER | sha256sum)
verify_store() {
    local store="$1" type="$2" entries actual
    entries=$(keytool -J-Duser.language=en -J-Duser.country=US -list -keystore "$store" -storetype "$type" -storepass '')
    grep -Fq 'contains 1 entry' <<<"$entries"
    grep -Fq 'trustedCertEntry' <<<"$entries"
    actual=$(keytool -list -rfc -keystore "$store" -storetype "$type" -storepass '' |
        openssl x509 -outform DER | sha256sum)
    test "$actual" = "$expected"
    echo "$store matches the synthetic root"
}
verify_store trust.jks JKS
verify_store trust.p12 PKCS12
actual=$(openssl pkcs12 -in trust.p12 -nokeys -passin pass: -nomacver |
    openssl x509 -outform DER | sha256sum)
test "$actual" = "$expected"
openssl verify -attime 1797508800 -verify_hostname api.trustmap.test -CAfile root.pem -untrusted intermediate.pem valid.pem
