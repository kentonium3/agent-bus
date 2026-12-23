---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-22T14:54:33Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP10
---

# WP10 review round 1 (combined)

Reviewers: Codex gpt-6.2-astra, effort high: REJECT (2 blockers, 5 should-fix). reviewer-renata on Claude Sonnet 5.5: APPROVE (3 should-fix, 4 notes). The builder was Claude Opus 5.5 (Fable limit), so neither reviewer is the build's model. Round 2 builder: Claude Fable 5.2.

Orchestrator ruling: REJECT for one round (the last). Fix all of the following.
1. (Codex 1, blocker) .github/workflows/ci.yml:409,416: the slice-4 exact pass count becomes 85 (roster-away-seated added). Check every other slice's exact count in ci.yml against this mission's vector additions.
2. (Codex 2 + renata 4, blocker) Make the M-1 handoff runnable as written: --trust-root-file with the scratch controller's certificate; dedicated XDG_CONFIG_HOME and XDG_STATE_HOME for the lead, seat and wake processes, so install configure never rewrites the live client.json; the scratch project creation and enrolment steps; cleanup scoped to those directories only. Scratch root, hat and port; never the live root.
3. (Codex 3 + renata 1 + lead ruling m-oxnb97be7bnymzmg9wfr97hwbr) Every retained and open alert publishes in a deterministic order, sorted once on the shared publish path, not per kind, preserving the existing request-before-commitment precedence. Within that: rule, then the alert's own time (away.since for away notes, raised time for stalls, the ladder time for commitments, the step time for absence), then subject id. Cover publishOpen, the retained commitment alerts (ladder.go publishRetained) and absence steps if they publish to a lead. One test red on random order across at least two families; keep the away test. Re-derive join-resume-retired-past-window's expected order from the new rule (renata note 2: make sure the order doesn't depend on a tie).
4. (Codex 4) docs/concepts.md:58, the e-a-sessions-life.svg footer and rollout-notes.md:10,16 must not promise fresh enrolment too broadly: a revoked base needs credential recovery; an away or gone join with a held conversation gets state_conflict; the free-slot check applies to rule retirement. Trace each sentence to resume.go and the vectors.
5. (Codex 5) The skill no-rule test must also reject a sentence that states a bus decision without a duration, for example "Resume only if the role slot and conversation are free." Red first.
6. (Codex 6 + renata 5) The diagram adds the confirmed stop from live or away straight to gone, and removal and leave from every state they apply to (expiry.go:199, remove.go:87).
7. (Codex 7 + renata 8) contract-tests.md:173,415: replace both "expected red until WP04 and WP09" markers with "Rehearsal only, pending harness:rule_sweep_hold."
8. (renata 3) skill shared.md:65: "while it is away, your next bus call continues the same session" (true only before the hold ends).
9. (renata 6) Quickstart row 9 vector ids: alert-session-away-retained, alert-session-away-lead-own, alert-session-away-restart.
10. known-limitations.md: correct the ordering line to the new rule, and add the slice-4 environment note (renata 7) for the PR body.

## Codex gpt-6.2-astra, effort high
Reviewer: gpt-6.2-astra, effort high, 2026-12-22  
VERDICT: REJECT

**Findings — round 1 of 2**

1. **Blocker · likely.** Slice-4 CI requires exactly 84 passes, but the mission added `roster-away-seated` and now selects 85 vectors. Even a fully green run will fail the count check. Linux recorded 75 passes and 10 failures. `ho-uncertain` subsequently passed three times. The other nine lacked the pinned base binary or hosted helpers. Update the candidate count to 85 and rerun with the CI fixtures. `.github/workflows/ci.yml:409,416`, `build/run1/vectorgate-slice4.txt:11,73,88`, `build/rerun-ho-uncertain.txt:1`.
2. **Blocker · likely.** M-1’s MacBook setup omits mandatory `--trust-root-file`. Supplying it still leaves the live client exposed: `install configure` rewrites the active `client.json`, regardless of the new hat. Specify the scratch controller’s certificate and dedicated `XDG_CONFIG_HOME` and `XDG_STATE_HOME` for the lead, seat and wake processes. Scope cleanup to those directories. `build/m1-lid-close-handoff.md:23,54`, `internal/install/configure.go:27,53,139`, `internal/platform/client_paths.go:13`.
3. **Should-fix · likely.** Away-only sorting leaves a user-visible gap in the lead ruling. Two open `delivery_stalled` alerts compare equal in `publishOpen`, so their random delivery IDs decide inbox order even when raised at different times. Retained commitment alerts likewise publish in random commitment-ID order. Publication assigns the visible message sequence. Define the non-away ordering at publication, preserving the existing request-before-commitment precedence. `internal/manager/publish.go:127`, `internal/manager/alerts.go:68`, `internal/manager/ladder.go:192,206`, `internal/messaging/messages.go:228`.
4. **Should-fix · likely.** The concepts, diagram footer and rollout promise fresh enrolment too broadly. A revoked base requires credential recovery. An away or gone join with a held conversation returns `state_conflict`. The free-role-slot check applies specifically to rule retirement. `docs/concepts.md:58`, `docs/diagrams/e-a-sessions-life.svg:59`, `build/rollout-notes.md:10,16`, `internal/membership/resume.go:20,36,47,57`.
5. **Should-fix · plausible.** The skill assertion rejects durations and field names, but accepts “Resume only if the role slot and conversation are free.” That puts a bus decision back into the skill. Cover this concrete regression. `internal/cli/agent_instructions_test.go:83`, `build/red-T042-no-rule.txt:2`.
6. **Should-fix · plausible.** The diagram omits confirmed stop from live or away directly to gone, and shows removal only from rule retirement. Both shortcuts matter when a lead acts before the hold expires. `docs/diagrams/e-a-sessions-life.svg:44,49`, `internal/membership/expiry.go:199`, `internal/membership/remove.go:87`.
7. **Should-fix · likely.** Replace both obsolete “expected red until WP04 and WP09” markers with “Rehearsal only, pending `harness:rule_sweep_hold`.” Neither row executed. `contract-tests.md:173,415`, `build/rehearsal-rows.json:1`.

**Merge review.** Both-parent comparisons of all five merges found no lost clauses or invented behavior. `407e1711` was clean. The four later resolutions preserved the applicable marker, cap, D109 and pin edits. `2b32b665` removed only the stale `work-force-cancel` marker (`contract-tests.md:256`).

**Numbered checks**

1. **Partial.** The eight fixed IDs make the old key order reliably red. The test also checks the equal-time pair. Other families remain unordered by event time. `internal/manager/publish_test.go:443`, `build/red-publish-order.txt:2`.
2. **Pass.** The read asserts exactly three episode-1 notes in old-lead, reviewer, worker order, pins recipients and response scope to `lead.session2`, and uses no wildcard or ignore. `vectors/join.json:19053,19194,19220`.
3. **Partial.** Exactly one away line and one resume line. README and concepts link issue 296 as future configuration and grant no past-window approval. Findings 4–5 apply. `shared.md:65,67`, `README.md:95`, `docs/concepts.md:57`.
4. **Partial.** Lapse, in-place return, hold expiry, rule retirement and continuity join are drawn. Findings 4 and 6 apply. `e-a-sessions-life.svg:39,54`.
5. **Pass.** The active `inactive` stall lapse is explicit. The dated D109 sentence and recomputed pins match. `surfaces.md:1851`, `freeze.md:352`, `freeze-rows.txt:238`.
6. **Pass.** All 26 rows have owners and recorded results. Spot checks included 5, 11b, 18, 19, 22 and 23. Three-platform runtime CI remains pending. `build/quickstart-go-tests.txt:3–13`, `build/quickstart-checklist.md:34`.
7. **Partial.** M-1 names a scratch bus but fails finding 2. The rollout records mission C’s join, returned enrol command, format 6 and issue 257 status. `build/rollout-notes.md:29–36`.
8. **Change both markers.** WP02’s harness dependency remains. Finding 7 gives the replacement.
9. **Pass.** All ten mission-touched caps equal independently measured counts. Manager is exactly 1,938, up 11. `internal/buildgate/gates_test.go:39`.

## reviewer-renata on Claude Sonnet 5.5
Reviewer: Claude Sonnet 5.5 (reviewer-renata profile), effort default, 2026-12-22

VERDICT: APPROVE

Scope: cef5dbea, 2b32b665, and merges 407e1711, adfd514a, 88f3d97a, 9baf143b, 630805b6 in lane-j. I ran (scratch caches, nice 19, -p 16) TestSizeGate, the gates and buildgate packages, TestRetainedAwayNotesPublishBySinceThenSession and the agent-instruction tests: all pass. `git status --porcelain` is empty.

Findings (none blocks)

1. should-fix, plausible: the lead ruling is met only for away notes. `publishOpen` (internal/manager/publish.go:125-133) gives every non-away alert the rank "", and the stable sort leaves scan order. Work-stall alerts (key rule/delivery id/episode), commitment ladder alerts (`publishRetained`, ladder.go:198-222, key project/commitment id) and absence steps (absence.go:125-143) still publish in random-id order when a lead arrives. Cheap closing options: (a) sort stall alerts by RaisedAt then Subject in the same comparator, or (b) record the narrower reading of the ruling in the PR body. No current vector makes more than one such alert visible, so this is not a failing gate today. known-limitations.md names only the ladder alerts. Its closing phrase "Only the work and away alerts in publishOpen are now ordered" is wrong: work alerts are not ordered by the change.
2. note, plausible: the expected order in join-resume-retired-past-window (lead, reviewer, worker) depends on distinct `since` instants. If two lapses ever shared an instant, the tie-break would give lead, worker, reviewer (ids ...20, ...23, ...26) and the vector would fail. The builder's 8 of 8 passes with virtual time show the instants are distinct, so this is only a fragility.
3. should-fix, plausible: shared.md:65 says "your next bus call continues the same session". That is false once the hold has ended (the session is gone and needs `session join`). It also reads as a condition the bus decides. Line 67 covers the failing case, so the harm is small. Wording such as "while it is away, your next bus call continues the same session" would be accurate. The no-rule test regex (agent_instructions_test.go:81) misses spelled-out or approximate durations ("three days", "a week"). It is red against the two real offending lines, which is enough (rare).
4. should-fix, plausible: the M-1 handoff is not runnable as written. It omits `--trust-root-file` for `install configure` on the MacBook (the scratch controller creates its own CA; README.md:117 and deployment.md show it). It also omits creating the scratch project and enrolling the lead and the seat. The isolation rules themselves are correct.
5. note, rare: the diagram (e-a-sessions-life.svg) omits the confirmed-stop route from live straight to gone, and leave from away and gone (state-machines.md:78-95). The concepts table does say "stopped for certain". It is a simplification, not an error.
6. note, rare: quickstart row 9 writes the ids as `alert-session-away-note`, `-retained`, `-lead-own`, `-restart`. The real ids are alert-session-away-retained, -lead-own and -restart.
7. note: slice-4 vectorgate in run1 shows 10 product failures. Nine need AGENT_BUS_4C_BASE_BIN or absolute helper paths (environment). ho-uncertain passed on rerun (rerun-ho-uncertain.txt). These are unrelated to WP10, but the PR body should say so.

Checks

1. Ordering: gap for non-away alerts (finding 1). The away-note test is reliably red on the old order: the old run shows ascending key order against the wanted 8,7,...,3,1,2. The tie is covered. The fixed-width `since` string is safe because FormatTime is canonical UTC milliseconds.
2. Exact: sub-step 19 names three items with exact bodies and templates; there is no ignore, wildcard or "any" in the vector. Step 20 vars and bind hold the original point: the new session (lead.session2) answers and the newer entry is kept. The old binary failed it.
3. Skill: one away line (shared.md:65) and one resume line (:67), with no duration. The no-rule test is red on 72 hours and 7 days (red-T042-no-rule.txt). Docs: durations appear only as "a constant ..., which issue 296 makes an admin setting"; links are not bare; no claim of a current admin setting; "No approval extends the window" matches the D109 text. Every concepts and README statement traces to D109, state-machines.md or a vector. The one soft spot is shared.md:65 (finding 3).
4. Diagram matches the merged states and the main transitions (finding 5).
5. surfaces.md names the lapse that ends an active inactive stall. The D109 WP10 sentence is dated and the pin is refreshed. The gates tests pass.
6. Spot-checked rows 1, 4, 11a, 14, 20, 21, 22, 23: every vector and test named exists (grep) and the run shows a result. Only finding 6 differs.
7. The handoff uses a scratch root, hat and port, and never the live root. It is not runnable as written (finding 4). rollout-notes.md covers the mission C seam (join entry point, session_retired command, format 5 to 6, C-002) and C-006 (#257 open).
8. The wording "when run: expected red until WP04 and WP09" is stale now that both are merged. The rows are pending (harness:rule_sweep_hold) and cannot run, so nothing shows they are green. Suggested wording is "rehearsal only; cannot run in CI; status unverified". Fine to leave for the PR, since the audit passes.
9. Caps: manager is 1938 and TestSizeGate prints measured equal to limit for every touched component (contract 1438, storage 3680, membership 6099, messaging 3809, roster 413, manager 1938, status 1738, api 2226, cli 8176, wake 2634). Untouched components (platform, identity, governance, service) keep their base slack. The merge resolutions keep both sides. In each merge the result differs from either parent only in the caps and markers; the freeze.md D109 sentences stay in WP order; the pins match the gates test.
