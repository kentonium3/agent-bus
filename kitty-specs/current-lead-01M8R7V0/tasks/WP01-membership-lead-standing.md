---
work_package_id: WP01
title: Membership LeadStanding (three outcomes), offer delegation, LiveLeadAt and LeadArrived on the predicate, membership gate 3,400
dependencies: []
requirement_refs:
- FR-001
- FR-003
- FR-005
- C-001
- C-003
- NFR-001
planning_base_branch: fix/current-lead
merge_target_branch: fix/current-lead
branch_strategy: Planning artifacts for this mission were generated on fix/current-lead. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/current-lead unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/membership/lead.go
- internal/membership/lead_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/membership/lead.go
- internal/membership/lead_test.go
- internal/membership/offer.go
- internal/membership/offer_test.go
- internal/membership/presence.go
- internal/membership/presence_test.go
- internal/membership/acknowledge.go
- internal/membership/acknowledge_test.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Membership LeadStanding

## ⚡ Do This First: Load Agent Profile

Use `/spk-charter-profile-load` to load profile `implementer-ivan` (role `implementer`, agent/tool `codex`).

## Objective

Membership owns the one current-lead evaluation. Every membership lead-only path uses it, and the membership gate becomes 3,400.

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

### Subtask T001: LeadStanding (`lead.go`)

`LeadStanding(tx, sessionID, project, at)` returns one of three outcomes:
- `notLead`: the session is not live, has expired, is in another project, or its stored role is not `lead`;
- `leadUnpublished`: otherwise eligible, but `lead` is not published (`Policies.Role`);
- `currentLead`.

`CurrentLead(tx, sessionID, project, at) (bool, error)` is the projection for other packages. Propagate lookup errors. Use a strict `deadline.After(at)`.

Unit tests cover each outcome.

### Subtask T002: `session.offer`

`offerCaller` delegates to `LeadStanding`:
- `notLead` gives a bare `forbidden` (data null);
- `leadUnpublished` gives `forbidden` with `{"capability":"lead"}`.

These are the frozen shapes, fresh and on replay. The operator path, a published lead with stale standing, and acceptance of an already-issued offer are all unchanged. The existing offer vectors must stay green.

### Subtask T003: `LiveLeadAt` and `LeadArrived`

`LiveLeadAt`:
- reads publication once per call;
- applies the decision in storage-key order;
- returns the first qualifying session;
- returns none if `lead` is unpublished.

This covers both queued and startup recovery. `acknowledge.go:215` (`LeadArrived` / arrival) uses the predicate.

Go tests:
- removed lead: no lead is selected;
- restored lead: selected again with no rejoin;
- two qualifying leads: the first wins;
- an expired lead is skipped.

### Subtask T004: Gate

`internal/buildgate/gates_test.go`: membership becomes 3,400 with the reason string above. Report the measured membership size; the estimate is 3,324–3,344.
