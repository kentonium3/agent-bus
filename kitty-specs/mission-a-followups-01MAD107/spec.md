# Mission Specification: Mission A follow-ups

**Mission Branch**: `kitty/mission-mission-a-followups-01MAD107` (target `feat/mission-a-followups`)
**Created**: 2026-12-21
**Status**: Draft
**Input**: Lead assignment m-gxfnb7op5mzm1vkel0q6b3nwg5 (2026-12-21) and the lead's confirmation of the intent m-y6ms5w5y9qpddn1pys8d8nnpds (2026-12-21). Amended 2026-12-21 by the lead's ruling m-a3qrkf5b0k15govxf6j6o92ueq: a replayed saved receipt resumes the seat instead of asking for an acknowledgement. Source issues: agent-bus#247, agent-bus#248 and agent-bus#246, all P3, left after mission seat-lifecycle-defects-01MAAT2P.

## Intent Summary

- **Primary actor**: a seat (an agent session) that reads an instruction from the bus and runs the command it names. For the third fix, the maintainer who reads a red Windows check.
- **Trigger**: a listener restarts on a waiting receipt saved before an upgrade; a session with changed instructions reads its inbox; the Windows check runs on a slow machine.
- **Desired outcome**: the waiting seat resumes with no manual step, the warning's command works once its placeholders are filled in, and the wake test fails only for a real defect.
- **Invariant**: the seat only ever acknowledges a digest that a current read presented to it. Nothing acknowledges on the seat's behalf.
- **Boundary**: the listener's handling of one saved reply, one fixed text, and test timing. The digest formula, the saved receipt format, the server's checks and the wake poller do not change.

Row numbers: the issues cite D98 for the warning and D94 for the digest change. On `main` at `d5e63b37` the warning is frozen in row D99 and the digest change in row D95. This spec uses the rows on `main`.

**Text change across files** (withdrawn 2026-12-21, see Amendments): this mission was to replace the warning text `Run agent-bus session status to see which to inspect and acknowledge.` with `Run agent-bus session status --project <project> --conversation <conversation> to see which to inspect and acknowledge.` in every live copy. `occurrence_map.yaml` gives the rule for each kind of copy. Dated mission records keep the old text.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A seat upgraded while waiting resumes by itself (Priority: P1)

A seat was waiting to acknowledge changed instructions when its bus was upgraded. Its listener restarts and finds the saved waiting receipt. The listener continues into its ordinary refresh and rejoin, and the seat resumes the same session. If its acknowledgement is stale, the usual reminder tells it to read and acknowledge the current instructions.

**Why this priority**: today the listener exits and prints a command that is refused even when the instructions did not change. Since D97 the seat has nothing to acknowledge before it resumes.

**Independent Test**: restart a listener on a saved waiting receipt whose digest differs from the current one, and expect the original session to become live without any command being run.

**Acceptance Scenarios**:

1. **Given** a saved waiting receipt with an outdated digest, **When** the listener starts, **Then** it resumes the original session without exiting and without printing or sending the saved digest.
2. **Given** that resumed session, **When** its acknowledgement is stale, **Then** it stays stale and the ordinary reminder appears.
3. **Given** a bus that still answers the fresh rejoin with a wait, **When** the listener receives that live reply, **Then** it shows today's live waiting notice with the digest from that reply.

---

### User Story 2 - The stale-instructions warning names a command that shows what is stale (Priority: P2, withdrawn)

**Withdrawn 2026-12-21**: moved to another mission; see Amendments. The story is kept for the record.

A session whose instructions changed sees a warning on its next read. The warning names the status command with the project and conversation options, and running it lists the stale scopes.

**Why this priority**: the command as printed now selects a different kind of caller and leaves out the list the warning promises. The installed skill already shows the working form.

**Independent Test**: take the command from the warning, fill in the two placeholders and run it as a stale session; expect the stale scopes in the reply.

**Acceptance Scenarios**:

1. **Given** a session with a stale acknowledgement, **When** it makes a successful read, **Then** the warning shows the status command with both options.
2. **Given** that command with its placeholders filled in, **When** the stale session runs it, **Then** the reply lists each stale scope.

---

### User Story 3 - The cold-start wake test stops failing by chance (Priority: P2)

A maintainer sees a red wake test on Windows only when wake behaviour is wrong, not when the machine was slow.

**Why this priority**: a chance failure costs a re-run and teaches people to ignore the check.

**Independent Test**: compute the scheduled margin from the numbers in the vector (0 seconds before, 6 seconds after, with two failures already used up), then run the new vector with 4 seconds of extra delay before its negative assertion; expect it to pass.

**Acceptance Scenarios**:

1. **Given** a newly bound listener whose preference reads fail, **When** a direct message arrives, **Then** no hint appears while the failures last, with several seconds to spare before the assertion.
2. **Given** the same message, **When** the preference reads recover, **Then** the listener hints that same delivery.

### Edge Cases

