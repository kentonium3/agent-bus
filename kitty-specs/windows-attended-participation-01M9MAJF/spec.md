# Mission Specification · Windows attended participation and enroll advance

**Mission Branch**: `kitty/mission-windows-attended-participation-01M9MAJF` → `feat/windows-attended-participation`
**Created**: 2026-12-12
**Status**: Draft
**Input**: Lead order 2026-12-12 05:10Z (request discussion-6b103f5f): "Run it as a full spec-kitty mission in agent-bus: you write the spec from your brief (brief-intake; Kent's intent is Windows parity for cutover, driven continuously, so treat discovery as minimized and record that)". The brief is worker A's Windows lifecycle brief (2026-12-12). Codex gpt-6.1-sol drafted it and a Claude Opus 5.5 reviewer corrected it, all read-only against main 98388b5. The lead's rulings in the same order are folded in below.

## Intent Summary

*Discovery was minimized on the lead's explicit instruction, relaying Kent's 2026-12-12 ruling: "Go, driven continuously until cutover-ready". The brief and the lead's rulings in the input order stand as the confirmed intent. No interview Decision Moments were opened.*

Kent has decided to cut over from the Python bus to the Go bus. Office3, the Windows machine, runs the lead, and the team also needs a Windows worker. Today the Go bus can manage a Claude session only on Linux and macOS, because its managed launcher refuses every other platform.

The Python bus does not manage Windows sessions either. Instead:
- the operator runs Claude in the foreground;
- a wake channel attaches it to the bus;
- restarting means exiting Claude and running a printed resume line.

The Go bus already has the same operator-run path, and it has no platform gate:
- `install configure --wake-config` writes the per-conversation wake configuration;
- `agent-bus attach --conversation C`, with no launch ID, joins and wakes the conversation.

So the smallest change is not a Windows launcher. This mission:
1. **Proves and hardens the existing attended path on Windows.** It keeps the wake and MCP configuration files private to their owner, and fixes whatever Windows breakage the proof turns up.
2. **Adds a print-launch command**, the Go equivalent of Python's `restart --print`. It prints the exact PowerShell line that starts a new conversation, or resumes a named one, with the wake configuration loaded.
3. **Adds `enroll advance`**, one resumable command an agent runs to join a project, acknowledge its instructions and reach readiness. It replaces the separate join, inspect and acknowledge steps.

**Primary actor.** On a Windows machine, the operator starts Claude for the lead on Office3 or for a Windows worker. Inside that conversation, the agent enrols itself.

**Trigger.** A Windows participant is set up for the first time, or a conversation needs a restart.

**Desired outcome.**
- The lead and one Windows worker each join their project, acknowledge their instructions and receive wakes.
- Each completes correlated work with the other.
- Each survives an `/exit` and resume, with no second membership.

**Rules that always hold.**
- One join per conversation; `attach` owns every rejoin. `enroll advance` and `attach` share one first-join implementation, so either may start first (lead ruling 2026-12-12, restated 05:27Z when D-01 was resolved as D1; the earlier wording, "`enroll advance` runs before the first `attach`", was about one writer, not order).
- The lead role is taken only by explicit choice.
- An acknowledgement covers exactly the instructions that were shown.
- No bearer, proof or secret appears in printed output.

**Boundaries.**
- Attended participation only: a human starts Claude.
- No managed seats on Windows, no ConPTY, no Windows Terminal automation, no hosted Windows, and no managed Codex.
- Hat choice is cut. Office3 has a single bus hat (personal) for both the lead and the Office3 CLI worker (lead ruling, 2026-12-12).
- Native acceptance on Office3 is run by the lead after merge. The implementer makes no live host changes.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Start a Windows participant from a printed line (Priority: P1)

On Windows, the operator configures a conversation's wake file and runs the print-launch command. They paste the PowerShell line it prints, and Claude starts with the bus wake channel attached.

**Why this priority**: Without it, no Windows participant can take part in the Go bus at all.

**Independent Test**: Run print-launch against a test configuration and check two things. The printed line must start the provider with the right conversation, MCP configuration and channel arguments. On a Windows CI runner, a stand-in provider must receive those arguments exactly as printed.

**Acceptance Scenarios**:

1. **Given** a configured client and wake file, **When** the operator runs print-launch for a new conversation, **Then** it prints one PowerShell line that starts Claude with a fresh conversation reference and the wake configuration, and records no seat or reservation.
2. **Given** a workspace path containing a space and a `$`, **When** print-launch renders the line, **Then** PowerShell passes every argument to the provider literally.
3. **Given** any print-launch run, **When** its output is searched for the bearer, the registration secret or any proof, **Then** none appears. A positive control on the same fixture shows the search finds a planted value.

---

