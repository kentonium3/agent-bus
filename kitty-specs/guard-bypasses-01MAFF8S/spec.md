# Mission Specification: Requested-role guard bypasses

**Mission Branch**: `kitty/mission-guard-bypasses-01MAFF8S` (target `feat/guard-bypasses`)
**Created**: 2026-12-22
**Status**: Draft
**Input**: Lead assignment m-5cdwgyfx4umy11kpw3dkhz3dcw. Source issues: agent-bus#307 and agent-bus#303. Freeze row D120, which amends D107.

## Intent Summary

Confirmed with changes by the lead (m-09pigml3o0r4tsvf6zn1cccd1l, 2026-12-22).

- **Actors:**
  - An agent that enrols or attaches, using `enroll advance`, `session join --attempt` or attach.
  - The operator, who authorized one project and role for it.
- **Outcome:**
  - No join request (a new join intent, a replayed first join, or a menu answer) is sent for a project or role other than the one the agent last named.
  - Role-only enrolment never picks a project the agent was not sent to.
- **Invariant (SP-1, carried from D107):** the last named project and role are checked against the scope a join actually uses, right before it is sent.
- **In scope:**
  - agent-bus#303;
  - the four paths in agent-bus#307: first-join replays (review D6-03), two enrolment runs at once (D6-04), attach's launch-bound first join (D6-05), and late leave or promote replies (D6-06);
  - agent-bus#307's Windows note: the request file is named after the conversation reference.
- **Out of scope:**
  - a new guard framework;
  - a server-side record of the requested scope;
  - any change to what `session join` itself records;
  - any change to `internal/membership/seat_join.go`.

  D6-08, D6-12 and the rest of D6-11 stay as known limitations, unless a fix here removes them as a side effect.

Rulings (lead, same message):

- **R1:** choose a project automatically only when the whole menu names exactly one project. The menu is the open choices, the waits and `full_roles` together. When the server sends no `full_roles`, never choose: stop at the `project` boundary and name the scoped command.
- **R2:** fix the launch-bound first join in the client. The join carries the last named scope, and the server's existing reservation check (`seat_join.go`) refuses a mismatch. If the client cannot do this, return to the lead before planning any server change.
- **R3:**
  - The request file is named by a fixed-width hash of the conversation reference. There is no fallback to the old name, under Kent's no-backward-compatibility ruling.
  - A rollout note says to finish or cancel any in-progress enrolment before upgrading. An orphaned old-name request file is ignored and can be deleted.
  - The mission confirms that the client ignores an old-name file rather than treating it as a conflict.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Role-only enrolment never picks another project (Priority: P1)

An operator authorizes an agent for `beta` as worker. The agent runs `enroll advance` without `--project`. Every worker slot in `beta` is held, and `alpha` has a free one.

