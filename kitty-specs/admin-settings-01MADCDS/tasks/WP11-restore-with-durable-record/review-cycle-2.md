---
affected_files: []
cycle_number: 2
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T19:51:20Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP11
---

# WP11 round 2: changes requested

Reviewer: Codex gpt-6.2-astra (effort medium, read-only), 2026-12-22, on 4e728ca5. Implementer: Claude Fable 5.2. This rejection was entered into the workflow late, after the fixes were made; the history notes carry the original times.

## Blocker

1. A live store cut to its first page can't be restored: the engine's size error isn't recognised as damage (`internal/storage/snapshotfile.go:45`).

## Notes, all fixed as well

2. A joined error counts as unreadable content even when one member is an operational error.
3. A record that disappears during an unlocked read gives `internal_error`.
4. `migrateStaged` returns a value whose evaluation order Go doesn't guarantee (`internal/install/restore.go:405`).

## What followed

- fe1f8909 fixed these points. Reviewer-renata on Claude Sonnet 5.6 rejected it: cuts after two or more pages crashed the restore, and larger memory pages weren't covered. 7f5d1c70 fixed that, and the same reviewer approved it.
- a7aeb6f3 fixed four failures that the CI recipe showed, in test wiring only, and the restore text in slice 5 `surfaces.md`. The same reviewer approved it.
- 32bef6c2 corrected text only.
