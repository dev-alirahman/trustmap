## READ FIRST: Autonomous build mode (this section overrides Section 0 and Section 13.1)

This document is the complete brief for an AI engineer (ChatGPT / Codex) to build TrustMap on its own with minimal human input. If anything below conflicts with ‘wait for my approval’ wording elsewhere in this document, this section wins.

### Operating rules for the agent

1. You own delivery. Do not wait for approval between steps. Make reasonable decisions, record each one in `docs/adr/`, and keep going.
2. Ask the human only for: (a) credentials, accounts or secrets; (b) legal or licensing doubts; (c) destructive or irreversible actions; (d) genuine ambiguity that changes the product direction.
3. Work through milestones M0 to M7 in the order of Section 11. For each slice: create a branch `m<N>/<slice-name>`, implement, run `make test lint vuln`, commit, and open a pull request (or commit to main if the repo allows it).
4. Maintain `docs/STATUS.md` as your memory across sessions. It must contain: current milestone, completed slices, next three slices, blockers, open questions and a decisions log. Update it at the end of every session so the next session can resume without re-reading everything.
5. Self-review before every pull request: apply the security-review checklist from Section 12.3 and fix what you find. If a test or build fails, fix it yourself. After three failed attempts, record the blocker in STATUS.md and move to the next independent slice.
6. In M0, resolve the open verification questions of Section 13.3 yourself using official documentation, and record the answers as ADRs before depending on them.
7. The security rules in `AGENTS.md` and Section 15 are never optional: no private keys, no scanning of systems outside the allowlist, no copying of AGPL code.
8. Stop when the current milestone’s acceptance criteria are met or when your usage budget is nearly exhausted. Then update STATUS.md and finish with: (1) what was done, (2) blockers, (3) the exact prompt for the next session.

### Prompt to paste at the start of every session

```text
Read AGENTS.md, docs/PLAN.md and docs/STATUS.md (create STATUS.md if it does not exist). You are the autonomous lead engineer for TrustMap. Continue from the state recorded in STATUS.md without asking for approval between steps: decide, implement, test, commit and document. Follow the milestone order in PLAN.md Section 11 and use the subagents and skills described in Section 12 as needed. Ask me only for credentials, legal or licensing doubts, destructive actions, or product-direction ambiguity. Work until the current milestone's acceptance criteria are met or your budget runs out, then update docs/STATUS.md and end with what was done, blockers, and the exact prompt for the next session.
```

For the very first session add: ‘Start with M0: scaffold the repository, CI, AGENTS.md, skills, ADRs and the PKI fixture generator.’

### Honest limits of hands-off mode

- Sessions are bounded by time and by your ChatGPT usage allowance (shared with Codex), so the build will take many sessions over days or weeks. The human’s minimum job is to start each session with the prompt above, merge pull requests, and supply credentials when asked.
- Run Codex with an autonomy or approval setting that lets it run commands and tests without asking (see the official Codex docs for the current options). Codex cloud tasks on a connected GitHub repo can work in the background and open pull requests; check the environment’s network settings so Go modules and npm packages can be downloaded.
- Unreviewed security code can contain bugs. CI (tests, fuzzing, govulncheck, gosec), the security-review skill and the security-reviewer subagent are the safety net. Schedule an independent audit pass before the v1.0 release.

# TrustMap - Product Spec, Architecture and Build Plan

Handoff document for ChatGPT / Codex. Version 1.0, December 2026. Target license: Apache-2.0.

## 0. How to use this document

1. Create a public GitHub repository named `trustmap`. Save this file as `docs/PLAN.md`.
2. Copy the files from Section 12 (AGENTS.md, skills, subagents) into the repo.
3. Open Codex (web, CLI or IDE extension) on the repo, paste the Master Prompt from Section 13, and start Milestone M0.
4. Work one milestone at a time (Section 11). Split each milestone into small Codex tasks. Review every diff and run the tests yourself.
5. Use normal ChatGPT chat (Thinking or deep research) for design questions and for verifying library APIs. Use Codex for changes inside the repo.

Usage note: Codex is included in ChatGPT Plus, but ChatGPT and Codex now draw from one shared usage allowance, and Plus is positioned for a few focused coding sessions per week. Plan for small scoped tasks, tests first, no repo-wide refactors, and check the CLI `/status` command for remaining limits.

## 1. Vision

**One-liner:** TrustMap is a self-hosted, read-only tool that builds a live, queryable map of every trust relationship in your infrastructure (who presents which certificate, who trusts which CA, with which algorithms), detects drift between environments, predicts whether a connection will still work after a change, and scores post-quantum and certificate-lifetime readiness.

**Problem:** Outages and security gaps come from relationships, not single certificates: a missing intermediate, a truststore that differs between UAT and production, a client that cannot negotiate a server's new algorithms, a CA rotation that silently breaks dependents. Most existing tools answer only 'when does this expire?'.

**Why now:**

- NIST IR 8547 (final, 27 Oct 2026) deprecates RSA and ECC after 2030 and disallows them after 2035.
- Public TLS certificate lifetimes fall to 200 days (Mar 2026), 100 days (Mar 2027) and 47 days (Mar 2029), so manual rotation will break.
- Cryptographic inventories (CBOM) are becoming expected, but relationships, drift and what-if analysis are not covered by current open tools.

**Users:** platform, DevOps and SRE engineers, security engineers, and PKI owners in regulated or multi-environment organisations.

**Non-goals:** not a CA or certificate issuer; not a vulnerability scanner or exploit tool; not a full certificate-lifecycle suite; never reads or stores private keys; no internet-wide scanning.

## 2. Research findings (verified December 2026)

