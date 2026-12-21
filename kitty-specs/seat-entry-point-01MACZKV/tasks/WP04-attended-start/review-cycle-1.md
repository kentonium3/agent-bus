---
affected_files: []
cycle_number: 1
mission_slug: seat-entry-point-01MACZKV
reproduction_command:
reviewed_at: '2026-12-21T23:53:11Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

# WP04 review, round 1: changes requested

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-21. Implementer: Claude Fable 5.2. Full review: c-wp04-review-out.md.

## Blockers
- R1-1 (identity): a removed session must never be re-enrolled. Mission B's A-6 sends `not_member` / `session_retired` for deliberate removal too, so that refusal alone cannot trigger fresh start. Pending the lead's ruling, do not fresh-start on session_retired. Leave the seat and refuse `state_conflict` with `agent-bus seat questions --seat S`. Read B's refusal from the session join, not seat.start. Fix the removal control so it uses B's documented reply (reason session_retired).
- R1-2 (wrong-process stop): Stop must use a stable signalling target, such as a pidfd on Linux, and return unknown when safe termination isn't available (e.g. darwin PID-only). Defer the handle release right after acquisition. Cover the mismatch and denied paths. `internal/launcher/process_identity.go:74`.
- R1-3 (preflight): character devices such as /dev/null pass the terminal check. Use a real terminal test on both stdin and stdout: isatty via ioctl, or GetConsoleMode on Windows. Positive control with a PTY; assert zero effects for null input and for null output. `internal/launcher/foreground.go:40`, test `:53`.
- R1-4 (machine): an attended start must apply the existing machine check (`cfg.Machine` vs `view.Machine`) before proof or reservation, and name the assigned machine in the refusal. `internal/cli/seat_attempt.go:257`, cf. `launch_child.go:36`.
- R1-5 (retry): `start --attempt REF` must use the saved intent's seat and target. Apply the attended preflight before any retry that can reserve or dispatch, and keep receipt-only replay. Test the catalogued retry after a lost reservation reply. `seat_attempt.go:66`, `:131`, `:427`.
- R1-6 (durable identity and exit):
  - Check that identity capture and the completed-journal write succeeded before reporting completed/alive.
  - On a witnessed exit, send a pinned completed/absent stop directly, with no re-probe.
  - Reconcile an already-released launch without touching its replacement.
  `foreground.go:31`, `seat_attempt.go:464`.
- R1-7 (modes): explicit `--new` and `--resume` must run the shared decision first, then validate the requested mode against its result. Cover an explicit resume against a live attended provider and against an unknown probe. `start_decision.go:108`.
- R1-8 (pins): add the supplied pins to the common start body before the hosted branch, and check stop pins before the no-launch `not_found` return. Test the transmitted body and the vacant-seat refusal. `seat_attempt.go:236`, `:292`.

## Notes (fold; cheap)
- N1: plain output of a successful attended exit is one result line (C-3). Add a scoped plain rendering case and assert the whole line. `render.go:185`.
- N2: a proof or MCP-config write failure after reservation must keep its catalogued refusal and recovery step, not be reported as a missing provider. `seat_attempt.go:475`.
- N3: boot-time drift on darwin and Windows. When the boot ids differ but the process start stamp matches, don't treat it as absent; corroborate first. `process_identity.go:49`.
- N4: one owning launcher-survival test, through the production identity publication path. Remove the duplicate. `attended_start_test.go:202`.
- N5: native Windows evidence (M2) is still outstanding. Record it; no change.
