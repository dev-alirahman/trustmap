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
