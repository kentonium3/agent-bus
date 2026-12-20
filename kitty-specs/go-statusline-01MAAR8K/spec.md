# Mission Specification: Go status line

**Target branch**: `feat/go-statusline`
**Created**: 2026-12-20
**Status**: Draft
**Input**: Lead assignment m-ora3goxmeuu0bvr62yxtn3b8ig (2026-12-20, item 2). The lead's mechanism agreement m-iervwk00nuxb72qlh3hnb667os and the lead's confirmation of the requirement set m-6e8qkb0q9hjnmucfc480eqmp41 (adds the end-to-end lease clause in NFR-001 and NFR-005). Kent's ruling of 2026-12-18 that this work comes second, reversing target-design line 992 and estate-cutover C-010. Source issue: agent-bus#223.

## Intent Summary

- **Primary actor**: an operator watching the Claude Code status line of an agent session on one of their machines.
- **Trigger**: Claude Code runs the configured status-line command. It does so at session start or resume, then after each assistant message and a few other events, debounced at 300 ms. It never runs on a timer unless `refreshInterval` is set.
- **Desired outcome**: the line truthfully shows whether this session is on the Go bus: its project and role, its presence, and whether its wake channel is ready. It shows "not joined" when the session is not on the bus, and "bus unreachable" when the controller cannot be reached. Today the retired Python client prints "not joined" for every Go session.
- **Rule that must always hold**: running the status line never renews the session's lease and never writes session, lease or other client-visible state. The authentication bookkeeping and telemetry that every request goes through are unchanged. Its only local write is the unknown-bearer back-off marker (FR-010). **Amended 2026-12-20 (mission review, lead ruling m-selr6f2s8cu4yitcwbd31ckf3q):** after the WP03 reviews the back-off also matches the SHA-256 digest of the refused bearer, so a renewal clears it, and runs for one conversation take turns on a lock file under `<state>/statusline-lock/`. The marker and that lock file are its only local writes; neither holds a bearer. The frozen text is slice-4a surfaces.md. That scope was set by the post-plan review, 2026-12-20, from the lead's brief "never renews the lease". A seat whose provider has stalled must still lapse on schedule while its status line keeps being redrawn. That property is what stall detection depends on.
- **Boundary**: the command reads only the calling session's own records. The change to each machine's `statusLine` setting is an operator step listed in the PR, not part of the PR.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Joined session shows its standing (Priority: P1)

An operator looks at a Go lead session's status line and sees `agent-bus: local-agent-bus lead · working · wake ready`.

**Why this priority**: this is the defect in agent-bus#223. Every Go session shows a false "not joined".

**Independent Test**: join a session on a test bus, pipe a status-line JSON with its `session_id` into `agent-bus statusline`, and check the printed line.

**Acceptance Scenarios**:

1. **Given** a joined session with a confirmed wake channel, **When** the status line runs, **Then** it prints the project, the role, the presence and `wake ready`.
2. **Given** a joined session without a ready wake channel, **When** the status line runs, **Then** it prints `wake not ready`.
3. **Given** a pending join and no session, **When** the status line runs, **Then** it prints `agent-bus: joining <project>`, or `agent-bus: joining` when the join has no project yet, without any network call. A session takes precedence over a pending join.

### User Story 2 - The status line never keeps a dead seat alive (Priority: P1)

A seat's provider stalls. Its status line keeps being redrawn, but its lease still lapses on schedule and stall detection sees it.

**Why this priority**: an ordinary session read renews the lease, so a status line built on one would hide every stall.

**Independent Test**: on a server with a short lease, run the status-line read repeatedly past the lease deadline. The session must lapse at the deadline it had before the first read.

**Acceptance Scenarios**:

1. **Given** a joined session with lease deadline D, **When** the status line runs N times before D, **Then** the stored deadline is still D.
2. **Given** the same session, **When** the status line keeps running past D, **Then** the session lapses on schedule, and the next status line prints `not live`.

### User Story 3 - Controller down or session unknown (Priority: P2)

The controller is stopped, or the session is not on the bus. The line says so at once and never blocks Claude Code.

**Independent Test**: point the client at a closed port, and separately at an address that never answers. Run the status line with a known and an unknown `session_id`.

