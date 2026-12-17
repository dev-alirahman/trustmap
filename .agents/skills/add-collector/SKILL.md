---
name: add-collector
description: Implement a read-only collector when a new trust data source is requested.
---
# Add collector

1. Review the source boundary and document permissions and limits in the threat model.
2. Write positive, rejected-input, cancellation and secret-canary tests first. Add fuzz seeds for untrusted inputs.
3. Implement collect.Collector with context deadlines, explicit authorization and stable output ordering. No authentication attempts or private-key payloads.
4. Document coverage gaps, run make check and request security review.
