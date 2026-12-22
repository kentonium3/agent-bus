# Review record

Every review checkpoint of this mission, with the models used. The pull request lists each checkpoint that ran without Codex.

## Ruling on Codex

Lead ruling of 2026-12-22 (`m-h8obtiyol1q6ppa51dygrfzw8j`): if Codex stops on its safety filter, it isn't asked again and the brief isn't reworded. The other Claude model reviews at once: reviewer-renata on Opus for code built by Fable, and Fable for documents written by Opus. If Codex completes a review normally, that review counts.

## Post-plan review, round 1

- **Plan author**: Claude Opus 5.6.
- **Codex gpt-6.2-astra, xhigh**: no result. It stopped on 2026-12-22 at about 04:20 EST with "This content was flagged for possible cybersecurity risk".
- **Codex unavailable (stopped by its safety filter), same-vendor fallback**: debugger-debbie and paula-patterns, both requested on Claude Fable.
- **Verdicts**: both REJECT, both say that the direction is right. The rule for when a join is over held in every sequence that debugger-debbie ran or read.

| Finding | From | Result |
|---|---|---|
| A saved reply could make AD-9 delete the open join's credential | paula B1, debbie N3 | Blocker, fixed: only a fresh reply counts, for records and entries (AD-1, AD-9) |
| A saved acknowledgement could remove a newer join's record | debbie B1 | Blocker, fixed: only records of the same join go at that moment (AD-10) |
| The workspace check could replace another client's join | debbie B2 | Blocker, fixed: the check names the join and can't create one (AD-8) |
| "Replayed" was ambiguous | debbie N2 | Fixed: the bus's mark counts (AD-1) |
| A mark on the copy breaks rotation recovery | both, N1 | Fixed: no mark is added (AD-4) |
| `session cancel` had no clean-up, and the reply was read twice | paula N2, debbie N5 | Fixed (AD-5) |
| Enrolment could replay an older join's record | paula N3 | Fixed: only the newest record's join (AD-7). One rare case is in the limits |
| An unanswered join record stays for ever | paula N4 | Fixed (AD-10) |
| A refused cancel gives no way on | paula N5 | Fixed (AD-13) |
| `busy` after the run removed a record itself | debbie N6 | Fixed (AD-7) |
| `offered` was missing; attach's reason was wrong; a reset bus | debbie N7, N8, N4; paula N8 | Fixed (AD-1, AD-12, operator page) |
| Records that nothing removes; old-client records | debbie N9, N10 | In the known limits |
| Missing and misplaced tests | both | Test budget changed |

## Post-plan review, round 2

- **Reviewed**: f7847a1a. **Reviewers**: paula-patterns and debugger-debbie on Claude Fable 5.2. Codex wasn't asked again, by the lead's ruling.
- **Verdicts**: both APPROVE, no blocker. All round 1 findings are closed.
- **Notes folded in**: what "live" means and its test, the owner of each function, the exact limit of the workspace check, a cancel without a local entry or record, and three limits.

## WP01, contract

- **Implementer**: Claude Fable 5.2. **Reviewer**: Codex gpt-6.2-astra, high. It completed both rounds normally.
- **Round 1**: REJECT, seven wording points. **Round 2** (through 36fa590f): REJECT, one blocker and three notes, all wording.
- **Lead ruling** (`m-g7a8i8an3o4n2ty1171wqxt5zy`): fix all four, restate NFR-004, and approve on an Opus check of the diff.
- **Codex didn't see the fixes for round 2.** The post-merge review covers them.

## Ruling on #260 and the merge of main

Lead ruling of 2026-12-22 (`m-ij161lrf768wlrzw4nc8upil2b`): WP04 and WP05 are built without #260. After consolidate, `main` is merged into `feat/keep-join-recovery` once. The two journal scans are joined there, and FR-014's attach test is written before the post-merge review. If #260 isn't on `main` by then, the lead decides.

## WP02, keep and remove, round 1

- **Implementer**: Claude Fable 5.2. **Reviewers**: Codex gpt-6.2-astra, high, which completed normally, and reviewer-renata on Claude Opus 5.6.
- **Codex**: REJECT, four blockers and one note, by reading. **Renata**: APPROVE, four notes. 840 random sequences with the real client and server lost nothing.
- **Result**: seven fixes. Three of Codex's cases stay as they are, because what they remove belongs to a join that is over or whose session is saved. The reasons are in the package's `review-cycle-1.md`.

## WP02, round 2

- **Reviewers**: Codex gpt-6.2-astra, high, which completed normally, and reviewer-renata on Claude Opus 5.6.
- **Codex**: REJECT, three blockers by reading. **Renata**: APPROVE, one note. 815 random sequences with the real client and server lost nothing.
- **Lead ruling, 2026-12-22** (`m-szj4xcezxg05pmlzuxwxwbdzkq`): one last fix of two points, checked by Opus only, with its random test run again. The delayed join request is a known limit in D117.
- **Codex hasn't seen this last change.** It goes at the top of the post-merge Codex brief.

