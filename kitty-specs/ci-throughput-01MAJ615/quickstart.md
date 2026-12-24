# CI throughput verification

> **2026-12-24: the job skipping described here was dropped.** Only the shards and the nightly and manual runs are on `main`. See [what was delivered](delivery.md).

Use this procedure on the implemented branch. Use disposable test roots and harness-managed processes for local gates, with no connection to a live agent-bus server. The orchestrator performs all hosted operations and supplies the receipts. For every probe, save the event, target, base/head/tested SHAs, run link and attempt. Compare the job list, step outcomes and package results with the [job contract](contracts/jobs.md). Attach evidence to the final PR.

## 1. Separate the shipping and rollout gates

**FR-001, FR-002, C-001, SC-001.** Before shipping any reductions, verify that the external concurrency fix is on main (see #357). Record three overlapping real main pushes after it: the first must still be active when the second and third arrive. Capture tip SHAs, run IDs, creation/start/completion times, conclusions and full job inventories including the companion. Each tip must finish its own full suite. Retain a positive control after landing: an edit that demonstrates reduction on a main-target PR still runs every family when pushed to main.

After landing **and before the first rollout**, the **project lead** records one actual nightly full run on default main and one manual full run at the candidate SHA. Both events need the workflow on the default branch. Verify frozen slice-1 validation and TestFrozenRunMatchesIndex in the three native test rows. The independent companion runs on PR/main pushes only. The **project lead** investigates red nightlies.

## 2. Probe names and cancellation early, then verify selection

**D1, before enabling reductions (FR-009, C-002, SC-006).** Use a disposable workflow branch. Compare one executing three-OS legacy slice-1 matrix with an otherwise identical job-level skipped matrix on separate SHAs. Record the actual check names and conclusions, including absent OS names. Avoid two producers with the same name on a SHA.

In the same probe series, hold a disposable `select` job on a fresh head while all 16 native rows wait. Cancel that CI run without pushing another commit. Record the SHA, time of cancellation, both workflow run IDs, state at cancellation, and terminal names and conclusions of **all 20** required checks. Keep `!cancelled()` only if the waiting native rows conclude cancelled. Otherwise repeat using `always()` with an explicit failing cancellation verdict. The reducers always use `always()`. Record the observed choice and receipts in the jobs contract. Any of the 19 CI-owned names successful or skipped, or missing without blocking the merge, leaves the criterion unmet (reworded 2026-12-24). The untouched companion is a separate run and may finish green on its own complete work. Separately fail selection without cancelling the run. Verify that all nine slot calls and the 16 native rows start full work under the same D1 status function, and that all three reducers validate the results.

**Local checks (FR-006–FR-011, NFR-003, SC-004–SC-007).** Exercise the ordinary Go tests and selector from the tested merge checkout:

```sh
nice -n 19 env GOMAXPROCS=8 go test ./internal/buildgate ./internal/buildgate/ciselect ./internal/buildgate/civerify ./internal/buildgate/vectorgate
nice -n 19 env GOMAXPROCS=8 go run ./internal/buildgate/ciselect --base "$BASE" --head "$HEAD" --merge "$MERGE"
```

Use the actual event target tip, PR head and tested merge SHA for these inputs. The CLI tests classification; the inline workflow owns base eligibility and the protected-path preflight. Include the following red controls:

- In fixtures for the static Go test, add a tagged Go argument absent from its family roots, cross or remove a family guard, drop a required-row step ID, change a format-2 SHA in one location, delete a command while leaving its declared root, alter a slot’s status function, or introduce syntax the scanner cannot read. Include passing fixtures for the trace heredoc, its temp-file build, and slice 4’s current-tree gate against pinned contract data. Each must fail. Assert format 4 has one workflow home and that adding a nonstandard import to the selector fails its import test. Change an active seat-entry mapping in a fixture and observe that the derived family roots follow it.
- In selector fixtures, cover feature-target merges, both paths of renames, deleted packages, frozen contracts moved into prose, embedded inputs, missing history and unknown data. Ordinary `kitty-specs/<mission>/contracts/*.json` is prose; a script there is full. Include an external test package, same-package test export and a source read outside the importing package. Every production Go change runs full in C.
- At publication, inject nonzero exit, wrong SHA, a missing field, mixed case, and `omit:slice4` under `slice5`. Each must run full. At the row guard, only that row’s own exact omission can skip work. Suppress a newly added step on a selected row without putting it on the allowlist; the terminal verdict must fail. Check that the OS exceptions remain valid on the other runners.

**Hosted child PRs (FR-006, FR-007, FR-008, FR-009, FR-010, FR-011, NFR-003, C-002, C-004, SC-004, SC-005, SC-006, SC-007).** Freeze the delivered revision with `main` as its permitted base. Create a separate probe base from it and change exactly one line there to permit the probe branch name. Save the one-line diff, both revisions and the delivery SHA. Open child PRs against that base; never merge or retarget the probe override into main. Leave the delivered code unchanged after this evidence is taken.

| Child PR or control | Observe |
|---|---|
| Ordinary prose, e.g. `docs/roadmap.md` | Entire Ubuntu test job including whole-tree and range hygiene, plus `all-pending`. Other native test rows and vector/tmux work omit. Seed a harmless blocking hygiene fixture and observe the Ubuntu check fail. Break the documented session wait example in `docs/collaboration.md` and observe the CLI reader fail. |
| Change only `internal/api/enroll_advance_acceptance_test.go` | Complete test family on three OSes and slice 4 on two. Introduce a failing assertion on the disposable fixture and observe its selected check turn red. |
| Valid frozen product contract edit | All families and all nine native slice-1 workers execute. Add a protected workflow/selector edit to the narrow fixture, and separately break selection; both controls must restore full execution. |
| Same narrow edit against an ordinary, nonpermitted base using **delivered** policy | All families run. Retarget this full-run PR to main, record whether a new run appears, and show that even the previously recorded run was full. Never use a reduced probe-override PR as the retarget control. |
| Delete a test-read doc or move a frozen contract into prose | The old path causes full execution. The missing file or broken reader expectation must be visible. |

Match all 20 names exactly once on each reduced and full PR. Preserve decision, actual step outcomes and SHA per name. Use a real main-target PR after landing to confirm protected-main enforcement. For replay of the four supplied cases, expect 344 → test + slice 4; 326 and 300 → test + slice 4a; 336 → full Ubuntu test row plus companion. [Paper replay](research.md)

## 3. Verify native shards and the reducer

**FR-003, FR-004, FR-005, NFR-002, C-003, SC-003.** Use the matching native OS and same tested SHA as CI. Use absolute executable paths. Build `CANDIDATE` from that SHA with `go build -tags contractclock` on `./cmd/agent-bus`. Build the same command without tags at the workflow's format-2 and format-4 pins for `FORMAT2` and `FORMAT4`. Read format 2 from either workflow and verify it matches the vectorgate README. Read format 4 from `slice1-shard.yml`. From the tested tree, reproduce Windows shard 1:

```sh
nice -n 19 env GOMAXPROCS=8 go run ./internal/buildgate/vectorgate --shard 1/4 --logical-time \
  --bin "$CANDIDATE" --secondary-bin "$FORMAT2" --secondary-format4-bin "$FORMAT4" \
  --select all-ci --require-zero-gaps --vector-timeout 15m docs/design/slice-1-contracts
```

For a machine-readable local capture, add `--result-file "$RESULT_FILE"` and set `GITHUB_SHA` to the tested SHA, `GITHUB_RUN_ID=1` and `GITHUB_RUN_ATTEMPT=1`. Compare IDs and dispositions with hosted slot 1. A local result file must also work with a different per-vector deadline. Test that every weight key names an active vector, unlisted weights are 2 seconds, and only the slot assigned `st-migrate-format-2` prints its incomplete-evidence line when its diagnostic is needed. The local run metadata is synthetic. Repeat for all indices using 4 on Windows, 3 on Ubuntu and 2 on macOS. Omit `--shard` to check the original whole-gate behavior. Compare each OS union with an independent enumeration of active frozen IDs and approved exclusions. At the verified baseline the 414 active IDs yield 414 passes on Linux, 413 passes and one exclusion on macOS, and 409 passes and five exclusions on Windows. *(Baseline at planning. On 2026-12-24 main has 420 active IDs, and the hosted runs verify 420, 419 plus one and 415 plus five.)* Four parked IDs stay outside that inventory. Compare the before/after diff and full-run steps for preservation of tests, rehearsals, exclusions and harness timing.

Run the production verifier against a passing capture. `WORKERS` is the verifier's JSON input combining every slot's native conclusion and unmodified manifest string; use metadata from that attempt.

```sh
nice -n 19 env GOMAXPROCS=8 go run ./internal/buildgate/civerify shards --contracts docs/design/slice-1-contracts \
  --goos "$GOOS" --count "$COUNT" --sha "$MERGE" --run-id "$RUN_ID" \
  --attempt "$ATTEMPT" --workers "$WORKERS"
```

Exercise a hosted retry in the **same run** on one revision. Rerun a failed shard and its dependent reducer; retain the successful untouched siblings. Each slot's latest successful output must count once, including an earlier attempt for an untouched sibling. If the latest retry fails, the reducer must fail even when that slot had an earlier success. Save run ID, tested SHA, slot results and attempt numbers for both outcomes.

Run the same verifier on copies of the good capture. Drop one outcome with all workers green, replace one ID by a duplicate at equal count, remove a slot, falsify an exclusion, or substitute a foreign run/SHA or a future attempt. Each control must turn the required result red. On a genuine slice-1 omission verify that every slot is skipped with no manifest.

## 4. Measure and publish

**NFR-001, C-004, SC-002.** Use the final workflow-changing PR's **full** run. For each of the nine native jobs, save its OS, slot, attempt, start, completion, elapsed job time (completion minus start, including setup), and queue delay from GitHub. Report gate-only timing separately if available. If using timestamps to derive queue delay, start at the time the native job became eligible. Run creation to job start also includes predecessor work. Record that interval separately when evaluating the full-run critical path.

Publish the four Windows durations and their maximum alongside the other five shard timings and queue delays. The Windows maximum must be **40 minutes or less**, excluding queue and including setup. Compare with the measured 87.0-minute unsharded Windows median. A gate-only timer or model estimate cannot establish acceptance. Link the child PRs, one-line probe-base diff, full final run, both early probes, real main overlap, and success/failure controls. Explicitly identify any post-landing observation still outstanding.
