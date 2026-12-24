---
affected_files: []
cycle_number: 1
mission_slug: seat-questions-01MAK6B2
reproduction_command:
reviewed_at: '2026-12-24T09:58:08Z'
reviewer_agent: claude
wp_id: WP06
---

# WP06 review, cycle 1 (renata, Opus 5.5, 2026-12-24; implementer Fable 5.2, same vendor, different model)

Docs-only rework. Every item below is a wording edit to `docs/acceptance/seat-questions-stage-a.md`. No rerun is needed. The stage is gone, so where a claim has no log, reword it rather than reproduce it.

What checked out: Q7 (recomputed from Q7-questions-ms.txt and Q7-status-ms.txt: p95 63.1 and 64.3 ms, 50 rows in each of the 3 list runs), Q2 (ids, `since`, the prompt difference, the 66 s kill, the attach refusal), Q3 (3 of 3, five and six rows, counts equal to each questions read), Q4 (client before, during and after; seat unchanged; remote refusal), the Q1a check (q1a-check/result.txt), every gate line (gate-run.log and the gates/cf6e194ef4 outputs), the lean table (recounted from `git diff --numstat b00198d5 f6e194ef` and the package line counts, exact for every row), the caps, the state-machines.md edit against D126, and no bare issue numbers, credential paths, tokens or IPs.

## Must fix (the PR body depends on these)

**1. SC-002 has no verdict.** The reviewer guidance says SC-001 to SC-004 are each shown, but SC-002 does not appear in the record. Add one line. For example: SC-002 holds on build and CI evidence (route, server, `entry-questions` in CI, and the unknown-history next step through `entry-mode` `unknown-history-new` and `entry-restart` `unknown-history-fence`). Its live leg (Q5) was not run.

**2. SC-004 is overstated. State it as partial.** The section has no verdict, and it says reached commands ran "with no hand edit". Correct three things:
- `--json` was appended to choice 2, choice 3 and the start reach (see the `.cmd` files). Say so in the SC-004 section itself, not only in Setup.
- Choice 1 (attach on `seatq-late`) ran as printed and was refused (KL-6). The list reach of `seatq-late` and `seatq-lch` also names attach on a dead target, and that reach was not run.
- The retired seat's reach (`start --seat seatq-ret`) was **not run**: there is no `.cmd` log for it. The known limit "which a retired seat refuses" comes from the code (`seat_start.go:65` answers `not_found` for a retired seat), not from this run. Mark it as code-read, and list it under "Not reached live".

Suggested verdict: SC-004 is partial. Every reached command ran as printed apart from the `--json` suffix. The attach reach to a dead target and the retired-seat reach do not lead anywhere. The approval, workspace, session_lost and `--new` choices were not reached.

**3. Add these known limits from the WP history:**
- WP02, orchestrator ruling of 2026-12-24 at b341872d: a held seat refuses `replace_unknown_history` with `state_conflict`, reason `not_fresh_eligible` and `agent-bus seat pause --seat S --release`. `surfaces.md` and QD-5 say `operator_stopped`, but the frozen schemas have no such reason or code. This is a contract-text divergence, so the post-merge review and the PR need to see it.
- agent-bus#348: the build tagged `hostedintegration,contractclock` fails `internal/launcher` with an import cycle. It is named under coverage but missing from Known limits.
- WP05: the relay has no header line.
- Test gaps the reviewers recorded (one line each, or one grouped line): WP02, the `fillQuestions` storage errors are covered only through the scan path; WP04, no test asserts that the F1 sentence is absent when configure is refused; WP04, deleting the capture is an equivalent mutant (the guarantee is structural).

**4. Cite agent-bus#408** in deviation 1, in the matching known limit and in Residual. Residual still says Q1a and Q6 "wait on a fixture from the lead"; the lead's ruling now points to agent-bus#408.

## Should fix (claims that do not trace to a log)

**5. Teardown: "No process named the scratch stage."** In 13-teardown.txt, `pgrep -af "$STAGE"` matched two processes, the teardown's own zsh wrapper and its `sed`. So the "no process names the scratch stage" line was never printed. The claim is true in substance, but it should say that only the teardown's own pipeline matched.

**6. Timings with no log:** "enrolled 19.2 s later" (choice 2) and "enrolled 20.1 s later" (start reach). No file under logs/ holds these numbers. Drop them, or say they were read off the terminal.

**7. The Q7 fixture of 20 seats and 10 pending `choosing_workspace` intents** is not captured in any log. Only the 50-seat list is saved. Say that the fixture counts come from the harness run and were not saved, so the NFR-001 fixture is attested, not logged.

## Optional, for the PR body

- Out-of-map edits that were accepted: `internal/api/routes_test.go` (WP02); `internal/cli/start_decision.go`, `internal/cli/commands_test.go` and `internal/cli/attended_start_test.go` (WP03); `internal/wake/launch_attach_test.go` (WP05). A short list in the record would let the PR body copy it.
- The run window is given as 09:10 to 09:25, but the teardown ran at 09:29 and the gates ran from 09:06 to 09:51. Widen it, or name the two windows.
