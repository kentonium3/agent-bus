# Reference runs and fault check

Work package WP03 of mission `harness-logical-time-01MAKR1A`, 2026-12-24. The question: is today's harness steady enough to compare a faster one with it, and does a vector with a long jump need the controller's clean-up pass or its 30-second beat?

## Verdict

**Go, but `lx-gone` keeps the replay.** It catches the fault `retain-all` today. The other 19 vectors catch none of the faults. So the batch list in `expect-batch.json` has 19 vectors.

- `lx-gone` asserts at its last step that the roster calls the worker `wake_stale`. If the clean-up pass removed the worker's readiness report, the answer is `wake_unknown`. The pass comes 5 seconds after the start, during the 88-second wait before the long jump. A batch does not change that wait, so the vector would probably still catch the fault. That is not measured. Whoever wants to batch it runs `retain-all` with the batch first.
- **The project lead must decide two things before the proof.** They do not stop the build:
  1. **A clean-up pass can now fall behind the long jump.** In seven vectors it then removes one receipt (last column below). In six of them, a batch can move the pass there: `commitment-away`, `join-resume-after-removal`, `join-resume-conversation-taken`, `join-resume-revoked-base`, `join-resume-slot-taken` and `work-assignee-gone`. The vector still passes, but the comparison calls the record, the log line and the counter different. Whether it happens depends on the speed of the machine. Choices: these six keep the replay too (29,164 of 105,378 beats in long jumps), or the pass gets a fixed place, or the lead accepts this one difference.
  2. **`harnessdiff` cannot say EQUAL for all of slice 1.** A third run of the unchanged harness differs from two others in 17 to 22 vectors that never batch. See below.

## What was compared

| | |
|---|---|
| R | `f6b5cfc7a96eee3d47c789b006c396e18df1c975`: today's harness plus recorder |
| Base on `main` | `19dcf94ee8ff0faaee232040530b28360a05d8a1` |
| Product code | `git diff 19dcf94e f6b5cfc7 -- cmd internal ':!internal/contracttest' ':!internal/buildgate'` is empty |
| Old binaries | Format 2 `7e40c52ca0e811e298ecc13864478b6ed42851e0`, format 4 `218db5506eb0c79b94e8ec4179a0628713f6fe15` |
| Go | 1.27.4 |
| Machine | Linux 7.0, AMD Ryzen AI Max+ 395, 32 threads. `nice -n 19`, `GOMAXPROCS=8`, 8 vectors at a time. Another agent worked on it, load 2 to 11 |

## Repeat it

Go 1.27.4 must be the first `go` in `PATH`. `WORK` is a new directory outside every repository. About 90 minutes.

```sh
cd internal/buildgate/harnessdiff/reference
R=f6b5cfc7                                    # or the commit to repeat it with: today's harness plus recorder
python3 runs.py build $WORK $R
for run in a1 a2 a3; do python3 runs.py run $WORK $run all; done
python3 runs.py run $WORK plain all --plain   # without recording
python3 runs.py beats $WORK a1                # long jumps against the lists
python3 runs.py compare $WORK a1 a2 a3        # later: a1 a2 and the candidate

S5=ret-protected,ret-away-kept,ret-live-replay,ret-idle
FAULTS="retain-live retain-all idle-count beat-fails retain-all-soon beat-fails-soon pass-late"
for f in control $(echo $FAULTS); do
  python3 runs.py run $WORK $f long --fault $f
  python3 runs.py run $WORK $f-plain long --fault $f --plain
done
for f in control retain-live retain-all idle-count; do
  python3 runs.py run $WORK s5-$f $S5 --slice 5 --fault $f
  python3 runs.py run $WORK s5-$f-plain $S5 --slice 5 --fault $f --plain
done
python3 runs.py table $WORK control $(echo $FAULTS)
python3 runs.py table $WORK s5-control s5-retain-live s5-retain-all s5-idle-count
```

`faults.py` patches only a clone that it makes itself, outside every repository. Recordings stay in `WORK` and are never committed. When the vectors change, take the new list per system from the gate (`selectVectors` in `vectorgate`).

