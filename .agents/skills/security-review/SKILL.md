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
