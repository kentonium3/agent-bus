# Mission Specification: Governance and program staleness fixes (#31 rest, #45)

**Mission Branch**: `kitty/mission-governance-staleness-01M8PZBP` (lands on `fix/governance-staleness`, cut from `main` at 0709ebb8; then one PR to `main`)
**Created**: 2026-11-30
**Status**: Draft
**Input**: The lead's request of 2026-11-30 19:33Z (the remaining items of #31, P2 per Kent's triage, plus #45, P3) and the lead's rulings of 19:36Z on the design options.

## Scope narrowed to S1 (lead ruling 2026-11-30 19:44Z)

The post-plan review showed the full set was bigger than a small mission. This mission (S1) delivers derived standing (R2-9, J2-2, J-8) and lead authority (R2-5, #45). R2-1 and R1-22 (S2: the approval lifecycle) and R1-23 (S3: republication notices) are queued as separate missions; handover notes are in worker B's notes. FR-001, FR-002 and FR-006 were removed for that reason.

## Intent Summary (confirmed)

Brief-intake mode: the items in #31 and #45, the read-only survey of 0709ebb8 (every defect confirmed in code), and the lead's rulings are the brief. The operator is not asked in session, by standing rule.

- **Primary actors:** an agent joining a project; a lead offering roles; the operator publishing policy and program directives.
- **Outcome:** joins are neither stranded nor approved for the wrong scope; staleness follows the digests, never stale stored flags; a lead's authority is a `lead` role in the current published policy (no standing gate, lead ruling 19:39Z; corrected 2026-11-30 after the post-merge review); the planner never offers a command the caller's grants forbid.
- **Invariant:** a session's standing is derived from its acknowledged digest and its current effective digest, for both the project and the program scope.

## User Scenarios & Testing *(mandatory)*

### User Story 2 - Standing is derived from digests (Priority: P1)

**Acceptance Scenarios** (R2-9, J2-2, J-8):
1. **Given** a member who was gone while program directives changed, **When** it returns, **Then** `program.status` reports it stale, not current.
2. **Given** a project policy that went A, then B, then A while a worker was gone (its acknowledgement is A), **When** it rejoins, **Then** no new acknowledgement is demanded.
3. **Given** a project removed from a program and later re-added with changed directives, **When** its sessions are inspected, **Then** their program standing follows the digests. The stored program MarkStale write is removed.

### User Story 4 - Lead authority is the lead role in the current published policy (Priority: P2)

**Acceptance Scenarios** (R2-5, #45):
1. **Given** the operator removed the `lead` role, **When** the former lead's session offers a role or releases its receipt, **Then** it is refused.
2. **Given** a lead whose acknowledgement is stale but whose role is still published, **When** it offers, **Then** the offer is allowed. By contract, standing gates only the five messaging writes (surfaces.md "Gated writes"); lead ruling 19:39Z.
3. **Given** a lead whose `assign` grant is denied, **When** it asks `message.plan`, **Then** the plan does not offer `agent-bus work assign`, and names `assign`. A non-lead is told `lead` (role checked first, so frozen `msg-plan` is unchanged: lead ruling Q3, 19:44Z).

### Edge Cases

- An approval for scope X followed by an offer of X after an offer of Y was declined: the X approval was replaced by Y's only if Y was actually approved.
- A session with no acknowledgement for a scope: standing `none`, never `current`.
- A program with no member projects after a removal: no staleness write at all.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-003 | Derived program standing | As an operator, I want program standing derived from the acknowledged and current program digests (J2-2, the program half of R2-9). | High | Open | [build] | no — the gone-member vector reports current today |
| FR-004 | Derived rejoin standing | As a worker, I want rejoin continuity to compare digests, not the stored flag (the project half of R2-9). | Medium | Open | [build] | no — A to B to A demands an acknowledgement today |
| FR-005 | Remove the dead program write | As a maintainer, I want the program MarkStale write deleted once standing is derived, with a remove-then-re-add vector (J-8). | Medium | Open | [build] | no — the vector pins the derived behaviour |
| FR-007 | Lead authority | As an operator, I want `session.offer` and its receipt release to require a `lead` role in the current published policy, refusing otherwise (R2-5). No standing gate: lead ruling 19:39Z. | High | Open | [build] | no — the removed-lead and stale-lead vectors succeed today |
| FR-008 | Plan respects grants | As a lead, I want `message.plan` to offer `work assign` only when my role is lead and my effective grants contain `assign` (#45). | Low | Open | [build] | no — the denied-assign vector gets the offer today |
| FR-009 | Standing-gate sweep | As an operator, I want every session write outside messaging checked against the contract's standing rule. Done at plan time (research R-3): the contract gates only the five messaging writes, and every other session write is exempt, so there are no gaps. The result is listed in the PR body, and a note goes in #31. | Medium | Open | [ratchet] | yes — no code change; recorded evidence |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Size | membership grows by at most 25 lines (gate 3,200, now 3,083); api 0 lines; governance and messaging stay within their gates. Report the measured figures. | Maintainability | High | Open |
| NFR-002 | No regression | Slice-1 and slice-5 vectors pass with `--require-zero-gaps`; `go test ./...` passes; gofmt is clean. | Reliability | High | Open |
| NFR-003 | 3-OS CI | Green on Linux, macOS and Windows. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Disjoint from #32 | No identity, format or api changes. Freeze-row numbers are renumbered by whoever merges later. | Technical | High | Open |
| C-002 | Public repo | No secrets, tokens, token paths, tailnet names or IPs. | Regulatory | High | Open |
| C-003 | Rulings | Follow the lead's 19:36Z and 19:37Z rulings (the sweep, FR-009): R1-22 (a), R2-1 (a), R1-23 (b), J-8 (b), R2-5 (a) only (19:39Z: the published-lead-role check, no standing gate, no contract change), #45 as proposed. | Business | High | Open |

## Success Criteria *(mandatory)*

- **SC-001**: Each of the 5 S1 defects has a vector or Go test that fails on 0709ebb8 and passes after the fix — [build] · no-op passable: no
- **SC-002**: 0 previously passing vectors or tests fail — [ratchet] · no-op passable: yes

## Assumptions

- Contract text changes are limited to the surfaces.md passages the survey named (approve states, republication staleness, program standing, the planner's assign condition).