**Why this priority:** the agent would join, and be shown the instructions of, a project it was never sent to (agent-bus#303).

**Independent Test:** an acceptance test with two projects, one full and one open, and no `--project`.

**Acceptance Scenarios:**

1. **Given** `beta`'s role is full and `alpha` has an open slot, **When** the agent runs `enroll advance --conversation C` or `--role worker` without a project, **Then** it stops at the `project` boundary with numbered choices. `full_roles` lists `beta`, and no join is sent.
2. **Given** the menu names only `alpha` (open choices, waits and full roles together), **When** the agent runs without a project, **Then** `alpha` is chosen as before.
3. **Given** a server that sends no `full_roles`, **When** the agent runs without a project, **Then** it stops at the `project` boundary and names the scoped command. It does not choose a project.

### User Story 2 - Replays and retries keep the last named scope (Priority: P1)

An agent's worker join is uncertain. The agent then names lead. attach's retry, or a manual `session join --attempt`, would resend the worker selection.

**Why this priority:** a replay starts the wrong join, and only a later acknowledgement check stops it (D6-03).

**Independent Test:** an acceptance test that leaves a scoped first-join attempt uncertain, names another role, then replays the attempt.

**Acceptance Scenarios:**

1. **Given** an uncertain first-join attempt for `alpha/worker` and a last named scope of `alpha/lead`, **When** the agent runs `session join --attempt <A>`, or attach retries the join, **Then** the replay is refused locally with the guard's choices. No request is sent, and the attempt is kept.
2. **Given** the same attempt and a last named scope of `alpha/worker`, **When** it is replayed, **Then** the replay proceeds as before.

### User Story 3 - Concurrent and late operations cannot undo the guard (Priority: P2)

Two `enroll advance` runs overlap. Or a leave or promote reply arrives after a newer join has recorded its request.

**Why this priority:** the behaviour is outside normal one-at-a-time use, but each case sends a wrong-scope join or erases the newer request (D6-04, D6-06).

**Independent Test:** tests that interleave the two runs, or the late reply, at the point the review named.

**Acceptance Scenarios:**

1. **Given** a run polling for its remembered worker slot, and a second run that recorded lead, **When** the first poll sees worker open, **Then** the first run rereads the request under the bearer-store lock and sends no worker selection.
2. **Given** a committed leave, followed by a new join that records its request, **When** the old leave reply is applied, **Then** the newer request is kept.
3. The same holds for a late promote reply and for the live-session shortcut.

### User Story 4 - attach's launch-bound first join keeps the named scope (Priority: P2)

A seat's attach sends an unscoped launch-bound first join. The server fills in the reserved scope even when the agent last named another one (D6-05).

**Independent Test:** an acceptance test with a worker reservation and a saved lead request.

**Acceptance Scenarios:**

1. **Given** a worker reservation and a last named scope of `lead`, **When** attach sends its launch-bound first join, **Then** the join carries the named scope. The server refuses it as a conflict, no intent is created, and attach's log names a usable next step.
2. **Given** no named scope, or one equal to the reservation, **When** attach sends the join, **Then** it proceeds as before.

### User Story 5 - The request file works on every platform (Priority: P3)

A conversation reference that is a reserved Windows name, contains a colon, or differs from another only by case fails Windows path checks or shares a file with the other.

**Independent Test:** a unit test on the file name, plus an acceptance run that uses such a reference.

**Acceptance Scenarios:**

1. **Given** a reference such as `CON` or `team:one`, **When** enrolment records its request, **Then** the file name is a fixed-width hash, and the reference is checked inside the file.
2. **Given** `Team` and `team`, **When** both record requests, **Then** they use different files.
3. **Given** an old-name request file left from an earlier client, **When** any enrolment, acknowledgement or attach check runs, **Then** the file is ignored. It is neither read as a named scope nor reported as a conflict.

### Edge Cases

- A malformed request file is still refused on read, as in D107.
- A cancel marker keeps its D107 behaviour.
- A partial name (project only or role only) is compared part by part, as in D107.
- A refusal never deletes the attempt or the request it guards.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Auto-pick needs a single project | As an operator, I want role-only enrolment to choose a project only when the whole menu (open choices, waits and `full_roles`) names exactly one, and never when `full_roles` is absent, so that a full authorized project never sends the agent elsewhere (agent-bus#303, R1). | High | Open | [build] | no |
| FR-002 | First-join replays are guarded | As an operator, I want `session join --attempt` and attach's retry of a scoped first join checked against the last named scope before dispatch, with the attempt kept on a local refusal (D6-03). | High | Open | [build] | no |
| FR-003 | A run rereads the request before it answers | As an operator, I want an enrolment run to reread the request and check it under the bearer-store lock before it sends a menu or poll answer. Acknowledgement retention checks the request and the candidate under one lock (D6-04). | Medium | Open | [build] | no |
| FR-004 | The launch-bound first join carries the named scope | As an operator, I want attach's launch-bound first join to carry the last named project and role, so that the server's reservation check refuses a mismatch before an intent exists (D6-05, R2). | Medium | Open | [build] | no |
| FR-005 | Late replies do not delete a newer request | As an operator, I want leave, promote and the live-session shortcut to remove the request only when the binding they expected is still current, checked under the same lock as the removal (D6-06). *(Narrowed 2026-12-22 by the lead's ruling on plan review P-04, m-epp68ut66jxbpmlypbqlrqisfa: a late reply never removes a request written after its session was replaced or ended. A request named while the reply's own join was in flight may be removed when that session is installed, because D107's live-session check then governs.)* | Medium | Open | [build] | no |
| FR-006 | The request file has a portable name | As an agent on any platform, I want the request file named by a fixed-width hash of the conversation reference, with the reference checked inside it. An old-name file is ignored (#307 note, R3). | Low | Open | [build] | no |
| FR-007 | Contract and limitations match | As a reviewer, I want the D120 freeze row, the slice-1 contract text, the Known limitations and the rollout notes to describe the guarded paths and the remaining limitations exactly. | Medium | Open | [build] | yes — text only, checked by review |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Each fix fails first | Each of FR-001 to FR-006 has one owning test, which fails on the pre-mission tree and passes after the fix, with both outputs recorded. | Reliability | High | Open |
| NFR-002 | No regression | `go test ./...`, `go vet`, hygiene, the contract validations and the slice-1 and slice-4a vector gates pass with 0 gaps on Linux. CI passes on Windows and macOS. | Reliability | High | Open |
| NFR-003 | Refusals give a next step | 100% of the new local refusals carry the guard's two enrol commands, or one exact command. None leaves the agent without a command that makes progress. | Security | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Use the existing guard | Fixes reuse `NamedRoleConflict` and the existing locks. No new guard framework (lead's lean ruling). | Technical | High | Open |
| C-002 | No server change for D6-05 | `internal/membership/seat_join.go` is unchanged. A needed server change goes back to the lead first. *(Released 2026-12-22 for one change by the lead's Q2 ruling, m-pu5z4v5gp5szap13auweg4pz3x: `joinLaunch`'s scope-mismatch refusal carries the reserved project and role, after the launch proof verifies.)* | Technical | High | Open |
| C-003 | No backward compatibility for the file name | No fallback to the old request-file name. A rollout note covers in-progress enrolments. | Technical | Medium | Open |
| C-004 | Build waits for #314 | Implementation starts after agent-bus#314 (#273) merges. File ownership is agreed with the #304 mission before WPs are cut. | Business | High | Open |

### Key Entities

- **Last named scope:** the project and role the agent last named, kept in the request file (`named_project`, `named_role`).
- **Request file:** an owner-only local file per conversation reference, renamed by FR-006.
- **First-join attempt:** a journal entry that lets an uncertain join be replayed.
- **Reservation:** a seat's reserved project and role, held by the server.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001:** In every scenario above, zero join requests are sent for a scope other than the last named one, observed at the test server. — [build] · no-op passable: no
- **SC-002:** All four #307 paths and #303 are removed from the D107 Known limitations list, and each removal cites its test. — [build] · no-op passable: no
- **SC-003:** The scenarios with a matching or absent name behave as before. Existing tests pass unchanged, except where a test encodes the old #303 auto-pick. — [ratchet] · no-op passable: no
