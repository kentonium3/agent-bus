---
affected_files: []
cycle_number: 1
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T15:20:16Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP09
---

# WP09 round 1: changes requested

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-22, on 9ee666d3. Implementer: Claude Opus 5.6. Triage by the orchestrator. Passed: acknowledgement standing in both directions, equal values, preserved revisions, generations and timestamps, frozen format 6 rules, the atomic store transaction, and D112's file list.

## Fix

1. **Never delete a file the admin can edit** (`internal/storage/migrate/settings.go:250`, `:265`, data loss). Don't remove a moved copy because an earlier one held the same bytes: that one may have been edited since. Keep the new name with its suffix and report it. Two equal copies are fine. This replaces "reuse the name when the bytes match" in the plan. Test: the earlier copy is edited between the runs, and both contents survive.
2. **Settings file changed during the migration** (`migrate.go:143`, `:150`). In the transaction, just before the commit, check that the active file is owner-only and still holds the derived bytes. Refuse otherwise, with the store unchanged at format 6, so that a rerun works. State in the contract text that an edit in the instant after that check isn't detected.
3. **Damaged source found too late** (`migrate.go:141`). The contract promises `record_corrupt` before the settings file is written. Validate all format 6 records that the step converts, under the lock, before publishing. Test with a damaged policy revision that isn't the current one: the admin's file is not moved.
4. **Resumed install apply** (`internal/install/apply.go:98`, `:427`). A resume from `staged` goes straight to the stop. Check the settings of every root that still has to be stopped before stopping any of them. Test at the existing `after staged` checkpoint: a file broken during the interruption leaves the healthy controller running.
5. **Lost refusal on resume** (`internal/install/health.go:163`, `rollback.go:68`). Save the child migration's refusal together with `migrated` if the journal schema, as this package already changed it, allows that in a few lines. If it needs more, leave the code and correct the contract text to say that this one interruption loses the reason. A new `controller migrate` run shows it again.
6. **Small items.** State in the cutover contract that a session reply can now show optional timers at the value that was already in force, and assert that once (old reply without, new reply with). Remove the `default_limit_roles` ignore for `mig-plan-current` and pin `[]`.

List every contract file you change in the commit message and in D112.

## Not required, with reasons

- **The live compiler drops `repos`.** Mission C's approved WP03 adds this. This mission checks it after main is merged, with the test Codex describes; it is recorded on WP13. Migration already carries the list.
- **A lock shared with editors.** An ordinary editor takes no lock; item 2 narrows the window enough.
