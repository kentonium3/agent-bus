---
affected_files: []
cycle_number: 1
mission_slug: harness-logical-time-01MAKR1A
reproduction_command:
reviewed_at: '2026-12-24T11:23:06Z'
reviewer_agent: claude:claude-fable-5-2:reviewer-renata
wp_id: WP01
---

# WP01 review, round 1: changes requested

Reviewer: reviewer-renata on claude-fable-5-2, 2026-12-24. Builder: Opus. Reviewed commit 960cac6f against a68f048c.

One finding blocks. The rest of the package holds up; see the end.

## Issue 1 (blocking): four kinds of random ID get no name and are not reported

**Where:** `internal/contracttest/run/record.go:950` (`exactPattern`), `:955` (`idKinds`), `:1110-1130` (`run`).

**What:** The ID pattern is `[acdjlmoprs]-[0-9a-z]{26}`. The product also makes IDs with two letters: `cm-` (`internal/manager/commitments.go:363`), `wt-` (`manager/waits.go:408`), `os-` (`manager/steps.go:44`), `cp-` (`messaging/capacity.go:74`). These fall through to `run()`. They are lower case, so `run()` neither names them nor reports them.

**Requirement broken:** T003: random IDs get `kind:number`, and "an unknown random-looking value stays visible and is reported". Contract `comparison.md`: "Random IDs and credentials get typed one-to-one names."

**How often:** In the builder's full-slice recording: 3,182 occurrences (cm 2,066, wt 1,002, os 87, cp 27) in 16 + 7 + 9 + 2 vector files. None is in `unresolved`. `commitment-away` is one of the 20 long-jump vectors.

**Failing case, shown by a run:** I recorded `commitment-away` twice with the unchanged commit (`--record DIR --only commitment-away`, both passed, both `complete`). The two recordings differ in more than the ID text:

- `cm-35co…` against `cm-du8f…` in step requests, queries, answers and store records;
- store records change places, because the list is sorted by the rendered text and the raw ID is part of it. Position 30 of `manager/commitments` holds a different commitment in each run, so `revision` reads 5 against 9 and `target` 6 against 5. These look like real differences and are only order;
- `<message:1>` against `<message:6>` for the two `commitment_quiet` alerts of one commit. Part of this is the product's own tie (WP02 must treat it), but without a name for the commitment it cannot be told apart from a real exchange.

`commitment-restart` shows the same with `cm-` and `os-`.

For a vector that batches, a difference between the two reference runs is not excused. So `commitment-away` cannot be proven equal as recorded, or it needs a noise rule over whole fields, which would hide a wrong commitment.

**Fix:** Name these IDs like the others (`commitment`, `wait`, `operator_step`, `capacity`, or the prefix itself), add the kinds to `namePattern`, and report any other `letters-26 characters` value that is not stated in a contract file. Add a test that fails when the product gains a new ID prefix, like `TestRecorderKnowsEveryStoreFamily` does for families. Then record `commitment-away` twice and show that only the tie of the two alerts is left.

## Not blocking

1. **Beats have only a count.** `record.go:381` writes `beats` for a jump. The controller log has no actor (`operation`, `status`, `code` only). A refresh beat of the wrong actor is visible in the receipt (`last_change.actor`) and in the lease. I checked this with two harness mutants on `work-stalled-resume`: last refresh missing, and one refresh sent with the lead's credential. Both show in the recording (receipt count 3,243 to 3,242, a receipt with actor `<session:1>`, lease deadline, one log line less). But a read-only beat leaves no receipt. A list per jump (actor, time, refresh or read, status) would cost a few lines and make "actors swapped" visible directly. Tell WP02 and WP06.
2. **`timing.go:207-213`:** the `pause` wrapper also runs with recording off. It adds two clock reads per pause. No wait changes, but it is more than "one comparison". Put it behind `x.record != nil`.
3. **`record.go:256-258`:** the step's `bearer` is looked up from the variable again. It is what the step meant to send, not what was sent. Say so in `limits`, or take it from the request.
4. **`record.go:723-729`:** `record.key[0].(string)` panics if a key layout changes. A problem line would be better than a crashed run.
5. **Times of records written by early fixture steps** differ by 1 to 4 ms between two runs (`updated_at` 59 against 61). This is not the recorder. WP02 needs a rule for it.

## Could be removed without losing a check

- The `;query` name form (`record.go:939`): no occurrence in 422 recordings.
- The `<port:…>` names (`record.go:327-329`): no occurrence.
- The wait written at step end for wall-clock steps (`record.go:286-291`): all 422 vectors ran on the logical clock.

That is about 20 lines. The rest of the namer carries the one-to-one rule and is used: every receipt scope kind, `intent`, `effect`, `batch`, `attempt`, `opaque`, `uuid` and `#2` names all occur.

## What held up

- Nested steps, inline schedules, each controller start and stop, the store after a failed vector and at the end are recorded. A failing vector still gives `complete: true` with its store.
- A gap makes the recording incomplete and the run exit 1.
- No raw credential in 163 MB of recordings (scan for long mixed tokens and for secret-like member names).
- Recording off and on give the same 13,622 step results and 422 vector results (builder's logs, compared again).
- `--only` needs `--record`; neither goes with `--result-file`; the notice is printed.
- Out-of-map edit in `timing.go` (owned by WP06): 14 lines, no change to a request or wait. WP06 must keep the named result in `advance` and the wait hook.
- `go test -race`: `TestStubUnknownRoute` fails the same way on the base (a one-second limit, no data race). The recorder tests are clean under `-race`.
- Hygiene's two missing paths are `status.events.jsonl` and `status.json` of this mission, which the lane worktree does not check out.
