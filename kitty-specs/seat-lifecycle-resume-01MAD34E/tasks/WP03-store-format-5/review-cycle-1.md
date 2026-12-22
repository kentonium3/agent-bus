---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-22T03:15:39Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

# WP03 review round 1 (combined)

Orchestrator ruling: REJECT for one round. Codex F1 (blocker) is taken over reviewer-renata's F3 (note): the published alert.schema.json requires session and away for session_away, strict reopen exists to enforce stored shapes, and WP03 owns both shapes. Also fix renata F1 (D109 freeze-row WP03 sentence) and Codex F2 (comment breakdown). renata F2, F4 and F5 are notes: F2 goes into the D109 sentence as the known limitation, F4 is WP04's, F5 goes to mission C.

## Codex gpt-6.2-astra, effort high
Reviewer: gpt-6.2-astra, effort high, 2026-12-21  
VERDICT: REJECT

**Finding 1 — blocker / plausible.** `internal/messaging/messages.go:60` and `internal/storage/migrate/frozen.go:411` both accept `{"rule":"session_away","request":null,"episode":1}`. A stored message can therefore pass strict reopen without identifying which session went away or when its hold ends. WP01’s `docs/design/slice-1-contracts/schemas/events/alert.schema.json:138` requires both `session` and `away`. The live/frozen equality test passes because both Go shapes omit the same check. Enforce the published branch in both shapes: require both fields and a null `request` for `session_away`, reject `delivery`, `commitment`, `project` and `owner_unreachable` on that branch, and reject `session` and `away` on other rules. One table exercising both shapes can cover this.

**Finding 2 — note / likely.** `internal/buildgate/gates_test.go:33` attributes the storage increase to 73, 47 and 2 lines. The actual net deltas are 73 in `step5.go`, 48 in `frozen.go` and 1 in `step4.go`. The +122 cap is exact. Correct the comment’s breakdown. The growth implements the migration and preserves independently versioned shapes, so a split is unwarranted.

I reviewed `c7d251f8` and the saved test and vector evidence. No writable temporary directory was available for an independent Go test run.

1. **Confirmed.** Every format-4 `retired` row gets `cause: "deliberate"`. A parseable `retire_deadline` supplies `at`, otherwise `updated_at` does. The rehearsal preserves a rule-tagged `last_change` while asserting a deliberate retirement.
2. **Confirmed.** The published schema, live shape and frozen shape require a non-null, nonnegative `away_episode`. Every migrated row receives integer `0`.
3. **Finding 1.** The session, manager-alert and commitment changes agree across shapes. The embedded alert event diverges from WP01.
4. **Confirmed.** The Go rehearsal restores the format-4 snapshot, strictly reopens it and compares every seeded row, including outstanding work. The saved run lists both `st-migrate-format-5-rollback` and `st-format-4-binary-refuses-format-5` as passed.
5. **Confirmed.** `format5` is a named package-level widening of `format4`. The session view exposes `retirement.cause` and `retirement.at`. Both Mission C seat files are untouched.
6. **Finding 2.** All five cap increases match measured component growth. Only the storage comment needs correction.
7. **Confirmed.** A gone session removed early can receive an `at` later than removal. The WP explicitly accepts this consequence of A-5’s deadline-first mapping. Its deliberate cause still prevents resume.
8. **Finding 1.** A `session_away` event requires both `session` and `away`.
9. **Confirmed.** Of the 14 edited marker rows, 12 passed. `stat-sessions-away` and `rs-away-retired` remain red and retain their WP04 markers. The nine unmarked slice-4 `hc-*` failures are baseline.
10. **Confirmed.** The 412 current pins advance from 4 to 5. The six future pins correctly advance from 5 to 6: the busy-store and unmanaged-service fixtures advertise a release targeting a newer format than the current store. The saved slice-6 run recorded 56 passes, zero product failures and 18 opt-in service gaps.

## reviewer-renata on Claude Opus 5.5
Reviewer: Claude Opus 5.5 (reviewer-renata profile), effort default, 2026-12-21
VERDICT: APPROVE

Subject: c7d251f8 on lane c (seat-lifecycle-resume-01MAD34E, WP03). Read-only review. I re-ran `go test -count=1` with a scratch GOCACHE and GOTMPDIR on storage/..., membership, manager, status, messaging, contracttest/gates and buildgate: all ok. gofmt is clean on the changed Go files and the worktree is still clean. I took vectorgate results from the implementer's evidence and did not re-run them.

## Findings

F1. should-fix, plausible. docs/design/slice-1-contracts/freeze.md:352 (D109 row), not in this commit.
What goes wrong: WP03 changes the bodies of frozen and pinned vectors: st-e and st-c1 session bodies, wake-prefs-declare, 27 slice-5 `away: 0` counters, the st-migrate-slice1 delivery generation 19 to 20, mig-journal-applied's extra journal row, and the slice-6 format pins. It also widens the gate exception (`applyFrozenAwayCounter` and the format-5 members added in `applyFrozenAwayResume`). The D109 row still says "No other existing expectation changes here", and the only gate exception it names is `applyFrozenAwayResume`'s not_member text. Earlier missions recorded each WP's freeze delta in its row (D89, D104), so this delta has no audit trail.
Fix: append one dated WP03 sentence to D109. Name the format pin raised to 5, the four members and the counter made required, the vectors whose bodies changed, and the widened gate exception. This is wording only. Run TestFreezeRows -update-freeze-rows if the row pin moves.

