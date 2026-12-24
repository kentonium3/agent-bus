# Real sleeps after a logical wait: research and proposal

Author: debugger-debbie subagent, `claude-opus-5-6`, 2026-12-23/24. Research for #320, sleep half only.
Code: `/home/kgale/src/agent-bus-w6-320b`, `f9d9cb07` plus instrumentation (`data-sleeps/instrumentation.diff`, since removed from the copy).
Labels: **[M]** measured here, **[R]** read from code, **[G]** guess or estimate. No second model has reviewed this.

## Answer

1. **The general pause can go for most waits, but not by a list of four vectors.** Six vectors fail without it: the four already reported in slice 1 and two in slice 4. At least **14 more keep passing and lose a check** they have today: 8 in slice 1, 1 in slice 4, 1 in slice 4a, 4 in slice 5 [M].
2. **Three things need real time:** a live attach/provider process, unfinished background work, and the controller's own maintenance loop. The third was not known before. It runs on real timers in the `contractclock` build too: first retention pass 5 s after start.
3. **Rule: derive it from what is running, not from vector names.** Keep the full pause while a provider or background group runs. Otherwise wait only until the controller's first retention pass, if the old pause would have reached it. Otherwise do not sleep. Anything unknown keeps the pause.
4. **Measured with that rule:** all 637 active vectors of slices 1, 4, 4a and 5 pass (slice 1 three times, the others once). For nine seeded faults in existing code, the same vectors catch the fault at the same step as with the old pauses. Slice 1 falls from 2,263–2,316 s to 1,040–1,212 s of vector time.
5. **One fault class is still weakened, and needs a decision:** a *new* real timer added to the controller that misfires. Proposed cover: a source check that fails on any new timer, plus a nightly Linux run with the old pauses.

## 1. What each pause protects

`waitLogical` (`internal/contracttest/run/timing.go:201-262`) is reached only from the `wait` step (`harness.go:174-175`). It has three branches, each ending in `sweepClock`.

| Pause | When | What it protects | Keep? |
|---|---|---|---|
| **Attach** (`attachRefreshWitness`, 10 named vectors, waits of 7 s or 4 s and up) | Moves the clock 2 s at a time and waits for a real refresh each time, then pauses for the rest | The refresh waits already take real time; the final pause adds 0–1.8 s per wait, 4 s in all of slice 1 [M]. No seed needed it. With all pauses off, the 5 slice-4a users and 3 of the 5 slice-1 users pass; the other 2 already fail without the general pause, so its effect on them is not isolated [M] | Keep. It costs almost nothing, and I have no proof that it is useless |
| **`wake-notify-no-cache`** | 1 s real, 1 s logical, alternating | attach's retry and fallback timers while the relay serves its declared failures. The vector fails without it [M] | Keep |
| **General** | Everything else: advance, then sleep for what is left of the wait, then sweep | See below | Replace with the rule in section 4 |

Two details of the general pause [R]:
- The deadline is set **before** `advance`, so time spent replaying heartbeats counts towards the pause. If replay gets cheaper, the pauses that remain get longer. That is correct, but plan for it.
- The clock jumps first and the sleep comes after. A controller rule therefore never fires during the sleep: the sweeper only runs on a marker (`clockwire/candidate.go`, `contractSweeper`).

**What really runs on real time during a wait [R]:**

| Actor | Real timers | Visible to a vector? |
|---|---|---|
| attach child | Heartbeat and readiness (`wake/timers.go:126,165`), 250 ms checks (`supervisor.go:658,686,783`), join and poll waits (`supervisor.go:656`, `attach.go:274`) | Yes: hints, readiness, sessions |
| Background group (`background`, `schedule` with `after_seconds`, `server_restart_after`) | CLI deadlines and polls | Yes |
| **Controller maintenance loop** | Retention at 5 s, then every 600 s; status beat every 30 s (`status/maintain.go:14-41`, `status/api.go:59-61`) | **Yes**: retention deletes receipts and observations |
| Controller stop-request poll | 500 ms (`api/stoprequest.go:103`) | No: it reads one file |
| Held reads without the poll header | `platform/clock.go:43` | Only attach sends them |
| Controller sweeper | None: replaced by markers | – |
| Pinned old server | All of them, but the run is already on wall time (`run.go`, `clock.wallTime`) | Unchanged |

