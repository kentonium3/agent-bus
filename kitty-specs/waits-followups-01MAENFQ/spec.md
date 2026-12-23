# Mission Specification: Declared waits follow-ups (#301)

**Mission Branch**: `kitty/mission-waits-followups-01MAENFQ` (target `feat/waits-followups`, PR into `main`)
**Created**: 2026-12-22
**Status**: Draft
**Input**: The triage of agent-bus#301 against main `063f615a` (`~/agent-bus-work/da71c6be/i301/triage.md`, request m-eitp7seqyf1u5a4zgoqsif8ed5) and the lead's go of 2026-12-22, which carries Kent's authority and adds the rulings below. Per the brief-intake rule, the approved triage plus the rulings are the confirmed brief; no discovery questions were asked.

Context-only references: this mission works issue #301. Item numbers ("item N") are the rows of the #301 triage table. See also #114 (declared waits) and #295 (per-subject hold cap, separate).

## Intent Summary

- **Primary actors**: a member session that declares and renews waits (an agent seat or the lead), the operator, and the maintainers who rely on the contract vectors and docs.
- **Trigger**: the reviews of the declared-waits mission left non-blocking follow-ups. The lead's triage keeps the ones worth doing now.
- **Desired outcome**: two wait behaviours match what the contract (D108) already says or never said, two small code cleanups land, two doc errors are fixed, known limits are written down, and cheap coverage gaps are closed. Items that touch seat-lifecycle code wait for mission B (`feat/seat-lifecycle-resume`).
- **Invariants**: no contract surface changes. No new D row, no schema, refusal reason, refusal code, alert text or stored shape changes. `deadline_too_far` stays frozen. D108 stays the last row of the freeze table.
- **Boundary**: the B-dependent work (items 18, 23 and the recheck of known limits 1, 2, 3 and 8) is a separate final work package that starts only after B merges into `main`. Everything else may start now.

## Lead rulings (2026-12-22)

- **Fix**: item 4 (a non-extending renewal returns the current wait uncharged); item 5 (a replay of a saved declaration rechecks authority only, not subject state or the awaited state); item 24 (the refusal command is chosen by `reason == "deadline_too_far"`); item 27 (remove the test-only `membership.Service.Current` unless an interface needs it).
- **Doc fixes**: items 14 and 15.
- **Coverage, if cheap**: items 17, 19, 20, 21.
- **Known-limit doc lines**: items 6, 7, 13.
- **After mission B**: items 23 and 18, and a recheck of known limits 1, 2, 3 and 8, then documenting them.
- **Close**: items 9, 10, 11, 12, 16, 22, 25, 26, 28 and the design notes (29-31).
- **Contract**: no new D row. Item 4 gets a dated clause appended inside D108; the lead sees its exact text before it is committed. Item 5 needs at most a note.
- **Vehicle**: full mission. Fable 5.2 implements; Codex gpt-6.2-astra reviews WPs at high; the plan and post-merge reviews are Codex at xhigh.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A renewal that does not extend costs nothing (Priority: P1)

A member renews its wait with the deadline it already has, or an earlier one, for example because it re-ran a command. The bus answers with the wait as it is. The member's only renewal is still available.

**Why this priority**: today the member loses its one renewal to a no-op and must go to the operator for a real extension.

**Independent Test**: declare a wait, renew it to its current deadline, then renew it to a later deadline within the cap. Both succeed; the wait shows one renewal after the second call only.

**Acceptance Scenarios**:

1. **Given** an open wait with no renewals, **When** its member renews it to the same deadline, **Then** the answer is success with the wait unchanged (`renewals: 0`, same deadline).
2. **Given** an open wait with no renewals, **When** its member renews it to an earlier future deadline, **Then** the answer is success with the wait unchanged.
3. **Given** a wait whose renewal budget is spent, **When** its member renews it to a deadline at or before the current one, **Then** the answer is success with the wait unchanged, not `renewal_limit`.
4. **Given** the same wait, **When** its member renews it to a later deadline, **Then** the existing rules apply unchanged (charge, cap, `renewal_limit`).

