# Mission Specification: Slice 6c: machine registration, update, remove and repair

**Mission Branch**: `kitty/mission-slice-6c-machine-01M8TQB2`, landing on `feat/slice-6c-machine` from `main` at `e7355a33`  
**Created**: 2026-12-02  
**Status**: Draft  
**Input**: `mission-input-6c.md`, lead rulings G1–G9 of 2026-12-02 06:32Z, post-plan CR-1 approval, and the binding 07:08Z rulings on reuse, removal and repair. Design references are the install component and CLI catalogue in `docs/design/target-design.md`, slice 6 in `docs/design/slice-plan.md`, and the contract standard and slice-6 surfaces in `docs/design/`.

## Intent Summary (confirmed)

The bus operator can register suites on one install, update their shared binary together, and remove one suite's registration or the whole install while preserving bus data. The operator can also restore owner-only protection and reclaim space from obsolete install assets. Slice 6c builds on the shared release pointer and approval journal from 6a and the service ownership, stop, start and readiness behavior from 6b.

### Discovery answers

The original seven decisions are recorded in `decisions/`. The removal and repair answers below incorporate the 07:08Z amendments.

| Slot key | Answered by mission input |
|---|---|
| `specify.scope.boundary` | §1 and G1–G6 cover registration, machine plan and apply, remove, repair, the two G5 follow-ups and the Windows ACL audit. Endpoint move is deferred to slice 7. |
| `specify.machine.registration` | G1 makes the existing unit record the registration. `install register --root <bus>` records a suite without a unit as manager `none`. The next plan lists it in place. |
| `specify.machine.apply` | G2 gives the commands without `--root` machine scope. Stop owned running controllers, switch once, then restart and check each. List per-suite store work with exact commands. A foreign running controller blocks the whole plan. CR-1 supersedes D57 for rootless apply with a running owned unit. |
| `specify.install.remove` | G3 requires a preview and digest approval for either scope. Remove install-owned assets and preserve bus data. Scoped removal is journalled and resumable from status. Whole-install removal is completable by re-running the plan and removes the install root last. |
| `specify.install.repair` | G4 requires owner-only repair of the install root tree and the credential store, plus bounded pruning, without approval. Repair can be repeated after interruption. |
| `specify.windows.acl` | G6 requires the protected DACL audit and Windows CI evidence. The rename fallback gets write-through if the change is small, with a documented limit otherwise. The ordinary-user check is manual. |
| `specify.contract.codes` | G7–G9 require slice-6 schema and vector coverage, the slice-1 runtime catalogue, pinned freeze rows, 3-OS CI, install ownership and isolated test roots. |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Register suites and update their shared release (Priority: P1)

An operator updates one installed binary for every registered suite without moving any suite or performing store work in the machine update.

**Why this priority** — One approved update coordinates all the controllers that share the binary.

**Independent Test** — Use one install with two running owned suites, a stopped suite without a unit and an inactive managed suite. Register the suite without a unit, preview a compatible release, and apply the preview’s command.

**Acceptance Scenarios**

1. **Given** two suites already registered by `controller start` and a third with no unit, **When** the operator runs `install register --root <bus>` for the third, **Then** the next rootless `install plan` lists those suites, including manager `none` for the third, with their bus roots and data in place (D6-L-11).
2. **Given** a pinned release and an approved machine plan, **When** the operator applies it, **Then** each running owned controller is stopped before the shared release switches once. Each stopped controller is started again and checked for readiness before success is reported. Initially stopped suites, including the inactive managed unit, stay stopped. The journal shows the sequence and each affected suite’s outcome.
3. **Given** registered suites requiring migration or restore, **When** the operator previews a machine update, **Then** the plan names those suites and provides each exact store-scoped command. Machine apply performs zero store migrations or restores. An eligible release can support a lower store format. A target release version below the installed floor is refused at preview, even with a compatible snapshot.
4. **Given** the same update fixture with one registered suite running a foreign controller, **When** the operator plans the update, **Then** the whole plan is refused with the affected suite and a stop instruction before any suite or install state changes. After the operator stops that controller, planning succeeds on the same fixture.

### User Story 2 - Remove a suite or the whole install (Priority: P1)

An operator sees the effect of removal before approving it and can recover after an interruption.

**Why this priority** — Bus data must survive even when the operator removes all installed software.

**Independent Test** — Run both removal forms against separate copies of a two-suite fixture with store, credential, endpoint and installed-asset markers. Interrupt scoped removal and run the command from status. Interrupt whole-install removal before and after its in-root journal is deleted and finish by re-running the plan. On Windows, preview from the installed binary and apply from another copy.

