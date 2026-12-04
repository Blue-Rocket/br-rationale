# H-001 — A machine stops 10 minutes after its last ping

**Date:** 2026-11-29 · **Status:** active · **Areas:** hosting

**Decision.** A hosted machine stops 10 minutes after its last wake ping, which a
sender sends before a request that must reach it (public
D-002, a sender wakes a machine first). An idle machine then costs nothing.

**Revisit when** users wait on a start more than once a day.
