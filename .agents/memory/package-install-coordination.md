---
name: Package install coordination
description: Prevent manifest races during delegated frontend builds.
---

Do not run dependency additions while a design agent may also be editing the artifact package manifest. Add dependencies before delegating or after the agent completes.

**Why:** Concurrent edits produced duplicate dependency keys and an inconsistent React Router version in the package manifest.

**How to apply:** Sequence package-management commands outside the design agent's active file-editing window.
