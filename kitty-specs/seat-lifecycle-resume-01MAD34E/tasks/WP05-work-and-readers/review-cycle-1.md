---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-22T08:12:32Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP05
---

# WP05 review round 1 (combined)

Orchestrator ruling: REJECT for one round. Codex's two blockers and its should-fix are taken; reviewer-renata's note 4 is the same unswept-lapse class. To avoid colliding with WP06 (which owns messages.go and publish.go, in progress in lane-f), fix 1 goes in the membership liveness check (presence.go LiveInRole judging effective state at the send time), fix 2 in WP05's own stall-state reader (inactive.go/stall.go reporting the holder's effective state, so the publish guard closes without editing publish.go), fix 3 in pending.go. renata's notes 1-3 are recorded; no change.

## Codex gpt-6.2-astra, effort high
Reviewer: gpt-6.2-astra, effort high, 2026-12-22  
VERDICT: REJECT

1. **Blocker / plausible — Project role mail can reach an away worker.** `internal/messaging/messages.go:508` expands `role:worker` through `LiveInRole`, which checks only the stored state at `internal/membership/presence.go:117`. If the sole worker’s lease has expired and the sweep has not run, a send commits a delivery to that worker. The contract calls for `role_vacant`. Filter role recipients by liveness at the send time. Cover the unswept worker in the role-send test and preserve direct session-addressed mail.

2. **Blocker / plausible — A returning lead can publish a stall that ended at lapse.** `internal/manager/publish.go:124` checks retained alerts on lead arrival. Suppose `inactive` or `not_begun` fired while there was no lead. The worker’s lease then expires, and the lead returns before the worker is swept. `internal/messaging/inactive.go:170` still sees a stored-live worker, and the `inactive` publication guard at `internal/manager/publish.go:155` checks only `leased`. Either stale alert can become a permanent message. Check the holder’s effective state at lead-arrival time before publishing these retained alerts. Cover that ordering with a held-sweep regression.

3. **Should-fix / plausible — The operator can see a false stalled-pending group.** `internal/messaging/pending.go:38` reads the stored recipient. If a worker has an old pending delivery, `controller.status` immediately after lease expiry can still list it under `stalled_pending`, while the roster already shows it away. Use the status observation time to judge recipient liveness, keeping the delivery-age cutoff separate.

**Reviewer Guidance**

- **Operator roster — confirmed.** The lead sees `lease_expired` first with away detail. The operator HTTP and CLI projection includes only the away worker beside a live peer. The CLI still rejects `eligible` and `excluded`.
- **Forced cancel — confirmed.** `work-force-cancel-away` begins the claim, advances past the worker’s lease without sweeping, withdraws the leased delivery with `external_effect=unknown`, and verifies the stored worker state, lease deadline and incarnation after shutdown.
- **Lapse and return — finding 2.** Once the lapse is applied, both clocks stop and the active stalls clear. Return re-arms both without changing `LastActivityAt`. `TestInactiveBaselineIsTheLaterOfActivityAndReturn` covers both orderings required by D-2.
- **T025 reader sweep — findings 1 and 3.** Program fan-out and policy notices check the lease deadline. Lead and evidence guards remain intact. A bound away hosted seat blocks disable. Slot accounting still uses `occupiedSlots` and `seatSlot`, and the three protected join/start files are untouched.
- **Owned-file boundary — confirmed.** Coordination `status.events.jsonl:146` records the out-of-map edits. The four production line deltas exactly match the cap increases: contract +1, membership +11, messaging +85 and roster +52. The slice-4b pin matches the edited marker file.
- **Two-round cap — confirmed.** This is round 1 of 2.
- **Orchestrator ruling — confirmed.** `work-force-cancel` passes step 7. Step 8 exercises WP08’s continuity join from away, so its marker is accurate.
- **T022 deviation — confirmed.** `surfaces.md:1844` fixes the `not_begun` alert episode at `claim_epoch + 1`. Clearing the stall closes its publication guard. Return advances `episode_seq`, preserving the required `assignee_gone` episode 2. The unswept publication defect in finding 2 occurs before `HoldAway` runs.

The findings are source traces. No writable scratch `GOCACHE`/`GOTMPDIR` was available. I verified the saved red tests, green package and tagged runs, gates, and vector audit. Four diagnostic rows passed with the WP06 note masked. The other two also substituted an in-place return for WP08’s continuity join.

## reviewer-renata on Claude Opus 5.5
Reviewer: Claude Opus 5.5 (reviewer-renata profile), effort default, 2026-12-22
VERDICT: APPROVE

Subject: 3b906ff8 (31 paths) on lane-e. I read it without changing anything. I reran these myself with a scratch GOCACHE, GOTMPDIR and TMPDIR: `go test -count=1` on messaging, roster, membership, cli, manager, buildgate and contracttest/gates, all ok. install is ok except TestInstallChecksLocationsFirst, which fails with "a required program is missing". That is my sandbox, and the test is not in the diff. TestSizeGate measures contract 1417, membership 5875, messaging 3763 and roster 413, each exactly equal to its new cap. gofmt -l and go vet are clean. I did not rerun vectorgate. I relied on the implementer's runs in fix225/missionB/WP05 (masked2-run1: product failures 0; marker-audit-final: nothing failing still names WP05; validate errors=0).

