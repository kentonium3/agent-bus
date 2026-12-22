# Pre-merge review of the whole change

Range: `origin/main...39642149`. Built by claude-fable-5-2. Date: 2026-12-22.

| Round | Reviewer | Model | Verdict |
|---|---|---|---|
| 1 | Codex, high effort, read-only sandbox | gpt-6.2-astra | REJECT, one blocker claimed |
| 1 | reviewer-renata | claude-opus-5-6 | APPROVE, no blocker |
| 2, fixes only (`39642149..6859cf02`) | Codex, high effort, read-only sandbox | gpt-6.2-astra | APPROVE, three notes |
| 2, fixes only | reviewer-renata | claude-opus-5-6 | APPROVE, one note |

The orchestrator (claude-opus-5-6) made the decisions below. Codex reviewed by reading. The Opus reviewer also ran tests, about 6,000 injected faults, and sequences against the real server code in one process.

## Decisions, round 1

| Finding | Decision |
|---|---|
| Codex 1, claimed blocker: registering again deletes the entries of a join whose acknowledgement lost its reply | **Not a blocker; documented as a limit.** The Opus reviewer tested it against the real server code. The deletion happens as described, and the same on `origin/main`. Keeping the entries doesn't help: registering makes a new agent, the replay gets `not_found`, and `enroll advance` then stays blocked on that record. With the deletion, `enroll advance` starts a new join. It takes a lost reply and then a second registration instead of the offered `enroll advance`. |
| Codex 2: `identity issue` drops its entry before its record is deleted | **Wording.** Tested: `--attempt` and `--discard` both finish cleanly, and the secret stays in the file. The data model now says that an issued secret takes two saves. |
| Codex 3: `--secret-out` that is itself a link to a client file is refused without the reason | **Fix.** FR-009 asks for the reason. One table row. |
| Codex 4: D115 and the contract overstate the rule for a record that can't be deleted | **Fix the wording.** |
| Codex 5: a half-finished discard can lend its credential to a new join after a failure that passes | **Documented as a limit.** Rare. The discarded request itself is never sent. |
| Codex 6: no Windows test for the recovery after a locked output file | **Fix.** Extend the existing row. The Windows red run for the durable saves is CI run 50960175344 and the green run 50966150462. |
| Codex 7: duplicate row for the discard of a base renewal | **Cut.** |
| Opus N1: a discard doesn't confirm the folder of an issued secret file | **Documented as a limit.** Rare: a failed flush, a discard and a power loss. |
| Opus N2: enrolment step 2 doesn't mention discarded records | **Fix the wording.** |
| Opus N3: D115 doesn't say that it closes the gap D114 left open | **Fix the wording.** |
| Opus N4: redundant condition in `checkSecretOutput` | **Cut.** |
| Opus N5: `TestInstallOperatorFlushesUnchangedStore` overlaps | **Kept.** It is in the agreed test budget. |

## Decisions, round 2

Codex now agrees that keeping the entries wouldn't recover the join after a second registration.

| Finding | Decision |
|---|---|
| Codex: the Windows recovery test takes its expected hash from the replay | **Fix**, in the same test. It is a test-only change after the last round, checked by the orchestrator. |
| Codex: on Windows, `--secret-out` can refuse an existing file in a folder that can't be listed | **Documented as a limit.** Rare, found by reading. |
| Codex and Opus: some links are refused without the `client_directory` reason | **Documented as a limit.** Rare. The refusal itself is right, and nothing is sent or written. |
