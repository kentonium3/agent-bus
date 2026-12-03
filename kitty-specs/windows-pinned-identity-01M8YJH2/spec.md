# Mission Specification: Windows pinned file identity for swap detection

**Mission Branch**: `kitty/mission-windows-pinned-identity-01M8YJH2` (target `fix/125-windows-pinned-identity`, PR into main)
**Created**: 2026-12-03
**Status**: Draft
**Input**: Issue #125, the 2026-12-03 security post-plan audit (21 sites, posted on #125), and lead rulings of 2026-12-03 18:25Z.

**Vehicle**: lean full mission. The previously reviewed `lstatPinned` pattern is disputed and its replacement is new security design.
**Security property under review**: swap/TOCTOU detection on Windows. When a path is replaced between the bus's first observation of it and the later open or re-check, the bus refuses to use it.

## Intent Summary

- **Primary actor:** the agent-bus operator, running install repair, controller service registration, release staging/update, or the hosted-seat feature switch on Windows.
- **Trigger:** a local process with the same user identity replaces a protected file or directory (by rename-replace or delete-and-recreate) between the bus's first observation and its use.
- **Desired outcome:** the bus refuses with its existing unsafe-location (or caller-specific) refusal and changes nothing. It never repairs, trusts or publishes the replacement.
- **Rule:** every "before" observation that a later identity comparison depends on carries an identity captured from the object itself at observation time, never loaded later by path.
- **Boundary:** Unix behaviour and the already-safe rooted (`Root.Lstat` and handle) captures are unchanged. Only the lazy path-based Windows captures that the 2026-12-03 audit classified as vulnerable are in scope.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Repair never changes permissions on a swapped entry (Priority: P1)

An operator runs install repair on Windows. Between repair's observation of an entry and its permission (DACL) fix, another process replaces the entry. Repair refuses and leaves the replacement's permissions untouched.

**Why this priority**: this is the only vulnerable path that mutates state (a DACL write), so a defeat here is more than a missed detection.

**Independent Test**: a Windows test with a hook placed after repair's capture. The hook swaps the entry, and the test expects the refusal and an unchanged DACL on the replacement. Positive control on the same fixture: without the swap, repair fixes the original.

**Acceptance Scenarios**:

1. **Given** an install entry needing repair, **When** it is replaced after repair captures it and before the DACL write, **Then** repair refuses with unsafe-location and the replacement's DACL is byte-identical to before.
2. **Given** the same fixture without a swap, **When** repair runs, **Then** the original entry is repaired.
3. **Given** the install root accepted by repair's evidence check, **When** that root is replaced before repair acts on it, **Then** repair refuses instead of repairing the new root.

### User Story 2 - Service registration, staging and repair evidence refuse a swapped path (Priority: P1)

The controller's service-record read, the staged-release verification and repair's evidence read each observe a path and later open or re-check it. On Windows, a swap in between is refused.

**Why this priority**: each one is a trust decision (which registration to use, which release to activate, which install to repair).

**Independent Test**: one Windows swap test per caller, through a hook after the caller's own capture, each with a same-fixture no-swap positive control.

**Acceptance Scenarios**:

1. **Given** a registration directory, **When** it is replaced after capture, **Then** the directory is reported unsafe and repair returns an error before traversal (FR-011, per the 19:03Z amendment).
2. **Given** a staged release directory, **When** it is replaced after capture, **Then** staging verification refuses.
3. **Given** repair evidence, **When** it is replaced after capture, **Then** the evidence is not accepted.

### User Story 3 - The hosted-feature record fails closed (Priority: P2)

The hosted-seat feature record and its lock (added in 4c) refuse a swapped record or lock. A capture failure on an existing entry is never treated as absence.

**Why this priority**: the feature switch gates hosted seats. It was added recently and has the same flaw plus a fail-open branch.

**Independent Test**: Windows swap tests through hooks for the record read and for the lock's pre-acquire window. A unit test shows that a capture failure other than confirmed absence yields unsafe, not the create branch.

**Acceptance Scenarios**:

1. **Given** a hosted feature record, **When** it is replaced after capture, **Then** the read reports unsafe.
2. **Given** a lock path that exists but cannot be captured, **When** the lock is taken, **Then** the result is unsafe, not the missing-file create branch.
3. **Given** a lock path confirmed absent, **When** the lock is taken, **Then** the create branch runs as today.

