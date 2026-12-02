---
affected_files: []
cycle_number: 1
mission_slug: slice-6b-service-01M8SBHG
reproduction_command:
reviewed_at: '2026-12-02T02:21:44Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP11
---

WP11 review cycle 1 (Codex gpt-6.2-astra, low). REJECT. Lean disposition (Kent's 23:24Z rule): FIX finding 1 (likely). The 2 'plausible' notes are follow-ups, NOT to be fixed in this round.

Driver's direction for finding 1: choose the SMALLEST correct fix. Preferred: decide live.current by release identity the installer already knows, for example by comparing the running controller's reported binary format and the store format to the installed release, or the executable identity from the run record. Don't depend on a version string the dev build hardcodes. If the schema lets live.version or current be null when unknown, use that rather than adding build-time version plumbing. Do NOT edit internal/api. Test a matching release and an older running release.

## Blocking findings

1. **Likely — live verify reports a current controller as out of date.** At `internal/install/verify.go:71`, `live.current` compares the installed manifest version with `controller.status`. The production controller hardcodes `0.0.0-dev` at `internal/api/wire.go:65`. A controller running from the installed `1.1.0` release therefore reports `live.current=false` even after a successful restart. Supply the packaged release version to the running controller and test both a matching release and an older running release. The `in-verify-live` vector currently ignores both `version` and `current`.

## Notes

1. **Plausible — an unknown manager state produces a schema-invalid refusal.** `internal/install/rollback_cmd.go:266` returns `service_unverified` with `action: "stop"` but omits the recovery command required by the rollback response contract. An operator can encounter this when the manager cannot classify the unit during preflight. Populate the recovery command using the contract’s short- and long-command forms, and validate the full refusal envelope in the existing unknown-state test.

2. **Plausible — post-stop stale approval is tested only through the finalizer.** `internal/install/rollback_cmd_test.go:171` injects `approval_stale` directly. The production rollback selects that code at `internal/install/rollback_cmd.go:207`, before stopping the controller. Exercise T045’s post-stop stale condition through `rollbackRelease` and verify that it returns a replacement choice, restarts the controller once, and closes the journal.

All changes outside WP11’s owned files were sanctioned. The added tests use temporary roots and fake managers. I found no raw manager output, environment-value disclosure, or public-hygiene issue in the diff. The commit reports 14/14 selected vectors passing. The supplied checks record 5,750 of 5,800 install lines and 30,740 total, but omit an aggregate `all-ci-local` result. I did not rerun the checks during this read-only review.