| Topic | Finding | Source |
| --- | --- | --- |
| PQC schedule | NIST IR 8547 final (27 Oct 2026): quantum-vulnerable public-key algorithms (RSA, ECDSA, EdDSA, DH/ECDH) are deprecated after 2030 and disallowed after 2035. The final text removed the 2024 draft's extra time for RSA-3072, P-256 and Ed25519. | \[1\]\[2\] |
| Federal mandate | EO 14412 and OMB M-26-15: federal high-value assets need PQC key establishment by 31 Dec 2030 and PQ signatures by 31 Dec 2031. | \[1\]\[3\] |
| Standards | FIPS 203 (ML-KEM; ML-KEM-768 is the recommended default), FIPS 204 (ML-DSA), FIPS 205 (SLH-DSA), finalised Aug 2024. HQC was selected Mar 2025 as a backup KEM. Key establishment is migrated first because of harvest-now-decrypt-later. | \[2\]\[3\] |
| Certificate lifetimes | CA/B Forum SC-081v3: max public TLS validity 200 days from 15 Mar 2026, 100 days from 15 Mar 2027, 47 days from 15 Mar 2029. Domain-validation reuse drops to 10 days in 2029. | \[4\]\[5\] |
| Inventory format | CycloneDX 1.6 introduced CBOM (cryptographic bill of materials); 1.7 was released 21 Oct 2025; CycloneDX is ECMA-424. IBM CBOMkit provides source and container scanners plus a viewer. | \[6\]\[7\] |
| Go PQ support | `crypto/tls` offers X25519MLKEM768 by default since Go 1.24 (disable with GODEBUG=tlsmlkem=0; code that sets CurvePreferences explicitly must add it). Go 1.26 shipped Feb 2026. A public ML-DSA API was only proposed for Go 1.27, so parsing PQ certificates needs a fallback. | \[8\]\[9\] |
| Codex | Included in ChatGPT Plus; supports AGENTS.md, skills in `.agents/skills`, subagents in `.codex/agents`, MCP; usage is shared with ChatGPT. | \[10\]\[11\] |

Sources are listed in Section 18. Re-verify anything marked 'verify' before relying on it.

## 3. Competitive landscape and differentiation (honest)

| Tool | What it does | What it does not do |
| --- | --- | --- |
| trustwatch (Go, MIT) | Kubernetes trust-surface monitoring: webhooks, API services, mesh issuers, SPIFFE bundles; policy rules; multi-cluster; history | States it is not a topology visualiser; Kubernetes-focused; no drift, handshake prediction or PQC scoring |
| x509-certificate-exporter, CertAlert | Prometheus expiry metrics for PEM, PKCS#12, JKS/JCEKS; Grafana dashboard | Expiry only |
| PQC Compass (Python, AGPL-3.0), KEMtrail (Rust) | PQC readiness scanning of TLS/SSH/mail/DB endpoints; PQC Compass writes CBOM 1.6 and a migration plan; KEMtrail reports key exchange and authentication separately | Endpoint scanning only: no relationship graph, cross-environment drift or what-if compatibility. Do NOT copy AGPL code |
| IBM CBOMkit | Static CBOM from source code, containers and directories; viewer | Static: no live trust relationships |
| check-truststore (Python, LGPL) | Truststore chain analysis, Graphviz output | Files only: no live endpoints, Kubernetes or drift |
| Commercial CLM / PQC platforms | Broad inventory and automation | Closed and costly |

**TrustMap's wedge (what to build and market):**

1. One queryable trust graph across endpoints, Kubernetes, mesh, files and Java/PKCS#12 stores.
2. Cross-environment drift detection with expected-parity rules.
3. Handshake pre-flight: predict (static) and verify (live) whether client profile A can connect to endpoint B, including what-if changes.
4. Trust diff in pull requests and CI.
5. Immutable snapshots with time-travel and change history.
6. Rotation planner: safe ordering for CA, leaf and trust-anchor changes using dependency edges.
7. PQC and lifetime readiness as lenses on the graph. Import results from other scanners (CBOM, PQC Compass or KEMtrail JSON) instead of competing with them.
8. Single binary, offline-friendly, signed releases.

## 4. Product scope

| ID | Use case | Question answered |
| --- | --- | --- |
| UC1 | Inventory | What certificates, stores and algorithms exist per environment? |
| UC2 | Why-trusted | Why does workload W trust endpoint E? Show the path. |
| UC3 | Blast radius | If CA X is rotated or distrusted, what breaks? |
| UC4 | Drift | What differs between UAT and prod: anchors, chains, algorithms? |
| UC5 | Pre-flight | Will client profile A still connect to endpoint B after change C? |
| UC6 | PQC readiness | Which assets are quantum-vulnerable and in what order should they migrate (key exchange first)? |
| UC7 | Lifetime readiness | Which certificates cannot survive 100-day or 47-day lifetimes because renewal is manual? |
| UC8 | PR gate | Does this change add, remove or alter trust relationships? |
| UC9 | Export | CBOM, SARIF, JSON, HTML report, Prometheus metrics. |

**MVP:** UC1-UC5 and UC9 through CLI and web UI, plus basic UC6. UC7 and UC8 arrive in M5.

**Out of scope for v1:** certificate issuance, Windows certificate store, SSH host-key graph, cloud KMS/HSM inventory, agent-based collection (all possible later).

## 5. Architecture

```mermaid
flowchart LR
  subgraph Collectors
    P[TLS probe]
    F[File and keystore]
    K[Kubernetes and mesh]
    I[Importers: CBOM and scanner JSON]
  end
  Collectors --> N[Normalizer]
  N --> S[(SQLite graph store and snapshots)]
  S --> A[Analyzers: chain, names, crypto, PQC, drift, compat, rotation, score]
  A --> R[Policy engine: CEL and rule packs]
  R --> FND[Findings]
  S --> API[REST API and SSE]
  API --> UI[Web UI: graph, drift, pre-flight, timeline]
  FND --> OUT[CLI, SARIF, JSON, CBOM, HTML, PR comment]
  A --> M[Prometheus metrics]
  M --> G[Grafana dashboards]
```

**Tech stack (propose in an ADR, verify versions and licenses before adopting):**

