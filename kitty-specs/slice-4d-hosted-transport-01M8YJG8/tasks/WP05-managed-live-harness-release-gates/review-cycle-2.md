---
affected_files: []
cycle_number: 2
mission_slug: slice-4d-hosted-transport-01M8YJG8
reproduction_command:
reviewed_at: '2026-12-04T08:12:28Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP05
---

## Blocking findings

**B2 — Plausible secrets leak in the restore test.** The bearer-echo refusal now runs under private capture. The initial `s.pair` still runs before capture starts, and fresh pairing and provider selection run after it ends. `s.pair` calls `Exchange` with the fixture pairing code. A regression that logs the code or returned bearer during exchange could write it to test stderr while the row passes. The final old-bearer check also appends to `t3Log` after its last clean scan. [Initial pairing, line 778](/home/kgale/src/agent-bus/.worktrees/slice-4d-hosted-transport-01M8YJG8-lane-e/cmd/agent-bus/hosted_create_test.go:778) · [Exchange, line 445](/home/kgale/src/agent-bus/.worktrees/slice-4d-hosted-transport-01M8YJG8-lane-e/cmd/agent-bus/hosted_create_test.go:445) · [Final calls, lines 875–880](/home/kgale/src/agent-bus/.worktrees/slice-4d-hosted-transport-01M8YJG8-lane-e/cmd/agent-bus/hosted_create_test.go:875)

Capture the process logger before the first pairing and through the final provider selection. Keep deliberate plants in separate buffers, then scan the complete clean capture against both fixtures’ canaries. A log plant confined to the fresh exchange should fail the row with a fixed diagnostic and leave test stderr clean.

## Notes

- **B1 is fixed.** `cliOutcome` scans both streams before JSON decoding. Its failure text uses only the case name and expected code. The two canary captures cover a bearer in `code` and a bearer in `detail` alongside a valid `code`. Both require a clean failure. [Outcome check](/home/kgale/src/agent-bus/.worktrees/slice-4d-hosted-transport-01M8YJG8-lane-e/cmd/agent-bus/hosted_create_test.go:377) · [Canary row](/home/kgale/src/agent-bus/.worktrees/slice-4d-hosted-transport-01M8YJG8-lane-e/cmd/agent-bus/hosted_create_test.go:167)
- **B2’s request-log check is sufficient.** `RequestLog()` renders only integer counters. Requiring the next authenticated `Config` count in the rendered output independently detects a disconnected or stale reader. Four-form string plants add no coverage to that representation. [Reader](/home/kgale/src/agent-bus/.worktrees/slice-4d-hosted-transport-01M8YJG8-lane-e/internal/hostedtransport/t3double/double.go:104) · [Assertion](/home/kgale/src/agent-bus/.worktrees/slice-4d-hosted-transport-01M8YJG8-lane-e/cmd/agent-bus/hosted_create_test.go:848)
- **N1 is fixed.** A failed producer skips conversion and fails the assertion. A failed converter also fails it. One **plausible** direct-run difference remains. The converter now inherits the test process’s environment and working directory, so user Go configuration can influence it. The managed runner supplies offline Go settings. [Converter](/home/kgale/src/agent-bus/.worktrees/slice-4d-hosted-transport-01M8YJG8-lane-e/cmd/agent-bus/hosted_create_test.go:904)
- **N2 is fixed.** Both worker paths register kill-and-wait cleanup immediately after `Start`. A bad marker or failed first concurrent assertion still leaves every started child with a reap path. The marker read has a 30-second deadline. [Spawn cleanup](/home/kgale/src/agent-bus/.worktrees/slice-4d-hosted-transport-01M8YJG8-lane-e/cmd/agent-bus/hosted_create_test.go:393) · [Checkpoint cleanup and deadline](/home/kgale/src/agent-bus/.worktrees/slice-4d-hosted-transport-01M8YJG8-lane-e/cmd/agent-bus/hosted_create_test.go:573)
- **N3 is sufficient for the loopback contract.** The row requires a successful descriptor probe and zero connections to the configured proxy listener. It can catch a custom proxy reader. Go’s standard environment proxy bypasses loopback, and `directClient` leaves `Transport.Proxy` nil. [Proxy row](/home/kgale/src/agent-bus/.worktrees/slice-4d-hosted-transport-01M8YJG8-lane-e/cmd/agent-bus/hosted_create_test.go:149) · [Direct transport](/home/kgale/src/agent-bus/.worktrees/slice-4d-hosted-transport-01M8YJG8-lane-e/internal/hostedtransport/discovery.go:24)

I reviewed `3a4554cf` offline against cycle 1. The 142-pass run, mutants, and pre-fix acceptance results are driver evidence. This review used static inspection.

REJECT
