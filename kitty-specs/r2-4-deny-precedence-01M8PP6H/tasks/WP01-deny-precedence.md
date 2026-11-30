---
work_package_id: WP01
title: Deny precedence in effective grants, unit tests and contract text
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-005
- FR-006
- NFR-001
- C-001
- C-002
- C-003
planning_base_branch: fix/r2-4-deny-precedence
merge_target_branch: fix/r2-4-deny-precedence
branch_strategy: Planning artifacts for this mission were generated on fix/r2-4-deny-precedence. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/r2-4-deny-precedence unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/governance/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/governance/exceptions.go
- internal/governance/exceptions_test.go
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
role: implementer
tags: []
tracker_refs: []
---

# WP01: Deny precedence in effective grants, unit tests and contract text

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Make a live deny that applies to a session always remove its grant, even when a live allow of the same grant applies too, whatever the order of the two exceptions in the published export. Keep today's exact effective grants (order included) and digest for every policy with no same-grant allow/deny pair. State the rule in the slice-1 contract.

## Context

- Defect R2-4 (found by the slice-2 post-merge round 2): `effective()` in `internal/governance/exceptions.go` applies exceptions in list order. An allow appends the grant, and a deny deletes it. So `[deny send, allow send]` leaves `send` present.
- Read `kitty-specs/r2-4-deny-precedence-01M8PP6H/spec.md`, `plan.md` (IC-01, IC-02) and `research.md` (R-1, R-3, R-4, R-5) first.
- Lead ruling (C-003): precedence at evaluation. Do NOT reject conflicting exceptions at plan or publish.
- D20/D25 unchanged. After restore, a base-scoped allow is inert until republication (`appliesToBase` stays as it is), and a base-scoped deny stays in force until expiry.
- WP02 (which depends on this WP) adds the write-path proofs: the vectors, contract-tests rows, frozen vector IDs and the HTTP restore test. Do not touch those files here.
- Size: governance production code may grow by at most 15 lines (NFR-001). Report the before and after production line counts of `internal/governance` (non-test `.go` files).

### Subtask T001: Two-phase evaluation in effective()

- **Purpose**: deny precedence that doesn't depend on order.
- **Steps**:
  1. In `effective()`, keep the filtering exactly as is: scope match, `appliesToBase` (D20), `valid_until` parse and expiry. Every applicable live exception still goes into `live`, in export order. `live` is part of the digest input and must not change.
  2. Keep today's allow branch in the loop: append the grant if it is absent.
  3. Change the deny branch: record the grant name in a small set or slice. Don't delete it in the loop.
  4. After the loop, remove every denied grant from `role.Grants` with one stable `slices.DeleteFunc`.
- **Files**: `internal/governance/exceptions.go`, about +3 to +6 net lines.
- **Validation**: T002's tests. `go vet ./internal/governance/`.

### Subtask T002: Unit tests (write the regression case FIRST, on the unchanged code)

- **Purpose**: prove precedence in both orders, and prove nothing changes for conflict-free policies.
- **Steps**:
  1. **Regression case first, before T001:** a role with grants `[respond, work]` and live exceptions in this order: `deny roster`, `allow observe`, `deny respond`, `allow send`, `allow observe` (use project scope, or mixed scopes that all apply). Run it on the UNCHANGED code, record the effective grants (expect `[work, observe, send]`) and the exact digest, and hard-code both in the test. After T001, the test must still pass unchanged. That proves conflict-free compatibility, including the absent-grant deny and the repeated allow staying in `live`.
  2. Table-driven precedence tests through `EffectivePolicy` or `effective`, with a role whose grants exclude `send`:
     - base-scoped deny `send` (this base), then project allow `send` → `send` absent;
     - the same pair in reverse order → `send` absent;
     - project deny, then role allow (and reverse) → absent;
     - same-scope deny and allow (and reverse) → absent;
     - a role that already holds `send`, plus allow then deny (and reverse) → absent;
     - the deny expired (`valid_until` ≤ now), with the allow live → `send` present;
     - a deny for a different base, with a project allow → `send` present (positive control).
  3. For each order pair, assert equal grant membership (sorted) between the two orders (FR-002).
  4. Keep `TestEffectiveExceptionsAfterRestore` and `TestEffectiveExceptionsExpireWithoutPublication` green and unchanged.
  5. Optionally, add an after-restore unit case: base deny `send` plus project allow `send`, with `restoreGeneration ≥ policyGeneration` → `send` absent in both orders. Absent on today's code, it would show the deny-first case leaking.
