# Contributing

Read AGENTS.md, docs/STATUS.md and the relevant section of docs/PLAN.md.
Use a branch such as m1/model. Write failing tests first, add an ADR for
each dependency and keep fixtures synthetic. Never include organizational data.

Use the Go version in .go-version. Run make tools once and make check for
each change. Run make fixtures, make golden and make verify-fixtures for
PKI changes. Review the generated diff before committing. Include the scope,
test evidence, security review and any remaining uncertainty in each PR.
Merge only after CI passes. UI checks begin when web/package.json exists.

By contributing you agree to license your work under Apache-2.0.
