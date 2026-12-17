# Evidence and trust boundaries

M0 builds the CLI and test infrastructure. All internal packages are design
boundaries until a later milestone implements them. No network or database
operation occurs in the CLI.

A collector will emit public observations with provenance and UTC timestamps.
Normalization will assign stable identifiers and canonical ordering. SQLite
will persist immutable snapshots. Pure analyzers will consume a snapshot and
return evidence. Versioned policies will convert evidence to findings and
remediation. Local reports and the embedded UI will use the same results.

Keep presented chains separate from trusted anchors. A certificate can be
present without being trusted. An unknown algorithm or missing evidence
must never be reported as a verified path. Preserve observed, declared and
inferred relationships separately. See [decisions](adr/0001-stack.md).