### Edge Cases

- A replacement with identical bytes, owner and DACL, where only the file identity differs, must still be refused. Fixtures hold everything except identity equal, so an unrelated refusal cannot pass the test.
- Directories as well as regular files (the units directory, the release directory).
- The original object restored before the second observation: out of scope. The guarantee is refusal when the object at the later open or re-check differs from the captured object (see Assumptions).
- A genuine reparse point (junction or symlink) at the path is still refused by the existing no-follow rules for ordinary file and directory verifiers. The one exception is install-pointer repair, which keeps verifying its supported junction itself. Both paths observe the final component without following it (analysis I7).
- A capture failure (access denied, sharing violation) is distinct from confirmed absence.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | One eager capture primitive | As the bus, I want one platform capture that on Windows opens the path without following a final reparse point and takes type, attributes and file identity from that single handle (on Unix, equivalent to Lstat), so that a "before" observation can never later resolve to a replacement. It works for directories (backup semantics) and for regular files, and it holds the handle only for the capture, with a share mode that never blocks the caller's own later open or rename (both tested). | High | Open | [build] | no |
| FR-002 | Repair DACL path refuses a swap | As an operator, I want repair's permission fix (from the repair.go:80 baseline to the DACL write) to refuse an entry replaced after capture and leave the replacement's DACL unchanged, so that repair never mutates an object it did not inspect. | High | Open | [build] | no |
| FR-003 | Repair evidence and root carry | As an operator, I want repair's evidence read (repair.go:263) to refuse a swapped file, and the install root identity accepted by the evidence check to be the one repair acts on, so that a root replaced between the check and the repair is refused. | High | Open | [build] | no |
| FR-004 | Service registration refuses a swap | As an operator, I want the registration-directory read (record.go:242 baseline) to report a replaced directory as unsafe and exclude its record. | High | Open | [build] | no |
| FR-005 | Staged release refuses a swap | As an operator, I want staged-release verification (stage.go:192 baseline) to refuse a release directory replaced after capture. | High | Open | [build] | no |
| FR-006 | Hosted feature record and lock fail closed | As an operator, I want the hosted-feature record read and lock (hosted_feature.go:131 and 229) to use the new capture, refuse a swap, and treat any capture failure other than confirmed absence as unsafe. | High | Open | [build] | no |
| FR-007 | 4c helper retired | As a maintainer, I want the local `lstatPinned` helper replaced outright by the platform primitive, so that only one capture definition exists. | Medium | Open | [build] | no |
| FR-008 | Per-caller Windows swap tests | As a reviewer, I want one Windows swap test for each FR-002 to FR-006 caller that swaps through a hook placed after the caller's own capture and expects the refusal, each paired with a same-fixture no-swap positive control, so that each path shows red before the fix and green after. | High | Open | [build] | no |
| FR-010 | Staging carries the original release identity | When `stageRelease` first observes an existing final release directory (stage.go:101), carry that identity into verification. Distinguish a swap from corrupt content. A swap returns the existing unsafe-location refusal, leaves the replacement intact, and skips cleanup of the final directory and publication. Exercise the outcome through `stageRelease`. | High | Open | [build] | no |
| FR-011 | A swapped registration directory stops repair | On a `units` identity mismatch at either verified open (record.go:255/272), report the directory as untrusted and return a registration read error. Repair must stop before walking the install tree. Test both opens through repair. Individual untrusted records remain eligible for report and exclusion. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Red-then-green on Windows | For all SC-001 pairs, record Windows CI evidence that the pre-fix swap arm fails its intended assertion and the same-fixture no-swap control passes on that same head. Both arms pass on the fixed head. The hosted fixtures must defeat the legacy lazy ID lookup on the old head as described in the amendment. | Security | High | Open |
| NFR-002 | No regression elsewhere | The full CI matrix (Linux, macOS and Windows go test and vet, and every slice vector gate) is 100% green on the final PR head. | Reliability | High | Open |
| NFR-003 | Size gates | Every touched package stays within its line gate on main (install 8,240 at main 96b1135; others as gated). Any increase needs a lead ruling before merge. | Maintainability | Medium | Open |
| NFR-004 | Production symbol check | A production build (no test tag) contains 0 swap-hook symbols, checked by a build-gate test. | Security | High | Withdrawn |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Rooted captures unchanged | Sites that already use `Root.Lstat`, `Root.Stat` or handle `Stat` stay as they are (for example record.go:286, guard.go, stoprequest.go and snapshot_read.go). | Technical | High | Open |
| C-002 | No contract change | No frozen surface, wire schema or store format changes. Refusals reuse existing codes. | Technical | High | Open |
| C-003 | Unix unchanged | Unix behaviour does not change, because Unix Lstat already captures dev/ino eagerly. | Technical | High | Open |
| C-004 | Codex implements, Sonnet reviews | Codex implements the WPs. Claude Sonnet reviews each WP and gives the final judgment. Reviews are capped at 2 rounds, and every reviewer brief names the security property. | Process | High | Open |

