---
work_package_id: WP02
title: Messaging lead-only sites on CurrentLead, AST guard, vectors, surfaces, freeze row D42 and pins
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-004
- FR-006
- C-002
- NFR-002
planning_base_branch: fix/current-lead
merge_target_branch: fix/current-lead
branch_strategy: Planning artifacts for this mission were generated on fix/current-lead. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/current-lead unless the human explicitly redirects the landing branch.
subtasks:
- T005
- T006
- T007
- T008
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/buildgate/lead_guard_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/messaging/api.go
- internal/messaging/obligations.go
- internal/messaging/work.go
- internal/messaging/reconcile.go
- internal/messaging/plan.go
- internal/messaging/helpers_test.go
- internal/messaging/obligations_test.go
- internal/messaging/work_test.go
- internal/messaging/reconcile_test.go
- internal/messaging/plan_test.go
- internal/api/wire.go
- internal/buildgate/lead_guard_test.go
- docs/design/slice-1-contracts/vectors/work.json
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/contract-tests.md
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/gates/testdata/freeze-rows.txt
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Messaging lead-only sites, guard, contract

## ⚡ Do This First: Load Agent Profile

Use `/spk-charter-profile-load` to load profile `implementer-ivan` (role `implementer`, agent/tool `codex`).

## Objective

Every messaging lead-only branch uses membership's `CurrentLead`. An AST guard makes any bypass fail. This WP also lands the vectors, the surfaces text and freeze row D42 with its pins.

## Context

Read `kitty-specs/current-lead-01M8R7V0/{spec.md,plan.md}`. The plan's "Post-plan review fold" section is ruled and supersedes the alignment items where they conflict. Also read the review report, `/home/kgale/agent-bus-work/da71c6be/p1fix/p50/postplan-r1.md`, which holds the per-site proof table.

The base is main 30c44bba. The freeze row is **D42**; WP02 writes it, and its pins are regenerated with `-update-freeze-rows`.

The membership gate is **3,400** (lead, 2026-12-01). WP01 lands it with the reason "lead recalibration 2026-12-01 (3): #50 estimate 3,324-3,344 after the post-plan review".

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go`.

## Branch strategy

The target is `fix/current-lead`. The implement command prints the workspace. Never rebase.

## Owned files

Only the files in frontmatter `owned_files`. For anything else, STOP and report first.

## Gates

- `go test -count=1 ./...` with loopback.
- vet on linux, darwin and windows.
- gofmt and hygiene.
- validate on slices 1 and 5.
- Both managed vectorgates with `--secondary-bin`, built from the FORMAT2_PIN.
- TestSizeGate.
- Revert evidence: each new test fails with its product change reverted.

### Subtask T005: Messaging sites

`Members` gains `CurrentLead(tx, sessionID, project, at)`, wired in `internal/api/wire.go`, with the fakes updated. Per-site treatment, from the plan fold:

- **work.assign:** predicate. A granted non-lead still gets capability `lead`.
- **work.cancel:** non-requester branch only, against the request's project. Keep `not_found`.
- **reconcile:** non-recipient branch, against the message's project. Keep the bare `forbidden`; the recipient path is unchanged.
- **plan assign_work:** predicate first, giving `forbidden/lead`. A published lead denied `assign` still gets `forbidden/assign` (frozen messaging.json:10251).
- **work.read view=requested:** evaluate once per read, outside the scan. Own rows and the assigned view are unchanged.

### Subtask T006: Go tests for the gated handlers

For each gated handler, use a granted caller with stored role `lead` and toggle the fake membership answer. Assert the branch-specific result. For cancel, use someone else's request; for reconcile, someone else's delivery.

### Subtask T007: AST guard (`internal/buildgate/lead_guard_test.go`)

Parse production `.go` files (no `_test.go`). Fail on any of these:
- a comparison of an expression to the string literal `"lead"`, in either order, where it is a role check;
- `case "lead"` in a switch;
- a call that passes `"lead"` as a role argument, such as `LiveInRole(…, "lead")` or `Role(…, "lead")`.

The only exemption is the function(s) implementing membership's `LeadStanding`, by function name, not by file. Refusal payloads (`"capability": "lead"` map literals) are allowed.

Add one control proving the guard fires: an in-test source string run through the same checker.

### Subtask T008: Contract

Vectors in `work.json`, additive and HTTP-only:
- **Requested work:** one of the session's own requests and one from a departed requester. Assert the exact ids before the removal, after it, and after the restore, with the same session throughout.
- **Held alert:**
  1. Begin work before the removal.
  2. The worker leaves, raising the stall episode.
  3. The old lead's `kind=alert` inbox does not have it.
  4. Restore `lead` with two slots. Still absent before a mint.
  5. A new lead mints. Exactly one matching rule, delivery and episode reaches the newcomer.

Register each new id in `contract-tests.md` rows and sorted `frozen-vector-ids.txt`.

In `surfaces.md`:
- define "current lead" once, and point the lead-only paths at it;
- document held-alert delivery: on a lead mint, a continuity rejoin, or startup after catch-up and the lease floor. Republication alone delivers nothing.

In `freeze.md`, row **D42** records:
- the predicate;
- the sites;
- the guard;
- the documented recovery;
- the vectors;
- the membership recalibration to 3,400 (with the reason);
- the measured sizes.

Write its FINAL text, then run `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows`. Expect `ADDED … D42` only; anything else, STOP. Then run the plain gate.
