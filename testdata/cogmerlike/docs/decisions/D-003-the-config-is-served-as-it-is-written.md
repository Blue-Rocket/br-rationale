# D-003 — The config is served as it is written

**Date:** 2026-09-21 · **Status:** not built · **Areas:** config, project

**Decision.** Acme serves the config's bytes as the file holds them. A user then sees
what they wrote.

**Rejected.**
- *Serving it as JSON.* A user's comments would be lost.