No blockers and no should-fix findings.

Findings (most severe first)

1. note, plausible. internal/messaging/stall.go:103-131 with inactive.go:137-151. A not_begun alert queued before the lapse and never published is not deleted; it is reused. For not_begun the episode is `claim_epoch + 1` (stall.go:195; surfaces.md:1845), and neither the lapse nor the return changes it. Clearing the stall closes the record while the session is away: WorkStallState needs a live assignee and a recorded stall, and HoldReturn's NoteAssigneeReturn clears the stall again. Scenario: the not_begun stall fires with no lead, the assignee lapses, then returns. At return + window a new not_begun stall makes the old record current again, and that record is what publishes. It is still exactly one alert per (rule, delivery, episode), which is what work-not-begun-return asserts, but the record was created before the lapse. Fix: none needed. Keep the commit's explanation in the hand-in.

2. note, rare (doc). docs/design/slice-1-contracts/surfaces.md:1840-1851 lists what increments episode_seq (begin, defer, related progress, assignee return) and does not name the lapse. HoldAway bumps it for an active inactive stall (stall.go:123-124). That bump is needed: an inactive record stays open while the claim is leased at the same episode_seq, so without it the alert would not close (surfaces.md:1874-1877). Fix: a one-line wording follow-up for WP01 or the doc owner. No code change.

3. note, rare. There is no Go test for a pending work.begin by the holder after a return (T025 row 1, "test the post-return begin"). work.go:168-188 is unchanged, and once the session is back its caller row is live, so the risk is low. Posture rule 2 also discourages extra tests. Fix: point at work-stalled-resume (the stalled resume) in the hand-in, or accept as is.

4. note, rare. membership/seats.go:316 builds the hosted row from stored state, so a session that is overdue but not yet swept reads as Live, not Away. Either way hosted disable is blocked, so this is safe. No action.

Correctness checks, in the brief's priority order
- No fan-out or notice goes to an away session. ProgramHolders and MarkStale skip it (TestAwaySessionGetsNoFanOutOrNotice), program_access refuses it, and PendingBefore does not group it. confirmed.
- Clocks pause at the lapse and re-arm on return, never at a stale deadline. lapse calls HoldAway only in write mode (expiry.go:168), so check-only EffectiveSession has no side effects. comeBack writes returned_at before HoldReturn (expiry.go:285 then :296), so armInactive sees the new baseline. applyInactive recomputes from max(activity, returned_at). not_begun application still needs a live assignee (stall.go:283-285). confirmed.
- Eligibility and targets use effective state: assign (work.go:74), forced cancel (cancel.go:73) and roster candidates (roster.go:155-170) all read EffectiveSession at c.Now and write nothing. Forced cancel's `!liveSession` accepts exactly away, gone, left or retired, the four non-live values in the state enum (shapes.go:130). confirmed.

Reviewer Guidance
- Round-3 fix 2 (operator away projection, CLI accepts it): confirmed. roster.go:177-193 serves it and omits it when empty. The CLI check (cli/shapes.go:73-78) still rejects only eligible and excluded. TestOperatorRosterAwayProjection covers it, and roster-away and roster-away-seated are unmarked.
- Force-cancel note (leased delivery, overdue unswept target, lease unchanged): confirmed. TestLeadRequestsJudgeTheEffectiveTarget asserts the session row is unchanged, and work-force-cancel-away is unmarked.
- The lapse ends an active inactive stall and closes unpublished episodes; return re-arms from the return-time baseline without writing work progress: confirmed (TestHoldAway..., TestHoldReturn..., TestInactiveBaseline...). See findings 1 and 2.
- T025 table, row by row, and no loosened live(): confirmed. The only guard that changed is forced cancel, widened to away as D10/D109 require. liveSession and live() are unchanged. The hosted row and checkDisable block on Away. Finding 3 covers the missing begin test.
- Owned-file boundary and add-history: confirmed. Each out-of-map path is named in the commit with a reason, and the WP05 add-history note lists them. HostedSeat.Away is +1 in contract. The caps match the measured counts exactly. The slice4b pin follows the slice-4 marker removal. The test fixtures follow the two new interface methods.
- Two-round cap: this is round 1.
- D-2 baseline: confirmed (inactive.go:14-26, with TestInactiveBaselineIsTheLaterOfActivityAndReturn covering both orders).
- Slot counting reuse, with seat_join.go, seat_start.go and join.go untouched: confirmed, none of them is in the diff.
- Red-then-green: confirmed (red-messaging, red-roster, red-membership, red-install all fail on the named tests).
- Ruling (work-force-cancel re-marked for WP08): confirmed. masked-run1 shows step 8 returning 409 on a continuity join from away, which is WP08's work.
- Deviation (no episode bump when a not_begun stall is cleared at the lapse): consistent with the contract, not a defect. surfaces.md fixes not_begun's episode at claim_epoch + 1 and keeps its record closed while the assignee is not current. episode_seq numbers assignee_gone, so a bump at the lapse would shift it away from the episode 2 that work-assignee-gone expects. See finding 1 for what is left.
