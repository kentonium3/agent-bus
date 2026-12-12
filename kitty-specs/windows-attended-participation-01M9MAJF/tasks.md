# Work Packages: Windows attended participation and enroll advance

**Inputs**: Design documents from `/kitty-specs/windows-attended-participation-01M9MAJF/`
**Prerequisites**: plan.md (required, including post-plan review rounds 1 and 2), spec.md, research.md, data-model.md, contracts/launch-print.md, contracts/enroll-advance.md, quickstart.md

**Tests**: The plan fixes the test budget (NFR-006): 4 new owning tests (N1–N4) and 1 extension (E1), each owned by exactly one work package, plus 5 contract vectors. No other new test.

**Organization**: Seven work packages, one per implementation concern (IC-01..IC-06 and IC-08; IC-07 was dropped when D-01 was ruled D1). Codex implements (workspace-write); a different Claude model reviews, one effort level lower.

**Prompt Files**: Each work package references a matching prompt file in `/tasks/`. The prompts are self-contained for Codex.

**Merge target**: `feat/windows-attended-participation`, before 2026-12-18.

## Subtask Format: `[Txxx] [P?] Description`

- **[P]** indicates the subtask can proceed in parallel (different files/components).
- Subtasks are **reference rows**, not checkboxes: record completion with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Decomposition decisions (tasks phase, 2026-12-12)

- **Grammar rows in WP01.** Both new commands' rows in `internal/cli/commands.go` (and their help lines) are published with the contracts in WP01, so WP03 and WP05 add only handlers and `commands.go` has one owner. Without a handler the CLI returns the existing not-built result.
- **Size-gate file.** `internal/buildgate/gates_test.go` is owned by WP01. Every other WP may edit only its own component's budget line, by the measured delta with the reason, in the same commit (Kent, 2026-12-01). This is the one sanctioned cross-WP edit.
- **Vectors before code.** WP01 publishes all five vectors. They stay red in `TestConformanceFrozenPackage` until their owning WP lands: `cl-enroll-*` in WP03, `cl-launch-new`/`cl-launch-resume` in WP05, `cl-launch-unsafe` in WP06.
- **Two lanes of work.** Enrollment (WP01 → WP02 → WP03 → WP04) and launch (WP01 → WP05 → WP06) run in parallel and meet at WP07. WP06 follows WP05 because E1 exercises `launch print` and both touch the wake publisher's callers.
- **One sanctioned out-of-map call site.** WP04 adds one step-2 call into `internal/cli/enroll.go` (owned by WP03), at a comment WP03 leaves for it.

---

## Work Package WP01: Contracts and command grammar (IC-01) (Priority: P0)

**Goal**: Publish the v1 schemas, `surfaces.md` sections (including the round-2 `session.join` same-hash sentence), five vectors, index rows and the `freeze.md` entry; register both commands' grammar rows.
**Independent Test**: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and the gate tests pass; only the five new vectors are red, as not built.
**Prompt**: `/tasks/WP01-contracts-and-command-grammar.md`
**Requirement Refs**: NFR-001, NFR-002

### Included Subtasks

T001 Response schemas for launch.print and enroll.advance; wake_config role in install.configure (WP01)
T002 surfaces.md sections for both commands plus the round-2 session.join reuse sentence (WP01)
T003 Five vectors in cli-local.json, contract-tests.md rows, frozen-ID updates (WP01)
T004 freeze.md change-log entry (WP01)
T005 Grammar rows and help for launch.print and enroll.advance; measured cli budget raise (WP01)
T006 Validate; confirm exactly the five new vectors are red as not built (WP01)

### Implementation Notes

- Contracts in `kitty-specs/.../contracts/` are normative; copy, don't invent. No new result codes.

### Parallel Opportunities

- T001–T004 are documentation and can be written in any order; T005 is independent of them.

### Dependencies

- None (starting package).

### Risks & Mitigations

- The vector harness may not drive a case: vectors are limited to shape and refusal cases.
- Freeze gates: use the repo's update mechanism, never hand-crafted hashes.

---

## Work Package WP02: Shared first-join writer Client.EnrollJoin (IC-02) (Priority: P0)

**Goal**: Extract `Client.EnrollJoin(ctx, C, scope, fromIntent)` through `boundJoinRequest` and `executeWriteMode(firstAttachJoin)`; `AttachJoin` delegates with a byte-identical request.
**Independent Test**: Existing attach acceptance and managed-launch suites pass unchanged.
**Prompt**: `/tasks/WP02-shared-first-join-writer.md`
**Requirement Refs**: FR-010, C-003

