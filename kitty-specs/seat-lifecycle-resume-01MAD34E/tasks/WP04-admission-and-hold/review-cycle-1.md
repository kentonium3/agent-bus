---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-22T05:35:10Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

# WP04 review round 1 (combined)

Orchestrator ruling: REJECT for one round. The three Codex blockers are taken. Finding 1 can close in the fresh-mint/acknowledge transaction without editing join.go, which reviewer-renata's should-fix assumed was impossible. Findings 2 and 3 break AD-11's advance-before-judge rule, and renata's note 3 is the same root cause as Codex finding 3. renata's note 4 (an away read can fail when beforeWrite refuses) goes into known limitations. The history-note finding (Codex 4, renata 2) is fixed by the orchestrator with add-history. renata's note 6: the orchestrator, Claude Opus 5.5, committed the code but wrote none of it; Fable 5.2 wrote all of it.

## Codex gpt-6.2-astra, effort high
Reviewer: gpt-6.2-astra, effort high, 2026-12-22  
VERDICT: REJECT

1. **Blocker · plausible** — `internal/membership/join.go:288`, `internal/membership/acknowledge.go:206`, `internal/membership/sessions.go:153`. A base-bearer join overlooks an away conversation holder. With a mapped workspace and spare capacity in the same role, acknowledging the fresh intent mints a second session and overwrites the original conversation-index entry. The original bearer can still return its session in place. WP08 cannot safely choose which session’s work and history to keep. **Close the gap in WP04** by checking effective conversation ownership across roles and projects inside the fresh-mint transaction, including redemption of existing intents. That guard can land without editing `join.go`. Authorized continuity and rotation can stay with WP08.
2. **Blocker · likely** — `internal/api/pipeline.go:299`. A continuity join arriving just after lease expiry gets `forbidden(base)` if the stored row still says `idle` or `working`. The gate returns before `Authorize` at line 322, so the lapse never commits. The same request after a sweep reaches continuity handling. T017’s stored-state wording conflicts here with AD-11’s requirement to advance before judging. Classify the request as `JoinAdmission`, apply due transitions, then gate on the resulting state. Keep the existing refusal for a genuinely live caller and preserve tagged retirement refusals.
3. **Blocker · plausible** — `internal/membership/seat_evidence.go:117`, `internal/membership/expiry.go:210`. A confirmed stop arriving after `held_until` but before the sweep sees stored `away` and dates the gone effects from the stop. This postpones the claim stalls and retirement deadline. After a clock jump it can give an effectively retired session a fresh period in `gone`. Advance a stored away row through the evidence time first. Apply the stop transition only if the hold still lasts, and finish the seat release in the same transaction.
4. **Should-fix · likely** — coordination `kitty-specs/seat-lifecycle-resume-01MAD34E/status.events.jsonl:119`. The WP04 history note records the three rulings and caps, but omits path-and-reason coverage for several out-of-map edits, including the API fixtures, install restore test and strict terminal test. Add one grouped history annotation covering the missing paths.

**Reviewer Guidance**

- Held polls — confirmed. Every post-wait snapshot, including quiet timeout, uses `Recheck`. An away caller gets the original empty page.
- Writable rerun and presence — confirmed. Any due transition triggers the writable pass. A plain return sets `idle`, and refresh applies supplied `working`. `lx-away-overdue-pure-read` still has a later-WP response mismatch.
- Business refusal — confirmed. `RollbackThen` discards the operation and replays admission under the same writer lock. `TestBusinessRefusalKeepsReturnAndDropsWork` checks both outcomes. Write-rollback reauthorization uses `Recheck`.
- Effective times and single decision point — findings **2, 3**. The sweeper and effective-state reader share the transition loop.
- Away exits — finding **3**. Within the hold, confirmed stop, remove, revoke and restore clear `away_hold` and call `SessionBack` in the transaction.
- Restart — confirmed. Catch-up processes hold end and retirement before the live-only floor. The restart test checks the original retirement time.
- Retirement causes — confirmed. Runtime session retirements write cause and time. Removal or revocation supersedes `rule` with `deliberate`, preserves `at`, and reports an applied effect. Removal readback exposes the cause.
- Owned-file history — finding **4**.
- Two-round cap — confirmed. This is round one.

