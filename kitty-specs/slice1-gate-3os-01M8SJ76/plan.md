# Implementation Plan: Slice-1 vector gate on Windows, macOS and Linux

**Branch**: `kitty/mission-slice1-gate-3os-01M8SJ76` (main base `44e40cfc`) → `feat/89-slice1-3os` → final PR to `main` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)  
**Input**: Agent-bus #89, PR #87 and the 2026-12-01 19:44Z [lead ruling](decisions/DM-01M8SJ7JZ7AMKM2TRBHXTJAYMK.md), decision `01M8SJ7JZ7AMKM2TRBHXTJAYMK`.  
**Status**: Post-plan review folded.

## Summary

Run Slice-1’s frozen vectors on Ubuntu, macOS and Windows. WP01 wires discovery and pins the baseline exclusions. The lead check-in audits those exclusions and scopes WP02 using complete native CI results. WP02 closes findings on all three OSes, with a Windows and macOS focus. WP03 makes every leg blocking and proves both failure classes turn the check red in CI.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod:3`) and GitHub Actions YAML with Bash steps.  
**Primary Dependencies**: Existing Actions checkout and Go setup, the candidate executable, and the format-2 executable at `FORMAT2_PIN` (`.github/workflows/ci.yml:11-12,94-110`).  
**Storage**: Existing format-3 state and format-2 test inputs. No schema, data model or migration changes.  
**Testing**: Managed `vectorgate --select all-ci --require-zero-gaps` with both binaries, exact exclusion guard, OS-specific fail-first and rerun evidence, freeze guards and `TestSizeGate`.  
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
3. **Fix and freeze.** Use each affected vector’s native discovery failure as fail-first evidence. If discovery excluded the vector, capture its first native outcome after enabling it. After a fix, rerun the affected vector on its OS and record the outcome. Slice-1 vector or fixture JSON is outside WP02’s ownership. An approved change needs the next available freeze row after D52, regenerated pins and passing freeze guards. Arrange any freeze-row or pin work outside WP02’s ownership with the lead before editing. Preserve the frozen format. [Freeze record](../../docs/design/slice-1-contracts/freeze.md#L296)
4. **Final gate.** At the post-mission lead check after consolidation and review fixes, require zero gaps and zero product failures on each leg of the final PR from `feat/89-slice1-3os` to `main`. Passes plus pinned and justified exclusions must account for every selected ID on each OS. A failed leg produces a named red check that maintainers honor by convention. Branch protection is outside scope.

## Post-plan review folds (Codex gpt-6.2-astra, 2026-12-01)

1. **B1 — Exclusion audit.** At the lead check-in, record a disposition and rationale for every existing OS/vector exclusion in the [audit inventory](research.md#current-os-declarations), including all 13 active pairs. Record **KEEP** only when the contract truly cannot apply on that OS, with the specific reason, or **RUN NATIVELY** for portable behavior. The Windows executor already creates owner-only directories for `make_dir` with `0700`, including the setup for `cl-provider-floor` and `cl-install-conversation`. Running these natively may require narrowing the explicit-mode preflight. WP02 applies the rulings and updates the active pin to the exact retained and newly approved active pairs. [Windows directory executor](../../internal/contracttest/run/files.go#L108) [Mode preflight](../../internal/contracttest/run/registry.go#L136)
2. **B2 — WP01 approval and discovery handoff.** Approve WP01 on matrix wiring, summary and evidence capture, and an initial pin equal to the 13 active baseline pairs. After approval, resolve the WP01 lane branch from the finalized lane manifest. The orchestrator creates `discovery/89-slice1-3os` at the approved WP01 lane head SHA and publishes it after both hygiene checks pass. The lead opens a **DRAFT** PR from that branch with explicit base `main`. Record the approved lane branch and SHA, discovery head SHA, base SHA, tested PR merge SHA, CI run ID and attempt. Hold pushes to the discovery branch while the evidence run is in flight. Give the candidate build, format-2 build and gate steps IDs. Publish their raw outcomes in an `always()` summary with the gate’s stdout and stderr captured using `2>&1 | tee` under `pipefail`. Reconcile all 321 selected IDs on each OS exactly once using `executed + excluded + failed + gaps = selected`, where executed counts passing executions. Record build and gate minutes per OS. An empty, cancelled or unreconciled run, or a leg missing proof that the format-2 secondary was built and invoked, is incomplete evidence. Record a genuine migration failure with invocation proved as a WP02 finding. For an incomplete run, the orchestrator reruns the failed or affected jobs and records each attempt. If a WP01 wiring defect caused the incomplete run, reopen WP01 through a review-cycle rejection, fix it and obtain re-approval before publishing the replacement and repeating discovery. WP02 starts after the lead check-in with complete evidence or a recorded lead waiver. A waiver leaves SC-001 evidence incomplete. Keep the draft open through WP03’s proof and close it unmerged afterwards.
3. **B3 — One OS fix package.** WP02 delivers the applied exclusion audit, a fix or lead-approved exclusion for every discovery failure or gap, and native `all-ci` rerun evidence on Ubuntu, macOS and Windows. Update the final exclusion pin before the evidentiary reruns. Before approval, the orchestrator merges the WP02 candidate lane head into `discovery/89-slice1-3os` and pushes after both hygiene checks pass. Use the WP01 evidence fields, recording the candidate lane branch and SHA, discovery head SHA, base SHA, tested PR merge SHA, CI run ID and attempt, and the per-OS summaries and timing. Verify the tested revision includes the exact candidate code and pin. Astra approves only the candidate SHA recorded for complete, passing evidence. Repeat the evidence run for any changed candidate and hold discovery pushes while the run is in flight. Include all three reruns and the audit even when discovery finds zero failures. Bound ownership at task finalization to the paths below. Post any fix requiring another area to the lead before editing it. WP03 depends on WP02, yielding `WP01 → WP02 → WP03`.
4. **B4 — Real CI blocking proof.** WP03 removes tolerated legs. The discovery branch already contains the WP02 lane head approved against its candidate evidence. The orchestrator verifies that SHA and merges the approved WP03 lane head, recording its branch, approved SHA and resulting discovery head SHA. Run both reversible seeds with the workflow as WP03 leaves it. Commit seeds and recoveries only to discovery. Consolidation uses the finalized lane branches as usual. Run a product failure on one OS first and a non-OS harness gap on one OS second. Use a temporary harness or binary change for each seed and keep the frozen package intact. For each run record the discovery head, base and tested PR merge SHAs, the run ID and attempt, and the check conclusions and affected vector ID. Before initial publication and every subsequent discovery push, including lane integrations, seeds and recoveries, the orchestrator runs and records `go run ./cmd/hygiene` and `go run ./cmd/hygiene --range origin/main..HEAD` on that revision. Remove each seed before starting the next proof and record an unseeded run with all three legs green after each removal. Keep the vectorgate classification and exit-status unit tests as supporting evidence, including status 1 for each failure class and status 0 with the seed removed.

**Evidence controls.** Reuse vectorgate’s checks for mixed, nested and non-OS reasons, unexpected pending results and missing IDs. Preserve the existing exact pin of the four `ci:false` IDs. The stub conformance suite allows non-Linux `managed-only` pending, so use the native managed gate for coverage evidence. Require loopback for every managed vector. In discovery, record a successful secondary build and proof of invocation for `st-migrate-format-2` with its classified outcome. A pass proves invocation. For a failing probe, capture process-launch or output evidence that identifies the secondary and the vector. Require the probe to pass on clean reruns. Group repeated Windows graceful-stop fallback failures by shared cause once confirmed and retain every affected ID. The discovery baseline is 963 selected pairs, 950 expected to execute and 13 exclusions. Use measured build and gate minutes for timeout and cost estimates. [Vectorgate tests](../../internal/buildgate/vectorgate/vectorgate_test.go#L126) [Classification](../../internal/buildgate/vectorgate/main.go#L200) [Conformance pin and stub](../../internal/contracttest/run/conformance_test.go#L133) [Windows stop fallback](../../internal/contracttest/run/server.go#L112)

## Work package design

| WP | Scope | Owns | Depends on |
|---|---|---|---|
| WP01 | Three-OS discovery wiring, summary and evidence capture, initial 13-pair pin (FR-001, FR-002 discovery record, FR-003, SC-001) | `.github/workflows/ci.yml`, `internal/buildgate/vectorgate/slice1_exclusions_test.go` | — |
| WP02 | OS client and harness gaps (all three OSes; Windows and macOS focus). Apply audit dispositions, close discovery failures and gaps, update the exclusion pin and record three native reruns (FR-002, FR-003, NFR-001/002, SC-002) | `internal/contracttest/run/**`, `internal/platform/**`, `internal/install/**`, `internal/cli/**`, `internal/wake/**` | WP01 and lead check-in with complete evidence or recorded waiver |
| WP03 | Blocking gate, two seeded red runs and clean recoveries on the draft discovery branch with the workflow as WP03 leaves it (FR-004, NFR-001/002, SC-002 final PR handoff, SC-003) | `docs/design/slice-1-contracts/README.md`, `internal/buildgate/vectorgate/slice1_seed_test.go` | WP02 |

**Recorded out-of-map edits**

- WP02 updates the exclusion pin in WP01’s `internal/buildgate/vectorgate/slice1_exclusions_test.go` after notifying the lead. Slice-1 vector or fixture JSON requires a lead ruling and the next available freeze row after D52, plus regenerated pins and passing freeze guards.
- If a lead ruling requires exact-ID selection, WP02 coordinates the selector contract, test and implementation as an out-of-map edit before touching those paths.
- WP03 removes Slice-1 tolerance in WP01’s `.github/workflows/ci.yml` after notifying the lead.

**Review.** Codex `gpt-6.2-sol` implements. Codex `gpt-6.2-astra` reviews each WP and runs both read-only checkpoints. Post-plan review covered the spec, plan and research before tasks. For WP03, review the unseeded lane diff first so the orchestrator has an approved revision to merge into discovery for hosted proof. The WP03 evidence review checks the two seeded red runs and clean recoveries there. Post-merge review covers the full mission diff on `feat/89-slice1-3os` before it reaches `main`. Fold significant findings into the plan or implementation. One Claude Sonnet final judgment under Kent's conserve-Claude ruling through the 2026-12-03 reset. At the post-mission lead check, the orchestrator verifies clean three-OS CI against the actual final PR head after consolidation and review fixes.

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
| WP01 run local tests and validate the pin | Mechanical | 500 |
| WP01 Astra review, round 1 / round 2 if needed | Judgment | 3,000 / 1,800 |
| WP01 implementation corrections if needed | Judgment | 2,000 per round |
| Resolve approved WP01 head, publish discovery draft and record run metadata | Mechanical | 800 |
| Reconcile discovery evidence and record per-OS outcomes | Mechanical | 1,000 |
| Rerun affected discovery jobs and record attempts, if needed | Mechanical | 600 |
| Triage discovery failures and audit exclusions | Judgment | 2,000 |
| Lead check-in on audit rulings and WP02 scope | Judgment | 1,500 |
| WP02 define the exact-ID selector contract and failing black-box test, if triggered | Judgment | 1,500 |
| WP02 implement dispositions, fixes and final pin | Judgment | 7,000 |
| WP02 run local checks and collect native rerun and targeted evidence | Mechanical | 1,200 |
| Publish the WP02 candidate on discovery, run hygiene and tie the evidence to its SHA | Mechanical | 800 per candidate |
| WP02 Astra review, round 1 / round 2 if needed | Judgment | 4,000 / 2,500 |
| WP02 implementation corrections if needed | Judgment | 3,000 per round |
| WP03 implement blocking workflow and supporting tests, and design seeds | Judgment | 4,500 |
| WP03 run local classification, size and freeze checks | Mechanical | 600 |
| WP03 Astra review, round 1 / round 2 if needed, including hosted evidence | Judgment | 3,500 / 2,200 |
| WP03 implementation corrections if needed | Judgment | 2,000 per round |
| Merge the approved WP03 head into discovery, run hygiene and coordinate seeded and recovery CI | Mechanical | 1,500 |
| Verify the hosted failure classifications and recovery against the approved revision | Mechanical | 900 |
| Accept and consolidate the lane heads | Mechanical | 700 |
| Post-merge Astra review, round 1 / round 2 if needed | Judgment | 4,000 / 2,500 |
| Address significant post-merge findings if needed | Judgment | 3,000 |
| Collect and reconcile CI on the actual final PR head for the lead check | Mechanical | 900 |
| Record the final lead check and one Sonnet judgment | Judgment | 2,000 |

## Deletion budget (P16)

The predecessor Python system has no equivalent CI gate. This mission deletes zero lines from that system, so the deletion budget is **0 lines**. WP01 temporarily sets job-level `continue-on-error` on the macOS and Windows Slice-1 jobs. WP03 owns removal at T009 in this mission, before the final PR.

## Analysis folds (2026-12-01)

### Round 1

- **I1** — WP03 acceptance uses the two seeded red runs and the clean recoveries on discovery with the workflow as WP03 leaves it. The lead checks the actual final PR after consolidation and review fixes.
- **I2** — The orchestrator resolves Implementer Ivan and supplies the profile inline to each Codex implementer, who runs no Spec Kitty commands.
- **I3** — Discovery requires proof of the secondary build and invocation and a reconciled vector report. A genuine migration failure with invocation proved goes to WP02. Clean reruns require a pass.
- **I4** — The plan and task index follow frontmatter ownership and record the cross-WP guard and workflow edits, plus the lead ruling and freeze row required for Slice-1 JSON.
- **I5** — WP02 completes T008 before the T007 evidentiary native runs. Earlier runs are exploratory.
- **A1** — The orchestrator creates `discovery/89-slice1-3os` at WP01’s approved SHA, merges approved WP02 and WP03 lane heads into it, and keeps all seeds and recoveries there. Record lane, discovery, base and tested merge SHAs. Consolidation consumes the lane branches.
- **A2** — WP02 owns findings on all three OSes, with a Windows and macOS focus and an Ubuntu native rerun.
- **A3** — The maintainer story and SC-003 specify a named red check that maintainers honor by convention.
- **C1** — The task index maps every FR, NFR, constraint and success criterion, including FR-002 discovery in WP01 T004 and the post-approval SC-001 lead check-in.
- **C2** — The plan records measured component counts and estimated deltas, including wake, and identifies the uncounted harness paths.
- **U1** — A `ci:false` RUN NATIVELY ruling requires a targeted native `vectorgate --select <id>` run outside the 321-ID CI reconciliation. If needed, route the selector implementation to the lead as an out-of-map edit.
- **CH1** — The P1 table classifies agent-facing steps and estimates tokens. The P16 budget records zero predecessor Python deletions.
- **CH2** — The orchestrator records both hygiene checks before every temporary seed or recovery push to discovery.

### Round 2

U1 supersedes the WP02 approval sequence in round 1 A1. CH2 expands the hygiene checks recorded in round 1.

- **U1** — Before approval, the orchestrator merges and publishes the WP02 candidate lane head on discovery and ties hosted evidence to that candidate SHA with WP01’s bookkeeping. Astra approves only the SHA backed by that run. A changed candidate requires a fresh evidence run.
- **U2** — The orchestrator reruns failed or affected jobs when discovery is incomplete. A WP01 wiring defect triggers a review-cycle rejection, correction and re-approval, then fresh discovery. WP02 starts with complete evidence or a recorded lead waiver.
- **CH1** — The current gate accepts `http-only` and `all-ci` only. If a ruling requires exact-ID selection, the conditional task in T005 puts the versioned selector contract and failing black-box test ahead of implementation. [Flag inspection](research.md#exact-id-selection)
- **I1** — WP02 frontmatter now lists T005, T006, T008, T007 so the final pin precedes evidentiary reruns.
- **C1** — WP01 references SC-001, WP02 references SC-002 and NFR-001, and WP03 references SC-002 for the final PR handoff and SC-003 for the blocking proof.
- **CH2** — The orchestrator records both hygiene checks before the initial discovery push and every later discovery push.
- **CH3** — The deletion budget records the temporary macOS and Windows tolerance. WP03 removes it at T009 before the final PR.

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
- **Risks**: Shared fixes may affect all three OSes. Run all three legs natively after applying all dispositions, fixes and the final pin.
