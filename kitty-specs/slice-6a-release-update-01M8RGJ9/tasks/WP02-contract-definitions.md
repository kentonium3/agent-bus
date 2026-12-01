---
work_package_id: WP02
title: 'Contract definitions: 13 slice-1 codes and envelope, delegation metadata, errata, slice-6 schemas, CR-3 log event'
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-013
- FR-016
- C-007
planning_base_branch: feat/slice-6a-release-update
merge_target_branch: feat/slice-6a-release-update
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6a-release-update. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6a-release-update unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6a-release-update-01M8RGJ9
base_commit: 396d9e723a6ab7fbc9c697a91c86bf0553d9e4b4
created_at: '2026-12-01T10:48:52.159664+00:00'
subtasks:
- T005
- T006
- T007
- T008
- T009
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent:
- docs/design/slice-1-contracts/coverage-delegation.json
- docs/design/slice-6-contracts/package.json
- docs/design/slice-6-contracts/README.md
- docs/design/slice-6-contracts/catalogue.json
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- docs/design/slice-1-contracts/coverage-delegation.json
- docs/design/contract-standard.md
- docs/design/slice-6-contracts/package.json
- docs/design/slice-6-contracts/README.md
- docs/design/slice-6-contracts/catalogue.json
- docs/design/slice-6-contracts/schemas/**
- docs/design/slice-5-contracts/schemas/local/log-line.schema.json
- internal/contract/codes.go
- internal/contract/codes_test.go
- internal/contract/catalogue.go
- internal/contract/catalogue_test.go
- internal/schemacheck/check_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: Contract definitions: 13 slice-1 codes and envelope, delegation metadata, errata, slice-6 schemas, CR-3 log event

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

`kitty-specs/slice-6a-release-update-01M8RGJ9/spec.md` (including its dated amendments), `plan.md`, `research.md` and `data-model.md`.

**Precedence:** in plan.md, the section "Post-plan review R2 revision (2026-12-01)" governs where it differs from the "Post-plan review R1 revision", and both govern where they differ from the earlier text. The same applies to the dated amendments in spec.md, research.md and data-model.md. The lead's rulings D1, D2, D5, D6 and D7 are binding.

## Objective

Define every contract the slice needs except the vectors, surfaces and freeze records: the 13 install codes in the slice-1 catalogue and envelope enum (CR-1 (b)), the delegation metadata, the contract-standard errata, the slice-6 package with its schemas, the CR-3 log event, and the Go code constants.

## Context

Contracts come first (charter P2). WP03 (the shared-contract-file owner) then writes the surfaces, the ~40 vectors, the index and the freeze rows over these definitions, and validates the whole package before freezing ids.

**Lead rulings applied here:**
- CR-1 (b): the 13 codes are added to `docs/design/slice-1-contracts/catalogue.json` and to the `code` enum of `envelope.schema.json`. This departs from the mission input's "slice-6 catalogue" wording by lead ruling; the slice-6 `catalogue.json` stays empty (`codes: []`, `warnings: []`), as slice 5's is.
- Delegation (10:22Z): `coverage-delegation.json` lists the 13 codes with owner `slice-6-contracts`.
- CR-2 (yes): the `rollback_unverified` rows at contract-standard.md:314 and :450 distinguish `data.reason` `interrupted` (re-run finishes), `snapshot_unusable` (repair the snapshot, then re-run) and `store_written` (forward fix).
- CR-3 (yes): a new log event `carry_unknown_counters` (warn, component `status`, member `count`).
- **CR-5 (10:25Z), exact text:** the message of `post_switch_check_failed` is **"The new release failed its check; the state before the update was restored and verified."** No new code.
- R2-13 (lean, accepted): `release_untrusted` means a digest mismatch only. Message: "The release's digest does not match the operator's pin." Next step: "Check the pin with the release's publisher out of band; do not bypass it."
- D6: the example `update.apply` at contract-standard.md:77 becomes `install.apply`.

**Known red until WP03:** changing frozen slice-1 and slice-5 files without their freeze rows can make the frozen-file gates in `./internal/contracttest/gates` fail. WP03 adds the rows and pins. This WP's acceptance therefore excludes that package; WP03's acceptance includes it.

**Depends on:** WP01.

## Standing rules (binding for this WP)

- `GOTOOLCHAIN=go1.27.4` for every Go command.
- **Never print the process environment**: no `env`, `printenv`, `set`, `export -p`, full `go env`, or `os.Environ()` dumps, in commands, tests or logs. Check one named variable at a time, and only whether it is set.
- **Wait on background jobs by PID** (`wait $pid`); never `pgrep -f` loops. Verify that a killed process is gone by its PID.
- **Run `gofmt -l .` (empty output) before any push**; CI fails on it.
- **Any change to a row in `docs/design/slice-1-contracts/freeze.md`** must run `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows` and commit the regenerated pin. Only WP03 owns freeze.md and its pin in this mission.
- **Public repository.** Cite issues repo-qualified (kentonium3/agent-bus#24); never a bare number. No machine, host or account names, private repository names, personal paths, emails, IPs or secrets in code, tests, fixtures, commit messages or notes.
- **No live installs (D5).** Every test and vector uses temporary roots.
- **Shared contract files** (freeze.md and its pin, the frozen-id list, surfaces.md, the contract-tests.md vector index) belong to **WP03** alone. If this WP needs a change there, stop and report it; do not edit them.
- **Gate rows** (`internal/buildgate/gates_test.go`) belong to **WP04**, the first WP that crosses a gate. It lands all four ruled rows as its first edit: platform 1,500 and storage 3,350 with reason `lead recalibration 2026-12-01 (5): 6a after the R2 fold`; cli 4,450 and contract 1,200 with reason `lead recalibration 2026-12-01 (4): 6a and 4a estimates after plan`. Install stays 5,200.
- **Stay inside `owned_files`.** A small out-of-map edit needs a one-line rationale in the handoff.
- On any unexpected spec-kitty behaviour, stop and report the command, its output and `git status --short`.
- **Report the measured size per component** in the handoff: run `go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1` and quote the lines for contract, plus the total, against the plan's estimate. If a gate would be crossed, stop and report the numbers; do not squeeze code to fit.

### Subtask T005: The 13 codes in the slice-1 catalogue and envelope

**Steps**:

1. Add to `docs/design/slice-1-contracts/catalogue.json`, each with status, exit, http, retry, message, next_step and owner exactly as contract-standard.md :378-383, :420-431 and :436-453 state them, **except** where the errata above change the text: `approval_required` (refused, 2, http [409]), `restart_required` (ok, 0), `downgrade_refused`, `no_previous_release`, `previous_release_incomplete`, `release_invalid`, `release_untrusted`, `staging_failed`, `staging_io_failed` (retry true), `update_incomplete` (uncertain, 3), `post_switch_check_failed`, `rollback_unverified` (uncertain, 3), `source_unreachable` (uncertain, 3, retry true). Install codes have `http: null` except `approval_required`.
2. Add the same 13 codes to the `code` enum of `schemas/envelope.schema.json`, keeping its existing order rules.
3. `internal/schemacheck/check_test.go` `TestCatalogueEnvelope`: the expected count becomes 51 and the envelope enum must still equal the catalogue.
4. Do **not** add `source_denied`, `declined`, `applied_with_exclusions` or `protected_path_unsafe` (not emitted in 6a).

**Files**: slice-1 `catalogue.json`, `envelope.schema.json`, `internal/schemacheck/check_test.go`.

### Subtask T006: Delegation metadata and Go constants

**Steps**:

1. Write `docs/design/slice-1-contracts/coverage-delegation.json`: the 13 codes, each with `"owner": "slice-6-contracts"`, sorted by code.
2. `internal/contract/codes.go`: add the 13 `Code` constants. `catalogue.go`: add them to the required list so a missing catalogue entry panics at init. Update `codes_test.go` and `catalogue_test.go` (the embedded catalogue must still equal the file byte for byte).

**Files**: `coverage-delegation.json`, `internal/contract/{codes,catalogue}.go` and tests; contract +15-25 lines.

### Subtask T007: Contract-standard errata

**Steps**:

Edit `docs/design/contract-standard.md`:
1. :77 `update.apply` becomes `install.apply` (D6).
2. :314 and :450, `rollback_unverified`: the three `data.reason` values and their next steps (CR-2, "forward fix" wording for `store_written`).
3. `post_switch_check_failed`: the CR-5 wording, exactly as above, in **both** the failed-update guarantee table (:313, "The operator can rely on") and the catalogue row's message (:449) (post-plan R3 note).
4. The `release_untrusted` row: the R2-13 message and next step.
5. Add a short "Errata (slice 6a, 2026-12-01)" note listing these, citing the lead's rulings; WP03 records the freeze rows.

**Files**: `docs/design/contract-standard.md`.

### Subtask T008: The slice-6 package skeleton and schemas

**Steps**:

1. `docs/design/slice-6-contracts/package.json`: `{"base": "../slice-1-contracts", "extends_schemas": ["urn:agent-bus:contract:vector:1"]}`.
2. `README.md` modelled on slice 5's (layout, harness rules, base package, offline validation).
3. `catalogue.json`: `{"schema_version": 1, "title": "Slice-6 contract catalogue additions", "codes": [], "warnings": []}`.
4. Schemas under `schemas/`:
   - `cli/install.{plan,apply,status,verify,rollback}.response.schema.json`, each an `allOf` over `envelope:1` with its `operation` const, its code enum, and `data` per plan.md (plan with digest and numbered choices; `data.resume {executable, argv, command}`; `data.effects`; `data.reason`; `data.restart.command`);
   - `local/release-manifest.schema.json` (`local.release-manifest:1`, with the R2-10 grammars for `version` and `file`), `local/install-pointer.schema.json`, `local/update-journal.schema.json` (fields per data-model.md and its R1 and R2 amendments);
   - `vector.schema.json`: the vector schema extension adding the steps `release_fixture`, `install_inspect`, `store_stamp`, `run_until_marker`, and `env` on CLI steps.
5. Note in README that the 13 codes are catalogued in slice 1 and delegated here.

**Files**: `docs/design/slice-6-contracts/{package.json,README.md,catalogue.json,schemas/**}`.

### Subtask T009: CR-3 log event schema

**Steps**:

Add `carry_unknown_counters` to the `event` enum of `docs/design/slice-5-contracts/schemas/local/log-line.schema.json`. The production registry (`internal/api/observe.go`) and the slice-5 surfaces text are WP05 and WP03 respectively.

**Files**: one enum value.

## Definition of Done

- `go run ./cmd/contract-test validate docs/design/slice-1-contracts` passes (the delegation exemption from WP01 covers the 13 codes).
- `go run ./cmd/contract-test validate docs/design/slice-5-contracts` passes.
- The slice-6 schemas compile under the schema checker (`go test ./internal/schemacheck`). Slice-6 package validation is **not** run here: its `vectors/` and `contract-tests.md` belong to WP03 (post-plan R3-5).
- `go test ./internal/contract ./internal/schemacheck` passes.
- Size gate reported for contract.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- The handoff lists the measured size per component (or states that no gated component changed).

## Acceptance commands

```bash
gofmt -l .
go test ./internal/contract ./internal/schemacheck ./internal/contracttest/validate ./internal/contracttest/load -count=1
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-5-contracts
go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1
```
`./internal/contracttest/gates` may be red until WP03 adds the freeze rows; say which tests and why in the handoff.

## Risks

- Catalogue text drift from the contract standard: copy it, then apply only the named errata.
- The envelope enum and catalogue must match exactly (TestCatalogueEnvelope).

## Reviewer Guidance

Compare every catalogue row with the contract standard and the errata word for word; check the CR-5 message exactly; check that no non-emitted code was added.

## Review notes

Notes from the post-plan round-4 review and later reviews that are not high-severity data-loss or security findings are appended here.

- (post-plan R4, 2026-12-01) Where the schemas and records cite only the R1 and R2 evidence, add R3's `chain`/`ambiguous` evidence field and the single-chain rollback rule (lead ruling 10:29Z).

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6a-release-update-01M8RGJ9`. They consolidate into `feat/slice-6a-release-update`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP02 --agent <name> --mission slice-6a-release-update-01M8RGJ9
```