## The reference runs

Three recorded runs and one without recording: 422 of 422 vectors passed in each, about 340 seconds each. An earlier second run was thrown away: an old Go came first in `PATH`, and the two vectors that start `go test` failed. `runs.py` now checks this first.

- **The 20 vectors: no undecidable observation and no difference** in any of the three pairings, nor in the control run of the fault check. That is about 4.5 million observations in each comparison.
- **Beats:** exactly these 20 vectors have a jump of 1,000 beats or more, 22 jumps in all. The next largest jump has 264 beats.
- **Noise:** the two runs prove all 11 rules, each field. The two setup-time rules now stop at 10 seconds; real values are 46 to 286 ms.
- **Waits:** no false alarm from the rule that the candidate must sleep at least half as long. The shortest real pause against its request is 0.8 of 7 seconds, in `attach-wrong-nonce` and `attach-ack-out-of-band`: the wait counts time that has already passed. Two runs differ there by 5%. On a slow, noisy machine this is where a false alarm would come first.
- **Weak evidence:** `attach-reconnect-current-binding` and `attach-resume-launch-first`.

**In the other 402 vectors:**

- 107 have undecidable observations. The causes seen are vectors on the real clock (`cl-*`, `st-migrate-*`), live provider processes (`attach-*`), hashes of random IDs (`gov-*`, `cli-*`, `rec-*`), and the random order in which the product writes to several recipients (`msg-program-*`, `waits`, `wait-end`, `commitment-end`).
- In each pairing, 17 to 22 vectors are `different` although nothing changed, 33 vectors over all pairings. The two references agreed by chance and the third run did not. **More noise rules do not help:** a rule needs a difference between the references.
- For the proof this means: these vectors can only show what the contract asks of them, an unchanged path, the same jumps and the same waits. The tool needs a decision how to report the rest.

## The faults

| Fault | What it does | Fired | Caught in the 20 |
|---|---|---|---|
| `retain-live` | The clean-up takes every session for an ended one | In all 20. It removed a record in 9, without recording in 6. In the others none was a day old yet | None |
| `retain-all` | The same, whatever the age | In all 20, 5 to 928 records removed | **`lx-gone`**, step `/vectors/0/steps/7/harness/args/steps/3`: "string differs (len 10 vs 12)" |
| `retain-all-soon` | The same after 1 second, as on a slow machine | In all 20 | `lx-gone`, same step and reason |
| `idle-count` | A pass that removes nothing writes its counter | In all 20 | None |
| `beat-fails` | The 30-second beat reports a failure | **Only in 4:** three times each in `lx-gone`, `lx-restart-floor`, `lx-retired`, once in `work-assignee-gone`. The other 16 ended before 30 seconds | None |
| `beat-fails-soon` | The same every second, as on a slow machine | In all 20, 12 to 109 times | None |

- Every row is measured twice, with and without recording: the same vector caught, or none. Only `retain-all-soon` ran just with recording. The control build, with the switches and no fault, passed all 20 both times.
- `retain-all` removes everything that `retain-live` could remove at that moment. So it also covers the vectors in which `retain-live` removed nothing.
- The comparison sees more than the vectors do: it finds `retain-all` and `idle-count` in all 20, `retain-live` in the 9 where it removed something, and `beat-fails` in the 4 where it fired.

**Positive control, slice 5.** The same with and without recording:

| Vector | Control | `retain-live` | `retain-all` | `idle-count` |
|---|---|---|---|---|
| `ret-protected` | passed | **caught**, step 33: expected 1 records, found 0 | **caught**, step 14 | fired, not caught |
| `ret-away-kept` | passed | **caught**, step 14: expected 1 records, found 0 | **caught**, step 14 | fired, not caught |
| `ret-live-replay` | passed | **caught**, step 13: member missing | **caught**, step 13 | fired, not caught |
| `ret-idle` | passed | did not fire: all its sessions have ended | **caught**, step 11 | **caught**, step 11: number differs |

