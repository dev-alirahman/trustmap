# TrustMap status · 17 December 2026

**M0 accepted · M1 is next.** [Pull request #1](https://github.com/dev-alirahman/trustmap/pull/1)
merged into main at [eb6956d](https://github.com/dev-alirahman/trustmap/commit/eb6956d6339a5f8e9e7017ef3ae572f0dd14dad9).
The CLI currently implements help and version only.

## Completed slices

- Go scaffold, static CLI, Apache-2.0 license, pinned CI, project procedures,
  agent roles, security guidance and design verification.
- Test-only generator with six chain scenarios, two certificate-only truststores,
  eleven public fixture files and a reproducible checksum manifest.
- [Hosted validation](https://github.com/dev-alirahman/trustmap/actions/runs/50123125740)
  passed the build, race tests, deterministic regeneration, lint, vulnerability
  checks, CodeQL and dependency review. GitHub initially denied the dependency
  comparison. Enabling its read-only dependency graph resolved the failure.
- GitHub commit 4a4afb5 imports the three local preparation commits as one
  change. Its tree and the merged tree both match local checkpoint 7f6f537
  at `37fe6acb79c59cd39bd4701d35d186bbe4ee7f49`.

## Local evidence

Go 1.26.12 tests and vet passed on Windows amd64. On Linux amd64, the build,
CLI smoke checks, race suite, vet, golangci-lint 2.16.0 with gosec and
staticcheck, and govulncheck 1.11.0 passed. No reachable vulnerabilities were
reported. actionlint 1.7.9 accepted the workflow. TOML and YAML metadata parsed.
OpenSSL and keytool verified matching anchors. Two regeneration runs left
identical bytes. Independent review found a low-risk fixture allowlist gap.
The fix rejects extra files and symlinks. Both negative checks passed.
No production infrastructure was probed.

## Blockers and open questions

- No blocker for the model slice. No human decision is pending.
- Recheck JCEKS and mixed-store handling before adopting a reader. Require
  tests proving that forbidden payloads are never consumed. Report gaps
  explicitly when a format cannot be read safely.
- The reviewed upstream formats and libraries are design inputs. Their
  interoperability with TrustMap requires later fixture tests.

## Next three slices

1. M1/model · Typed graph records and stable IDs with collision and order tests.
2. M1/store · SQLite persistence with immutable snapshot create, read and diff.
3. M1/files · Bounded PEM and DER handling, secret-canary tests and fuzzing.

## Decisions log

- [0001](adr/0001-stack.md) · Standard-library CLI, pinned toolchain and checks.
- [0002](adr/0002-certificate-evidence.md) · Certificate-only readers, algorithm IDs, Go support and TLS limits.
- [0003](adr/0003-external-formats.md) · CBOM, scanner adapters and Istio evidence.
- [0004](adr/0004-codex.md) · Updated Codex schema and autonomous workflow.
- [0005](adr/0005-fixtures.md) · Reproducible public samples, JKS checksum and MAC-free test PFX.

## Resume

Read AGENTS.md, docs/PLAN.md and docs/STATUS.md in dev-alirahman/trustmap. Start M1 with the graph model and stable ID tests. Follow the autonomous build rules through M1, run the required checks, and update docs/STATUS.md.