### User Story 2 - Enrol with one resumable command (Priority: P1)

Inside the new conversation, the agent runs `enroll advance`.
- It reports the next boundary, which is a project choice, a role choice, operator approval or instructions to acknowledge.
- The agent repeats the command with the chosen value or the shown digest until the result is ready.
- If the agent is interrupted, the next run resumes where it stopped.

**Why this priority**: This is how the lead and the worker become members. It replaces three separate commands that agents currently sequence by hand.

**Independent Test**: Use a contract-test controller with a project. Drive `enroll advance` through choice, approval wait, acknowledgement and readiness. Then kill it after the join write and rerun it.

**Acceptance Scenarios**:

1. **Given** a project with an open worker role, **When** the agent runs `enroll advance` with no role, **Then** it chooses worker and never lead.
2. **Given** instructions awaiting acknowledgement, **When** the agent repeats the command with the digest it was shown, **Then** it acknowledges exactly that digest. If the instructions changed in between, it shows them again instead.
3. **Given** a join written but its reply lost, **When** the agent reruns `enroll advance`, **Then** it resumes the pending join and creates no second membership.
4. **Given** a join awaiting operator approval, **When** the agent runs with `--wait 30`, **Then** it polls for at most 30 seconds, stops at the first new boundary, and never approves anything itself.

---

### User Story 3 - Restart without a second membership (Priority: P2)

The operator types `/exit` in Claude, then runs the printed resume line. The conversation reconnects to the bus and keeps its membership and wake.

**Why this priority**: Python's daily restart flow. Without it, every restart risks duplicate or orphaned membership.

**Independent Test**: The existing attach continuity test, `TestRestart`, extended only if Windows needs it.

**Acceptance Scenarios**:

1. **Given** an enrolled conversation, **When** the operator exits and runs the printed `--resume` line, **Then** attach reconnects the same session and creates no new membership.

---

### User Story 4 - Lead and worker stay separate on one machine (Priority: P2)

Office3 runs the lead and a CLI worker under the same Windows account and the same hat. Each keeps its own session, acknowledged digest and wake binding.

**Why this priority**: The lead's chosen deployment, with both roles under one hat on Office3.

**Independent Test**: Use a two-conversation fixture on one client configuration. Compare sessions in `wake status` and acknowledgements in `governance status` for each conversation, and deliver a wake to each, checking that only its own channel receives it.

**Acceptance Scenarios**:

1. **Given** two conversations enrolled as lead and worker on one configuration, **When** `wake status` and `governance status` are read for each and a wake is sent to each, **Then** they show distinct sessions and acknowledgements, and each wake reaches only its own conversation's channel.

### Edge Cases

- **Wake or MCP configuration file is too permissive, or is a reparse point:** refuse with an actionable diagnostic; never loosen protection.
- **Defender or another process holds a configuration file open during a write:** return a retryable diagnostic and leave existing state unchanged.
- **CRLF in a pasted line or in workspace metadata:** a known limitation; one line in the docs.
- **Instructions change between the time they are shown and the acknowledgement:** the acknowledgement refuses and the instructions are shown again.
- **`attach` started before `enroll advance` has written anything:** the normal print-launch case, since the printed line starts attach with Claude. Both share one first-join implementation and converge on the same join, in either order and when they overlap (D-01 = D1, 2026-12-12).
- **An explicit `--project` or `--role` that differs from the conversation's existing scope:** refused with `state_conflict` and the next command. It is never reported as success (added 2026-12-12, post-plan review F-05).
- **Agent lacks its conversation reference:** it reads the reference from the print-launch output or the attach channel. It never searches transcripts.

## Requirements *(mandatory)*

### Functional Requirements

