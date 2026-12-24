---
affected_files: []
cycle_number: 2
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T15:32:42Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP09
---

# WP09 round 2: two small fixes

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-22, on 67d8afe4: REJECT. The round cap is reached. The lead ruled (bus m-kgcnqz7ld309hkak8soutpzxeu): make these two fixes, each with a test that fails first, then approve on the lead's ruling. **These fixes are not Codex-reviewed**; the post-merge review at xhigh covers them.

1. **Impossible date found too late** (`internal/storage/migrate/frozen.go:79`, `:214`; `step7.go:327`). An exception with 30 February in `valid_until` passes the frozen pattern and is refused only after the admin's file was moved aside. Apply the same calendar check before publication, to every timestamp that the conversion parses. Test: the refusal is `record_corrupt`, and the admin's file keeps its path and content.
2. **Settings file changed during the migration** (`migrate.go:37`, `settings_test.go:259`). The refusal names the settings file's path and carries the exact `controller migrate` command with the same `--root`, quoted for the shell. If something that isn't a regular file is in the way, it says to move that aside first, as far as the catalogue's fixed text allows; otherwise the contract text says it. Test the public reply against its schema, in the CLI and in the install apply report.

## Ruled out: seats without the three format 6 members

The lead confirmed that no live bus is at format 6 and that none will run a format 6 build from before mission C's WP05, which writes all three on every seat (row D110). This is checked again after main is merged; it is recorded on WP13.
