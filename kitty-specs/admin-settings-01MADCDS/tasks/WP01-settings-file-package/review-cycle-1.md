---
affected_files: []
cycle_number: 1
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-21T23:41:35Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

# WP01 review, round 1: changes requested

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-21, on d05a3fb2. Implementer: Claude Fable 5.2. Triage by the orchestrator (Claude Opus 5.6) under the lean rule.

## Fix
1. **Warnings per project** (settings.go:259). A project that inherits a risky default gets no warning, but FR-004 asks for warnings per project and for the defaults. Remove the filter that needs the project to set a value itself. Let the caller also pass projects that have no entry in the file, so that WP08 can cover every known project. Update the test that expects suppression.
2. **Wrong reason for a directory or a failed open** (file.go:29). A directory at the path, or an open denied on a parent, reports `unsafe_mode`, whose repair command can't fix it and could do harm. Keep `unsafe_mode` for a regular file that fails the owner or mode check. Report the rest as `unreadable`. Keep the check on the opened handle.
3. **Replace may report success before it is durable on Windows** (file.go:86). Use `platform.WriteAtomicStrict`. WP11 relies on this.
4. **A misspelled member hides its value's failure** (validate.go:154). `"Defaults": {"heartbeat_seconds": 0}` reports only the spelling. When the name matches one known member apart from case, also validate its value, and keep the original pointer.
5. **Duplicates inside an unknown member or an array are missed** (validate.go:142). Detect duplicates in every object, once each, in document order.
6. **Invalid UTF-8** (validate.go:50). Report one `syntax` failure with the offset of the first invalid byte.

## Fix if it stays small
- Apply the schema's slug check to `hat` (validate.go:230).
- The write test should create its root with `platform.CreateOwnerOnlyDir` under a resolved temporary parent, so that it works on Windows and macOS (settings_test.go:258).

## Not a blocker: no change
- **Exact number checks** (validate.go:165). Codex rated this a blocker. Values such as `1.0000000000000001` or `1e-400` aren't likely in a hand-edited file, and the result is an allowed value. Record it as a known limitation in one line. Add no defence and no test.

## Accepted choices
The `program_floors` source, the `invalid_id` reason, integers such as `30.0`, and the group names in `Names()` stay.
