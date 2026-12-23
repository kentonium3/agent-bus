---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-22T10:01:33Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP06
---

# WP06 review round 1 (combined)

Orchestrator ruling: REJECT for one short round. Codex should-fix 1 is taken: it is the request-id assertion carried from WP02's review, so the paired alerts at held_until must be asserted by request id against messaging/messages. reviewer-renata note 1 widens the known-limitation line. Note 3 (duplicate Implementer line) is fixed in the round-2 commit message. Codex note 2 (WP05 alongside WP08 on two markers) is resolved at consolidation. Codex note 3 and renata notes 2 and 4 need no change. Codex signed itself 'GPT-6, effort unreported'; the run was gpt-6.2-astra at effort high (exact command in the orchestrator's notes).

## Codex gpt-6.2-astra, effort high
Reviewer: Codex (GPT-6), effort setting unreported, 2026-12-22  
VERDICT: REJECT

1. **Should-fix · plausible.** The WP02 request-ID gap remains. `TestStalledCommittingRefusalAndRollback` checks one synthetic `delivery_stalled` event. The `work-assignee-gone` vector still passes if the two alerts published at `held_until` carry each other’s request IDs. Its inbox reads ignore both items, and its store checks inspect `manager/alerts`, which does not store the request ID. Add two order-independent counts against `messaging/messages` for episode 1: `(delivery_stalled, d.held, m.held)` and `(assignee_gone, d.r, m.r)`. The existing nested store filter supports this. `internal/manager/alerts_test.go:129`, `vectors/work-stall.json:2474,3873,3925`, `vectors/commitment-ladder.json:9183`.
2. **Note · plausible.** Two markers still name WP05 alongside WP08. Both scratch vectors pass when only the continuity join is omitted. WP05’s parallel commit `3b906ff8` already drops its attribution. Keep WP08 as the remaining owner when reconciling `contract-tests.md:261,779`.
3. **Note · rare.** A valid lead conversation reference beginning with `--` makes the rendered inspection command fail CLI parsing. `schemas/common.schema.json:34`, `internal/messaging/messages.go:303`, `internal/cli/grammar.go:67`.

**Checked properties**

- **One note per episode and restart.** The lapse increments the episode. Replaying the lapse while away cannot increment it again. The durable tuple deduplicates creation, and a lapse after return gets a new tuple. The restart vector checks the published note survives exactly once. `internal/membership/expiry.go:139,159`, `internal/manager/alerts.go:158`, `vectors/session-away.json:547,1642`.
- **Atomicity and retention.** Lapse and note share the transaction. Publication rereads the record, skips a committed message ID, and writes the message and its ID together. A commit-hook failure rolls back the writes, leaving the transition retryable. A retained note publishes after the worker returns. `internal/membership/expiry.go:192`, `internal/manager/publish.go:31,42,85,126`, `internal/storage/hooks.go:34`.
- **Lead’s own lapse.** Membership checks one departure through hold end. Manager checks one absence across restart, delivery of the lead’s own note on return, and a fresh absence on the next lapse. `internal/membership/expiry_test.go:134`, `internal/manager/publish_test.go:408,412,416`.
- **Request IDs.** Queued and retained single-alert tests check the ID. Finding 1 covers the missing paired assertion. `internal/manager/publish_test.go:77`.
- **Markers.** All four `alert-session-away-*` vectors and `lx-away-restart` passed for their intended behavior. Eight remaining attributions match their dependencies. Finding 2 covers the other two. Saved slice-1 results show 352 passes, 46 marked failures, zero harness gaps. `vg-final2/vectorgate-slice1.txt:246,323,400`. I inspected saved runs without rerunning tests.
- **Caps.** Independently recounted exactly 1428 contract, 5879 membership, 3693 messaging, and 1864 manager lines. `internal/buildgate/gates_test.go:31,36,37,39`.

**Implementer deviations**

- `membership/expiry.go:59,192` and its call-site test implement the D-5 seam. Existing wiring supplies manager. Deferring the compile-time assertion to WP07 is reasonable. `internal/api/wire.go:121`.
- `internal/core/types.go:151` supplies the session subject required by the frozen event shape.
- `absence.go` needed no edit. The membership and manager tests cover the two sides of T029.
- `vectors/work.json:2867` keeps the reviewer live while the holder lapses.
- `vectors/work-stall.json:1923,5888` keeps the reviewer live and preserves the paired gone-path alarms.
- `vectors/work-defer.json:540` keeps an incidental worker live through the defer check.
- `internal/api/reset_integration_test.go:236` checks both the retained note and the original stall alert.
- `freeze.md:352` records the fixture changes. Both refreshed digest pins independently match. `freeze-rows.txt:238`, `frozen-superseded-d109.txt:30`.

