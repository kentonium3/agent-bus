# What this mission delivered, and what it did not

Written 2026-12-24.

- **Delivered:** the slice-1 gate runs in nine parallel parts ("shards"), and CI runs in full every night and on request. This landed with PR #389 (`ee6fb7bc`).
- **Not delivered:** skipping jobs. Every pull request still runs everything.

Kent decided on 2026-12-24 to drop the skipping, because two reviews in a row found ways to get a broken change past it. The spec, plan and contracts in this folder still describe it. They are kept as a record, not as a description of today's CI.

## Requirement by requirement

| Requirement | Delivered? | State on `main` |
|---|---|---|
| FR-001 Every push to `main` finishes | Yes, by PR #357 | This mission kept it. Three overlapping runs each finished: 51512157993, 51519032406, 51519043454. |
| FR-002 Nightly and manual full runs | Triggers only | On `main` since PR #389. The first runs are still to be checked (issue #409). |
| FR-003 Slice 1 in parallel | Yes | Four Windows, three Ubuntu and two macOS shards, one result per system. |
| FR-004 Prove complete results | Yes | A missing, double, unexpected or wrongly excluded vector fails the system's check. So does a missing shard. |
| FR-005 Reproduce a shard locally | Yes | `vectorgate --shard i/N`. Compared with CI for one Linux shard only. |
| FR-006 Short runs for prose and mission records | **No** | They run everything. |
| FR-007 Choose jobs by changed package | **No** | Every change runs everything. |
| FR-008 Full run when in doubt | Not needed | Every run is full. |
| FR-009 Merge-safe check results | In part | All 20 required names report, and an incomplete shard result blocks the merge. Reasons for skips do not exist, because nothing is skipped. |
| FR-010 Hygiene on every pull request | Yes | It was so before, and stays so. |
| FR-011 Correct change boundary | **No** | Part of the skipping. |
| NFR-001 Longest Windows shard at most 40 minutes | Yes | 29.2 minutes in the run of PR #389 (51513141768). The unsharded job took 87.0 minutes at the median. |
| NFR-002 Every vector accounted for | Yes | 422 active vectors on each system in that run, approved exclusions included. |
| NFR-003 Visible decisions | Not needed | There are no decisions to show. |

| Constraint | State |
|---|---|
| C-001 Prerequisites | The concurrency fix was on `main` and proven before anything could skip. |
| C-002 The 20 check names | Unchanged. |
| C-003 No test removed, no product change | Kept. |
| C-004 Evidence for skipping in the final pull request | Dropped with the skipping. |

| Success criterion | Result |
|---|---|
| SC-001 | Overlapping pushes proven. The nightly and the manual run are open (#409). The comparison with a shortened pull request is dropped. |
| SC-002 | Met by the run of PR #389. |
| SC-003 | Met. The retry of a single shard was shown with stand-in work. |
| SC-004, SC-005, SC-007 | Dropped. They were shown on probe branches only. |
| SC-006 | Names and cancellation of full runs were proven on probes. The part about shortened runs is dropped. |

## Why the skipping was dropped

A required check must not be green while a full run would fail. Codex (`gpt-6.2-astra`, high effort) reviewed the whole change twice on 2026-12-24 and said "do not ship" both times.

| Round | Commit | A broken change could get through by |
|---|---|---|
| 1 | `32ac640f` | a test file with a build tag that only a skipped job compiles |
| 1 | `32ac640f` | a document whose file name Windows cannot check out |
| 2 | `4961b712` | a folder named `go.mod` under `docs/`, which hides a file that Windows code embeds |
| 2 | `4961b712` | an unusual space between two embedded file names, which the selector misread |

Round 1 also had two major and two minor findings. All six were fixed, and round 2 confirmed that. Both cases of round 2 need an earlier pull request that adds a Windows-only Go file. Both were reproduced and **not** fixed: the project lead had set the limit that a second failure ends the attempt.

The gain was small for the risk: with the final rules, 11 of the last 60 merges would have run shorter. The selector and its tests are about 2,800 lines.

## Where the code is

- **Branch:** `feat/ci-throughput`, tip `4961b712bec2257b0925269f3397b8b3620921dc`. It has no pull request and must not be merged. It also holds the workflow with the skipping.
- **Mission status:** the files here say that all six packages are done. That is true for this branch, not for `main`: the selector (WP03) and its workflow (WP05) never landed. The commit named in `meta.json` is on the branch only.
- **Probes:** all probe pull requests are closed.

## What is left

- **Issue #409:** the first nightly run and one manual run. The project lead owns both.
- **Issue #422:** remove the job `select` from `ci.yml`. PR #389 left it as a placeholder for the skipping. It does no work, but every other job waits for it.
- **Nightly and manual runs do not run `all-pending`.** That check belongs to pull requests and pushes. The two tests behind it also run in the three `test` jobs, so nothing is missed.
