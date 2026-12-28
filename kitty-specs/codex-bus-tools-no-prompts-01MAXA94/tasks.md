# Tasks: Codex uses the bus tools without per-command approval

**Mission**: `codex-bus-tools-no-prompts-01MAXA94` | **Planning/base branch**: `feat/codex-bus-tools` | **Merge target**: `feat/codex-bus-tools`, then a PR into `main`
**Inputs**: [spec.md](spec.md), [plan.md](plan.md) (its "Post-plan review r1 folds", "Orchestrator rulings on the r1 fold" and "Post-plan review r2 folds (2026-12-28)" sections govern where they differ from earlier text), [research.md](research.md), [data-model.md](data-model.md), [quickstart.md](quickstart.md), [contracts/](contracts/README.md)

Three work packages, as plan.md *Work package sketch* (post-plan r1 fold 6) defines them. Security properties: **pre-approval** (which bus tools Codex runs without asking) and **location safety** (C-004: no unsafe location reported as merely not writable). Both are carried by WP02 and named in its reviewers' brief.

## Ownership

Each file is in exactly one WP. Changes from the plan sketch, made while tasking (2026-12-28), each because the sketch would otherwise land a WP red or give one file two owners:

- **`docs/design/slice-1-contracts/surfaces.md` belongs to WP01 only.** The sketch gave it to WP01 (installer text) and WP02 (new-code text). `finalize-tasks` refuses overlapping `owned_files`, and no gate reads `surfaces.md` against the catalogue (`internal/contracttest/validate` reads only its Transport table), so WP01 writes both sections. That is contract-first (charter P2).
- **WP02 also owns** `internal/contract/codes_test.go`, `internal/schemacheck/check_test.go` (it asserts 86 catalogue codes at `:415`), `internal/contracttest/gates/testdata/frozen-vector-ids.txt` (`TestFrozenVectorIDs` refuses a vector id not in the list), and `internal/contracttest/validate/validate_test.go` (only if it has to change). D135's new code touched the same files (commit `9a62c886`).
- **The new vector is fixed now** so D136 can name it: id `cl-location-not-writable`, appended to `docs/design/slice-1-contracts/vectors/cli-local.json` (WP02).
- **WP03 owns** `internal/cli/agent_instructions_test.go` (post-plan r2 N1).

## Two plan points the WPs handle by stopping, not by editing D136

- D136 is written once by WP01, before WP02 runs the FR-005 probe. D136 therefore records the probe's method, server name and pass rule, and says the evidence is saved with the mission's review records; it does not quote results. WP02 saves the evidence and cites it in the PR.
- Ruling 2 (plan *Rulings*) lets WP02 fall back to a Go-test delegation if the vector runner cannot place the state dir, and "record why in D136". D136 is WP01's. If WP02 needs the fallback, it stops and tells the lead; it does not edit `freeze.md` or `freeze-rows.txt`.

## Subtask Index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Write freeze row D136 (every decision of the mission) | WP01 | |
| T002 | Append "Amended by D136" to D134 | WP01 | |
| T003 | slice-1 `surfaces.md` installer text (*The entry*, *Reinstall*) | WP01 | [P] |
| T004 | slice-1 `surfaces.md` text for `location_not_writable` | WP01 | [P] |
| T005 | Regenerate `freeze-rows.txt`, run the gates | WP01 | |
| T006 | Catalogue code 87, envelope enum and clause, the 12 CLI schemas, `contract-tests.md` | WP02 | |
| T007 | Go code constant and catalogue, mirrors in `internal/wake`, code lists and counts in tests | WP02 | |
| T008 | Participant mark on `Local`, `writeRefusal`, classifying directory variant | WP02 | |
| T009 | Use at the two leaf sites; errno unit tests; real-filesystem test | WP02 | |
| T010 | Vector `cl-location-not-writable`, frozen vector ids, SC-003 Go test | WP02 | |
| T011 | Codex entry: the list, the held tool, `replaced_legacy`, the entry tests and security tests | WP02 | |
| T012 | Probe entry printer and the FR-005 live probe | WP02 | |
| T013 | Pins and line budgets, gofmt, full test runs | WP02 | |
| T014 | Rewrite the Codex skill `codex.md` for the MCP route | WP03 | |
| T015 | `agent_instructions_test.go`: `codex.md` minimum 0 | WP03 | |
| T016 | New skill test file in `internal/install` | WP03 | |
| T017 | New `docs/operator/codex.md` | WP03 | [P] |
| T018 | README and `docs/concepts.md` links | WP03 | [P] |

