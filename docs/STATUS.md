# TrustMap status · 17 December 2026

**M0 · Local checks passed. Hosted CI pending.** This checkpoint has no
confirmed public remote or GitHub Actions run. Do not mark M0 accepted
until the hosted validation job is green. Check the remote before creating
anything. Intended destination is dev-alirahman/trustmap on GitHub.

## Completed slices

- 9b44db2 · Go scaffold, help/version CLI, Apache-2.0 license, CI,
  project procedures, agent roles, security docs and design verification.
- 8d3e4be · Test-only PKI generator, 11 public fixture files, checksum
  manifest, six chain scenarios and cross-format verification. No private
  keys or keystore passwords are persisted.
- Checkpoint · Local validation, independent security review and handoff.

## Local evidence

Go 1.26.12 on Linux amd64. The build, CLI smoke checks, race suite, vet,
golangci-lint 2.16.0 (including gosec and staticcheck) and govulncheck
1.11.0 passed. No reachable vulnerabilities were reported. actionlint
1.7.9 accepted the workflow. TOML and YAML metadata parsed successfully.
OpenSSL and keytool verified matching anchors. Two regeneration runs left
identical bytes. Independent review found a low-risk fixture allowlist gap.
The fix rejects extra files and symlinks. Both negative checks passed.
Only help and version are implemented. No real infrastructure was queried.

## Blockers and open questions

- Publish the branch to the intended public repository and observe Actions.
  The GitHub connector has no repository creation operation. The local CLI
  has no GitHub login. No credentials belong in chat or the repository.
- No human design decision is pending. Recheck JCEKS and mixed-store handling
  before adopting a reader. No untested format should be labeled supported.
- The reviewed upstream formats and libraries are design inputs. Their
  interoperability with TrustMap requires later fixture tests.

## Next three slices after hosted validation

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

Read AGENTS.md, docs/PLAN.md and docs/STATUS.md. Publish TrustMap M0 to dev-alirahman/trustmap if needed, verify GitHub Actions and fix failures. Once green, start M1 with the model and stable ID tests. Follow the autonomous build rules and update docs/STATUS.md.
