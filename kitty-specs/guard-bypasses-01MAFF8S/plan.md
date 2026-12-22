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

## Post-plan review, round 1 (amendments, 2026-12-22)

Codex gpt-6.2-astra (high) asked for revisions with six blockers (P-01 to P-06) and two notes (P-07, P-08): `/tmp/claude-1000/s/114089230074/scratchpad/gb-plan-review-out.md`. lab-worker-f's check of the same rules against #304 (m-gtpfo7t4z5qraxx7w2rsu5l47c) agrees with P-02 and P-04 and adds two points. The amendments below take precedence over the AD text above where they differ.

- **P-03, AD-1 and AD-3: partial and unscoped launch attempts.** Confirmed by reading: the guard returns no conflict for a pending scope with no valid role (`enroll_request.go:127-128`), so a project-only scope passes. The guard compares each non-empty part, and a pending scope with only one valid part is compared on that part.
  - **Fresh launch join (AD-5):** the check runs on the scope the body actually carries, not on `p.Scope`. Bearer reuse stays separate: no `p.Scope` is set for a launch join.
  - **Replay of a launch first join:** the recorded body must carry every currently named part, and each must match. Otherwise the replay is refused locally, the attempt is kept, and the refusal gives the guard's commands. The server would fill an omitted part from the reservation, which can differ from the named one. The FR-002 test gains a project-only row and a launch row.
- **P-06, AD-3: a decline is not a join.** The replay check skips a body whose `choice` is `decline_offer`, and keeps `accept_offer`. This is a row in the FR-002 test.
- **P-01, AD-4: ordering at dispatch.** The check stays atomic with the local pending record. It cannot be atomic with the network send. A run that names a scope after another run's pending record is refused by step 0, because a pending join exists in another scope. That pending join may still be sent. It cannot then be acknowledged, because D107's acknowledgement guard refuses it (D107: record-on-refusal is kept).
  - This is a residual for two concurrent runs, and it goes in Known limitations. The lead is asked to accept it rather than add a per-conversation send lock.
  - The FR-003 owning test moves to the existing `published("pending")` boundary. A name recorded at that point is caught, and the test asserts which scope reaches the transport.
- **P-02 and f's point 1, Q2-B: the disclosure condition.** Reservation data is returned only when all of these hold:
  - the request has no `attach_handle`;
  - the launch proof compared equal;
  - `seatPrincipal` accepted the caller.

  So the check moves after `seatPrincipal` and before f's cancelled-credential check. A hosted handle request, a bad proof, or a caller rejected by `seatPrincipal` keeps the bare `state_conflict`. A real-server contract vector covers both: data on the proof-bearing form, and none on the handle form.
- **P-04 and f's point 2, AD-6: request ownership.**
  - **Writing.** `saveEnrollRequest` and `nameEnrollScope` recheck, inside their own locked section, that no session is saved for the conversation. If one is, they write nothing, and the run takes the live-session path. A request can therefore exist only while no session is saved.
  - **Removal on promote.** The request is removed after `mutateBearers` has persisted the session, never inside its closure. It is removed only if, under a fresh lock, the saved session is the reply's session and that session has not ended. f's ended-session case (the reply names an ended session X) therefore keeps the request.
  - **Leave and the shortcut** use the same helper with their own session IDs.
  - The FR-005 test gains a same-S row: a request written while S is being installed. With the write recheck, that request is never written.
- **P-05, AD-7: old and new names can overlap in theory.** A legacy conversation reference that is itself 64 lowercase hex characters would share a name with a new file. That needs a legacy conversation whose reference equals the SHA-256 of another reference.
  - Disposition: rare. The in-file `conversation_ref` check stays on both read and removal; the lean-audit simplification of `removeEnrollRequest` is dropped. So a foreign file is never read as a named scope and never deleted.
  - One line in Known limitations. The FR-006 test plants such a file and checks that it survives lookup and cleanup.
- **f's point 3, AD-5: both attach join sends.** The named scope is added wherever attach sends a launch first join: the first send, and the fresh join f's #304 sends after a cancelled join.
- **P-07, AD-8 and the test budget.** K-11 is a wire change. Its acceptance criteria are:
  - the response schema's `state_conflict` refusal data admits `{project, role}`;
  - a catalogue note;
  - one slice-1 vector for each form.

  "No vector change" in AD-8 now reads "no vector change except K-11".
- **P-08, AD-5: the diagnostic states recovery.** attach's log gives two steps:
  1. `agent-bus enroll advance --conversation <C> --project <P> --role <R>`, which records the name; the run itself may then be refused while the launch is unbound;
  2. restart attach.

  The FR-004 acceptance test follows both steps and observes the join succeed.

Revised test budget rows: FR-002 adds the project-only, launch and decline rows. FR-003 moves to the `published("pending")` boundary. FR-004 adds the recovery steps and the two K-11 vectors. FR-005 adds the same-S and ended-session rows. FR-006 adds the planted 64-hex legacy file.

