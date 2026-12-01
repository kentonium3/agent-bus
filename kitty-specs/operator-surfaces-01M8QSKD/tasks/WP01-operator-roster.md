---
work_package_id: WP01
title: Operator roster read (waiting selections only), CLI --project, shared lockout class, contract and vectors
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- C-001
- C-002
- C-003
planning_base_branch: fix/operator-surfaces
merge_target_branch: fix/operator-surfaces
branch_strategy: Planning artifacts for this mission were generated on fix/operator-surfaces. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/operator-surfaces unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/roster/operator_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/roster/roster.go
- internal/roster/roster_test.go
- internal/roster/selection_test.go
- internal/roster/operator_test.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/client_test.go
- docs/design/slice-1-contracts/schemas/http/project.roster.request.schema.json
- docs/design/slice-1-contracts/schemas/http/project.roster.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/project.roster.response.schema.json
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/vectors/roster.json
- docs/design/slice-1-contracts/vectors/session-offer.json
- docs/design/slice-1-contracts/vectors/identity-lockout.json
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/gates/frozen_fields_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Operator roster read

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load profile `implementer-ivan` (role `implementer`, agent/tool `codex`).

## Objective

`project.roster` accepts the operator bearer with a required `project`. It returns waiting selections only, through an operator response variant, and becomes a shared-class lockout route. Add CLI `--project`, the contract text, and the vectors. D6 is unchanged.

## Context

Read `kitty-specs/operator-surfaces-01M8QSKD/{spec.md,plan.md}`. The plan's two "Post-plan review folds" sections are ruled and supersede the alignment items where they conflict. Also read both review reports: `/home/kgale/agent-bus-work/da71c6be/p1fix/p30/postplan-r1.md` and `postplan-r2.md`. The base is main daa5569 (includes #67). If #66 (S3) lands during the mission, the orchestrator merges main in. The freeze row is **D39**, and WP01 writes it for both WPs.

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go`.

## Branch strategy

The target is `fix/operator-surfaces`. The implement command prints the workspace. Never rebase.

## Owned files

Only the frontmatter `owned_files`. For anything else, STOP and report first.

### Subtask T001: Server

- Set `Bearers: op.Session | op.Operator` and keep `Grant: "roster"`.
- Branch on `op.Operator` before reading `c.Renewed`.
- Operator path: `project` is required (400 `/project` `missing`). Return `observed_at`, `revision`, `role` and `available` (each row has `agent`, `waiting_since` and `selection`), with `warnings: []` and envelope `exclusions: []`. Return no `eligible` or `excluded`, and never `no_eligible_candidate`.
- Session path: if the request passes `project` (even its own), return 400 `request_invalid` at `/project` with reason `not_allowed`. Otherwise behaviour is unchanged.
- Tests: an operator success with `Renewed == nil`; the empty case; the refusals.
- In `TestRosterRequiresCallerProjection` and `TestRosterSelectionPassThrough`, set `Kind: op.Session`.

### Subtask T002: Schemas and CLI

- In both roster response schemas (HTTP and CLI), put a direct `oneOf` under success `data`. Use two closed objects: the session object requires `eligible` and `excluded`; the operator object's rows require all three fields. Do not reuse `available_agent` for operator rows.
- The request schema gains an optional `project`.
- CLI `project roster` takes exactly one of `--conversation` or `--project`, and `--role` stays required.
- Update the pinned option lists.
- Add an operator case to `TestNonKeyedCommands`: it receives the narrow 200, exits 0, and emits the exact JSON, with the outgoing query and bearer asserted.

### Subtask T003: Contract text

surfaces.md:
- The route table entry reads "session (grant `roster`) or operator (requires `project`)".
- Record roster's move to the shared lockout class.
- Replace "caller's own roster" with "the target project's roster".
- Add the sentence: "A selection handle authorizes nothing by itself; `session.offer` still requires the published lead role or the operator."
- Add the operator form of `governance.inspect` with `base` (known base = a stored credential id of kind base, revoked included; absent or another kind gives `not_found`; malformed gives 400 `/base` `format`; a session passing `base` gets `not_allowed`). The text covers both WPs.

freeze.md: row **D39** covers both WPs, including the lockout step-26 change and the sizes measured at the end.

### Subtask T004: Vectors

- roster.json:
  - an operator read with a waiting agent and an observed peer, comparing the exact narrow body;
  - an operator read with nobody waiting (all empty);
  - negatives: a live, roster-granted session passing `project`; the operator without `project`.
- session-offer.json: a new no-lead vector. Create an available intent with no lead joined. The operator reads the roster with `project`; bind the selection returned. A non-lead session offering with that exact handle is refused, and the operator offer succeeds. `session-offer-operator` stays unchanged.
- identity-lockout.json:
  - Step 26 (zero-based) of `identity-lockout-class-agent` becomes a well-formed operator roster success under the agent-class lock. Pin it with a targeted assertion in frozen_fields_test.go.
  - New vector: 5 countable unknown-bearer failures on roster; `governance.status` then answers `busy` with Retry-After; an operator-only route from the same peer succeeds.
- Register the new ids in frozen-vector-ids.txt and the contract-tests.md rows. HTTP-only vectors, so they run in all-ci.

## Gates (each WP, on its lane)

- `go test -count=1 ./...`, run with loopback.
- `go vet ./...` with GOOS set to linux, darwin and windows.
- gofmt; `go run ./cmd/hygiene .`.
- `go run ./cmd/contract-test validate` on docs/design/slice-1-contracts and docs/design/slice-5-contracts.
- The managed vectorgate `--select all-ci --require-zero-gaps` on both slices, with `--secondary-bin` set to a binary built from the CI FORMAT2_PIN (as CI runs it).
- TestSizeGate; report the measured sizes.
- Revert evidence: each new test fails with the product change reverted.
