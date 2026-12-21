---
affected_files: []
cycle_number: 2
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command: spec-kitty agent tasks move-task WP07 --to approved --mission seat-lifecycle-defects-01MAAT2P --agent codex:gpt-6.2-astra:reviewer-renata
reviewed_at: '2026-12-21T05:32:07Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP07
---

Approved by codex:gpt-6.2-astra:reviewer-renata: approval:WP07

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-21. Round 2 verdict: REJECT, on one NEW item only. Implementer: Claude Opus 5.5 sub-agent.

APPROVED by the lead's ruling (bus m-oddyjvcalvtytfae9hevuhq70d, 2026-12-21): the round-2 item came from an incorrect brief criterion (the poll cadence should adopt observation_interval). That criterion contradicts slice-1 surfaces.md:2137, which fixes the wake long poll at wait_seconds 30, and the contract governs. Codex verified both round-1 fixes and said the long poll matches the checked-in contract.

Known limitations: an already-running back-off keeps its original deadline for one wait after a timer change; a prompt whose binding ends before it is sent goes out at the next binding's first check (consistent with D101). Real-server readiness verification follows consolidation.

## Codex round 2
**REJECT** — WP07 round 2 of 2, commit `ca7f64ce`. Both round-one delivery findings are resolved. The remaining issue is a conflict between the requested B2 check and the checked-in wake contract.

**NEW · likely — the poll cadence does not adopt the new observation interval.** With the test’s updated policy, each inbox long poll still requests `wait_seconds=30`, each newly started back-off uses the 5-second heartbeat, and readiness uses the 7-second observation interval. An already-running back-off keeps its original deadline. This matches the checked-in contract but fails the explicit round-two criterion. The lead should resolve which requirement governs before changing the poller. [Poll loop](internal/wake/poller.go:113) · [Wake contract](docs/design/slice-1-contracts/surfaces.md:2128)

**Both delivery fixes pass static review.** The same poller retains its `presented` map across the timer change, so the pending program delivery emits one event. Its context stays live, allowing the project hint’s in-flight `wake_notification` report to finish. `TestExpiryChangeKeepsDeliveryState` exercises both paths by returning the same pending delivery and holding the report across the refresh. The saved red run records two program events and zero completed project-wake reports in their respective subtests. [Regression test](internal/wake/supervisor_test.go:1194) · [Saved red output]

**Timer publication passes static race review.** Each atomic store publishes a separate, immutable `intervals` copy. Exit clears the pointer, and a subsequent nil load returns the poller’s captured initial intervals. I found no other defect in the touched lines. I did not run `go test` in the read-only sandbox. [Publication and cleanup](internal/wake/supervisor.go:674) · [Fallback](internal/wake/timers.go:111)
