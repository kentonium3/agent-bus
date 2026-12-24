# Park note, 2026-12-24

Kent parked this mission on 2026-12-24, relayed by the project lead (`m-j5feaatyrc5hqunwrgkrkduiag`). The reason is a new order of priorities, not a fault in the work. Nothing is consolidated, merged or deleted. No pull request is open, and the Windows and macOS measurement PR was never opened.

The mission makes slice 1 of the contract harness faster (agent-bus#320): long jumps of the simulated clock are replayed as one batch inside the test build of the controller. The speedup itself, WP06, is not built.

## State

Mission base: main at `19dcf94e`. All branches start with `kitty/mission-harness-logical-time-01MAKR1A`.

| Package | State | Branch, last work commit | Built by, reviewed by |
|---|---|---|---|
| WP01 recorder | approved | lane-a, `a83db406` | Opus 5.6, Fable 5.2 |
| WP02 comparison | approved | lane-b, `be8b7c20` | Opus 5.6, Fable 5.2 |
| WP03 reference runs and faults (gate) | **parked, status still says in progress**; measured and committed, not reviewed | lane-c, `4531ff46` | Opus 5.6, no review |
| WP04 controller side | approved | lane-d, `dc4e6e34` | Opus 5.6, Fable 5.2 |
| WP05 isolation check | approved | lane-e, `4ee628c8` | Sonnet 5.6, Opus 5.6 |
| WP06 batch in the harness | not started; needs WP03 and WP05 | - | - |
| WP07 CI wiring | not started | - | - |
| WP08 receipt | not started | - | - |

## Result of the gate so far (WP03, Linux only, not reviewed)

- The 20 vectors with a long jump can be compared: no undecidable observation and no difference in three unchanged runs.
- `lx-gone` must keep the replay, because it catches a seeded clean-up fault. The batch list has the other 19.
- None of the 20 would notice a failing 30-second beat, today or with a batch.

## Decisions the project lead owes before the final proof

They do not stop the build of WP06.

1. **Six vectors where the clean-up pass can fall behind the jump:** `commitment-away`, `join-resume-after-removal`, `join-resume-conversation-taken`, `join-resume-revoked-base`, `join-resume-slot-taken`, `work-assignee-gone`. They would still pass, but the comparison would report a removed receipt. That a batch causes this is expected, not measured. Choices: keep the replay for these six (29,164 of 105,378 beats in long jumps), give the pass a fixed place, or accept this one difference.
2. **The other 402 vectors of slice 1 can never be reported EQUAL.** 17 to 22 of them differ between unchanged runs, and more noise rules do not help. How should the proof treat them?

## Next steps on resume

1. Read this note, `tasks.md`, then `internal/buildgate/harnessdiff/reference/reference.md` on lane-c.
2. Finish WP03: repeat the full checks, correct one sentence in `reference.md` (`pass-late` also ran only with recording), mark T013 to T018, move it to review. The reviewer must not be Opus. Send the lead the verdict and the two decisions before WP06 is built.
3. Build WP06, then open the measurement PR for Windows and macOS when the runner queue is quiet. Read there also the time of `TestCatchUpIsolation` (goal 60 seconds).
4. WP07. It also adds the tagged tests of `internal/storage` to the CI step that runs api and clockwire. Then WP08.
5. Integration: merge main, measure the line caps again, and repeat the reference runs, because product code on main has changed since `19dcf94e` (at least #414 and #417). After a long pause do this first, before WP03 is reviewed.
6. Review of the whole diff by Codex. Its brief must name the delayed flush hook, the list of admitted vectors, the lines in `run.go`, and the plan changes nobody reviewed: `2cb838f0` and later, including the cut to one delivery.
7. Before accept, #320 needs a final verdict in `issue-matrix.json`. It says `in-mission` now.

## Rulings in force

- A small cost per simulated beat is fine. Batch only jumps of 1,000 beats or more.
- Test-only hooks stay out of the release program; the isolation check is a hard requirement. Only the empty counterpart and the lines in `run.go` may be in it.
- Line caps storage 4932 and api 2530 approved at the measured size (`m-ry9u2i9l58xgquonvofigzt16h`), to be measured again after merging main.
- The second delivery (waits and sweeps, `second-delivery.md`) is not started and needs its own go.

## Traps

- **Hygiene over the history:** `go run ./cmd/hygiene --range` flags `dc4e6e34` and `ce7ac8a5`. It is a former constant name, not a secret. Squashing at consolidation should remove it. Otherwise the lead must allow an exemption.
- Hygiene scans tracked files only. Run it after the commit.
- On arm64 the compiler turns a comparison with a constant string into numbers, so a text search misses it. That is why `catchUpPath` is a variable.
- WP06 must keep the `beat` call in `advance`, the named error result and the `timedPause` line in `waitLogical`.
- Go 1.27.4 must come first in `PATH`, or `attach-reconnect-current-binding` and `attach-resume-launch-first` fail.
- Never run slice 6 for this work: it uses the machine's systemd user manager. Never commit seeded faults or raw recordings.
- `go vet -tags contractclock ./...` fails with an import cycle in the tests of `internal/launcher`. The base has it too.

## Only on Office4

These are not in git; git has what is needed to make them again.

- Raw recordings `a1` and `a2` and the logs of WP03: `/home/kgale/agent-bus-go/harness-320/wp03-runs`. Recordings are never uploaded. A new set takes about 90 minutes with `runs.py`, and is needed anyway after merging main.
- The logs of the seeded leaks of WP05: `/home/kgale/agent-bus-go/harness-320/wp05-leaks`. The script that makes the copies is in git, `isolation-leaks.py` in this folder.
- The running log of the orchestrator: `/home/kgale/agent-bus-go/harness-320/combined.md`. What still matters from it is in this note.
