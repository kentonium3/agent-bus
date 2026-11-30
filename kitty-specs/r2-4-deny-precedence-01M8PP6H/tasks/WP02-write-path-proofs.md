---
work_package_id: WP02
title: 'Write-path proofs: both-order vectors and the after-restore HTTP test'
dependencies:
- WP01
requirement_refs:
- FR-003
- FR-004
- FR-005
- NFR-002
- NFR-003
- SC-001
- SC-002
- SC-003
planning_base_branch: fix/r2-4-deny-precedence
merge_target_branch: fix/r2-4-deny-precedence
branch_strategy: Planning artifacts for this mission were generated on fix/r2-4-deny-precedence. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/r2-4-deny-precedence unless the human explicitly redirects the landing branch.
subtasks:
- T005
- T006
- T007
- T008
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-1-contracts/vectors/governance-republish.json
- docs/design/slice-1-contracts/contract-tests.md
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/api/reset_slice2_integration_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: Write-path proofs: both-order vectors and the after-restore HTTP test

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Prove deny precedence (WP01) through a real write. Add two slice-1 contract vectors: a send from the denied base is `forbidden` under both exception orders, and a send from another base is `ok`. Add one HTTP-level Go test showing that, after a restore, a base-scoped deny still beats a project allow of the same grant, and that at the deny's expiry the session goes stale and then may send.

## Context

- Read `kitty-specs/r2-4-deny-precedence-01M8PP6H/spec.md` (Stories 1-3), `plan.md` (IC-03, IC-04) and `research.md` (R-2, R-5) first.
- WP01 changed `internal/governance/exceptions.go` (allows, then denies), the `surfaces.md` sentence and freeze row D31. This WP adds only proofs; production code is untouched.
- Why the restore case is a Go test, not a vector (research R-2): restore revokes every base credential. Exceptions name `base:<id>`, and only a reused base ID can match after restore. The public surface can't re-enable a revoked base. The existing `reenableSlice2TestBase` helper seeds the identity store to do it.
- Model the vectors on `gov-exception-expiry` in `docs/design/slice-1-contracts/vectors/governance-republish.json`. Read it in full: its register, join, acknowledge, harness, plan, publish, inspect, acknowledge and send steps, its `bind`/`vars`/`subst`/`templates`, and its use of `worker` and `worker3` on two distinct bases in the same role.
- Expected baseline on the PRE-WP01 code (research R-5): only `gov-exception-deny-first` fails, at its send step. `gov-exception-allow-first` already passes and pins the second order. Don't assert the corrected grant list in an inspect step before the send. Bind the digest only, so the deny-first regression shows at the write itself.

### Subtask T005: Two vectors

