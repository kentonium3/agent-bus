# Mission #320, half A: cheap heartbeat catch-up, with an equivalence proof

Design draft, 2026-12-24. Author: architect-alphonso (model `claude-fable-5-2`). Design only; no product code.
Base: `f9d9cb07` (CI mission head), copy `/home/kgale/src/agent-bus-w6-320a`. File:line references are to that commit.
Prototype patch, scripts and raw numbers: `/home/kgale/agent-bus-go/harness-320/data-catchup/`.
Labels: **[measured]** = run here on Office4 (Linux, nice 19, 8 processes). **[read]** = from the code. **[guess]** = not checked.

## Summary

- **Recommendation:** a batched catch-up that is an *exact replay in the server process*. The runner computes the same beat list as today and sends it in one request. The tagged candidate sets its clock for each beat and calls its ordinary HTTP handler for each beat's requests, in the same order. Commits skip the disk flush during the batch and flush once at the end. Nothing is collapsed or emulated, so records, revisions, generations, receipts, counters and log lines stay the same.
- **Measured:** 108,742 of 111,286 rounds went through the batch at 0.46 ms per round against 4.6 ms for replay. Replay time fell from 511 s to 67 s in total. All 420 active slice-1 vectors pass in both modes.
- **Proof method:** compare old replay (A) against batch (B) on verdicts, step transcripts, the full server log and a full dump of the store, with an A-against-A run to find what is noise. A prototype of this already separates the two: for the batched vectors there is no A/B difference that A/A does not also show.
- **Verdicts alone are not a proof [measured]:** of six seeded faults, verdicts caught three in part and three not at all. The log and store comparison caught all six.
- **No frozen contract file changes.**
- **Not measured:** Windows and macOS. The Windows gain is a guess until one CI run.

**Correction, 2026-12-24.** The first run used the CI study's ID lists, which hold 414 vectors. f9d9cb07 has 420 active slice-1 vectors. The six missing ones (`cl-run-settings-invalid`, `cl-run-settings-missing`, `gov-admin-members-refused`, `join-lowered-limit`, `program-floors-refused`, `session-offer-role-full`) were then run in replay twice and in batch once. All pass in both modes, none has a catch-up round, and logs, stores and step outcomes are identical A/B and A/A (7 server dumps, 120 steps). **None behaves differently.** Round counts and times in this document are unchanged; vector counts now read 420.

## 1. What one catch-up round does today

Runner side [read]:
- `advance` picks the earliest due heartbeat, ties broken by actor name (`run/timing.go:19-50`).
- It writes the clock file: `clock.move` calls `clockwire.Mark`, an atomic owner-only file write (`run/clock.go:71-84`, `clockwire/clock.go:33-35`).
- It runs `heartbeatRound` (`run/heartbeat.go:161-206`). Depending on the heartbeat's arguments this is a `POST /v1/session/refresh` with a new random idempotency key (`:184-190`), an optional readiness `POST /v1/observation/report` (`:192-201`), and an optional `GET /v1/message/read?wait_seconds=0` (`:202-204`).
- Every request opens a new TCP and TLS connection, because keep-alive is off (`run/http.go:46`).
- A 5xx answer fails the vector; a 4xx is accepted. The next beat is due one interval after the clock.

Server side, for a refresh [read]:
- The request runs in one store write transaction, stamped with the clock file's time (`api/pipeline.go:104`).
- Authorization applies the *caller's own* due transitions at that time: lease lapse to away, away hold to gone, retirement (`api/pipeline.go:351`, `membership/sessions.go:217-263`, `membership/expiry.go:130-151`). An away caller silently comes back on its next request (`sessions.go:242-246`).
- The handler re-reads the clock and refuses if the lease has passed (`api/renew.go:13-28`). Otherwise it sets `lease_deadline` to now plus the lease and replaces the deadline index entry (`membership/renew.go:24-74`).
- A retry receipt is stored with `committed_at` (`api/pipeline.go:488-493`, `storage/retry.go:68-78`).
- The commit raises the session's revision and the store generation by one (`storage/records.go:70-75`) and flushes to disk. Only test binaries may skip the flush (`storage/bolt.go:24-25,55`).
- After commit: a broadcast wakes held polls, which rescan (`api/observe.go:25-36`, `api/longpoll.go:53-71`); two status counters rise; one `request` log line is written (`api/observe.go:14-23`).
- A read beat renews through `RenewRead` instead (`api/pipeline.go:111`, `membership/renew.go:21`). It keeps `last_change` and stores no receipt.

