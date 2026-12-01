# Implementation Plan: Slice-1 vector gate on Windows, macOS and Linux

**Branch**: `kitty/mission-slice1-gate-3os-01M8SJ76` (main base `44e40cfc`) → `feat/89-slice1-3os` → final PR to `main` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)  
**Input**: Agent-bus #89, PR #87 and the 2026-12-01 19:44Z [lead ruling](decisions/DM-01M8SJ7JZ7AMKM2TRBHXTJAYMK.md), decision `01M8SJ7JZ7AMKM2TRBHXTJAYMK`.  
**Status**: Post-plan review folded.

## Summary

Run Slice-1’s frozen vectors on Ubuntu, macOS and Windows. WP01 wires discovery and pins the baseline exclusions. The lead check-in audits those exclusions and scopes WP02 using complete native CI results. WP02 closes the Windows and macOS findings. WP03 makes every leg blocking and proves both failure classes turn the check red in CI.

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
| P1 and P6, deterministic and honest results (`:10-12,21-23`) | CI builds, runs, classifies and summarizes mechanically. The orchestrator records the run reference and the lead decides fix scope and any contract change. Expected agent effort per discovery cycle is roughly 1,000 tokens to record and check the results, plus 1,000–2,000 for lead triage and scoping, depending on findings. An incomplete run is recorded as incomplete. |
| P2 and P8, contracts first and narrow surfaces (`:13-14,26-27`) | The frozen vectors supply the fail-first tests. The design reuses the existing runner, CLI and platform seams. |
| P11, P12 and P13, least privilege and platform builds (`:33-38`) | Use owner-only fixtures and loopback, retain read-only CI permissions, and build both binaries natively on each OS. No new dependency. |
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

