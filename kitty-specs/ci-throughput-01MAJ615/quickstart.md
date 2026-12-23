# CI throughput verification

Use this procedure on the implemented branch. The hosted results are evidence to collect. For every probe, save the event, target, base/head/tested SHAs, run link and attempt. Compare the job list, step outcomes and package results with the [job contract](contracts/jobs.md). Attach evidence to the final PR.

## 1. Prove the full-run policy before enabling reductions

**FR-001, FR-002, C-001, SC-001.** Before shipping any reduction, verify that the independent concurrency fix is on main (see #357). Collect **three real overlapping pushes to main after that fix**. The first run must still be active as the second and third arrive. Save all three tip SHAs, run IDs, creation/start/completion times, conclusions and full job inventories, including the companion. Each must finish its own full verification. A missing, displaced or cancelled run or a branch simulation leaves the shipping gate open. As a positive control after landing, a docs-only main push must still run everything although an equivalent PR reduces.

WP01 adds the daily full run and manual full run in this mission's single main PR. Keep it free of concurrency edits and selection. Once registered on default main, observe a real scheduled full run and manually dispatch CI for a known rollout revision. Confirm all original families, frozen checks and hygiene complete on the recorded SHA. Retain those receipts as post-landing evidence and match the manual SHA to the candidate before rollout.

## 2. Check selection locally, then demonstrate it on a PR

Run the ordinary Go tests for the planned CI tooling:

```sh
go test ./internal/buildgate/ciselect ./internal/buildgate/civerify ./internal/buildgate/vectorgate
```

At the event's tested merge checkout, set `BASE` to its actual target tip, `HEAD` to the PR head and `MERGE` to the tested merge commit. Use these immutable values from each feature-target child PR:

```sh
go run ./internal/buildgate/ciselect --base "$BASE" --head "$HEAD" --merge "$MERGE"
```

**FR-006, FR-007, FR-008, FR-009, FR-010, FR-011, NFR-003, C-002, C-004, SC-004, SC-005, SC-006, SC-007.** Against the same implemented feature target, open three child PRs containing only the indicated edits. For each decision compare the seven family outputs with the jobs' actual gate/test step outcomes. Only the exact string `0` authorizes the corresponding omission. The Ubuntu test row and `all-pending` always execute. On any Go edit all three complete test rows execute.

| Real child PR | Required outcome |
|---|---|
| Existing prose, e.g. `docs/roadmap.md` | The entire Ubuntu test job, including whole tracked-tree and commit-range hygiene, and both companion checks execute. The macOS/Windows test workload and all six vector/tmux families skip. On the same fixture seed one harmless synthetic **blocking** detector case from `internal/hygiene/scan_test.go`. Observe the red Ubuntu required check. |
| A test-only edit to `internal/api/enroll_advance_acceptance_test.go` | The complete test family and slice 4 execute with their original OS coverage. Preserve the tagged hosted checks in slice 4. The other five vector/tmux families skip. On a disposable variant make a selected test fail and observe the red check. |
| A valid frozen contract change | Every family executes, including all nine native slice-1 workers. The final workflow-changing PR must itself also run full. |

**Replay fixtures.** Use the exact paths in the supplied qualifying list as selector regression inputs. Baseline expectations, excluding the always-running companion, are `344 → test + slice 4` (API is a tested root), `326 → test + slice 4a` and `300 → test + slice 4a` (active wake driver). Slice 6's service driver is parked. `336 → full`: the retrospective YAML and status JSONL beside the Markdown make it a mixed non-prose change. These are predictions to check against the implemented selector.

**Boundary and failure controls.**

- On a disposable prose PR, change `docs/collaboration.md`, then break a session wait example's conversation qualifier. The Ubuntu CLI test must fail. Likewise break a superseded note in a design document checked by TestFR016. Deleting a referenced design link target must trigger full and expose the dangling link. Shipped skills and contracts always run full. Review the prose grant if a future reader requires another OS or build tag.
- With a narrow fixture, add a shared or release-linked non-test Go change, module file, selector edit or workflow edit individually and verify full execution. Exercise the same selector with a feature-target merge, deleted package, contract renamed to prose, unknown data, missing history, mismatched merge parents, empty diff and failed `go list`. None grants a reduction. Include a crossed OS/tag import, external test package, same-package test export and active named driver in the family fixtures.
- Force the selector to fail before final publication and observe the baseline full path, including all shard calls. Inject missing, malformed or stale decision data at the publication boundary; no omissions may be published. At native rows, shard calls and reducers, a missing switch or whitespace in one field must run everything. For a valid set only literal `0` permits the specified omission. Cancel or suppress one selected critical step with the rest green: its required job must fail.

**Required names.** On an unmerged probe branch, use a single three-OS matrix with the legacy display name `Slice-1 vector gate (OS)`. Replace that producer for the probe only, so there is no duplicate name on the tested SHA. Run the matrix once expanded and once skipped by a job-level condition. Capture the actual GitHub check-run names and conclusions for both SHAs, including any missing OS names. On the real full and reduced runs, match all 20 literal required identities exactly once against the main ruleset. For each retain the tested SHA, executed scope or authorized omission, and conclusion. A feature-target PR proves emission. Observe enforcement on protected main using a PR into main after the policy is active: the successful reduced fixture satisfies the CI requirements and the blocking fixture leaves its required check red. Preserve the configured ruleset.

## 3. Verify native shards and the reducer

**FR-003, FR-004, FR-005, NFR-002, C-003, SC-003.** Use the matching native OS and same tested SHA as CI. Use absolute executable paths. Build `CANDIDATE` from that SHA with `go build -tags contractclock` on `./cmd/agent-bus`. Build the same command without tags at the workflow's format-2 and format-4 pins for `FORMAT2` and `FORMAT4`. At the baseline those pins are `7e40c52ca0e811e298ecc13864478b6ed42851e0` and `218db5506eb0c79b94e8ec4179a0628713f6fe15`, respectively. From the tested tree, reproduce Windows shard 1:

```sh
go run ./internal/buildgate/vectorgate --shard 1/4 --logical-time \
  --bin "$CANDIDATE" --secondary-bin "$FORMAT2" --secondary-format4-bin "$FORMAT4" \
  --select all-ci --require-zero-gaps --vector-timeout 15m docs/design/slice-1-contracts
```

For a machine-readable local capture, add `--result-file "$RESULT_FILE"` and set `GITHUB_SHA` to the tested SHA, `GITHUB_RUN_ID=1` and `GITHUB_RUN_ATTEMPT=1`. Compare IDs and dispositions with hosted slot 1. The local run metadata is synthetic. Repeat for all indices using 4 on Windows, 3 on Ubuntu and 2 on macOS. Omit `--shard` to check the original whole-gate behavior. Compare each OS union with an independent enumeration of active frozen IDs and approved exclusions. At the verified baseline the 414 active IDs yield 414 passes on Linux, 413 passes and one exclusion on macOS, and 409 passes and five exclusions on Windows. Four parked IDs stay outside that inventory. Compare the before/after diff and full-run steps for preservation of tests, rehearsals, exclusions and harness timing.

Run the production verifier against a passing capture. `WORKERS` is the verifier's JSON input combining every slot's native conclusion and unmodified manifest string; use metadata from that attempt.

```sh
go run ./internal/buildgate/civerify shards --contracts docs/design/slice-1-contracts \
  --goos "$GOOS" --count "$COUNT" --sha "$MERGE" --run-id "$RUN_ID" \
  --attempt "$ATTEMPT" --workers "$WORKERS"
```

Exercise a hosted retry in the **same run** on one revision. Rerun a failed shard and its dependent reducer; retain the successful untouched siblings. Each slot's latest successful output must count once, including an earlier attempt for an untouched sibling. If the latest retry fails, the reducer must fail even when that slot had an earlier success. Save run ID, tested SHA, slot results and attempt numbers for both outcomes.

Run the same verifier on copies of the good capture. Drop one outcome with all workers green, replace one ID by a duplicate at equal count, remove a slot, falsify an exclusion, substitute a foreign run/SHA or a future attempt, or use a different candidate/pin/reducer checkout with the original event metadata. Each control must turn the required result red. On a genuine slice-1 omission verify that every slot is skipped with no manifest.

## 4. Measure and publish

**NFR-001, C-004, SC-002.** Use the final workflow-changing PR's **full** run. For each of the nine native jobs, save its OS, slot, attempt, start, completion, elapsed job time (completion minus start, including setup), and queue delay from GitHub. Report gate-only timing separately if available. If using timestamps to derive queue delay, start at the time the native job became eligible. Run creation to job start also includes predecessor work. Record that interval separately when evaluating the full-run critical path.

Publish the four Windows durations and their maximum alongside the other five shard timings and queue delays. The Windows maximum must be **40 minutes or less**, excluding queue and including setup. Compare with the measured 87.0-minute unsharded Windows median. A gate-only timer or model estimate cannot establish acceptance. Link the three child PRs, full final run, matrix-name comparison, and success/failure controls. Explicitly identify any post-landing observation still outstanding.