**Acceptance Scenarios**

1. **Given** two registered suites, **When** the operator previews and approves removal with `--root <bus>`, **Then** the preview lists what will be removed and kept. The approved run stops the selected owned controller, removes its unit and record, and drops that suite from the next machine plan. The other suite and shared install assets remain available.
2. **Given** an install with registered suites and provider assets, **When** the operator approves whole-install removal, **Then** the suites are removed first, followed by the installed wake and skill assets, pointer, releases and journals, and finally the install root. For both forms, all suites' stores, credentials and endpoints remain intact in place.
3. **Given** an interrupted approved scoped removal, **When** the operator runs `install status`, **Then** it reports observed effects and the original resume command (D6-L-15). Running that command completes the scoped removal.
4. **Given** an interrupted approved whole-install removal, **When** the operator re-runs the approved command, **Then** it completes the remaining targets while the in-root journal exists. If only final cleanup remains after the journal is deleted, the operator previews and approves those remaining targets. If interrupted after unlinking `install.lock` but before deleting the root, the old approval is stale, fresh approval for the empty root completes cleanup in one invocation, and the next run returns `unchanged`. An absent install root means removal is complete.

### User Story 3 - Repair private paths and prune obsolete assets (Priority: P2)

An operator restores required privacy and reclaims disk space in one operation.

**Why this priority** — Loose permissions expose private files. Bounded retention preserves recent audit history and the previous release for recovery.

**Independent Test** — Use a fixture with repairable permissions, current and previous releases, an older release, 20 recent closed journals, an older apply journal linked by the pointer, an unrelated older journal and a stale installer copy. Use a separate variant with a protected path that cannot be repaired. On Windows, verify repair succeeds on a healthy install and restores the protected owner-only DACL on a `current` junction that needs correction.

**Acceptance Scenarios**

1. **Given** the repairable fixture, **When** the operator runs `install repair` without approval, **Then** the install root tree and credential store have owner-only protection. The current and previous releases, newest 20 closed journals and the pointer-linked apply journal remain. Repair removes the older release, unrelated older journal and stale copy. The result lists every changed and removed path, and requested rollback still works after the open operation completes.
2. **Given** an unfixable protected path, **When** the operator runs repair, **Then** the result is `protected_path_unsafe` with the path, its role, accumulated permission changes and the action to take. Pruning has yet to begin.

### Edge Cases

