---
work_package_id: WP02
title: Operator governance inspect for one base (identity BaseExists, CLI --base), contract and vectors
dependencies:
- WP01
requirement_refs:
- FR-006
- NFR-001
- NFR-002
planning_base_branch: fix/operator-surfaces
merge_target_branch: fix/operator-surfaces
branch_strategy: Planning artifacts for this mission were generated on fix/operator-surfaces. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/operator-surfaces unless the human explicitly redirects the landing branch.
subtasks:
- T005
- T006
- T007
- T008
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/governance/inspect.go
- internal/governance/inspect_test.go
- internal/governance/api.go
- internal/governance/shapes.go
- internal/identity/credentials.go
- internal/identity/credentials_test.go
- internal/api/wire.go
- internal/cli/slice2.go
- internal/cli/slice2_test.go
- internal/buildgate/gates_test.go
- docs/design/slice-1-contracts/schemas/http/governance.inspect.request.schema.json
- docs/design/slice-1-contracts/vectors/governance-republish.json
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Operator governance inspect for one base

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load profile `implementer-ivan` (role `implementer`, agent/tool `codex`).

## Objective

The operator form of `governance.inspect` accepts an optional `base`. With it, inspect returns that base's effective scoped policy (exceptions included) and the matching digest. Add CLI `--base`.

## Context

Read `kitty-specs/operator-surfaces-01M8QSKD/{spec.md,plan.md}`. The plan's two "Post-plan review folds" sections are ruled and supersede the alignment items where they conflict. Also read both review reports: `/home/kgale/agent-bus-work/da71c6be/p1fix/p30/postplan-r1.md` and `postplan-r2.md`. The base is main daa5569 (includes #67). If #66 (S3) lands during the mission, the orchestrator merges main in. The freeze row is **D39**, and WP01 writes it for both WPs.

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go`.

## Branch strategy

The target is `fix/operator-surfaces`. The implement command prints the workspace. Never rebase.

## Owned files

Only the frontmatter `owned_files`. For anything else, STOP and report first.

**Sanctioned out-of-map edits (lead-approved in the plan; the orchestrator posts them before the edit):** add this WP's new vector ids to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` and its rows to `docs/design/slice-1-contracts/contract-tests.md`. Nothing else outside the map.

### Subtask T005: Identity

Add `BaseExists(tx, id) (bool, error)`, a keyed read of a stored credential of kind `base` (revoked included). Do not scan, and do not read secrets. Tests cover base, revoked base, another kind, and absent.

### Subtask T006: Governance and wiring

- Expose a narrow interface on governance Deps for the base lookup, and inject it in `internal/api/wire.go`.
- Operator form: an optional `base` that is malformed gives 400 `/base` `format`; an unknown base gives 404 `not_found`. Otherwise call `EffectivePolicy(tx, project, role, base, now)`.
- Session form: passing `base` gives 400 `/base` `not_allowed`.
- With `scope=program:<id>`, keep the program digest and directives alongside the base-effective grants.
- The base-less operator answer stays unchanged; the existing Go test pins its exact payload.
- Add `base` to the request schema.

### Subtask T007: CLI

Add `--base` to `governance inspect` and update the pinned option lists. A test asserts the outgoing query and the operator bearer.

### Subtask T008: Vectors and gates

In governance-republish.json (HTTP-only), add:
- operator inspect with `base` for a base with a live exception. For the same project and role, bind the selected session's project-scope digest and grants, and assert exact equality. Controls: the base-less answer and an unaffected peer.
- an unknown base (with a known project and role) giving `not_found`;
- a session passing `base`, refused.

Then update `internal/buildgate/gates_test.go` only if a measured size crosses a gate. If one does, STOP and report first.

## Gates (each WP, on its lane)

- `go test -count=1 ./...`, run with loopback.
- `go vet ./...` with GOOS set to linux, darwin and windows.
- gofmt; `go run ./cmd/hygiene .`.
- `go run ./cmd/contract-test validate` on docs/design/slice-1-contracts and docs/design/slice-5-contracts.
- The managed vectorgate `--select all-ci --require-zero-gaps` on both slices, with `--secondary-bin` set to a binary built from the CI FORMAT2_PIN (as CI runs it).
- TestSizeGate; report the measured sizes.
- Revert evidence: each new test fails with the product change reverted.