## reviewer-renata on Claude Opus 5.5
Reviewer: Claude Opus 5.5 (reviewer-renata profile), effort default, 2026-12-22

VERDICT: APPROVE

Scope: 34e82350 on 3659894e (lane-f). I ran `go test -count=1` with a scratch cache on gates, manager, membership, messaging, buildgate and api: all ok, and TestSizeGate -v shows exact counts. I did not run vectorgate; I read vg-final2, red/ and trace/. `git status --porcelain` is empty afterwards.

Findings

1. Note, rare. A lazy lapse in a request path picks its recipient at `since` (internal/manager/publish.go:62). A lead that joined after the deadline but before the lapse was applied therefore gets the note only at the next lead arrival or restart. This is consistent with the contract ("live lead at the lapse") and the stall path, and nothing is lost. Widen the known-limitation line, which names only the sweep variant.
2. Note, rare. A PublishAlert error in the `publishOpen` session_away branch (publish.go:126-133) aborts the lead's arrival or startup transaction. The only causes are a missing recipient or a nil `away` (messages.go:294-296), and the shape check (alerts.go:45) and the callers rule both out. No action.
3. Note, likely, cosmetic. The commit names "Implementer: Claude Fable 5.2." twice and has a `Co-Authored-By: Claude Opus 5.5` trailer. Confirm the attribution is intended.
4. Note, plausible. I could not see the add-history notes for the out-of-map edits: the event log is not in the lane, and I may not run spec-kitty. The lead should confirm them.

Checked properties

- One note per episode: PASS. A repeat is a no-op (alerts.go:158-160), and the key includes `away_episode`, incremented at expiry.go:159. A second lapse while away cannot happen, because the away state's only deadline is away_hold (expiry.go:103-107). A return and a new lapse create a new record. Restart: only `Message == nil` records are published, and catch-up skips session_lease. Rollback: the record and the queue (tx scratch plus OnCommitting) roll back together, and the replayed lapse recreates the note.
- Same transaction, idempotent publication: PASS. The call is at expiry.go:187-195 and is dated from the lease deadline, not tx.Now() (TestLapseOpensTheAwayNoteAtTheLeaseDeadline). publishQueued re-reads the record and skips `Message != nil` (publish.go:42).
- Lead's own lapse: PASS. The note is retained (the lead is not live at its own deadline) and published by comeBack's LeadArrived, which ends the single absence. The hold's end reports no departure (expiry.go:216-217). TestAwayLeadOpensOneAbsenceAndGetsItsOwnNote covers it.
- Request id asserted: PASS (alerts_test.go:125-129). Leaving the either-order `held_until` pair unbound is justified.
- Markers: PASS. The five removed markers pass in vg-final2 and failed at the note steps in red/. The drop-join traces show the WP06 steps of lead-absent, work-inactive and work-lead-rejoin-alert passing. commitment-quiet's remaining failure is an extra `commitment_quiet` with `owner_unreachable`, which is WP07's pause, with the away note present. The commitment-restart trace failure at step 33 is a side effect of the trace's refresh-for-join substitution.
- Caps exact: PASS. contract 1428, membership 5879, messaging 3693 and manager 1864 are measured equal, each with its delta and file.
- Shapes and text: PASS. The runtime shape matches surfaces.md K-5. The subject and body are verbatim from surfaces.md:1859. The command uses the receiving lead's conversation and sits alone on the last line, and a seatless session shows `none`.
- expiry.go holds only the interface and the call site (D-5): PASS.

Implementer deviations

- core/types.go AlertEvent.Session/Away and AwayNote: needed, because WP03 did not add them. Accepted.
- Heartbeat edits keep the reviewer live in work-stalled-resume, work-assignee-gone and work-away-no-alarm, and worker3 live in work-defer. They preserve intent. Those sessions' lapses were incidental: heartbeats were stopped to quiet the clock jumps, or never started. Before D109 their lapse raised nothing the lead could read, and no later step asserts their state. Work and alarm assertions are unchanged. The extra note is correct new behaviour, not a masked regression. The freeze note and pin are refreshed, and the gates pass. Accepted.
- reset_integration_test.go: the retained note now reaches the old lead first, which the contract requires. Accepted.
- The compile-time AwayNotes assertion is deferred to WP07, which owns wire.go per D-5. Accepted.
- No absence.go change: correct. Accepted.
