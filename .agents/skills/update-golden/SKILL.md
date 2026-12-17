---
name: update-golden
description: Refresh expected results following a reviewed behavior change.
---
# Update golden

1. Start from a clean golden directory. Reproduce the intended change and explain the expected difference.
2. Run make golden with the pinned toolchain. Review git diff -- testdata/golden and reject unexplained churn or sensitive data.
3. Run make test without updating. Never hand-edit golden files.
