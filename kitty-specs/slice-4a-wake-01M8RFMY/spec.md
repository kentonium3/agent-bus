# Mission Specification: Slice 4a: wake channel, preferences and continuity

**Mission Branch**: `kitty/mission-slice-4a-wake-01M8RFMY` (target `feat/slice-4a-wake`, then one PR to `main`)
**Created**: 2026-12-01
**Status**: Draft
**Input**: The slice-plan Slice 4, split into 4a, 4b and 4c by lead ruling on 2026-12-01 (D1–D6). 4a covers the wake channel without seats. Its inputs are agent-bus #51 (re-scoped to automatic continuity), #56, #65's cold-approval note, and the lead rulings of 09:33–09:34Z on wake preferences and MCP tools. Kent may override. Seats, `start`, `session stop`, the hosted backend, the Codex adapter and `review run` are 4b and 4c.

## Intent Summary

1. **Automatic continuity resume (#51).** Today, when a gone session meets a policy change, attach presents the policy and exits with a command to run. Instead it stays up:
   - it presents the policy once, deduplicated, and waits for the acknowledgement;
   - it polls scoped continuity joins with the old bearer, the same candidate hash and a fresh key per poll;
   - it promotes and binds only on a verified `joined` for the original membership.
   The manual command stays valid.
2. **No shadowed scoped entry (#56).** The menu poll must not hide a newer scoped pending entry, which costs an extra `choice_required` round trip today.
3. **Cold approval wait (#65).** While awaiting approval with no cached policy, wake polls at a bounded interval derived from the intent's remaining lifetime, not the fixed 30 s. A short-lived intent must not expire before approval is noticed.
4. **Wake preferences.** `wake.configure`, a server-side membership write, stores three per-session preferences: `conduct` (`silent`, `headlines` or `commentary`), `wake` (`on` or `off`) and `wake_group_progress` (`true` or `false`).
   - Defaults are `headlines`, `on` and `true` (Kent, 2026-11-12, local-agent-bus #221).
   - On a re-declare, an omitted preference keeps its stored value.
   - Wake honours `wake` and `wake_group_progress` when deciding whether to notify. `conduct` is stored and surfaced to the agent, with no gating.
   - `wake.status` and the `wake.configure` result show `wakes_for`, and attach prints it once on stderr at readiness. The frozen join and acknowledge responses are unchanged.
   - On a transient `wake.status` failure, wake decides with the last-known preferences for the bound session. With none cached, it fails closed.
   - `wake.status` reads the preferences together with the wake channel's presence and readiness.
5. **MCP tools.** The wake channel exposes the agent-facing bus operations as MCP tools. Each returns the one envelope, with `isError` set exactly when the envelope status is not `ok` (so `unchanged` is not an error).
   - Tool names are the operation names with underscores, and the schema records the mapping.
   - An MCP write is the same request as the CLI's: the same retry-key rules, grants and gates. The tool layer adds no authority.
   - `governance_acknowledge` serves **enrollment only**: the caller supplies the `channel_nonce` from the notification, and only the channel's current presentation is accepted.
   - **Deliberate 4a limit:** continuity acknowledgement stays CLI-only. Attach shows the exact command and resumes automatically once it succeeds.
   - There are no operator tools.
6. **Contract.** A new live package, `docs/design/slice-4a-contracts`, is based on slice-1 as slice-5 is. The parked `slice-4-contracts` stays deferred for 4b. Every change is recorded in freeze row D51, and the pins are regenerated. (Renumbered from D43 when main 70f0305, with 6a's D43–D50, was merged; lead ruling 2026-12-01 15:13Z.) The format-3 session definition is widened with no format bump (lead ruling D-1).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A gone session resumes without a restart (Priority: P1)

1. **Given** a gone session whose policy changed, **When** attach meets it, **Then**:
   - attach shows the new policy once;
   - after the agent acknowledges continuity through the CLI-only command, attach rejoins as the original session and reaches `wake_readiness=ready`, with no exit and no restart.
2. **Given** the acknowledgement never comes, **Then** attach keeps waiting within its bounds, and the manual command still works.

### User Story 2 - Preferences decide what wakes me (Priority: P1)

1. **Given** the defaults, **When** a worker sends progress to `role:lead`, **Then** the lead's wake channel notifies.
2. **Given** `wake_group_progress=false`, **Then** group progress does not notify, but group question, request and blocker still do.
3. **Given** `wake=off`, **Then** nothing notifies, and reads still work. A transient preference-read failure keeps the last-known setting.
4. **Given** a re-declare that omits a preference, **Then** that preference keeps its stored value.

### User Story 3 - The agent works through MCP tools (Priority: P1)

1. **Given** a ready wake channel, **When** the agent calls `message_send`, **Then** the bus records the same request the CLI would make, with the same retry key semantics, and the tool returns the envelope.
2. **Given** a tool call the caller's grants refuse, **Then** the envelope carries the refusal and `isError` is true.
3. **Given** `governance_acknowledge` with a digest not presented on this channel, **Then** it is refused.

### User Story 4 - Waiting does not waste time (Priority: P2)

1. **Given** a short intent lifetime and a cold cache, **When** the operator approves shortly after, **Then** wake notices before the intent expires.
2. **Given** the #56 race, **Then** the next poll uses the newest scoped entry and gets no extra `choice_required`.

### Edge Cases

- An operator-set preference versus a session's later declaration. In the Python system an operator's `conduct` or `wake` wins; the plan review decides precedence for this server.
- MCP tool calls arriving while attach is waiting for continuity.
- A replayed tool write whose key matches an earlier CLI write.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Automatic continuity | As an agent, I want attach to stay up through a policy change on continuity, and to rejoin after the acknowledgement as the original session. | High | Open | [build] | no: real-server acceptance extending #73's test |
| FR-002 | Scoped entry wins | As the CLI, I want the menu poll never to shadow a newer scoped pending entry. | Medium | Open | [build] | no: a test reproducing #56's sequence |
| FR-003 | Cold-wait polling | As an agent, I want the approval wait to poll at a bounded interval derived from the intent's remaining lifetime when no policy is cached. | Medium | Open | [build] | no: a cold-cache short-lifetime acceptance case |
| FR-004 | Wake preferences | As a session, I want `wake.configure` to store conduct, wake and wake_group_progress, with the defaults above and keep-on-omit. | High | Open | [build] | no: vectors |
| FR-005 | Notify honours preferences | As a session, I want wake to notify according to `wake` and `wake_group_progress`, and to show `wakes_for`. | High | Open | [build] | no: a vector or Go test per case |
| FR-006 | wake.status | As a session (and the operator or the current lead for a project), I want `wake.status` to report preferences, presence and readiness. | Medium | Open | [build] | no: vectors |
| FR-007 | MCP tools | As an agent, I want the agent-facing operations as MCP tools that return the envelope, with the same request, retry and grant semantics as the CLI. | High | Open | [build] | no: tests that compare tool and CLI requests byte for byte, and refusal cases |
| FR-008 | Acknowledge only what was shown | As the bus, I want `governance_acknowledge` over MCP refused for a digest not presented on that channel. | High | Open | [build] | no: a test |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Size gates | Estimated after the plan review, reported, never squeezed. cli is at 4,206 of 4,250, so the MCP tools live in wake and reuse the cli client. | Maintainability | High | Open |
| NFR-002 | Gates green | `go test ./...`, vet on 3 OS, hygiene, validate (slices 1, 4 and 5), both vectorgates with the format-2 `--secondary-bin`, freeze pins, and PR CI on 3 OS. | Quality | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No new authority | The MCP layer adds no authority: there are no operator tools, and every write goes through the CLI request path. | Security | High | Open |
| C-002 | Contract recorded | The new slice-4a-contracts package and freeze row D51 (D43 before the 6a integration), with regenerated pins. The parked slice-4 package stays deferred. | Process | High | Open |
| C-003 | Agent safety | Codex runs sandboxed to the git dirs and runs no Spec Kitty commands. | Security | High | Open |
| C-004 | No seats | Seats, `start`, `session.stop`, backends and `review run` stay out (4b and 4c). | Scope | High | Open |

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A gone session meeting a policy change resumes with one acknowledgement and no restart. [build] · no-op passable: no
- **SC-002**: A lead with default preferences is woken by its workers' progress, and `wake=off` wakes nothing. [build] · no-op passable: no
- **SC-003**: Every agent-facing operation is usable as an MCP tool with identical bus effects to the CLI. [build] · no-op passable: no