`[S]` in the title marks a security or credential property.

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Attended path works on Windows | As the operator on Windows, I want `install configure --wake-config` and unseated `attach --conversation C` to work end to end with a foreground Claude: join, fresh readiness, wake delivery and a correlated reply. | High | Open | [ratchet] | no — a Windows CI run of the existing attach suite is the positive control; native proof is the lead's acceptance |
| FR-002 | Print-launch command | As the operator, I want a command that mints a new conversation reference, or reuses a named one, and prints the Claude new-conversation or resume line with the wake configuration. It writes no seat or reservation state. | High | Open | [build] | no — no such command exists today |
| FR-003 | Restart by resume line | As the operator, I want the printed resume line, run after `/exit`, to reconnect the same conversation with attach continuity and no competing membership. | High | Open | [folded] | no — folded into FR-002 for the line and owned by the existing `TestRestart` for continuity |
| FR-004 | [S] PowerShell-literal rendering | As the operator, I want printed lines rendered for PowerShell so that every argument, including spaces and `$`, `;`, `` ` `` and quotes, reaches the provider literally, with no injection. | High | Open | [build] | no — a stand-in provider must receive the exact argument vector |
| FR-005 | [S] No secrets in output | As the operator, I want print-launch output, its diagnostics and the wake configuration to contain no bearer, registration secret or launch proof. | High | Open | [build] | yes — paired with a same-fixture positive control that finds a planted secret |
| FR-006 | [S] Owner-only configuration files | As the operator, I want the wake configuration and MCP configuration files created owner-only on Windows, using the existing protected-ACL helpers, and refused on read when permissive or a reparse point. | High | Open | [build] | no — a permissive fixture must be refused and a protected one accepted |
| FR-007 | [S] Private readiness challenge | As a participant, I want readiness to require a fresh attach confirmation, with the readiness challenge never printed. | Medium | Open | [ratchet] | no — `TestLaunchReadinessKeepsChallengePrivate` owns it; extended only if Windows needs it |
| FR-008 | Resumable enrollment | As an agent, I want `enroll advance` to resume an interrupted enrollment for the same configuration and conversation without duplicating membership writes. | High | Open | [build] | no — killing after the join write and rerunning must show one membership |
| FR-009 | Enrollment order and default role | As an agent, I want `enroll advance` to ask for the project, then the role, and to choose worker automatically when it is open. | High | Open | [build] | no — a project with two roles must yield worker |
| FR-010 | One join per conversation | As the operator, I want one join per conversation, and `attach` to own every rejoin. `enroll advance` and `attach` share one first-join implementation and converge on one join whichever starts first, including when they overlap. *(Reworded 2026-12-12 per the lead's D-01 ruling, 05:27Z.)* | High | Open | [build] | no — `attach` and `enroll advance` racing on one conversation must leave the server with exactly one pending intent and then one membership, all on one bearer hash |
| FR-011 | [S] Explicit lead and no self-approval | As the operator, I want the lead role taken only on an explicit `--role lead`. I want enrollment never to approve a workspace or role on my behalf. | High | Open | [build] | yes — paired with an explicit `--role lead` positive control on the same fixture |
| FR-012 | [S] Exact-digest acknowledgement | As the operator, I want enrollment to acknowledge only the exact digest it showed, and to show changed instructions again instead. | High | Open | [build] | no — changing the policy between show and acknowledge must refuse |
| FR-013 | Bounded wait | As an agent, I want `--wait` to accept 0–30 seconds and poll only the current join boundary, stopping at any choice, refusal, acknowledgement or uncertain result. | Medium | Open | [build] | no — a 31-second value must be refused and an approval arriving at 10 s must stop the wait |
| FR-014 | Separate lead and worker on one configuration | As the operator, I want two conversations enrolled as lead and worker on one Windows configuration to keep distinct sessions (`wake status`), distinct acknowledgements (`governance status --conversation C`), and wakes delivered to each conversation's own channel only. *(Reworded 2026-12-12, post-plan review F-07: `wake status` carries no digest or channel binding.)* | Medium | Open | [build] | no — two fixtures must differ |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Contracts before code | Versioned result contracts and black-box cases for print-launch and `enroll advance` exist before implementation (charter P2); 100% of new result codes appear in the catalogue. | Maintainability | High | Open |
| NFR-002 | JSON discipline | Under `--json`, stdout carries exactly one JSON document and nothing else in 100% of print-launch and `enroll advance` cases, refusals included. | Reliability | High | Open |
| NFR-003 | Agent step cost | The plan lists every agent-facing step of print-launch and `enroll advance`, with its classification and estimated token cost (charter P1). A ready enrollment with no choices takes at most 3 agent command runs. | Usability | High | Open |
| NFR-004 | Transitional code | Any transitional code has a named owner and a removal date, and the plan states a deletion budget (charter P16). | Maintainability | Medium | Open |
| NFR-005 | Size gates | Required CI passes on Linux, macOS and Windows. `internal/buildgate` caps rise only by the measured delta, with the reason in the same commit. | Maintainability | High | Open |
| NFR-006 | Test budget | At most 4 new owning test cases plus extensions of existing owners. Each test names the risk it guards. | Maintainability | Medium | Open |
| NFR-007 | Acceptance label | Until the lead's native acceptance on Office3 passes, Windows attended participation is labelled unaccepted in docs and release notes. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Attended only | No Windows managed seat, launcher backend, ConPTY, Windows Terminal automation, hosted Windows admission or managed Codex. These go to the roadmap list. | Technical | High | Open |
| C-002 | No seat pre-reservation | Print-launch never reserves a seat. A reserved seat that is not joined goes uncertain after the launch join deadline, and `start` refuses an occupied seat. | Technical | High | Open |
| C-003 | Reuse, no new state owner | Enrollment reuses the CLI's existing join, inspection, acknowledgement and pending-write recovery. It adds no hat or context registry and no parallel credential journal. | Technical | High | Open |
| C-004 | Single hat | Hat choice is out of scope. Known limitation: one bus hat per Windows client configuration (lead ruling, 2026-12-12). | Business | Medium | Open |
| C-005 | No live host changes | The implementer makes no live host changes. Native acceptance steps 1–7 are run by the lead on Office3 after merge. | Business | High | Open |
| C-006 | Review independence | Reviews run one effort level lower, at the same or a higher tier, on a different model from the implementer. The Go charter tightens the lean posture (contracts first, black-box acceptance) and does not relax it. | Process | High | Open |
| C-007 | Same-user threat boundary | Owner-only files protect against other accounts, not against hostile processes under the same user. This existing single-user-host limitation stands (follow-up: kentonium3/agent-bus#119). | Security | Medium | Open |

### Key Entities

- **Conversation reference (C)**: the provider conversation identifier. Print-launch mints it for a new conversation or takes it for a resume. The agent learns it from the printed line or the attach channel.
- **Wake configuration**: the per-conversation MCP configuration that starts `agent-bus attach --conversation C`. It is owner-only.
- **Enrollment progress**: the CLI's existing pending-join entry and intent for one configuration and conversation, which `enroll advance` reads and advances.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On Office3, the lead and one Windows worker each go from a printed launch line to ready membership with at most 3 agent command runs when no choice is needed. — [build] · no-op passable: no
- **SC-002**: Each Windows participant receives a wake and completes one correlated request and reply with the other, in both directions. — [build] · no-op passable: no
- **SC-003**: After `/exit` and the printed resume line, each participant keeps one membership: zero duplicate sessions in 2 of 2 restarts. — [ratchet] · no-op passable: no
- **SC-004**: In all printed and diagnostic output across the test suite, zero secrets appear, checked against planted values. — [build] · no-op passable: yes — paired with the same-fixture planted-value positive control

## Assumptions

- Claude Code on Windows accepts `--session-id`, `--resume`, `--mcp-config` and `--dangerously-load-development-channels` the way it does on Linux. The first run shows a one-time dev-channel consent prompt, which the operator accepts. Native acceptance confirms this.
- Go joins wait on operator approval and acknowledgement, not on lead presence. Unlike Python, `enroll advance` therefore has no wait-for-lead step, and its wait polls the current join boundary. The plan verifies this against `internal/membership`.
- `attach`'s existing first-join path stays. ~~The plan decides whether `enroll advance` and that path share one implementation of the first join.~~ Settled 2026-12-12 (D-01 = D1): they share `Client.EnrollJoin`, and the attach contract is unchanged.
- The Windows CI runner can run the attach suite and a stand-in provider. The plan confirms the runner's coverage.

## Known limitations

- Single bus hat per Windows client configuration (C-004).
- Same-user processes can read owner-only files (C-007; follow-up: kentonium3/agent-bus#119).
- CRLF in pasted launch lines, very long paths and unusual consoles are unsupported, with no tests.
- The controller's Windows Task Scheduler service runs with an interactive logon token. It is unchanged here.

## Roadmap list (out of scope)

These are left for later work:
- a Windows managed seat runner with seat-managed launch and stop evidence, which would also need:
  - a Windows provider environment allowlist;
  - a launch-profile root that does not come from the terminal socket;
  - an endpoint keyed on the user SID;
- ConPTY and Windows Terminal automation;
- hosted Windows;
- managed Codex wake;
- unattended reboot recovery;
- whole-tree termination;
- controller relocation;

## Mission record

- 2026-12-12: specified from the brief by worker A (Claude Opus 5.5, session da71c6be) on the lead's order. Discovery was minimized on Kent's continuous-drive ruling, relayed by the lead.
- 2026-12-12: 'Python import' removed from the roadmap list; Kent ruled drain-and-start-fresh for cutover (lead relay, 05:14Z), so import is out, not deferred.
- 2026-12-12: D-01 resolved as D1 by the lead (05:27Z, decision `01M9MB4F585ZX9CBKNS94FQ5PH`): either order, one join, one shared first-join implementation (`Client.EnrollJoin`), attach contract unchanged. The rule sentence and FR-010 now read "one join per conversation; `attach` owns every rejoin". The lead requires a test in which attach and `enroll advance` race on one conversation and the server ends with exactly one pending intent and one membership.
- 2026-12-12: post-plan review round 1 (Codex gpt-6.1-sol) folded. FR-014 was reworded to use `governance status` plus delivered wakes (F-07), and an edge case was added for a scope mismatch (F-05). The full disposition is in plan.md.