`beat-fails` did not fire in these four: no controller lives for 30 seconds.

## The 20 vectors

Seconds of real time. "Linux" is the range of the three recorded runs, then the run without recording. macOS and Windows are the CI times in `vectorgate/weights.json`. "Beats" counts the 30-second beats in the recorded control run. The next two columns are the records that a fault removed. "After the jump" is what one more clean-up pass removes when the controller stops (`pass-late`).

| Vector | Long jumps | Linux | Plain | macOS | Windows | Beats | `retain-live` | `retain-all` | After the jump |
|---|---|---|---|---|---|---|---|---|---|
| `commitment-away` | 3240 | 15–16 | 15 | 14.4 | 132.6 | 0 | 0 | 11 | 1 |
| `join-resume-after-removal` | 3241 | 14–15 | 14 | 14.0 | 91.5 | 0 | 1 | 5 | 1 |
| `join-resume-conversation-taken` | 3241 | 14–15 | 14 | 13.6 | 100.9 | 0 | 1 | 5 | 1 |
| `join-resume-retired-window` | 3241 + 4259 | 30–31 | 30 | 42.7 | 204.5 | 0 | 1 | 5 | 0 |
| `join-resume-revoked-base` | 3241 | 14–15 | 14 | 12.2 | 91.5 | 0 | 1 | 5 | 1 |
| `join-resume-slot-taken` | 3241 | 14–15 | 14 | 11.9 | 95.8 | 0 | 1 | 5 | 1 |
| `join-resume-wrong-session` | 3240 | 14–15 | 14 | 15.4 | 98.0 | 0 | 0 | 5 | 0 |
| `lx-away-hold-boundary` | 6478 | 30–31 | 28 | 25.0 | 199.2 | 0 | 0 | 387 | 0 |
| `lx-gone` | 6478 | 114–124 | 108 | 128.3 | 294.2 | 3 | 0 | 93 | 0 |
| `lx-restart-floor` | 6478 | 201–205 | 202 | 209.1 | 382.9 | 3 | 0 | 53 | 0 |
| `lx-retired` | 6478 | 115–124 | 109 | 120.2 | 288.8 | 3 | 0 | 93 | 1 |
| `program-standing-gone` | 3240 | 12–13 | 12 | 13.5 | 96.8 | 0 | 1 | 5 | 0 |
| `work-assignee-gone` | 6480 + 6480 | 58–66 | 45 | 50.1 | 400.2 | 1 | 0 | 593 | 1 |
| `work-away-no-alarm` | 6480 | 28–32 | 24 | 37.9 | 194.8 | 0 | 0 | 603 | 0 |
| `work-destination-no-dedup` | 3240 | 13–17 | 12 | 13.5 | 93.3 | 0 | 1 | 5 | 0 |
| `work-not-begun-return` | 7162 | 37–42 | 26 | 40.0 | 235.3 | 0 | 0 | 928 | 0 |
| `work-reconcile` | 6480 | 31–36 | 23 | 22.8 | 194.3 | 0 | 0 | 623 | 0 |
| `work-reconcile-destination` | 3240 | 14–16 | 12 | 12.5 | 101.1 | 0 | 1 | 5 | 0 |
| `work-stalled-finish` | 3240 | 14–16 | 12 | 12.8 | 91.9 | 0 | 1 | 5 | 0 |
| `work-stalled-resume` | 6480 | 27–31 | 18 | 25.9 | 204.8 | 0 | 0 | 578 | 0 |

**Near 30 seconds on this machine:** `join-resume-retired-window`, `lx-away-hold-boundary`, `work-not-begun-return`, `work-reconcile`, `work-away-no-alarm` and `work-stalled-resume`. Their controllers lived 19 to 33 seconds. In the first two the beat came in some runs and not in others. On Windows all 20 take 91 seconds or more, so there the beat fires in every one today, and after the batch in fewer. `beat-fails-soon` shows that none of them would notice a failing beat. A healthy beat writes nothing to the log or the store.
