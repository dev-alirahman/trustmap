# External report formats and Istio policy resolution

**Reviewed 2026-12-17 · Design decision for M4 and M6 · PLAN §13.3, questions 5, 7 and 8**

TrustMap must distinguish observed, configured and inferred behavior. Build separate adapters that emit evidence with origin, producer version and observation time. Reports are untrusted input. They never authorize network connections, local file access or command execution. This decision adds no runtime dependency to M0.

## CycloneDX CBOM

Use [CycloneDX/cyclonedx-go](https://github.com/CycloneDX/cyclonedx-go#compatibility) for JSON instead of maintaining a second full BOM model. The Apache-2.0 module supports both 1.6 and 1.7 from v0.11.0. The reviewed v0.12.0 requires Go 1.25 or later. Recheck the selected release before adding it. Import both versions and emit 1.7 by default.

Compared the [v0.12.0 JSON tags](https://github.com/CycloneDX/cyclonedx-go/blob/v0.12.0/cyclonedx.go) with the official [1.6](https://github.com/CycloneDX/specification/blob/master/schema/bom-1.6.schema.json) and [1.7](https://github.com/CycloneDX/specification/blob/master/schema/bom-1.7.schema.json) schemas. The Go model covers all six direct fields of `cryptoProperties` including `assetType`, `oid` and four property groups. Every immediate field in the algorithm, certificate, related material and protocol groups has a corresponding tag (36 fields in 1.6, 52 in 1.7). This includes legacy references and the newer `relatedCryptographicAssets`.

Field coverage alone cannot establish lossless conversion. For example, `algorithmFamily` and `ellipticCurve` are Go strings with schema-defined enumerations. Before shipping, validate generated JSON offline against pinned schemas and local references, and round-trip synthetic fixtures for all four groups. Cover deprecated fields, zero security levels, reference integrity and unsupported enum values. Discard sensitive content before typed decoding, including `relatedCryptoMaterialProperties.value`. Never persist raw reports.

## Scanner import contracts

Treat these as field maps for independent adapters. Use synthetic fixtures, bounded size and nesting, strict version checks and allowlisted fields. Ignore additive fields. Redact errors and free text, preserve uncertainty and keep native ratings separate from TrustMap findings.

### PQC Compass

The [published JSON contract](https://github.com/ForexRobotics/pqc-compass/blob/main/docs/json-schema.md) specifies integer `schema_version` 1. Use only the documented format from this AGPL project. Do not vendor its code, rules or fixtures.

- The report object includes `tool` (name and version), `generated` (ISO 8601), `summary` (sparse level counts), `posture` (map by target URI), `findings` (array) and `errors` (string array).
- Each posture has `key_exchange`, `authentication`, `overall` and `weak_options`. A finding carries `target`, `protocol`, `category`, `algorithm`, `role`, `level`, `family`, numeric `score`, `note`, `recommendation` and extensible `detail`. Distinguish configured, supported and negotiated roles.
- A plan adds `kind="plan"`, `actions[]` and nullable `progress`. Import only the report portion. The separate [CBOM export](https://pypi.org/project/pqc-compass/) follows CycloneDX 1.6.

### KEMtrail

Pin support to [v0.3.0](https://github.com/Nextron-Labs/KEMtrail/blob/v0.3.0/src/scan.rs). Its [JSON format](https://github.com/Nextron-Labs/KEMtrail/blob/v0.3.0/docs/usage.md) carries `tool.name` and `tool.version` without a separate schema version. The report also has `started_at`, `duration_ms`, `settings`, `summary` and `targets[]`. JSONL contains one target per line without the report envelope. Require explicit format and version for JSONL and sort normalized records.

- A target row contains [target](https://github.com/Nextron-Labs/KEMtrail/blob/v0.3.0/src/target.rs) (host, port, protocol and optional SNI among other metadata), `state`, `duration_ms`, `key_exchange`, `authentication`, `findings[]` and `probes[]`. Optional fields include address, policy and server banner.
- [Assessment fields](https://github.com/Nextron-Labs/KEMtrail/blob/v0.3.0/src/assess.rs) separate key exchange status, support, negotiation and fallback from authentication status, leaf key, signatures, chain and trust. Preserve yes, no and unknown. Link findings by ID and priority to [probe records](https://github.com/Nextron-Labs/KEMtrail/blob/v0.3.0/src/model.rs) through evidence IDs scoped to the same target.

## Istio mTLS

For sidecars infer two directions per request and keep both decisions. Return UNKNOWN when labels, route, endpoint capabilities or scope are ambiguous. Configuration alone cannot prove handshake success.

1. **Inbound** — Start with PERMISSIVE. Resolve [PeerAuthentication](https://istio.io/latest/docs/reference/config/security/peer_authentication/) `spec.mtls.mode` from mesh (empty selector in the configured root namespace), then destination namespace, then workload `selector.matchLabels`. Use the [oldest matching policy per scope](https://istio.io/latest/docs/concepts/security/) and flag conflicts. Missing mode or UNSET inherits. Apply `portLevelMtls` only on selected workloads using the workload port. STRICT requires mTLS, PERMISSIVE accepts either, DISABLE turns off mesh mTLS. The API page contradicts itself on root selectors. Follow the [Istio 1.32.2 sidecar implementation](https://github.com/istio/istio/blob/1.32.2/pilot/pkg/security/authn/policy_applier.go), which ignores nonempty selectors in the root namespace. Test separately for ambient mode, where DISABLE is unsupported.
2. **Outbound** — Match [DestinationRule](https://istio.io/latest/docs/reference/config/networking/destination-rule/) by resolved host, visibility (`exportTo`) and same-namespace client `workloadSelector`. Search [client, service, then mesh root namespace](https://istio.io/latest/docs/ops/best-practices/traffic-management/). Resolve `trafficPolicy.tls.mode` with the routed subset and matching service port. A matching `portLevelSettings` block resets omitted destination-level settings to defaults. DISABLE skips proxy TLS origination, SIMPLE uses server TLS, MUTUAL uses configured client credentials and ISTIO_MUTUAL uses mesh-managed identities. Record relevant SNI, SAN constraints and verification settings without accessing secrets.
3. **Implicit behavior** — If TLS settings are absent, evaluate [Auto mTLS](https://istio.io/latest/docs/ops/configuration/traffic-management/tls-configuration/) using mesh configuration and endpoint membership. Model gateway upstream and downstream legs independently. Test sidecar and ambient assumptions against the deployed Istio revision before advertising compatibility.