**Acceptance Scenarios**:

1. **Given** no local record for the `session_id`, **When** the status line runs, **Then** it prints `agent-bus: not joined` with no network call.
2. **Given** a joined session and an unreachable controller, **When** the status line runs, **Then** it prints `agent-bus: <project> <role> · bus unreachable` within the time bound.
3. **Given** malformed or oversized stdin, **When** the status line runs, **Then** it prints `agent-bus: not joined` and exits 0.

### Edge Cases

- The session lapsed, left, or was removed while the local bearer store still holds it. The line prints `not live` and never claims a live standing for a dead seat.
- The bearer was rotated or refused (`unauthenticated`). The line prints `not live`. It makes no rotation retry and no second attempt.
- A hand-joined session whose conversation ref differs from Claude's `session_id` prints `not joined`. This is an accepted limit.
- `--fork-session`, `/branch` and `/clear` give Claude a new `session_id`, so the line prints `not joined`. This is an accepted limit. Resume keeps the id.
- Claude Code cancels a status-line run when a new trigger arrives. A cancelled run leaves no state behind, because the command writes nothing.
- Several hats or bus roots on one machine. The command uses the client configuration selected by the session's environment, like every other command. The bearer is sent only to the destination it was provisioned for. A mismatched hat, origin or trust root sends nothing and prints `bus unreachable`.
- The bus store is reset or restored, so the stored bearer is unknown to it. An unknown bearer counts toward the loopback lockout (5 failures, 15 minutes per bearer class). After the first `unauthenticated` reply, the status line backs off locally for 5 minutes for that session (FR-010), so it never brings the lockout of the wake listener's heartbeat or a manual rejoin forward by more than one failure. The underlying exposure belongs with bearer recovery (lead, 2026-12-20).

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Read the status-line JSON | As an operator, I want `agent-bus statusline` to read Claude Code's status-line JSON on stdin and use its `session_id` as the conversation ref, so that the line describes the session it is drawn for. | High | Open | [build] | no |
| FR-002 | Not joined | As an operator, I want the line to read `agent-bus: not joined` when no local record exists for the conversation, so that the line is honest without contacting the bus. | High | Open | [build] | no |
| FR-003 | Joining | As an operator, I want the line to read `agent-bus: joining <project>` (or `agent-bus: joining` when the join has no project yet) for a pending join with no session, using local state only, so that an enrolment in progress is visible. It reports the local attempt until enrolment reconciles it. | Medium | Open | [build] | no |
| FR-004 | Joined standing | As an operator, I want a joined session's line to read `agent-bus: <project> <role> · <presence> · wake <ready\|not ready>`, so that I can see its standing at a glance. Project and role come from the local bearer store. Presence and wake readiness come from one server read. | High | Open | [build] | no |
| FR-005 | Bus unreachable | As an operator, I want the line to read `agent-bus: <project> <role> · bus unreachable` when the controller is down or does not answer in time, so that the local part survives an outage. | High | Open | [build] | no |
| FR-006 | Not live | As an operator, I want the line to read `agent-bus: <project> <role> · not live` when the server says the session has lapsed, left, been removed or is no longer authenticated, so that the line never claims a standing for a dead seat. | High | Open | [build] | no |
| FR-007 | Non-renewing self read | As a seat, I want a new GET operation, under my session bearer, that returns only my own presence and wake readiness and never renews my lease or writes session state, so that a status line can poll it freely. Its subject comes only from my bearer, and it accepts no selector. | High | Open | [build] | no |
| FR-008 | Contract updates | As a maintainer, I want the frozen contract and design documents to describe the new command and operation, so that the contract stays the source of truth. That means the surfaces.md command-table row, a named exception in the read-renewal paragraph, the new operation's response schema, a freeze row, target-design.md line 992 with statusline split out to the new command, and the roadmap line. | High | Open | [build] | no |
| FR-009 | Operator setting listed | As Kent, I want the PR body to list the exact `statusLine` setting change for each machine, so that I can apply it after merge. The PR changes no host setting. | Medium | Open | [build] | yes — a PR-body item with no code path; checked at PR review |
| FR-010 | Unknown-bearer back-off | As an operator, I want the status line to stop contacting the bus for 5 minutes after the bus first answers `unauthenticated` for a session, showing `not live` meanwhile, so that after a store reset it adds at most one failure toward the loopback lockout. A new session for the conversation (for example after a rejoin) clears the back-off at once. This is its only local write (lead, 2026-12-20). **Amended 2026-12-20 (mission review, lead ruling m-selr6f2s8cu4yitcwbd31ckf3q):** after the WP03 reviews the back-off also matches the SHA-256 digest of the refused bearer, so a renewal clears it, and runs for one conversation take turns on a lock file under `<state>/statusline-lock/`. The marker and that lock file are its only local writes; neither holds a bearer. The frozen text is slice-4a surfaces.md. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Never renews | Running the status line any number of times leaves the session's stored lease deadline and session record unchanged. End to end: a seat whose status line runs repeatedly past its lease deadline lapses at that deadline (within one lease-sweep interval). Tested through the real server request pipeline, not a fake. | Reliability | High | Open |
| NFR-002 | Bounded time | Each run makes at most one network attempt, with a 2 s response timeout and no rotation retry. With a refused connection it finishes within 2.5 s, and with a controller that never answers it finishes within 2.5 s as well. | Performance | High | Open |
| NFR-003 | One clean line | For the hook invocation (`agent-bus statusline` with no flags), in every case the output is exactly one line of at most 80 characters, the exit status is 0, and nothing is written to stderr. With `--json`, the envelope carries only that rendered line. | Usability | High | Open |
| NFR-004 | Hostile input | Stdin is read up to 64 KiB through a cancellable read. Input that is oversized, malformed, has trailing data after the JSON value, or has a missing or empty `session_id` or one that fails the conversation-ref grammar prints `agent-bus: not joined` and makes no network call. Surrounding whitespace, CRLF and a leading UTF-8 BOM are accepted. Nothing from stdin is echoed. | Security | Medium | Open |
| NFR-005 | Known cost | The operation's handler reads only the caller's own session and readiness records (point reads) in a read-only transaction, and never reads other sessions. Request-wide authentication lookups are shared with every request and unchanged. Load per joined seat is one request per status-line run, and zero for local-only outcomes and during an unknown-bearer back-off: about one per assistant message (debounced at 300 ms), plus occasional runs on rate-limit or cache-expiry events even while the operator is idle, plus 1/N per second when `refreshInterval` N is set. The PR states the recommended setting (no `refreshInterval`). | Performance | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No secrets in output | No bearer, key, nonce or challenge appears in the output or in diagnostics. | Security | High | Open |
| C-002 | Existing renewal unchanged | Every existing operation keeps its renewal behaviour. The exception applies only to the new operation and is named in the renewal paragraph. | Technical | High | Open |
| C-003 | Full mission, cross-vendor reviews | The post-plan, work-package and post-merge reviews are cross-vendor (Codex), and each names the no-renew property and the caller-only scope. | Process | High | Open |
| C-004 | No host change | The PR does not change any machine's settings, installs or running bus. | Process | High | Open |

### Key Entities

- **Status-line input**: Claude Code's JSON on stdin. Only `session_id` is used.
- **Local conversation record**: the bearer-store entry for the conversation (session, project, role, pending join).
- **Self status**: the new operation's result, with the caller's presence and wake readiness only.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A joined Go session's status line shows its project, role, presence and wake readiness, instead of "not joined". [build] no
- **SC-002**: A seat polled by the status line past its lease deadline lapses on schedule, in a test through the real server pipeline. [build] no
- **SC-003**: With the controller stopped, the status line prints `bus unreachable` within 2.5 s and exits 0. [build] no

## Assumptions

- Claude Code's `session_id` equals the bus conversation ref for launched sessions. `launch print` and `agent-bus start` pass the conversation as `--session-id`, and resume keeps it (Claude Code documentation, 2026-12-20).
- Claude Code's status-line cadence comes from its official documentation (statusline page, fetched 2026-12-20). It runs at start or resume and on events, debounced at 300 ms, and has no timer unless `refreshInterval` is set. A new trigger cancels the run in flight.
- Accepted limits (lead, 2026-12-20): a hand-joined session whose ref differs from `session_id`, and a forked or cleared session, show "not joined".