What a round does **not** do [read]:
- **No sweep runs inside a jump.** In a contract build the sweeper runs only when the runner writes the `sweep` marker (`clockwire/candidate.go:140-169`, `api/run.go:136-139`). The runner writes it once, at the end of a wait (`run/timing.go:254`, `:66-82`).
- So no alert is published and no other subject's deadline fires between beats. They all fire in the single sweep at the target time, in deadline order (`manager/sweeper.go:64-103`).
- The status maintenance loop is the exception. It ticks on the wall clock (5 s, then every 600 s) and reads the logical clock (`status/maintain.go:25-41`, `status/api.go:59-61`). Its retention pass can delete refresh receipts of ended sessions older than 7 logical days (`status/retention.go:133-170`). Where a tick lands inside a long replay is already arbitrary.

What a vector can observe:

| Effect of a round | Observable through | Seen in practice |
|---|---|---|
| Lease stays alive | Every later request by that actor; session state | The purpose of the beat |
| `lease_deadline`, `updated_at` | `session.status`, `store_record_members` | Mostly in `ignore` lists; `work-force-cancel-away` and `rs-away-retired` read session members |
| Revision, generation | Controller status `store.generation`; `store_record_digest` | Generation is ignored where I looked; no heartbeat vector uses a digest [measured by script] |
| Receipts | Retention counts in controller status; store size | Slice 5 `ret-*` |
| Request counters | Controller status `counters` | Slice 5 `log-rule-applied` (14 rounds) and `ret-settled-reservation` (2) do not ignore counters, so they see the beat count |
| Log lines | `server_log_assert` | 3 uses, all "must not contain" |
| Broadcast | A held poll rescans | Held-poll vectors, for example `lx-lead-reads-renew` |
| Clock file steps | Other processes that read the file: attach children, CLI commands, poll timers | Attach and wake vectors |
| Sweeps, alerts, message sequence numbers | Not caused by a round | Unchanged as long as the sweep discipline is unchanged |

## 2. Which vectors make long jumps

[measured] In my replay run, 22 jumps in 20 vectors hold 105,378 of 111,286 rounds (94.7%). Each is a jump across the 72-hour away hold with 80-second beats against an 84-second lease.

| Vector | Rounds | Vector | Rounds |
|---|---|---|---|
| work-assignee-gone (2 jumps) | 12,964 | commitment-away | 3,292 |
| join-resume-retired-window (2 jumps) | 7,500 | join-resume-wrong-session | 3,241 |
| work-not-begun-return | 7,228 | join-resume-revoked-base | 3,241 |
| lx-retired | 6,656 | join-resume-after-removal | 3,241 |
| lx-gone | 6,654 | join-resume-slot-taken | 3,241 |
| lx-away-hold-boundary | 6,648 | join-resume-conversation-taken | 3,241 |
| lx-restart-floor | 6,570 | program-standing-gone | 3,241 |
| work-reconcile | 6,482 | work-stalled-finish | 3,241 |
| work-stalled-resume | 6,482 | work-destination-no-dedup | 3,241 |
| work-away-no-alarm | 6,482 | work-reconcile-destination | 3,241 |

