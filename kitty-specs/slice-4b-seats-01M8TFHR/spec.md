## Intent Summary

1. **Start a seat and verify it can receive wakes.** An operator configures a seat, then starts or resumes Claude Code in detached tmux on Linux or macOS. A verified join and fresh positive wake readiness settle the start.
2. **Hold, stop and recover safely.** A hold suppresses wake hints and new assignments. Stop targets one launch. Recovery keeps that reservation until the operator can see a verified live launch or confirm that dispatch ended and the process is absent.
3. **Activate the launch contracts in place.** Bring 34 of the 41 parked vectors into the live gate. Carry seven handover cases to 4c. Keep store format 3 and record and pin every contract change.

# Mission Specification: Slice 4b: seats and start on the terminal backend

**Mission Branch** `kitty/mission-slice-4b-seats-01M8TFHR` (target `feat/slice-4b-seats`)

**Created** 2026-12-02 · **Status** Draft

**Input** The approved 4b scope cut and lead rulings 1–7 of 2026-12-02 03:50Z for mission `01M8TFHR5ZNW2PSK19KPGN23CM`. The rulings govern differences with the scope cut and parked contracts. Design references are [Slice 4](../../docs/design/slice-plan.md#slice-4-lifecycle-and-wake), [target design](../../docs/design/target-design.md), [state machines](../../docs/design/state-machines.md), and the [parked Slice 4 contracts](../../docs/design/slice-4-contracts/README.md).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - An operator starts a seat and the agent becomes wake-ready (Priority: P1)

1. **Given** a configured vacant seat with an approved workspace and available role capacity, **When** the operator starts a new conversation, **Then** one detached session opens with the seat title and the reserved conversation.
2. **Given** that launch, **When** the agent joins with the correct machine identity and proof and confirms a wake notification, **Then** the start succeeds and a subsequent eligible delivery sends a wake hint. A join without channel confirmation remains unready.
3. **Given** a provider waiting for channel consent, **When** start reaches the join deadline, **Then** the operator sees a choice to attach and consent and the launch remains recoverable.

### User Story 2 - An operator holds or stops a seat safely (Priority: P1)

1. **Given** a ready seat, **When** the operator sets a hold between reading the roster and assigning work, **Then** the assignment is refused and pending deliveries emit no wake hint. After release, an eligible assignment and pending wake can proceed.
2. **Given** a live seat, **When** the operator stops it and confirms both dispatch end and process absence, **Then** the live lease ends, the seat becomes vacant, and the hold and conversation reference are preserved. A late stop result cannot affect a replacement launch.

### User Story 3 - An operator resumes the seated conversation (Priority: P1)

1. **Given** a stopped seat with its saved conversation and valid continuity, **When** the operator runs `start --seat S --resume`, **Then** the same conversation opens under a fresh launch, retains the descriptive seat title, and settles after its wake channel is verified.
2. **Given** missing or invalid continuity, **When** the operator tries to resume, **Then** the refusal leaves the saved conversation intact and opens no replacement conversation.

### User Story 4 - An ambiguous start shows numbered choices (Priority: P2)

1. **Given** two seats for a project and role, **When** the operator starts by project and role, **Then** a numbered menu identifies the choices and dispatches only the chosen seat.
2. **Given** an invalid selection, **When** the operator tries to start, **Then** the menu is offered again and no seat is reserved before a valid choice.

### User Story 5 - An uncertain launch is recovered without double dispatch (Priority: P1)

1. **Given** a lost reply and a launch that may still take effect, **When** the operator retries the saved attempt and checks status, **Then** neither operation dispatches again and an absent process alone leaves the reservation in place.
2. **Given** that same launch, **When** operator status finds it live with a verified join, current lease and fresh positive readiness, **Then** the seat recovers to ready or paused according to its hold. In the absence case, a probe after established dispatch end can instead clear the seat for a new start.

### Edge Cases

- A missing workspace offers an executable approval choice. A per-conversation approval requirement offers interactive join. A start that needs a new slot in a full role offers a wait choice. Each leaves the seat unreserved.
- A denied probe is unknown. A missed join deadline retains the launch ID. Fresh negative readiness is `channel_not_ready`. Unreadable or stale readiness is `could_not_check`.
- A hold or epoch change before dispatch fences the attempt. A stale report stays observable without changing the seat. Release on an uncertain seat clears only the hold.
- An acknowledgement for a released launch cannot bind its replacement. Reconnect or resume cannot redeem an old launch proof.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Configure seats | The operator can run `seat configure --seat S --project P --role R --machine M --backend terminal --provider claude_code [--workspace W] [--remove]`. Validate the project, role and supported pair. Create a vacant seat, replay identical configuration as unchanged, allow first workspace approval while vacant, and retire only from vacant. Conflicting changes and removal of occupied seats are refused. Use a keyed operator POST under `/v1/seat/`. | High | Open | [build] | no |
| FR-002 | Set and release holds | Keyed operator `seat pause --seat S [--release]` sets or clears the hold and advances its epoch on each fresh instruction. Same-key replay preserves the epoch. Ready and paused follow the hold. Vacant, starting and uncertain keep their state. A subsequent verified join or recovery honors the current hold. | High | Open | [build] | no |
| FR-003 | Apply current evidence | Keyed operator `seat report --seat S --launch-id L --hold-epoch N [--dispatch D] [--process P]` applies evidence only to the current launch and epoch. Return `state_conflict` on a mismatch and record the report as an unapplied observation. Release an unresolved or no-longer-live reservation only on a single report of process absence observed after completed or abandoned dispatch. Recover a verified live launch to ready or paused. Otherwise keep the reservation through uncertainty and expiry. | High | Open | [build] | no |
| FR-004 | Read and reconcile status | `seat status --seat S [--conversation C]` exposes the seat, hold epoch, launch, bound session and readiness within scope. Its unkeyed HTTP GET is a pure read for the operator, a same-project session with `roster`, or the seat's own bound session. Operator CLI status probes an unresolved launch, submits any supported evidence with a keyed report, then reads back the result. | High | Open | [build] | no |
| FR-005 | Start and reserve | `start --seat S --new` uses a keyed operator `seat.start` POST. Commit the launch ID, new conversation reference and in-progress launcher-plus-seat receipt before dispatch. Allow multiple seats per project and role and one reservation per seat. Enforce existing role capacity at preflight and mint. A hold returns `operator_stopped`. Starting returns `busy` with the retry hint and reservation ownership. A missed join deadline moves the seat to uncertain and retains its launch ID. For unresolved uncertainty, a fresh key returns `could_not_check` and the reserving key remains `busy`. A fresh key gets `unchanged` only with a fresh live probe taken for that start and matched to the current launch and hold epoch, a current lease and fresh positive readiness for that launch. Fresh negative readiness returns `channel_not_ready`. Unverified liveness or stale or unreadable readiness returns `could_not_check`. | High | Open | [build] | no |
| FR-006 | Replay an attempt | `start --attempt A` reuses the saved attempt. Immediately before dispatch, verify that the same launch is starting, the hold is clear and the epoch matches. Journal dispatch intent before invoking the child. Dispatch at most once, only for the reserving attempt that has yet to enter dispatch. A competing attempt or an attempt that may already have dispatched creates no process. When confirmed abandonment or stop-before-join frees the seat, settle the pending owner receipt as `state_conflict` in the same write. A settled replay returns the historical result, current seat view and a warning if seat state changed, with zero dispatches. | High | Open | [build] | no |
| FR-007 | Resume a conversation | `start --seat S --resume` uses the saved conversation reference under a fresh reservation and existing authenticated continuity guards. At preflight and join, authenticated resume reclaims the slot held by its own `gone` session. Refuse invalid or missing continuity without opening a new conversation. New and resumed launches both use `<project> <role> @<machine> · <seat>` as their title. | High | Open | [build] | no |
| FR-008 | Choose a seat by project and role | `start --project P --role R` provides a numbered project/role menu for ambiguous or invalid input. Launch only the resolved seat. Multiple seats for the same project and role are individually selectable, subject to the existing role limit. | High | Open | [build] | no |
| FR-009 | Stop a launch | Operator-only `session stop --seat S` pins the current launch ID. Run the scoped local stop, then probe and record with a keyed server write. With dispatch end and post-dispatch absence confirmed, end the live lease, clear the binding and make the seat vacant. Preserve hold, epoch, conversation and authenticated resume. With either confirmation missing, retain the reservation as uncertain. Reject a stale stop result without affecting the replacement. | High | Open | [build] | no |
| FR-010 | Bind join and settle readiness | Bind join to the reserved conversation, the seat machine's registered principal and the child-private proof. At mint, recheck that the same launch is eligible and unbound, then recheck approvals, policy digest and role capacity. Revival of the same session ID must validate the fresh launch proof and registered machine principal, bind the seat and invalidate prior readiness in the same transaction. Launch-bound attach uses the conversation's local wake configuration and the launch account's own authority. Successful start requires verified join and fresh positive channel readiness confirmed by the current launch's nonce. A title, heartbeat or handshake alone leaves it unsettled. Preserve 4a continuity, wake preferences, conversation-only attach and agent-only MCP tools. | High | Open | [build] | no |
| FR-011 | Enforce holds at delivery | Suppress wake hints while held or when the hold cannot be read. Cached preferences cannot bypass that check. Leave the delivery pending and allow its eligible hint after release. Recheck the hold transactionally at work assignment, including when a candidate was read before the hold. | High | Open | [build] | no |
| FR-012 | Run the terminal backend | Use tmux as the sole terminal backend on Linux and macOS. Dispatch via `launch-child` to a detached `ab-<launch-id>` session on a private bus socket. Start the tmux server with a clean environment and user config disabled. Never dispatch through the user's default server. Provide `--check`, `--probe` with `has-session`, `--stop` with `kill-session`, and interactive `--attach` and `--sign-in`. Target only the owned launch. Distinguish alive, absent and unknown. Give the child its own launch proof and conversation-local wake setup without passing operator authority. Offer the operator an attach choice for pending consent. | High | Open | [build] | no |
| FR-013 | Configure and check launch prerequisites | Add `install configure --terminal-program`, `--launch-account` and `--account-switch-program`. Default the terminal program to tmux. Before a reservable start, check terminal, probe, provider login and usable workspace under the launch account, and the non-prompting switch when configured. A missing prerequisite returns its typed refusal or actionable choice before reservation. Pin the minimum tmux version after native tests. | High | Open | [build] | no |
| FR-014 | Activate the parked contracts | Un-defer `slice-4-contracts` in place. Activate the five seat HTTP request/response pairs and CLI envelopes, launch-bound join and acknowledgement, install, local wake, attempt, relevant store schemas and catalogue codes. Add `session.stop` contracts. Reconcile shared snapshots with the live base and 4a. Strictly validate the activated contracts. Exercise all 34 cases in the approved cut and add acceptance for stop, stop/restart races, resume continuity and title, and menu selection and fallback. | High | Open | [build] | no |
| FR-015 | Freeze and pin the changes | Record every activated or changed contract in the freeze rows. Land those rows, strict validation and regenerated pins for the active vectors and contract artefacts together. The pin gate detects drift against the activated set. | High | Open | [build] | no |
| FR-016 | Reopen format 3 | Reopen existing format-3 data and round-trip seat state, reservation, hold epoch, conversation and in-progress retry receipts across restart. Keep format 3 without migration. If a durable field is needed before cutover, add it as an optional format-3 member, add a freeze row and reopen test, and tell the lead. | High | Open | [build] | no |

The 34-vector cut is all seven `seat` cases, eight `seat-ready` cases through `sr-remove-busy-seat`, all 16 `cli-start` cases, `st-h`, `st-c2`, and `join-launch-wrong-principal`. Amend the resume case in `seat-report-guards` and the launch-account vectors to reflect the rulings. Carry all five `ho-*` cases, `st-i`, and `sr-claim-paused` to 4c. [Parked vector inventory](../../docs/design/slice-4-contracts/contract-tests.md)

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|--------|--------|
| NFR-001 | Size and import gates | After the post-plan review, estimate production line growth and import edges for every touched component against the integration base. Check membership (3,650), CLI (4,450) and API (1,750) in particular. Finish with all size and import gates green under the approved limits. | Maintainability | High | Open |
| NFR-002 | Blocking CI on both hosts | Linux and macOS each run the 34 activated vectors with doubles, with zero harness gaps and zero product failures. Each leg explicitly provisions and version-checks real tmux and passes dispatch, probe and stop smoke with a stub provider. Existing platform regression gates stay green. | Quality | High | Open |
| NFR-003 | Attended live acceptance | With Kent's go, run one attended Claude Code acceptance on each supported OS after merge, covering launch, verified wake readiness and stop. Use the automated checks in NFR-002 as the launch merge gate. Claim unattended launch only after a consent-free path is verified. | Quality | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|--------|--------|
| C-001 | Evidence of dispatch end | After launcher failure, accept dispatch-end evidence only from the launcher's own journal record or an explicit operator report. Elapsed time and a missing tmux session never establish dispatch end. | Lifecycle | High | Open |
| C-002 | Launch account baseline | `launch_account` is the invoking user by default. A separate account and switch are optional. Test that path where the switch is non-interactive, record coverage gaps, and keep macOS baseline acceptance independent of switch availability. | Platform | High | Open |
| C-003 | Windows follow-up | Windows terminal launch, including Office3, is a follow-up. Keep #65 B3 parked. | Scope | High | Open |
| C-004 | Slice 4c boundary | Hosted seats and standing-seat visibility, XV-24 and D6-L-12, the Codex adapter and external queue handover, the per-suite controller setting and status, and `review run` with transient sessions and model routing belong to 4c. | Scope | High | Open |
| C-005 | Lean review | Use Kent's lean review rules, including post-plan review. Under the conserve-Claude ruling, Codex implements and reviews, with one Sonnet final judgment. | Process | High | Open |

### Key Entities

- **Seat** holds project, role, machine, backend, provider and approved workspace. Membership owns its vacant, starting, ready, paused, uncertain and retired states.
- **Hold and epoch** record an operator instruction and fence dispatch, reports and delivery against earlier instructions.
- **Launch reservation and attempt** tie a launch ID to a seat, conversation, join deadline, dispatch and process evidence, and the reserving retry receipt.
- **Bound session and readiness** link a verified conversation to its current lease and fresh channel observation. The conversation reference survives stop for authenticated resume.

### Dependencies and Assumptions

- Begin after PR #101 merges. Reconcile the parked snapshots and vector pins with that integration base and the live 4a wake and MCP surfaces.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On each supported host, one start opens one conversation and returns success after that conversation proves it can receive a wake. A joined conversation with no confirmed wake records zero successful starts. — [build] · no-op passable: no
- **SC-002**: A held seat receives zero wake hints and zero new assignments in the hold race. After release, the pending eligible work can wake the agent. A confirmed stop ends one live session and leaves the seat reusable. — [build] · no-op passable: no
- **SC-003**: One resume reopens the saved conversation under its original seat title with zero new conversations created. — [build] · no-op passable: no
- **SC-004**: With two plausible seats, an operator sees both numbered choices, starts exactly the selected seat, and starts zero sessions on invalid input. — [build] · no-op passable: no
- **SC-005**: In a lost-reply recovery, retrying an attempt that may have launched creates zero additional sessions. An absence without confirmed dispatch end frees zero seats. A confirmed recovery restores the existing launch or makes the seat available for a new start. — [build] · no-op passable: no
