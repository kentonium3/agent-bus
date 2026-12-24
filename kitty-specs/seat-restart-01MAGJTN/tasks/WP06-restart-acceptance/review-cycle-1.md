---
affected_files: []
cycle_number: 1
mission_slug: seat-restart-01MAGJTN
reproduction_command:
reviewed_at: '2026-12-23T22:08:07Z'
reviewer_agent: claude:claude-opus-5-5:reviewer-renata
wp_id: WP06
---

# WP06 review round 1: REJECT, docs-only fixes (renata on Claude Opus 5.5, same-vendor, 2026-12-23)

Reviewer: claude:claude-opus-5-5:reviewer-renata. Implementer: claude:claude-fable-5-2:implementer-ivan. This was a same-vendor review, recorded as such. Reviewed diff: 29202065..bee1ce1e. The review record is wp06-review-r1.md in the orchestrator's notes.

The code, caps, driver test, deployment doc and teardown all pass. Round 2 is docs-only: no code change and no new test.

## Fix in round 2

1. **The R2 cause in docs/acceptance/seat-restart-stage-a.md:69-76, and its KL line at :136-137** (F1).
   - The cause is the wake poller's read cadence, which predates this mission: agent-bus#363.
   - `message.read` returns pending, leased and stalled deliveries (internal/messaging/read.go:56-58). The poller sleeps a full heartbeat whenever a read returns anything (internal/wake/poller.go:117-123). Restart keeps the claimed `hold-` deliveries leased, so the poller reads only once per heartbeat (15 s here).
   - The passes came from where the request landed in that cycle, not from the provider's turn ending. R2.3b's poll ran 15.005 s after the previous one.
   - Suggested text: "While the seat holds a leased delivery, its wake poller reads once per heartbeat (15 s here), so a new request is hinted up to one heartbeat late (agent-bus#363). Nothing is lost: a still-pending request is hinted at the next poll."
   - R2 is recorded as accepted with this known limit (lead m-yfeop31224vwv155cafwp2hpk6: known limit, not a blocker for slice 2). Quickstart R2's "notified within 5 s" does not hold reliably for a restarted seat that holds claims.
2. **The run-2 note in the evidence README** (/home/kgale/agent-notes/agent-bus-go-p5/slice2/wp06/README.md). `wait_settled` does not address the cause; say so, or remove the claim.
3. **The six stale "Expected red until WP06." notes** (lead m-yfeop31224vwv155cafwp2hpk6: they are wrong now; clean all six in our WP06, docs only): five in docs/design/slice-4-contracts/vectors/seat-entry.json and one in slice-1 cli-local.json. They belong to mission C's WP06.
   - Remove each note only where its case is green now, and confirm with the gates.
   - Re-pin slice4b pins and freeze rows as needed.
   - Each is an out-of-map edit, so add an add-history note.
   - Rerun the slice-4 vectorgate (98/98 expected) and the slice-1 gate, or at least the slice-1 vectors in cli-local.json.

## Notes (no change)

- F2: deployment.md links "issue 361" in the file's own style. Accepted.
- F3: the red-first evidence for the driver is the gate at 97/98 with the driver missing, and no log was kept. Accepted for a driver over behaviour already red-first in WP02-WP05.

## Issue

The R2 evidence goes on agent-bus#363 as a comment; the orchestrator posts it. No new issue (lead).
