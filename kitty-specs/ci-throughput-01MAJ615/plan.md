# Implementation Plan: CI throughput

> **2026-12-24: the job skipping described here was dropped.** Only the shards and the nightly and manual runs are on `main`. See [what was delivered](delivery.md).

**Branch**: `feat/ci-throughput` | **Date**: 2026-12-23 | **Spec**: [spec.md](spec.md)  
**Input**: Mission specification from `kitty-specs/ci-throughput-01MAJ615/spec.md`

## Summary

Shorten the Windows slice-1 gate while preserving complete nightly, manual and per-push verification. The 40-minute limit applies to the slowest native Windows shard, setup included, with queue delay recorded separately. Protect all 20 existing check names. A missing selection decision runs everything; a missing selected result fails its check.

**Engineering alignment.** Both planning base and mission merge target are `feat/ci-throughput`. Integrate on `kitty/mission-ci-throughput-01MAJ615`, then open one final PR into `main`. Before shipping any reduction, verify the separate concurrency fix on main (see #357) and collect three genuinely overlapping, completed full main push runs. After default-branch registration and before the first rollout, the project lead collects one real scheduled and one manual full run. The project lead investigates red nightlies.

Only PRs targeting main may reduce. Eligible prose runs the whole Ubuntu test row. Test-only Go changes run all three test rows plus affected complete families. Everything else defaults to full. The separate production dependency increment was dropped on 2026-12-23 (Kent's decision); this behavior is unchanged. Preserve the 16 existing named native rows and add three slice-1 reducers. The companion runs independently on PRs and main pushes. [Design](design.md) · [Four-PR replay](research.md)

## Technical Context

**Language/Version**: Go 1.27.4 from `go.mod`; existing Actions YAML and runner Bash.  
**Primary Dependencies**: Go standard library for new CI commands, existing vectorgate/contract runner for execution, Git, existing runner Bash and jq. Reuse checkout@v5, setup-go@v6 and upload-artifact@v4 where already used. No dependency additions, upgrades or new action.  
**Storage**: Checked-in sparse weights, transient decision and result JSON, job outputs and existing CI summaries/artifacts. No application store or migration.  
**Testing**: Ordinary Go unit/black-box tests in the tooling packages, temporary Git fixtures, current contract vectors, existing full suites and hosted PR, push, scheduled and manual probes. One fail-closed workflow scan uses ordinary Go; an import assertion covers ciselect. Red controls exercise crossed decisions, skipped steps, cancellation and incomplete shard results.  
**Target Platform**: Existing `ubuntu-latest`, `macos-latest`, `windows-latest` job identities; same native shard option locally.  
**Project Type**: Single Go module; verification tooling outside `cmd/agent-bus`.  
**Performance Goals**: Maximum of four Windows workers ≤2,400 seconds from job start to completion. Record queue and aggregate/critical-path time separately.  
**Constraints**: Read-only Actions permissions, exact ruleset names, unchanged product and harness semantics. No workflow path filters or speculative graph coverage. Full on ambiguous inputs. Existing limits in the study are 20 concurrent jobs, five macOS.  
**Scale/Scope**: 414 active slice-1 IDs at the baseline; nine native workers; three reducers; 16 other CI matrix entries plus `all-pending`. One selector; no separate hygiene or reporting farm. On full PR/main runs these are 30 job executions across the two workflows, counting the selector but not duplicate executions for a reusable call.

## Charter Check

| Charter principles | Before research | After design |
|---|---|---|
| P1 deterministic decisions, P4 explicit states, P6 honest outcomes, P7 inspectability, P14 observability | Require mechanical selection and checkable outcomes. | Pass. The family decisions, native dispositions, actual IDs, exact inventory comparison and timing summaries give reviewers evidence at the tested SHA. |
| P2 contracts first, P3 one writer, P5 repeatable work | Each producer needs an interface and failure controls. | Pass. Machine contracts and black-box cases precede production changes. Only the selector publishes family decisions. Each native slot owns its latest output for a run and SHA; attempt records provenance. A partial retry reuses the other slots. |
| P8 small interfaces, P9 API-first clients, P10 bounded seams, P12 local first, P16 deletion discipline | Prefer a local worker command and avoid a second verification system. | Pass. Extend the existing gate, reuse native check results, no hosted dependency for local assignment and no transitional service. The public read API is unaffected. |
| P11 least privilege and public-repo hygiene | Preserve current scope and hygiene access. | Pass. No additional secrets/permissions. Keep private-pattern handling in the Ubuntu scan. A blocking finding remains merge-blocking. |
| P13 single product binary, P15 fix forward, P17 self-contained product, P18 admin settings | Keep CI changes outside release behavior and data. | Pass. Product link/store/install paths are unchanged. Disabling PR reductions preserves the independent full-run policy. |

The worker-facing action is a mechanical shard command (no model tokens to compute assignments). Interpreting a failed run or rebalancing weights requires reviewer judgment. Check mechanical invariants with fixtures; use independent judgment review under the project review rule. No charter exception is requested. The design pass covers the planned controls; actual runner acceptance is open.

## Project Structure

### Documentation (this mission)

```text
kitty-specs/ci-throughput-01MAJ615/
├── spec.md, design.md, plan.md
├── research.md, data-model.md, quickstart.md
├── contracts/
│   ├── selector.schema.json, path-rules.md, family-roots.md
│   ├── shard-result.schema.json, weights.schema.json, weights.seed.json, shard-cli.md
│   └── jobs.md
└── checklists/requirements.md
```

### Source Code (repository root)

```text
.github/workflows/
  ci.yml                  event policy, selection, named jobs and reducers
  slice1-shard.yml        one native worker, invoked once per literal slot
internal/buildgate/
  ciselect/               conservative PR selector and import assertion
  ciroots.json            reviewed family roots and tags, shared as data
  ci_workflow_test.go     two-workflow scan used by TestCIWorkflowContract in gates_test.go
  ci_selection_workflow_test.go     D2 guard/verdict assertions and mutation fixtures
  slice1policy/           shared exclusion policy data
  civerify/               independent shard inventory, latest slot results and tests
  vectorgate/             assignment, weights.json, result writer, gate tests
  gates_test.go           existing release isolation/size/import checks retained
internal/contracttest/run/run.go    existing Only and outcome behavior reused
cmd/hygiene/, internal/hygiene/     existing scanner in the Ubuntu test job
```

**Structure Decision**: Keep CI tools outside the shipped command. The unchanged companion owns the twentieth PR/main name. On schedule and dispatch the existing three test jobs already validate frozen slice 1 and execute TestFrozenRunMatchesIndex through `go test ./...`. Use the current gate's classifier for worker outcomes and independently inspect frozen vectors in the reducer. Use the mission contracts as the test oracles. No application API, labels, product feature or generated task artifact is part of this plan.

## Complexity Tracking

No charter exception. Direct filesystem reads and subprocess tests require a small roots table. C uses it without a dependency graph. A fixed-step checklist would miss newly gated work, so each required CI row inspects all prior step outcomes.

## Implementation Concern Map

A, B and C can start together. D1 owns both workflow files until handoff. D2 then has sole ownership of `ci.yml` for selection wiring. E uses probe branches and documentation. Kent dropped F on 2026-12-23 (relayed by the project lead). Freeze the agreed delivery candidate before E takes the one-line probe evidence.

### IC-01 — A · Native shard execution

- **Purpose**: Add the local/CI shard option, per-OS weights and observed-result writer to vectorgate. Limit the migration diagnostic and its incomplete-evidence line to the owning slot.
- **Relevant requirements**: FR-003, FR-004, FR-005, NFR-001, C-003, SC-002, SC-003.
- **Affected surfaces**: `internal/buildgate/vectorgate/`, weights and result contracts.
- **Sequencing/depends-on**: Independent. Use the fixed result schema also consumed by B.
- **Risks**: Empty runner filters mean all cases. New weights must identify active vectors and retain a default for unlisted IDs.

### IC-02 — B · Independent reducer verification

- **Purpose**: Verify the latest results for all fixed slots against an independently read frozen inventory and one approved exclusion policy.
- **Relevant requirements**: FR-003, FR-004, NFR-002, C-003, SC-003.
- **Affected surfaces**: `internal/buildgate/civerify/`, `internal/buildgate/slice1policy/`, existing vectorgate exclusion-pin test.
- **Sequencing/depends-on**: Independent. Develop with result fixtures. A owns assignment and output writing; B owns the exclusion-pin assertion.
- **Risks**: Crossed slots, a missing ID at unchanged count, or a stale pass overriding the latest failure.

### IC-03 — C · Base selector

- **Purpose**: Classify prose/mission records and test-only edits with direct tested roots, derived active seat drivers and explicit source reads. All other inputs run full.
- **Relevant requirements**: FR-006, FR-007, FR-008, FR-011, NFR-003, SC-004, SC-005, SC-007.
- **Affected surfaces**: `internal/buildgate/ciselect/`, its standard-library import assertion, selector contract.
- **Sequencing/depends-on**: Independent. Exercise the roots format with fixtures; missing data returns full. D1 owns the production roots file.
- **Risks**: Retargeting, a renamed sensitive path, scripts disguised as records, file reads outside Go imports, or unknown driver syntax.

### IC-04 — D1 · Full workflow, sharding and early probes

- **Purpose**: Wire native shard calls and always-evaluated reducers, nightly/manual full runs and the bidirectional static workflow test. Cover the trace heredoc, generated-file build, and current-tree gate with pinned-tree data. Exercise cancellation and skipped-matrix naming before reductions are wired.
- **Relevant requirements**: FR-001–FR-005, FR-009, NFR-001, NFR-002, C-001, C-002, C-003, SC-001, SC-002, SC-003, SC-006.
- **Affected surfaces**: `ci.yml`, `slice1-shard.yml`, the vectorgate README pin, `ciroots.json`, `ci_workflow_test.go`.
- **Sequencing/depends-on**: A and B. First workflow owner. Keep CI full. Probe waiting rows using a held selector on a disposable branch. Record the native job condition and real conclusions in the jobs contract.
- **Risks**: Waiting rows may be skipped on cancellation. The independent companion has its own conclusion. A successful or skipped CI-owned required check, or a missing one that does not block the merge, fails the cancellation probe (reworded 2026-12-24); unresolved evidence blocks D2 activation.

### IC-05 — D2 · Selection, guards and verdicts

- **Purpose**: Admit main-target PRs only, protect selector self-edits in the inline preflight, publish validated named outputs and reject unapproved step skips.
- **Relevant requirements**: FR-006, FR-007, FR-008, FR-009, FR-010, FR-011, NFR-003, C-002, SC-004, SC-005, SC-006, SC-007.
- **Affected surfaces**: `ci.yml`, static workflow-test guard assertions and fixtures, including the D1 status function on every slot call.
- **Sequencing/depends-on**: C and D1. D2 takes ownership of `ci.yml` after D1. Preserve full fallback, reuse D1's probed cancellation behavior and keep the delivered base literal at main.
- **Risks**: Swapped family outputs, permissive skipped-step rules, a PR changing its own selection code, or runner status propagation hiding a failure.

### IC-06 — E · Hosted evidence and operating notes

- **Purpose**: Demonstrate the PR scopes, measured shard times, red controls and safe retries. Publish the pre-shipping and post-landing evidence with named owners.
- **Relevant requirements**: FR-001, FR-002, FR-005, FR-009, FR-010, FR-011, NFR-001, NFR-003, C-001, C-002, C-004, SC-001 through SC-007.
- **Affected surfaces**: Operator documentation, final PR, disposable probe base with a one-line permitted-base substitution.
- **Sequencing/depends-on**: D2; reuse D1's probe evidence. Collect external main-push receipts independently. Verify the exact final revision meets the Windows target.
- **Risks**: Queue delay included in execution, probe changes leaking into delivery, or treating default-branch receipts as pre-merge evidence.

### IC-07 — F · Removable production dependency closure (dropped)

**Ruling, 2026-12-23.** Kent dropped F on 2026-12-23 (relayed by the project lead). No work package implements this concern. The description below is kept as the record of what was declined.

- **Purpose**: If retained by the owner, limit additional families for ordinary production Go changes outside the shipped closure using `go list -deps` and tested-root `-deps -test` in each native OS/tag context. Protect shipped/shared production inputs and direct source readers.
- **Relevant requirements**: FR-007, FR-008, SC-005. Base acceptance already exercises both requirements.
- **Affected surfaces**: Isolated production-edit path and tests in `internal/buildgate/ciselect/`.
- **Sequencing/depends-on**: D2 only. F uses the same seven outputs, existing roots and verdicts. Omitting it leaves all production edits full.
- **Risks**: Missing tag/OS edges or unresolved listings must run full. The sample supplies no observed incremental win for F.
