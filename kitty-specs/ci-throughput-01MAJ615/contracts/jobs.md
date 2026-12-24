# Required check names and execution evidence

> **2026-12-24: the job skipping described here was dropped.** Only the shards and the nightly and manual runs are on `main`. See [what was delivered](../delivery.md).

These names are case-sensitive. Each has one producer on PRs and pushes to main. The 16 existing non-sharded matrix rows always expand on their named native runner, with fail-fast disabled. Three Ubuntu reducers own the slice-1 names. The companion supplies the twentieth check.

| Exact check name | Producer job ID | Runner |
|---|---|---|
| Slice-1 vector gate (windows-latest) | `s1_windows` | ubuntu-latest |
| Slice-1 vector gate (ubuntu-latest) | `s1_ubuntu` | ubuntu-latest |
| Slice-1 vector gate (macos-latest) | `s1_macos` | ubuntu-latest |
| Slice-4a vectors (windows-latest) | `vectors-slice4a` | windows-latest |
| Slice-4a vectors (ubuntu-latest) | `vectors-slice4a` | ubuntu-latest |
| Slice-4a vectors (macos-latest) | `vectors-slice4a` | macos-latest |
| Slice-5 vectors and rehearsals (windows-latest) | `vectors-slice5` | windows-latest |
| Slice-5 vectors and rehearsals (ubuntu-latest) | `vectors-slice5` | ubuntu-latest |
| Slice-5 vectors and rehearsals (macos-latest) | `vectors-slice5` | macos-latest |
| Slice-6 vectors and rehearsals (windows-latest) | `vectors-slice6` | windows-latest |
| Slice-6 vectors and rehearsals (ubuntu-latest) | `vectors-slice6` | ubuntu-latest |
| Slice-6 vectors and rehearsals (macos-latest) | `vectors-slice6` | macos-latest |
| test (windows-latest) | `test` | windows-latest |
| test (ubuntu-latest) | `test` | ubuntu-latest |
| test (macos-latest) | `test` | macos-latest |
| Slice-4 native tmux (ubuntu-latest) | `native-tmux-slice4` | ubuntu-latest |
| Slice-4 native tmux (macos-latest) | `native-tmux-slice4` | macos-latest |
| Slice-4 vectors (ubuntu-latest) | `vectors-slice4` | ubuntu-latest |
| Slice-4 vectors (macos-latest) | `vectors-slice4` | macos-latest |
| all-pending | `all-pending` in the companion | ubuntu-latest |

## One decision per job

The only reduction authority is a successful `select` job on a PR to the permitted base. Delivered policy permits `main` only. The inline Bash preflight owns the protected-path list and bypasses PR selection code on a hit. Bash checks the selector exit status; existing `jq -e` checks the tested SHA against `GITHUB_SHA` and each of the seven outputs against its own two case-sensitive strings before publication. Any failure runs everything. [Selection contract](path-rules.md)

For family `f`, only its own validated `omit:f` omits. Its `run:f`, a crossed name or an absent output all run the family. A native row computes its disposition once in the first step (`guard`) using a case-sensitive shell comparison. Force the Ubuntu `test` row to run, including hygiene. Each work step consumes that disposition; no work step reads a selector field. A shard call makes the same choice once at scheduling time using its own `slice1` output from the successful, validated publisher. Actions string equality folds case; its scheduling comparison is safe only on this already case-checked domain. Reducers recompute their own slice-1 disposition once from that same dependency. No required name has a family-level job skip. No workflow path filters.

The unchanged companion always emits exactly one `all-pending` on PR/main. Schedule and dispatch run slice-1 validation and `TestFrozenRunMatchesIndex` in the three full test rows through the existing validation step and `go test ./...`. They have no separate companion job.

## Native verdict and cancellation

Give every step in the 19 CI-owned required rows a unique job-local ID, including the guard and final verdict. On the 16 native rows, the verdict uses `always()` and reads the **preceding** steps from `toJSON(steps)` through an environment variable. Require a successful guard, a known disposition and readable raw outcomes. Fail on cancellation, failure, unknown outcomes or an unexpected skip. For a selected row, every preceding step must have succeeded except the following exact skips when their condition is false:

| Row | Permitted skips on selected work |
|---|---|
| `test` | `windows_refusals`, `windows_fallback` outside Windows; `hygiene` outside Ubuntu. |
| `slice6` | `linux_service_setup` outside Linux; `acl_audit` outside Windows. |
| Other native families | None. |

