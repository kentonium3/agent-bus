# Research and decisions

*Revised 2026-12-24 after the Codex review of the plan (`gpt-6.2-astra`, high): "stop", eight blockers, four major points. All are taken in; see the table at the end.*

The two studies behind this mission are [heartbeats](research/heartbeats.md) (`claude-fable-5-2`) and [sleeps](research/sleeps.md) (`claude-opus-5-6`), both on `f9d9cb07`. Where they differ from this file, this file is right. Paths in them point to a prototype outside the repository.

## Decisions

| # | Decision | Why | Rejected |
|---|---|---|---|
| R1 | A long jump is one request. The controller replays each beat through its ordinary handler at that beat's time. | Same records by construction. 0.46 ms per beat instead of 4.6 ms (Linux). | **Merging beats:** the lease is checked when the request arrives, so one late beat finds it lapsed. It would also change receipts and counters. **Faster clock file only:** saves at most 40%. **Fewer, larger steps:** saves about 5%. |
| R2 | Writes inside a jump are flushed to disk once, at the end, before the route answers. | Without it a beat costs 1.07 ms on Linux and probably far more on Windows. No vector can see the unflushed state: only a power loss could. | Flushing every beat. Kept as the fallback if Windows shows a problem. |
| R3 | Only jumps of 1,000 beats or more. | These 22 jumps in 20 vectors hold 94.7% of all beats. Shorter ones keep testing the old path on every run. | Batching everything. It passed in the prototype, but leaves no control group. |
| R4 | A wait sleeps according to what is alive, and unknown means sleep. | A new vector is protected without anybody remembering it. | **A list of vectors:** the known list of four misses at least 14 vectors that would silently lose a check. **A property in the vector files:** changes frozen files. **Waiting for the asserted event:** impossible for "does not happen". |
| R5 | The controller reports its first clean-up pass with a marker. | A fixed margin of 5.25 s passes on a fast machine and skips the check silently on a slow one. | The margin. Driving the clean-up from the simulated clock: changes what is tested. |
| R6 | The reference for the proof is a fixed commit: today's harness plus the recorder. | Comparing the new harness only with its own "old mode" would hide a mistake that both share. | Old mode as the only reference. |
| R8 | Today's replay loop stays untouched. The batch gets its own planner, and tests compare it with the loop. | A shared planner would change the control group and could carry the same mistake into both paths. | One planner for both. |
| R9 | Two deliveries: long jumps, then waits. | The first touches only the 20 vectors of slice 1 with a jump of 1,000 beats. The others replay with today's loop and today's waits. The waits touch many vectors and carry most of the risk. | Both in one PR. |
| R10 | **Slice 5 does not batch.** | Its only long jump is in `ret-protected`, which exists for the clean-up pass. That pass runs during today's replay; after a batch it would see another time and other records. Cost: about 5 minutes in one Windows job (288 s measured). | Waiting for the pass after the batch: it would run against another state. |
| R11 | The first delivery neither waits for the clean-up pass nor tracks processes. | A wait before every step changes other vectors: it can give `counter_wait` more time, or let the restart in `cli-restart-in-flight` finish before the send it should interrupt. | The barrier before every step from the first revision. |
| R12 | A batch only in vectors made up of known, harmless step kinds, decided from the vector's text. | No register of live processes is needed, and unknown means replay. | A register, now part of the second delivery. |
| R7 | Rerunning the full comparison after a change to its parts is a review rule in the README, not a pinned digest. | One more pin in the build gate has to be maintained by everybody. The small permanent comparison runs on every PR anyway. | Digest pin. |

R1 to R3 and the nightly run with old sleeps were confirmed by the project lead (`m-7gevili567fkrq5pkezpsg10xx`).

## Found while planning, on `main` at `19dcf94e`

These are not in the two studies.

1. **The controller's clock would jump backwards after a batch.** The prototype drops its own time at the end of the batch, while the clock file still holds the time before the jump. Until the harness writes the target, a timer in the controller would see a time up to 72 hours too early. The clock must never go back: it is the later of the file and the last beat.
2. **The harness's HTTP client gives up after 90 seconds** for a whole request, so also for a whole batch. The batch needs its own client limit. *(Corrected: the first version of this file blamed the server's 30-second `ReadTimeout`. That was wrong. Go lifts it as soon as the body has been read to its end.)*
3. **An empty clean-up pass writes nothing to the store, but it is visible:** it sets `LastRun` for every rule and updates the maintenance beat, and controller status shows both. *(Corrected: the first version said it leaves no trace.)*
4. **Slice 5 also has the 15-minute limit,** because of `ret-protected` (6,482 beats). It stays, because slice 5 keeps its replay.
5. **The marker of an earlier start stays in the directory.** The harness must remove it before each start of the controller, as it already does with `controller`.

## Still unknown

| Question | When it is answered |
|---|---|
| Cost per beat on Windows and macOS | First hosted measurement, before the batch is switched on |
| Whether any of the 20 vectors catches a clean-up or beat fault today. The sleep study found none, but ran those faults only in vectors with a wait step | First work package: `retain-live`, `retain-all`, `idle-count` and a failing 30-second beat against R in all 20 |
| How stable two runs of today's harness are for full response bodies (first delivery: the 20 vectors; second: all slices) | First work package. If too many vectors turn out undecidable, stop and report |
| Whether the faults of the sleep study give the same result in repeated runs (each ran once) | Final proof, three runs |

## Codex review of the plan, 2026-12-24

| Finding | Answer |
|---|---|
| B1 A clean-up pass can be missed between waits | First delivery: waits unchanged and no batch in slice 5. Second delivery: see [draft](contracts/waits.md) |
| B2 The class "clean-up timing" can excuse a real difference | Class removed. Clean-up and beat differences need evidence, or they fail |
| B3 A status alone checks less than a real request | Each inner request keeps today's limits: 30 s, 16 MiB, complete answer, stop at the first failure |
| B4 Planner and sweep differ from today after downtime and in inline schedules | Loop untouched (R8); the planner must match its beats **and** the schedule it leaves behind |
| B5 One noisy field excuses a whole vector | Noise is per observation; inventory is checked first |
| B6 Placeholders erase relationships | Typed one-to-one names, relationships checked before redaction |
| B7 Saved counters missing, faults caught for the wrong reason | Counter file recorded; every fault needs a control, proof that it fired and the expected first difference |
| B8 Reference and vector count wrong | Reviewed list of changed product lines; inventory taken per system from the gates |
| M1 Actor list must come before the batch | Replaced by R12 |
| M2 Locks and clock during a batch | Rules added to the catch-up contract |
| M3 Tests that would fail for another reason | Isolation and deadline tests rewritten |
| M4 CI evidence | Manifest version, per-system sum, same vectors on the same machine |

**Second and last round, 2026-12-24, on `c6f5c56f`:** "go after fixes", three blockers, all in the proof of the first delivery.

| Finding | Answer |
|---|---|
| 1 A wait before every step changes vectors that do not batch | Removed from the first delivery (R11) |
| 2 After a batch the clean-up pass runs against another state | Slice 5 keeps its replay (R10); fault runs over the 20 vectors decide whether another one must |
| 3 Today's harness cannot record every pass and beat | The recording is limited to what the product shows; faults cover the rest |
| Order of overdue beats, sweep in the diagram, two alerts, acceptance per delivery, shard counts, timing without recording | Corrected |

This second revision has not been reviewed again; the limit of two rounds is reached.

Later the same day the second delivery was taken out of this mission: [requirements and draft](research/second-delivery.md).