### Key Entities

- **Captured observation**: the type, attributes and file identity of one object, taken together at one time.
- **Swap hook**: a test-only callback invoked immediately after a caller's capture.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: All 8 caller/branch pairs in the plan refuse the Windows swap and pass the paired no-swap control on the fixed head (8 of 8 pairs, 16 passing arms). — [build] · no-op passable: no
- **SC-002**: After a refused repair, the replacement's DACL is unchanged in a byte-for-byte comparison. — [build] · no-op passable: no
- **SC-003**: Re-run the #125 audit of all 21 production sites on the final head and verify eager historical baselines at the lead-approved sites (see the 19:03Z amendment). — [build] · no-op passable: no
- **SC-004**: The full CI matrix is green on the PR head. — [ratchet] · no-op passable: yes (positive control: the SC-001 per-WP red runs on Windows CI)

## Amendments

- **2026-12-03 18:29Z, lead ruling (Decision Moment 01M8YJNVADY4CN39SB3Q5XY8HE): FR-009 and NFR-004 are withdrawn.** Instead of a build tag, each package uses an unexported, package-level swap-hook variable that is nil in production (guarded by one nil check) and set only from that package's own `_test.go`. Code outside the package cannot set an unexported variable, so there is nothing to compile out. Plain `go test ./...` runs the swap tests on every OS (they skip off Windows), with no new tag, CI step or symbol gate. FR-008's tests use this seam.

- **2026-12-03, post-plan security review fold (Codex gpt-6.2-astra high, round 1 of plan).** FR-010 and FR-011 refine FR-004, FR-005 and User Story 2. The registration directory itself must report unsafe and return an error that stops repair before the tree walk. Report-and-exclude applies to individual records. Staging must propagate swap refusal through `stageRelease`, with the replacement left intact. Verified corrupt content remains eligible for the existing recovery path.
- **2026-12-03, post-plan security review fold (Codex gpt-6.2-astra high, round 1 of plan).** FR-012 and FR-013 extend FR-002 and FR-003 to the journal fallback, walk classification and the early-return managed-file branch. FR-008 covers the 11 pairs listed in the plan. NFR-003 uses the executable gates, including install at 8,240. The plan flags projected size overruns for lead ruling.
- **2026-12-03, post-plan security review fold (Codex gpt-6.2-astra high, round 1 of plan).** For each hosted red case, place the old-head hook between the path `Lstat` and the ignored self-comparison in `lstatPinned`. In the swap arm the lazy reopen must cache the twin's identity, while in the no-swap arm it caches the original. Check that the initial stat was lazy and that the cached ID matches the intended object. This exercises the split observation without relying on a sharing violation or a later lazy retry under a verifier or lock handle. After the fix, invoke the hook after the coherent capture closes its handle. Record the old-head swap failure and passing unchanged control on Windows CI for both hosted cases. The capture-error test must assert that lock acquisition was never attempted.

