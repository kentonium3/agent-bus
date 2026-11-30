# Mission Specification: Worktree workspace identity and attach policy wedge

**Mission Branch**: `kitty/mission-worktree-workspace-01M8PZTV` (target `fix/worktree-workspace`, then one PR to `main`)
**Created**: 2026-11-30
**Status**: Draft
**Input**: agent-bus #29 items J2-4 and R1-9. Lead rulings 2026-11-30 19:44Z (Kent may override).

## Intent Summary

Under first-use workspace mapping, the first workspace reference an agent's base sends for a project is approved automatically. Every other reference stops at `choosing_workspace` and needs the operator. The CLI derives the reference from the nearest ancestor containing `.git`. A linked git worktree has a `.git` file, so each worktree is its own workspace. Every Spec Kitty lane, coordination and integration worktree after the first therefore stops for operator approval (J2-4).

Separately, when a project's policy changes while a session is gone, a continuity rejoin answers `awaiting_acknowledgement` with the replacement policy and no session. Attach expects `joined` and turns this success into `outcome_unknown`, which wedges the restarted attach (R1-9).

This mission:
- **Main-worktree identity.** A linked worktree resolves to its main worktree's root through the linked worktree's `commondir`, so every worktree of one clone sends the same reference. Every other case keeps today's rule. A linked worktree whose main clone is missing or unreadable also keeps today's rule and never fails the join.
- **Non-git cases documented.** With no `.git` anywhere the reference is the current directory, so subdirectories differ. An ancestor `.git` (a dotfiles repository in a home directory) folds every directory below it into one reference. Both are written into the contract with no behaviour change.
- **Attach handles a policy-changed continuity reply.** A continuity rejoin that answers `awaiting_acknowledgement` with no session is handled like the fresh-join poll state: the policy is presented and acknowledged, then the join continues to a live, rebound session.

Primary actors: agents running in git worktrees, and the operator. Trigger: a join from any worktree of an already-mapped clone; a restarted attach after a policy change. Outcome: no operator approval for worktrees of an approved clone; the attach resumes. Invariant: the reference never proves anything (it is client-supplied); the binding stays the authenticated base.

Accepted cost: a mapping recorded earlier from a linked worktree's own path stops matching once, so that worktree's next join enters `choosing_workspace` one time.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A second worktree joins without approval (Priority: P1)

**Why this priority**: J2-4; every Spec Kitty mission creates new lane worktrees.

**Independent Test**: Map a project from a clone's main worktree, then join from a linked worktree of the same clone.

**Acceptance Scenarios**:

1. **Given** a base mapped to a project from a clone's main worktree, **When** an agent joins from a linked worktree of that clone, **Then** the CLI sends the main worktree's reference and the join proceeds without `choosing_workspace`.
2. **Given** a linked worktree whose `.git` file names a relative gitdir, or whose gitdir has a relative `commondir`, **When** the reference is derived, **Then** it equals the main worktree's reference.
3. **Given** a linked worktree whose main clone was moved or deleted (unreadable `commondir` or gitdir), **When** the reference is derived, **Then** it falls back to today's rule (the linked worktree's own root) and the join is not refused by the CLI.
4. **Given** Windows real paths with a drive letter or a UNC prefix, **When** the reference is derived, **Then** the same rules hold.
5. **Given** a `.git` directory, a `.git` file without `commondir` (separate git dir, submodule), or no `.git`, **When** the reference is derived, **Then** it is unchanged from today.

### User Story 2 - A restarted attach survives a policy change (Priority: P1)

**Why this priority**: R1-9; a restarted attach can wedge in normal use whenever policy changes during an outage.

**Independent Test**: A gone session, a policy change, then attach's continuity rejoin.

**Acceptance Scenarios**:

1. **Given** a session gone while its project's policy changed, **When** attach's continuity rejoin returns `awaiting_acknowledgement` with the replacement policy and a null session, **Then** attach presents and acknowledges the policy and continues to a live session bound to the conversation, with no `outcome_unknown`.
2. **Given** the same reply to a non-attach rotation, **Then** behaviour is unchanged.

### Edge Cases

