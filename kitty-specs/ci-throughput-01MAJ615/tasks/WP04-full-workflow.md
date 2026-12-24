---
work_package_id: WP04
title: Full workflow, native shards and early probes
dependencies:
- WP01
- WP02
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-009
- NFR-001
- NFR-002
- C-001
- C-002
- C-003
- SC-001
- SC-002
- SC-003
- SC-006
planning_base_branch: feat/ci-throughput
merge_target_branch: feat/ci-throughput
branch_strategy: Planning artifacts for this mission were generated on feat/ci-throughput. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/ci-throughput unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-ci-throughput-01MAJ615
base_commit: b9fe4974bc968463344eb10ba0a573603d42e122
created_at: '2026-12-24T01:24:30.218441+00:00'
subtasks:
- T017
- T018
- T019
- T020
- T021
- T022
- T023
phase: Phase 2 - Full verification
history:
- at: '2026-12-23T20:18:13Z'
  actor: codex
  action: Authored the WP04 task prompt for the operator.
agent_profile: implementer-ivan
authoritative_surface: .github/workflows/
create_intent:
- .github/workflows/slice1-shard.yml
- internal/buildgate/ci_workflow_test.go
- internal/buildgate/ciroots.json
execution_mode: code_change
model: opus-5.5
owned_files:
- .github/workflows/ci.yml
- .github/workflows/slice1-shard.yml
- internal/buildgate/gates_test.go
- internal/buildgate/ci_workflow_test.go
- internal/buildgate/ciroots.json
- internal/buildgate/vectorgate/README.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP04 – Full workflow, native shards and early probes

## ⚡ Do This First: Load Agent Profile

Use `/spk-charter-profile-load` to load `implementer-ivan`, role `implementer`, agent `claude`. If returned from review, read the event log's review reference and address the findings.

## Objective and context

Deliver full verification on PR, main push, nightly and manual events. Split slice 1 across native runners, give each OS one truthful required name, and establish the job status condition WP05 must use. D1 makes **no PR omissions**. The native workers consume WP01's CLI and the reducers consume WP02's CLI. WP03 may still be in progress.