- The listener stops between settling the saved receipt and rejoining: the next start rejoins with the same pending credential, as a manual restart does today.
- The resume needs an operator's approval: the listener waits for it as it does for any fresh rejoin (unchanged).
- The instructions really changed between the saved receipt and the restart: the seat resumes with a stale acknowledgement and is reminded of the new text. The saved text is never shown.
- The listener meets a live waiting reply, not a saved one: its notice is unchanged, because that digest was just computed.
- (Withdrawn 2026-12-21 with agent-bus#248.) A client and a bus from different builds meet different warning texts: the client rejects the whole reply, because it checks each warning's text against its own copy. This is the project's existing same-release rule. The rollout note says so; this mission does not relax it.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | A replayed saved wait resumes the session | As a seat whose listener replays a saved waiting receipt, I want the listener to continue into its ordinary refresh and rejoin so that I resume my original session with no exit and no manual step. | High | Open | [build] | no |
| FR-002 | Saved digest is never offered for acknowledgement | As a seat, I want no printed or notified acknowledge command, and no notification metadata, built from a saved digest so that I am not sent to a refusal. | High | Open | [build] | no |
| FR-003 | Resuming approves nothing | As the operator, I want a resume never to record an acknowledgement, and an acknowledged digest that differs from the current one to stay stale with the ordinary reminder, so that nobody is recorded as having read instructions they did not read. | High | Open | [ratchet] | yes — paired with FR-001 on the same fixture as the positive control |
| FR-004 | Live waiting notice unchanged | As a seat whose listener receives a live waiting reply, I want the notice and acknowledge command I get today. | Medium | Open | [ratchet] | yes — paired with FR-001 on the same fixture as the positive control |
| FR-007 | Decision row records the frozen changes | As a contract reader, I want one numbered decision row that records the resume rule and the test's new numbers. | Medium | Open | [build] | no |
| FR-008 | Wake test tolerates a slow machine | As a maintainer, I want the test's negative assertion to run well before the earliest possible hint so that a slow machine cannot fail it. | High | Open | [build] | no |
| FR-009 | Wake test still proves both halves | As a maintainer, I want the test to keep proving that no hint appears while preference reads fail and that the same delivery is hinted afterwards. | High | Open | [ratchet] | yes — the final positive assertion on the same delivery is the positive control |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Timing margin | At least 6 seconds separate the scheduled negative assertion from the earliest scheduled hint, against 0 to 2 seconds today, including the case of one extra preference read before the send. | Reliability | High | Open |
| NFR-002 | Test cost | The changed test takes at most 15 seconds longer than today. | Performance | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Only the saved-wait path changes | No change to the server's digest check, the digest formula, the saved receipt format, the live waiting notice or the wake poller. | Technical | High | Open |
| C-002 | No new test machinery | The wake test changes only by its own numbers; no new harness action or assertion kind. | Technical | High | Open |
| C-004 | Row number at PR time | The decision row takes the next free number when the PR opens; agent-bus PR #243 is expected to take D104. | Process | Medium | Open |
| C-005 | Fail first | Each fix has a check that fails before the change and passes after it. | Process | High | Open |
| C-006 | Independent review | The reviewer runs on a different model from the implementer. The models used are recorded. | Process | High | Open |
| C-007 | Small fixes | Review findings are folded in only when likely, or when they concern data loss or security, over at most two review rounds. | Process | Medium | Open |

### Key Entities

- **Saved waiting receipt**: the listener's stored reply saying a seat must acknowledge instructions before it can resume. It carries the digest that was current when it was saved.
- **Current digest**: the digest the bus computes now for the seat's role instructions; the only one it accepts.
- **Stale-instructions warning**: the fixed-text warning on a successful read by a session with an outdated acknowledgement.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A seat with an outdated saved waiting receipt resumes its original session after 1 listener start, with 0 manual commands and 0 refusals that end the listener or reach the seat. — [build] · no-op passable: no
- **SC-003**: The scheduled margin before the earliest hint is at least 6 seconds (0 to 2 seconds today), and the new test passes with 4 seconds of added delay before the negative assertion. — [build] · no-op passable: no

## Assumptions

- Measured 2026-12-21 at `d5e63b37`: in this state the bus refuses the saved digest with `choice_required`, and the read command that refusal offers resumes the session without presenting a digest (research R-01).
- The flake is a race in the test. Adding 4 seconds before the negative assertion reproduces the CI failure message locally (research R-03). The Windows failure itself was not re-run.
- Out of scope: any change to how old clients or already-saved receipts are migrated.

## Amendments

- **2026-12-21, lead ruling (m-z034cd3iyiuf79fvqgpumhjeag): agent-bus#248, the warning text, leaves this mission.** It moves to the "D6 foundations" mission, where each stale warning carries its own exact command. That replaces the text this mission would have changed, and changing frozen text twice is wasted work. agent-bus#246 and agent-bus#247 stay, and the decision row covers those two. agent-bus#248 stays open for that mission to close. No code for it was written here. The rows below were moved out of their tables because Spec Kitty treats every row there as in scope. Their IDs are kept for traceability and are not reused:
  - Withdrawn, was FR-005 ("Warning names the complete status command"): As a stale session, I want the warning to show the status command with its project and conversation options so that running it lists what is stale.
  - Withdrawn, was FR-006 ("Every copy of the warning text agrees"): As a contract reader, I want the catalogue, schemas, tool descriptions, vectors and pins to carry the same text so that the frozen package matches the product.
  - Withdrawn, was C-003 ("Fixed text"): The warning stays one fixed catalogue text that spells the options out literally as `--project <project> --conversation <conversation>`. Its code, and when it appears, do not change.
  - Withdrawn, was SC-002: The command in the warning, with its two placeholders filled in, lists 100% of the session's stale scopes.
  - Withdrawn, was SC-004: 0 copies of the old warning text remain in the contract package or the product, apart from dated history.
