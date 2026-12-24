---
work_package_id: WP05
title: Selection workflow, family guards and terminal verdicts
dependencies:
- WP03
- WP04
requirement_refs:
- FR-006
- FR-007
- FR-008
- FR-009
- FR-010
- FR-011
- NFR-003
- C-002
- SC-004
- SC-005
- SC-006
- SC-007
planning_base_branch: feat/ci-throughput
merge_target_branch: feat/ci-throughput
branch_strategy: Planning artifacts for this mission were generated on feat/ci-throughput. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/ci-throughput unless the human explicitly redirects the landing branch.
subtasks:
- T024
- T025
- T026
- T027
- T028
- T029
phase: Phase 3 - PR selection
history:
- at: '2026-12-23T20:18:13Z'
  actor: codex
  action: Authored the WP05 task prompt for the operator.
agent_profile: implementer-ivan
authoritative_surface: .github/workflows/
create_intent:
- internal/buildgate/ci_selection_workflow_test.go
execution_mode: code_change
model: opus-5.5
owned_files:
- .github/workflows/ci.yml
- internal/buildgate/gates_test.go
- internal/buildgate/ci_selection_workflow_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP05 – Selection workflow, family guards and terminal verdicts

## ⚡ Do This First: Load Agent Profile

Use `/spk-charter-profile-load` to load `implementer-ivan`, role `implementer`, agent `claude`. If returned from review, read the event log's review reference and address its findings.

## Objective and context

Make PR-only reductions through WP03’s real selector, with the D1-proven job topology. A bad decision runs the full suite. Once a decision selects work, missing work must fail its named check. Preserve full production-Go coverage in the base mechanism.

Read [plan IC-05](../plan.md), [event boundary and publication contract](../contracts/path-rules.md), [job guards and native verdict](../contracts/jobs.md) and [local and hosted controls](../quickstart.md). Require WP04's recorded cancellation choice before enabling selection. The independent companion still runs on PR/main, and the entire Ubuntu test job including hygiene runs on every PR.

**Model choice.** Use `opus-5.5` because PR code trust, Actions’ implicit status conditions and skip authorization must remain consistent across three consumer types. Independent reviewer: Fable, one tier up.

## Branch strategy

Planning base and merge target are `feat/ci-throughput`. Use the execution worktree assigned from `lanes.json` after WP03 and WP04. WP05 now owns ci.yml. The worker interface and companion workflow stay as delivered. Implementers never push. The orchestrator performs all hosted actions and records mission receipts.

## Subtasks and detailed guidance

### T024 – Write the red selection integration cases

Start by changing the single `TestCIWorkflowContract` entry point in `internal/buildgate/gates_test.go` from D1's full-only layout expectation to explicit D2 wiring. Reuse its existing scan of both workflows. Put the new assertions and fixture-driven negative cases in `ci_selection_workflow_test.go`. It must fail on the received D1 files before modifying ci.yml. Retain the D1 bidirectional root, known shell form, status-function, pin and ID checks.

Cover the actual inline Bash/jq decision and verdict bodies using temporary event, Git-tree, steps and output-file fixtures. Supply runner expression values as data. A separate Go implementation of the decision would let the shell regress while tests passed. Test wrong SHA, nonzero exit, missing/mixed-case/crossed family fields, suppressed selected workload, malformed guard and forged omissions. Include both reduced and fallback fixtures and a cancellation input. Show the red result first.

### T025 – Enforce the event and self-edit preflight

Replace the D1 full-only selector body in ci.yml with the inline preflight in the path contract. Configure the sole case-sensitive permitted base literal as `main`. All other bases and all non-PR events bypass the PR executable and yield full work. Keep dispatch, schedule and main push behavior unchanged.

Use event values via environment variables. Verify the actual checked-out merge SHA, ordered parents and unique merge base. Walk both NUL-terminated Git change streams reliably, including both paths of renames. Capture Git command status before consuming its output; an empty stream or subprocess error cannot accidentally grant an omission. Compare protected paths before compiling or running PR selector code, including its stdlib assertion, roots table, workflow test and all CI-control inputs named by the contract.

For local integration tests, use a stub invocation that records whether it was called. Protected edits, renames out of a protected prefix, a non-main base, mismatched parents, or missing history must all bypass it and leave no published omissions. Exercise eligible edits against a valid synthetic PR merge. Never use a moving local main tip to construct the diff.

### T026 – Validate and publish seven family outputs

Invoke `go run ./internal/buildgate/ciselect --base "$BASE" --head "$HEAD" --merge "$MERGE"` only on a preflight grant. Store stdout separately from the diagnostic reason. Check the process exit; pass `GITHUB_SHA` and the result to the existing `jq -e` on Ubuntu. Validate the SHA and all seven family pairs case-sensitively before publishing any of them. Publish the checked values together to `GITHUB_OUTPUT`; expose only the corresponding seven job outputs. Log SHA, reason and family dispositions.

