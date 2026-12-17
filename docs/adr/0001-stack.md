# 0001 · A local Go application with immutable evidence

Accepted 2026-12-17 for M0. Only the Go standard library ships in this slice.
Proposed components below require a release, license and advisory check before use.

| Concern | Decision and rationale | Alternative considered |
| --- | --- | --- |
| Runtime | Go 1.26.12, static CLI, standard library, slog for future logs. A single artifact supports disconnected deployments. | Python adds interpreter packaging. Move to a patched 1.27 for native ML-DSA before depending on that API. |
| UX | Start with a help and version command. Introduce Cobra and bounded YAML config when commands grow. | A hand-built parser becomes hard to audit as commands multiply. |
| Storage | Plan pure Go modernc SQLite, relational edges and in-memory walks. Store immutable content-addressed snapshots. | A separate graph server adds operational overhead. Measure large traversals in M6. |
| Evidence | Prefer crypto/x509 and crypto/tls, with bounded OID metadata fallback. Track authentication separately from key exchange. | Custom protocol implementations increase risk. ADR 0002 covers container readers and unsupported evidence. |
| Policy | Version YAML rule packs and CEL expressions. Keep policy dates out of binaries. | Rego adds a separate language and runtime for small predicates. |
| Discovery | Plan scoped client-go reads with no Secrets access by default. | Broad controllers can expose unrelated credentials. |
| Delivery | Plan embedded TypeScript, Vite and Cytoscape.js, REST and SSE, no runtime CDN. | Hosted web assets would disclose usage and break offline review. |
| Reports | Plan html/template, SARIF, CBOM and opt-in Prometheus metrics. | Custom schemas reduce interoperability. See ADR 0003. |
| Releases | Plan GoReleaser, Syft, cosign and build attestations for M7. | Unsigned archives cannot prove build origin. |

[Go release history](https://go.dev/doc/devel/release#go1.26.12) and [license](https://go.dev/LICENSE).
CI uses pinned [golangci-lint 2.16.0](https://github.com/golangci/golangci-lint/releases/tag/v2.16.0)
including staticcheck and gosec, and [govulncheck 1.11.0](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck@v1.11.0).
The GPL-licensed linter runs as an independent development executable outside the product.
No linter code is linked or redistributed. Source installs use the Go checksum database.
GitHub workflows pin action commits and isolate CodeQL write access from the build.
Revisit these choices when offline deployment, audit evidence or measured latency requires a change.
