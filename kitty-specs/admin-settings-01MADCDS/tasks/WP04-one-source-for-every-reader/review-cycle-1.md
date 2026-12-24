---
affected_files: []
cycle_number: 1
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T10:28:24Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

# WP04 round 1: changes requested

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-22, on 157dd7e2. Implementer: Claude Fable 5.2. All four findings are accepted.

1. **Program scan on ordinary message work** (`internal/governance/settings.go:23`). `Expiry` reads every program on each handover claim, not-begun deadline and inactive-stall lookup. Serve messaging timers from the settings value alone (`Settings.Effective(project, nil)`). Resolve program membership only on the manager's threshold path, where the floors apply, and take the floor numbers from the settings.
2. **Rehearsals seed the file for old binaries** (`internal/e2e/restore_test.go:153`). The callers that start a historical binary first (`migrate_rollback_test.go`, `install_helpers_test.go`, and `reopen_test.go` where it does) must pass that on, so `setupRehearsal` writes no settings file there. Migration (WP09) has to derive it. Keep the timers and role values in the historical export.
3. **Not every value is changed in the "Done when" fixture** (`internal/governance/settings_test.go:20`). Extend the existing resolution test with a distinct non-default value for all 14 timers and assert each through the reader. Keep the sparse case for omitted optional members.
4. **The rejoin test no longer discriminates** (`internal/api/continuity_acceptance_test.go:41`). Reopen the same store with a different admin handover lease between seeding and rejoin, and assert the new value. Keep the identity, stale-standing and readiness assertions.