With the controller stopped and no attach, nothing runs. Those waits (147 s in slice 1 [M]) protect nothing.

The status beat matters to no waiting vector: only slice 5 asserts `components`, and its waits are 7 s or less, below the 30 s interval.

## 2. Without the general pause

Three slice-1 runs, 420 active vectors, 8 processes [M]: **416 of 420 pass each time, and the same four fail**: `attach-readiness-timing`, `attach-last-notified`, `attach-wake-hint`, `attach-muted-replacement`. The earlier finding holds for slice 1.

It does not hold for the shared runner. Slice 4 also fails `start-hint-held` and `start-attempt-competing`. Slices 4a and 5 pass completely, which hides the losses below.

## 3. Vectors that would pass but lose detection

Method: ten faults seeded in the product, each misbehaving 1–1.5 s late in real time, or in the retention pass (`data-sleeps/seeds.py`). Each ran with the old pauses, without the general pause, and with the proposed rule. "Lost" means caught before, not caught without the pause. Results are in `data-sleeps/detection.txt`. Each seed ran once per mode.

**Proven by a seeded fault [M]:**

| Vector | Slice | Seeded fault that goes unseen | Why |
|---|---|---|---|
| `attach-answer-stale` | 1 | attach reports readiness for an unconfirmed channel | Asserts zero readiness records after 3 s |
| `attach-channel-unconfirmed` | 1 | attach acknowledges by itself | Asserts that no session appears within 4 s |
| `attach-restart`, `attach-restart-expired` | 1 | attach ends its session; attach acknowledges by itself | Asserts the same live session after 3 s |
| `attach-duplicate-refused` | 1 | attach acknowledges by itself | Same |
| `lx-wake-stale`, `work-assign-override`, `commitment-progress` | 1 | Retention deletes live sessions' records | The pass at 5 s falls inside the wait |
| `start-overlap` | 4 | The seat guard lapses after 1 s | The second start must meet a guard that has aged 2 s |
| `start-hint-held` (fails without the pause anyway, not counted in the 14) | 4 | A held delivery is hinted late | Asserts no hint in 3 s. That check no longer catches it; a later step fails with or without the fault |
| `wake-program-event` | 4a | Muting is ignored late | Asserts exact frames after a 4 s muted wait |
| `ret-protected`, `ret-away-kept`, `ret-live-replay` | 5 | Retention treats live and away sessions as ended | **The whole vector exists for that pass, and it never runs** |
| `ret-idle` | 5 | An idle pass writes to the store | Same |

The slice-5 group is the clearest case. Each vector starts the controller, waits 6 s for the 5 s pass, and asserts that records survived. Without the pause all four stay green and test nothing.

**By reading only [R]:**
- `accept-waiter-exit-deadline` (slice 4) asserts one terminal session after 6 s with a provider alive.
- `rec-attach-rotation-lost` has a 2 s wait before the restart. It already waits for the dropped reply (`waitForDroppedJoin`); I did not find what the rest protects.
- The four slice-1 vectors that fail also contain "did not happen" checks. They keep the pause.
- The other `wake-notify-*` vectors use the attach branch. The late-mute seed is caught there even with every pause off, because the refresh waits take real time.

**Weaker coverage that the rule does not fully keep [M]:** seed `rule-late` adds a new timer to the controller, so that 1 s after a sweep, rules fire up to 30 s early.

| | Caught, of 51 waiting vectors |
|---|---|
| Old pauses | 19 |
| No general pause | 1 of those 19 (`commitment-wait`, at step 66 instead of step 8); 17 pass, and `attach-muted-replacement` fails with or without the fault |
| Proposed rule | 17 (`roster-available` and `work-assign-not-ready` are lost; 5 others are caught at a different step) |

No such timer exists today, so no current check is lost. But the old harness would have caught one by accident and the new one catches it less reliably. Section 7 proposes the cover.

## 4. The rule

At the end of the general branch, after `advance`, with `rest` = what the old pause would have slept:

1. **A provider process or background group is unfinished:** sleep `rest`, as today.
2. **The controller runs and has not finished its first retention pass, and the old pause would have reached 5 s of controller uptime:** wait until that pass has finished. Skipped sleep since the last start counts as uptime, so several short waits add up as they do today.
3. **Any other process the runner started is alive and not classified:** sleep `rest`.
4. **Otherwise:** no sleep.

