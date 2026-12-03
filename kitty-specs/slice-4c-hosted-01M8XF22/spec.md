# Mission Specification · Slice 4c hosted launch foundations

**Mission Branch**: `kitty/mission-slice-4c-hosted-01M8XF22`, landing on `feat/slice-4c-hosted` from `main` at `8a5cd96c`  
**Created**: 2026-12-03  
**Status**: Draft  
**Input**: The lead rulings at 08:50Z, 13:01Z, 13:08Z, 13:38Z and 14:04Z on 2026-12-03 narrow the mission after [WP0](research.md#wp0-verdict) and the [T3 surface audit](research.md#seam-flip-work).

## Intent

An operator can configure the hosting setting for one suite, inspect its health, and stage either approved hosted seat pair. Fresh hosted starts and resumes remain refused. With hosting off they return `disabled`. With a safe enabled setting, the controller applies the closed launch policy after validating local path metadata. The refusal precedes any child or T3 I/O. [D72](research.md#seam-flip-work) adopted T3’s same-UID boundary on 2026-12-03. Follow-up hardening is tracked in kentonium3/agent-bus#119.

## User Scenarios & Testing *(mandatory)*

### Story 1 · Set hosting for one suite

A suite operator can enable or disable the setting and rerun the same command after interruption. A changed setting takes effect atomically and affects only that suite.

1. Repeating an identical switch returns unchanged. Interrupt before or after publication and rerun. The selected suite converges on the requested setting, and the second suite, existing threads, rosters and deliveries retain their data.
2. With a seeded live hosted session, outstanding dispatch or unresolved reservation, disable acquires the exclusive reservation fence and returns ordered pause-then-stop guidance per blocking seat. Mark managed hosted stop as deferred and give a scoped inspection command while the policy is closed. A pause alone leaves a live blocker. After the blockers clear in the fixture, a repeat succeeds.
3. Status reports setting, source and health. A missing file is default off. An unsafe, unreadable or corrupt file yields unknown with the corresponding health. Unsafe configuration or use returns `unsafe_location` before any backend or provider call. CLI and HTTP refusals keep private paths out of their output.

### Story 2 · Check fresh hosted start admission

An operator can configure T3-backed Claude Code or Codex and use the 4b seat commands to see why start or resume is refused. A raw authenticated HTTP request gets the same protections. If the seat needs workspace approval, the returned command uses its saved backend and provider.

1. For a fresh eligible start or resume, off returns `disabled` with a first-use command template or the short re-enable command for an already configured suite. A safely enabled suite returns the closed-policy `could_not_check` refusal before reservation, with zero child or T3 calls, including on raw requests that omit `Agent-Bus-Seat-Start-Check-Only`.
2. Admission holds the suite's shared fence from the feature read through the admission decision. With the policy closed, both lock acquisition orders leave zero fresh hosted reservations. An existing authenticated receipt replays on the 4b path without a new admission check or launch effect. The same policy refuses legacy attempts to attach, confirm readiness or close out an existing hosted reservation. An ordinary authenticated rejoin that resolves a retained hosted seat must pass `HostedLaunchAllowed()` before any mutation, even without a launch ID.
3. Wrong file owner, unsafe modes or links, and post-enable program or home link substitution are refused. A safe-record control reaches the closed policy. An unsafe record on raw HTTP returns `unsafe_location` with a symbolic role and no private path.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|---|---|---|---|---|---|---|
| FR-001 | Hosted launch refusal | Build the closed `HostedLaunchAllowed()` policy and its refusal. Caller-keyed create and recovery, provider dispatch, hosted attach/readiness and stop/resume closeout move to seam-flip work. Preserve the existing reservation when evidence is uncertain. Sources include `docs/design/target-design.md` lines 479, 644 and 807, and `internal/cli/seat_attempt.go`. | High | Open | [build] foundations only | no |
| FR-002 | Standing visibility | When delivered, report and apply `standing_seat_visibility` only to hosted project and program roster threads. The 4c status projection contains only setting, source and health. Preserve provider defaults for mission threads and all unrelated settings. Source is `docs/design/target-design.md:644`. | Medium | Deferred | Deferred behind `HostedLaunchAllowed()` | — |
| FR-003 | Suite switch and status | Make `controller configure` idempotent and rerunnable with one protected feature record. Fence fresh reservations against disable, refuse live or outstanding hosted work with ordered operator choices, return `disabled` when off, and refuse unsafe state with `unsafe_location`. Report setting, source and health in `controller status`. Sources include `docs/design/slice-plan.md` lines 287, 304 and 310, and `docs/design/data-model.md:637`. | High | Open | [build] | no |
| FR-004 | Hosted reservation admission | Permit seat configuration for both pairs. On a fresh eligible CLI or raw HTTP hosted start/resume, use the controller's protected feature read, shared fence and local path metadata checks. Apply the closed launch policy before allocating a reservation or making a child or T3 call. Preserve authenticated replay and non-reserving 4b behavior. Defer the Codex queue adapter, queue eligibility policy, arm/report and persisted result outside this cut and either policy flip. Codex `mode:queue` stays off. Sources include `docs/design/target-design.md` lines 531 and 645, and `docs/design/slice-4a-contracts/surfaces.md:85`. | High | Open | [build] admission only | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|---|---|---|---|---|---|
| NFR-001 | Closed launch and inbox preservation | Prove zero provider effects on public hosted start, resume and receipt replay. Keep unresolved reservations fenced and preserve pending deliveries. | Reliability | High | Open |
| NFR-002 | Linux and macOS verification | Pass the 60 existing Slice 4 cases and the revised hosted vectors in both CI legs with zero harness gaps and zero Slice 4 exclusions. Preserve ordinary terminal launch, attach, wake and inbox regression gates and old-to-candidate and candidate-to-candidate format-3 reopen. | Reliability | High | Open |
| NFR-003 | Size and dependency gates | Budget about 620 net production Go lines (500–755). Measure touched components using the existing size gate before changing ceilings. Pass import and linked-module gates using existing dependencies. | Maintainability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|---|---|---|---|---|---|
| C-001 | Pair matrix | Only `(hosted,claude_code)` and `(hosted,codex)` are added for seat configuration. The configured pairs remain unavailable for launch. Terminal/Codex stays deferred to kentonium3/agent-bus#118. | Scope | High | Open |
| C-002 | Switch and launch policy | Use an atomic record and a process-scoped fence with no switch journal. The single launch policy is `HostedLaunchAllowed()` in `internal/core/hosted_launch.go`, closed for both providers with no runtime override. Feature enable stages the target for later activation. A later lead ruling can change launch policy only after its deferred prerequisites are implemented. | Scope | High | Open |
| C-003 | Contract changes | Register `disabled` with delegated Slice 4 literal coverage. Keep CR-4C-2 on raw HTTP hosted start because it reads the protected feature record. Freeze and reopen the pair and feature/status amendments, including relevant code enums. Verify both original D63 journal forms. Defer `lease_not_held` and CR-4C-1. The format-3 delivery shape and operation/rule enums are unchanged. | Compatibility | High | Open |
| C-004 | Trust and fixtures | Use offline doubles with no live T3 or provider accounts or service changes. Use the provisioned owner for the feature record, the approved launch UID for local target ownership checks. Preserve 4b's bearer and verdict-authority boundaries. Apply the D72 trust decision described under Intent. | Security | High | Open |
| C-005 | Existing paths | Reuse 4b's seat, attempt, journal and receipt paths and 4a's ordinary inbox and wake behavior. A missing reply, exact thread identity or a projection miss supplies no runtime teardown, readiness or release evidence. | Compatibility | High | Open |
| C-006 | Other deferred scope | Handover and review-run work, including the seven parked vectors, belong to 4d. Bulk program commands, dashboards, extra providers, native Windows launch, legacy queue import and automatic routing for other activities remain deferred. | Scope | High | Open |

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**. For each approved pair, configure and reopen its seat, then exercise CLI and authenticated raw HTTP start and resume. Off yields `disabled`. A safe, enabled suite reaches the closed policy with zero child or T3 calls and zero fresh reservations. · [build] · no-op passable: no
- **SC-002**. Lost-create recovery and live verification. **Deferred to seam-flip work (lead ruling 2026-12-03).** [Seam-flip work](research.md#seam-flip-work)
- **SC-003**. Both switch race orders and interruption points pass. Disable protects isolated live and unresolved blockers, returns ordered choices, and succeeds when rerun after those blockers clear. The second suite and existing threads, rosters and deliveries retain their data. · [build] · no-op passable: no
- **SC-004**. Controller status shows the exact setting, source and health for default, configured and degraded records. Raw HTTP `unsafe_location` and its redaction pass with safe controls, and authenticated historical replay remains available. · [build] · no-op passable: no
- **SC-005**. The revised contracts and pinned vectors, format-3 reopen checks, 4a/4b regressions and measured Go gates pass on Linux and macOS. · [build] · no-op passable: no

[Plan](plan.md) · [WP0 and deferred options](research.md) · [Data model](data-model.md) · [Verification](quickstart.md)

> **Renumbered 2026-12-03 (lead, after kentonium3/agent-bus#121 took D68):** this mission's freeze rows D68, D69, D70, D71 and D72 are now D69, D70, D71, D72 and D73 in `docs/design/slice-1-contracts/freeze.md`. References below keep the original numbers as mission history.
