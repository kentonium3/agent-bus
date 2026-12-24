# CI throughput acceptance record

> **2026-12-24, final: the job skipping was dropped after the second Codex review.** The verdict and the pending rows below are as they stood before that decision. [What was delivered](delivery.md) replaces them.

Written 2026-12-24 UTC for WP06, from hosted run, job, step, check and log records.

## Shipping verdict: not yet

| Still pending before shipping | Verdict | Owner |
|---|---|---|
| Full run of the final PR on its own tested revision, with timings (SC-002, SC-005, C-004) | pending | orchestrator |
| Mission consolidation, the final Codex review, then receipts bound to the final tip | pending | orchestrator |

The merge gate and every probe control are now proven. The scheduled and manual full runs, and the other checks under "After landing", come after shipping and before the first rollout.

The delivered code is `f9d9cb0789d0a3c39ddced8ada5b4705cc4ac50e`. Its merge base with main is `b086c2c3`. The sharding alone has since landed on main (PR 389, merge `ee6fb7bc`, 2026-12-24 05:42:49Z), without selection. The final candidate must include that main, so it will differ from every tested revision below.

**Candidate, 2026-12-24:** the mission was consolidated as `4b4caeec` with code identical to `f9d9cb07`. `5045d2a9` merges main `c7bd0e6f`; `daf91a9a` adds test cases only. After the final Codex review ("do not ship", two ways around the selection), `b02dc4dc`, `86685b30`, `8b38d0d3` and `b975d077` tighten the selector, the verdicts and the reducers. They only add full runs and refusals, so the reduced runs above stay valid for inputs that still reduce. The merge keeps the selection and takes the review fixes of PR 389 (`303b8edc..e46ff8d3`): `bash` required for pinned scripts, the size and one-line checks of the publisher, the stricter weight list, and the format-2 evidence after an early failure. Active slice-1 vectors are now 422.

A "proven" row below is proven for the revision and fixture it names. It does not stand in for the final PR run.

## Runs

All are `pull_request` runs of the CI workflow. Run links are `https://github.com/kentonium3/agent-bus/actions/runs/<run ID>`. Attempt is 1 unless stated. "Base" is the first parent of the tested merge.

Code: **D1** = `db2d8614` (full-run workflow, before selection), **R1** = `80a218a2`, **R2** = `f9d9cb07` (delivered). Work: **real**, or **stand-in** (workload replaced by short or invented steps). Probe base = the named code with the permitted base changed to the probe branch.

