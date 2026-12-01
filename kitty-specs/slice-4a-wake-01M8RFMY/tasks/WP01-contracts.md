---
work_package_id: WP01
title: slice-4a-contracts package (schemas, MCP tool descriptors, staged vectors), format-3 session schema widening, CI and gates wiring, D43 and pins
dependencies: []
requirement_refs:
- FR-004
- FR-006
- FR-007
- FR-008
- C-002
- C-004
planning_base_branch: feat/slice-4a-wake
merge_target_branch: feat/slice-4a-wake
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4a-wake. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4a-wake unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4a-wake-01M8RFMY
base_commit: 5d2524c544aac65f1a7c7f34e1a523f229a654ba
created_at: '2026-12-01T10:28:34.652500+00:00'
subtasks:
- T001
- T002
- T003
- T004
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- docs/design/slice-4a-contracts/package.json
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-4a-contracts/**
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/schemas/store/membership-sessions.schema.json
- .github/workflows/ci.yml
- internal/contracttest/validate/validate_test.go
- internal/contracttest/gates/**
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - slice-4a-contracts package (schemas, MCP tool descriptors, staged vectors), format-3 session schema widening, CI and gates wiring, D43 and pins

## ⚡ Do This First: Load Agent Profile

Use `/spk-charter-profile-load` to load profile `implementer-ivan` (role `implementer`, agent/tool `codex`).

## Objective

Create the live `docs/design/slice-4a-contracts` package and wire it into validation, gates and CI. Widen the frozen format-3 session definition in slice-1 (no format bump), and write D43.

### T001: The package

- `package.json` with base `../slice-1-contracts`.
- An additions-only `catalogue.json`.
- The local schemas for `wake.configure` and `wake.status`: HTTP request and response, and the CLI response.
- The MCP tool descriptors, with input and output schemas and the dotted-to-underscore name mapping.
- `surfaces.md`, with both Transport rows, the preference semantics (defaults; keep on omit; `wakes_for`) and the MCP rules (R3: enrollment-only acknowledge, the continuity limit).
- A `contract-tests.md` row per id. Copy slice-5's `extends_schemas` only if a local vector schema is actually supplied.

### T002: Vectors and coverage

- Executable vectors for preferences, status and its selectors, and notify.
- Every implementation-dependent id is `ci:false` (staged, per the round-2 fold). The ids are flipped by WP02 and WP03.
- Local check-7 coverage for each new response schema's operation/code pairs, including a CLI `internal_error` step.

### T003: Validation, gates and CI

- A strict 4a case in `TestRealPackages`: positive counts and zero errors.
- 4a validation in CI next to deferred slice-4. The 4a live vectorgate job is NOT enabled yet (WP02 does that).
- `frozenPackages`, sorted 4a ids in `frozen-vector-ids.txt`, and `copyPackages`.
- `TestMoves` still enforces the exact parked slice-4 set.

### T004: Format-3 widening and D43

- Widen `docs/design/slice-1-contracts/schemas/store/membership-sessions.schema.json` with the optional preferences.
- D43 records:
  - the package;
  - the widening, with the upgrade note "an older binary refuses once a preference is stored; restore from snapshot";
  - R1–R4 and the continuity limit;
  - the gate recalibrations: membership 3,550 and status 1,700, with the reason "lead recalibration 2026-12-01 (4): 6a and 4a estimates after plan", plus cli 4,450 and contract 1,200, shared with that reason. Set them in `gates_test.go`.
- Regenerate the pins: ADDED D43 only.

The Go-side frozen format-3 definition (`internal/storage/migrate/frozen.go`) belongs to WP02.

## Context

Read `kitty-specs/slice-4a-wake-01M8RFMY/{spec.md,plan.md}`. **The two "Post-plan review ... fold" sections at the end of plan.md are ruled and supersede everything above them**: D-1 (B), R1–R4, the continuity limit, the staged gates and the revised WPs. Also read the review reports: `/home/kgale/agent-bus-work/da71c6be/p1fix/s4a/postplan-r1.md` and `postplan-r2.md`. The rulings log is `/home/kgale/agent-bus-work/da71c6be/s2-rulings.md` (the "SLICE 4", "4a" and "4a POST-PLAN" sections).

The base is main fa4bdf7d (includes #73). The freeze row is **D43**, and its pins are regenerated with `-update-freeze-rows`.

Gates set in WP01's D43:
- membership 3,550;
- cli 4,450, shared with 6a;
- contract 1,200, shared;
- status 1,700.

If 6a has already merged the shared rows, keep them.

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go`.

## Branch strategy

The target is `feat/slice-4a-wake`. The implement command prints the workspace. Never rebase.

## Owned files

Only the frontmatter `owned_files`. The orchestrator must post any out-of-map file to the lead before it is edited, for example a vector's `ci` flag in another WP's file. STOP and report first.

## Gates (per WP)

- `go test -count=1 ./...` with loopback.
- vet on linux, darwin and windows; gofmt and hygiene.
- `contract-test validate` for slices 1, 4a and 5, plus slice 4 with `--deferred`.
- The managed vectorgates as staged: slices 1 and 5 always; 4a from WP02 on.
- `--secondary-bin`, built from FORMAT2_PIN.
- TestSizeGate.
- Revert evidence: each new test fails with its product change reverted.