### Included Subtasks

T007 Extract Client.EnrollJoin keeping launch binding (WP02)
T008 AttachJoin delegates to EnrollJoin with fromIntent "" (WP02)
T009 Run attach and managed-launch guards; measure cli (WP02)

### Implementation Notes

- One file, `internal/cli/join.go`. No test added or changed.

### Parallel Opportunities

- None inside the WP (small, sequential).

### Dependencies

- Depends on WP01 (sequenced after WP01 so both `cli` budget edits land in one lane).

### Risks & Mitigations

- Behaviour change in attach's first join: byte-identical request; existing suites are the guard.

---

## Work Package WP03: enroll advance command and boundary test N3 (IC-03) (Priority: P1)

**Goal**: Implement `enroll advance` steps 0, 1, 3, 4, 5 and 6 of the contract (scope check, session/channel/ready, unscoped first join, pinned read, menu answer, workspace, approval, exact-digest acknowledgement with one reread, bounded wait).
**Independent Test**: N3 `TestEnrollAdvanceBoundaries` rows (a)–(h) pass; vectors `cl-enroll-wait-range` and `cl-enroll-boundary` pass.
**Prompt**: `/tasks/WP03-enroll-advance-command.md`
**Requirement Refs**: FR-009, FR-011, FR-012, FR-013, FR-014, NFR-003

### Included Subtasks

T010 Handler skeleton, usage validation, result shape, registration in render.go (WP03)
T011 Step 0 scope check and step 1 session/channel/ready (WP03)
T012 Steps 3 and 4: unscoped first join, pinned read, lost-reply re-send (WP03)
T013 Step 5: menu choice (worker auto, lead explicit), workspace re-send, approval, restart (WP03)
T014 Exact-digest acknowledgement with one reread; bounded wait on an injected clock (WP03)
T015 N3 TestEnrollAdvanceBoundaries rows (a)-(h) (WP03)
T016 Measured cli budget raise; vectors green; hand-in checks (WP03)

### Implementation Notes

- Every join goes through `Client.EnrollJoin`; no join once a session exists; never `project.configure`, `session.cancel` or an unsanctioned acknowledgement.

### Parallel Opportunities

- T015 can be drafted alongside T011–T014 once T010's result shape exists.

### Dependencies

- Depends on WP02.

### Risks & Mitigations

