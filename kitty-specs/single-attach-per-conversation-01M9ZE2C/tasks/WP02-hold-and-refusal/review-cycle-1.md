---
affected_files: []
cycle_number: 1
mission_slug: single-attach-per-conversation-01M9ZE2C
reproduction_command:
reviewed_at: '2026-12-16T13:39:39Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP02
---

# WP02 review, round 1 — Codex gpt-6.1-sol (read-only), 2026-12-16

No material runtime defect found. Two plausible test gaps:

- **Plausible — refusal test never supplies `initialize`** ([internal/wake/attach_hold_test.go:34](internal/wake/attach_hold_test.go#L34)). `startPeer` leaves stdin empty. Empty stdout therefore does not demonstrate that a duplicate refuses a pending handshake: moving acquisition below reader startup could let `initialize` escape while this test still passes. **Fix:** queue an initialize request in this owning test before running the duplicate, then retain the exit-2, empty-stdout, exact-stderr and zero-request assertions.

- **Plausible — overlap depends on scheduling** ([internal/wake/attach_hold_test.go:57](internal/wake/attach_hold_test.go#L57)). Sleeping 50 ms does not establish that the successor reached lock contention. If its goroutine starts after the predecessor exits, the test passes without exercising FR-004. Conversely, a scheduler pause exceeding the scaled one-second wait can cause refusal before the test closes the predecessor. **Fix:** synchronize on the successor reaching contention before closing predecessor stdin; avoid using the sleep as evidence of overlap.

The implementation acquires before MCP output or bus traffic, retains the release closure, and defers release through normal and supervisor exit-2 returns. `--launch-id` shares that path; the nonce one-shot remains exempt, and hosted attach is untouched. The lock file is never read, avoiding Windows mandatory byte-range conflicts; crash reacquisition retries rather than assuming immediate Windows release. The new tests are included in all three OS CI jobs.

The enrollment adaptation is legitimate: another live same-profile channel is now prohibited, while the existing lower-layer “other channel” test preserves nonce-isolation coverage. The ten-second wait fits within the stated thirty-second connect timeout; one provider respawn repeats refusal while the original holder remains live.

The size-cap increase records exactly +32 with its reason. No unrelated changes found. Static review only; tests were not run.