## Phase 1 - Contracts first

### WP01 - D136 and slice-1 contract text (IC-1)

Prompt: [tasks/WP01-d136-contract-text.md](tasks/WP01-d136-contract-text.md)

- **Goal**: publish D136, the D134 amendment marker and the slice-1 `surfaces.md` text (installer entry and the new code) before any Go change.
- **Priority**: P1. **Dependencies**: none.
- **Subtasks**:
  T001 Write freeze row D136 (WP01)
  T002 Append "Amended by D136" to D134 (WP01)
  T003 slice-1 `surfaces.md` installer text (WP01)
  T004 slice-1 `surfaces.md` text for `location_not_writable` (WP01)
  T005 Regenerate `freeze-rows.txt`, run the gates (WP01)
- **Independent test**: `TestFreezeRows` passes with the regenerated pin; the untagged suite is green.
- **Risks**: D136 is frozen once written; a missing decision cannot be added later by another WP.

## Phase 2 - The refusal and the Codex entry

### WP02 - location_not_writable, then the Codex entry (IC-3, IC-2)

Prompt: [tasks/WP02-refusal-and-codex-entry.md](tasks/WP02-refusal-and-codex-entry.md)

- **Goal**: the participant-only refusal `location_not_writable` with its contracts and vector, then the 23-name pre-approval in the Codex entry, with the security tests and the FR-005 probe.
- **Priority**: P1. **Dependencies**: WP01.
- **Security**: PRE-APPROVAL and LOCATION SAFETY; both in the reviewers' brief.
- **Subtasks**:
  T006 Catalogue code 87, envelope, 12 CLI schemas, `contract-tests.md` (WP02)
  T007 Go code constant, catalogue, mirrors, code lists (WP02)
  T008 Participant mark, `writeRefusal`, classifying directory variant (WP02)
  T009 Two leaf sites, errno unit tests, real-filesystem test (WP02)
  T010 Vector, frozen vector ids, SC-003 Go test (WP02)
  T011 Codex entry and its tests (WP02)
  T012 Probe entry printer and FR-005 live probe (WP02)
  T013 Pins, line budgets, gofmt, full runs (WP02)
- **Independent test**: the targeted tests of quickstart.md, the coverage gate with the new vector, `TestSlice4bContractPins`, `internal/buildgate`, the untagged suite and the tagged run.
- **Risks**: an owner-check or link error reclassified as not writable (C-004); a held or unserved tool pre-approved; an operator value overwritten.

## Phase 3 - Skill and docs (parallel with WP01 and WP02)

### WP03 - Codex skill and operator docs (IC-4)

Prompt: [tasks/WP03-codex-skill-and-docs.md](tasks/WP03-codex-skill-and-docs.md)

- **Goal**: the Codex skill sends seats to the MCP tools; an operator page documents the route, the list, opting out, the shell route's settings and the credential read limit.
- **Priority**: P2. **Dependencies**: none.
- **Subtasks**:
  T014 Rewrite `codex.md` for the MCP route (WP03)
  T015 `agent_instructions_test.go`: `codex.md` minimum 0 (WP03)
  T016 New skill test file in `internal/install` (WP03)
  T017 New `docs/operator/codex.md` (WP03)
  T018 README and `docs/concepts.md` links (WP03)
- **Independent test**: the skill tests in `internal/cli` and `internal/install`, the links gate, the untagged suite.
- **Risks**: the skill sentence on commands with no tool tripping the wait-scope check; a store file name or token path in the docs (NFR-003).

## Dependency graph

```
WP01 ──> WP02
WP03 (independent)
```

Every WP lands with every gate green. `internal/buildgate/gates_test.go` and `slice4b-contract-pins.txt` are WP02's; `freeze-rows.txt` is WP01's.
