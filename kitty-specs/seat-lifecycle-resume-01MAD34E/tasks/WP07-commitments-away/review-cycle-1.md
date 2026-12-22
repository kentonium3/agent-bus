---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-22T09:03:33Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP07
---

# WP07 review round 1 (combined)

Orchestrator ruling: REJECT for one round. Codex blocker 2 (an operator resume before the sweep is re-paused by the earlier lapse) and should-fix 3 (stamp) are taken for WP07. On the stamp: preserve the triggering cause, normalizing an operator actor to "operator", as surfaces.md:1720-1721 requires, which answers reviewer-renata's concern. Reserve away_hold for an actual hold end; a return clears with the return's cause. Codex blocker 1 (remove or revoke before the sweep skips the lapse and SessionBack) lives in membership/remove.go, which WP08's round 2 already edits, and is WP04's recorded stored-state limitation, so WP08 round 2 fixes it (depart advances first). renata notes 2 and 3 go into known limitations. Note 4 (cap merge) is for consolidation.

## Codex gpt-6.2-astra, effort high
Reviewer: gpt-6.2-astra, effort high, 2026-12-22  
VERDICT: REJECT

1. **Blocker · plausible** — `internal/manager/commitments.go:319`, `internal/membership/remove.go:138`. After a lease lapses but before the sweep, create correctly starts a commitment paused. If the operator then removes the owner or revokes its base credential, `depart` sees the stored session as live, deletes its lease deadline, and skips `SessionBack`. The departed owner’s commitment stays paused and can later emit a false abandonment. Fix the departure path to account for the effective lapse before retiring the owner. One regression covering create → remove before the sweep should assert that the pause clears and the clock restarts at removal.

2. **Blocker · plausible** — `internal/manager/lifecycle.go:245`. An operator resumes an operator-paused commitment after its owner’s lease deadline but before the sweep. Resume returns `ok` and restarts the clock. The sweep then processes the **earlier** lapse, sees `Pause == nil`, and pauses the commitment again, backdated to before the successful resume. This violates the guarantee that only the *next* lapse can re-pause it. Make the lapse hook respect a resume that already covered this lapse. Exercise that ordering in one regression. The existing vector resumes after the owner has returned.

3. **Should-fix · likely** — `internal/manager/lifecycle.go:234`. A session returning one minute into its hold clears the pause, but the commitment’s `last_change` and the committed `rule_applied` log both say `away_hold`. That rule means `held_until` passed and the session became `gone`. Here it became `idle`. Preserve the triggering command or rule for the clear, normalizing an operator actor to `"operator"`. Reserve `away_hold` for actual expiry and update the assertion at `internal/manager/lifecycle_test.go:130`. The logger is faithfully reporting the incorrect stamp. See `docs/design/slice-1-contracts/surfaces.md:362` and `docs/design/slice-5-contracts/surfaces.md:166`.

**Key properties**

- Pause and clear — confirmed for a materialized lapse, return, and hold end. Unswept departure has finding 1. The 72-hour vector checks stage `none`, unchanged episode, `clock_start == held_until`, null `due_at`, `entered_at`, and `lead_alert`, and zero abandonment messages.
- Operator precedence — confirmed for takeover with `ok`, preservation of an operator pause, and clearing either source. Resume persistence has finding 2. `SetAway` is unchanged.
- Creation while away — confirmed. An actual away holder starts the commitment paused.
- Effective state — confirmed. `OwnerAway` counts an unswept lapse, excludes an unswept hold end, and gives a live role holder precedence.

**Implementer deviations**

- D1 · Finding 3. `session_lease` is accurate on lapse. Unconditional `away_hold` on clear is misleading.
- D2 · Confirmed. `OwnerAway(..., at) (bool, error)` supplies exactly what creation needs.
- D3 · Confirmed. Creation time is the appropriate `since` for a new commitment.
- D4 · Confirmed. `"Owner session is away."` satisfies the fixed-reason contract.
- D5 · Confirmed. The independent ladder default is untouched.
- D6 · Confirmed. The combined test checks the operator-paused record’s revision and clock before and after `SessionBack`.

**Reviewer Guidance**

- Operator pause protection — confirmed. Both hooks skip an existing operator pause.
- C-003 and D109 — confirmed. The precedence change is in `awayOp`.
- Clear and restart — confirmed within `SessionBack`. Finding 1 identifies the missing call.
- 72-hour tie — confirmed by due ordering, the same-instant recheck, and the vector assertions.
- Actual away versus vacant owner — confirmed at creation. The vacant-owner test reaches `quiet` with `owner_unreachable`.
- File ownership — confirmed. Coordination commit `4e527ef0`, `status.events.jsonl:177`, records all five out-of-map files.
- Review cap — confirmed. This is round 1 of 2.

WP05 implements work-stall hooks and WP06 implements `OpenAwayNote`. WP07 alone implements `SessionAway` and `SessionBack`. I reviewed `08844b8e` by inspection. The read-only sandbox provided no writable scratch directory, so the Go and vector runs are implementer-reported.

## reviewer-renata on Claude Opus 5.5
Reviewer: Claude Opus 5.5 (reviewer-renata profile), effort default, 2026-12-22
VERDICT: APPROVE

Subject: 08844b8e on lane-g (base WP04 3659894e). Read-only. I ran `go test -count=1` on ./internal/manager/... ./internal/membership/... ./internal/api/... ./internal/buildgate/ with a scratch GOCACHE, GOTMPDIR and TMPDIR: all ok. gofmt -l is clean and the worktree is still clean afterwards. I did not re-run vectorgate. For commitment-away I relied on the implementer's run and on reading the vector steps.