- Windows timing flakes (#132): injected clock and intercept-driven ordering, no sleeps.
- `cli` has zero headroom: the raise is expected; the measured delta rules (estimates ran 2–4× low).

---

## Work Package WP04: Convergence and recovery with join test N4 (IC-08) (Priority: P1)

**Goal**: Replay a retained acknowledgement attempt before any write (F-01); make an unscoped join with an equal bearer hash adopt the pending scoped intent in `internal/membership/join.go` (round-2 lead ruling, 05:38Z); prove one join per conversation in every order and under the race.
**Independent Test**: N4 `TestEnrollAdvanceOneJoinPerConversation` rows (a), (b), (c), (d), (d2), (d3), (e) pass; existing membership and join suites unchanged.
**Prompt**: `/tasks/WP04-convergence-and-recovery.md`
**Requirement Refs**: FR-008, FR-010

### Included Subtasks

T017 Read-only journal lookup and ReplayAttempt for a retained acknowledgement; one call in enroll.go (WP04)
T018 Same-hash unscoped join adopts the pending scoped intent in internal/membership/join.go (WP04)
T019 N4 rows (a), (b), (c) (WP04)
T020 N4 rows (d) race with count-based barriers, (d2) same-hash dispatch order, (d3) different-hash negative control (WP04)
T021 N4 row (e) lost acknowledgement reply (WP04)
T022 Measured cli and membership budgets; hand-in checks (WP04)

### Implementation Notes

- `membership` has 4 lines of headroom; keep T018 to the reuse condition.

### Parallel Opportunities

- T017 and T018 touch different packages and can proceed in parallel.

### Dependencies

- Depends on WP03.

### Risks & Mitigations

- Barrier flakiness: count-based release with bounded waits.
- Widened reuse: row (d3) and the unchanged existing suites guard it.

---

## Work Package WP05: launch print command with tests N1 and N2 (IC-04) (Priority: P1)

**Goal**: `launch print` prints one PowerShell (or POSIX) line using `launcher.ProviderArgs`, an absolute version-checked executable, literal quoting and a directory change that stops the line on failure.
**Independent Test**: N1 `TestLaunchPrintViaHostShell` and N2 `TestLaunchPrintOutputHasNoSecrets` pass; vectors `cl-launch-new` and `cl-launch-resume` pass.
**Prompt**: `/tasks/WP05-launch-print-command.md`
**Requirement Refs**: FR-002, FR-003, FR-004, FR-005, C-002

### Included Subtasks

T023 [P] Extract launcher.ProviderArgs; exact launcher budget (WP05)
T024 Handler: options, client config, absolute provider with version check, wake mint-or-read (WP05)
T025 Rendering for PowerShell and POSIX with line-break refusal and stop on failed directory change (WP05)
T026 Results, JSON discipline, registration in install.Handlers() (WP05)
T027 N1 TestLaunchPrintViaHostShell with a real .exe helper-process stand-in (WP05)
T028 N2 TestLaunchPrintOutputHasNoSecrets with planted secrets and a positive control (WP05)
T029 Measured install budget; vectors green; renderer owners green (WP05)

### Implementation Notes

- Calls `prepareWake`/`publish` without editing `wakeconfig.go` (WP06 owns it).

### Parallel Opportunities

- Runs in parallel with WP02–WP04. T023 is independent of T024–T026.

### Dependencies

- Depends on WP01.

### Risks & Mitigations

- PowerShell native argument passing: real `.exe` stand-in through the host's PowerShell.
- `install` headroom is thin; raise by the measured delta. The `install` and `cli` budget lines are adjacent in `gates_test.go`; edit only the `install` line.

---

## Work Package WP06: Wake file hardening with Windows ACL rows E1 (IC-05) (Priority: P1)

**Goal**: `unsafe_location` (`role` `wake_config`) for a permissive or reparse wake file; on Windows the same for a failing immediate parent; `busy` only from `WriteAtomicStrict` on a replacing publication.
**Independent Test**: E1 rows pass in the Windows CI step (compiled locally); vector `cl-launch-unsafe` passes.
**Prompt**: `/tasks/WP06-wake-file-hardening.md`
**Requirement Refs**: FR-006

### Included Subtasks

T030 Read refusal maps to unsafe_location with role wake_config (WP06)
T031 Windows-only immediate-parent check with CheckOwnerOnly (WP06)
T032 Replacing publication via WriteAtomicStrict; busy with retry_after_seconds 1 (WP06)
T033 E1: extend TestInstallACLWindows with file, parent, positive-control and busy rows (WP06)
T034 Existing wakeconfig test expectations; vector green; measured install budget (WP06)

### Implementation Notes

- Never loosen protection; POSIX parent behaviour unchanged.

### Parallel Opportunities

- T030–T032 are separate functions in one file; E1 (T033) after them.

### Dependencies

- Depends on WP05 (E1 exercises `launch print`).

### Risks & Mitigations

- E1 runs under an admin token on CI; ordinary-user acceptance stays with the lead.

---

## Work Package WP07: Windows proof, docs and lean audit (IC-06) (Priority: P2)

**Goal**: Full local proof, cross-OS compile, ratchets, README "unaccepted" section with known limitations, release-note draft and the lean audit.
**Independent Test**: `go test ./...` green on Linux with all vectors; Windows and macOS compile; ratchets unchanged.
**Prompt**: `/tasks/WP07-windows-proof-and-docs.md`
**Requirement Refs**: FR-001, FR-007, NFR-004, NFR-005, NFR-006, NFR-007, C-004, C-005, C-007

### Included Subtasks

T035 Full local proof: build, vet, go test ./..., gates, validators, contractclock tag (WP07)
T036 Windows and macOS compile; TestRestart and TestLaunchReadinessKeepsChallengePrivate ratchets (WP07)
T037 README section "Windows attended participation (unaccepted)" with known limitations (WP07)
T038 Release-note draft and lean audit note (WP07)
T039 CI workflow change only if a new test needs a step (WP07)

### Implementation Notes

- No push; the lead's PR provides the three-OS CI run and Office3 acceptance follows merge.

### Parallel Opportunities

- T037 can be written while T035–T036 run.

### Dependencies

- Depends on WP04 and WP06.

### Risks & Mitigations

- Windows attach timing flakes (#132): report, never mask.

---

## Dependency & Execution Summary

- **Critical path**: WP01 → WP02 → WP03 → WP04 → WP07 (about 4.5 Codex days; the plan's IC-01 → IC-02 → IC-03 → IC-08 → IC-06).
- **Parallel branch**: WP01 → WP05 → WP06 (about 2 Codex days), joining at WP07.
- **MVP**: WP01–WP04 (enrollment) plus WP05 (launch line). WP06 hardens; WP07 proves and documents.
- **Margin**: one rejected review round on WP03 or WP04 consumes the slack before 2026-12-18 (plan).

---

## Requirements Coverage Summary

| Requirement ID | Covered By Work Package(s) | Owning test or check |
|----------------|----------------------------|----------------------|
| FR-001 | WP07 | existing attach suite on three-OS CI (ratchet) |
| FR-002 | WP05 | N1, vectors cl-launch-new/resume |
| FR-003 | WP05 | N1 (line); TestRestart ratchet (continuity, WP07) |
| FR-004 | WP05 | N1 |
| FR-005 | WP05 | N2 (print output); N3(g) covers enroll output |
| FR-006 | WP06 | E1, vector cl-launch-unsafe |
| FR-007 | WP07 | TestLaunchReadinessKeepsChallengePrivate (ratchet) |
| FR-008 | WP04 | N4 |
| FR-009 | WP03 | N3 |
| FR-010 | WP04 (WP02 builds the shared writer) | N4 |
| FR-011 | WP03 | N3(a,b,c) |
| FR-012 | WP03 | N3(d) |
| FR-013 | WP03 | N3(c), vector cl-enroll-wait-range |
| FR-014 | WP03 | N3(f) |
| NFR-001, NFR-002 | WP01 | contract validator, vectors |
| NFR-003 | WP03 | N3(e) |
| NFR-004, NFR-005, NFR-006, NFR-007 | WP07 | lean audit, size gates, README label |
| C-002 | WP05 | no seat state (N1 fixture) |
| C-003 | WP02 | single writer |
| C-004, C-005, C-007 | WP07 | known limitations; no live host changes |

**Test ownership (NFR-006):** N1 → WP05, N2 → WP05, N3 → WP03, N4 → WP04, E1 → WP06. Each exactly once.

---

## Subtask Index (Reference)

| Subtask ID | Summary | Work Package | Priority | Parallel? |
|------------|---------|--------------|----------|-----------|
| T001 | Response schemas | WP01 | P0 | Yes |
| T002 | surfaces.md sections and round-2 sentence | WP01 | P0 | Yes |
| T003 | Five vectors and index rows | WP01 | P0 | Yes |
| T004 | freeze.md entry | WP01 | P0 | Yes |
| T005 | Grammar rows, help, cli budget | WP01 | P0 | Yes |
| T006 | Validate | WP01 | P0 | No |
| T007 | Extract EnrollJoin | WP02 | P0 | No |
| T008 | AttachJoin delegates | WP02 | P0 | No |
| T009 | Guards and size | WP02 | P0 | No |
| T010 | Handler skeleton | WP03 | P1 | No |
| T011 | Scope check, session/channel/ready | WP03 | P1 | No |
| T012 | First join, pinned read, re-send | WP03 | P1 | No |
| T013 | Menu, workspace, approval, restart | WP03 | P1 | No |
| T014 | Acknowledgement and bounded wait | WP03 | P1 | No |
| T015 | N3 | WP03 | P1 | Yes |
| T016 | cli budget, vectors | WP03 | P1 | No |
| T017 | Retained acknowledgement replay | WP04 | P1 | Yes |
| T018 | Same-hash adoption in membership | WP04 | P1 | Yes |
| T019 | N4 rows a-c | WP04 | P1 | No |
| T020 | N4 rows d, d2, d3 | WP04 | P1 | No |
| T021 | N4 row e | WP04 | P1 | No |
| T022 | cli and membership budgets | WP04 | P1 | No |
| T023 | launcher.ProviderArgs | WP05 | P1 | Yes |
| T024 | launch print handler | WP05 | P1 | No |
| T025 | Rendering | WP05 | P1 | No |
| T026 | Results and registration | WP05 | P1 | No |
| T027 | N1 | WP05 | P1 | No |
| T028 | N2 | WP05 | P1 | No |
| T029 | install budget, vectors | WP05 | P1 | No |
| T030 | unsafe_location mapping | WP06 | P1 | No |
| T031 | Windows parent check | WP06 | P1 | No |
| T032 | Strict replacement and busy | WP06 | P1 | No |
| T033 | E1 rows | WP06 | P1 | No |
| T034 | Expectations, vector, budget | WP06 | P1 | No |
| T035 | Full local proof | WP07 | P2 | No |
| T036 | Cross-OS compile and ratchets | WP07 | P2 | No |
| T037 | README section | WP07 | P2 | Yes |
| T038 | Release note and lean audit | WP07 | P2 | No |
| T039 | CI only if needed | WP07 | P2 | No |
