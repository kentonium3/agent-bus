---
affected_files: []
cycle_number: 2
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T13:32:59Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP08
---

# WP08 round 2: five small changes

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-22, on 67fe2637: REJECT. The round cap is reached. The lead ruled (bus m-icjrh40gfxqau8uykpvvar8ggo): make fixes 1 to 4 and add 5. **Fix 1 gets one narrow Codex check. Fixes 2 to 4 are approved on the lead's ruling and are not Codex-reviewed**; the post-merge review at xhigh covers them.

1. **Restart depends on the default operator profile** (`internal/install/settings.go:80`). Use the existing `probeRootStatus` (`cli.ProbeRootStatus`, `machine_plan.go:33`), which falls back to the root's own credential, for both the start and the init check. Test: a healthy controller with no default profile, and one whose default profile belongs to another bus, both restart. A failed probe never leads to a stop. If `readLiveStatus` is then unused by this package's change, leave its other callers as they are.
2. **Symlinked parent folder** (`settings.go:63`, `:97`, `:124`). When the migrator would refuse the supplied spelling, the printed migrate command names the resolved root, from both start and init. Test with a symlinked parent and an older store.
3. **Status test at format 7** (`internal/status/controller_test.go:77`, `:435`). Give the omission case a fixture older than format 7 and always validate it against its schema. Keep the format 7 fixture with its settings reader.
4. **D112** names `freeze.md` and `freeze-rows.txt` too. Repin.
5. **The busy refusal names the way out** (lead, Directive 6). When a running controller doesn't answer the format probe, `controller start` refuses with `busy`, keeps `data.reason: "status_unreadable"` as slice 6 describes, and carries in `next_step.command` the exact `controller stop` and `controller start` commands with the same `--root`, joined so that the admin's shell can run the line. `settings init` does the same with `controller stop` and `settings init`. The envelope fixes only the text of a busy refusal, so no schema changes. Test the exact command, and validate the reply against its schema.

## Accepted as a known limitation

A failed configure compares the settings file with what it wrote and then deletes it. A version saved between those two steps is lost.