- Owned controllers with activation pending follow the 6b quiescence rules. With a held store lock on Windows, the task must be Running and its last run must correlate with the controller run record. Ambiguous ownership is refused as busy before effects. Drift caught at the approval recheck causes zero update or removal effects and returns a replacement plan when available. If store evidence drifts later, after stops and before publication, the pointer stays unchanged. Apply finalizes every stopped suite by attempting restart and readiness and reports the observed outcomes.
- If an update is interrupted after controllers stop, status returns the original resume command. On a terminal update result, every stopped controller gets the 6b restart and readiness handling. If the update otherwise succeeded and readiness is unconfirmed, the release stays applied and the result is `service_unverified` with a start command for each affected suite. A failed update keeps its failure result and reports per-suite restart outcomes.
- The failed-update contract distinguishes staging failure with the active release untouched, incomplete effects with a resume command, a failed check with verified restoration, and an unverified rollback with an action that fits the reason.
- Removal never stops or removes a foreign unit. If the requested removal cannot preserve bus data, including data located under a removal target, it refuses before deletion. Each selected provider file is bound by its content digest and rechecked before unlinking, including when re-running the approved command. Unknown children in a selected directory cause refusal. On Windows the installed binary can preview whole removal. Run the approved arguments from another copy outside the tree so the installed image can be deleted.
- An unreadable old journal known to be closed must not hide an actual open operation. A journal whose state cannot be established must not be treated as closed. Repair preserves open journals and the files needed to resume them.
- If the new release fails its check and the previous release is damaged, the result cannot claim verified restoration. Following the stated recovery action must be possible from the reported state.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Register a suite (G1) | As an operator, I want `controller start`'s record under `<install-root>/units/` to be the registration, and `install register --root <bus>` to write the same kind of record with manager `none` for a suite without a unit, so both appear in the next machine plan without moving bus data. This record is the only registry. | High | Open | [build] | no |
| FR-002 | Preview a machine update (G2) | As an operator, I want rootless `install plan` to list every registered suite and give numbered release and scope choices with the approver, digest and exact apply command. It lists suites requiring migration or restore with their exact `--root` commands, so I can approve the binary update and handle each store separately. The machine choice is subject to the existing release-version floor. | High | Open | [build] | no |
| FR-003 | Foreign controller (G2) | As an operator, I want a running foreign controller for any registered suite to refuse the entire machine plan with `busy` and a stop instruction, and to prevent apply effects if present at approval recheck, so install never stops a controller it does not own. | High | Open | [build] | no |
| FR-004 | Apply to the machine (G2) | As an operator, I want the approved rootless `install apply` to stop and quiesce each running owned controller, switch the verified release once, and then restart and check readiness for each stopped suite. The update performs no migration or restore and leaves initially stopped suites stopped. CR-1 supersedes D57’s manual restart outcome for rootless apply with a running owned unit. | High | Open | [build] | no |
| FR-005 | Recover a machine update (G2) | As an operator, I want every update step journalled with per-suite stop and restart outcomes, so I can resume an interrupted update from status and know which suites are ready. Machine and scoped apply use one root-parameterized finalization loop. The scoped contract and the four failed-update outcomes retain their existing meanings. | High | Open | [build] | no |
| FR-006 | Approve removal (G3) | As an operator, I want `install remove`, with or without `--root <bus>`, to preview exactly what will be removed and kept, with an approval digest and exact command. A new removal requires `--approve <digest> --yes` for the current plan, so an absent or stale approval cannot delete assets. Approval binds the content digest of each selected provider file. Removal rechecks each digest before unlinking and refuses unknown children in selected directories. | High | Open | [build] | no |
| FR-007 | Remove one suite (G3) | As an operator, I want approved `install remove --root <bus>` to stop the selected owned controller if running and remove its unit if present and its registration record, so I can unregister one suite while retaining its store, credentials and endpoint and leaving other suites and shared install assets in place. | High | Open | [build] | no |
| FR-008 | Remove the install (G3) | As an operator, I want approved rootless `install remove` to remove every registered suite as in FR-007, then the installed wake and skill provider assets, pointer, releases, journals and remaining install metadata, and the install root last. Whole-install removal is completable by re-running the plan. An absent install root means removal is complete. Every bus store, credential and endpoint stays in place. | High | Open | [build] | no |
| FR-009 | Resume scoped removal (G3) | As an operator, I want scoped removal effects recorded in the in-root journal and `install status` to return the observed effects and original resume command while scoped removal is open, so I can run that command to complete approved removal of one suite. | High | Open | [build] | no |
| FR-010 | Restore owner-only protection (G4) | As an operator, I want `install repair` to check and correct permissions on the install root tree and credential store without approval, so protected paths are owner-only on Unix and have a protected owner-only DACL on Windows. An unfixable path returns the CLI-only, non-retryable `protected_path_unsafe` refusal (exit 2), with `data.path`, `data.role`, accumulated `data.permissions` and an instruction to repair ownership and permissions, then retry. | High | Open | [build] | no |
| FR-011 | Prune and report (G4) | As an operator, I want repair to retain the current and previous releases, the newest 20 closed journals, the journal named by the install pointer whenever a previous release exists, open journals and their dependencies, and the executing installer. It prunes other eligible older releases and journals and stale installer copies, and lists every permission change and deletion. If permissions were corrected and `current` disagrees with `install-pointer.json`, repair reports the completed corrections and skips all pruning, directing the operator to run `agent-bus install status` for the same install root. Its only work is permission repair and pruning. | High | Open | [build] | no |
| FR-012 | Tolerate unreadable closed history (G5) | As an operator, I want open-operation lookup to tolerate an unreadable old journal known to be closed, so status can still report a real open operation and its resume command in the same history. | Medium | Open | [build] | no |
| FR-013 | Feasible failed-update recovery (G5, PM-9) | As an operator, I want a failed release check with a damaged previous release to return a schema-supported refusal and a recovery action I can carry out. If advised to update forward, the failed operation must already be in a terminal state that allows the next approved update. Acceptance checks the envelope and attempts the advised action. | High | Open | [ratchet] | yes — the same fixture with a complete previous release must report verified compensation |
| FR-014 | Windows ACL audit (G6) | As a maintainer, I want one audit that lists every path covered by the platform's owner-only rule and ensures it is created with the protected DACL. Windows CI checks each path with `CheckOwnerOnly` at the relevant points in a full install, configure, start and remove, while it exists. Close kentonium3/agent-bus#21 with that evidence and keep ordinary-user acceptance manual. | High | Open | [ratchet] | no |
| FR-015 | Contract additions (G7) | As a maintainer, I want slice-6 response schemas and vectors for `install.register`, `install.remove`, `install.repair` and the machine variants of `install.plan` and `install.apply`, plus the removal journal steps and affected record and response contracts. Update the `protected_path_unsafe` wording in the contract standard and catalogue to cover the install root tree and credential store, and add the code to the slice-1 runtime catalogue with coverage delegated to slice 6. Append freeze rows after the current main tip with the pin and the whole-install G3 amendment. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Three-OS CI | Slice-6c contract vectors run on Linux, macOS and Windows. Each CI runner runs the real-manager steps under the 6b `AGENT_BUS_SERVICE_SMOKE` opt-in or records a gap allowed by 6b's prerequisite rules. All required checks pass on all three OSes. | Reliability | High | Open |
| NFR-002 | Contract regression coverage | All existing contract vectors pass, subject to pinned freeze changes. Each new code has one catalogue entry and at least one slice-6 vector. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Scope | G1–G9 are binding. G5 includes only unreadable closed history and PM-9 from kentonium3/agent-bus#82. Endpoint move is deferred to slice 7. The existing per-suite store scope stays on `--root`. Excluded follow-ups include the rest of kentonium3/agent-bus#82 and kentonium3/agent-bus#99. | Business | High | Open |
| C-002 | Install ownership (G8) | The registration, machine update, removal and repair behavior belongs to `internal/install`. Zero new top-level packages. An install subpackage requires a one-line design reason. WP08 measures the install count after WP02–07, sets the gate at the measured count plus about 3% and pins it in D62. WP01 owns the initial contract and vector pins. | Technical | High | Open |
| C-003 | No live machines (G9) | Every run uses temporary roots and, for service activity, the existing test-only unit prefix and allocation rules. Zero live installs, suites or real units are touched. | Business | High | Open |
| C-004 | Lean rule | Deliver working behavior sized for normal use, data preservation and security, including secret protection. Give rare corners a short documented limit, clear refusal or follow-up. | Business | High | Open |
| C-005 | Contracts first | Define the new schemas and vectors before product changes. Keep existing contract behavior outside the pinned changes, using the existing `native_abs_path` definition where the OS consumes a path. | Technical | High | Open |
| C-006 | Windows fallback durability (G6) | The Windows atomic replacement fallback from `MoveFileEx` to `Root.Rename` gains verified write-through if the change is small. Otherwise the audit documents the accepted durability limit. | Technical | Medium | Open |
| C-007 | Same-user hard links | Repair only tightens access to owner-only. A same-user hard-link alias outside the repair tree may receive the same tighter permissions. This is the 6b boundary. | Technical | Medium | Open |