## Findings

1. should-fix (wording only), likely. internal/manager/lifecycle.go:233-236 (SessionBack stamps every clear `core.RuleAwayHold`).
   Scenario: a worker that owns a commitment lapses, then sends any request before held_until. comeBack clears the away pause in the API transaction. The commitment's `last_change` becomes `{by: rule, name: away_hold}`, and observe.go:39 logs `rule_applied rule=away_hold` from component `api`, although no hold ended. A confirmed stop, `session remove` and revocation of an away owner log the same thing. Anyone who counts `away_hold` in the log or in `last_change.name` as "a hold ended" will over-count. No data is lost or corrupted.
   I still think rule attribution is the right choice. A command attribution would put the operator's credential id into a commitment record, and surfaces.md:1720-1721 requires `"operator"` there.
   Fix: disclose it, don't change the code. Add one sentence to the WP07 hand-in and known limitations, for example: "the bus's away pause is set by rule `session_lease` and cleared by rule `away_hold` at every exit from away". If the lead wants it in the contract, file a follow-up against surfaces.md:1741-1748 and slice-5 `rule_applied`.

2. note, plausible. internal/manager/lifecycle.go:192-194 with SetAway :211.
   Scenario: an operator pauses a commitment 10 h into its away pause. SetAway stamps `since` with the operator's time, so the away-limit abandon now counts from +10 h, not from away_since. surfaces.md:1741 ("takes the operator's source and reason") and D109 (7) ("replaces the source and reason") don't mention `since`. The behaviour is consistent with an operator pause from scratch, and SetAway must stay untouched (C-003).
   Fix: one line in the hand-in recording that `since` becomes the operator's pause time. No code change.

3. note, rare. internal/manager/lifecycle.go:241.
   For a role owner, SessionBack clears an away pause when any session of the role leaves away, even if another holder of the role is still away. Owner roles are limit 1, and away and gone sessions count toward the slot (data-model "Occupancy"), so two non-departed holders are close to impossible. At most one line in the known limitations. No test.

4. note (merge mechanics, not semantics). internal/buildgate/gates_test.go membership and manager rows.
   WP05 (lane-e, 389bdc64) raises membership 5864 to 5882, and WP07 raises it to 5879. The two edits conflict as text, and the merged cap must be re-measured (expected 5897). WP06 will likely touch the manager row too.
   Semantic overlap: none found. WP06's prompt uses a separate `AwayNotes.OpenAwayNote` interface and owns alerts.go, publish.go and absence.go, not SessionAway or SessionBack. WP05 adds messaging Members reads and changes presence.go, which don't collide with `OwnerAway` or owner.go. Caveat: lane-f has no implementation commit yet, so I checked WP06 against its prompt only.

5. note. The commit message says agent-bus#252 owns defaultAwayLimitSeconds. The WP07 history annotation at 09:00 corrects this to agent-bus#296. The record is already corrected, so nothing to do.

## Key properties

- Away pauses at the lapse from away_since and clears on return or at held_until; 72-hour tie restarts at held_until with no abandonment: confirmed. The hook is called from lapse after saveSession (expiry.go:172-178), gone (238) and comeBack (300). SetAway(nil) at held_until sets clock_start = held_until and keeps the episode, so nextStage reschedules quiet. The vector asserts zero commitment_abandoned messages (step 28).
- Operator precedence: confirmed. The awayOp condition (:187) answers ok over an away pause and unchanged over an operator pause, and resume clears either source. The hook skips any paused commitment and clears only `source == away` (:241-245). The Go test confirms an operator pause is not rewritten (revision unchanged). SetAway's body is unchanged (C-003).
- Created while away starts paused: confirmed (commitments.go:302-321, since = c.Now).
- Effective state: confirmed. OwnerAway uses `effective` (write=false, no writes). An unswept lapse counts and an unswept hold end does not (owner_test cases). This also closes the window where a create between away_since and the sweep would otherwise start an unpaused clock that the later SessionAway would back-date.
- OwnerSession answers unchanged after the refactor: confirmed by reading. Seat and role resolution and `known` match, and the project filter moved into the holder lookup.

## Deviations

1. Hooks stamped by rule: acceptable, see finding 1 (disclose).
2. `OwnerAway(... ) (bool, error)`: confirmed acceptable. No caller needs the session id.
3. T032 since = creation time: confirmed, as the prompt recommends.
4. Reason "Owner session is away.": confirmed. It satisfies `statement`, and WP01 pinned no text.
5. defaultAwayLimitSeconds untouched: confirmed. ladder.go is unchanged, and the owning issue is #296 (finding 5).
6. Folded "SessionBack over operator pause writes nothing" test: confirmed. lifecycle_test.go checks the revision and clock_start of commitment 4 and its kept operator source.

## Reviewer Guidance

- Never touch an operator pause: confirmed.
- C-003, SetAway gains only `away`; awayOp change per data-model and D109 (7): confirmed.
- Hook clears only `away` pauses and restarts the ladder only when it clears one: confirmed. Non-matching commitments are not written.
- 72-hour tie in commitment-away: confirmed by reading (vector and code path). Not re-run by me.
- Creation while away against an actual away holder, and a vacant owner keeps its ladder: confirmed. The Go test reaches quiet with owner_unreachable for a vacant owner.
- Owned-file boundary and add-history notes: confirmed. The out-of-map edits (helpers_test.go, two new test files, contract-tests.md, gates_test.go) are listed in the commit and in the 08:58 annotation. api.go and wire.go are owned files.
- Two-round cap: this is round 1.
