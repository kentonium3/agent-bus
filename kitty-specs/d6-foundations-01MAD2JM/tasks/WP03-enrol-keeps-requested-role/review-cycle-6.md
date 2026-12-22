---
affected_files: []
cycle_number: 6
mission_slug: d6-foundations-01MAD2JM
reproduction_command:
reviewed_at: '2026-12-22T06:46:33Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP03
---

# WP03 option-A review: split (Codex gpt-6.2-astra high REJECT; reviewer-renata on Claude Opus 5.5 APPROVE), 2026-12-22. Implementer Claude Fable 5.2.

Reports: /tmp/claude-1000/s/114089230074/scratchpad/wp03-review6-out.md (Codex A-1, A-2, A-3). Lead's final ruling (m-o0r0prfx47e0d6ihvu2y8nwh4m, 2026-12-22), option 1: one central invariant, one review, then WP03 is approved with whatever remains recorded as known limitations in D107 and the contract. No further rounds. If the guard needs more than a small, contained change, stop and report instead of widening it.

## The invariant
Record the last named role in the remembered request file, even at a conflict, as a field separate from the pending scope. Never send or complete a join in a different role unless the command run names that role.

Enforce it at:
- enrolment: the join send and the acknowledgement (including recovery's replay reached from enroll.go; do not edit enroll_recover.go: do the check in enroll.go before recovery is reached);
- attach: its first join (internal/wake/supervisor.go) and its acknowledgement (internal/wake/confirm.go). The lead grants this WP04-area touch; the orchestrator notes it in the WP04 definition.

A refusal there hands back (Directive 6) the exact command naming the last named role, plus the alternative naming the pending one. No single next_command.

## Tests, each seen failing first
- A-1: pending worker join, agent asks --role lead (conflict), then runs attach's acknowledgement command for the worker intent: no worker join completes; the refusal carries both commands.
- A-2: worker acknowledgement journaled unsent, --role lead (conflict), then a bare enroll advance: no worker acknowledgement replayed.
- A-3: --role lead after a pending worker acknowledgement, then a --digest-only command (and with the request file lost, which the guard cannot see: record as limitation if it cannot be closed in a contained way).

## Known limitations to record afterwards
renata N1-N4 (wp03 renata option-A notes in the orchestrator record) and whatever the single review leaves.
