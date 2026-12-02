---
work_package_id: WP02
title: 'Server: session wake preferences (format-3 widening, pre-4a fixture), wake.configure, wake.status with selectors, api wiring, CLI commands; activate preference/status vectors and the 4a live job'
dependencies:
- WP01
requirement_refs:
- FR-004
- FR-006
- NFR-001
planning_base_branch: feat/slice-4a-wake
merge_target_branch: feat/slice-4a-wake
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4a-wake. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4a-wake unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4a-wake-01M8RFMY
base_commit: 005a98f8af2f4dd87d9a30767b6cc464fba30da2
created_at: '2026-12-01T10:52:09.102471+00:00'
subtasks:
- T005
- T006
- T007
- T008
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/membership/wake.go
- internal/membership/wake_test.go
- internal/status/wake.go
- internal/status/wake_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/membership/sessions.go
- internal/membership/shapes.go
- internal/membership/api.go
- internal/membership/wake.go
- internal/membership/wake_test.go
- internal/status/api.go
- internal/status/wake.go
- internal/status/wake_test.go
- internal/api/wire.go
- internal/core/types.go
- internal/storage/migrate/frozen.go
- internal/storage/migrate/families_test.go
- internal/storage/migrate/testdata/pre4a/**
- internal/cli/commands.go
- internal/cli/grammar.go
- internal/cli/commands_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Server: session wake preferences (format-3 widening, pre-4a fixture), wake.configure, wake.status with selectors, api wiring, CLI commands; activate preference/status vectors and the 4a live job

## ⚡ Do This First: Load Agent Profile

Use `/spk-charter-profile-load` to load profile `implementer-ivan` (role `implementer`, agent/tool `codex`).

## Objective

Implement the server side of the session wake preferences, and activate their vectors.

### T005: The preferences record

- `conduct`, `wake` and `wake_group_progress` as optional members of the session record, widened in the live shape and the Go frozen format-3 definition, with parity kept.
- Defaults are headlines, on, true. Omitted members keep their stored values. The merge is atomic.
- A digest-pinned pre-4a format-3 store fixture proves strict reopen and that a pending delivery and an open obligation are preserved.

### T006: `wake.configure`

- Owner membership, session-only (no operator path, D-7). `unchanged` on a genuine no-op (D-6), with the `source` semantics defined.
- The result includes `wakes_for`.

### T007: `wake.status`

- Owner status.
- Selectors:
  - none: self;
  - project-only: a privileged listing (operator, or `CurrentLead`);
  - an explicit target: checked as same-project in the same transaction.
- Reports the preferences, `wakes_for`, presence and readiness.
- Api wiring.

### T008: CLI and activation

- CLI commands `wake configure` and `wake status`, with a boolean option kind for `--wake-group-progress`.
- Flip the preference and status vector ids to `ci:true` (sanctioned out-of-map edit in WP01's vector files: post it first).
- Enable the managed 4a `all-ci --require-zero-gaps` job in CI (`.github/workflows/ci.yml`; sanctioned out-of-map, post it first).
- Tests cover a worker, a removed lead, a current lead, the operator and a cross-project target.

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