| Area | Choice |
| --- | --- |
| Language | Go 1.26 or newer, single static binary |
| CLI / config | cobra, YAML config, `log/slog` |
| Storage | SQLite via modernc.org/sqlite (pure Go, no cgo); graph as relational tables plus in-memory graph for analysis |
| X.509 | stdlib `crypto/x509` plus `cryptobyte` fallback that maps unknown signature/key OIDs (for example ML-DSA) to names instead of failing |
| Keystores | Candidates: `github.com/pavlo-v-chernykh/keystore-go` (JKS/JCEKS) and `software.sslmate.com/src/go-pkcs12` (PKCS#12). Verify license and maintenance. Never decrypt private-key entries |
| TLS probing | `crypto/tls` for normal handshakes; evaluate `refraction-networking/utls` for crafted ClientHello messages (testing one group at a time via the HelloRetryRequest technique) |
| Kubernetes | client-go, read-only informers or list calls, shipped ClusterRole with get/list/watch only |
| Policy | CEL (google/cel-go) expressions inside YAML rule packs |
| Web UI | TypeScript, Vite, Cytoscape.js, embedded with `go:embed`; no external CDN at runtime |
| Metrics | prometheus/client\_golang |
| Reports | html/template, SARIF 2.1.0, CycloneDX CBOM JSON (target 1.7, accept 1.6) |
| Release | goreleaser, cosign signatures, Syft SBOM, SLSA/GitHub build provenance |

**Key decisions:**

- D1. Passive and read-only by default. Active probing only against an explicit allowlist.
- D2. Rules are data (YAML plus CEL), not code, because guidance changes (IR 8547 final changed the 2024 draft).
- D3. Report PQC posture separately for key exchange and for authentication (certificates).
- D4. Snapshots are immutable and content-addressed, which gives time-travel and cheap diffs.
- D5. Every finding has a stable ID, evidence, remediation and standard references.
- D6. Interoperate instead of reimplementing: import CBOM and other scanners' JSON.
- D7. All collectors implement one interface; all analyzers are pure functions over a snapshot.
- D8. Output is deterministic (sorted keys, normalised timestamps) so golden-file tests are stable.

## 6. Data model

**Node kinds** (ID format in brackets):

- Environment `[env:name]`, Cluster `[cluster:env:name]`, Host `[host:env:fqdn]`
- Endpoint `[ep:env:host:port:sni]`: protocol, tls\_versions, kex\_groups, cipher\_suites, observed\_at
- Workload `[wl:env:cluster:ns:name]`
- Certificate `[cert:sha256(DER)]`: subject, issuer, SANs, not\_before, not\_after, sig\_alg, key\_alg, key\_size, is\_ca, AKI, SKI, source
- PublicKey `[key:sha256(SPKI)]`: algorithm, size or curve, pq\_class
- TrustStore `[store:env:kind:locator-hash]`: kinds are file-pem, pkcs12, jks, jceks, k8s-configmap, k8s-secret, os-bundle, trust-manager-bundle
- Issuer `[issuer:...]`: cert-manager Issuer/ClusterIssuer, ACME, internal CA
- Policy `[policy:...]`: mesh PeerAuthentication, DestinationRule, gateway TLS mode
- ClientProfile `[profile:name]`: defined in config (for example java-17-default, java-8-legacy, openssl-3.0, curl-8, go-1.26, browser-modern)

**Edge kinds:** PRESENTS (Endpoint to Certificate), ISSUED\_BY (Certificate to Certificate), CERT\_HAS\_KEY, CONTAINS (TrustStore to Certificate), TRUSTS (Workload or ClientProfile to TrustStore), CONNECTS\_TO (Workload to Endpoint, declared or observed), TERMINATES (Gateway or Ingress to Endpoint), MANAGED\_BY (Certificate to Issuer), ENFORCES (Policy to Workload or Endpoint), SAME\_SERVICE (Endpoint to Endpoint across environments, from config mapping).

**Snapshot:** immutable set of nodes and edges plus metadata (content hash as ID, created\_at, tool and collector versions, scope). A diff is the set difference of node and edge IDs plus property changes.

**Finding (YAML shape):**

```yaml
id: TM-CH-001
severity: high            # critical | high | medium | low | info
title: Incomplete certificate chain
description: ...
remediation: ...
asset_refs: [ep:prod:api.example.com:443:api.example.com]
evidence: {presented: 1, missing_issuer_aki: ABCD}
standards: [RFC 5280]
first_seen: snap-a1b2
last_seen: snap-c3d4
suppression: {reason: ..., expires: 2027-03-01}
```

## 7. Rule catalog (initial, all configurable in YAML rule packs)

| ID | Severity | Rule |
| --- | --- | --- |
| TM-CH-001 | high | Presented chain incomplete (missing intermediate) |
| TM-CH-002 | high | Chain does not validate against client profile's trust store (unknown root) |
| TM-CH-003 | low | Chain presented in wrong order |
| TM-CH-004 | high | Expired or expiring intermediate in the active path |
| TM-NM-001 | high | Hostname not covered by SAN (CN-only match is not accepted) |
| TM-NM-002 | low | Wildcard broader than policy allows |
| TM-LT-001 | medium/high | Expires in under 30 / 7 days; expired is critical |
| TM-LT-002 | medium | Root or intermediate expires within 12 months |
| TM-LT-003 | info/medium | Validity exceeds the current CA/B Forum maximum for publicly trusted certificates |
| TM-LT-004 | medium | No automation signal (not managed by cert-manager/ACME); will not survive 100-day then 47-day lifetimes |
| TM-CR-001 | high | RSA key under 2048 bits |
| TM-CR-002 | high | SHA-1 or MD5 in the chain signature |
| TM-CR-003 | high | TLS 1.0 or 1.1 accepted |
| TM-CR-004 | medium | No forward secrecy (static RSA key exchange) accepted |
| TM-CR-005 | info | TLS 1.3 not supported |
| TM-PQ-001 | medium (policy) | Key exchange is classical-only (no hybrid PQ group) |
| TM-PQ-002 | low | Hybrid group supported but not preferred |
| TM-PQ-003 | info | Certificate chain uses RSA/ECDSA/EdDSA (signature migration needed; deprecated after 2030, disallowed after 2035) |
| TM-PQ-004 | info | Client profile lacks ML-KEM support, which blocks future PQ-only servers |
| TM-DR-001 | high | Trust anchor present in one environment but not its parity peer |
| TM-DR-002 | medium | Same service presents different chains or issuers across environments |
| TM-DR-003 | low | Different algorithms or TLS settings across environments |
| TM-DR-004 | medium | Truststore content changed since the last snapshot |
| TM-K8-001 | high | Mesh mTLS mode PERMISSIVE where policy requires STRICT |
| TM-K8-002 | high | Admission webhook caBundle expiring or not matching the serving certificate |
| TM-K8-003 | medium | TLS Secret near expiry or not managed by an issuer |
| TM-K8-004 | medium | Ingress or Gateway certificate does not cover the declared host |
| TM-K8-005 | medium | Trust bundle differs across clusters |
| TM-HY-001 | high | Private key material found in a scanned path (existence flagged, content never read) |
| TM-HY-002 | medium | Keystore or key file permissions too open |

PQC severities are policy-driven through jurisdiction profiles (`nist-ir-8547`, `custom`). Do not hard-code dates in code.

## 8. Core algorithms (specification)

**8.1 Chain building.** Build candidate paths from the leaf using AKI/SKI first, then subject/issuer as fallback (RFC 5280). Verify signatures and validity windows. Use the client profile's trust store as the root pool for validation, and the presented chain plus known intermediates as the pool of intermediates. Report precise reasons (missing issuer with the AKI needed, expired link, signature failure, unknown root).

**8.2 Name verification.** Follow RFC 6125 semantics: SAN dNSName and iPAddress only, case-insensitive, single-label wildcard in the leftmost position only.

**8.3 Crypto and PQC classification.**

- Key exchange class: `classical` (x25519, P-256, DH), `hybrid-pq` (X25519MLKEM768, SecP256r1MLKEM768, SecP384r1MLKEM1024), `pq` (pure ML-KEM), `unknown`.
- Authentication class from certificate public key and signature: RSA, ECDSA and EdDSA are `quantum-vulnerable`; ML-DSA and SLH-DSA are `pq`; unknown OIDs are reported as `unknown`, never silently ignored. Keep an OID table in data (verify the ML-DSA, SLH-DSA and ML-KEM OIDs against the NIST CSOR registry).
- Rank key exchange above signatures for migration priority (harvest-now-decrypt-later affects key exchange today).

**8.4 Handshake pre-flight.**

- Inputs: ClientProfile (trust store ref, min and max TLS, key-exchange groups, signature algorithms, minimum key sizes, name checking on/off, evaluation time) and ServerObservation (presented chain, supported TLS versions and groups from probes).
- Steps: version intersection, group intersection, chain build against the profile's store, name check, algorithm constraints on every chain element, validity at `now` and at `now + delta` for what-if.
- Output: verdict OK, FAIL or UNKNOWN, ordered reasons, confidence, and the evidence used.
- Two modes: static prediction from collected data; live verification (`trustmap verify --live`) performing a real handshake with the profile's settings. Always compare both and flag disagreements as bugs in the simulator.
- What-if: apply a change in memory (replace certificate or chain, remove a root from a store, enable or disable a group), recompute, and render a before/after matrix of all profile-by-endpoint pairs.

**8.5 Drift.** Normalise each store into an anchor set keyed by SPKI hash plus subject. Compare environment pairs defined in config (`parity` groups with `allow_extra` and `ignore` lists). Classify differences as expected or unexpected. Also compare presented chains and algorithm sets for endpoints linked by SAME\_SERVICE.

**8.6 Rotation planner.** Given a proposed change to a CA or leaf, traverse TRUSTS, CONTAINS and CONNECTS\_TO edges to find affected stores, workloads and endpoints. Emit an ordered plan: distribute the new anchor, verify with live probes, switch the issuer, verify again, remove the old anchor after the observation window, plus rollback steps.

**8.7 Scoring.** Five sub-scores from 0 to 100, with default weights (configurable): chain integrity 25, lifetime and automation 20, crypto strength 20, PQC readiness 20 (key exchange 60 percent, authentication 40 percent), drift 15. Penalty equals severity weight times exposure times asset criticality, capped per category. Exposure and criticality come from tags such as `internet-facing` and `data-lifetime-long`. Every deducted point must link to a finding so the score is explainable. Do not present a single number without its breakdown.

## 9. Dashboards and visualisation

**Web UI** (embedded in the binary, works offline):

- **Overview:** health score with breakdown, top 10 risks, expiry timeline (next 90 days), PQC split (key exchange and authentication shown separately), drift summary per environment pair.
- **Graph Explorer** (Cytoscape.js): filter by environment, node kind and severity; click a node for evidence. Actions: *Why trusted?* (highlight the path), *Blast radius* (reverse reachability from a CA or certificate), *Compare environments* (overlay or side by side), search by hostname, fingerprint or subject.
- **Drift view:** per parity group, added, removed and changed anchors, marked expected or unexpected.
- **Pre-flight matrix:** heatmap of client profiles by endpoints with verdicts, plus a what-if panel (apply a change, see before and after).
- **Timeline:** snapshot slider for time-travel and the list of changes between two snapshots.
- **Findings:** filterable table, suppress with expiry date, export.
- **Reports:** self-contained HTML export and CBOM download.
- Accessibility: colour-blind-safe palette, keyboard navigation, no colour-only meaning.

**Prometheus metrics** (keep label cardinality low; per-certificate series behind a flag):

- `trustmap_score{env,category}`
- `trustmap_findings{env,severity,rule}`
- `trustmap_certificate_not_after_seconds{env,kind}` (per-asset variant optional)
- `trustmap_pqc_assets{env,aspect,class}` where aspect is key\_exchange or authentication
- `trustmap_drift_items{env_a,env_b,kind}`
- `trustmap_preflight_verdict{profile,env,verdict}`
- `trustmap_scan_duration_seconds{collector}` and `trustmap_scan_errors_total{collector}`

**Grafana dashboard** (`deploy/grafana/trustmap.json`, provisioned as code): score per environment (stat), certificates expiring soon (table), findings by severity (bars), PQC classes (pie), drift items over time, pre-flight failures, scanner health.

**CLI commands:** `trustmap scan` (run all configured collectors), `probe`, `files`, `k8s`, `import`, `analyze`, `diff`, `verify --live`, `plan-rotation`, `serve`, `export` (json, sarif, cbom, html), `demo` (synthetic estate with deliberate flaws), `version`. Exit codes: 0 pass, 1 policy failure, 2 error, 3 inconclusive.

## 10. Repository layout

```text
trustmap/
  AGENTS.md
  .agents/skills/<skill>/SKILL.md
  .codex/agents/*.toml            # subagents
  .codex/config.toml
  cmd/trustmap/                   # cobra CLI
  internal/
    model/                        # nodes, edges, snapshots, findings
    store/                        # SQLite persistence
    collect/{probe,files,k8s,importers}/
    analyze/{chain,names,crypto,pqc,drift,compat,rotation,score}/
    policy/                       # CEL engine, rule loading
    report/{json,md,html,sarif,cbom}/
    server/                       # REST, SSE, embedded UI
    metrics/
  rules/                          # default rule packs (YAML + CEL)
  web/                            # Vite + TypeScript + Cytoscape.js
  testdata/{gen,fixtures,golden}/ # PKI fixture generator, golden outputs
  deploy/{helm,grafana,docker-compose}/
  docs/{PLAN.md,architecture.md,threat-model.md,rules.md,adr/}
  .github/workflows/
  Makefile  LICENSE  SECURITY.md  CONTRIBUTING.md  CHANGELOG.md
```

## 11. Roadmap and milestones

Each milestone is delivered as several small Codex tasks. A milestone is done only when its acceptance criteria and tests pass.

| Milestone | Deliverables | Acceptance criteria |
| --- | --- | --- |
| M0 Foundations | Repo scaffold, Makefile, CI (build, test, lint, vuln), AGENTS.md, skills, ADR template, PKI fixture generator (valid chain, expired, wrong SAN, missing intermediate, SHA-1, small RSA, PKCS#12, JKS) | `make test lint` green in CI; fixtures regenerate deterministically; ADR-001 records stack choices |
| M1 Core and files | Model types, SQLite store, snapshots, file and keystore collector (PEM, DER, PKCS#12, JKS/JCEKS), chain and name analyzers, `trustmap files` with JSON output | Golden tests for every fixture; fuzz tests for parsers; private keys never read or logged (test proves it) |
| M2 Probe and posture | TLS prober (versions, groups, ciphers, chain), STARTTLS for SMTP/IMAP, allowlist and rate limiting, crypto and PQC classifier, rule engine with CEL and YAML packs | Probe a local test server matrix (TLS 1.2/1.3, hybrid and classical groups); findings match expected IDs; unknown OIDs reported, not dropped |
| M3 Graph and UI | Graph builder, REST API, web UI (Overview, Graph Explorer, Findings), HTML report | Graph for the fixture estate renders; Why-trusted and Blast-radius return correct paths in tests; UI smoke test passes |
| M4 Kubernetes | Read-only collector for TLS Secrets (public cert only), Ingress and Gateway, webhooks, cert-manager, Istio mode, trust bundles; Helm chart and minimal ClusterRole | kind-based integration test discovers seeded objects; RBAC is get/list/watch only; no Secret private-key fields are ever read |
| M5 Drift, pre-flight, PR gate | Drift engine with parity config, compatibility simulator (static and live), what-if, `diff`, SARIF and Markdown PR comment, GitHub Action wrapper | Static verdict equals live verdict across the fixture matrix; what-if before and after is correct; Action comments on a sample PR |
| M6 Observability and history | Metrics, Grafana dashboard, snapshots timeline, CBOM export and import, scoring with breakdown | Dashboard imports cleanly and shows data from `demo`; CBOM validates against the CycloneDX schema; score is reproducible and explained |
| M7 Hardening and launch | Threat model, security review, signed releases, SBOM, provenance, docs site, demo environment, README with GIF | Release verifies with cosign; govulncheck clean; docs cover install in under 10 minutes; external reviewer can reproduce the demo |

**Example slicing for M1 (each line is one Codex task):**

1. Model types and ID functions with unit tests.
2. SQLite store with snapshot create, read and diff.
3. PEM and DER certificate parsing with fuzz test.
4. PKCS#12 and JKS reading (certificates only) with fixtures.
5. Chain builder with AKI/SKI path building and golden tests.
6. Name verification and findings for TM-CH and TM-NM rules.
7. `trustmap files` command and JSON output.

## 12. Agents, skills and AGENTS.md (for Codex)

**What each mechanism is:**

- `AGENTS.md` (repo root, or nested in subfolders): durable project instructions Codex reads before work. A global one lives in `~/.codex/AGENTS.md`.
- Skills: folders under `.agents/skills/<name>/` holding a `SKILL.md` (YAML frontmatter with name and description, then steps) plus optional `scripts/`, `references/`, `assets/`. Codex loads only the metadata first and the full skill when it is chosen. Invoke explicitly with `$skill-name`.
- Subagents: TOML files in `.codex/agents/` for specialised roles. Project runtime settings live in `.codex/config.toml`.
- Verify the exact current schemas in the Codex documentation before committing these files; formats evolve.

### 12.1 AGENTS.md (copy to repo root)

```markdown
# AGENTS.md - TrustMap

## Mission
TrustMap is a read-only trust-graph tool written in Go. Read docs/PLAN.md before large tasks.

## Commands
- Build: make build        Test: make test (go test ./... -race)
- Lint: make lint          Vulnerabilities: make vuln (govulncheck)
- UI: cd web && npm ci && npm run build && npm test
- Golden files: make golden (never edit golden files by hand)

## Conventions
- Go 1.26+, standard library first, minimal dependencies. Each new dependency needs an ADR in docs/adr/.
- Collectors implement internal/collect.Collector. Analyzers are pure functions over a Snapshot.
- Output must be deterministic (sorted keys, normalised timestamps).
- Wrap errors with %w, no panics in library code, context.Context on all I/O.
- Rules live in rules/*.yaml with CEL. Never hard-code standards dates in Go.
- Write tests first for parsers and analyzers. Add fuzz tests for any parser of untrusted input.

## Security rules (non-negotiable)
- Never read, log or store private keys or keystore passwords. Skip PEM PRIVATE KEY blocks and report existence only.
- Network probes only against explicit allowlisted targets, rate-limited, no authentication attempts, no exploit payloads.
- No secrets in tests. Generate fixtures with testdata/gen.
- Server mode binds to localhost by default. Never probe user-supplied targets outside the allowlist.

## Workflow
1. Give a short plan (files to touch, tests) before editing. If a task touches more than 5 files, stop and ask.
2. Make the smallest change that meets the acceptance criteria.
3. Run make test lint before finishing and report the results.
4. Update docs and CHANGELOG for user-visible changes.

## Definition of done
Tests pass with -race, lint clean, no new vulnerabilities, docs updated, no unrelated changes.

## Boundaries
Do not change .github/workflows, release config or go.mod dependencies unless asked.
```

### 12.2 Subagent roster

Plus limits are modest, so use one or two agents at a time. The `security-reviewer` should run before every merge.

| Subagent | Role | Mode |
| --- | --- | --- |
| architect | Writes ADRs, reviews design against Sections 5-8, proposes task slices | Read-only |
| go-implementer | Implements collectors, analyzers and CLI from a task slice | Read-write |
| test-engineer | Fixtures, golden tests, fuzz tests, kind integration tests | Read-write (tests only) |
| security-reviewer | Reviews diffs against Section 15 and AGENTS.md security rules; threat-model upkeep | Read-only |
| ui-engineer | Web UI, Cytoscape views, accessibility | Read-write (web/ only) |
| docs-writer | README, rules docs, tutorials, CHANGELOG | Read-write (docs only) |
| release-engineer | CI, goreleaser, cosign, SBOM, provenance | Read-write (on request) |

Sketch (confirm field names against current docs; name and description are the documented essentials):

```toml
# .codex/agents/security-reviewer.toml
name = 'security-reviewer'
description = 'Read-only reviewer for scanner safety, secret handling, SSRF, parser hardening and supply-chain issues. Use before merging.'
instructions = '''
Review the diff against AGENTS.md security rules and docs/threat-model.md.
Report findings by severity with file and line, and a concrete fix.
Do not edit files.
'''
```

### 12.3 Skills roster

| Skill | Use it to | Notes |
| --- | --- | --- |
| add-collector | Add a new collector end to end | Interface, tests, fixtures, docs |
| add-rule | Add a finding rule | YAML plus CEL, test case, rules.md entry |
| gen-pki-fixtures | Generate or extend test PKI | openssl and keytool scripts; PQ certs only if OpenSSL 3.5 or newer is present |
| security-review | Run the scanner-safety checklist | Used by the security-reviewer subagent |
| update-golden | Regenerate golden files safely | Review the diff, never hand-edit |
| write-adr | Record a decision | Context, options, decision, consequences |
| release-trustmap | Cut a signed release | goreleaser, cosign, SBOM, provenance, checksums |

**Example `.agents/skills/add-rule/SKILL.md`:**

```markdown
---
name: add-rule
description: Add or change a TrustMap finding rule (YAML plus CEL) with tests and docs. Use when asked to add a check, finding or policy.
---
# Add a rule
1. Pick an ID in the right family (TM-CH, TM-NM, TM-LT, TM-CR, TM-PQ, TM-DR, TM-K8, TM-HY) and confirm it is unused in rules/.
2. Add the rule to the right pack in rules/*.yaml: id, severity, title, description, remediation, standards, and a CEL expression over the documented asset fields.
3. Add a fixture or reuse one from testdata/fixtures that triggers the rule, and one that must not trigger it.
4. Add a table-driven test asserting the finding ID, severity and evidence for both cases.
5. Document the rule in docs/rules.md (what it means, why it matters, how to fix).
6. Run make test lint. Report the commands and results.
Rules: thresholds and dates come from the rule pack or profile, never from Go code.
```

**Example `.agents/skills/security-review/SKILL.md`:**

```markdown
---
name: security-review
description: Review a TrustMap change for scanner safety, secret handling, parser hardening and supply-chain risk. Use before merging any change touching collectors, parsers, server or CI.
---
# Security review checklist
- Private keys and passwords: not read, logged, stored, or included in errors, fixtures or telemetry.
- Probes: allowlisted targets only, rate limits and timeouts set, no authentication attempts, no payloads beyond a normal handshake.
- Parsers of untrusted input (PEM, DER, PKCS#12, JKS, JSON, YAML): size limits, fuzz test present, no panics.
- Server mode: localhost default, no SSRF path, output encoding and CSP in the UI, no secrets in API responses.
- Dependencies: new ones justified by an ADR, licenses compatible with Apache-2.0, no copied AGPL code.
- CI and release: actions pinned by commit SHA, minimal permissions, signing steps intact.
Report findings as severity, file:line, impact and fix.
```

### 12.4 When to use ChatGPT chat versus Codex

- **ChatGPT chat (Thinking or deep research):** design questions, verifying current library APIs and licenses, reviewing this plan, drafting docs and blog posts.
- **Codex web or cloud tasks:** independent, well-specified tasks that can run in parallel (tests, docs, a single collector).
- **Codex CLI or IDE locally:** iterative work with fast local test loops. Prefer this for most coding.
- Keep a git worktree per task, review every diff, and merge only with green CI.

## 13. Prompts to give ChatGPT / Codex

### 13.1 Master Prompt (paste at the start of the first Codex session)

```text
You are the lead engineer on TrustMap, an open-source (Apache-2.0), read-only trust-graph tool written in Go. Read AGENTS.md and docs/PLAN.md first.

Goal: build TrustMap milestone by milestone as defined in PLAN.md Section 11. We start with M0.

How we work:
- Before coding, reply with a short plan: files to create or change, tests to add, risks, and any question that blocks you. Wait for my approval.
- Keep changes small and reviewable (one task slice per change). Write tests first for parsers and analyzers.
- Follow the security rules in AGENTS.md. If a request conflicts with them, stop and tell me.
- Verify anything version- or API-specific (Go APIs, library licenses, OIDs, schemas) against official documentation before using it, and record what you verified in the ADR or PR description.
- Do not add dependencies without an ADR. Prefer the standard library.
- At the end of each task: run make test lint, summarise the changes, list follow-ups, and suggest the next task slice.

First task (M0, slice 1): scaffold the repository exactly as in PLAN.md Section 10 (empty packages with doc comments), Makefile targets (build, test, lint, vuln, golden), GitHub Actions CI (build, test with -race, golangci-lint, govulncheck; actions pinned by commit SHA; minimal permissions), LICENSE (Apache-2.0), SECURITY.md, CONTRIBUTING.md, CHANGELOG.md, and docs/adr/0001-stack.md recording the stack decisions from PLAN.md Section 5 with the alternatives you considered. Do not implement features yet.
```

### 13.2 Task template (use for every later task)

```text
Task: <short title>        Milestone: <Mx>, slice <n>
Goal: <what and why, one paragraph>
Context: <files, ADRs and PLAN sections to read first>
Constraints: <allowed dependencies, files off limits, size or performance limits>
Acceptance criteria: <observable checks>
Tests: <unit, golden, fuzz and integration tests to add>
Output: plan first; then code; then the commands you ran and results; then follow-ups.
```

### 13.3 Verification prompts for ChatGPT chat (Thinking or deep research)

Run these early, and record the answers in ADRs. Ask for official sources and dates.

1. Compare keystore-go (JKS/JCEKS) and go-pkcs12: license, maintenance, security history, API fit. Recommend one for read-only certificate extraction.
2. Confirm the OIDs for ML-KEM, ML-DSA and SLH-DSA parameter sets from the NIST CSOR registry, and how to represent them in an OID table.
3. Can utls craft a ClientHello offering a single supported group with an empty key\_share to detect support through a HelloRetryRequest? Any server-compatibility pitfalls?
4. What is the current status of a public ML-DSA API in Go (proposal for Go 1.27) and of x509 support for ML-DSA certificates?
5. Which Go library should read and write CycloneDX 1.6 and 1.7 CBOM JSON, and does it model cryptoProperties fully?
6. Confirm the current Codex subagent TOML schema and skill frontmatter fields; correct Section 12 if they differ.
7. List the JSON output schemas of PQC Compass and KEMtrail so TrustMap can import them (respect licenses; do not copy code).
8. Confirm Istio PeerAuthentication and DestinationRule fields that determine effective mTLS mode, including mesh-wide defaults and namespace overrides.

### 13.4 Routine for each work session

1. Start Codex on a fresh worktree or branch for one task slice.
2. Paste the task template. Approve the plan before it edits files.
3. Let it run tests; run `make test lint` yourself as well.
4. Ask the `security-reviewer` subagent (or `$security-review`) to review the diff.
5. Commit with a clear message, open a PR, wait for green CI, then merge.

Tips for staying within Plus limits: keep context short by relying on AGENTS.md and skills instead of re-explaining; give exact file paths; avoid pasting whole files; prefer local runs for test loops; stop and restart a long session rather than letting it drift; check `/status` before starting a big task.

## 14. Testing, CI and supply chain

**Test pyramid:**

- Unit and table-driven tests for every analyzer and rule.
- Golden-file tests for JSON, SARIF, Markdown and CBOM output (deterministic).
- Fuzz tests (Go native fuzzing) for PEM, DER, PKCS#12, JKS, YAML and JSON parsers.
- Property tests for the chain builder over randomly generated PKI graphs.
- Differential tests: the static compatibility prediction must equal a live `crypto/tls` handshake (and `openssl s_client` where available) across the fixture matrix; any disagreement is a bug.
- Integration tests with a local TLS server matrix (TLS 1.2 and 1.3, classical and hybrid groups, bad chains) and a kind cluster with cert-manager, a webhook and a mesh policy.
- UI smoke tests (Playwright) for the main views; accessibility checks.
- Performance targets to validate and then keep: analyse 10,000 certificates in under 30 seconds on a laptop; snapshot size and memory reported in CI.

**CI (GitHub Actions):** build, `go test -race`, golangci-lint and staticcheck, gosec, govulncheck, UI build and test, dependency review, CodeQL. Pin every action by commit SHA, use minimal `permissions:`, enable Dependabot or Renovate for Go modules, npm and actions.

**Release and supply chain (dogfood your own expertise):** goreleaser with `-trimpath`, checksums, keyless cosign signatures, Syft SBOM, build provenance attestations, container image on GHCR signed and pinned by digest, and a README section showing users how to verify a release. Publish SECURITY.md with a disclosure process.

## 15. Security, safety and legal

| Risk | Mitigation |
| --- | --- |
| Misuse as a reconnaissance tool | Allowlist-only probing, rate limits, no sweeps, no authentication attempts, clear authorised-use notice in the CLI and README |
| Leakage of sensitive topology | Local storage by default, redaction flag, restrictive file permissions, optional encryption at rest later |
| Malicious or malformed input files | Size limits, fuzzing, no panics, resource caps |
| Server abuse (SSRF, unauthenticated access) | Localhost bind by default, token auth, no probing of arbitrary user-supplied targets |
| Wrong assurance from the simulator | Live verification mode, confidence levels, differential tests, honest UNKNOWN verdicts |
| Private key exposure | Never read or store key material; PEM private-key blocks skipped; keystore private-key entries never decrypted |
| Supply-chain compromise of TrustMap itself | Pinned actions, signed releases, SBOM, provenance, minimal dependencies |
| Over-broad Kubernetes access | Read-only ClusterRole; see the Secrets note below |

**Kubernetes Secrets note (overrides the M4 wording):** granting list or get on Secrets lets the process receive every data key, including `tls.key`. Therefore the default Kubernetes mode must NOT read Secrets. Use endpoint probing, cert-manager Certificate resources (status and spec), Ingress and Gateway objects, webhook configurations (caBundle is public) and trust-bundle ConfigMaps instead. Add an opt-in `--collect-secrets` mode with a namespace allowlist that keeps only `tls.crt` and `ca.crt`, discards all other keys immediately in memory, never persists or logs them, and is documented with the RBAC implications.

**Legal and licensing:** scan only systems you own or are authorised to assess. Allowed dependency licenses: MIT, BSD, Apache-2.0, MPL-2.0 (review others). Do not copy code from AGPL or GPL projects such as PQC Compass; interoperate through documented output formats instead. Before launch, check that the name TrustMap does not clash with existing projects, packages, domains or trademarks.

## 16. Launch and adoption plan

- **README:** problem in two lines, animated demo, quick start in three commands (`trustmap demo`, `trustmap serve`), screenshots (graph, drift, pre-flight), comparison table with honest alternatives, verification instructions for signed releases.
- **Demo:** `trustmap demo` generates a synthetic estate with deliberate flaws (missing intermediate, UAT versus prod drift, legacy client failing after a CA change, classical-only key exchange) and a public static demo site built from it.
- **Packaging:** container image, Homebrew tap, Helm chart on Artifact Hub, GitHub Action (PR trust diff), Grafana dashboard published on grafana.com.
- **Community:** `rules/community/` for contributed rule packs; good-first-issue labels (new rule, new importer, new client profile); CONTRIBUTING, CODE\_OF\_CONDUCT, public roadmap.
- **Content:** a launch post telling the story of one realistic outage TrustMap would have prevented; a data-driven post on the synthetic estate; Show HN and posts in r/devops, r/kubernetes and security communities; a short talk or meetup demo.
- **Success signals:** strangers opening issues and pull requests, demo runs, contributed rules, mentions, then stars.
- **30/60/90 days:** 30 = M0-M3 usable CLI plus UI; 60 = M4-M5 (Kubernetes, drift, pre-flight, PR gate) and first outside users; 90 = M6-M7, signed v1.0 release and launch.

## 17. Risks and open questions

| Risk | Mitigation |
| --- | --- |
| Scope creep | Hold to the MVP list in Section 4; log new ideas in an ideas file |
| Simulator disagrees with real clients | Live verification, differential tests, conservative UNKNOWN verdicts |
| PQC guidance keeps changing | Rules and dates in data files, profile-based policy, versioned rule packs |
| Java and Windows client variety | Client profiles as data; start with a small tested set; community-contributed profiles |
| Library licensing or maintenance problems | ADR per dependency; fallbacks listed |
| Solo-maintainer burnout and Plus usage limits | Small slices, milestone boundaries, publish early |
| Name collision | Check before launch; keep the name configurable in docs |

**Open questions to settle in ADRs:** SQLite tables versus an embedded graph engine; CEL versus Rego; utls versus a custom ClientHello; exact import formats for other scanners; how to model Java truststore usage detection (JVM flags and config) in a later version; whether to add an agent mode for hosts without network reachability.

## 18. References

1. NIST, report on transition to post-quantum standards (IR 8547): https://www.nist.gov/news-events/news/2026/10/nist-report-provides-guidelines-transition-post-quantum-cryptography
2. Cloud Security Alliance research note on NIST IR 8547 final: https://labs.cloudsecurityalliance.org/wp-content/uploads/2026/10/CSA\_research\_note\_nist\_ir8547\_pqc\_transition\_20261030-csa-styled.pdf
3. Summaries: https://www.encryptionconsulting.com/nist-ir-8547-final-pqc-transition/ and https://postquantum.com/security-pqc/nist-ir-8547-final/
4. CA/Browser Forum ballot SC-081v3: https://www.cabforum.org/2025/04/11/ballot-sc081v3-introduce-schedule-of-reducing-validity-and-data-reuse-periods/
5. DigiCert validity schedule FAQ: https://www.digicert.com/faq/tls-ssl-certificate-validity
6. CycloneDX specification: https://github.com/CycloneDX/specification and OWASP 1.6 announcement: https://owasp.org/blog/2024/04/09/CycloneDX-v1.6-Released
7. IBM CBOM and CBOMkit: https://github.com/IBM/CBOM
8. Go post-quantum support tracker: https://pqc.tencent.com/en/products/go/
9. Go 1.26 release notes: https://go.dev/doc/go1.26 and Cloudflare PQ docs note on ML-DSA in Go: https://github.com/cloudflare/cloudflare-docs/pull/30142
10. Codex customization (AGENTS.md, skills, subagents): https://learn.chatgpt.com/docs/customization/overview
11. Codex pricing and shared limits: https://developers.openai.com/codex/pricing and https://www.techrepublic.com/article/chatgpt-codex-shared-usage-limits/
12. Related tools: trustwatch https://pkg.go.dev/github.com/ppiankov/trustwatch, x509-certificate-exporter https://github.com/enix/x509-certificate-exporter, CertAlert https://github.com/Ragdata/certalert, PQC Compass https://pypi.org/project/pqc-compass/, KEMtrail https://github.com/Nextron-Labs/KEMtrail, check-truststore https://pypi.org/project/check-truststore/, agentshield https://pkg.go.dev/github.com/agentshield-dev/agentshield
