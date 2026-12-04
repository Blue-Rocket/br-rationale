# H-002 — The wake host limits pings from each address

**Date:** 2026-11-29 · **Status:** active · **Areas:** hosting

**Decision.** Each network address may send 20 pings at once and then one a second.
Another domain's relay, which forwards its users' wakes (public D-001, relays forward
to other domains), has an allowance of its own.

**Rejected.**
- *A captcha.* It sends every user's browser to its provider.