Then sweep, as today. The attach and `no-cache` branches do not change.

**Why it fails safe**
- It looks at running processes, not vector names or step types. A new vector with an attach gets the pause without anyone remembering it.
- The default is to sleep. Only "nothing but a classified controller is alive" skips.
- All child processes must start through one counted helper. Today there are separate starts for providers, the server, the CLI and the install steps. A source test fails if `internal/contracttest/run` starts a process or a background group outside it.
- A second source test holds the list of real-time calls in the controller's packages, each with its reason. A new timer fails the build until someone classifies it. There are about 20 lines today: maintenance, stop poll, held read, sweeper, lock retry, and duration measurements.

**Waiting for the pass: use a marker, not a margin.** My experiment slept until 5.25 s after the process started. That was enough here, but it is **not safe on a slow machine**: if start-up takes a second, the pass comes later, the check is skipped and the vector stays green. Instead the candidate should write a `retained` marker after the pass, like the existing `swept` marker, and the runner should wait for it and fail loudly on a timeout. This needs one hook in `api.Config` next to `RunSweeper` (`api/run.go:35`), set only by the `contractclock` build.

**Alternatives rejected**
- *A list of vectors.* It fails open: a new vector silently loses its check. The four-vector list misses the 14 above and two failing slice-4 vectors.
- *Wait for the asserted condition.* Good for "X happens", and the harness has it for some steps (`waitForDelivery`). It cannot work for "X does not happen", which is most of section 3.
- *A property in the vector files.* It changes frozen files and depends on authors remembering it.
- *Driving maintenance from the logical clock.* It would save the last ~175 s of slice 1. But `counter_wait` vectors wait for the pass without moving the clock, and long jumps would start to run retention they do not run today. That changes meaning; not in this mission.

No frozen contract file changes.

## 5. Other slices

| Slice | Needs |
|---|---|
| 4 | Rule 1 for `start-overlap`, `start-hint-held`, `start-attempt-competing`, `accept-waiter-exit-deadline`. Rule 2 applies to 5 server-only vectors |
| 4a | Everything that sleeps has a live provider, so the rule saves nothing. Nothing may be removed here |
| 5 | Rule 2 for 7 vectors; four of them exist for the retention pass |
| 6 | **Not affected [R].** CI runs it without `--logical-time` (`ci.yml:1096`), and no active vector has a `wait` step. Not run |

## 6. Savings [M]

Sum of vector seconds; slice 1 with 8 processes, the rest with one. Another agent was using the machine (load 3–25). The sleep figures are reliable; the rest moves by 10–20%.

| Slice | Old | No general pause | Proposed rule | Slept: old → rule |
|---|---|---|---|---|
| 1 | 2,316 / 2,263 | 753 / 779 / 917 | 1,212 / 1,040 / 1,162 | 1,339 → about 222 |
| 4 | 231 | 166 | 185 | 54 → 41 |
| 4a | 116 | 97 | 115 | 41 → 41 |
| 5 | 142 | 78 | 104 | 46 → 36 |

- Slice 1 wall time with 8 processes: 318–321 s → 189–216 s.
- **Sleep saved in slice 1: about 1,117 s, or 18–19 minutes per operating system before sharding.** With 4, 3 and 2 shards that is about 5, 6 and 9 minutes per job [G: assumes an even spread]. The study's 24 minutes assumed that every sleep goes.
- Remaining sleep in slice 1: about 49 s for live attach and 172–177 s for the first retention pass (34 vectors, about 5 s each).
- Ten vectors give 82% of the saving. Largest: `lx-restart-floor` 220 → 39 s, `lx-lead-reads-renew` 139 → 7, `lx-restart-floor-live` 94 → 6, `lx-retired` 120 → 32, `lx-begin-before-expiry` 93 → 6, `lx-rejoin` 88 → 5. All vectors: `data-sleeps/per-vector.csv`.
- What is left is mostly heartbeat replay (the other half) and real CLI deadlines: `attach-handshake-timeout` 60 s, `cli-long-poll-deadline` 32, `cli-response-deadline` 31. `st-migrate-format-5` (22 s) runs a pinned old server on wall time.
- `--vector-timeout 15m` cannot go down on this half alone: replay drives the slow Windows vectors.