- **Files**: `internal/governance/exceptions_test.go`.
- **Validation**: `go test ./internal/governance/ -count=1`. On the unchanged code, the deny-first cases must FAIL. Confirm that before T001 and say so in your report.

### Subtask T003: Contract sentence in surfaces.md

- **Steps**: in `docs/design/slice-1-contracts/surfaces.md`, section "Governance and project operations", paragraph **Digests**, after the sentence "Authorization and roster eligibility use effective grants after applying active allow and deny exceptions.", insert: "A live deny that applies removes its grant even when a live allow of the same grant also applies, whatever their order in the export." Change nothing else in that file. Worker A edits other sections of it in parallel.
- **Validation**: `go test ./internal/contracttest/... -count=1` passes.

### Subtask T004: Freeze row

- **Steps**: in `docs/design/slice-1-contracts/freeze.md`, append one row at the END of the rows table that holds D20 to D30. Use the next free D-number (read the table; D30 is the last on main at 2ee22c97, so use D31). Content: "R2-4: a live deny that applies removes its grant even when a live allow of the same grant applies, whatever the export order. Allows are applied, then denies. Conflict-free policies keep their effective grants and digest." Affected column: `internal/governance/exceptions.go`, `surfaces.md` (Governance and project operations), and `vectors/governance-republish.json` (`gov-exception-deny-first`, `gov-exception-allow-first`). Follow the column layout of the neighbouring rows exactly. Worker A may add a row too, and whoever merges second renumbers, so don't reserve numbers elsewhere.
- **Validation**: `go test ./internal/contracttest/... -count=1`.

## Definition of Done

- T001 to T004 done, each recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- `go vet ./...` and `go test ./... -count=1` pass (GOTOOLCHAIN=go1.27.4).
- The deny-first unit cases failed before T001 and pass after it, and the regression case passed before and after with the same hard-coded digest.
- Governance production growth is at most 15 lines, with numbers reported.
- Only owned files changed. Hygiene clean: no secrets, tokens, token paths, tailnet names or IPs.

## Risks

- Changing the digest of an existing conflict-free policy. The T002 regression case guards against it.
- Touching `appliesToBase` would regress D20. Leave it alone.

## Reviewer Guidance

- Check that `live` is built exactly as before, and that only the deny application moved after the loop.
- Mutation check: move the delete back into the loop, and the deny-first tests must fail. Drop the DeleteFunc, and every deny test must fail.
- Confirm the regression digest was captured on the unchanged code.

## Refusals

If a permission check or a safety check refuses any action, stop. Don't retry it, reword it or work around it. Report it in your final answer.

## Implementation command

```bash
spec-kitty agent action implement WP01 --agent codex --mission r2-4-deny-precedence-01M8PP6H
```

## Activity Log

- 2026-11-30T17:05Z: Codex sol run 1 stopped because the Go build cache was read-only in its sandbox (a missing setting, not a refusal). It added the unit tests only.
- 2026-11-30T17:06Z: run 2 was refused by Codex's safety check before it executed. The refused command was the pre-fix baseline as a file swap: copy the original `exceptions.go` from git into place, test, then restore it via a shell trap using `rm -f`. Nothing executed. Reported to the lead.
- 2026-11-30T17:07Z: lead ruling, option (a). The baseline is plain test-first: run the new tests on the unchanged `exceptions.go` before applying the fix. No swap, no trap, no rm. The refused command is not retried or rephrased in any form. One resend; any further refusal is reported verbatim.