**Rulings and binding decisions**

- Nine slice-1 markers — confirmed. Eight name WP08 and `work-force-cancel` names WP05. The interim state-integrity gap is finding **1**.
- `log-rule-applied` — confirmed. The vector expects `away:1, gone:0`, with the frozen-field exception recorded on D109.
- `ret-protected` — confirmed. The worker’s 80-second heartbeat preserves the receipt through the 72-hour jump. The vector still ages and checks the protected receipts. The revised run reaches WP09’s command mismatch at step 26.
- Windows — confirmed. `AwayHold` and `ResumeWindow` are constants, and the comment attributes that choice to agent-bus#252’s current inventory.
- Slot counting — confirmed. The change reuses `occupiedSlots` and `seatSlot`.
- D-2 — confirmed for WP04. Return writes `returned_at`. `tasks.md:33` assigns the `applyInactive` maximum to WP05.
- Strict delayed-readiness test — confirmed. The WP02 allowance is gone and the test requires a pass.
- Protected files and signature — confirmed. `seat_join.go`, `seat_start.go`, `join.go` and `withAttempt` are unchanged.

Reviewed commit `96c48cc9`. No writable scratch directory was available for `GOCACHE` and `GOTMPDIR`, so I relied on source inspection and the supplied test and vector evidence. `gofmt -l` and `git diff --check` were clean.

## reviewer-renata on Claude Opus 5.5
Reviewer: Claude Opus 5.5 (reviewer-renata profile), effort default, 2026-12-22
VERDICT: APPROVE

Scope: commit 96c48cc9 in lane-d, read-only. I ran `go test ./internal/membership/ ./internal/api/ ./internal/core/ ./internal/manager/` with a scratch GOCACHE and GOTMPDIR, and all four passed. I did not rerun vectorgate, the tagged suites or terminal_test, which needs the CLI binary. For those I relied on the implementer's evidence.

## Findings (most severe first)

1. should-fix, plausible: `internal/membership/join.go:288-293`, the interim gap (ruling 1). `joinSession` refuses a live holder and rejoins a gone one, but it lets an away holder fall through to `newJoin`. A base-bearer join that names an away holder's conversation therefore opens a new intent instead of the `state_conflict` that a gone holder got before WP04. If the role has a free slot, or the agent picks another role from the menu, this produces a second session bound to the same (agent, conversation). The away holder can still return in place on any ordinary call, so two live sessions then share one conversation. After that, `joinSession` answers `state_conflict` for every later join on that conversation until one session leaves or is removed. WP08 cannot merge the two. Recovery is by hand with `session remove` of the duplicate, so nothing is lost, but the state is wrong until then. It can't be closed here because join.go is off limits. It is safely WP08's on three conditions:
   - no bus runs a lane or feature-branch build between WP04 and WP08;
   - feat/seat-lifecycle-resume does not reach main before WP08;
   - WP08 carries a must-cover test that a base-bearer join naming an away holder's conversation never creates a second session.
   Record those three conditions with the interim note.

2. should-fix, likely, cheap: the status log has a single WP04 `add-history` note. It names only the ret-protected out-of-map vector. The WP prompt's out-of-map rule requires an `add-history` note for each out-of-map path. The commit message does list every one. Fix: add one `add-history` note that copies the commit's out-of-map list.

3. note, rare: `internal/membership/expiry.go:203-208` (`gone`, `else { at = pending }`) and `seat_evidence.go:117`. Suppose a confirmed stop arrives for a row that is stored live but whose lease has already lapsed (the sweeper is behind). The row goes straight from live to gone at the lease deadline. It never gets the away episode, and `retire_deadline` counts from the lease, not from the stop evidence. `session remove`, revocation and the stop also act on the stored state, not the effective one. The lag is one sweeper interval, so this needs only one line in known limitations. If anyone wants it closed, call `s.advance(c.Tx, &session, c.Now)` before `gone` in `releaseLaunch`.

