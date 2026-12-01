# Implementation Plan: Slice-1 vector gate on Windows, macOS and Linux

**Branch**: `kitty/mission-slice1-gate-3os-01M8SJ76` (main base `44e40cfc`) → `feat/89-slice1-3os` → final PR to `main` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)  
**Input**: Agent-bus #89, PR #87 and the 2026-12-01 19:44Z [lead ruling](decisions/DM-01M8SJ7JZ7AMKM2TRBHXTJAYMK.md), decision `01M8SJ7JZ7AMKM2TRBHXTJAYMK`.  
**Status**: Post-plan review folded.

## Summary

Run Slice-1’s frozen vectors on Ubuntu, macOS and Windows. WP01 wires discovery and pins the baseline exclusions. WP02 implements the lead’s dispositions and final pin. WP03 makes each leg blocking.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod:3`) and GitHub Actions YAML with Bash steps.  
**Primary Dependencies**: Existing Actions checkout and Go setup, the candidate executable, and the format-2 executable at `FORMAT2_PIN` (`.github/workflows/ci.yml:11-12,94-110`).  
**Storage**: Existing format-3 state and format-2 test inputs. No schema, data model or migration changes.  
**Testing**: Managed `vectorgate --select all-ci --require-zero-gaps` with both binaries, exact exclusion guard, local WP evidence and mission CI, freeze guards and `TestSizeGate`.
**Target Platform**: `ubuntu-latest`, `macos-latest` and `windows-latest` (Go `linux`, `darwin` and `windows`).  
**Project Type**: Go CLI/server and contract-test harness in one repository.  
**Performance Goals**: Three independent jobs with `fail-fast: false` so a failed leg leaves the others running.  
**Constraints**: Frozen expectations and format. Preserve owner-only permissions and keep any server fixes to behavior exercised by a Slice-1 vector. Slice-4b seats and terminal launch, new client features, Slice-6c packaging and install-update, and other slices' gates are outside scope.  
**Scale/Scope**: 325 vectors, 321 currently selected by `all-ci`, three sequential WPs.

## Charter Check

Pre-research check and Phase 1 re-check pass against `.kittify/charter/charter.md`.

| Rule | How met |
|---|---|
| P1 and P6, deterministic and honest results (`:10-12,21-23`) | CI builds, runs, classifies and summarizes mechanically. The orchestrator records the run reference and the lead decides fix scope and any contract change. Agent effort is estimated by step below. An incomplete run is recorded as incomplete. |
| P2 and P8, contracts first and narrow surfaces (`:13-14,26-27`) | The frozen vectors supply the fail-first tests. Reuse the existing runner, CLI and platform seams. If a lead ruling needs exact-ID selection, WP02 defines its versioned CLI contract and writes a failing black-box contract test before implementing it under P2. |
| P11, P12 and P13, least privilege and platform builds (`:33-38`) | Use owner-only fixtures and loopback, retain read-only CI permissions, and build both binaries natively on each OS. No new dependency. |
| P16, deletion budget (`:48-49`) | Zero predecessor Python lines. See the deletion budget below. |
| Review and lean rules (`:79-100`) | Mechanical checks run in CI. Sol implements and Astra independently reviews. Cap review rounds at two per checkpoint and refer remaining blockers to the lead. |

## Project Structure

### Documentation (this mission)

```text
kitty-specs/slice1-gate-3os-01M8SJ76/
├── spec.md
├── plan.md
├── research.md
└── meta.json
```

Phase 0 findings and the discovery log live in [research.md](research.md). Phase 1 design and verification are below. The baseline mission introduces no new interfaces, data entities or operator workflow. If a lead ruling activates the internal exact-ID CLI selector, the orchestrator records its contract through the mission workflow before implementation.

### Source Code (repository root)

```text
.github/workflows/ci.yml                 # Slice-1 vectors matrix and summary
docs/design/slice-1-contracts/          # Frozen vectors, fixtures, freeze record and README
internal/buildgate/vectorgate/          # Selection, result classification and exit status
internal/contracttest/{gates,run}/      # Exclusion guard and managed vector harness
internal/{platform,install,cli,wake}/   # Client and platform seams for WP02
```

**Structure Decision**: Extend the existing `vectors` job and reuse the runner's managed selection and preflight. Keep fixes at the narrowest existing seam that owns the observed behavior.

## Design and verification

1. **Matrix.** Extend the existing `vectors` job in `.github/workflows/ci.yml:90-126` using the Slice-4a/5/6 jobs as patterns. Name each check with its OS and use `fail-fast: false`. During discovery, keep Ubuntu blocking and set job-level `continue-on-error` on macOS and Windows. Build the checked-out candidate and the secondary binary from `FORMAT2_PIN` natively per leg, with `.exe` on Windows for both. Preserve both binary flags, `all-ci`, `--require-zero-gaps` and Bash `pipefail`.
2. **Exclusion guard.** Add the Slice-1 guard in `internal/buildgate/vectorgate/`, patterned on `internal/contracttest/gates/active_ids_test.go:46-99` and exercised by CI’s `go test ./...`. For each selected vector, resolve effective fixtures and their parents in execution order and evaluate managed `run.PendingReasons` for `darwin`, `linux` and `windows`, including nested steps. Pin the sorted exact active `vector-id/goos` pairs and demonstrate that an unpinned pair fails. WP01 owns the guard file. WP02 records its final pin update as an out-of-map edit after notifying the lead. Inventory OS reasons outside `all-ci` in the audit.
3. **Fix and freeze.** Use the discovery findings to identify the earliest failing evidence. Keep Slice-1 vector or fixture JSON out of WP02’s ownership. A lead-approved JSON change requires the next freeze row after D52, regenerated pins and passing freeze guards. Coordinate out-of-map edits with the lead. [Freeze record](../../docs/design/slice-1-contracts/freeze.md#L296)
The Windows executor already creates owner-only directories for `make_dir` with `0700`. If the lead rules RUN NATIVELY on those cases, check whether narrowing explicit-mode preflight enables them. Preserve vectorgate’s mixed, nested and non-OS reason checks, unexpected-pending and missing-ID controls, and the separate pin of the four `ci:false` IDs. [Windows directory executor](../../internal/contracttest/run/files.go#L108) [Mode preflight](../../internal/contracttest/run/registry.go#L136)

## Evidence model

**WP approval.** Codex Astra reviews each WP’s code and local evidence only. Record Linux `go test ./...`, `go vet ./...` for `GOOS=linux`, `darwin` and `windows`, focused vectorgate tests for the exclusion guard and exit status, a local Linux managed Slice-1 run with both binaries, loopback, `--select all-ci` and `--require-zero-gaps`, and repository hygiene. The exclusion tests cover rejection of an unpinned pair. Apply the size and freeze guards to the actual diff.

**Mission CI.** The orchestrator creates `discovery/89-slice1-3os` from WP01’s approved lane head and merges later approved lane heads into it. Before every discovery push, including seeds and removals, the orchestrator runs and records `go run ./cmd/hygiene` and `go run ./cmd/hygiene --range origin/main..HEAD`. The lead opens the draft PR with base `main`.

- **Check-in A, after WP01.** Reconcile all 321 selected IDs per OS as passed, excluded, failed or gaps. Verify the format-2 secondary was built and invoked for `st-migrate-format-2`. A failed probe with invocation proved counts as a finding. Rerun affected jobs for incomplete evidence. The lead rules KEEP with a specific rationale or RUN NATIVELY for all 16 existing exclusion pairs, including the three outside `all-ci`, and rules a disposition for every failure and gap. The orchestrator appends the concrete scope to WP02 before implementation.
- **Check-in B, after WP02.** Verify all three native managed legs are green with the final pin, a passing migration probe and every selected ID reconciled. Record any lead-required targeted `ci:false` run separately with its OS and vector ID.
- **Check-in C, after WP03.** Run two isolated seeds on discovery, one product failure and one non-OS harness gap, on different legs so Windows and macOS each turn red once. Each run must show the intended vector and classification with both sibling checks green. Keep the frozen package and selection intact, remove each seed and verify a final clean run on all three OSes. Keep temporary seeds and removals on discovery.

If a review fix changes behavior a hosted proof already exercised, the orchestrator integrates the fix on discovery and reruns that proof before the next check-in, or before the final gate if A–C are complete. At mission accept, record the lead’s A–C decisions for FR-002, FR-004 and SC-001 through SC-003. After consolidation and review fixes, CI on the final PR from `feat/89-slice1-3os` to `main` is the last gate. Require three green Slice-1 checks, zero gaps and product failures, and per-OS reconciliation against the exact approved exclusions. Keep the draft available for reruns until the final gate passes, then close it unmerged.

**Incomplete discovery (lead ruling 2026-12-01 20:21Z, waiver scope):** if a leg fails repeatably before any vector runs (setup, build or the format-2 probe), the orchestrator re-runs it once. If it still fails and the cause is WP01 wiring, WP01 is reopened through a review-cycle rejection. Otherwise, the lead rules at Check-in A whether to treat it as a WP02 finding.

## Work package design

| WP | Scope | Owns | Depends on |
|---|---|---|---|
| WP01 | Three-OS discovery wiring, per-leg summaries and initial 13-pair pin | `.github/workflows/ci.yml`, `internal/buildgate/vectorgate/slice1_exclusions_test.go` | — |
| WP02 | Apply lead dispositions, fix client and harness gaps across three OSes, and update the exact pin | `internal/contracttest/run/**`, `internal/platform/**`, `internal/install/**`, `internal/cli/**`, `internal/wake/**` | WP01 and Check-in A |
| WP03 | Blocking workflow, classification and exit-status unit tests, and coverage documentation | `docs/design/slice-1-contracts/README.md`, `internal/buildgate/vectorgate/slice1_seed_test.go` | WP02 |

**Recorded out-of-map edits**

- WP02 updates the exclusion pin in WP01’s `internal/buildgate/vectorgate/slice1_exclusions_test.go` after notifying the lead. Slice-1 vector or fixture JSON requires a lead ruling and the next available freeze row after D52, plus regenerated pins and passing freeze guards.
- If a lead ruling requires exact-ID selection, WP02 coordinates the selector contract, test and implementation as an out-of-map edit before touching those paths.
- WP03 removes Slice-1 tolerance in WP01’s `.github/workflows/ci.yml` after notifying the lead.

**Review.** Codex `gpt-6.2-sol` implements. Codex `gpt-6.2-astra` reviews each WP and runs both read-only mission checkpoints. Post-plan review covered the spec, plan and research before tasks. Post-merge review covers the full mission diff on `feat/89-slice1-3os` before it reaches `main`. Fold significant findings into the plan or implementation. Use one Claude Sonnet final judgment under Kent’s conserve-Claude ruling through the 2026-12-03 reset.

## Size budget

Measured at coordination checkout `11eddde` with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`. Estimates are rough net production Go deltas for narrow fixes at the named seams if discovery confirms them. Refine them at the lead check-in and run the same size gate on the actual diff. The gate skips `_test.go` and counts Go lines only. `internal/contracttest` does not count because it is outside every component directory in `budgets`. `internal/buildgate` is explicitly excluded and reported separately. Track harness changes separately from counted production code, tests and CI YAML.

| Component | Measured production lines | Limit | Estimated delta | Basis |
|---|---:|---:|---:|---|
| Contract, core and embedded contracts | 1,166 | 1,250 | 0 | Frozen contract and no planned Go changes. |
| Platform | 1,429 | 1,500 | +30 | Native paths, mode or owner checks if confirmed. |
| Storage | 3,270 | 3,350 | 0 | No planned storage changes. |
| Identity | 979 | 1,700 | 0 | Outside planned seams. |
| Governance | 1,296 | 1,600 | 0 | Outside planned seams. |
| Membership | 3,507 | 3,650 | 0 | Outside planned seams. |
| Messaging | 2,064 | 3,200 | 0 | Outside planned seams. |
| Roster | 324 | 500 | 0 | Outside planned seams. |
| Manager | 546 | 700 | 0 | Outside planned seams. |
| Status | 1,637 | 1,700 | 0 | Outside planned seams. |
| API | 1,701 | 1,750 | 0 | Outside planned seams. |
| CLI | 4,366 | 4,450 | +35 | Setup, attach or local state if confirmed. |
| Install | 4,625 | 5,200 | +40 | Wake configuration or executable path if confirmed. |
| Launcher | 117 | 2,300 | 0 | Outside planned seams. |
| Wake | 1,938 | 2,100 | +30 | Native wake path or process handling if confirmed. |
| Contract test harness (outside budget dirs) | Not reported | — | +80 uncounted | Fixture execution or preflight corrections if confirmed. |
| Buildgate (excluded) | 245 | — | +30 uncounted if needed | Conditional targeted selector. Planned guard and seed tests add zero production lines. |

## Charter: token estimates

Estimates are agent tokens per listed action or round. Mechanical steps use commands or CI for the decision and estimate agent effort to invoke them and record results. Judgment steps estimate the agent work for interpreting evidence or choosing a design, fix or verdict. Review round 2 is conditional at each checkpoint, including each WP, and remaining blockers go to the lead.

| Agent-facing step | Classification | Estimated tokens |
|---|---|---:|
| Specify intent, outcomes and scope | Judgment | 2,000 |
| Research baseline and design the plan | Judgment | 4,000 |
| Post-plan Astra review, round 1 | Judgment | 3,000 |
| Fold plan findings and post-plan Astra review, round 2 if needed | Judgment | 2,500 |
| Author tasks and split WP scope | Judgment | 3,000 |
| Finalize tasks and verify generated ownership and dependencies | Mechanical | 600 |
| Analyze coverage and cross-artifact consistency per run | Mechanical | 1,500 |
| Resolve analysis findings and verify the folds | Judgment | 2,500 |
| Resolve profiles and supply the workspace and charter context for each WP handoff | Mechanical | 600 per WP |
| WP01 implement matrix, diagnostics and baseline test | Judgment | 5,000 |
| WP01 run local checks and validate the pin | Mechanical | 500 |
| WP01 Astra review, round 1 / round 2 if needed | Judgment | 3,000 / 1,800 |
| WP01 implementation corrections if needed | Judgment | 2,000 per round |
| Resolve approved WP01 head, publish discovery draft and record run metadata | Mechanical | 800 |
| Reconcile discovery evidence and record per-OS outcomes | Mechanical | 1,000 |
| Rerun affected discovery jobs and record attempts, if needed | Mechanical | 600 |
| Triage discovery failures and audit exclusions | Judgment | 2,000 |
| Lead check-in on audit rulings and WP02 scope | Judgment | 1,500 |
| WP02 define the exact-ID selector contract and failing black-box test, if triggered | Judgment | 1,500 |
| WP02 implement dispositions, fixes and final pin | Judgment | 7,000 |
| WP02 run local checks | Mechanical | 1,200 |
| Publish the approved WP02 head and collect Check-in B CI | Mechanical | 800 |
| WP02 Astra review, round 1 / round 2 if needed | Judgment | 4,000 / 2,500 |
| WP02 implementation corrections if needed | Judgment | 3,000 per round |
| WP03 implement blocking workflow and supporting tests | Judgment | 4,500 |
| WP03 run local checks | Mechanical | 600 |
| WP03 Astra review, round 1 / round 2 if needed | Judgment | 3,500 / 2,200 |
| WP03 implementation corrections if needed | Judgment | 2,000 per round |
| Merge the approved WP03 head into discovery, run hygiene and coordinate seeded and recovery CI | Mechanical | 1,500 |
| Verify Check-in C failure classifications and clean recovery | Mechanical | 900 |
| Accept and consolidate the lane heads | Mechanical | 700 |
| Post-merge Astra review, round 1 / round 2 if needed | Judgment | 4,000 / 2,500 |
| Address significant post-merge findings if needed | Judgment | 3,000 |
| Collect and reconcile CI on the actual final PR head for the lead check | Mechanical | 900 |
| Record the final lead check and one Sonnet judgment | Judgment | 2,000 |

## Deletion budget (P16)

The predecessor Python system has no equivalent CI gate. This mission deletes zero lines from that system, so the deletion budget is **0 lines**. WP01 temporarily sets job-level `continue-on-error` on the macOS and Windows Slice-1 jobs. WP03 owns removal at T009 in this mission, before the final PR.

## Analysis folds (2026-12-01)

### Analysis folds round 3: simpler evidence design (lead ruling 20:21Z)

WP approvals use Astra code review and local checks. The lead reviews hosted evidence at A–C and the final mission PR supplies the last CI gate. The [evidence model](#evidence-model) governs the handoffs.

## Complexity Tracking

No charter violations.

## Implementation Concern Map

### IC-01 — Matrix and result evidence

- **Purpose**: Run the same managed gate on three OSes and preserve each leg's outcome.
- **Relevant requirements**: FR-001, FR-004, NFR-001, SC-001.
- **Affected surfaces**: `.github/workflows/ci.yml:90`, `internal/buildgate/vectorgate/main.go:33`.
- **Sequencing/depends-on**: None.
- **Risks**: Tolerated CI failures and partial logs can hide a build or setup failure. Capture raw step outcomes, both output streams and the per-OS ID reconciliation.

### IC-02 — Exclusion integrity

- **Purpose**: Ratchet the exact declared vector/OS pairs while retaining unrelated gaps.
- **Relevant requirements**: FR-003, FR-004, C-001.
- **Affected surfaces**: `internal/contracttest/gates/active_ids_test.go:46`, `internal/contracttest/run/preflight.go:32`, `internal/buildgate/vectorgate/main.go:109`.
- **Sequencing/depends-on**: None for the initial pin. WP02 updates the pin to reflect the lead-approved dispositions.
- **Risks**: Inherited or nested reasons, mixed gaps and accidental widening.

### IC-03 — Client and harness parity

- **Purpose**: Restore frozen behavior for confirmed Ubuntu, Windows and macOS failures.
- **Relevant requirements**: FR-002, NFR-002, C-001, C-002.
- **Affected surfaces**: WP02’s bounded paths above.
- **Sequencing/depends-on**: IC-01 discovery and the lead check-in. IC-02 checks any exclusions.
- **Risks**: Shared fixes may affect all three OSes. Check-in B covers all three native legs with the final pin.