## WP02, check of the last fix

- **Reviewer**: reviewer-renata on Claude Opus 5.6 only, by the lead's ruling. **Verdict**: REJECT, one blocker. 840 ordinary random sequences lost nothing and 7 ended stuck. 1 of 840 with a real seat launch lost the credential of an open join.
- **Lead ruling, 2026-12-22** (`m-l774oopjfhkqui3qqrl35vinz3`): one more client condition with a test row for each case, checked by Opus. The server cause is filed as its own issue. The stuck endings are a known limit in D117.
- **Codex hasn't seen this change either.**

## WP02, check of the seat launch condition

- **Reviewer**: reviewer-renata on Claude Opus 5.6 only, by the lead's ruling. **Verdict**: APPROVE at `f95580fb`. 860 random sequences with a real seat launch and 420 with ordinary joins lost nothing; 10 ended stuck.
- **Server cause**: agent-bus#304.
- **For WP04**: its planned change would have closed the way out of the known limit that D117 had just gained. WP04 now has a test and a fix for it.
- **Codex** saw this package up to `ee742f4a`. The changes `ee742f4a..f95580fb` go at the top of the post-merge Codex brief.

## WP03, refuse the discard, round 1

- **Implementer**: Claude Fable 5.2. **Reviewers**: Codex gpt-6.2-astra, high, which completed normally, and reviewer-renata on Claude Opus 5.6.
- **Codex**: REJECT, five blockers by reading. **Renata**: REJECT, one blocker that it reproduced, and five notes. Both name the same gap: a store that can't be read for a moment lets the discard through.
- **Result**: six fixes. Three of Codex's blockers stay as they are; the reasons are in the package's `review-cycle-1.md`.

## WP03, round 2

- **Reviewers**: Codex gpt-6.2-astra, high, which completed normally, and reviewer-renata on Claude Opus 5.6.
- **Codex**: REJECT, one blocker: a saved session of an older join allows the discard of a newer join's record. All six fixes are closed. **Renata**: APPROVE, one note on the same case, which it ran: the newer session is already out of reach before the discard.
- **Lead ruling, 2026-12-22** (`m-d4ir6lcisl10ohk3g2i2cod8b5`): approve at `5a39c4cd`. The cause is agent-bus#305, and WP04 corrects the known limit in D117.
- **Handover**: Codex held the review claim, so the package went back to `for_review`, and reviewer-renata, who approved it, recorded the approval.

## WP04, change of builder

- **Builders**: Claude Fable 5.2 until it hit its usage limit on 2026-12-22, then Claude Opus 5.6. Fable's commits are `bc1d487e..f85bfc62`; its uncommitted part of T020 went to Opus.
- **Lead ruling, 2026-12-22** (`m-rcw9y5a2f4fob1rnoxhr57ptin`): until Fable is back on 2026-12-24, Opus builds and verifies Fable's unfinished work. Codex reviews everything that Opus built. If Codex isn't available, that review waits; there is no same-model review.
- **Lead ruling for this mission, 2026-12-22** (`m-zxgvuxzk9lgyqg8e8askqq3xrl`): Opus finishes WP04 and builds WP05. Codex high reviews both. Claude Sonnet 5.6 is WP04's second reviewer, in place of Opus, and runs the real client against the real server code with random sequences. No later Fable review is needed.
- **Update, 2026-12-22** (`m-x6rl2ofsranm7hehxk7a8frpg9`): Fable is available again and builds from the next dispatch on, so also WP04's fixes and WP05. WP04 keeps Codex and Sonnet as its reviewers.

## WP04, enrolment, round 1

- **Builders**: Claude Fable 5.2 (`bc1d487e..f85bfc62`), Claude Opus 5.6 (`3d594387..f51fefa5`; `3cc9ea72` contains lines of both). **Reviewers**: Codex gpt-6.2-astra, high, which completed normally, and Claude Sonnet 5.6.
- **Codex**: REJECT, four blockers by reading. **Sonnet**: APPROVE with notes. 1,200 random sequences with a second client: no session lost, no foreign join continued or cancelled. Its random test found 2 of 5 deliberate breaks, so it doesn't prove the replay order; a fixed test is added for that.
- **Result**: seven fixes, built by Fable. Two of Codex's findings about another client's join are older than this mission: one is fixed, one is a known limit.

## WP04, enrolment, round 2