- **Files**: `docs/design/slice-1-contracts/vectors/governance-republish.json`. Append two vectors after `gov-exception-expiry`.
- **`gov-exception-deny-first`**: publish (plan, then publish, with fresh idempotency keys) a version-2 export in which the worker role's grants EXCLUDE `send`, and the exceptions are, in this order:
  1. a base-scoped deny of `send` for `worker3`'s actual base, bound from the register step and substituted into both the plan and the publish body;
  2. a project-scoped allow of `send`, with `valid_until` well in the future.

  Then:
  - both `worker` (on its own base) and `worker3` inspect and acknowledge their own effective digests (bind, don't assert grants);
  - `worker3` POSTs `/v1/message/send` to a live non-self recipient → 403 `forbidden`, naming the capability `send` exactly as `gov-exception-expiry` step 28 does;
  - `worker` POSTs a send → 201 `ok` (the positive control).

  Use fresh send idempotency keys.
- **`gov-exception-allow-first`**: identical, except the two exceptions are in the reverse order. Same expectations.
- Cite `FR-013` and `R2-4` in `cites`, if the cite vocabulary accepts `R2-4`. Otherwise use what `gov-exception-expiry` uses and mention R2-4 in the title.
- **Validation**: the slice-1 vectorgate passes (T008). Prove the baseline: temporarily revert `internal/governance/exceptions.go` to the merge-base version, run the slice-1 gate with `--select` limited to the two new IDs if the tool supports it, and confirm deny-first FAILS at the worker3 send while allow-first passes. Restore the file and report both results. Don't commit the revert.

### Subtask T006: Contract-test rows and frozen IDs

- **Files**: `docs/design/slice-1-contracts/contract-tests.md`: two rows directly after `gov-exception-expiry` (line ~429), in the same column format, describing each vector, with codes `ok` and `forbidden` and cites `FR-013, R2-4`. `internal/contracttest/gates/testdata/frozen-vector-ids.txt`: add both IDs in sorted position.
- **Validation**: `go test ./internal/contracttest/... -count=1`.

### Subtask T007: After-restore HTTP test

- **Files**: `internal/api/reset_slice2_integration_test.go`. APPEND one new test function, `TestRestoreSlice2DenyBeatsProjectAllow`. Don't edit existing functions; reuse their helpers (`newSlice2RestoreHTTP`, `registerSlice2Base`, `resetSlice2HTTP`, `reenableSlice2TestBase`, `slice2JoinWorkspace`, `restoreFields`).
- **Shape**, run as two subtests, one per order (`deny-first`, `allow-first`):
  1. Fresh fixture, then register the base, configure the project, and publish a version-2 policy. The worker role's grants exclude `send`. Exceptions: base deny `send` for the fixture base with `valid_until = now+5s`, and project allow `send` with `valid_until = now+30s`, in the subtest's order. The deadlines sit inside the 60 s session lease (research R-5); adjust if the fixture's lease differs, but keep deny < allow < lease.
  2. Restore (`resetSlice2HTTP`), then `reenableSlice2TestBase(restored, baseID)`.
  3. After the reset, mint a live non-self recipient, then join and acknowledge a session for the fixture base.
  4. POST `/v1/message/send` from that session → `forbidden`, with the capability `send` where the response carries it.
  5. Advance the fixture clock to exactly the deny's `valid_until`. POST send → `acknowledgement_required`, because the effective digest changed at expiry.
  6. Inspect, then acknowledge the new digest, then POST send with a fresh key → HTTP 201 `ok`.
  7. No publication between steps 2 and 6.
- **Validation**: `go test ./internal/api/ -run 'TestRestoreSlice2' -count=1 -race`. Prove the baseline: on the pre-WP01 `exceptions.go`, the deny-first subtest must fail at step 4. Report it, then restore the file.

### Subtask T008: Gates and numbers

- Run, with GOTOOLCHAIN=go1.27.4:
  - `go vet ./...`;
  - `go test ./... -count=1`;
  - `GOOS=windows go build ./...` and `GOOS=darwin go build ./...`;
  - build the binary and run the vectorgate on BOTH packages with `--select all-ci --require-zero-gaps` (`docs/design/slice-1-contracts` and `docs/design/slice-5-contracts`).
- Report the pass/gap/failure counts. The slice-1 pass count should rise by 2 from 212, and slice 5 should stay at 67/0/0. Also report production line counts per component, from the size gate test's output.
- Run hygiene on the diff: `go run ./cmd/hygiene --patterns=<the patterns file the orchestrator gives you, if any>`. Otherwise confirm by reading that only `example-*` values were added.

## Definition of Done

- T005 to T008 done, each recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- Both vectors pass on the WP01 code. On the pre-WP01 code, deny-first fails at the worker3 send and allow-first passes (reported).
- The restore test passes in both orders, and its deny-first subtest fails on the pre-WP01 code (reported).
- All gates in T008 are green, with counts reported. Only owned files changed.

## Risks

- Vector harness steps (the clock, actors, binds) are subtle; copy the patterns from `gov-exception-expiry`, don't invent new ones.
- The clock in the restore test: an off-by-one at `valid_until` (expiry is `!now.Before(until)`, so "at" the deadline counts as expired).

## Reviewer Guidance

- Each vector must fail on the old evaluator only where intended: deny-first at the write. Check the reported baseline runs.
- The positive control must use the same fixture, role and policy, from a different base.
- The restore test must use the reused base ID (`reenableSlice2TestBase`), not a fresh base.

## Refusals

If a permission check or a safety check refuses any action, stop. Don't retry it, reword it or work around it. Report it in your final answer.

## Implementation command

```bash
spec-kitty agent action implement WP02 --agent codex --mission r2-4-deny-precedence-01M8PP6H
```
