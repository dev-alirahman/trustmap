---
name: release-trustmap
description: Prepare an authorized release with verifiable provenance.
---
# Release trustmap

1. Confirm release scope, version, clean tree, green CI and independent security review. Stop if release configuration is absent.
2. Build with the pinned GoReleaser configuration and trimpath. Generate checksums and a Syft SBOM.
3. Check keyless cosign signatures against the expected workflow identity and issuer. Verify provenance and digests on fresh artifacts.
4. Publish only with explicit authorization. Document verification instructions and rollback steps.