Read [plan IC-04](../plan.md#ic-04--d1--full-workflow-sharding-and-early-probes), [required names, workflow drift test and slot table](../contracts/jobs.md), [root table](../contracts/family-roots.md), [worker and reducer interfaces](../contracts/shard-cli.md) and [probe procedure](../quickstart.md). Keep the existing pins, commands, OS coverage, failure/timeout diagnostics, summaries, uploads and hygiene behavior when moving steps.

**Model choice.** Use `opus-5.5` because command provenance, cross-attempt outputs and native cancellation conclusions meet in the workflow. Independent reviewer: Fable, one tier up.

## Branch strategy

Planning base and merge target are `feat/ci-throughput`. Spec Kitty assigns the worktree from the computed lane in `lanes.json`. D1 owns the workflow until T023 returns a proven condition to D2. Implementers never push. All hosted operations and writes to mission contracts or receipt records belong to the orchestrator.

## Subtasks and detailed guidance

### T017 – Write the red workflow conformance cases

Add one ordinary `TestCIWorkflowContract` entry in `internal/buildgate/gates_test.go` using its existing `moduleRoot(t)`. Keep the scanner, fixture helpers and mutation cases in `ci_workflow_test.go` (same test package). Separate reading actual files from checking an in-memory workflow so each mutant starts from the same good inputs. First run the new test on the old CI: it must explain the missing worker/layout, pin or command evidence. Preserve the red output. Specify the D1 full-only layout explicitly in the entry point; WP05 will change that expectation.

Use small positive cases for multiline shell, command substitutions, tree-specific builds and the three special command forms in T018. Negative controls must delete a test invocation, leave an unused table root, add an unlisted tagged argument, remove a required step ID, mismatch a format-2 pin, move format 4 back to ci.yml, and strip the status function from just one of nine slot calls. Require an actionable file/job/step error for each mutation.

### T018 – Reconcile the family roots with executable commands

Populate `internal/buildgate/ciroots.json` from the reviewed root contract. Check both workflows with the same standard-library line scanner. Extract commands from executable shell, including command substitutions and continuations. Compare in both directions by family, command site, kind, source checkout, OS and tags. An unmatched table root or deleted command is a failure even if another step uses the same package. Preserve repeated call sites where required. A transitive dependency or `./...` is no substitute for the missing explicit invocation.

Recognize the quoted Go heredoc in the format-2 trace step as source data up to its actual delimiter. Associate the generated file with the subsequent `go build` of `"$RUNNER_TEMP/trace-format2.go"`; the temp file is not a repository package root. In slice 4 the program `./internal/buildgate/vectorgate` is built from the current checkout even when its *contract argument* is `format3-source/docs/design/slice-4-contracts`. Check both baseline and current run sites. Any unrecognised executable Go command or ambiguous source context must fail.

Use the subprocess provenance rules in the root contract. Join active seat-vector IDs to the actual `seatEntryDrivers` declaration. For roots invoked through Go, verify the family command that reaches the invoking source and the subprocess target in that source. Keep reader edges distinct from roots. A blanket exemption for indirect entries would let deleted work pass. Test removal of a direct invocation and of an indirect anchor.

### T019 – Extract the native slice-1 worker

Move the existing slice-1 job body to `.github/workflows/slice1-shard.yml` with `workflow_call`. Use precisely the input/output types and CLI in the shard contract. Keep native candidate and pinned binaries in separate checkouts and check their SHAs before compiling. Define format 4 in this file only. Keep the format-2 SHA aligned with ci.yml and the vectorgate README; update the README's pin-location documentation. Keep permissions read-only and use existing actions.

Pass the slot/count to `--shard`, choose a fresh `--result-file` under `RUNNER_TEMP` and propagate the successful compact `manifest` from step to job to callable workflow. Keep the original gate exit through pipes and diagnostics. Consume WP01's exact pre-run ownership line `shard owns st-migrate-format-2` from the gate log. Only the owner runs that vector’s failure diagnostic and can print its incomplete-evidence line. A failed gate has no successful result file.

### T020 – Wire nine calls and three OS reducers

In ci.yml create the nine literal native calls in the jobs contract and three Ubuntu reducers with the original three exact required names. Preserve the other 16 native matrix names and runners. Add unique IDs to every step of all 19 CI-owned required rows. Keep `fail-fast: false` on the existing matrices. Use a full-only `select` predecessor so the probe can exercise the real dependency topology before WP03 is integrated.

Each native row and slot call must explicitly use the same job-level status function. Start the probe with `!cancelled()`. Never rely on the scheduler's implicit `success()` after a failed predecessor. All three reducers use `always()`; cancellation or a non-successful expected worker must prevent a passing result. Give a fallback `always()` native row an explicit cancellation-failing verdict.

For each reducer put only its OS's fixed slot calls and `select` in its direct dependencies. Marshal each slot's literal index, latest conclusion and latest manifest string as data, then call WP02's compiled-interface equivalent via `go run ./internal/buildgate/civerify shards`. Retain the target native GOOS even though the reducer runs on Ubuntu. Include the tested SHA, run ID and reducer attempt. Never search older attempts for a better conclusion.

### T021 – Add full scheduled and manual events

Add `17 3 * * *` UTC and `workflow_dispatch` to ci.yml. Keep the existing PR and main triggers, no path filters, and preserve the external main concurrency policy when present (see #357). Scheduled and manual events run full on their tested checkout. Keep `contract-test-run.yml` untouched. Its separate PR/main check owns the twentieth required name. The three full test rows already execute the frozen validation and index test on schedule and dispatch. The project lead owns both post-landing receipts and investigates a red nightly.

### T022 – Run the early hosted probes through the orchestrator

**Implementer prepares** disposable probe diffs and exact trigger/hold points, the 20-name comparison table, local red/green output and the ref/SHA to test. Keep delays, skips and forced failures out of delivery code. For the matrix-name probe, temporarily replace its producer on the probe SHA to avoid duplicate required names.

**Orchestrator executes and records** all branch pushes, probe PRs, trigger/inspection and cancellation operations. Use separate SHAs for legacy matrix expanded/skipped, and a fresh head run with the 16 rows waiting on a held selector. Cancel that CI run without pushing a replacement. Also run the uncancelled forced-selector-failure control and record every native full row, nine started slots and the three completeness results. The implementer never pushes, opens PRs, cancels or queries hosted runs.

**Receipt returned**: exact probe diffs/SHAs, both workflow run IDs and links, matrix check names, native row/slot states when cancellation was issued, timestamps and final conclusions for all 20 names. Judge cancellation on the 19 CI-owned names. None may be successful or skipped, and a missing name must block the merge (reworded 2026-12-24). Record the independent companion's result separately. No branch simulation establishes the pre-shipping main-push gate.

### T023 – Lock the proven status function and hand off

Keep `!cancelled()` only if the waiting native rows concluded cancelled. Otherwise switch rows **and** nine calls to `always()`, explicitly fail native verdicts on cancellation, and have the orchestrator repeat both cancellation and uncancelled selector-failure controls. If the 19-name criterion still fails, hand back the observed blocker; no D2 activation.

Pin the proven status function in the ordinary static test for all 16 rows and nine calls (reducers always use `always()`). Deliver local verification results, the chosen predicate and the orchestrator's receipt to review. The **orchestrator** records the evidence and choice in the mission's contracts/jobs.md before D2 uses it. Only the operational vectorgate README is a documentation edit owned by this package.

## Local verification

Run in the assigned worktree, using temporary fixtures and no live agent-bus server. The compiler gate is separate from the focused Go test. Show the pre-change failure, the passing production check and the specific failure each mutation causes.

```sh
nice -n 19 env GOMAXPROCS=8 go test -count=1 -run '^TestCIWorkflowContract$' ./internal/buildgate
nice -n 19 env GOMAXPROCS=8 go test -count=1 ./internal/buildgate/civerify ./internal/buildgate/vectorgate
nice -n 19 env GOMAXPROCS=8 go build ./...
nice -n 19 env GOMAXPROCS=8 go vet ./internal/buildgate/...
```

## Review guidance

Compare the moved worker against the prior slice-1 body line by line for candidate tags, both pins, timeout, zero-gap policy and migration trace. Inspect the deleted-command mutation, its reverse root check, and the failed-select trace with nine real started calls. Require the orchestrator's cancellation evidence before D2 handoff. Local timing can establish neither the hosted 40-minute result nor post-landing schedule/dispatch receipts.

Record progress and review feedback through the mission event log. No implementer edits mission records or publishes changes.