**K-11 data shape (found while answering P-07).** `refusal_data` in `common.schema.json` is closed (`additionalProperties: false`) and has no `project` member. Its `role` member already means a local directory role (an enum: `enroll-request`, `attach` and others). So `{project, role}` would collide with an existing member. The refusal instead carries the existing `choices` member with one choice: `{number: 1, approver: "agent", label: "Join as this seat's reserved scope, <role> in <project>", command: "agent-bus enroll advance --conversation <C> --project <P> --role <R>"}`. Directive 6 already uses this shape for a refusal with its next step, and it needs no schema member change. attach logs that choice's command plus the restart step (P-08). It identifies the refusal by a `choices` member beside a launch join's `state_conflict`; f's cancelled-credential refusal carries `intent`. If the lead prefers explicit scope members, the alternative is a new `reserved_scope: {project, role}` member, which is a common-schema change.

**Lead rulings on round 1 (m-8yubta3tomf9mig960xvvov7h0, 2026-12-22):**
1. **P-01:** accepted as a known limitation, with no send lock. D120's limitation names the recovery for the stranded pending join: `agent-bus session cancel --intent <J>`, or let it expire. It gives the exact command.
2. **K-11:** use the existing `choices` member, carrying one choice with the exact `enroll advance` command. No schema change.
3. **P-05:** confirmed as a one-line limitation.

## Post-plan review, round 2 (final under the cap)

Codex gpt-6.2-astra (high) returned REVISE with 3 blockers: `/tmp/claude-1000/s/114089230074/scratchpad/gb-plan-review2-out.md`. P-02 and P-05 to P-08 are resolved. K-11's `choices` shape fits `refusal_data` and the `choice` $def. At the cap, the lead ruled on all three as recommended (m-epp68ut66jxbpmlypbqlrqisfa, 2026-12-22). These take precedence over earlier text where they differ.

- **P-01, test placement.** The FR-003 owning assertion is placed between the caller's earlier guard check (enroll.go) and preparation (`prepareSecret`). A name recorded there gives zero join sends. It is not placed at `published("pending")`, which runs after the locked check, inside the accepted window.
  - D120 adds one limitation line: an acknowledgement already past its own check has the same dispatch window.
- **P-03, launch completeness (security; the per-WP review checks it first).**
  - **Fresh launch join:** under the store lock, before the attempt is recorded, the client writes every currently named part into the body. The server then compares all of them with the reservation.
  - **Launch replay:** a recorded body that lacks a currently named part is refused locally, and the attempt is kept. The refusal names the exact recovery: the attempt's discard command (`agent-bus session join --attempt <A> --discard`, or whichever command the CLI reports for that attempt), then restarting attach for a fresh launch join. Repeating `enroll advance` cannot change a journaled body.
  - The FR-002 test counts **all** `/v1/session/join` requests after the baseline, not only those that name a role.
- **P-04, accepted; FR-005 narrowed.** A late reply that installs session S removes a request written after its join was sent. S's acknowledgement passed the guard before that name, and once S exists D107's live-session check governs later runs, so the removed request no longer guards anything.
  - FR-005 now reads: a late reply never removes a request written after its session was replaced or ended.
  - D120 adds one limitation line.
  - The write-before-install ordering is a row in the FR-005 test, marked as the accepted behaviour.

Plan step complete. `/spec-kitty.tasks` waits for agent-bus#314 to merge (C-004). Watch #314's D117 tests in the gate runs: `TestEnrollAdvanceFollowsTheCurrentJoin`, especially "a lost join for another role than the named one" and "a join for another role that never arrived", and `TestEnrollAdvanceNamesTheJoinItDoesNotReplay`. The guard split and #303 change what `place()` sees.

## Added after plan completion (2026-12-22)

**Wrong pending-scope label in the guard's refusal.** Reported by lab-worker-e (m-svtm3g5o2zd8ouco1smtzbcs7e), from #314's random test (seed 10174 at 2569c1b8); not fixed by #314. Sequence:
1. `enroll advance --role lead` (remembered: lead).
2. `enroll advance --role worker` is refused (last named: worker).
3. `session join --role worker` succeeds, so the saved join is worker.
4. A bare `enroll advance` replies "Enrol in P as worker, the scope last named" / "Continue in P as lead, the pending scope". The pending join is worker.

The cause is that `place()` passes the remembered scope, not the saved join's scope, to `NamedRoleConflict`. Nothing is lost, because choice 1 continues the worker join. It is still a wrong label (Directive 6).

Fix, to be placed in IC-01 at tasks time after #314 merges: when the saved join's scope is already the last named scope, a bare run continues it without a refusal. Otherwise the label names the saved join's own scope. One row in the FR-002 or FR-001 owning test, at the same layer.

Also relevant from #314 (f6260d95, 2569c1b8): `unansweredJoin` returns a scope and no longer needs a role. The guard compares the lost join's full scope, and `enrollConflict` omits the cancel choice for a join not known to be ours. Re-verify these anchors at tasks time.