| Label | Run ID | PR | Base / head / tested | Code, work | Run result |
|---|---|---|---|---|---|
| A1 names | [51484141521](https://github.com/kentonium3/agent-bus/actions/runs/51484141521) | 366 | `d72f2455` / `7f20e2db` / `4e13d12b` (from the PR record) | D1, stand-in | success |
| A2 skipped matrix | [51484148392](https://github.com/kentonium3/agent-bus/actions/runs/51484148392) | 367 | `d72f2455` / `99d207c1` / `209363fa` (from the PR record) | D1, stand-in | success |
| B cancel | [51484134095](https://github.com/kentonium3/agent-bus/actions/runs/51484134095) | 365 | `d72f2455` / `8bde83e8` / `e3fe0815` (reducer logs) | D1, stand-in | cancelled |
| C4 failed select | [51484157932](https://github.com/kentonium3/agent-bus/actions/runs/51484157932) | 368 | `d72f2455` / `c76cc1e5` / `28b36cf` | D1, stand-in | failure |
| F0 full | [51484165860](https://github.com/kentonium3/agent-bus/actions/runs/51484165860) | 369 | `d72f2455` / `db2d8614` / `ddecfd91` | D1, real | success |
| b1 prose | [51491521585](https://github.com/kentonium3/agent-bus/actions/runs/51491521585) | 370 | `2169d42a` / `f46e48f4` / `42071296` | R1 probe base, real | failure |
| b1second | [51492762181](https://github.com/kentonium3/agent-bus/actions/runs/51492762181) | 370 | `2e94be00` / `c7ea2a9e` / `a40e4702` | R1 probe base, real | cancelled |
| b2 API test | [51491532535](https://github.com/kentonium3/agent-bus/actions/runs/51491532535) | 371 | `2169d42a` / `b7cdc021` / `3dc8f42e` | R1 probe base, real | success |
| b3 contract | [51491559979](https://github.com/kentonium3/agent-bus/actions/runs/51491559979) | 374 | `2169d42a` / `ee04b809` / `aa36d936` | R1 probe base, real | success |
| c failed select | [51491545403](https://github.com/kentonium3/agent-bus/actions/runs/51491545403) | 372 | `d72f2455` / `d90a5b80` / `0ddceb2d` | R1, stand-in | failure |
| d suppressed step | [51491551986](https://github.com/kentonium3/agent-bus/actions/runs/51491551986) | 373 | `d72f2455` / `2453378a` / `e8cf01f0` | R1, stand-in | failure |
| b1r | [51495158559](https://github.com/kentonium3/agent-bus/actions/runs/51495158559) | 377 | `50bc2558` / `405f6a79` / `40776eb3` | R2 probe base, real | cancelled |
| b1r-moved | [51495276365](https://github.com/kentonium3/agent-bus/actions/runs/51495276365) | 377 | `b8e1633e` / `7f772020` / `c7c4f7f9` | R2 probe base, real | success |
| retry, attempts 1 and 2 | [51496367241](https://github.com/kentonium3/agent-bus/actions/runs/51496367241) | 378 | `d72f2455` / `079d1c6c` / `73e5d666` | R2, stand-in | failure, then success |
| redhyg | [51496374926](https://github.com/kentonium3/agent-bus/actions/runs/51496374926) | 379 | `b8e1633e` / `a76bc60a` / `cfc1938a` | R2 probe base, real | failure |
| reddoc | [51496381278](https://github.com/kentonium3/agent-bus/actions/runs/51496381278) | 380 | `b8e1633e` / `dcc0df86` / `50f87d4f` | R2 probe base, real | failure |
| redapi | [51496389642](https://github.com/kentonium3/agent-bus/actions/runs/51496389642) | 381 | `b8e1633e` / `bc409869` / `b2001a99` | R2 probe base, real | failure |
| plain | [51496400383](https://github.com/kentonium3/agent-bus/actions/runs/51496400383) | 382 | `f9d9cb07` / `95f3c7d3` / `5df58820` | R2 unmodified, real | success |
| narrowplus, attempts 1 and 2 | [51505090609](https://github.com/kentonium3/agent-bus/actions/runs/51505090609) | 386 | `31dbc78f` / `490ef261` / `648dcb83` | R2 probe base, real | failure, then success |
| moved | [51505097062](https://github.com/kentonium3/agent-bus/actions/runs/51505097062) | 388 | `31dbc78f` / `8d51a1f4` / `c7d0ae85` | R2 probe base, real | failure |
| docdel, attempt 2 | [51505093469](https://github.com/kentonium3/agent-bus/actions/runs/51505093469) | 387 | `31dbc78f` / `7873d321` / `9220c5f9` | R2 probe base, real | failure |
| broken | [51520176626](https://github.com/kentonium3/agent-bus/actions/runs/51520176626) | 396 | `3758b0a2` / `fed88278` / `13c8c7f7` | R2 probe base plus a failing selector, real | failure (`select`) |
| landing | [51513141768](https://github.com/kentonium3/agent-bus/actions/runs/51513141768) | 389 | `b00198d5` / `a14839fe` / `c4415736` | Sharding only, another tree, real | success |

`31dbc78f` is an exact one-line probe base on R2. `b8e1633e` is the R2 probe base plus one trailing comment in `ci.yml`, added as the moved-base change. It is not an exact one-line probe base. `3758b0a2` is R2 plus the permitted-base line and five lines in the selector that make it exit 1 inside the `select` job.

PR 389 (landing) is the sharding only. It has no selection (`select` only announces that every family runs), and its tree has 422 active vectors where the mission's probes have 420. It is not the mission's candidate.

### What the older code can still show

| Receipts | Effect of later changes |
|---|---|
| b1, b1second (R1) | R2 changes how the base is derived. b1second (full run on a stale event base) is the old behaviour and is superseded by b1r-moved. b1's reduced result is repeated by b1r-moved. |
| b2 (R1) | The selector is unchanged and the base had not moved. redapi repeats the same selection on R2. b2 stands for the passing narrow run. |
| b3 (R1) | Still a full run: the selector decides it. Shard and row work is unchanged. R2 removes the build cache from `select` and the reducers, so only their elapsed time can differ. |
| c, d (R1) | Guards, verdicts, job conditions and reducers are unchanged. Both were full by the preflight. They stand. |
| A1, A2, B, C4, F0 (D1) | Selection was added after them. Native row conditions are unchanged; the nine slot conditions gained the omit clause, and rows gained guards. Shard workflow, gate and verifier code are unchanged, so F0 timings apply. Cancellation (B) was not repeated on the delivered code. |

`git diff 80a218a2 f9d9cb07` changes `ci.yml` (base derivation, `cache: false`) and two test files.

## Observations

### Names, cancellation and failure (quickstart section 2)

| Observation | Run | Expected | Observed | Conclusion | Verdict |
|---|---|---|---|---|---|
| Matrix names | A1, A2 | Expanded names when run; record the skipped form | A1: three expanded names. A2: one skipped `Slice-1 vector gate (${{ matrix.os }})` | success | proven |
| Cancel while rows wait | B | No CI-owned name green or skipped | Three reducers failed. 16 native names absent; one cancelled entry per matrix. Nine slots skipped. `all-pending` succeeded | cancelled | proven on D1 |
| Cancel while rows run | b1second | No CI-owned name green or skipped | All 19 CI names present: 16 cancelled, 3 failed | cancelled | proven (R1) |
| Missing names block | A1 | Merge blocked | 16 names absent, PR 366 reported `BLOCKED` | success | proven |
| Failed select | C4, c | All rows and nine slots run; reducers verify | 28 other jobs succeeded on stand-in work; 415+5, 419+1, 420+0. c also published seven omissions before failing, and no row omitted | failure (`select`) | proven |
| Cancel a reduced run while the reducers work, first fix | [51557286043](https://github.com/kentonium3/agent-bus/actions/runs/51557286043) (PR 410) | No reducer green | All three green: GitHub skipped the `cancelled()` step | cancelled | failed, fix replaced |
| Same, delivered condition | [51558754939](https://github.com/kentonium3/agent-bus/actions/runs/51558754939) (PR 411), `b975d077` plus the probe base and sleeps | No reducer green | All three cancelled within 16 s; `test (ubuntu-latest)` cancelled | cancelled | proven |
| Suppressed step on a selected row | d | Only that row fails, naming the step | Only Slice-5 macOS failed, at its verdict step | failure | proven |
| 20 names, reduced and full PRs | 18 finished runs: C4, F0, b1, b2, b3, c, d, b1r-moved, retry, redhyg, reddoc, redapi, plain, narrowplus, moved, docdel, broken, landing | Each exactly once | 19 CI check runs once per run, plus one `all-pending` on the head; the set equals the 20 in the main ruleset | n/a | proven |

### Selection (quickstart section 2)

"Omitted" was checked at step level: only `guard` and `verdict` ran in an omitted native row. An omitted reducer ran its steps and all nine slots were skipped.

| Observation | Run | Expected | Observed | Conclusion | Verdict |
|---|---|---|---|---|---|
| Prose reduces | b1r-moved | Ubuntu test with hygiene, plus `all-pending`; rest omitted | As expected | success | proven |
| Prose reduces, first try | b1 | Same | Same omissions; Ubuntu test failed on the flaky `TestReadinessTiming` (#375) | failure | superseded |
| Base moved, event base stale | b1r-moved | Stays reduced, base = first parent | Event base `50bc2558`, derived base `b8e1633e`, reduced | success | proven |
| Seeded hygiene finding on prose | redhyg | Ubuntu test red at hygiene | Failed at the hygiene step (synthetic address in `docs/roadmap.md`, tree and range) | failure | proven |
| Broken document example | reddoc | Reader turns the check red | `TestAgentInstructionWaitCommandsAreSessionScoped` failed on Ubuntu; only that required check red | failure | proven |
| API test only | b2 | Three test rows and two slice-4 rows run; rest omitted | As expected, real work | success | proven (R1) |
| Failing API assertion | redapi | Selected checks red | 3 test rows and 2 slice-4 rows failed on the seeded assertion | failure | proven |
| Frozen contract edit | b3 | All families and nine shards | All ran, real work; 415+5, 419+1, 420+0 | success | proven (R1) |
| Ordinary, non-permitted base | plain | Full, delivered policy | All ran; reason "the base is not main" | success | proven |
| Retarget that PR to main | PR 382 | Record whether a run appears | Retargeted 03:38:32Z; no new run for that head, rechecked later. The recorded run was full | none | proven |
| Protected edit forces full | c, d, retry | Full | Preflight: "a protected file changes"; all rows ran (stand-in) | see runs | proven |
| Full-run trigger added to the narrow fixture | narrowplus | Full | Preflight: "a protected file changes". All ran, real work; 415+5, 419+1, 420+0. Attempt 1 failed only `test (windows-latest)` on the flaky `TestStubUnknownCommand` (#333); attempt 2 reran that job; all succeeded | success on attempt 2 | proven |
| Selection disabled on the narrow fixture | broken | `select` fails; every family runs | The selector exited 1 in step `decide`. The other 28 jobs succeeded, with the same steps and outcomes as plain; 415+5, 419+1, 420+0 | failure (`select`) | proven |
| Delete a test-read document | docdel | Full; the missing file is visible | `docs/collaboration.md` deleted. Selector: full, deleted prose. All nine shards and all rows ran; three test rows and two slice-4 rows failed only `TestAgentInstructionWaitCommandsAreSessionScoped`, file missing; 415+5, 419+1, 420+0 | failure | proven |
| Move a frozen contract into prose | moved | Full; the missing file is visible | `surfaces.md` moved to `docs/`. Selector: full, frozen input. All ran; three test rows and two slice-4 rows failed with `no such file or directory`; the other 14 CI checks succeeded | failure | proven |

In docdel and moved, each red row stopped at its failing step, so that row's later steps did not run. docdel attempt 1 was cancelled by the orchestrator after the Ubuntu test row failed; it is not counted. Attempt 2 ran all jobs again.

### Shards and retry (quickstart section 3)

| Observation | Run | Expected | Observed | Conclusion | Verdict |
|---|---|---|---|---|---|
| Nine shards cover the inventory per OS | F0, b3, plain, narrowplus, moved, docdel, broken | Each active ID once; approved exclusions only | Linux 420+0, macOS 419+1, Windows 415+5 | success (reducers) | proven |
| Same, sharding only on main's tree | landing | Same | Linux 422+0, macOS 421+1, Windows 417+5 | success | proven for that tree |
| Failed latest slot | retry, attempt 1 | Windows reducer red | `slot 2: latest result is "failure"` | failure | proven (stand-in) |
| Mixed-attempt retry | retry, attempt 2 | Only slot 2 and its reducer rerun; pass | Slot 2 from attempt 2, slots 1, 3, 4 from attempt 1; 415+5 | success | proven (stand-in) |
| Local shard reproduces hosted IDs | local, Linux 1/3 | Same IDs as the hosted slot | Pinned binaries, harness temporary roots, `nice -n 19`, `GOMAXPROCS=8`, delivered tree, `vectorgate --shard 1/3`. Exit 0, 139 passed, 0 excluded. IDs identical to slot 1 of plain, F0 and b3, compared from the local result file and again from the local log. Only the log is kept | exit 0 | proven |

The other eight slots were not reproduced locally. No local macOS or Windows reproduction was made.

### Preservation of tests and steps (C-003)

Main run 51478438246 (before the mission) against plain: each of the 16 native rows keeps every step with the same outcome and gains only the guard and verdict steps. This compares step names and outcomes, not test counts.

## Timing (quickstart section 4)

Elapsed is completion minus job start, setup included. Queue is job creation to job start. All slot rows are attempt 1. Times are UTC on 2026-12-24.

| OS, slot | F0 start to end | s | queue s | b3 start to end | s | queue s | plain start to end | s | queue s |
|---|---|---|---|---|---|---|---|---|---|
| Windows 1 | 01:38:23-02:03:14 | 1491 | 3 | 02:27:50-02:52:59 | 1509 | 8 | 03:00:28-03:23:19 | 1371 | 6 |
| Windows 2 | 01:38:22-02:04:09 | 1547 | 2 | 02:27:54-02:50:01 | 1327 | 12 | 03:00:33-03:31:23 | 1850 | 11 |
| Windows 3 | 01:38:23-01:59:59 | 1296 | 3 | 02:27:48-02:49:17 | 1289 | 6 | 03:00:28-03:23:32 | 1384 | 6 |
| Windows 4 | 01:38:23-02:04:43 | 1580 | 3 | 02:27:48-02:55:52 | 1684 | 6 | 03:00:28-03:25:20 | 1492 | 6 |
| Linux 1 | 01:38:26-01:52:14 | 828 | 6 | 02:28:04-02:41:17 | 793 | 22 | 03:00:27-03:12:50 | 743 | 5 |
| Linux 2 | 01:38:27-01:50:32 | 725 | 7 | 02:28:04-02:40:26 | 742 | 22 | 03:00:32-03:11:41 | 669 | 10 |
| Linux 3 | 01:38:26-01:50:51 | 745 | 6 | 02:28:02-02:41:32 | 810 | 20 | 03:00:29-03:14:23 | 834 | 7 |
| macOS 1 | 01:38:23-02:02:22 | 1439 | 3 | 02:47:04-03:09:29 | 1345 | 1162 | 03:00:41-03:23:48 | 1387 | 19 |
| macOS 2 | 01:38:23-02:01:24 | 1381 | 3 | 02:28:29-02:49:39 | 1270 | 47 | 03:05:48-03:28:12 | 1344 | 326 |
| **Windows maximum** (limit 2400) | | **1580** | | | **1684** | | | **1850** | |
| Wait for predecessor (`select`), all shards | | 9 | | | 23 | | | 15 | |
| Run creation to last job end, min | | 26.9 | | | 42.7 | | | 37.8 | |

Fourth real full run on the sharded gate: landing (PR 389, sharding only, 422 vectors, not the mission's candidate).

| OS, slot | landing start to end | s | queue s |
|---|---|---|---|
| Windows 1 | 05:03:28-05:31:04 | 1656 | 261 |
| Windows 2 | 05:00:36-05:29:01 | 1705 | 89 |
| Windows 3 | 05:04:43-05:24:36 | 1193 | 336 |
| Windows 4 | 05:04:30-05:33:40 | 1750 | 323 |
| Linux 1 | 05:03:48-05:18:54 | 906 | 281 |
| Linux 2 | 05:04:51-05:16:44 | 713 | 344 |
| Linux 3 | 05:04:51-05:18:49 | 838 | 344 |
| macOS 1 | 05:15:20-05:37:41 | 1341 | 973 |
| macOS 2 | 05:18:39-05:41:52 | 1393 | 1172 |
| **Windows maximum** | | **1750** | |

Its wait for `select` was 227 s: GitHub created the `select` job 165 s after the run, and it then waited 60 s for a runner. Run creation to last job end: 47.0 min.

Four more full runs did real work on all nine shards. Their Windows maxima were: narrowplus (attempt 1) 1851 s, moved 1948 s, docdel (attempt 2) 1751 s, broken 1797 s.

The longest Windows shard over all eight full runs took 1948 s (32.5 min), against the limit of 40 min. The unsharded median was 87.0 min. The account allows 5 macOS jobs at once, so with several runs in flight macOS queueing decides the total time (measured over the 45 CI runs of 2026-12-24, 00:00 to 07:00Z: macOS jobs waited 7.6 min at the median and 65 at most, Windows and Ubuntu jobs under 0.3 at the median). None of these is the final PR's run, so its timings are pending.

## Offline checks

Run on captured receipts. Negative inputs are synthetic copies.

| Check | Input | Result |
|---|---|---|
| TimingReceiptCheck, red | empty array; Windows slot 3 removed; maximum 2401 s | exit 1 each |
| TimingReceiptCheck, boundary | maximum 2400 s | exit 0 |
| TimingReceiptCheck, real | F0, b3, plain, landing, narrowplus (attempt 1), moved, docdel, broken | exit 0 each |
| `civerify`, passing captures | plain (three OSes), F0 Windows, retry attempt 2 | exit 0 each |
| `civerify`, red | on each capture above: missing outcome; equal-count duplicate (within a slot, across slots); unauthorized exclusion; failed latest slot (with and without the old manifest); removed slot; foreign run ID; foreign SHA; future attempt | exit 1 each |
| `civerify`, red | approved exclusion reported as pass (macOS, Windows) | exit 1 each |
| `civerify`, red | selected slot "skipped" (plain, Windows); retry attempt 1 as captured | exit 1 each |
| RequiredNamesCheck | raw check runs of the 18 finished runs, 20 names | pass |
| RequiredNamesCheck, red | one name removed or duplicated; `all-pending` removed; B and b1second with one CI conclusion set to success or skipped | fail each |
| MainOverlapCheck | every triple of the four earlier main runs | fail, no triple overlap |
| MainOverlapCheck, gate | main runs 51512157993, 51519032406, 51519043454 | `PASS` |
| MainOverlapCheck, red on the gate runs | third run marked cancelled; third run created after the first ended | fail each |
| MainOverlapCheck, controls | synthetic triple built from real job lists; the same with one red job | pass; pass |
| MainOverlapCheck, red | same tip twice; one job or the companion missing; one job skipped; third run cancelled or not overlapping | fail each |
| Gate tests | `go test` of `internal/buildgate`, `ciselect`, `civerify`, `vectorgate` on the delivered code | exit 0 |

## Merge gate (C-001)

The concurrency fix is on main (`5e3c0491`, PR 357, merged 21:01:06Z on 2026-12-23).

**Does a finished red run count? This is the author's reading, not a ruling.** The spec asks that each tip "have each finished full verification" and "receives the full suite and a conclusion". So a red run counts if every job reached success or failure: the gate is about no run being displaced, not about green. A cancelled run, or a skipped or missing job, does not count. One limit: a red job stops at its failing step, so its later steps did not run.

The check also requires three distinct tips, the 19 CI jobs and `all-pending` once each, and the first run still active when the second and third were created.

Earlier main runs. At most two ran at once, so they do not meet the gate.

| Run ID | Tip | Created to last update | CI jobs | `all-pending` |
|---|---|---|---|---|
| [51437109359](https://github.com/kentonium3/agent-bus/actions/runs/51437109359) | `5e3c0491` | 12-23 21:01 to 22:27 | 19 success | success |
| [51445211509](https://github.com/kentonium3/agent-bus/actions/runs/51445211509) | `c1920d46` | 12-23 21:44 to 23:26 | 18 success, `test (windows-latest)` failed | success |
| [51455459305](https://github.com/kentonium3/agent-bus/actions/runs/51455459305) | `b086c2c3` | 12-23 22:40 to 12-24 00:20 | 19 success | success |
| [51478438246](https://github.com/kentonium3/agent-bus/actions/runs/51478438246) | `d72f2455` | 12-24 01:01 to 02:50 | 19 success | success |

The gate triple, all `push` on main, attempt 1, with the workflow that was on main before the sharding landed:

| Run ID | Tip | Created | Last update | CI jobs | `all-pending` |
|---|---|---|---|---|---|
| [51512157993](https://github.com/kentonium3/agent-bus/actions/runs/51512157993) | `b00198d5` | 04:48:17 | 06:28:06 | 19 success | success |
| [51519032406](https://github.com/kentonium3/agent-bus/actions/runs/51519032406) | `74780ee9` | 05:35:47 | 07:03:42 | 19 success | success |
| [51519043454](https://github.com/kentonium3/agent-bus/actions/runs/51519043454) | `3673df0b` | 05:35:51 | 09:04:37 | 19 success | success |

The second and third runs were created while the first was active, and no run ended before 06:28:05Z. MainOverlapCheck: `PASS`. No job was red, so the reading above was not needed. Verdict: **proven**.

## Success criteria

| Criterion | Verdict | What is missing, and why |
|---|---|---|
| SC-001 | merge gate proven; rest pending (project lead) | Positive control on a main push, scheduled and manual runs: possible only after landing |
| SC-002, NFR-001 | pending (orchestrator) | Met on eight full runs. The final PR's run does not exist yet |
| SC-003, NFR-002 | proven | Note: retry shown on stand-in work; one Linux slot reproduced, none on macOS or Windows |
| SC-004 | proven on probes | Real main-target PR (project lead): possible only after landing |
| SC-005 | probe parts proven; pending (orchestrator) | The final PR's full run |
| SC-006 | proven | Note: name and waiting-row cancellation probes used D1; running-row cancellation used R1 |
| SC-007 | proven | None |

## After landing

Owner: **project lead**. All are pending. Due after landing and before the first rollout. The orchestrator collects the receipts for the lead and appends them here or links them from the final PR.

| Check | What to record | Verdict |
|---|---|---|
| Scheduled full run on default main | Run ID, event, tested SHA, nine shards, hygiene, frozen validation and `TestFrozenRunMatchesIndex` in the three test rows, conclusions | pending |
| Manual dispatch for the rollout candidate (SHA to be fixed after consolidation) | Same fields | pending |
| Real reduced PR to main | Reduced work, 20 names | pending |
| Same revision pushed to main | Every family runs | pending |
| Protected-main enforcement | Required checks block a red or incomplete PR | pending |
| A red nightly | Project lead investigates | standing duty |