---

### User Story 2 - A lost reply to a declaration can be retried after the subject ends (Priority: P1)

A member declares a wait, loses the reply, and the subject ends (a commitment is kept, a request closes) before the member retries with the same retry key. The member still holds the authority it declared with. The retry returns the saved receipt.

**Why this priority**: today the retry gets `state_conflict`, so a client cannot settle a write that succeeded. D108 point (3) and the code comment say a replay rechecks authority alone.

**Independent Test**: declare on a commitment, keep the commitment, replay the declaration with the same key and body. Expect the saved receipt.

**Acceptance Scenarios**:

1. **Given** a saved declaration on a commitment that has since been kept, **When** its owner replays it, **Then** the saved receipt is returned.
2. **Given** a saved declaration whose awaited commitment or request has since ended, **When** its declarer replays it, **Then** the saved receipt is returned.
3. **Given** a saved declaration, **When** a caller who has lost the authority replays it (no longer a member, or no longer the owner or lead), **Then** it is refused as today.
4. *(Added 2026-12-22, lead ruling option A.)* **Given** a saved declaration on a request subject whose lease has moved to another holder, **When** the old holder replays it, **Then** it is refused `state_conflict` (the lease is authority; frozen step `waits.json` ~:3571), and the new holder's waits, hold and lease are unchanged.
5. *(Added 2026-12-22.)* **Given** a saved declaration on a commitment the owner has since kept or withdrawn, **When** the owner replays it, **Then** the saved receipt is returned.

---

### User Story 3 - Docs say what the bus does (Priority: P2)

An agent or operator reading the help or `docs/collaboration.md` learns that re-running a relative-deadline command with the same retry key is refused and that `--attempt` is the way to retry it; sees a session-scoped `event report` example; and finds the known limits of waits stated.

**Why this priority**: wrong or missing docs cost agents refused calls, but no state is at risk.

**Independent Test**: read the help of the wait commands and the waits section of `docs/collaboration.md`.

**Acceptance Scenarios**:

1. **Given** the help for a wait command with a relative deadline, **When** a reader looks for retry guidance, **Then** one line says that a same-key rerun gets `retry_key_reused` and `--attempt` retries the original.
2. **Given** `docs/collaboration.md`, **When** a reader sees the `event report` example, **Then** it carries `--conversation C`.
3. **Given** the waits limits paragraph, **When** a reader looks for known limits, **Then** items 6, 7 and 13 are each stated in one line.

---

### User Story 4 - Coverage pins the remaining branches (Priority: P3)

A maintainer changing waits code gets a failing vector or test when they break the assignee read of an ended request, the seat clause of the roster `Waiting` fact, the cross-project roster boundary, an operator declaration on a request, a stale session's renew or clear, a departed session's `not_member`, or the session scoping of a skill file.

**Why this priority**: the branches work today; the steps only guard against regressions.

**Independent Test**: each new step or test fails against a mutant of the branch it covers.

**Acceptance Scenarios**:

1. **Given** a mutant of a covered branch, **When** the suite runs, **Then** the new step or test fails.

---

### User Story 5 - Lean cleanups (Priority: P3)

The renew refusal path decides its command by the refusal reason, not by the Go type of the refusal data. An unused membership method is gone. After B merges, `Requests.Holder` no longer returns a seat nobody reads.

**Why this priority**: small maintenance wins with no behaviour change.

**Independent Test**: the existing renew refusal steps still pass; the build has no `membership.Service.Current`.

**Acceptance Scenarios**:

1. **Given** a session renew refused `deadline_too_far` for a future deadline, **When** budget remains, **Then** the command is unchanged from main.

### Edge Cases