Phase 0 findings and the discovery log live in [research.md](research.md). Phase 1 design and verification are below. The mission defines no new interfaces (`meta.json` records `contracts: none`), data entities or operator workflow.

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
2. **Exclusion guard.** Add the Slice-1 guard in `internal/buildgate/vectorgate/`, patterned on `internal/contracttest/gates/active_ids_test.go:46-99` and exercised by CI’s `go test ./...`. For each selected vector, resolve effective fixtures and their parents in execution order and evaluate managed `run.PendingReasons` for `darwin`, `linux` and `windows`, including nested steps. Pin the sorted exact active `vector-id/goos` pairs and demonstrate that an unpinned pair fails. Keep the guard in WP02’s file scope so that package can update the active pin with the dispositions. Inventory OS reasons outside `all-ci` in the audit.
3. **Fix and freeze.** Use each affected vector’s native discovery failure as fail-first evidence. If discovery excluded the vector, capture its first native outcome after enabling it. After a fix, rerun the affected vector on its OS and record the outcome. A lead-approved Slice-1 vector or fixture JSON change needs the next available freeze row after D52, regenerated pins and passing freeze guards. Arrange any freeze-row or pin work outside WP02’s ownership with the lead before editing. Preserve the frozen format. [Freeze record](../../docs/design/slice-1-contracts/freeze.md#L296)
4. **Final gate.** Require zero gaps and zero product failures on each leg of the final PR from `feat/89-slice1-3os` to `main`. Passes plus pinned and justified exclusions must account for every selected ID on each OS. The named check is required by convention. Branch protection is outside scope.

## Post-plan review folds (Codex gpt-6.2-astra, 2026-12-01)

1. **B1 — Exclusion audit.** At the lead check-in, record a disposition and rationale for every existing OS/vector exclusion in the [audit inventory](research.md#current-os-declarations), including all 13 active pairs. Record **KEEP** only when the contract truly cannot apply on that OS, with the specific reason, or **RUN NATIVELY** for portable behavior. The Windows executor already creates owner-only directories for `make_dir` with `0700`, including the setup for `cl-provider-floor` and `cl-install-conversation`. Running these natively may require narrowing the explicit-mode preflight. WP02 applies the rulings and updates the active pin to the exact retained and newly approved active pairs. [Windows directory executor](../../internal/contracttest/run/files.go#L108) [Mode preflight](../../internal/contracttest/run/registry.go#L136)
2. **B2 — WP01 approval and discovery handoff.** Approve WP01 on matrix wiring, summary and evidence capture, and an initial pin equal to the 13 active baseline pairs. After approval, resolve the WP01 lane branch from the finalized lane manifest. The orchestrator pushes that branch and the lead opens a **DRAFT** PR with explicit base `main`. Record the lane head SHA, base SHA, tested PR merge SHA, CI run ID and attempt. Hold pushes to the discovery branch while the evidence run is in flight. Give the candidate build, format-2 build and gate steps IDs. Publish their raw outcomes in an `always()` summary with the gate’s stdout and stderr captured using `2>&1 | tee` under `pipefail`. Reconcile all 321 selected IDs on each OS exactly once using `executed + excluded + failed + gaps = selected`, where executed counts passing executions. Record build and gate minutes per OS. An empty, cancelled or unreconciled run is incomplete evidence. Discovery evidence and SC-001 are due at the lead check-in after WP01 approval. Keep the draft open through WP03’s proof and close it unmerged afterwards.
3. **B3 — One OS fix package.** WP02 delivers the applied exclusion audit, a fix or lead-approved exclusion for every discovery failure or gap, and native `all-ci` rerun evidence on Windows and macOS. Include both OS reruns and the audit even when discovery finds zero failures. Bound ownership at task finalization to the paths below. Post any fix requiring another area to the lead before editing it. WP03 depends on WP02, yielding `WP01 → WP02 → WP03`.
4. **B4 — Real CI blocking proof.** WP03 removes tolerated legs. Use the WP02 fixes and WP03 blocking workflow on the draft discovery PR branch for two separate reversible seeds. Run a product failure on one OS first and a non-OS harness gap on one OS second. Use a temporary harness or binary change for each seed and keep the frozen package intact. For each run record the run ID and attempt, named red leg, affected vector ID and two green sibling checks. Remove each seed before starting the next proof and record an unseeded run with all three legs green after each removal. Keep the vectorgate classification and exit-status unit tests as supporting evidence, including status 1 for each failure class and status 0 with the seed removed.

**Evidence controls.** Reuse vectorgate’s checks for mixed, nested and non-OS reasons, unexpected pending results and missing IDs. Preserve the existing exact pin of the four `ci:false` IDs. The stub conformance suite allows non-Linux `managed-only` pending, so use the native managed gate for coverage evidence. Require loopback for every managed vector and capture a pass for `st-migrate-format-2` as proof the secondary ran. Group repeated Windows graceful-stop fallback failures by shared cause once confirmed and retain every affected ID. The discovery baseline is 963 selected pairs, 950 expected to execute and 13 exclusions. Use measured build and gate minutes for timeout and cost estimates. [Vectorgate tests](../../internal/buildgate/vectorgate/vectorgate_test.go#L126) [Classification](../../internal/buildgate/vectorgate/main.go#L200) [Conformance pin and stub](../../internal/contracttest/run/conformance_test.go#L133) [Windows stop fallback](../../internal/contracttest/run/server.go#L112)

## Work package design

| WP | Scope | Owns | Depends on |
|---|---|---|---|
| WP01 | Three-OS discovery wiring, summary and evidence capture, initial 13-pair pin (FR-001, FR-003) | `.github/workflows/ci.yml`, Slice-1 exclusion guard in `internal/buildgate/vectorgate/` | — |
| WP02 | OS client and harness gaps (Windows and macOS). Apply audit dispositions, close discovery failures and gaps, update the exclusion pin and record native reruns on both OSes (FR-002, FR-003, NFR-002) | `internal/contracttest/run/**`, `internal/platform/**`, `internal/install/**`, `internal/cli/**`, `internal/wake/**`, `internal/buildgate/vectorgate/**`, and JSON under `docs/design/slice-1-contracts/vectors/` only for vectors or fixtures with a lead ruling and freeze row | WP01 and lead check-in (SC-001) |
| WP03 | Blocking gate. Seeded CI proof, clean recovery and final three-OS evidence (FR-004, NFR-001/002, SC-002/003) | `.github/workflows/ci.yml`, `internal/buildgate/vectorgate/` tests, `docs/design/slice-1-contracts/README.md` or `docs/design/contract-standard.md` for OS coverage where needed | WP02 |

**Review.** Codex `gpt-6.2-sol` implements. Codex `gpt-6.2-astra` reviews each WP and runs both read-only checkpoints. Post-plan review covered the spec, plan and research before tasks. Post-merge review covers the full mission diff on `feat/89-slice1-3os` before it reaches `main`. Fold significant findings into the plan or implementation. One Claude Sonnet final judgment under Kent's conserve-Claude ruling through the 2026-12-03 reset.

## Size budget

Expected deltas are small. After post-plan review, measure the base and record a production-line estimate per component. Refine those estimates at the lead check-in and run `TestSizeGate` on the actual diff (`internal/buildgate/gates_test.go:30-49,106-127`).

| Component | Base ceiling | Likely change |
|---|---:|---|
| Contract runner and gate harness | No separate component ceiling | Most likely fixture or runner corrections in WP02. Track production delta separately from tests and CI YAML. |
| Platform | 1,500 | Windows ACL and native-path handling, plus macOS filesystem or POSIX behavior if confirmed. |
| CLI | 4,450 | Setup, attach or local-state handling on either OS if confirmed. |
| Install | 5,200 | Wake config or executable-path handling if confirmed, chiefly on Windows. |
| Contract/core and embedded contracts | 1,250 | No planned production growth. Recheck if a lead-approved freeze change touches counted Go code. |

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

- **Purpose**: Restore frozen behavior for confirmed Windows and macOS failures.
- **Relevant requirements**: FR-002, NFR-002, C-001, C-002.
- **Affected surfaces**: WP02’s bounded paths above.
- **Sequencing/depends-on**: IC-01 discovery and the lead check-in. IC-02 checks any exclusions.
- **Risks**: Shared fixes may affect both OSes. Run both OS legs natively after applying all dispositions and fixes.
