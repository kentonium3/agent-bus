# Mission Specification: Slice 6a: release, pointer, update and rollback

**Mission Branch**: minted at create (`kitty/mission-slice-6a-release-update-01M8RGJ9`), landing on `feat/slice-6a-release-update` (cut from `main` at fa4bdf7d), then one PR to `main`
**Created**: 2026-12-01
**Status**: Draft
**Input**:
- the phase-5 mission input for slice 6a (the operator's answer to every discovery question);
- `docs/design/slice-plan.md` "Slice 6", cut by the lead's rulings of 2026-12-01 (D1, D2, D5, D6, D7);
- `docs/design/target-design.md` (component install, the command catalogue, machine files), `docs/design/contract-standard.md` (the failed-update results, the install codes), `docs/design/data-model.md` (rollback across a store migration).

## Intent Summary (confirmed)

Brief-intake mode: the mission input is the brief. The operator is not asked in session, by standing rule. Each discovery answer is recorded as a resolved Decision Moment (`decisions/`).

- **Primary actor:** the bus operator, who installs the agent-bus binary on a machine, updates it to a new release, and rolls it back.
- **Trigger:** the operator has a new release (in a local directory, or published as this repository's GitHub release) and its sha256, obtained out of band.
- **Outcome:**
  - `install plan` shows what an update would do, with numbered release and scope choices, each with its approver and exact command.
  - `install apply` stages the release, switches the one pointer, migrates the bus store when the chosen scope says so, checks the new release, and either finishes or puts the previous release back.
  - `install status` and `install verify` say what is active and whether an operation is unfinished, with the original command that resumes it.
  - `install rollback` returns to the previous release.
- **Invariants:**
  - Trust comes only from the operator's pin. A release never vouches for itself (D2).
  - Every step is journalled after its check, so a re-run of the identical command resumes an interrupted operation.
  - A rollback never carries newer store data back to an older binary. After a store migration, a rollback restores the pre-migration snapshot only while nothing has been written since (D1).
  - Outstanding work survives a failed update: a pending delivery stays pending and an open obligation stays open (XV-27).
- **Boundaries:**
  - 6a builds no service units, `controller start` or `stop`, `install repair`, `install remove`, `endpoint move`, D6-L-11 (suite registration) or kentonium3/agent-bus#21. These are slice 6b. 6a reports `restart_required` as the seam 6b uses.
  - No live installs: every test and rehearsal uses temporary roots (D5).
  - Install's size gate is 5,200 lines. Other gates are not raised without a lead ruling, and code is not squeezed to fit one.

### Discovery answers (from the mission input)

| Decision | Answer |
|---|---|
| Scope boundary | 6a: `install plan`, `apply`, `status`, `verify`, `rollback`; the pointer and journal records; the release manifest; a new slice-6 contract package. 6b: the rest of slice 6. |
| Trust (D2) | An operator-pinned sha256. Sources are a local directory or this repository's GitHub release over HTTPS. A missing pin gives `approval_required`, never a fetch-and-trust. `release_untrusted` means a digest mismatch. No signing (kentonium3/agent-bus#75). |
| Rollback (D1) | (a) No store-format change: a pointer flip back, no restore, no credential revocation. (b) The update migrated the store: restore the pre-migration snapshot only while the store generation equals `generation_after`, otherwise refuse with `rollback_unverified` and the next step "forward fix". The lighter restore epoch (CR-S5-7) is out of scope. |
| Approvals (D7, D6-L-15) | The operator approves a digest of the chosen release and scope, recorded in the journal. A changed plan gives `approval_stale`. Without `--yes`, `approval_required` with numbered choices. `install status` returns the original resume command, never `install repair`. |
| Live testing (D5) | None. Temporary roots only. |
| Operation names (D6) | `install.*`. The example name `update.apply` in the contract standard gets a recorded erratum. |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - First install and a planned update (Priority: P1)

An operator installs a release on a machine, then updates to a newer one. Each change is planned, approved by digest, and applied behind one pointer.

**Why this priority**: it is the core of the slice; every other story depends on a release being installed through the pointer.

**Independent Test**: from an empty temporary install root, plan and apply a release from a local directory, then plan and apply a second release; the pointer names the second release and the first is kept as the previous one.

**Acceptance Scenarios**:
1. **Given** an empty install root and a local release with its pinned sha256, **When** the operator runs `install plan`, **Then** the result lists numbered release and scope choices, each with its approver and the exact `install apply` command carrying the plan digest.
2. **Given** that plan, **When** the operator runs the listed command, **Then** the release is staged and verified, the pointer is created, the approval is recorded in the journal, and the result is `ok`.
3. **Given** an installed release, **When** the operator applies a newer release with the bus root in scope and the store needs a migration, **Then** the store is snapshotted and migrated by the new release, the new release passes its check, and the result is `restart_required` with the restart command.
4. **Given** a plan, **When** the operator runs `install apply` without `--yes`, **Then** the result is `approval_required` with the numbered choices and nothing changes.
5. **Given** an approval for one plan, **When** the active release or the chosen release has changed before apply, **Then** the result is `approval_stale` and nothing changes.

### User Story 2 - Trust comes from the operator's pin (Priority: P1)

**Why this priority**: a release that can vouch for itself makes the installer an execution path for anyone who can publish a file.

**Independent Test**: plan with no pin, a wrong pin and the right pin; only the right pin yields an approvable plan.

**Acceptance Scenarios**:
1. **Given** a source and no pin, **When** the operator plans, **Then** the result is `approval_required` and its choice asks the operator for the sha256; nothing is staged and nothing is trusted.
2. **Given** a pin that does not match the manifest, **When** the operator plans or applies, **Then** the result is `release_untrusted` and nothing changes.
3. **Given** a pinned manifest whose binary for this platform does not match its recorded digest, **When** the operator applies, **Then** the result is `staging_failed`, and the current release is untouched.
4. **Given** the GitHub release source, **When** it cannot be reached, **Then** the result is `source_unreachable` and nothing changes.

### User Story 3 - A failed update is safe and says what can be relied on (Priority: P1)

**Why this priority**: the four failed-update results are the operator's guarantee; each must be distinct and true.

**Independent Test**: one vector for each failed-update result.

**Acceptance Scenarios**:
1. **Given** a staging fault, **When** the operator applies, **Then** the result is `staging_failed` or `staging_io_failed`, and the current release is untouched.
2. **Given** an update interrupted after the switch, **When** the operator runs a different apply, **Then** the result is `update_incomplete` with `data.effects` and the original command; **When** the operator runs `install status`, **Then** it returns that original command; **When** the operator re-runs it, **Then** the operation resumes and finishes.
3. **Given** a new release that fails its check after the switch, **When** apply runs, **Then** the previous release is restored and verified, and the result is `post_switch_check_failed`.
4. **Given** a rollback that cannot finish or cannot be verified, **When** it stops, **Then** the result is `rollback_unverified`, and re-running the identical command finishes it.

### User Story 4 - Rollback keeps outstanding work (Priority: P1, binding XV-27 / FR-009)

**Why this priority**: binding acceptance from the slice plan.

**Independent Test**: the CI rollback rehearsals with a pending delivery and an open obligation.

**Acceptance Scenarios**:
1. **(a)** **Given** a pending delivery and an open obligation, and an update with no store-format change, **When** the new release fails its check, **Then** rollback flips the pointer back, nothing is restored or revoked, and the delivery is still pending and the obligation still open.
2. **(b)** **Given** the same work and an update that migrated the store, **When** the new release fails its check before any write, **Then** rollback restores the pre-migration snapshot, the previous release serves the store, and the delivery is still pending and the obligation still open.
3. **(negative b)** **Given** a migrated store that has been written since the migration, **When** the operator rolls back, **Then** the result is `rollback_unverified` with the next step "forward fix", and neither the pointer nor the store changes.

### User Story 5 - Status, verify and a rollback by request (Priority: P2)

**Acceptance Scenarios**:
1. **Given** an installed release, **When** the operator runs `install status`, **Then** it reports the active and previous releases and any unfinished operation with its original resume command.
2. **Given** an installed release whose files were altered, **When** the operator runs `install verify`, **Then** the result is `release_invalid`.
3. **Given** a first install with no previous release, **When** the operator rolls back, **Then** the result is `no_previous_release`; **Given** a previous release whose files are missing or altered, **Then** `previous_release_incomplete`.
4. **Given** a release older than the active one, **When** the operator applies it, **Then** the result is `downgrade_refused`; rollback is the way back.

### User Story 6 - An older binary tolerates newer counters (Priority: P2, kentonium3/agent-bus#38 item 1)

**Acceptance Scenarios**:
1. **Given** a counters carry file that names a counter the binary does not know, **When** the server starts, **Then** it starts, keeps the known counts, and logs the unknown names.

### Edge Cases

- The pointer is a junction on Windows; replacing it must not leave the machine without a pointer after a crash, and the journal resumes a half-done switch.
- The Windows atomic-replace fallback (kentonium3/agent-bus#24) must not report a durable publication it cannot confirm for install's machine files or a restored store.
- The previous release is an older binary that has no `install` commands; rollback verification uses only commands every release has.
- A server holding the bus store lock blocks a migrating apply (`busy`) before any effect.
- A rollback across a migration whose snapshot is missing or altered refuses (`rollback_unverified`), with nothing changed.
- Two apply runs at once: the second is `busy`.
- A pin in upper case or of the wrong length is refused as `usage_invalid`.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Slice-6 contracts first | As a maintainer, I want a slice-6 contract package (`docs/design/slice-6-contracts/`, base slice 1, modelled on slice 5) with the five install response schemas, the release manifest, install pointer and update journal schemas, a catalogue entry and vector for every new code, surfaces text and a vector index, before any product code. | High | Open | [build] | no — `contract-test validate` on the new package, and the vectorgate's zero-gap check |
| FR-002 | Release manifest and sources | As an operator, I want a release described by one manifest (version, store format, one artefact per OS and architecture with its sha256 and size), read from a local directory or from this repository's GitHub release over HTTPS. | High | Open | [build] | no — a plan from each source kind |
| FR-003 | Operator-pinned trust | As an operator, I want a release trusted only when the manifest's sha256 equals my pin; no pin gives `approval_required`, a mismatch gives `release_untrusted`, an artefact that disagrees with its manifest fails staging. | High | Open | [build] | no — three vectors, each with the same source |
| FR-004 | Plan and approval | As an operator, I want `install plan` to return the plan, its digest, and numbered release and scope choices with approver and exact command; `install apply` to need `--approve <digest> --yes`; `approval_required` without them; `approval_stale` when the plan changed; the approval recorded in the journal. | High | Open | [build] | no — a stale-approval vector and a no-`--yes` vector |
| FR-005 | Staging and the pointer | As an operator, I want a release staged into the release directory and verified before the pointer moves, and the pointer to be a symlink (a junction on Windows) switched by one durable operation. | High | Open | [build] | no — vectors that read the pointer target, and a junction test on the Windows runner |
| FR-006 | Update journal and resume | As an operator, I want every step journalled after its check, the identical command to resume an interrupted operation, `update_incomplete` for a different command while one is open, and `install status` to return the original resume command. | High | Open | [build] | no — the interrupted-apply vector |
| FR-007 | Store migration in scope | As an operator, I want a scope that includes a bus root to snapshot and migrate that store with the new release, refusing with `busy` before any effect while a server holds the store. | High | Open | [build] | no — the migrated-update vector reads the store format |
| FR-008 | Health check and the four failed-update results | As an operator, I want the new release checked after the switch, and the four failed-update results (`staging_failed`/`staging_io_failed`, `update_incomplete`, `post_switch_check_failed`, `rollback_unverified`) each with its vector. | High | Open | [build] | no — one vector per result |
| FR-009 | Rollback (D1) | As an operator, I want `install rollback` and the automatic rollback to flip the pointer back when no migration happened (a), and to restore the pre-migration snapshot only while the store generation equals `generation_after` (b), otherwise `rollback_unverified` with the next step "forward fix". | High | Open | [build] | no — the XV-27 rehearsals and the negative (b) vector |
| FR-010 | Status and verify | As an operator, I want `install status` (active, previous, open operation, resume command) and `install verify` (pointer, manifest and binary digests, and the store probe for the recorded root). | Medium | Open | [build] | no — a verify vector with an altered binary |
| FR-011 | Restart seam | As the slice-6b author, I want apply and rollback to report `restart_required` with the restart command when the pointer moved for a scoped bus root, built by one replaceable function. | Medium | Open | [build] | no — the migrated-update vector expects `restart_required` |
| FR-012 | Windows durability (kentonium3/agent-bus#24) | As an operator, I want install's machine files, the pointer and a restored store published with a confirmed durability barrier on Windows, failing closed when it cannot be confirmed. | High | Open | [build] | no — a Windows-runner test that forces the sharing fault |
| FR-013 | Unknown counter names (kentonium3/agent-bus#38 item 1) | As an operator, I want an older binary to start when the counters carry file names counters it does not know, keeping the known ones and logging the unknown names. | Medium | Open | [build] | no — a Go test with an unknown name |
| FR-014 | XV-27 rehearsals | As the lead, I want CI rehearsals (a), (b) and negative (b), using the pinned secondary binary as the previous release, each checking that a pending delivery stays pending and an open obligation stays open. | High | Open | [build] | no — the rehearsal fails if the delivery or obligation changes |
| FR-015 | Slice-6 CI job | As a maintainer, I want a "Slice-6 vectors and rehearsals" job on Linux, macOS and Windows, modelled on the slice-5 job, that runs the slice-6 vectorgate with zero gaps and the rehearsals without silent skips. | High | Open | [build] | no — the job fails on a skipped rehearsal |
| FR-016 | Operation-name erratum (D6) | As a maintainer, I want the example `update.apply` in the contract standard recorded as an erratum for `install.apply`, with a freeze row and its pin. | Low | Open | [build] | no — the freeze-row pin test |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | No regression | Every slice-1, slice-4 (deferred) and slice-5 vector still passes; `go test ./...` passes; gofmt is clean. | Reliability | High | Open |
| NFR-002 | 3-OS CI | CI is green on Linux, macOS and Windows, including the slice-6 job and the Windows junction test. | Reliability | High | Open |
| NFR-003 | Every code has a vector | 100% of the codes slice 6a emits have a catalogue entry and at least one CI vector. | Reliability | High | Open |
| NFR-004 | Apply time | A local-directory apply of one release with a store migration at the OI-56 population completes in under 10 s on CI runners. | Performance | Medium | Open |
| NFR-005 | Bounded downloads | The GitHub source reads at most 64 KiB of manifest and at most 256 MiB of artefact, over HTTPS only, within 5 minutes. | Security | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Lead rulings | D1, D2, D5, D6 and D7 are binding and are not reopened. | Business | High | Open |
| C-002 | Size gates | Install stays within 5,200 lines. Any other gate the plan's estimate crosses (platform, cli) is reported with measured numbers for a lead ruling; code is not squeezed to fit. | Business | High | Open |
| C-003 | Modules | The product binary links only bbolt and golang.org/x/sys; the GitHub source uses the standard library's HTTP client. | Technical | High | Open |
| C-004 | Public repo | No machine, host or account names, private repository names, personal paths, emails, session ids, IPs or secrets in any artefact. Issues are cited repo-qualified. | Regulatory | High | Open |
| C-005 | No live installs | Tests and rehearsals use temporary roots only (D5); nothing touches a live suite or install. | Business | High | Open |
| C-006 | 6b boundary | No service units, `controller start`/`stop`, `install repair`/`remove`, `endpoint move`, suite registration or kentonium3/agent-bus#21. | Business | High | Open |
| C-007 | Frozen contracts | Frozen slice-1 and slice-5 contracts change only through recorded change requests (freeze rows with their pin). | Technical | High | Open |

## Success Criteria *(mandatory)*

- **SC-001**: In every XV-27 rehearsal, 100% of the pending deliveries are still pending and 100% of the open obligations are still open after the rollback — [build] · no-op passable: no
- **SC-002**: 0 plans become approvable without an operator pin that matches the manifest — [build] · no-op passable: no
- **SC-003**: Each of the four failed-update situations produces its own distinct result, verified by 4 of 4 vectors — [build] · no-op passable: no
- **SC-004**: After an interrupted apply, the operator resumes it with the exact command `install status` returns, in 1 step — [build] · no-op passable: no
- **SC-005**: A rollback after a post-migration write changes 0 files and refuses every time — [build] · no-op passable: no
- **SC-006**: The suite is green on 3 of 3 operating systems — [build] · no-op passable: no

## Key Entities

- **Release manifest**: what a release is: version, store format, artefacts per OS and architecture with digests. Trusted only through the operator's pin.
- **Release directory**: one verified directory per installed release, named by version and manifest digest.
- **Install pointer**: the link that names the active release, with a pointer record of the active and previous releases.
- **Update journal**: one record per operation: the approval, the command that resumes it, and each step after its check.
- **Approval**: the digest of the chosen release, the scope and the release it replaces, given by the operator.

## Assumptions

- The pinned secondary binary in CI (`FORMAT2_PIN`) is a format-2 build with `controller migrate --plan` and `controller restore`; it stands in for the previous release.
- No published GitHub release carries a release manifest yet; producing release manifests in a release workflow is outside 6a (an open question for the operator).
- One bus root per scope is enough for 6a; several roots per machine arrive with suite registration (D6-L-11, 6b).

## Amendments (2026-12-01, post-plan R1 and lead rulings)

Source: the Codex gpt-6.2-astra post-plan review (round 1), and the lead's 6a plan rulings of 2026-12-01 (10:08Z, amended 10:10Z). These amendments govern where they differ from the text above.

- **FR-001 (CR-1 (b), lead ruling):** the 13 new codes are catalogued in the **slice-1** catalogue and envelope by a freeze row, so the runtime keeps one catalogue. This departs from the mission input's "a catalogue entry in the slice-6 catalogue" wording, by lead ruling. The slice-6 vectors still cover every code. The coverage mechanism awaits the lead's confirmation (plan.md, "CR-1 (b) and the coverage gate").
- **FR-013 and User Story 6 (R1-15, CR-3):** the server logs the **count** of dropped unknown counter names, not the names, through a new registered log event.
- **FR-009 (R1-1, R1-7, R1-8):**
  - rollback (b) checks the store identity, the previous release and the original snapshot before changing anything;
  - `generation_after` is derived from the observed store;
  - every rollback moves the counters carry file aside, so the previous binary starts.
- **FR-006 (R1-4, R1-6):** each effect has a recorded intent and an observable completion check. The resume command names the retained installer executable, not the pointer.
- **FR-004 (R1-5):** the approval digest also binds the install root, the store identity and format, the target format and the effect-bearing steps.
- **FR-008 (R1-9):** the post-switch check includes a strict read-only open of the store.
- **New edge cases:**
  - a lost migration reply;
  - a different store with an equal generation;
  - a damaged previous release before a restore;
  - a pointer published but not confirmed durable;
  - a failed first install, whose rollback removes the pointer.
- **Surfaces line (lead ruling):** "From cutover onward, any change to a strict stored record bumps the store format (ARCH-12). Until then, optional members widen the current format by ruling (as in S2, S3 and 4a)."
- **Assumption resolved:** release manifest production is kentonium3/agent-bus#76; signing is kentonium3/agent-bus#75.
- **C-002 (lead ruling):** gates are platform 1,400, cli 4,450 (shared) and contract 1,200, with the reason text "lead recalibration 2026-12-01 (4): 6a and 4a estimates after plan".

## Amendments (2026-12-01, post-plan R2 and lead rulings of 10:17Z and 10:22Z)

These amendments govern where they differ from the text above.

- **FR-001 (lead ruling 10:22Z):** the 13 codes live in the slice-1 catalogue. Their vectors are delegated to slice 6 by test metadata (`coverage-delegation.json`), and a repo-level gate checks each delegated code. Each package still validates alone.
- **FR-009 (R2-1, R2-2, R2-4, R2-7, R2-8):**
  - the migration evidence comes from the committed migration rows, read under the store lock;
  - the lock is held through the pointer flip;
  - a failed first install is compensated (store restored under D1; pointer and record removed);
  - the snapshot is the exact one named in the migration row;
  - the carry file is quarantined only in a scoped rollback that changes something.
- **FR-006 (R2-6):** status and resume run through a retained installer path under the install root. The full resume command is always returned in `data.resume.command`.
- **SC-005 (R2-8):** "A rollback after a post-migration write changes 0 store, pointer, carry or release files and refuses every time; only the journal records the refusal."
- **C-002:** gates are platform 1,450, cli 4,450 (shared), contract 1,200, install 5,200. Each WP reports its measured size.
- **CR-4** (newer-format advice) is deferred to kentonium3/agent-bus#77.

## Amendment (2026-12-01, under the lead's standing delegation of 10:33Z; recorded in freeze row D45)

These follow existing precedent:
- `install.status` and `install.verify` report an open operation that has a resume command as `update_incomplete`, because `ok` requires `next_step` null. `install status` exits 3 while an operation is open, and the resume command is in `data.resume`.
- `install.rollback` treats `store_busy` as resumable (re-run). Ambiguous chain evidence is `store_written`, with the next step "forward fix" (R3-1, lead ruling 10:29Z).
- **C-002, updated by the lead's ruling of 10:25Z:** platform 1,500 and storage 3,350, with the reason '(5)'. cli 4,450 (shared) and contract 1,200 keep '(4)'. install stays at 5,200. All four rows land in WP04 (analyze I1, lead 10:33Z).
