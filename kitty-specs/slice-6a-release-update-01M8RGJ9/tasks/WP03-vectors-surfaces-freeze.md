---
work_package_id: WP03
title: Surfaces, vectors, index and freeze (shared-contract-file owner)
dependencies:
- WP02
requirement_refs:
- FR-001
- FR-008
- FR-016
- NFR-003
- C-004
- C-007
planning_base_branch: feat/slice-6a-release-update
merge_target_branch: feat/slice-6a-release-update
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6a-release-update. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6a-release-update unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6a-release-update-01M8RGJ9
base_commit: 02e1cb943e72c171332834ff9ba679a608cbda8c
created_at: '2026-12-01T11:01:48.245389+00:00'
subtasks:
- T010
- T011
- T012
- T013
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent:
- docs/design/slice-6-contracts/surfaces.md
- docs/design/slice-6-contracts/contract-tests.md
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-6-contracts/surfaces.md
- docs/design/slice-6-contracts/contract-tests.md
- docs/design/slice-6-contracts/vectors/**
- docs/design/slice-5-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/gates/testdata/frozen-fields/**
- internal/contracttest/gates/frozen_ids_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP03: Surfaces, vectors, index and freeze (shared-contract-file owner)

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

Own every shared contract file for this mission: write the slice-6 surfaces, all ~40 slice-6 vectors with their expected outcomes, the vector index, the slice-5 surfaces line for CR-3, and the slice-1 freeze rows with their pin. Validate all three packages and the delegation gate, then freeze the ids last.

## Context

WP03 is the **only** owner of freeze.md and its pin, the frozen-id list, surfaces.md (slices 5 and 6) and the contract-tests.md index in this mission. Later WPs that find a vector problem report it; the lead routes a follow-up.

Vector ids (exact; later WPs run them with `--only`):
- WP08: `in-plan-ok,in-plan-no-pin,in-plan-pin-mismatch,in-plan-pin-malformed,in-plan-manifest-invalid,in-plan-unsupported-platform,in-plan-source-not-allowed,in-plan-source-unreachable,in-install-root-unsafe`
- WP09: `in-apply-first,in-apply-no-yes,in-apply-stale,in-apply-stale-store,in-apply-stale-root,in-apply-unchanged,in-apply-downgrade,in-apply-migrate,in-apply-store-busy,in-stage-artefact-mismatch,in-stage-io`
- WP10: `in-check-failed-flip,in-check-failed-restore,in-first-install-compensated`
- WP11: `in-rollback-flip,in-rollback-restore,in-rollback-store-written,in-rollback-snapshot-altered,in-rollback-wrong-store,in-rollback-previous-altered,in-rollback-none,in-rollback-no-yes,in-rollback-interrupted,in-apply-interrupted,in-status-ok,in-verify-ok,in-verify-altered`

Every one of the 13 delegated codes must have at least one literal CI vector here (the WP01 gate checks it). The four failed-update results each have one. `in-plan-source-insecure-redirect` is a Go test in WP07, not a vector (the harness has no TLS origin).

**Depends on:** WP02.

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
- This WP changes no gated product component. Still run the size gate and report that the totals are unchanged.

### Subtask T010: Slice-6 surfaces

**Steps**:

Write `docs/design/slice-6-contracts/surfaces.md` from plan.md (R1 and R2 revisions governing): the five commands and options (`--install-root`, `--source`, `--sha256`, `--root`, `--approve`, `--yes`, `--json`); the release layout and the retained installer; the manifest grammars and trust rules (pin before network; `release_untrusted` digest only; disallowed source `usage_invalid`; insecure redirect `source_unreachable`); the canonical digest object and numbered choices; the step table with intents and observed-state completion checks; resume and `data.resume`; the post-switch check (migrate postcondition, `controller migrate --journal` strict open, `--plan` unchanged); rollback (a), (b) with the migration-row evidence and the lock held through the flip; first-install compensation; scoped carry quarantine; the restart seam; the kentonium3/agent-bus#38 reader rule (count only); the harness actions. **Include verbatim** the lead's line: "From cutover onward, any change to a strict stored record bumps the store format (ARCH-12). Until then, optional members widen the current format by ruling (as in S2, S3 and 4a)." 

**Files**: `surfaces.md`.

### Subtask T011: Plan and apply vectors

**Steps**:

Write vectors for `in-plan-ok,in-plan-no-pin,in-plan-pin-mismatch,in-plan-pin-malformed,in-plan-manifest-invalid,in-plan-unsupported-platform,in-plan-source-not-allowed,in-plan-source-unreachable,in-install-root-unsafe,in-apply-first,in-apply-no-yes,in-apply-stale,in-apply-stale-store,in-apply-stale-root,in-apply-unchanged,in-apply-downgrade,in-apply-migrate,in-apply-store-busy,in-stage-artefact-mismatch,in-stage-io` in suites `install-plan.json`, `install-apply.json` and `install-failures.json` (staging ones). Each uses temporary install and bus roots, `release_fixture` to build sources (`binary: primary|secondary`, manifest overrides), and asserts the full envelope (code, status, exit, next_step, the data members the schema requires). `in-plan-source-unreachable` sets `HTTPS_PROXY` to the harness's non-forwarding loopback proxy, clears `NO_PROXY`, and asserts the proxy received the request. `in-install-root-unsafe` is POSIX-only with supported reason `os:windows`. `in-apply-stale-store` changes the bus store's format between plan and apply; `in-apply-stale-root` moves an approval to a second bus root under the same install root.

**Files**: vector JSON.

### Subtask T012: Check-failure and rollback vectors

**Steps**:

Write `in-check-failed-flip,in-check-failed-restore,in-first-install-compensated,in-rollback-flip,in-rollback-restore,in-rollback-store-written,in-rollback-snapshot-altered,in-rollback-wrong-store,in-rollback-previous-altered,in-rollback-none,in-rollback-no-yes,in-rollback-interrupted,in-apply-interrupted,in-status-ok,in-verify-ok,in-verify-altered`. Use the secondary (pinned format-2) binary as the previous release where a store format change is needed; use the harness's wrapper release for a post-migration check failure and the one-shot stall release (`run_until_marker`) for `in-apply-interrupted` (killed after `switched`) and `in-rollback-interrupted` (killed in the previous release's probe, after put-back, flip and record). `in-rollback-store-written` asserts that the store digest, pointer, carry file and releases are unchanged.

**Files**: vector JSON.

### Subtask T013: Index, slice-5 surfaces line, freeze rows and pins

**Steps**:

1. `contract-tests.md`: every slice-6 vector id with its suite, code and owner WP.
2. `docs/design/slice-5-contracts/surfaces.md`: add `carry_unknown_counters` to the event list and the reader rule (an older reader drops unknown counter names and logs their count).
3. `freeze.md`, allocating the next free D-numbers at integration: the D6 erratum; CR-1 (b) and the delegation metadata; CR-2; CR-3; CR-5 (the exact `post_switch_check_failed` message); the `release_untrusted` erratum; and a slice-6a section listing the new package. Then run `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows` and commit the pin. Update frozen-field allowances in `testdata/frozen-fields/**` only where a gate requires them, each with its row.
4. Run the full slice-6 validation and the WP01 delegation gate (`go test ./internal/contracttest/gates -run Delegation`) first; only then add the slice-6 package to `frozenPackages` in `frozen_ids_test.go` and a `# slice 6` section to `frozen-vector-ids.txt`, sorted (post-plan R3-5).

**Files**: index, slice-5 surfaces, freeze.md, testdata.

## Definition of Done

- `contract-test validate` passes for slices 1, 5 and 6 independently, and `--deferred` for slice 4.
- `go test ./internal/contracttest/... ./internal/schemacheck` passes, including the delegation gate (each of the 13 codes has a literal CI vector in slice 6) and the freeze-row pin.
- Every id listed in this prompt exists; ids freeze last.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- The handoff lists the measured size per component (or states that no gated component changed).

## Acceptance commands

```bash
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-5-contracts
go run ./cmd/contract-test validate docs/design/slice-6-contracts
go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts
go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows   # then commit the pin
go test ./internal/contracttest/... ./internal/schemacheck -count=1
```

## Risks

- Vector ids are frozen once listed; get them right before freezing.
- Over-specified expectations (timestamps, absolute paths) make vectors flaky across OSes; bind and compare instead.

## Reviewer Guidance

Check every code has a literal CI vector; each failed-update result has its own; the R2 orderings (migrate to the declared format, then the check failure) are what the vectors assert; the ARCH-12 line is verbatim.

## Review notes

Notes from the post-plan round-4 review and later reviews that are not high-severity data-loss or security findings are appended here.

- (post-plan R4, 2026-12-01) Where the surfaces and vectors cite only the R1 and R2 evidence, add R3's `chain`/`ambiguous` evidence field and the single-chain rollback rule (lead ruling 10:29Z).
- (WP02 review, 2026-12-01) The freeze row for the contract-standard errata must record that the frozen text at :314 and :450 now names four re-run reasons, one more than CR-2's three: store_busy, under 'interrupted'.
- (WP02 review, 2026-12-01) Record in the spec and the freeze row the two precedent-based decisions under the lead's standing delegation (10:33Z): (a) install.status and install.verify report an open operation with a resume command as update_incomplete, because ok requires next_step null; (b) install.rollback treats store_busy as resumable, and ambiguous chain evidence as store_written with forward fix (R3-1).
- (WP02 review, 2026-12-01) The surfaces text must say that `install status` exits 3 (update_incomplete) while an operation is open.
- (WP02 review, note) The slice-6 vector schema builds on slice 1 only, so slice-5 harness actions aren't available in slice-6 vectors. Fine, unless a vector needs one.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6a-release-update-01M8RGJ9`. They consolidate into `feat/slice-6a-release-update`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP03 --agent <name> --mission slice-6a-release-update-01M8RGJ9
```
