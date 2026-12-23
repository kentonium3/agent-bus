---
affected_files: []
cycle_number: 1
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T16:20:58Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP10
---

# WP10 round 1: changes requested

Reviewer: Codex gpt-6.2-astra (high, read-only; started before the budget ruling), 2026-12-22, on 98b2ee0b. Implementer: Claude Fable 5.2. Triage by the orchestrator. Passed: the online snapshot holds the loaded settings, the order of publication, names old and new, permissions, no everyday surface, and the 26 vector steps.

## Fix

1. **CLI reply check** (`internal/cli/client.go:369`; test at `client_test.go:475`, `:490`). From format 7 the reply must carry `admin_settings`; below 7 it must not. The digest is 64 lowercase hex characters and the size isn't negative. The case labelled "older format" sends format 7: test formats 6 and 7.
2. **Runner** (`internal/contracttest/run/slice5.go:121`; `slice5_test.go:204`). `snapshot_inspect` also checks that the settings file is there, owner-only, and has the declared size and digest. Without this, 21 vectors pass on a snapshot whose settings file is missing. Give the positive fixture a real file, and show that removing it fails.
3. **Tests that can't fail for their own reason** (`snapshot_read_test.go:55`, `:120`, `:163`). Change only the declared size, with bytes and digest fixed. Give the cases for a present or missing member a file name that fits the altered manifest, so that only the format rule can refuse them.
4. **Text.** `surfaces.md:206`: a snapshot of a stopped store holds the validated file, which can include an edit that was never loaded. `ReadSnapshot`'s comment says plainly that it doesn't hash the database. D112 says 23 frozen steps; the gate lists 21. Correct it and repin.

## Not required here

- **`ReadSnapshot` doesn't hash the database.** Restore copies the database to its stage and checks the digest there, and `rs-snapshot-hash` covers it. WP11 owns that code and makes it one verified step; it is recorded there.