### Key Entities

- **Suite registration** — A bus root belongs to an install when it has a unit record there, including a record for a suite without a service unit.
- **Machine plan** — An approval choice for one shared release and all registered suites, with separate commands for any per-suite store work.
- **Operation journal** — The in-root record of approval and observed effects. Updates, rollback and scoped removal also record the exact resume command. Closed entries supply the audit history.
- **Protected paths** — The install root tree and credential store whose access must be restricted to the owner.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Both running owned suites, the suite registered without a unit and the inactive managed unit appear in the next preview. One approved update switches the release once, confirms readiness for both running suites, leaves the inactive managed unit inactive and moves zero bus roots or stores. — [build] · no-op passable: no
- **SC-002**: Introducing one foreign controller into that fixture yields zero install and suite changes. Removing that blocker makes the same plan available. — [build] · no-op passable: no
- **SC-003**: Scoped removal completes after an interruption using the command shown by status. Whole-install removal completes by re-running the plan, including final cleanup after journal deletion, and deletes the install root last. On Windows an outside copy deletes the installed binary. In both fixtures, 100% of bus stores, credentials and endpoints remain in place. — [build] · no-op passable: no
- **SC-004**: Repair restores owner-only protection to every repairable protected path in the fixture, keeps both designated releases, the newest 20 closed journals and the older pointer-linked journal, and reports every change and deletion. The unrelated older journal is pruned and requested rollback succeeds. — [build] · no-op passable: no
- **SC-005**: The damaged-previous-release fixture returns one valid refusal with an action the operator can perform. With a complete previous release, the same failed-update fixture reports verified recovery. — [ratchet] · no-op passable: yes
- **SC-006**: The mission passes required checks on all three supported operating systems, with Windows evidence covering 100% of audited owner-only paths. — [build] · no-op passable: no

## Assumptions

- Suites share the existing install pointer through their unit records. Existing wake files record the executable that ran configure, which may be outside the current pointer. Machine update leaves caller-owned wake and skill outputs in place.
- The Windows runner supplies automated ACL evidence. The ordinary-user check remains a separate manual acceptance step under operator control.