- A renewal to a deadline in the past keeps `deadline_too_far` with a null command (D108 point 9), whatever the current deadline.
- A session renewal to a deadline past the session cap but at or before a current deadline that the operator set returns the current wait; it is not refused for the cap.
- The deadline comparison uses the precision the stored deadline has (milliseconds), so a request that differs only below a millisecond counts as equal.
- An operator renewal is unchanged: the operator may still set any future deadline, earlier or later, and is never charged.
- A replay whose caller left the project, or lost the owner or lead role, is refused as a fresh declaration would be for authority.
- Collaboration docs name operator commands without `--conversation` on purpose (`wait list --kind operator`); the scoping test must not flag those.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Non-extending renewal is free (item 4) | As a member, I want a session `wait.renew` whose valid, future deadline is at or before the wait's current deadline to return the current wait unchanged and uncharged, whatever the budget, so that a no-op never spends my only renewal. *(Amended 2026-12-22, post-plan review finding 2: only a fresh, authorized renewal of an open wait; the check runs after the open-wait check, so cleared, expired, met and failed waits keep their refusals; a renewal can no longer shorten a wait, `wait.clear` ends one early.)* | High | Open | [build] | no — a vector step on main `063f615a` shows `renewals: 1` and fails |
| FR-002 | Replay rechecks authority only (item 5) | As a member retrying a lost reply, I want a replayed `wait.declare` to recheck only my authority (membership, project, and owner-or-lead for a commitment subject), not the subject's state, its lease, or whether the awaited event ended, so that I get my saved receipt. **Amended 2026-12-22 (post-plan review finding 1, lead ruling option A):** the caller's lease on a request subject is authority and IS still rechecked; only a commitment subject's state and the awaited event's end are skipped. See Assumptions. | High | Open | [build] | no — a vector step on main (owner replays after keep or withdraw) returns `state_conflict` and fails |
| FR-003 | Command chosen by reason (item 24) | As a maintainer, I want the session renew refusal command chosen by the refusal reason `deadline_too_far`, not by the Go type of its data, so that a new refusal with map data cannot pick up the wrong command. | Medium | Open | [ratchet] | yes — refactor; paired with the existing renew-at-`latest_deadline` and past-deadline steps on the same fixture, plus a unit test where a non-`deadline_too_far` refusal carries map data |
| FR-004 | Remove test-only `Current` (item 27) | As a maintainer, I want `membership.Service.Current` removed and its test moved to `EffectiveStanding`, provided no interface requires it, so that no production method exists only for tests. | Low | Open | [build] | no — the method's absence is checked by build and search |
| FR-005 | Retry-key doc line (item 14) | As an agent, I want one line in the wait command help and in `docs/collaboration.md` saying that a rerun with the same retry key gets `retry_key_reused` and `--attempt` retries the original, so that I retry correctly. | Medium | Open | [build] | no — the line is absent on main |
| FR-006 | Scoped `event report` example (item 15) | As an agent, I want the `event report` example in `docs/collaboration.md` to carry `--conversation C`, so that the example is a command that works for a session. | Medium | Open | [build] | no — main shows the bare form |
| FR-007 | Known-limit lines (items 6, 7, 13) | As a reader, I want one line each in the waits limits paragraph for: a late report or renewal landing between the deadline and the next sweep wins, and `wait.list` does not renew a lease (6); with several assignees the first close decides a request wait (7); a conversation ref starting with `--` breaks a generated command, and `--conversation=<ref>` avoids it (13). | Low | Open | [build] | no — the lines are absent on main |
| FR-008 | Assignee vector step (item 17, if cheap) | As a maintainer, I want a vector step for the assignee branch of the ended-request read, so that its command is pinned by the contract suite. | Low | Open | [build] | no — must fail against a mutant of the assignee branch |
| FR-009 | Roster seat and cross-project steps (item 19, if cheap) | As a maintainer, I want a vector step that pins `declared_by.seat` in the roster `Waiting` fact with a seated lead, and a cross-project assertion in `roster-waits`. | Low | Open | [build] | no — each must fail against a mutant of its clause |
| FR-010 | Missing wait steps (item 20, if cheap) | As a maintainer, I want vector steps for an operator declare on a request, a successful renew and clear by a stale session, and `not_member` for a departed session, operator declare first. *(2026-12-22, post-plan review finding 3: the operator declare on a request already exists, `waits.json` ~:829, and is credited; only the stale and departed steps remain.)* | Low | Open | [build] | no — each must fail against a mutant of its branch |
| FR-011 | Scoping test reads every skill file (item 21, if cheap) | As a maintainer, I want the session-scoping test to check every agent skill file (`shared.md`, `claude.md`, `codex.md`) and the session examples in `docs/collaboration.md`, case-insensitively, with documented operator forms exempt. | Low | Open | [build] | no — must fail on main's bare `event report` example in `docs/collaboration.md` before FR-006 lands |
| FR-012 | D108 clause for item 4 | As the lead, I want a dated clause appended inside the D108 row describing FR-001, and at most a note for FR-002, with the exact text shown to me before it is committed, so that the contract records the behaviour. | High | Open | [build] | no — the clause is absent on main |
| FR-013 | `Requests.Holder` drops the seat (item 23, after B) | As a maintainer, I want `Requests.Holder` to stop returning a seat no caller reads, after B merges. | Low | Open | [build] | no — the signature change is checked by build |
| FR-014 | Holder-is-live-lead step (item 18, after B, if cheap) | As a maintainer, I want a vector step showing that the holder copy of a wait-raised alert is suppressed when the holder is the live lead. | Low | Open | [build] | no — must fail against a mutant of the suppression |
| FR-015 | Recheck and document limits 1, 2, 3, 8 (after B) | As a reader, I want known limits 1 (inactive timer after a policy change), 2 (retained inactive alert during a hold), 3 (seatless re-begin) and 8 (budget across re-leases) rechecked against main after B, then each stated in one line, or recorded as made moot by B. | Low | Open | [build] | no — the lines or the moot record are absent on main |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Suites green with CI flags | `go vet ./...` and `go test ./...` pass; the `-tags contractclock` package tests pass; the vector gate built with `-tags contractclock` passes with `--logical-time --select all-ci --require-zero-gaps` on every contract package CI gates (0 failures, 0 gaps). *(Added 2026-12-22, post-plan review finding 4: this includes the slice-5 vector gate and the slice-6 vector gate exactly as CI runs them, `.github/workflows/ci.yml` ~:521 and ~:608.)* | Reliability | High | Open |
| NFR-002 | Fail first | Each of FR-001 and FR-002 has at least one vector step that fails on main `063f615a` and passes on the branch, recorded with the failing output. | Reliability | High | Open |
| NFR-003 | Mutants killed | For FR-001, FR-002 and FR-003, every listed mutant of the changed condition (at least 2 per FR) is killed by the suite. | Reliability | High | Open |
| NFR-004 | Size caps by measured delta | A size cap in `internal/buildgate/gates_test.go` is raised only by the measured delta of this mission (0 lines of slack added), with a dated comment; the repo total is reported at each WP and at the end. | Maintainability | Medium | Open |
| NFR-005 | No surface change | 0 changes to schemas, refusal reasons or codes, alert strings, stored shapes or frozen vector IDs; 0 new D rows. | Compatibility | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | D108 only | No new D row. The item 4 clause is appended, dated, inside D108; D108 stays the last row; nothing is renumbered. | Contract | High | Open |
| C-002 | Lead sees the clause first | The exact D108 clause text goes to the lead before the commit that contains it. | Process | High | Open |
| C-003 | `deadline_too_far` frozen | No `deadline_past` reason; `deadline_too_far` keeps its data. | Contract | High | Open |
| C-004 | B dependency | FR-013, FR-014 and FR-015 are in one final WP that starts only after `feat/seat-lifecycle-resume` merges into `main`; nothing else depends on B. | Process | High | Open |
| C-005 | Operator renew unchanged | Operator renewals keep today's behaviour: any future deadline, no charge. | Contract | High | Open |
| C-006 | If cheap | A coverage item (FR-008 to FR-011, FR-014) is dropped, with a one-line reason in the mission record, if it needs a new vector setup, a harness change, or more than about 40 lines. | Process | Medium | Open |
| C-007 | Models | Fable 5.2 implements; Codex gpt-6.2-astra reviews each WP at high; the plan review and the post-merge review are Codex at xhigh. Record the models used. | Process | High | Open |