F2. note, rare. internal/storage/migrate/step5.go:53-60 (focus 7).
A format-4 gone session that was removed before its deadline still carries that future retire_deadline, so its migrated `retirement.at` falls after the removal. This is not a contract violation: A-5 (data-model.md:75) prescribes exactly "retire_deadline if present and parseable, else the record's last change time". The `at` only feeds the ResumeWindow, which applies to cause `rule` alone, so a deliberate row cannot misbehave. The only visible effect is a future `at` in the removal or status readback. Record it as a one-line known limitation in the hand-in or freeze row. No code change.

F3. note, rare. internal/messaging/messages.go:56-61 and internal/storage/migrate/frozen.go:411 (focus 8).
The embedded alert event admits `session` and `away` as optional members with no rule-conditional check. events/alert.schema.json requires both for session_away and forbids them for every other rule. This matches the existing precedent: the commitment and lead_absent members of the same event have never been conditionally checked in Go. The bus is the only producer, and WP06 and its vectors own correct emission. Adding a check would have to land in both the live and frozen shapes, and it buys little. Leave it as is. If WP06 wants defence in depth, the place for it is a Check on both shapes in that WP, not here.

F4. note, plausible. internal/membership/sessions.go:163 (WP04's file).
This one-line out-of-map edit (Retirement in sessionView) is recorded in the commit message. WP04 rewrites sessionView to fill `Away`, so expect a trivial lane-merge conflict there. Also, until WP04 writes `retirement` at every retire site (T021), a session retired at runtime has `state: retired` with no `retirement`, which breaks the common.schema "present exactly when retired" rule. That gap is in scope for WP04, and its vectors (lx-retired, ses-remove, join-resume-*) carry WP04 or WP08 markers. Not a WP03 defect.

F5. note, rare. internal/storage/migrate/step4.go:72-73.
applyFormat4 now validates its own format-4 target because it is no longer the final step. The pattern is correct and matches steps 2 and 3. When mission C adds format 6, step5.go needs the same `ValidateMigrationTarget(format5)` line. One line in the hand-in for mission C would save them a rediscovery.

## Focus items

1. A-5: confirmed. step5.go reads only `state`, `retire_deadline` and `updated_at`, and never `last_change`. Cause is always `deliberate`. `at` is the deadline when non-null and parseable, else updated_at, which matches data-model.md:75 and the WP prompt. step5_test covers the rule-retired row with a valid deadline and a distinct updated_at, plus the null-deadline row.
2. away_episode is never null: confirmed. Store schema (required, integer, min 0), live shape (Integer, HasMin), frozen format-5 (`nonnegative`), Go `uint64` with no pointer, migrated rows 0, and TestFormat5SessionShapeRefusesNullEpisodeAndUnknownCause.
3. Shapes agree: confirmed. TestFrozenCurrentFormatMatchesLiveFamilies passes (including Check presence). I checked membership-sessions, manager-alerts (conditional subject and away mirrored by Check), manager-commitments (`pause.source` operator or away), events/alert members, and common away_detail and session_retirement against the Go types member for member. The conditional on the embedded event is not enforced (F3).
4. Rollback: confirmed. The Go rehearsal restores the snapshot, gets format 4, passes the strict format-4 reader with every family row byte-identical, and has an empty journal. The pinned-binary vectors st-format-4-binary-refuses-format-5 and st-migrate-format-5(-rollback) pass in the slice-1 run.
5. format5: confirmed. It is a package-level `widen(format4, format5Changes(format4))`, sits next to format4 in frozenFamilies, and is derived from the format-4 shapes, so format 6 can widen it the same way. seat_join.go and seat_start.go are untouched.
6. Buildgate caps: confirmed legitimate. Each raise is measured, gives its reason and lands in the same commit, as the amendment requires. Storage +122 breaks down as step5 73 + frozen 47 + 2. Contract +17 matches core/types.go. Nothing should be split out: the step and its frozen shapes are one unit.
7. Future `at`: F2. Not a contract violation; A-5 prescribes the rule.
8. Event conditional: F3. Leave it.
9. Markers: confirmed. Exactly 14 removed: 9 in slice-1 store-migrate and store-reopen, 5 in slice-5. The multi-WP rows stat-sessions-away and rs-away-retired lost only WP03. Every remaining product failure in slice 1 (60), 4a, 4 and 5 that I spot-checked carries a later-WP marker. No "until WP03" markers remain.
10. Slice-6 pins: confirmed. The 6 moves from 5 to 6 sit in in-apply-store-busy and in-apply-service-unmanaged, where the release claims a format newer than the binary. They keep the release at the current format + 1, which preserves the vectors' meaning, and both pass locally. The other slice-6 pins move from 4 to 5 with the current format.
