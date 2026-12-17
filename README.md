# TrustMap

Which clients will lose trust when a CA changes? TrustMap is a self-hosted
project for mapping certificate paths, comparing environments and explaining
why an expected connection may fail.

**Current stage · M0 foundations.** The CLI prints help and version information.
The test suite builds a synthetic PKI and checks its failure cases. Collection,
analysis, network probing and the web interface are future milestones.

## Try the foundation

Use Go 1.26.12, Make, Bash and a C compiler for the race detector.
The cross-format checks also use OpenSSL 3 and a JDK with keytool.

```sh
make build
./bin/trustmap version
make test
```

Install the pinned development checks with `make tools`, then run `make check`.
Tool installation and vulnerability checks require internet access. See
[Contributing](CONTRIBUTING.md) for reproducibility checks.

Use only on systems you own or are authorized to assess. Never install these
synthetic certificates as trusted roots or submit real credentials.

[Status](docs/STATUS.md) · [Architecture](docs/architecture.md) ·
[Roadmap](docs/PLAN.md#11-roadmap-and-milestones) · [Security](SECURITY.md) ·
[Apache 2.0](LICENSE)
