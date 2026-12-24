# CI throughput

> **2026-12-24: the job skipping described here was dropped.** Only the shards and the nightly and manual runs are on `main`. See [what was delivered](delivery.md).

Mission `ci-throughput-01MAJ615` · baseline `bc94a761` · revised 2026-12-23

Windows slice 1 usually finishes last. Across six green runs its unsharded median was 87.0 minutes, versus 43.6 on macOS and 37.6 on Ubuntu. Divide that gate first. Accept a longest Windows shard of **40 minutes or less, including setup**. Report queue delay separately. With the supplied per-OS costs the longest modelled Windows worker takes about 24 minutes before setup. The historical study estimated a 13% saving under its replay rules. All observed Go-selection wins are test-only edits.

## Run policy and delivery

Verify the external concurrency fix on main (see #357) and collect three real overlapping main push runs, each complete and full at its own tip, before shipping any reduction. Preserve its per-run grouping outside PRs. Add a daily 03:17 UTC schedule and manual dispatch in the first workflow package, D1. Neither uses PR selection. After landing and before the first rollout, the project lead collects one real scheduled run and a manual run at the rollout candidate SHA. The project lead investigates red nightlies.

Leave `contract-test-run.yml` untouched. It supplies `all-pending` on PRs and main pushes. On schedule and dispatch the three full test rows already validate the frozen package and execute TestFrozenRunMatchesIndex via `go test ./...`.

## Job graph and required names

```text
CI → select (full unless an eligible main-target PR)
     ├─ 16 native matrix rows → one guard per row → work → always-evaluated verdict
     │   └─ the Ubuntu test row always runs the complete job, including hygiene
     └─ 9 native slice-1 calls (4 Windows, 3 Ubuntu, 2 macOS)
         └─ 3 always-evaluated reducers own the 3 slice-1 names
Independent PR/main workflow → all-pending
```

Keep existing full commands, runner labels and artifacts. Three reducers suffice because each of the 16 fixed native rows owns its existing required name. Give every step in these 19 CI-owned producers an ID. The verdict reads raw prior outcomes from `toJSON(steps)`. On a selected row, any skipped step outside that row’s short conditional allowlist fails the check. On an omitted row, the guard must succeed and the workload must all skip. A failed or cancelled run cannot earn a passing verdict for an authorized omission. [Exact names and verdict rules](contracts/jobs.md)

D1 combines the skipped-matrix-name experiment with a cancellation experiment on a separate head run. Hold the selector until native rows are waiting. Start with `!cancelled()`; keep it only if waiting rows conclude cancelled. Otherwise use `always()` with an explicitly failing cancellation verdict and repeat. All nine slot calls use the same D1-tested status function as the 16 native rows so a failed selector still schedules full work. Reducers always use `always()`. Record every required conclusion, including the independent companion. Any successful or skipped CI-owned check (19 names) leaves the criterion unmet; a missing name must block the merge (ruling of 2026-12-24). The probe settled on `!cancelled()`. The companion’s independent result stands on its own complete work.

## Selection

The inline workflow preflight owns the permitted base (`main`), event/merge identity and protected self-edit paths. Every other base gets full CI because retargeting a PR need not create a new run. Inspect both sides of merge-base→head and actual-base→tested-merge differences, including moves and former owners. A protected path forces full before PR selection code runs. The Go selector uses positive classifications and defaults unknown inputs to full. An import assertion keeps its dependencies in the standard library.

| Eligible change on main-target PR | Work |
|---|---|
| Ordinary docs or regular mission records under `kitty-specs/`, including mission `contracts/` | Complete Ubuntu test job and independent companion. Mission extensions are .md, .json, .jsonl, .yaml, .yml, .txt and .gitkeep. Scripts run full. |
| Only ordinary `_test.go` changes, optionally with prose | All three complete test rows, plus every whole family with a direct tested owner or an explicit matching source-reader edge. |
| Other changes, ambiguity or selection failure | Full. Frozen product contracts, shared production code, module/build inputs, fixtures and CI self-edits always take this path. |

C needs no dependency queries. Read the reviewed native family roots and derive the seat-entry join from the tested tree’s active vectors and named drivers. Kent dropped F on 2026-12-23 (relayed by the project lead): every production edit runs full, and nothing queries dependency closures. [Path rules](contracts/path-rules.md) · [Roots](contracts/family-roots.md)

The publisher's Bash step checks the selector exit status and uses the existing jq to check exact tested SHA and all seven family-specific values. Only a validated `omit:<own family>` grants an omission. Each job computes its decision once. A new ordinary Go test line-scans both workflows for local Go arguments/tags, family guards, step IDs and pin drift. Unknown syntax fails the test. The format-2 SHA must match across both workflows and the vectorgate README. Only the worker workflow defines format 4.

## Slice-1 execution and completeness

Add one-based `--shard i/N` to vectorgate. Without it the same full invocation works as today. Partition the complete `selectVectors` expectation map, including declared exclusions, before filtering runnable IDs. Deterministically sort by descending per-OS weight then ID. Put each ID into the least-loaded bin, breaking ties by size then index, with a 2-second default. Seed each OS from the supplied costs at or above eight seconds and test that every named weight is an active ID. An empty runner filter means *all* in `run.Run`: never call it for an exclusion-only shard. Keep `classify` against the shard's expectation. Each worker builds the same logical-clock candidate and pinned format-2/4 binaries and runs all assigned cases under the existing 15-minute per-vector deadline and zero-gap policy. Only the owner of `st-migrate-format-2` produces its launch diagnostic or its incomplete-evidence summary line. A diagnostic rerun cannot repair the original outcome.

Use nine explicitly named calls to one local reusable workflow. Each exports one compact versioned result file as a job output. Three always-evaluated Linux reducers depend directly on their own 2/3/4 calls; this avoids shared matrix-output races and a new download action. Require the exact slots, each slot's latest native success, the expected run ID/SHA/OS/count, and the actual classified vector outcomes. Enumerate all active IDs independently from frozen suites without using assignment code. Require exactly one outcome per ID per OS; only approved ID/OS exclusions can replace a pass. The reducer and the existing vectorgate policy test import the same data-only exclusion pin. Worker classification and reducer enumeration stay independent. Reject missing, extra, duplicate or wrongly excluded IDs, stale outputs, failures and gaps. On a proven skip require all expected calls skipped and no evidence; on fallback require all workers and valid evidence. A retry may reuse the latest successful sibling outputs from earlier attempts of this same run and SHA. An older pass cannot override a later failure.

The owner checked the baseline inventory against run 51369260873. Of 414 active IDs, Linux passes 414, macOS passes 413 with one exclusion, and Windows passes 409 with five exclusions; four parked IDs sit outside the active inventory. Counts are illustrative. The live inventory determines completeness.

Workers can reproduce one shard locally on the matching OS:
```sh
go run ./internal/buildgate/vectorgate --shard 1/4 --logical-time \
  --bin "$CANDIDATE" --secondary-bin "$FORMAT2" --secondary-format4-bin "$FORMAT4" \
  --select all-ci --require-zero-gaps --vector-timeout 15m docs/design/slice-1-contracts
```
Run every index with identical inputs for full coverage. Separate hosted runners avoid the local port-allocation race when workers share a host.

## Acceptance and risks

Once the candidate scope is settled, branch from the exact delivery candidate for hosted selection evidence and change **one line on the probe base only**, substituting its name for the permitted main base. Show the one-line diff before opening the prose, test-only and frozen-contract child PRs. Do not merge the probe override or modify the delivery candidate afterward. Separately exercise the delivered policy on an ordinary feature base. Link the actual job scopes, names, timings, queue delays and red controls to the full final PR.

Stop acceptance for missing coverage, unmet cancellation evidence or a slowest Windows worker over 40 minutes. The five-slot macOS limit and runner queues remain critical-path risks. Record new filesystem readers or subprocess drivers when they are introduced. Rollback is to force all PRs full while preserving the external main concurrency policy. Harness timing and product changes are outside scope (see #320).