- A worktree inside another repository's working tree (nested): the nearest `.git` wins, as today.
- A `commondir` that resolves to a directory without a parent working tree (a bare main repository): fall back to today's rule.
- Symlinked paths: resolved before hashing, as today.
- Non-git directories and an ancestor `.git`: documented only.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Linked worktree resolves to the main worktree | As an agent in a linked worktree, I want my workspace reference to be the main worktree root's reference, derived from the worktree's gitdir `commondir`, so a mapped clone's worktrees join without approval. | High | Open | [build] | no — a test with a real `git worktree add` layout expects equal references for main and linked worktrees |
| FR-002 | Relative paths and Windows paths | As an agent, I want relative gitdir and relative commondir values, and Windows drive-letter and UNC real paths, to resolve the same way. | High | Open | [build] | no — table tests for each form fail on today's rule |
| FR-003 | Fallback never fails the join | As an agent whose main clone moved or was deleted, I want the reference to fall back to today's rule rather than an error. | High | Open | [build] | no — a test deletes the main repository's worktree metadata and expects the linked root's reference and no error |
| FR-004 | Other layouts unchanged | As an agent, I want a `.git` directory, a `.git` file without `commondir`, a bare main repository, and no `.git` to keep today's reference. | High | Open | [ratchet] | no — paired tests on the same fixtures as FR-001 |
| FR-005 | Contract states the rule and the edge cases | As a reader, I want slice-1 surfaces.md "Workspace choices" to state the main-worktree rule, the fallback, the one-time re-approval for old linked-worktree mappings, and the two non-git edge cases, with a freeze row. | Medium | Open | [build] | no — the text and row are reviewed and the freeze gate lists the row |
| FR-006 | Attach accepts a policy-changed continuity reply | As an agent restarting attach, I want a continuity rejoin answering `awaiting_acknowledgement` with a null session to proceed through acknowledgement to a live, rebound session. | High | Open | [build] | no — a test through a live rebound session fails today with `outcome_unknown` |
| FR-007 | Other rotations unchanged | As an agent, I want non-attach rotations to keep requiring a `joined` reply with the same session. | Medium | Open | [ratchet] | no — the existing rotation tests stay green |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Local only | Reference derivation reads only local files (no git executable, no network) and adds at most 5 file reads per join. | Performance | High | Open |
| NFR-002 | Size gates | cli at or under 4,100 (raised by the lead for this mission; the measured number is reported); other components within their gates. | Maintainability | High | Open |
| NFR-003 | Gates green | `go test ./...`, vet on linux, darwin and windows, hygiene, contract validate and both managed vectorgates with zero gaps; the PR's 3-OS CI green. | Quality | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No wire change | `session.join` and its schemas are unchanged; the reference stays opaque and client-supplied. | Technical | High | Open |
| C-002 | Scope | Only J2-4 and R1-9; the other #29 items stay open. | Process | High | Open |
| C-003 | Contract changes recorded | Text changes go through a freeze row. | Process | High | Open |
| C-004 | Public-repo hygiene | Test paths are placeholders; no real host names, user names or addresses. | Security | High | Open |
| C-005 | Agent safety | Codex implements in a workspace-write sandbox limited to the git dirs and runs no Spec Kitty command; no tests touch the live bus. | Process | High | Open |

### Key Entities

- **Workspace reference**: unpadded base64url SHA-256 of a resolved real root path; opaque to the server.
- **Main worktree root**: the parent of a clone's common git directory when that directory is a `.git` inside a working tree.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A Spec Kitty mission's lane and coordination worktrees of an approved clone join with zero operator approvals — [build] · no-op passable: no
- **SC-002**: A restarted attach after a policy change reaches a live session without operator action beyond acknowledging the policy — [build] · no-op passable: no
- **SC-003**: No join fails because of the derivation, including with a missing main clone — [build] · no-op passable: no

## Assumptions

- Existing mappings from main worktrees are unaffected; mappings from linked worktrees re-approve once.
- Git's linked-worktree layout (`.git` file with `gitdir:`, a `commondir` file in the per-worktree git dir) is stable across supported git versions.
