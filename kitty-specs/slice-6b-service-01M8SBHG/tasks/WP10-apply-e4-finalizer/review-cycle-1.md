---
affected_files: []
cycle_number: 1
mission_slug: slice-6b-service-01M8SBHG
reproduction_command:
reviewed_at: '2026-12-02T01:56:04Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP10
---

WP10 review cycle 1 (Codex gpt-6.2-astra, low). REJECT. Under Kent's lean rule: FIX the 2 blocking findings (both ranked 'likely'). The 2 'plausible' notes are NOT to be fixed; they're recorded as follow-ups.

## Blocking findings

1. **Likely on an active bus.** Apply rebuilds the plan from the current live generation and checks its digest for exact equality. If the operator receives a plan at generation 10 and a normal write advances it to 11 before apply starts, the approved command returns `approval_stale`. It never reaches the generation-floor check required by R1-1 and R2-1. Carry the original approved generation through preflight, verify the digest against it, and compare the observed generation to that floor. Add a test that writes between `install plan` and `install apply`. [apply.go:99](internal/install/apply.go#L99)
2. **Likely on every managed apply that migrates the store.** Migration replaces the journal’s effects with `pointer` and `store` while the controller is still stopped. The persisted `migrated` record therefore drops `controller` before `controller_started`, contrary to the data model. Use `u.setApplyEffects("pointer", "store")` and assert that the on-disk journal retains `controller` through `controller_starting`. [health.go:152](internal/install/health.go#L152)

## Notes

- **Plausible.** With a free store lock, an unreadable launchd registration and unknown manager state can produce a plan without a controller. Apply can then switch the release while a retry is pending. Distinguish unreadable ownership from confirmed absence and test a fake `launchctl print` response that prevents both command and state read-back. [plan.go:153](internal/install/plan.go#L153)
- **Plausible.** If disable succeeds and stop times out, the finalizer attempts a compensating start, but the `service_unverified` refusal drops the recorded restart outcome. The operator cannot tell whether recovery succeeded. Reconcile T041 with the closed response schema before adding `data.controller`, and cover this stop-failure path with a schema-validated test. [finalize.go:64](internal/install/finalize.go#L64)
- The out-of-map changes match the driver’s written sanctions. The changed tests use fake managers and temporary roots. I found no raw manager output, environment-value disclosure, or private machine details in the patch. The commit reports 26/26 vectors passed. `checks.txt` records schema validation and cross-builds but does not contain the per-ID runner output or native Windows and macOS test runs.