### Key Entities

- **Wait**: a declared hold on a subject (a begun request or an active commitment) until an awaited event or a deadline; carries `deadline` and `renewals`.
- **Renewal budget**: the member's allowance of one renewal per subject and awaited event; only the operator extends past it.
- **Saved declaration**: the stored result of a keyed `wait.declare`, returned on a replay with the same retry key.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A member can renew a wait to its current or an earlier deadline any number of times and still make one real extension afterwards. — [build] · no-op passable: no
- **SC-002**: 100% of authorized replays of a saved declaration return the saved receipt after the subject or awaited event ends. — [build] · no-op passable: no
- **SC-003**: The contract package and the code freeze show 0 new D rows and 0 surface changes after the mission. — [ratchet] · no-op passable: yes — paired with SC-001 and SC-002 on the same vectors
- **SC-004**: Each kept coverage item has a step that fails against its mutant; each dropped one has a recorded reason. — [build] · no-op passable: no

## Assumptions

- **Item 4 scope.** The rule applies to session renewals only; operator renewals are unchanged (triage: "if member && request deadline <= w.Deadline"). It applies whether or not the budget is spent, because the ruling makes a non-extending renewal uncharged without condition. Order: format, then "in the future" (past keeps `deadline_too_far`, D108 point 9), then the non-extending check, then the existing budget and cap rules. The lead sees this in the D108 clause before it lands (C-002).
- **Item 5 authority.** Authority on replay means the caller is a member of the project (D97 standing rules unchanged), the subject is in the caller's project, and, for a commitment subject declared by a session, the caller is its owner or the current lead. The request lease, the commitment's `active` state and the awaited event's end are subject or awaited state, so a replay skips them. This matches D108 point (3) and the comment at `internal/manager/waits.go` ~:256.
- **Item 4, amended 2026-12-22** (post-plan review finding 2, lead ruling 2): the rule is limited to a fresh, authorized session renewal of an open wait, checked after the open-wait check. It qualifies D108 point (5): before, an accepted renewal could shorten the wait and spend the allowance. The two existing steps that resend the current deadline with the budget spent (`wait-end.json` ~:519 and ~:887) change: one becomes the 200 no-op case, the other gets a later deadline so it still checks the shared budget.
- **Item 5, amended 2026-12-22** (post-plan review finding 1, lead ruling option A; supersedes the lease part of the reading above): a replay keeps the lease recheck on a request subject, because the lease is authority (frozen step `waits.json` ~:3571, slice-1 `surfaces.md` ~:1715). The fix covers only a commitment subject's state (an owner or lead retrying after keep or withdraw) and an awaited event that has ended.
- **Item 15**: the operator/admin half is already clean on main, so only the `event report` example changes.
- **Item 27**: no interface in the repo declares `Current(tx, sessionID) (bool, error)` on main `063f615a`; the implementer rechecks before deleting.

## Out of Scope

- **Item 9** (dependency check after cap check): already resolved on main; the subject and ended-awaited checks run before the deadline and cap.
- **Item 10** (`deadline_too_far` overloaded): `deadline_too_far` stays frozen and no `deadline_past` row is added; no caller harm was found.
- **Item 11** (no operator command on request subjects): needs a new by-id read, a contract change not worth making.
- **Item 12** (alert wording): the strings are frozen in `surfaces.md`; the pre-upgrade fallback is a one-time migration case.
- **Item 16** (sub-millisecond deadlines): the stored hold stays within the cap; rare.
- **Item 22** (roster double compute and scans): premature optimisation; wait counts are tiny.
- **Item 25** (duplicated 512-byte check; `Holder` project re-check): the migrate copy is frozen by design and the re-check is cheap.
- **Item 26** (operator commitment read rescans): the operator path is rare.
- **Item 28** (inline command builders): no rule requires the move.
- **Items 29-31** (design notes): recorded decisions, no action.
- The operator/admin half of item 15: already clean on main.
- The per-subject hold cap question: tracked separately in #295.