## 7. Proving equivalence

**Once, before merge, on the same commit with old and new runner:**
1. **Same outcome for every step**, not only every vector (`--trace-steps`), in slices 1, 4, 4a and 5, three runs each.
2. **A wait log.** For each wait: what was alive, controller uptime, time slept, rule used. Every skipped sleep must show an empty list of live actors and a retention pass that was done or not due. This is the actual argument; the rest checks it.
3. **The fault matrix.** The same vectors must catch each seed, **at the same step**. Required: `ready-late`, `leave-late`, `ack-late`, `mute-late`, `hold-late`, `busy-late`, `retain-live`, `retain-all`, `idle-count`. With the prototype, all nine matched in vector and step, one run each.
4. **The controller's operation log**, old against new, for the server-only waiting vectors: same operations, same order. Not done here.
5. One CI run per operating system. Windows and macOS are where the marker matters.

**Permanent:**

| Test | Cost |
|---|---|
| Unit tests of the rule under `synctest` | Under 1 s |
| Two source tests: process starts, controller real-time calls | Under 1 s |
| Stub self-tests: a stub attach that misbehaves 1.5 s late, and a stub controller whose first pass deletes a record, must both be caught | About 10 s [G] |
| **Nightly on Linux: slice 1 with the old pauses** (a runner flag such as `--full-waits`) | About 38 min of runner time, 13 per shard with 3 shards [G] |

The nightly run keeps the accidental coverage of section 3. The seeded product builds stay a one-time proof; they should not enter the repository's product code.

## 8. Red-first tests and work packages

| Test | Red against |
|---|---|
| A server-only wait of 88 s sleeps 0 s once retention is done | Today's code |
| A wait with a live provider sleeps in full | The naive removal |
| Same with an unfinished background group | The naive removal |
| A wait that crosses 5 s of uptime waits for the marker; two short waits add up; a restart resets the count | The naive removal |
| No marker within the limit fails the vector | A fixed margin |
| An unclassified live process keeps the pause | A rule that skips by default |
| Every process start goes through the counted helper | Today's code |
| A new timer in a controller package fails the source test | Today's code |
| The shipped binary lacks the marker hook's effect | – (guard, extends the existing isolation test) |

Tests marked "naive removal" are green today. Show each one red once against that mutant.

**Work packages**
1. **Know what is running.** Counted start helper, controller uptime, retention marker, both source tests, wait log. No change in behaviour.
2. **Apply the rule.** The switch in `waitLogical`, the unit and stub tests, `--full-waits`.
3. **Prove and tune.** A/B runs and fault matrix, new `weights.json`, nightly job. Shared with the other half; lower `--vector-timeout` here, after both land.

Package 1 can start before the other half. Package 2 touches the same function as the batched catch-up, so land them one after the other.

## Assumptions about the heartbeat half

- `advance` still ends with the clock at the target and all due beats done, and the sweep still follows.
- It does not batch across the 2 s steps of the attach branch.
- **`design-catchup.md`, assumption 3, says no slice-1 vector depends on when retention runs. That is wrong for detection:** three slice-1 vectors catch a retention fault only because the pass falls inside a wait. Rule 2 covers it, whatever the speed of the replay.

## Not verified

- An eleventh seed, `idle-write`, had no effect, not even with the old pauses. It proves nothing and is not counted; `idle-count` replaced it.
- Seeds ran once per mode on Linux only. Slices 4, 4a and 5 ran once per mode.
- `entry-attach-pointers` (4a) failed in the first old-pause run because my script did not put Go 1.27.4 on the path. It passed after I fixed that; it has no wait.
- **I broke the limit of 8 vector processes for about 3 minutes**: two of my batches overlapped, so 16 ran. I stopped the extra batch. The overlap covered the first no-pause run and the start of the second, so their times may be too high. No partial data is used.
- The marker is designed, not built. The prototype used the fixed 5.25 s.

Data in `data-sleeps/`: `runs.log`, `runs/` (raw), `per-vector.csv`, `summary.txt`, `detection.txt`, `seeds.py`, `vgr.sh`, `instrumentation.diff`. The scripts contain scratch paths.