Failure to compute, validate or publish cannot authorize a skip. Require `needs.select.result == 'success'` for every omission so a failed publisher cannot leak permission through a partially written output file. Test the whole set with one crossed pair while several other pairs contain correctly named omissions: none may take effect.

### T027 – Wire the native guards and slice-1 decisions

For each native row compute the disposition in a successful first step with ID `guard`. Its inputs are event eligibility as established by the publisher, that dependency's result, the row's own field and the native OS. Exact case-sensitive comparison of `omit:<own family>` is the only grant. The Ubuntu test row always gets run. Require each workload/summary/upload condition to read only that computed result, retaining existing OS, failure and always conditions. Keep stable check names and fail-fast settings.

Keep the **job-level status function** settled in WP04 on the 16 native rows and every one of the nine slot calls. For a slot call, combine that function with the complement of a valid `omit:slice1` from successful selection. This is a job-level scheduling check on the `uses:` call. A failed select must schedule all nine workers. Use the already case-validated publisher values at this Actions comparison. The static test must reject the mutation that removes the status function on a single call, even with the own-family comparison intact.

All three reducers keep `always()` and compute their own slice-1 disposition once. The full/fallback branch calls WP02's verifier. The authorized omission branch checks the fixed native calls' conclusions are all skipped and their manifests empty. Never call the full verifier with synthetic empty successes. Reducer guard and reduction check both run on either disposition. Explicit cancellation fails the reducer.

### T028 – Invert the step verdict

Give every step of a CI-owned required row a unique ID and end each row with an `always()` verdict. Read `toJSON(steps)` for **preceding** steps via an environment variable, never interpolated as shell syntax. Check raw `outcome` to catch masked failures. Check the guard's success/disposition first. For selected work, fail on a skipped step unless its exact ID is allowed to skip on this OS/condition by the short table in the job contract. Any failure, cancellation, unknown outcome or malformed input fails. Reducers have no allowed skips.

For an authorized native omission the guard must have succeeded and every workload step must actually have skipped. If the run itself was cancelled, fail even on this branch. Preserve genuine workflow failures, existing stderr/pipe status and diagnostic upload behavior on selected work. Write the tested SHA and executed or omitted scope with the reason to the job summary.

Exercise the real verdict with a selected step added to the fixture and marked skipped. It must fail without a new allowlist edit. Also test an OS-only step skipped on the wrong OS, raw failure with green conclusion, an omitted row running a workload step, and an intended prose skip passing alongside the fully executed Ubuntu row. Assert the static check rejects a new unguarded work step or a status expression referring to another family.

### T029 – Verify full fallback and hand off hosted controls

Run the local integration and compiler gates. Return the D2 SHA, expected steps per selected or omitted row, and disposable probe instructions to the orchestrator. Include controls that (1) fail the `select` job outright after the preflight and (2) suppress a selected step while every other selected step passes. For the suppression control bypass only the extra step in the probe, so its required name goes red via the terminal verdict; keep the expected production workflow intact.

**Orchestrator** owns all hosted pushes, probe PRs, cancellations, retries and reading conclusions. WP06 runs the final frozen-candidate probes. The expected returned receipts for these two controls include the tested SHA, event and base/head, run ID/URL/attempt, `select` outcome, actual native gate outcomes and nine started slot calls on fallback, and the failing verdict/step ID for the suppressed-step probe. Record hosted proof in the mission evidence under orchestrator or WP06 ownership. D2 tests and fixtures alone cannot certify GitHub behavior.

## Local verification

Use the assigned worktree, disposable Git/test directories and no live agent-bus server. Keep secret values out of fixture output. Verify full fallback for crossed publications, published omissions consumed under a failed upstream result, and a newly skipped step with the real job guard and verdict.

```sh
nice -n 19 env GOMAXPROCS=8 go test -count=1 -run '^TestCIWorkflowContract$' ./internal/buildgate
nice -n 19 env GOMAXPROCS=8 go test -count=1 ./internal/buildgate/ciselect ./internal/buildgate/civerify
nice -n 19 env GOMAXPROCS=8 go build ./...
nice -n 19 env GOMAXPROCS=8 go vet ./internal/buildgate/...
```

## Review guidance

Inspect both contexts of every guard: job admission after a failed predecessor, then authorization to omit the expensive work. Follow a single crossed publisher field from validation through every consumer. Check an omitted slice-1 row with a nonempty manifest turns red. Compare the complete 16-row success path with D1, including tagged native tests, range hygiene and artifact conditions. Return exact local commands, red/green logs and the named handoff controls. Progress and review references live in the event log.
