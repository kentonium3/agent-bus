# CI throughput

Mission `ci-throughput-01MAJ615` · baseline `bc94a761` · revised 2026-12-23

Windows slice 1 usually finishes last. Across six green runs its unsharded median was 87.0 minutes, versus 43.6 on macOS and 37.6 on Ubuntu. Divide that gate first. Accept a longest Windows shard of **40 minutes or less, including setup**. Report queue delay separately. The estimate is about 23 minutes. The earlier study estimated a 13% job-minute saving and no change for 20 of 24 PRs under its own replay rules. Keep the selection boundary small.

## Run policy and delivery

Main concurrency is an external prerequisite (see #357). The separate fix groups non-PR runs individually and retains PR supersession. It is pending at planning time. Before shipping any reduction, verify it is present on main and collect three real overlapping main pushes that each reach a completed full result. Inspect their tip SHAs, job inventories and conclusions. A probe branch cannot establish this release gate. Preserve the landed policy when integrating the final PR.

WP01 adds the daily 03:17 UTC full run and manual pre-rollout full dispatch. It ships with the rest of the mission in one PR. Keep the companion's direct PR/main triggers and unconditional `all-pending` job. CI calls it for nightly/manual only. Verify the resolved dispatch SHA is the rollout candidate. Main, scheduled and manual events bypass PR reductions.

## Job graph and names

```text
CI event → select (only a validated PR can reduce work)
           ├─ existing 16 test, slice-4/4a/5/6 and tmux matrix rows
           │    each starts → applicable steps → required verdict
           │    test (ubuntu-latest) always includes hygiene
           └─ nine slice-1 calls (Windows 4, Ubuntu 3, macOS 2)
                → three OS reducers named Slice-1 vector gate (OS)
Companion → all-pending (always executes)
```

The 16 original non-sharded entries always start on their named native runners. Their existing full commands, OS probes, repetitions and failure semantics stay together. Only slice 1 needs three new reporters. A final always-evaluated step checks that the critical test/gate steps actually succeeded when selected or skipped when deliberately omitted. Normal setup/build failures already fail the job. Preserve the full tracked-tree and commit-range hygiene scan, permissions, private-pattern handling and blocking/advisory distinctions in the required Ubuntu test row. See [all 20 identities and verdict rules](contracts/jobs.md).

## Family selection

An ordinary prose-only PR runs the *whole* Ubuntu test job plus the companion. Every Go change runs the *whole* test family on all three OSes, so Go's ordinary tests, tagged checks and tree scanners stay together. A vector or tmux family runs as a unit across its original OSes. There are no selected-package commands.

On PRs, validate the event's base, head and tested merge parents with Git before running selection code. Inspect merge-base→head and actual-base→merge diffs, including both rename paths. A workflow or selector self-edit, ambiguous history, a new/deleted package, contract, embed, fixture, module/build input or unknown data goes full. Shared production inputs and non-test code linked into the shipped binary on any OS also go full. PR review remains necessary because a PR can rewrite its own workflow.

For eligible Go edits, intersect changed package owners with each family's program and test dependencies across its actual OS/tag contexts. A test-file edit selects the families directly testing its owner, including subprocess-driven tests; other packages import its production build. Account for direct source reads separately. For example, slice 4 runs the API test that parses production sources across `internal/`. Local tests of the roots table should use both positive and negative controls, including activated/parked driver IDs. [Classification and output contract](contracts/path-rules.md) · [Family roots](contracts/family-roots.md)

Publish seven validated family outputs for this run, without an attempt token. Only the literal omission value from a successful, complete PR decision can skip work. Missing or invalid selection starts full verification even after upstream failure. Every required name is emitted; the independent companion never consults selection.

## Slice-1 execution and completeness

Add one-based `--shard i/N` to vectorgate. Without it the same full invocation works as today. Partition the complete `selectVectors` expectation map, including declared exclusions, before filtering runnable IDs. Deterministically sort by descending per-OS weight then ID. Put each ID into the least-loaded bin, breaking ties by size then index, with positive default cost for every unlisted vector. An empty runner filter means *all* in `run.Run`: never call it for an exclusion-only shard. Keep `classify` against the shard's expectation. Each worker builds the same logical-clock candidate and pinned format-2/4 binaries and runs all assigned cases under the existing 15-minute per-vector deadline and zero-gap policy. Only the owner of the migration probe produces its targeted launch diagnostic. A diagnostic rerun cannot repair the original outcome.

Use nine explicitly named calls to one local reusable workflow. Each exports one compact versioned result file as a job output. Three always-evaluated Linux reducers depend directly on their own 2/3/4 calls; this avoids shared matrix-output races and a new download action. Require the exact slots, each slot's latest native success, the expected run ID/SHA/OS/count, and the actual classified vector outcomes. Enumerate all active IDs independently from frozen suites without using assignment code. Require exactly one outcome per ID per OS; only the independently pinned ID/OS exclusions can replace a pass. Reject missing, extra, duplicate or wrongly excluded IDs, stale outputs, failures and gaps. On a proven skip require all expected calls skipped and no evidence; on fallback require all workers and valid evidence. A retry may reuse the latest successful sibling outputs from earlier attempts of this same run and SHA. An older pass cannot override a later failure.

The owner checked the baseline inventory against run 51369260873. Of 414 active IDs, Linux passes 414, macOS passes 413 with one exclusion, and Windows passes 409 with five exclusions; four parked IDs sit outside the active inventory. Counts are illustrative. The live inventory determines completeness.

Workers can reproduce one shard locally on the matching OS:
```sh
go run ./internal/buildgate/vectorgate --shard 1/4 --logical-time \
  --bin "$CANDIDATE" --secondary-bin "$FORMAT2" --secondary-format4-bin "$FORMAT4" \
  --select all-ci --require-zero-gaps --vector-timeout 15m docs/design/slice-1-contracts
```
Run every index with identical inputs for full coverage. Separate hosted runners avoid the local port-allocation race when workers share a host.

## Acceptance and risks

Keep a small, non-authoritative hosted matrix probe comparing expanded versus job-level skipped names, even though required names never depend on that behavior. The final PR links three actual feature-target PRs for a prose edit, a test-only Go edit and a contract edit. Show each executed scope, all required names, actual per-shard and queue times and the full run on the workflow-changing final PR. A feature-target run proves names and outcomes; use protected main to observe enforcement.

Stop acceptance if the slowest Windows job exceeds 40 minutes, a required check is absent, or missing work passes. Tune weights on measured runner times without changing coverage. A pure hash split estimates 27.9 minutes before setup versus 22.3 balanced. Extra macOS shards compete for five slots already serving seven jobs in an unsharded run. New cross-file readers need review, hosted queueing can dominate wall time, and a full main run still takes time after merge. Recovery is to force all PRs full while retaining per-run main isolation. No product or harness-timing change (see #320).
