# Threat model

M0 accepts CLI arguments and generates only synthetic test evidence. Invalid
commands return 2 without echoing input. There is no server, parser for
customer data or outbound discovery in the executable.

| Future boundary | Required control and verification |
| --- | --- |
| File to collector | Reject ambiguous stores and key payloads before consumption. Test sentinel readers, input caps, truncation and fuzzing. Never ask for passwords. |
| Target to network | Default deny. Bind authorization to the resolved address, port and name, recheck every dial and bound concurrency, time and attempts. No authentication, redirects or sweeps. |
| Cluster to inventory | Default RBAC excludes Secrets. Any proposal to change this requires resolving the private-key boundary first. |
| Snapshot to report | Treat topology as sensitive. Use restricted permissions, allowlisted fields, redaction, escaped output and no raw input in errors. |
| Browser to API | Localhost default, authenticated requests, restricted origins and CSP. No arbitrary target submission. |
| Finding to operator | Preserve UNKNOWN, evidence and confidence. Compare predictions against controlled test servers. |
| Contributor to CI | Pin actions, minimize token scopes and isolate untrusted PR builds from credentials and publishing. Verify release provenance before distribution. |

Residual risks include incorrect policy assumptions, test roots installed by
mistake and compromised development tools. Review this file at each milestone.
