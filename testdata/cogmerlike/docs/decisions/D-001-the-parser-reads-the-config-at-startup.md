# D-001 — The parser reads the config at startup

**Date:** 2026-09-20 · **Status:** active · **Areas:** config

**Decision.** The parser reads the config once, at startup, as §1.1 (reading)
requires. A request then never waits on the disk.

**Support.**
- The host reads stdout, B01 (the host reads stdout).

**Rejected.**
- *Reading the config at each request.* Every request would wait on the disk.

**Revisit when** a user needs a change to take effect without a restart.
