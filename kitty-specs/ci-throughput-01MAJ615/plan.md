# Implementation Plan: CI throughput

**Branch**: `feat/ci-throughput` | **Date**: 2026-12-23 | **Spec**: [spec.md](spec.md)  
**Input**: Mission specification from `kitty-specs/ci-throughput-01MAJ615/spec.md`

## Summary

Shorten the Windows slice-1 gate while preserving complete nightly, manual and per-push verification. The 40-minute limit applies to the slowest native Windows shard, setup included, with queue delay recorded separately. Protect all 20 existing check names. A missing selection decision runs everything; a missing selected result fails its check.

**Engineering alignment.** Planning/base branch and mission merge target are both `feat/ci-throughput`; the mission integration branch is `kitty/mission-ci-throughput-01MAJ615`. The completed feature goes to `main` through one final PR. WP01 adds the nightly and manual full runs and lands with the mission. Main concurrency is owned by a separate pending change (see #357). Release gate: the fix must be on main and three overlapping **real main pushes** must each have finished full verification before any reduction ships. Keep their receipts in the final PR; check the delivered mission preserves the main guarantee. No early WP01 landing.

Keep the 16 existing non-sharded matrix entries as their own required checks. Add only three slice-1 reducers. Select complete families using their built programs, direct test roots and OS/tag closures. Any Go change runs all three existing test jobs. Ordinary prose runs the full Ubuntu test job. The companion always runs. The [design](design.md) shows the job graph and [research](research.md) replays four real changes.

## Technical Context

**Language/Version**: Go 1.27.4 from `go.mod`; existing Actions YAML and runner Bash.  
**Primary Dependencies**: Go standard library for new CI commands, existing vectorgate/contract runner for execution, Git and existing hosted runners. Reuse checkout@v5, setup-go@v6 and upload-artifact@v4 where already used. No dependency additions, upgrades or new action.  
**Storage**: Checked-in sparse weights, transient decision and result JSON, job outputs and existing CI summaries/artifacts. No application store or migration.  
**Testing**: Ordinary Go unit/black-box tests in the tooling packages, temporary Git fixtures, current contract vectors, existing full suites and hosted PR, push, scheduled and manual probes. Red controls exercise the real selector consumer, terminal verdict and reducer.  
**Target Platform**: Existing `ubuntu-latest`, `macos-latest`, `windows-latest` job identities; same native shard option locally.  
**Project Type**: Single Go module; verification tooling outside `cmd/agent-bus`.  
**Performance Goals**: Maximum of four Windows workers ≤2,400 seconds from job start to completion. Record queue and aggregate/critical-path time separately.  
**Constraints**: Read-only Actions permissions, exact ruleset names, unchanged product and harness semantics. No workflow path filters or speculative graph coverage. Full on ambiguous inputs. Existing limits in the study are 20 concurrent jobs, five macOS.  
**Scale/Scope**: 414 active slice-1 IDs at the baseline; nine native workers; three reducers; 16 other CI matrix entries plus `all-pending`. One selector; no separate hygiene or reporting farm. On a full run these are 30 job executions across the two workflows, counting the selector but not duplicate executions for a reusable call.

## Charter Check

| Charter principles | Before research | After design |
|---|---|---|
| P1 deterministic decisions, P4 explicit states, P6 honest outcomes, P7 inspectability, P14 observability | Require mechanical selection and checkable outcomes. | Pass. The family decisions, native dispositions, actual IDs, exact inventory comparison and timing summaries give reviewers evidence at the tested SHA. |
| P2 contracts first, P3 one writer, P5 repeatable work | Each producer needs an interface and failure controls. | Pass. Versioned schemas and black-box cases precede production changes. Only the selector publishes family decisions. Each native slot owns its latest output for a run and SHA; attempt records provenance. A partial retry reuses the other slots. |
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
│   ├── shard-result.schema.json, weights.schema.json, shard-cli.md
│   └── jobs.md
└── checklists/requirements.md
```

### Source Code (repository root)

```text
.github/workflows/
  ci.yml                  event policy, selection, named jobs and reducers
  contract-test-run.yml   direct PR/main check plus reusable full call
  slice1-shard.yml        one native worker, invoked once per literal slot
internal/buildgate/
  ciselect/               PR diff, OS/tag family closures, decision and tests
  civerify/               independent shard inventory, latest slot results and tests
  vectorgate/             assignment, weights.json, result writer, gate tests
  gates_test.go           existing release isolation/size/import checks retained
internal/contracttest/run/run.go    existing Only and outcome behavior reused
cmd/hygiene/, internal/hygiene/     existing scanner in the Ubuntu test job
```

**Structure Decision**: Keep the selector and verifier behind the same workflow preflight path, outside the shipped command. Use the current gate's classifier for worker outcomes and independently inspect frozen vectors in the reducer. Use the mission contracts as the test oracles. No application API, labels, product feature or generated task artifact is part of this plan.

## Complexity Tracking

No charter violations. Family roots cover named subprocess tests and source reads that imports cannot express. Existing CI commands supply test evidence. Only critical gate/test steps need a final outcome check.

## Implementation Concern Map

### IC-01 — Scheduled and requested full verification

- **Purpose**: Add nightly/manual full verification including the companion and preserve the separately delivered main guarantee.
- **Relevant requirements**: FR-001, FR-002, C-001, SC-001.
- **Affected surfaces**: `.github/workflows/ci.yml`, `.github/workflows/contract-test-run.yml`.
- **Sequencing/depends-on**: None for development. WP01 stays on the feature branch. Shipping reductions requires external main evidence (C-001).
- **Risks**: Regression of the external concurrency fix; duplicated or absent companion checks; dispatching a different SHA from the rollout candidate.

### IC-02 — Deterministic native shards

- **Purpose**: Divide active vectors by cost and retain local reproduction and all original classifications.
- **Relevant requirements**: FR-003, FR-004, FR-005, NFR-001, NFR-002, C-003, SC-002, SC-003.
- **Affected surfaces**: `internal/buildgate/vectorgate/`, `contracts/shard-cli.md`, weights and shard-result schemas.
- **Sequencing/depends-on**: None; consume the frozen record and CLI contracts.
- **Risks**: Empty `Only` runs all; changing exclusions or pin flags can alter semantics; sparse seed weights can underestimate slow Windows cases.

### IC-03 — PR impact decision

- **Purpose**: Run each affected family in full, resolving production dependencies, direct test roots and non-import inputs against the tested merge.
- **Relevant requirements**: FR-006, FR-007, FR-008, FR-011, NFR-003, SC-004, SC-005, SC-007.
- **Affected surfaces**: `internal/buildgate/ciselect/`, CI preflight, decision schema, path rules and family roots.
- **Sequencing/depends-on**: None for development or shadow evaluation. C-001 gates shipment.
- **Risks**: Self-edits, lost rename paths, tag-specific closures, missed subprocess or source-reader inputs, or partially published outputs.

### IC-04 — Named check execution and completeness

- **Purpose**: Give each protected name one truthful verdict for full, narrow and intentionally omitted work.
- **Relevant requirements**: FR-003, FR-004, FR-008, FR-009, FR-010, NFR-002, NFR-003, C-002, C-003, SC-003, SC-004, SC-006.
- **Affected surfaces**: `ci.yml`, `slice1-shard.yml` under `.github/workflows/`, `internal/buildgate/civerify/`, `contracts/jobs.md`.
- **Sequencing/depends-on**: IC-02 result interface and IC-03 family output interface; fixtures can be authored from the contracts.
- **Risks**: Implicit upstream-success conditions, silently missing gate steps, cross-slot overwrites, optional hygiene, and wrong OS pin on Linux reducers.

### IC-05 — Hosted acceptance and rollout evidence

- **Purpose**: Make the critical-path improvement, full coverage and actual GitHub check names independently inspectable.
- **Relevant requirements**: FR-001, FR-002, FR-005, FR-009, FR-011, NFR-001, C-001, C-002, C-004, SC-001 through SC-007.
- **Affected surfaces**: `quickstart.md`, real main-push receipts, skipped-matrix probe, real child PRs to `feat/ci-throughput`, final PR to `main`.
- **Sequencing/depends-on**: Collect the external main-push receipts independently. Final evidence uses IC-02 through IC-04. Live nightly/manual observations follow registration on main.
- **Risks**: Queue time counted as execution, extrapolating from a feature branch to protected-main mergeability, or trusting a synthetic decision instead of recording actual checks.
