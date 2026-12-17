# AGENTS.md - TrustMap

## Mission
TrustMap is a read-only trust-graph tool written in Go. Read docs/PLAN.md before large tasks.

Read docs/STATUS.md and docs/PLAN.md first. Stop at the current milestone boundary. Update STATUS.md with checks, risks and the next three slices. Run the security reviewer before merging. Never collect Kubernetes Secrets by default.

## Commands
- Build: make build        Test: make test (go test ./... -race)
- Lint: make lint          Vulnerabilities: make vuln (govulncheck)
- UI (from M3): cd web && npm ci && npm run build && npm test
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
1. Give a short plan (files to touch, tests) before editing. For changes above five files, split work into reviewable slices. Follow autonomous mode at the top of docs/PLAN.md.
2. Make the smallest change that meets the acceptance criteria.
3. Run make test lint before finishing and report the results.
4. Update docs and CHANGELOG for user-visible changes.

## Definition of done
Tests pass with -race, lint clean, no new vulnerabilities, docs updated, no unrelated changes.

## Boundaries
Do not change .github/workflows, release config or go.mod dependencies unless asked.