- Per-vector totals are from the CI study's instrumented run (`ci-study-1223/data/m-cov-s1-*.jsonl`); my own run agrees on the total within 1%.
- The next largest is `lx-lead-reads-renew` at 368. 60 other vectors have between 1 and 368 rounds, and 340 have none.
- Other slices [study data]: slice 5 `ret-protected` 6,482; slice 4 at most 28; slice 4a at most 60; slice 6 none.
- **Beat-count dependence.** Among these 20 I found no assertion on a count. The seeded faults confirm it [measured]: one beat too many changed no verdict in 6 vectors, and one too few changed 1 of 6. The count is still stored (revisions, receipts, counters), and two slice-5 vectors assert counters. This is why the design keeps the count exact instead of arguing that it does not matter.

## 3. Options

| Option | What it does | Cost per round | Risk | What it could hide |
|---|---|---|---|---|
| **A. Batched exact replay (recommended)** | One request; the server replays each beat through its own handler; one flush at the end | 0.46 ms [measured, Linux]. Still grows with the round count, about 10 times slower growth | Small tagged seam in the server; flush deferral touches storage | Other processes do not see the clock step. Less wall time passes inside a jump |
| A'. Same, flushing every commit | As A without the storage hook | 1.07 ms [measured, Linux]. On Windows the flush is probably most of a beat [guess, from agent-bus#245] | Smallest seam | As A |
| B. Coalesce beats when nothing else is due | Skip beats, or renew once at the end | Constant | **Not possible from the runner alone.** The lease is checked at request time, so one late beat finds it lapsed. It needs a server path that renews without the check | The lapse check itself. Receipt, revision and counter counts change, and two slice-5 vectors see counters |
| C. Fewer, larger steps bounded by the shortest deadline | Beat just inside the lease | Saves about 5%: the beat is 80 s and the lease 84 s | Changes fixture timing | Little; it also gains little |
| D. Cheaper clock write only | Faster `Mark` | Saves at most 40% (#321) | Low | Nothing; it does not meet the goal |
| E. Keep-alive for heartbeat requests | No TLS handshake per beat | Not measured | Low | Still one round trip and one flush per beat |

- **A is not strictly independent of jump length.** It turns 4.6 ms into 0.46 ms per round. All replay work in slice 1 becomes about 67 s on Linux across 8 processes.
- Only B is constant-time, and it pays with a changed record set and a product path that skips the check under test. **I would leave B out** unless Windows numbers force it (see open questions).
- **Pinned old binaries** are untouched by every option. A pinned binary runs as the server only on wall time, and only after every heartbeat has stopped (`run/server.go:51-73`, `run/run.go:246-248`), so it never receives a catch-up round. As a CLI it is a client and never sees the seam.
- A tagged candidate that lacks the seam (an older commit under test) falls back to today's replay. See the capability marker in section 4.

## 4. Recommendation and invariants

Shape:
1. **Runner: plan, then execute.** Split `advance` into a pure planner (heartbeats, current time, target → ordered beats with times) and an executor. Today's loop becomes the *replay executor*. The new *batch executor* sends the whole plan in one request.
2. **Candidate, tagged code only.** One clock object for the whole process: it reads the clock file unless a batch has set an instant. One route, served by a wrapper around the normal handler. For each beat it sets the clock and calls the normal handler in-process with the same method, path, headers and body the runner would have sent. It returns the status of every request. The runner applies today's rule: any 5xx fails.
3. **Deferred flush.** Commits made during the batch skip the flush; the route flushes once before it answers.
4. **After the batch:** one clock-file write to the target, then the same sweep marker as today.
5. **Fallback to replay** when the candidate did not advertise the seam, when a due heartbeat carries a readiness report (that request depends on runner state, `heartbeat.go:191-201`), or when the jump is under the threshold.
6. **Threshold: batch only jumps of 1,000 rounds or more.** That is exactly the 22 away-hold jumps. Everything shorter stays on replay, so the reference path runs on every gate, on every OS. The prototype batched every eligible jump and all 420 vectors still passed, so the threshold is caution, not a need.
7. **Capability marker.** The candidate writes a marker file in the clock directory at start, next to the existing `controller` marker. The runner must not probe the route: on a binary without it the probe would be logged and counted as a request.
8. **Reporting.** The gate prints batched jumps and rounds, replayed rounds and fallbacks. CI requires at least one batched jump in the slice-1 shards, so a silent return to slow replay fails.

Invariants:
- **I1, same schedule.** The batch holds the same beats, at the same logical times, in the same order (time, then actor name) as the replay loop. A unit test uses the loop as the oracle.
- **I2, no lapsed lease.** At each beat the server's clock equals that beat's time. It is never ahead of the last beat by more than one interval, exactly as in replay.
- **I3, same sweep discipline.** No sweep inside the jump, one sweep at the target afterwards. Every deadline and alert fires in the same sweep, at the same logical time, in the same order.
- **I4, same records.** One commit per request, as before: the same revisions, generation numbers, receipts with the same `committed_at`, counters and log lines.
- **I5, durable at the end.** The store is flushed before the route answers, and the runner waits for that answer before the next step. See "The deferred flush" below.

### The deferred flush: can anything see an unflushed state?

- **What deferral changes [read].** bbolt with `NoSync` still writes every committed page to the file; it only skips the `fsync`. Another process that opens the store, and the same process after a restart, read the committed pages from the operating system. Only a crash of the operating system or a power loss could lose them. No vector does that.
- **Guard 1, order.** The route flushes before it answers. The runner holds `advanceMu` and waits for the answer before the clock moves to the target and before the next step starts (`run/timing.go:19-50`). So every later step, including a server stop, a kill or a store read, comes after the flush.
- **Guard 2, nothing runs beside a long jump [measured by script over the 20 vectors].** None of them has a `background`, `join_background`, `server_restart_after`, `fault_injector`, relay, proxy, provider or attach step. Every `schedule` in them is inline, which runs in step order. None reads the store file (`store_record_*`, `file_inspect`, snapshot inspect).
- **Server stops after a jump:** `lx-restart-floor` (stop, then start), `work-assignee-gone`, `work-away-no-alarm` and `commitment-away` (stop). Each is an ordinary later step, so it follows the flush. The stop itself is a graceful signal first (`fixture/server_unix.go:30`).
- **Outside the 20:** `work-force-cancel-away` and `lead-absent` read stored members, and several short-jump vectors restart the server, but their jumps are under the threshold and stay on replay, which flushes every commit as today.
- **Vector timeout:** a timeout can kill the server inside a batch. The vector has then failed already, and the committed pages are still in the file.
- **Guards the build must add:** the flush runs in a deferred call so it also happens when a beat fails; a failed flush fails the route and so the vector; the runner refuses to batch when any background step is registered for the vector, so a future vector cannot break guard 2 silently.
- Not checked: slice 5 `ret-protected` (6,482 rounds) for the same properties. It belongs in the WP1 run.

Stated differences, each justified:
- **D1.** Other processes that read the clock file see it move from the start to the target in one step. In replay they saw intermediate values at arbitrary wall moments. No vector with a live attach child makes a jump over the threshold [read: the 20 vectors come from the work, join, lease-expiry, commitment and program files, none from the attach files].
- **D2.** Less wall time passes during a jump (seconds become tenths). The status loop's wall-clock ticks and held-poll rescans fall differently. Both are arbitrary today.
- **D3.** `duration_ms` in log lines, connection counts and the random idempotency keys differ. They differ between any two runs.

Left out on purpose: constant-time coalescing (B), a cheaper clock write, keep-alive, any change to the readiness beat, any change to wall-time vectors.

## 5. The equivalence proof

**Claim:** for every vector, the batch run and the replay run are indistinguishable in everything the product computed, stored or answered.

What is compared, per vector, A (replay) against B (batch), same binaries, same OS:
1. **Verdict and reason:** outcome, failing step, reason text.
2. **Step transcript:** every fixture and vector step: the request after substitution, the status and the **full** response body including fields the vector ignores, CLI output and exit code.
3. **Server log:** every line of every server run, in order. It lists each request served, so the number, order and logical time of the beats, and each `rule_applied`, so the order and logical time of sweeps, alerts and deadlines.
4. **Stored state:** a dump of every record in every family at each server stop and at the end. Records carry revision and generation, so the dump fixes how many writes happened and in which order. Receipts, counters, the deadline index, alerts, inbox and message sequence numbers are all in it.

Nondeterministic fields, without hiding real differences:
- **Times** become offsets from the vector's clock origin, in milliseconds, and are compared exactly. A beat one second late is a difference.
- **Random ids** become ordinals by first appearance in the step transcript. Hashes and secrets become placeholders by kind.
- **Masks are found only by A against A.** Run replay twice. A field may be masked only if it differs between two replay runs, and each mask is written down with a reason. Nothing is masked because A and B disagree.
- Masks found so far [measured]: the timestamps of the first commit (written on wall time before the server starts), `storage/meta.created_at`, and `duration_ms`.
- **Ties.** Alerts published in one commit are numbered in session-id order, and ids are random, so their sequence numbers swap between two replay runs [measured, `msg-work-related`]. Records with the same generation and time are compared as a set.
- **A vector whose A/A runs differ after masking is listed as "not decidable by this comparison"**, never counted as equal. If such a vector also takes the batch path, the proof is incomplete and must say so.
- Unused masks fail the tool, so the list cannot grow stale.

Over which vectors and systems:
- All of slices 1, 4a and 5, and slice 4 where it runs, on Linux, macOS and Windows. Slice 6 has no rounds and is out; that assumption is checked by the gate's round report.
- Vectors that never batch are the control group: identical code path, so any difference there is noise by construction.

Showing that the proof can fail (seeded faults). The faults live in the proof's test build only, never in the gate. [measured] over 6 long-jump vectors with the prototype comparer:

| Seeded fault | Verdict changes | Log differs | Store differs |
|---|---|---|---|
| Drop one beat mid-jump (the lease lapses) | 1 of 6 | 6 | 6 |
| One beat too few (last dropped) | 1 of 6 | 6 | 6 |
| One beat too many | 0 | 6 | 6 |
| Every beat 1 s late | 0 | 6 | 2 |
| Two actors' beats swapped | 0 | 2 | 2 |
| Sweep after the jump skipped | 4 of 6 | 6 | 6 |

- The lapsed lease is invisible to 5 of 6 verdicts because an away session returns on its next request. This is the case the brief names, and only the log and store catch it.
- The swap was caught in 2 of 2 vectors where it could be injected [measured]. `lx-away-hold-boundary` and `work-assignee-gone` have two beating actors in the jump (lead and reviewer, session revisions about 3,300 and 6,490 each) and both were caught. The other four (`join-resume-slot-taken`, `commitment-away`, `work-stalled-finish`, `program-standing-gone`) have only the lead beating (revision about 3,250; every other session under 15), so the fault changed nothing there. The permanent test must use a two-actor fixture and require a kill.
- Still to add: an alert published in a different order (needs a product-side fault hook in the test build) and a batch that reports success without flushing.
- Rule: every fault must be killed by a named comparator on a named vector. A fault that survives fails the proof test.

Prototype result [measured], 80 heartbeat vectors, 98 server dumps, prototype normalizer (cruder than specified above):

| Group | A/A same, A/B same | A/A differs, A/B differs | A/A differs, A/B same | A/A same, A/B differs |
|---|---|---|---|---|
| Batched (64 dumps) | 62 | 1 (the tie above) | 1 | **0** |
| Replay only (34 dumps) | 20 | 10 | 2 | 2 (same code path: noise) |

- Server logs were identical in all 64 batched dumps, line for line, about 6,700 lines in the largest.
- Step outcome traces were identical for all 420 vectors (13,620 steps).
- The prototype compared step outcomes, not full response bodies. That part is specified, not yet tested.

Permanent or one-time: **both.**
- **One-time receipt:** the full A/B run on three systems, from a manually started workflow. It costs one old-style gate run per system (about 90 Windows minutes). The receipt records the commit, the mask list, the undecidable vectors and the fault matrix, and is filed with the mission.
- **Permanent, every PR, each OS:**
  - the planner-against-loop unit test (milliseconds);
  - a small differential test on a synthetic self-test package: two actors, one refresh beat and one read beat, a third session that lapses, one alert, a jump just over the threshold. It runs A, B and each seeded fault with the full comparison. Estimated under 1 minute per OS [guess].
- **Rerun rule:** the full A/B is rerun when the planner, the executors, the seam or the comparer change. A buildgate test can pin those files' digest to the receipt. Optional; the lead decides.

## 6. Keeping the seam out of normal binaries

Where the seam lives:
- The route and clock: `internal/contracttest/clockwire/candidate.go`, already `//go:build contractclock`.
- The flush deferral: a new tagged file in `internal/storage`.
- The handler wrapper in `internal/api`: a pair of files. The tagged one wraps; the untagged one returns the handler unchanged. `api.Config` gets no new field, so an untagged build has no hook that could be set at run time.

Proof of absence:
1. **Source selection.** Extend the existing build-graph gate (`internal/buildgate/gates_test.go:255-284`, pattern at `:358-398`): with no tags, none of the tagged files is selected and `clockwire` is not a dependency of `cmd/agent-bus`.
2. **Binary content.** Build the release binary; assert that the route literal and the marker name are not in its bytes and that `go tool nm` shows no seam symbol.
3. **Behaviour.** Start the untagged binary with the contract-clock variable set. The route answers the ordinary `not_found`, and no capability marker appears.
4. **Caller pin.** A test in the style of `TestSyncHookCallers` (`storage/bolt_nosync_test.go:71`) lists the only files that may name the flush hook.
5. **Each absence test is shown red once** by removing the build tag from the seam file in a scratch copy, and the output is kept with the mission.

Guards inside a tagged build:
- Active only when the contract-clock variable is set (`candidate.go:27-30`).
- The route needs a token that the runner writes into the owner-only clock directory.
- It refuses beat times that go backwards or lie before the current clock, and more than a fixed number of beats.
- The route itself is not counted or logged as a product request.

## 7. Work packages

| WP | Content | Red first |
|---|---|---|
| 1. Proof tooling | Recorder in the runner (transcript, log, store dump); comparer with the normalizer and mask file; A/A stability report | Comparer tests against hand-made pairs that differ by one beat, one second, one swapped tie; the unused-mask check |
| 2. Planner split | `advance` becomes plan plus replay executor; no behaviour change | Planner-against-loop test, written against the current loop before the refactor |
| 3. Server seam | Process clock, route, deferred flush, capability marker, absence tests | "A 72-hour jump costs at most 3 runner requests" on the synthetic package; absence tests shown red per section 6.5 |
| 4. Batch executor and gate | Batch executor, fallback, threshold, round report; the permanent differential test with seeded faults; `--vector-timeout` back to the default; new shard weights | The differential test (red until batch exists, each fault must be killed); "gate reports at least one batched jump"; the workflow tests that pin `--vector-timeout 15m` (`ci_workflow_test.go:109,124,1347,1351`) |
| 5. Receipt | Full A/B on three systems; record; close #320 | None |

- Order: 1, 2, 3, 4, 5. WP1 comes first on purpose: the proof exists before the thing it judges.
- WP2 and WP3 do not depend on each other and can run in parallel.
- WP4 must regenerate the embedded shard weights. Replay dominates the Windows weights today, so the old list would balance shards badly.

## 8. Frozen contract files

**None must change.** Vectors, fixtures and schemas are untouched. `docs/design/slice-1-contracts/contract-tests.md` only says that vectors run "on the contract clock (`--logical-time` with a `contractclock` candidate)", which stays true. Freeze row D127 is not needed.

Files outside the freeze that do change: `.github/workflows/ci.yml`, `slice1-shard.yml`, `internal/buildgate/vectorgate/README.md`, the embedded weight list.

## Measurements

All [measured] on Office4, Linux, coverage-free tagged build, 8 gate processes, nice 19, other load on the machine.

| | Replay | Batch (prototype) |
|---|---|---|
| Slice-1 vectors passed | 420 of 420 | 420 of 420 |
| Rounds | 111,286 | 108,742 batched, 2,544 replayed |
| Time in catch-up | 511 s | 50 s batched, 17 s replayed |
| Per round | 4.6 ms | 0.46 ms |
| The 22 long jumps | 479 s | 49 s |
| Sum of process wall time | 2,281 s | 1,829 s |
| `lx-away-hold-boundary` alone, quiet machine | 25.8 s (3.9 ms per round) | 2.6 s (0.40 ms); 7.1 s (1.07 ms) flushing every commit |

- Wall time barely moves on Linux because real sleeping dominates there. That is the other agent's half.
- **Windows is a guess.** Today a round costs about 30 ms there (11.7 ms clock write, 17 to 21 ms beat, #321). If the Linux ratio holds, 55 minutes become about 5. If the flush is most of the beat and deferral works as on Linux, it should hold. One CI run of WP3's prototype will tell.

## Riskiest assumption and how I tested it

**Assumption:** replaying the beats inside the server, with the flush deferred, is both much cheaper and indistinguishable to the product.
- Tested by building it: about 210 lines across `clockwire/candidate.go`, `api/run.go`, `storage`, and the runner (uncommitted in my copy; the patch is in `data-catchup/prototype.diff` plus three `*_proto.go` files).
- All 420 active slice-1 vectors ran in both modes, the 80 heartbeat vectors ran a second time in replay for the noise floor, and six seeded faults ran against the comparer.
- Result: the tables above.
- Not tested: Windows and macOS; slices 4, 4a and 5; full response bodies; a kill of the server inside a batch.
- Prototype shortcuts that the real build must not copy: it sets bbolt's `NoSync` field without holding the writer lock; it adds a field to `api.Config`; it uses `net/http/httptest` in the candidate; it has no token and no capability marker.

## Assumptions about the other half (real sleeping)

1. The pause after a logical wait stays where it is needed. This design neither adds nor removes a sleep. The batch replaces only the loop inside `advance`.
2. Vectors that need real time for a live attach child (`attach-readiness-timing`, `attach-last-notified`, `attach-wake-hint`, `attach-muted-replacement`, and the ten in `attachRefreshWitness`, `run/timing.go:257-283`) advance in steps of at most 2 s. They never reach the threshold and stay on replay.
3. If the other half removes sleeps, long jumps finish in well under the status loop's first 5-second tick. Retention then runs after the jump instead of inside it. I assume no slice-1 vector depends on that; slice 5 `ret-*` must be checked in the A/B run. **Corrected 2026-12-24: wrong for detection; see `combined.md` point 1.**
4. Both halves change `waitLogical` and its callers. I assume the other half does not change `advance`'s contract: heartbeats are caught up before the clock reaches the target, and the sweep follows.
5. If the other half adds its own "does this vector need real time" list, the two lists should be one table in the runner, not two.
6. The equivalence tooling in WP1 is meant to serve both halves. The other half's "no verdict changes" claim needs the same comparison and the same A/A noise floor.

## Open questions for the lead

1. **Is 0.46 ms per round acceptable**, given that it is not strictly independent of jump length? The constant-time alternative changes stored records and needs a renewal path that skips the lapse check.
2. **Deferred flush:** it needs a tagged hook in `internal/storage`, next to the guarded test-only hook from #245. Accept it, or start with flush-per-commit (A') and measure Windows first?
3. **Threshold of 1,000 rounds** (only the 22 away-hold jumps batch), or batch everything eligible? The prototype passed with everything batched.
4. **Windows measurement:** may WP3 open a diagnostic PR like #321 to measure before WP4 is built?
5. **Rerun rule for the full A/B:** enforce by a pinned digest in buildgate, or leave it to review?
6. **The tie finding:** same-instant alerts take sequence numbers in random session-id order. It is harmless here, but it is real nondeterminism in stored order. Should it be filed as its own issue?