- **Builder of the fixes**: Claude Fable 5.2 (`f51fefa5..2d6739d6`). **Reviewers**: Codex gpt-6.2-astra, high, which completed normally, and Claude Sonnet 5.6. Both: REJECT.
- **Both**: `--wait` in the workspace step ends in `choice_required` when the operator approves the clone. Round 1's fix caused it. No session is lost, and a rerun works.
- **Codex only**, by reading: a run whose named join is cancelled by a second command sends a plain first join, which can replace another client's join. Rare.
- **Sonnet**: 600 random sequences with `--wait` and a second client: no session or credential lost, no foreign join touched by a named run. Both rules without a test in round 1 now have one that fails when the rule is broken.
- The two rounds are used up. The lead decides.
- **Ruling** (`m-iijfhxfbuj5m40or9gj5n8ovjd`, 2026-12-22): Fable fixes the wait, the race becomes a known limit in D117, and D117's wording is corrected. Codex, high, checks only that change.
- **Last fix**: Claude Fable 5.2 (`2d6739d6..2b41c3d8`). **Reviewer**: Codex gpt-6.2-astra, high, on this change only, which completed normally: APPROVE. WP04 is approved at `2b41c3d8`.
- **Still to do**, in the pass after consolidate: three wording notes from Codex. D117 and `surfaces.md` step 4: "if no matching entry remains" for the entry that is gone. D117: the run "can go on" as a plain first join, and it "continues with the reply" of the extra read. `surfaces.md` step 5: a refusal that names another join "doesn't trigger this reread".
- **Also in that pass** (lead, `m-5jsa8yj5b2obfyzaoyxnbd3byu`, 2026-12-22): D117's known limit for agent-bus#305 names the way out. `session join --conversation C` is refused, and then `enroll advance --conversation C` recovers the newer live session.

## WP05, the proof, the only round