A failure-only diagnostic may skip only when its triggering failure did not occur. Today the migration diagnostic is in the slice-1 worker. For a deliberate family omission, the guard still runs, all workload steps (including setup and uploads) must be skipped, and the final verdict records the reason and SHA. Keep the disposition summary in that verdict. Selected uploads, run summaries, raw pipe failures, positive PASS checks and existing OS-specific probes retain their behavior. A new step enters the verdict by default. For the three reducers, run both the guard and the reduction check on either disposition, then apply the same prior-outcome check with no allowed skips. On an omission the reduction check verifies every slot was skipped.

**Job condition, settled 2026-12-24: `!cancelled()`** on the 16 native rows and all nine slot calls, `always()` on the three reducers. Ruling of the project lead on these receipts:

- **Cancelled while the rows waited** (PR #365, run 51484134095, cancelled 01:38:18Z). The three slice-1 names concluded failure. The 16 native names were missing: GitHub reported one cancelled entry per matrix under its unexpanded name, for example `Slice-4 vectors (${{ matrix.os }})`, and `test`. The nine slot calls were skipped. No required CI name was green or skipped.
- **Missing names block the merge** (PR #366, run 51484141521). Every reported check was green, 16 required names were missing, and GitHub reported the non-draft PR as `BLOCKED`.
- **A matrix skipped at job level** (PR #367, run 51484148392) shows one skipped entry under the unexpanded name, so no required name may have a job-level family skip.

- **Failed selector, run not cancelled** (PR #368, run 51484157932). `select` failed; all 16 native rows and nine slots started and passed, and the three reducers verified the nine published results (shortened work, real outputs).
- **Undisturbed run** of `db2d8614` (PR #369, run 51484165860, attempt 1). All 30 checks passed in 26.8 minutes. Shard minutes including setup: Windows 24.9, 25.8, 21.6, 26.3; macOS 24.0, 23.0; Ubuntu 13.8, 12.1, 12.4. Every shard waited 0.1 minutes or less for a runner. The reducers verified 415+5 (Windows), 419+1 (macOS) and 420+0 (Ubuntu) passed plus excluded IDs.

`always()` on the native rows was declined: jobs already running would not stop on a cancel, so each new push to a PR would leave old jobs on the runners. The rule below that no name may be missing now reads: no name may be green or skipped, and a missing name must block the merge. The original probe instructions follow as the record.

**Probe instructions.** All three reducers use `always()`; cancellation fails the reducer even if an omission would otherwise be valid. Start the 16 native rows with `!cancelled()`. In the first workflow package, run the skipped-matrix naming and head-cancellation probes on disposable SHAs. Compare the legacy three-OS display names when expanded and when job-level skipped. On a separate run, hold `select` while the rows wait, cancel the current head run without pushing a replacement, and capture the names, workflow/run IDs and terminal conclusions of all 20 checks. None of the 19 CI-owned names may be missing, green or skipped. Keep `!cancelled()` only if the waiting native rows conclude cancelled. Otherwise switch those rows to `always()`, make the verdict explicitly fail on cancellation even for an authorized omission, and repeat. All nine slot-call job conditions must explicitly use the same status function as the 16 native rows, as settled by D1 (including any probe-driven switch to `always()`). Combine it with “unless a successful selector authorized omitting slice1”. The static test checks each call. A failed selector on an uncancelled run must start all nine slots and full native work; implicit upstream `success()` would drop the calls. Record the proven choice and run links here before enabling D2.

The twentieth name, `all-pending`, belongs to a separate workflow that this mission leaves untouched. Cancelling CI does not cancel it, and it does its complete work on every PR, so its success is a truthful result and does not fail the probe. Record it, but judge the probe on the 19 CI-owned names.

## Workflow drift test

D1 supplies one ordinary Go test in the full `test` family. Line-scan `.github/workflows/{ci.yml,slice1-shard.yml}` using the supported job/step layout, current working directory, literal tags and command boundaries. Read `internal/buildgate/ciroots.json` as the reviewed roots contract. Match every local `./cmd/…` or `./internal/…` argument of Go builds, tests (including `-c`) and executed Go programs with its family, tags and current/pinned checkout context. Match in both directions. Every declared root must have a matching command site with its family, OS, literal tags and code checkout. For an indirect build/test, verify the invoking workflow command and the subprocess it actually reaches. Keep direct sites distinct by step and occurrence so another use of a package or a broad `./...` cannot conceal a deleted command. Recognize the quoted Go-source heredoc in the migration trace step (consume through its terminator), the build of its generated `"$RUNNER_TEMP/trace-format2.go"` (a temp file, with no Go package root), and slice 4 running **current-tree** vectorgate with **pinned-tree data** at `format3-source/docs/design/slice-4-contracts`. Require the actual trace build and both slice-4 invocations. Recognize the whole-tree `./...` checks in the test family. The selector job itself has one allowed untagged CI-tool entry point, `./internal/buildgate/ciselect`. It produces decisions and has no family switch. Resolve active seat-entry driver packages from the tested tree. Unreadable input, an unrecognized command expansion, an unassigned family or other ambiguous syntax fails the test.

Check every mission-required row for unique step IDs and an unconditional terminal verdict once D2 wiring is present. Check each family guard's selector property and its exact own-name literal, and require the work steps to consume only its result. A missing guard, a guard that reads another family or an unclassified workload must fail. D1 checks its full-run layout. D2 explicitly changes the test expectations to require the production guards and verdicts on every covered row; never infer that those assertions are optional from their absence in the file. The same test requires identical format-2 SHAs in both workflows and the vectorgate README, and requires format 4 to be pinned only in `slice1-shard.yml`. Reducers verify observed IDs and run identity; pin consistency is verified at the source. Use mutation fixtures for unreadable syntax, a missing ID, an unlisted tagged argument, a crossed or absent guard, an altered slot status function, an orphan root after removing a command, and a drifted pin.

## Slice 1

Each non-required slot calls the reusable workflow directly on its native OS. Each reducer depends on `select` and its own fixed calls.

| Reducer | Direct slot job IDs, in index order |
|---|---|
| `s1_windows` | `s1_windows_1`, `s1_windows_2`, `s1_windows_3`, `s1_windows_4` |
| `s1_ubuntu` | `s1_ubuntu_1`, `s1_ubuntu_2`, `s1_ubuntu_3` |
| `s1_macos` | `s1_macos_1`, `s1_macos_2` |

Only the owner of `st-migrate-format-2` emits its targeted trace and its “evidence is incomplete” summary line. For selected work require each slot's latest native success and manifest for the same run ID, SHA, OS and slot, even across attempts. A later failure invalidates an earlier pass. The reducer verifies the complete frozen inventory and approved exclusions. On an authorized omission it requires every call skipped and every manifest empty. [Shard verification](shard-cli.md)

## Notes from the WP05 review, 2026-12-24

- A step that runs only after a failure cannot be added to a native row as it stands: the verdict expects `success` from every step outside its short list of one-system steps. Adding such a step needs a verdict change in the same edit. It fails closed.
- `select` and the three reducers run Go without the restored build cache. Test code from an earlier push of the same PR could have written that cache.

## Early landing of the sharding, 2026-12-24

By priority change of the project lead (`m-ctn3wux4opplox2t84v1ycd2hb`, from Kent), the sharding goes to main ahead of the rest: PR 389, branch `land/ci-sharding`, cut from main `d72f2455`. It holds the content of WP01, WP02 and WP04 at `6ed1171f`, without `ciselect` and without any job selection. No lane or mission branch was moved. When the mission merges main at its end, the mission's version of the files that WP05 changed further is the right one.

## Changes after the final Codex review, 2026-12-24

Lead ruling `m-9l0lfatdeb286k88d1iwphczx0`. These replace what the sections above say about the same points.

**The reducers no longer use a plain `always()`.** Their condition is `!cancelled() || needs.select.result != 'success' || needs.select.outputs.slice1 != 'omit:slice1'`. With `always()`, a reduced run cancelled while a reducer worked left that reducer green, because no shard was there to be cancelled.

| Receipt | What was tried | Result |
|---|---|---|
| PR 410, run 51557286043, cancelled 09:39:02Z | `always()` plus a last step `if: cancelled()` | GitHub skipped that step; all three reducers ended green |
| PR 411, run 51558754939, cancelled 09:47:58Z | the condition above | all three ended cancelled within 16 seconds |

- On a full run the reducer still runs after a cancel, and the cancelled shards make it red. The same holds if `select` failed after it published an omission.
- A job that finished before the cancel keeps its result.
- Remaining window: about a second between the end of `select` and the start of a reducer on a reduced run, in which a cancelled reducer could end as skipped. The Ubuntu `test` row has only just started then, so the merge stays blocked. Not observed, derived from GitHub's rules.

**The verdicts name their required steps.** Each verdict fails if a listed step ID is missing from `toJSON(steps)`. The workflow test holds its own copy of each list, so deleting a step fails the test as well.
