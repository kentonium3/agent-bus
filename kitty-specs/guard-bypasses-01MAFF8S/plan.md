# Implementation Plan: Requested-role guard bypasses

**Branch**: `feat/guard-bypasses` (working branch `kitty/mission-guard-bypasses-01MAFF8S`) | **Date**: 2026-12-22 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/guard-bypasses-01MAFF8S/spec.md`. Code-level evidence for every decision below is in [research.md](research.md) (read on `main` f0c53691).

## Summary

D107's guard (`Local.NamedRoleConflict`) already checks the last named project and role at four places. This mission closes the remaining paths. It reuses the guard and the existing bearer-store lock; the one refactor splits the guard into a locked wrapper and an unlocked check. Five fixes:

1. **#303:** role-only enrolment chooses a project automatically only when open choices and `full_roles` together name one project. If there is no `full_roles`, it never chooses.
2. **D6-03:** a first-join replay checks the scope in its recorded request body before dispatch, and keeps the attempt.
3. **D6-04:** the first-join check runs again inside the locked section that records the pending join, and `retainAcknowledgement` checks under one lock.
4. **D6-05:** attach's launch-bound first join carries the last named scope, and the server's reservation check refuses a mismatch.
5. **D6-06:** leave, promote and the live-session shortcut remove the request only while their session is still the saved one.

The request file also gets a hashed name.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library only (charter P12); no new modules
**Storage**: no server format change. The local request file (`enroll-request`) keeps its closed schema and members. Only its file name changes, to the lowercase hex SHA-256 of the conversation reference. Old-name files are ignored and not migrated (R3, C-003).
**Testing**:
- `go test ./...` and the contract validations.
- Vector gates run the CI-faithful way (lead rule, 2026-12-22): lab-worker-c's recipe, `/home/kgale/agent-bus-go/ci-faithful/`, on a `git archive` export at nice 19, covering slices 1, 4a, 5, the slice-4 base and slice 4.
- CI runs on Linux, macOS and Windows.
- Each FR has one owning test that fails first (NFR-001). Layers are in "Test budget" below.

**Target Platform**: the `agent-bus` CLI and the wake channel (attach) on Linux, macOS and Windows. One small server change: the Q2-B refusal data.
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**: no new network request on any path. The new checks are local file reads under an existing lock.
**Constraints**:
- No new guard framework (C-001).
- `internal/membership/seat_join.go`: only the Q2-B refusal data in `joinLaunch` (the lead released C-002 for that change); nothing else.
- No backward compatibility for the file name (C-003).
- The build starts after agent-bus#314 merges (C-004).
- Size gate: `cli` and `wake` have zero headroom today.

**Scale/Scope**:
- `internal/cli`: enroll.go, enroll_request.go, recovery.go, secrets.go, attempts.go, join.go.
- `internal/wake/supervisor.go`.
- `docs/design/slice-1-contracts` (surfaces.md, freeze.md, the local schema's description).
- `internal/buildgate` size rows and `internal/contracttest/gates/testdata/freeze-rows.txt`.

## Engineering Alignment (decisions)

Confirmed with changes by the lead on 2026-12-22 (Decision Moment 01MAFG6NY7D01PGQMZCMRKJGMJ, m-pu5z4v5gp5szap13auweg4pz3x): AD-1 to AD-8, the test budget and the WP timing. Rulings: Q1 no `--role worker`; Q2 option B (below, AD-5); Q4 a follow-up issue.

- **AD-1 Split the guard.** `namedConflict(conversation, pending)` needs the bearer-store lock, and `NamedRoleConflict` wraps it in `lockedEnrollRequest`. The refusal shape and both commands are unchanged. Calls inside an existing locked closure use `namedConflict`.
- **AD-2 Auto-pick (FR-001, R1).** In `enrollMenu`, a run with no project picks one only when `FullRoles != nil` and the projects of the open choices, together with every project in the unfiltered `full_roles`, number exactly one. Wait choices carry no project; the server's single "Wait to be assigned" choice has no command. Otherwise the run stops at `project`, where the reply already lists one scoped `enroll advance … --project P --role R` choice per open project and each full role's reason. The existing subtest `an_old_server_without_the_list_is_not_read_as_unpublished` now expects `project`. A first call's project choices do not carry `--role worker` (Q1, lead): the next call asks for the role, as surfaces.md already states for calls after the first.
- **AD-3 First-join replay (FR-002).** In `replayThen` (recovery.go), next to the acknowledgement block:
  - for `session.join` with no bound session, read `project` and `role` from the recorded request body;
  - run `NamedRoleConflict` on them before `dispatch`.
  - Returning before dispatch keeps the attempt.
  - This covers `session join --attempt`, attach's retry (`replayable`) and a saved offer acceptance.
  - attach logs the guard's two commands on that refusal, using the same helper as its fresh-join log.
- **AD-4 Check under the lock (FR-003).**
  - `executeWriteMode` marks a `firstAttachJoin` run. `prepareSecret`'s locked `session.join` block calls `namedConflict` on the scope it is about to record. The check is atomic with the local record of the pending join, not with the network send. That is enough: any later naming run sees the pending join, and step 0 refuses it.
  - `session join` (ordinary mode) is unchanged.
  - `retainAcknowledgement` drops its snapshot loop and checks, inside its existing lock, the entry it actually keeps or copies.
  - The enroll.go menu-answer check stays, because it refuses before a defaulted worker request is recorded.
- **AD-5 Launch-bound first join (FR-004, R2).**
  - `joinRequest` writes only the non-empty scope members; the HTTP schema allows a partial scope next to `launch_id`.
  - attach, with a launch and no locally scoped candidate, sends the last named scope, read with a new locked accessor. `joinLaunch` (seat_join.go:108-111) refuses a mismatch with `state_conflict` before any intent is created or looked up.
  - `prepareSecret` does not set `p.Scope` for a launch join, so a restart reuses the launch entry's bearer.
  - **Server change (Q2 option B, lead; releases C-002 for this one change).** `joinLaunch` splits its combined check. A bad proof still gets a bare `state_conflict`. Once the proof has verified, a project or role that differs from the reservation is refused with `state_conflict` and `data: {project, role}`, the seat's reserved scope. Only the holder of the seat's own launch proof sees it. This builds on top of lab-worker-f's #304 change to `joinLaunch`, and the edit is coordinated with f.
  - attach, on that refusal, logs the exact command `agent-bus enroll advance --conversation <C> --project <reserved project> --role <reserved role>`, plus the alternative of asking the operator. It matches on the `project`/`role` data, so it never fires on f's cancelled-credential refusal, which carries `intent`.
- **AD-6 Binding-checked removal (FR-005).** A new helper, `clearEnrollRequestFor(conversation, session)`, removes the request under the bearer-store lock only while `session` is still the conversation's saved session. It is used by:
  - leave (`a.Scope.Session`);
  - the live-session shortcut (the session it read);
  - promote, inside its own `mutateBearers` closure.

  No new member in the request file.
- **AD-7 File name (FR-006, R3).**
  - One helper, `enrollRequestFile`, checks the reference against `conversationRef` and names the file `<sha256-hex(C)>.json` through `stateFile`. All four call sites use it.
  - `conversation_ref` is still checked inside the file.
  - No product code lists the directory, so an old-name file is never read; a test confirms it is not a conflict.
  - The case-sharing skip in `removeEnrollRequest` becomes plain removal.
  - **Q4:** the same Windows-name issue in `attach/<C>.wait`, `attach/<C>.lock`, `channel/<C>.nonce` and the status line goes to one follow-up issue, not this mission.
- **AD-8 Contract (FR-007).**
  - Freeze row D120 goes after the last row of "Phase-5 contract changes (slice-2)", with its rollout note (R3 wording).
  - surfaces.md changes: the remembered-request path and removal, the last-named-scope bullet, steps 0 and 5, the never-scoped exception for the launch join, the `state_conflict` row, Known limitations and the local-files list.
  - Known limitations keeps D6-08, D6-12 and the new residuals (research.md §7).
  - The local schema changes only its title and description.
  - No vector change is expected; the gates confirm it.

## Charter Check

*GATE: passes. Re-checked after design: passes.*

| Principle | How this plan complies |
|-----------|------------------------|
| P1 Deterministic core | Every new refusal returns the guard's two enrol commands, or, for the launch join, the exact command for the seat's reserved scope (Q2-B). |
| P2 Contracts first | D120, the surfaces text and the schema description change with the code. No wire shape changes. |
| P3 One writer | The request file keeps one writer, the CLI, under the bearer-store lock. |
| P4 State machines | No state or transition is added. |
| P5 Idempotent | A guarded replay refuses locally and keeps its attempt, so the same key is still available. |
| P6 Honest results | Known limitations states what is still not atomic. |
| P11 Least privilege | The only new data is the seat's own reservation, sent only to the holder of its verified launch proof (Q2-B). |
| P15 Velocity | No compatibility layer. Old-name files are ignored. |
| P16 Deletion | Removes `retainAcknowledgement`'s snapshot loop and the case-sharing skip. |
| Review rule | Fable 5.2 builds. Codex gpt-6.2-astra reviews: high for the plan and post-merge, medium per WP. reviewer-renata on Sonnet 5.5 handles small confirmations. |
| Lean rule | One owning test per FR. Rare residuals are one line in Known limitations. |

## Test budget (lean rule 3)

| FR | Layer | Owning test | Security case it must cover |
|---|---|---|---|
| FR-001 | `internal/api` acceptance | new subtest in `TestEnrollExplainsAnUnavailableRole`; the old-server subtest is changed | a full authorized project is not swapped for the only open one; no `full_roles` means no pick |
| FR-002 | `internal/api` acceptance | new subtest in `TestEnrollKeepsTheRequestedRole`, twin of the acknowledgement-replay subtest | a replayed worker join after naming lead sends nothing and keeps the attempt |
| FR-003 | `internal/cli` unit | `TestFirstJoinChecksTheNamedScopeUnderTheStoreLock` | a first-join send refuses on a scope named after the caller's earlier check; no pending entry recorded |
| FR-004 | `internal/api` acceptance on f's launch-attach harness (fallback: a `internal/wake` unit test) | new test | the launch join carries `role: lead`; the server refuses; no intent exists; attach's log has the next step |
| FR-005 | `internal/cli` unit | `TestRequestIsClearedOnlyForItsSession` (leave and shortcut rows) | a late leave reply keeps a newer enrolment's request |
| FR-006 | `internal/cli` unit | `TestEnrollRequestFileName` | `CON`, `team:one`, `Team` and `team` get distinct portable names; an old-name lead file is not a conflict |

Each test's red output is recorded before the fix and its green output after it.

## Directive 6 split

| Agent-facing step | Bus decides | Agent decides | Tokens, estimated |
|---|---|---|---|
| Role-only enrolment, several projects | Which projects are open and full, with one scoped command each | Which authorized project | +30 to 60 (the project choices it already shows) |
| A guarded replay or menu answer | That it conflicts, plus the two enrol commands | Which of the two | +40 to 60 |
| A refused launch join | That the scope conflicts, the seat's reserved scope, and the exact command | Take the seat's scope, or ask the operator | +40 to 70 |

## Project Structure

### Documentation (this mission)

```
kitty-specs/guard-bypasses-01MAFF8S/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/contract-deltas.md
├── checklists/requirements.md
└── tasks.md             # /spec-kitty.tasks, after #314 merges
```

### Source Code (repository root)

```
internal/cli/
├── enroll.go            # enrollMenu (FR-001); live-session shortcut (FR-005)
├── enroll_request.go    # namedConflict split, enrollRequestFile, clearEnrollRequestFor, NamedEnrollScope
├── recovery.go          # replayThen first-join check (FR-002)
├── secrets.go           # prepareSecret, retainAcknowledgement (FR-003); promote, leave (FR-005); launch p.Scope (FR-004)
├── attempts.go          # firstJoin flag on writeRun (FR-003)
└── join.go              # joinRequest partial scope (FR-004)
internal/wake/supervisor.go   # launch scope, refusal logs, replayable hook (FR-002, FR-004)
internal/api/enroll_advance_acceptance_test.go   # FR-001, FR-002, FR-004
internal/cli/enroll_request_test.go              # FR-003, FR-005, FR-006
docs/design/slice-1-contracts/{surfaces.md,freeze.md,schemas/local/enroll-request.schema.json}
internal/contracttest/gates/testdata/freeze-rows.txt
internal/buildgate/gates_test.go
```

## Complexity Tracking

No charter violations.

## Implementation Concern Map

> Concerns are not work packages. `/spec-kitty.tasks` decides the split after #314 merges (C-004).

### IC-01 — Request file and menu

- **Purpose**: the portable file name, the #303 auto-pick rule and the guard split that later concerns use.
- **Relevant requirements**: FR-006, FR-001
- **Affected surfaces**: enroll_request.go, enroll.go (`enrollMenu` only), their tests
- **Sequencing/depends-on**: none. It can start once #314 merges, independent of f's mission.
- **Risks**: #314 was branched before D107 and conflicts with `main`, so re-verify the anchors after it merges.

### IC-02 — Replays and in-lock checks

- **Purpose**: guard first-join replays, and make the first-join check share the lock with the send's local record.
- **Relevant requirements**: FR-002 (client half), FR-003
- **Affected surfaces**: recovery.go, secrets.go (`prepareSecret`, `retainAcknowledgement`), attempts.go
- **Sequencing/depends-on**: IC-01 (uses `namedConflict`)
- **Risks**: #314 adds join-entry handling in the same `prepareSecret` locked block. Insert the check before it.

### IC-03 — attach

- **Purpose**: attach's launch-bound first join carries the named scope, and attach logs every guard refusal with its next step.
- **Relevant requirements**: FR-004, FR-002 (attach log)
- **Affected surfaces**: supervisor.go (`join`, `replayable`), join.go (`joinRequest`), secrets.go (one condition)
- **Sequencing/depends-on**: IC-01, and **lab-worker-f's mission**, which changes supervisor's `join`
- **Risks**: the log must not fire on f's cancelled-credential refusal. The `joinLaunch` refusal-data change (Q2-B) builds on f's #304 edit to the same function; send f the exact rule before building. One new vector and a catalogue note.
- **Affected surfaces (added by Q2-B)**: `internal/membership/seat_join.go` (`joinLaunch`), one slice-1 vector, the `state_conflict` catalogue text.

### IC-04 — Binding-checked removal and the contract

- **Purpose**: late replies never remove a newer request. The D120 row and contract text describe all fixes.
- **Relevant requirements**: FR-005, FR-007
- **Affected surfaces**: secrets.go (`promote`, leave), enroll.go (`enrollSession` shortcut), enroll_request.go, docs
- **Sequencing/depends-on**: IC-01 to IC-03, and **lab-worker-f's mission**, which changes `promote` and `enrollSession`
- **Risks**: shared edits to surfaces.md and freeze.md with f (D118/D119) and mission C. Whichever merges second re-measures the size rows.