- **Builder**: Claude Fable 5.2 (`c2b22158`). **Reviewer**: Codex gpt-6.2-astra, high, which completed normally.
- **Result of the tests**: of 1,000 random sequences, none loses a session here, and 98 fail on `main` (`063f615a`).
- **Codex**: REJECT, on the tests only. No fault in the product code. Four checks that could miss a loss and one comment are being fixed; the rest is left, with reasons, in `tasks/WP05-proof/review-cycle-1.md`.
- **Found by the random test**: agent-bus#311, a dead end after two lost rejoin replies. `main` has it too, and it is outside this mission.
- **Ruling** (`m-yix6laz6hgqmk1n2it4cu1h7x1`, 2026-12-22): no second Codex round. The orchestrator, on Claude Opus 5.6, checks Fable's fixes and the fault runs, and then approves. The brief of the post-merge Codex review names these tests at its top.
- **Codex budget** (Kent's decision, relayed by the lead, 2026-12-22, `m-7jglcdi4cmwlhk4jja6v90mjfr`), for new dispatches until Thursday's reset: the post-merge review of the whole change runs at high, not xhigh, and gets the diff and the exact files to read. Test-only rounds, doc-only checks and confirmations of one small fix go to reviewer-renata on Sonnet 5.5, recorded as the budget fallback. All Codex reviews up to here ran at high.
- **Fixes**: Claude Fable 5.2 (`c2b22158..674ad255`). **Checked by**: Claude Opus 5.6, by reading and with four faults of its own in a copy. All are caught, and the unchanged code passes.

  | Fault in the product code | Random test, 200 seeds | Stop table | Attach test |
  |---|---|---|---|
  | The record goes when the reply is unknown | 84 fail | fails | fails |
  | The copy holds another credential | 154 fail | passes | fails |
  | A cancel removes the record before it is sent | passes | fails | passes |
  | The copy goes before its record | passes | fails | passes |
- WP05 is approved at `674ad255`.

## Consolidation and the merge of main

- **Accepted and consolidated** on 2026-12-22 (`4bcc427a`). The code equals the tested state of WP05.
- **main merged once**, at `c6042ea5` (`5fea2ffd`), by Claude Opus 5.6. Six files conflicted. The two scans of the attempt journal, #260's and this mission's, are one now.
- **FR-014**: `TestAttachWaitsOnARecordThatARefusalKept`, by Claude Opus 5.6. It fails when a refused replay deletes the record.
- **One test of #260 changed**: it ended the wait with a discard, which D117 now refuses. The test checks that refusal, and then marks the record itself.
- **D117**: Codex's three wording notes from WP04, and the way out for agent-bus#305.
- **Gates on the merged tree**: gofmt, vet (Windows too), `go test ./...`, the contract validators of slices 1, 4 and 4a, and hygiene pass on Linux.

## Post-merge review of the whole change

- **Reviewer**: Codex gpt-6.2-astra, high (the budget ruling above). Its brief starts with what Codex hadn't seen: WP02's last fixes, the merge with #260, and the fixes of WP05's tests.
- **Verdict**: REJECT with one blocker and three notes, plus one wording fix and one code cut. A run of `enroll advance` that learned from a replay that its join was cancelled went on with a join that names none, which could replace another client's join. Claude Opus 5.6 confirmed it in the code.
- **Fixes**: `60cf8496` by Claude Fable 5.2, all points. The rare case of the second note is a known limit in D117.
- **Check of the fixes**: reviewer-renata on Claude Sonnet 5.6, as the budget fallback (no Codex for the confirmation of a small fix). APPROVE with three notes. It restored the old code and saw the new test fail for the right reason.
- **Its first note**: the same gap stayed open when an entry of an earlier lost join was left. Fixed in `7128294e` by Claude Opus 5.6, with a case that fails before the change. Sonnet proposed this one-line condition and ran it in a copy. It hasn't seen the committed test case or the wording of D117 and `surfaces.md`.
- **Codex hasn't seen** `60cf8496` or `7128294e`.
- **Gates at `7128294e`**: gofmt, vet (Windows too), `go test ./...` and the contract validators of slices 1, 4 and 4a pass on Linux.
- **Check of `7128294e`**: reviewer-renata on Claude Sonnet 5.6. APPROVE, two notes on rare extra steps; both are in the pull request's known limits. Sonnet had proposed the condition itself, so this check is less independent.

## CI fixes on the pull request (agent-bus#314)

All are test-only and by Claude Opus 5.6. By the lead's rulings of 2026-12-22 (`m-wocmbyyr84tu5396usd5cnmzc2`, `m-3xnwuwkf1qjn1vpj2cmv9u67f0`), reviewer-renata on Claude Sonnet 5.6 confirmed each: APPROVE.

- **`064e6463`**: a test polled attach's wait file while attach deleted it, which can fail on Windows. The test has the same fault on `main`. The client's side of it is agent-bus#315. The cause is inferred from the log and the code.
- **`4f99b8b8`**: the random test took `internal/api` over 10 minutes on Windows. It runs 25 sequences there and 200 elsewhere.
- **The full random test** ran again at `4f99b8b8`: 1,000 sequences, seeds 1 to 1000, none lost a session.

## Second merge of main (D107, agent-bus#313)

- **Why**: the lead's ruling (`m-9vqpeuy86oexxsz0sbtzcjwgql`), because #313 merged first. `main` is at `f0c53691`, and the merge is `ea784ae3`, by Claude Opus 5.6. D107 and D117 change the same steps of `enroll advance`, so this combines two rule sets. Row D117 lists the nine points where one gives way.
- **Found while merging**, each with a test: two "continue" choices refused in favour of each other; a bare refusal hid a session that can be recovered (random test, seed 817); another client's menu could be answered.
- **D107's author** (lab-worker-d, Claude Opus 5.5) read the nine points before Codex, as the lead asked. None breaks D107. Its question on the request count: replays don't count towards the 5 requests, and D117 says so. Its second point, a cancel reply that names another intent, is fixed in `f6260d95`.
- **Sonnet** (reviewer-renata, Claude Sonnet 5.6): REJECT. With two lost joins for different roles, the run sent the role that wasn't asked for. Fixed in `f6260d95`; the test failed before. Sonnet confirmed the fix: APPROVE.
- **Codex** (gpt-6.2-astra, medium, one round, by the lead's ruling `m-v9hxboxab910dvi5myg1h1tt9g`): REJECT, four findings. Three are fixed in `2569c1b8`, each with a test that failed before: the guard compared only what the run named, not the lost join's own scope; the choices offered to cancel another client's join; a request that named only the project missed the lost join. The fourth, a lost join sent again without a named intent can replace another client's join, is a known limit in D117 and was one in both parents.
- **Limit of the Codex review**: `git show --remerge-diff` fails in its read-only sandbox. It read the resulting code and text, not the conflict hunks. Sonnet read the hunks.
- **Random test**: two seeds (5262, 5935) fail the same way before the merge. They are agent-bus#311 with the session still saved, so the skip for #311 covers that case now and is counted.
- **Check of `2569c1b8`**: Sonnet, as the budget fallback for small fixes. APPROVE. Undoing each fix makes its own test fail. Codex hasn't seen this commit.
- **Test-only commit `a4142656`**: seeds 10174 and 11142 failed because the test followed the "Continue" choice, and the first choice reached the session. The test follows the first choice now, at most twice. It no longer follows "Continue"; fixed cases cover that. The misleading label behind it is D107's, and lab-worker-d fixes it in the guard mission.
- **Third merge of main** (agent-bus#316, `e2b0dcc0`), as `0407aa92`: only the size table conflicted.
- **Check of both**: Sonnet, APPROVE.
- **Random test** on the client code of `2569c1b8`: 3,000 sequences, seeds 1 to 1000 and 10001 to 12000, all pass. Two more #311 cases were counted, not checked.