4. note, rare: `internal/api/pipeline.go:186-195`. A read-only `status` or pure read by an away or overdue caller now needs a write, which goes through `beforeWrite`. If `beforeWrite` refuses (store not writable or over capacity), that read fails where it used to answer. This also needs one line in known limitations.

5. note: `internal/api/longpoll.go:68` turns any `session_expired` from a recheck into the held empty page. That covers a hold end or a confirmed stop during the wait as well as a lapse. This matches data-model "Admission" (the next request gives the answer). No action.

6. note (process): the commit trailer reads `Co-Authored-By: Claude Opus 5.5`, and its `Claude-Session` is the session that dispatched this review. The record names Fable 5.2 as the implementer. If Opus 5.5 wrote any of the code, this review is a same-model check for that part, and the record should say so. The lead should confirm. The independent Codex review covers this either way.

## Reviewer Guidance

- Round-3 fix 1 (every post-wait snapshot is a recheck, quiet timeout included): confirmed. `longpoll.go` passes `recheck=true` on every loop snapshot, `Authorize` never returns a session on a `Recheck`, and the long-poll test asserts the admission kinds.
- R-17 1n (writable rerun on any due transition; presence idle or working): confirmed. A read-only `Authorize` returns `ErrAdmissionWrite` when `due` is true, or when the caller is away on a first admission. `comeBack` sets presence idle, and the handler's own presence is applied afterwards. A second sentinel becomes an internal error.
- Business refusal keeps the return and drops the work: confirmed. The `RollbackThen` composition runs beforeWrite, then lockout, then the admission replay at the same `now`, then the fallback. `TestBusinessRefusalKeepsReturnAndDropsWork` asserts both halves.
- `advance` as the single decision point: confirmed. `transitions` serves `Authorize`, the sweeper through `Apply` (captured-deadline match), `EffectiveSession`, and `effective` in check-only mode. Each transition is dated at its own time. Finding 3 is the one path that uses stored state.
- Away exits (stop dated from evidence; remove, revoke and restore drop `away_hold` and call `SessionBack` in one transaction): confirmed. See finding 3.
- Restart (catch-up before the floor; no floor on away rows): confirmed. `catchup.go` and `floor.go` are unchanged, and `TestStartupAppliesAwayHoldAndRetirementBeforeTheFloor` covers it.
- Retirement cause at every site; rule becomes deliberate with readback: confirmed. The sites are `retire`, `depart`, `RetireAgentSessions` and `RetireAll` (through `depart`). `supersedeRule` adds an effect, and `remove` recomputes the digest. No code reads `last_change` to infer a cause.
- Owned-file boundary and add-history notes: boundary confirmed. See finding 2.
- Two-round cap: this is round 1.

## Binding decisions and rulings

- Windows constants with the agent-bus#252 comment (NFR-001): confirmed (`windows.go`). The scan test is present.
- Slot counting reuses `occupiedSlots` with no new count: confirmed (`choices.go:27`).
- D-2 `returned_at` written on return: confirmed (`expiry.go:277`). The read stays WP05's.
- Every runtime retire site writes `{cause, at}`: confirmed.
- WP02 allowance removed from `TestReleaseUncertainWithDelayedReadinessHeartbeat`: confirmed. The test now requires a strict pass.
- seat_join.go, seat_start.go and join.go untouched; `withAttempt` signature unchanged: confirmed.
- Nine newly red vectors marked WP08 (join from away) or WP05: confirmed. All nine rows were previously unmarked. The interim gap is finding 1.
- `log-rule-applied` away 1, gone 0, with the frozen exception and the D109 row: confirmed.
- ret-protected fix keeps the protected-receipt intent: confirmed. The live, gone, stored-observation, leave and in-progress receipts are all still aged by hand (`store_write` steps 19-23) and asserted after the restart. The reviewer is still gone past its hold. Only the timing of the worker's leave moved.
