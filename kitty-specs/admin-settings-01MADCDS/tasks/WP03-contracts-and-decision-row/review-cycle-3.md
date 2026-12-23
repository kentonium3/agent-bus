---
affected_files: []
cycle_number: 3
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T09:37:39Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

# WP03 narrow check: four small edits

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-22, on 648ba141. Item 5 resolved; items 1 to 4 have one gap each. The lead ruled (bus m-iv6nnhu8i8rjfjgvd3wm9ag6hr): make these four edits, turn every counterexample into a test row that fails before and passes after, and approve on the lead's ruling if those rows and the full suite pass. No further Codex round for this package; **these last edits are therefore not Codex-reviewed**. The post-merge review at xhigh covers them.

1. **Optional timers in setup expectations.** `setupForEffectiveSettings` must also add timers the vector sets and the fixture's `expiry` lacks (`lead_absent_seconds: 4` in `lead-absent`), not only replace existing ones. Row: that vector's effective setup expectation.
2. **Seat start with no eligible seat.** The CLI `seat.start` rule must require the triplet only when `data.seat` is present. Rows: the single-Wait menu without `data.seat` passes; the capacity refusal with `data.seat` and no triplet fails.
3. **fresh_conversation on seat.start.** Use mission B's rule: its presence requires `code: not_member` and `reason: session_retired`, on HTTP and CLI. Row: `state_conflict` with `{"reason": "session_retired", "fresh_conversation": true}` fails.
4. **Restore and long repairs.** Drop the restore-command pattern everywhere it was added. Require only that a repair command is present (in `next_step.command`, or in `data.command` when too long). WP11's vectors pin the exact text. Allow the `data.command` fallback on `controller.start` / `migration_required`. Rows: a correctly quoted command with `--root` passes; no command at all fails; a 357-character migrate repair in `data.command` with a null `next_step.command` passes.