- **2026-12-03 18:45Z, lead scope ruling.** Ship the eager capture primitive and the five original baselines: `repair.go:80` through the DACL write, `repair.go:263` through the evidence read with the accepted root carried into `fix(root)`, `record.go:242`, `stage.go:192`, and `hosted_feature.go:131/229`. Keep the hosted fail-closed fix, the round-1 staging carry (FR-010), the stop on a `units` mismatch (FR-011), and their eight Windows swap/control pairs. For SC-003, re-run the #125 audit and require eager baselines at the in-scope sites.
  - Defer FR-012, FR-013, and all six items (a–f) from post-plan round 2 to #126, **install/repair identity hand-offs (same-UID class)**, related to #119, rare and unscheduled. The directories are owner-only, so a mid-operation swap requires a same-UID process. D73 places hostile same-UID code outside the bus's boundary. #125 makes each in-scope caller's own check fail closed on a mismatch.
  - Keep the narrowed enumeration assumption below. The lead accepted enumeration as candidate-name discovery, with the first trusted per-child observation at rooted capture. Implementing FR-012's journal and traversal-parent bindings and any further review of those seams belongs to #126.
  - Raise the platform gate from 1,870 to 1,910 under NFR-003 with the reason `#125 Windows eager identity primitive`. The platform WP owns the edit to `internal/buildgate/gates_test.go`.
- Re-plan, 2026-12-03 19:00Z (Kent's ruling (a), relayed by the lead): three requirement rows were moved out of the Functional Requirements table into this section. Spec Kitty treats every row in that table as in scope regardless of its Status column, so withdrawn and deferred rows blocked finalize-tasks. The cause was our own planning sequence (requirements removed after spec-commit), not a tool defect. The IDs are kept for traceability:
  - Withdrawn, was FR-009 ("Test hook absent from production"): As a maintainer, I want the swap hooks compiled out of production builds by a build tag, so that production binaries carry no test seam. Withdrawn by the lead's ruling (Decision Moment 01M8YJNVADY4CN39SB3Q5XY8HE); see the 18:29Z amendment above.
  - Deferred to #126, was FR-012 ("Repair binds journal evidence and walk classification"): Enumerate the journal and install tree through verified directory roots or handles. Compare identities at reopen or use, and use the captured entry's type for classification before fix and the same identity for repair and descent. Refuse substituted journal evidence and walk entries. Any observation that cannot be bound in one seam requires a stated assumption and lead review.
  - Deferred to #126, was FR-013 ("Managed-file check keeps metadata-only access"): The Windows managed-file branch (repair.go:108) checks the captured identity and owner-only DACL on one no-follow handle using the existing metadata-only access. Give this branch its own unchanged-file acceptance and swap-refusal pair.

- **2026-12-03 19:03Z, analysis remediation approved by the lead.** FR-011 supersedes User Story 2 scenario 1. A registration-directory mismatch is reported as unsafe and returns an error that stops repair before traversal. Report-and-exclude still applies to individual records. SC-003 retraces all 21 sites in the #125 audit. Its eager-baseline acceptance check applies only to the sites retained by the 18:45Z lead scope ruling. The hook seam from the 18:29Z ruling uses one unexported package-level variable per caller, with distinct variables when callers share a package.

## Assumptions

- The guarantee is endpoint identity: the bus refuses when the object at the later open or re-check differs from the captured object. A transient swap restored before the second observation is out of scope, since namespace stability would be a separate design.
- **Rare ID reuse.** The Windows endpoint comparison assumes the filesystem keeps volume serial and file index distinct for the objects across the compare interval. After deletion, a recreated object may reuse the original ID. Fixtures establish distinct IDs only for the objects they create.
- **Lead review required for the enumeration boundary (FR-012).** On Windows, a directory listing supplies candidate names and the first trusted per-child observation is an eager `Root.Lstat` under the verified parent, before its type or contents are trusted. This leaves replacement of a child between name enumeration and its first rooted capture outside the per-child guarantee. Binding the journal directory and traversal parents to their trusted observations is deferred to #126 and is not delivered by this mission (analysis I5, 2026-12-03).
  The 18:45Z ruling accepts the candidate-name boundary. The parent-binding work and its review are deferred with FR-012.
- Windows CI can produce distinct file identities by rename-replace (`MoveFileEx` with replace-existing). In-place writes preserve identity and are not used as swap fixtures.
- The hosted lock's relevant swap window is before lock acquisition, because the held lock denies delete sharing.

## Out of Scope

- **Non-goal (A-B-A, accepted by the lead 2026-12-03 18:28Z):** a transient swap that is restored before the re-check is not detected. The guarantee is endpoint identity only.

- Harness oracles under `internal/contracttest`, which the audit classed SAFE or N/A. The exception is an existing repair test oracle that reuses lazy `os.Lstat`; it is corrected only if it would hide a regression.
- Namespace stability across an operation, and name-based removals after a successful re-check.
