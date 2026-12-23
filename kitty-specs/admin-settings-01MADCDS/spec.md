# Mission Specification: Admin settings file and admin role

**Mission Branch**: `kitty/mission-admin-settings-01MADCDS`. Target: `feat/admin-settings`, then a PR into `main`.
**Created**: 2026-12-21
**Status**: Draft
**Input**: Lead work request m-hq76ho18vs2ktgro5kfok5atfq (2026-12-21): the admin-settings mission for agent-bus#252. The input is the decided design `docs/design/admin-settings.md` (PR #263, read at head `aabe81dd`).

## Confirmed intent

**Discovery: minimized.** The lead confirmed this intent on 2026-12-21 (m-l3fej60vyjrfhqv7itmuo0z1py). Kent decided design questions 1 to 12 and the lead decided 13; the design lists them under "Decided 2026-12-21". Where this spec and the design differ, the design wins until an amendment here says otherwise.

- **Primary actors:** the **admin**, who edits the settings file and restarts the controller; the **operator**, who publishes team rules, approves and decides; **agent sessions**, which see only the effective values they are already given.
- **Trigger:** bus tuning values live in project policy, which is published from a repository file that agents can edit, and in a program command and code constants. Kent ruled that admin settings must never be reachable from an everyday surface.
- **Outcome:** all 14 timers and thresholds, the program floors, the role limits and the role open-work capacities live in one admin-owned file per bus root. The controller validates it at start and refuses to start without a valid one. One offline migration moves existing values there with no change in behaviour.
- **Main exception:** the file is missing or invalid. The controller refuses to start, lists every failure it can detect, and names the exact repair command.
- **Invariants:** no admin command or setting name appears on an everyday surface; a lowered role limit never evicts or refuses a session that already holds its slot; a deadline already stored is never shortened.

## Domain Language

| Term | Meaning | Avoid |
|---|---|---|
| admin | The human who installs, configures and maintains the bus. Shares today's operator credential. | "operator", for settings |
| operator | The human who runs agents and makes project and program decisions. | |
| admin settings file | `admin-settings.json` in the bus root. The only source of admin settings. | "config", "policy" |
| effective value | The project's own value if set, else the bus-wide default if set, else the built-in default. | |
| everyday surface | The `/agent-bus` skill, the MCP tools, the default help listing and every agent-facing command. | |
| surface class | The label every command carries: everyday, operator or admin. | |
| cutover | The one offline migration after which project policy no longer holds admin settings. | |
| adds occupancy | An admission that takes a new slot in a role. | |
| continues a slot | An admission by a conversation that already holds its slot. | |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - The admin changes a setting (Priority: P1)

The admin edits the settings file, checks it with a local command, and restarts the controller. The change applies as the activation rules say, and the controller's status shows which file is live.

**Why this priority**: this is the capability the issue asks for.

**Independent Test**: on a scratch bus, change one timer and one role limit, check the file, restart, and observe the new values in use and the file's digest in status.

**Acceptance Scenarios**:
1. **Given** a valid edited file, **When** the admin runs the check command, **Then** it prints each project's effective values with the source of each, and any warnings.
2. **Given** a valid edited file, **When** the controller restarts, **Then** new work uses the new values and status shows the file's path, digest and version.
3. **Given** a file with several mistakes, **When** the admin checks it or starts the controller, **Then** every independently detectable mistake is listed with its location and reason, and the controller doesn't start.
4. **Given** no file, **When** the controller starts, **Then** it refuses and names the one command that repairs that store.
5. **Given** the controller is running, **When** the admin runs the check command, **Then** checks that need the store are reported as unchecked, never as passed.
6. **Given** a setting for a project, program or role that doesn't exist, **When** the controller starts, **Then** it starts, ignores that setting and lists it in status.

### User Story 2 - An existing bus moves over with no change in behaviour (Priority: P1)

The admin upgrades and runs the offline migration once. Every project keeps the timers, limits and capacities it had, and no session has to acknowledge its instructions again.

**Why this priority**: the live estate must cross this change without losing state.

**Independent Test**: migrate a copy of a store that has several projects with different values, and compare every effective value and every session's acknowledgement standing before and after.

**Acceptance Scenarios**:
1. **Given** a pre-cutover store, **When** it is migrated, **Then** every project's effective values equal those in force before.
2. **Given** a session whose acknowledgement was current, **When** the store is migrated, **Then** it is still current; one that was stale is still stale.
3. **Given** a pending join waiting for acknowledgement, **When** the store is migrated, **Then** its next read presents the current instructions and a command that works, and its old command is answered with that read command.
4. **Given** a migration interrupted at any point, **When** it is run again, **Then** it completes with nothing lost.
5. **Given** a settings file that differs from the one the migration derives, **When** the migration runs, **Then** it renames the found file aside, never deletes it, publishes the derived one and reports both paths.

### User Story 3 - Admin settings stay off everyday surfaces (Priority: P1)

An agent using the skill, the MCP tools or the everyday commands finds no way to see or change an admin setting, and publishing an old export can't bring one back.

**Why this priority**: this is Kent's ruling and the security property of the mission.

**Independent Test**: scan the whole command registry, the skill text, the MCP tools and the default help for admin commands and setting names; publish an old export and a program configuration with floors.

**Acceptance Scenarios**:
1. **Given** every registered command, **When** the surface check runs, **Then** each has a class, and no admin command or setting name appears on an everyday surface.
2. **Given** an export that carries a timer, limit or capacity, or is of version 1 or 2, **When** it is planned or published, **Then** it is refused, naming every obsolete member and the exact conversion command.
3. **Given** a program configuration with floors, **When** it is submitted, **Then** it is refused, naming the member to delete.
4. **Given** the default help, **Then** admin commands are absent; **Given** the admin help, **Then** they are listed.

### User Story 4 - Changing a role limit is safe (Priority: P1)

The admin lowers or raises a role's limit. New admissions follow the new limit, and nobody who already holds a slot is turned away.

**Independent Test**: fill a role, lower its limit below the number of holders, restart, then exercise rejoin, refresh, seat resume, a pending join and a new join.

**Acceptance Scenarios**:
1. **Given** two holders and a limit lowered to 1, **When** either holder rejoins, refreshes or resumes its seat, **Then** it succeeds.
2. **Given** the same role, **When** a new conversation joins, **Then** it is refused with the limit, the occupancy and where the limit is set.
3. **Given** a role that owns active commitments, **When** its limit is raised above 1, **Then** the controller starts, admissions that add occupancy stay held at 1, and status lists the role with its commitments.
4. **Given** a role whose limit isn't 1 or that has more than one holder, **When** a commitment owned by that role is created, **Then** it is refused, and each failed condition is named with what clears it.

### User Story 5 - Snapshots restore the settings they ran with (Priority: P2)

A snapshot carries the settings along with the store, and a restore brings both back. A snapshot from before the cutover can still be restored.

**Independent Test**: take a snapshot, change the file, restore, and compare; then restore a pre-cutover snapshot and start the bus.

**Acceptance Scenarios**:
1. **Given** a running controller whose file was edited after start, **When** a snapshot is taken, **Then** it holds the settings the controller loaded, not the edited file.
2. **Given** a snapshot of a cut-over store, **When** it is restored, **Then** the store and settings are replaced together.
3. **Given** a pre-cutover snapshot, **When** it is restored, **Then** its values are extracted by the same migration steps and the bus starts.

### User Story 6 - The operator repairs an old export (Priority: P2)

An operator converts a charter export to the new version with a local command, reviews what was dropped, and publishes it.

**Independent Test**: convert version 1, 2 and 3 exports and publish the results.

**Acceptance Scenarios**:
1. **Given** a valid export of any supported version, **When** it is converted, **Then** the output is version 3, holds no admin setting, and the command lists what it dropped.
2. **Given** a bus root, **When** the operator asks for a comparison, **Then** dropped values that differ from the admin file are listed; without a readable file the comparison is reported as unchecked.

### Edge Cases

- **A shortened lease while a client still uses its old heartbeat:** no renewal shortens the stored deadline, so an attached listener reaches its next refresh and takes the new timers. A client that only makes ordinary calls can lapse until it refreshes or rejoins (A-2).
- **A timer changed between a join being presented and acknowledged:** the listener takes the current timers from the refresh it makes when it adopts the session.
- **Timer values that work today but break a recommended combination:** reported as a warning. The bus still starts.
- **A pre-cutover notice that carries an old acknowledgement command:** refused if run, and the refusal returns the current command.
- **An export approved before the cutover, then converted:** refused as stale, with the full plan command.
- **A role the policy defines but the file doesn't list:** gets limit 1 and capacity 0, and status shows that the default is in use.
- **An away session (mission B):** counts toward its role's slot like any other holder, and its return continues that slot.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | One settings file per bus root | As an admin, I want all 14 timers and thresholds, program floors, role limits and role capacities in one owner-only file in the bus root, so that there is one place to change them. | High | Open | [build] | no |
| FR-002 | Per-value inheritance | As an admin, I want a project's value to come from its own entry, else the bus-wide default, else the built-in default, so that I set only what differs. | High | Open | [build] | no |
| FR-003 | Complete validation | As an admin, I want every independently detectable failure reported with its location, reason and allowed range, so that I fix the file in one pass. | High | Open | [build] | no |
| FR-004 | Risky combinations warn | As an admin, I want a heartbeat or observation interval that doesn't fit the lease reported as a warning per project and for the defaults, so that a bus that runs today isn't refused. A lease below 90 seconds, or below 45 seconds for hosted seats, is also a warning, with the reason. | Medium | Open | [build] | no |
| FR-005 | The file is required at start | As an admin, I want the controller to refuse a missing or invalid file and name the exact repair for that store, so that it never runs on values I didn't choose. | High | Open | [build] | no |
| FR-006 | File creation | As an admin, I want a new root to get a complete default file, reconfiguring to leave an existing file untouched, and a recovery command that writes defaults only when the file is absent and the store is cut over. | High | Open | [build] | no |
| FR-007 | Local check command | As an admin, I want a local command that validates the file and prints effective values, their sources and warnings, and reports store checks as unchecked while the controller holds the store. | High | Open | [build] | no |
| FR-008 | Status shows live settings | As an admin, I want controller status to show the live file's path, digest and version, plus combination warnings, unmatched entries, constrained roles and roles on the default limit. | High | Open | [build] | no |
| FR-009 | One source for every reader | As a maintainer, I want every reader of a timer, floor, limit or capacity to use the effective admin value, so that no path keeps an old source. | High | Open | [build] | no |
| FR-010 | Presented timers keep their shape | As an agent session, I want responses to keep presenting the timers in today's shape, so that clients keep working. | High | Open | [ratchet] | yes — FR-009 on the same fixture is the positive control: the presented values change with the file |
| FR-011 | Restart applies changes by rule | As an admin, I want a restart to apply changes timer by timer as the design's activation table says, never shortening a stored deadline. | High | Open | [build] | no |
| FR-012 | No renewal shortens a deadline | As an agent session, I want every renewal path to leave my stored deadline in place when the new one would be earlier, and a replayed refresh or rejoin of my current session to renew as well as present the timers, so that a timer change never moves my deadline earlier. | High | Open | [build] | no |
| FR-014 | A lowered limit spares holders | As a session that holds a slot, I want rejoin, refresh, seat resume and a pending join never refused because the limit was lowered. | High | Open | [build] | no |
| FR-015 | Over-limit refusal explains itself | As a joining session, I want a refusal to state the limit, the occupancy and that it is an admin setting, so that I know who can change it. | Medium | Open | [build] | no |
| FR-016 | Role-owned commitments stay unambiguous | As a lead, I want creating a role-owned commitment refused unless the role has limit 1 and at most one holder, with each failed condition and its fix named; and a raised limit held at 1 while such commitments are active. | High | Open | [build] | no |
| FR-017 | Deterministic extraction | As an admin, I want the migration to derive the same file from the same store every time, with lease, heartbeat and observation taken together and every role's limit and capacity copied. | High | Open | [build] | no |
| FR-018 | Recoverable migration | As an admin, I want an interrupted migration to be safe to run again, and a differing file to be renamed aside, never deleted, with both paths reported. | High | Open | [build] | no |
| FR-019 | Policies lose admin settings | As an operator, I want stored policies and digests converted so that team rules no longer contain timers, limits or capacities. | High | Open | [build] | no |
| FR-020 | Acknowledgements carry over | As an agent session, I want a current acknowledgement to stay current and a stale one to stay stale across the cutover, for projects and programs, and a pending join to be offered a working command when it is next read. | High | Open | [build] | no |
| FR-021 | Snapshots carry settings | As an admin, I want a snapshot of a cut-over store to bind the store and the settings that were in use, and a restore to replace both together. | High | Open | [build] | no |
| FR-022 | Pre-cutover snapshots restore | As an admin, I want a pre-cutover snapshot restored through the same migration steps, so that the restored bus starts on that snapshot's own values. | High | Open | [build] | no |
| FR-023 | Old exports are refused | As an operator, I want plan and publish to refuse an export that is not version 3 or that carries an admin setting, listing every obsolete member and the exact conversion command, or the command without a path when the retry has no file name. | High | Open | [build] | no |
| FR-024 | Program floors leave the command | As an operator, I want program configuration with floors refused, naming the member to delete, while projects, directives and the role filter keep working. | High | Open | [build] | no |
| FR-025 | Local export converter | As an operator, I want a local command that converts an export to version 3, lists what it dropped, and can compare the dropped values with a root's admin file. | Medium | Open | [build] | no |
| FR-026 | Every command has a surface class | As a maintainer, I want every registered command classed everyday, operator or admin, and a check over the whole registry that fails when a class is missing. | High | Open | [build] | no |
| FR-027 | Admin settings stay off everyday surfaces | As the owner, I want a check that fails when an admin command or setting name appears in the skill text, the MCP tools or the default help; admin commands are listed only in the admin help. | High | Open | [build] | no |
| FR-028 | Contracts change together | As a contract reader, I want the schemas, catalogue codes, vectors and one decision row, D112, to record the change in the same release. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | No behaviour change at cutover | 100% of effective timers, floors, limits and capacities, and 100% of acknowledgement standings, are equal before and after migrating the test stores. | Reliability | High | Open |
| NFR-002 | Repeatable extraction | Two extractions from the same source store give byte-identical files. | Reliability | High | Open |
| NFR-003 | Crash safety | Interrupting the migration at each publish state in the "Migration outcomes" table of `data-model.md` loses 0 records, and a rerun reaches the documented outcome for that state. | Reliability | High | Open |
| NFR-004 | Whole-registry coverage | The surface check covers 100% of registered commands, all skill text and all MCP tools, with no exemption list for admin names. | Security | High | Open |
| NFR-005 | Owner-only file | The file is readable and writable only by its owner on Linux, macOS and Windows; a wider mode refuses the start. | Security | High | Open |
| NFR-006 | Three platforms | The full test and vector suites pass on Linux, macOS and Windows in CI. | Compatibility | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No everyday route | No `/agent-bus` flag, skill text, MCP tool or agent-facing command sets or names an admin setting. | Security | High | Open |
| C-002 | One credential for now | Admin and operator share today's operator credential. No admin credential kind, bearer bit or server operation is built, and the later split must need no renamed command, store record or file format. | Security | High | Open |
| C-003 | Restart only | A restart applies a change. There is no live reload. | Technical | High | Open |
| C-004 | Fix forward | One direction, one release. No dual reader and no backward compatibility; old formats exist only as inputs to the migration, restore and converter. | Technical | High | Open |
| C-005 | These stay constants | Mission B's away hold and resume window, seat-machine settings, the long-poll cap, the auth lockout and the execution budgets are not admin settings. | Technical | High | Open |
| C-006 | Store format order | This mission's store step follows mission B's format 5 and mission C's format 6. The number is confirmed before the step is written. | Process | High | Open |
| C-007 | Decision row D112 | The row is appended at the end of the table. If the gate objects, report to the lead; don't renumber. | Process | High | Open |
| C-008 | First review topic | The post-plan review starts with the design's four unreviewed round-3 fixes: regenerated join choices, pre-cutover snapshots without settings, timers presented at acknowledgement, and retained slots skipping the limit. The first and third are replaced by the lead's decisions in Amendments; the review tests the replacements, the third specifically. | Process | High | Open |
| C-009 | Independent review | The implementer never reviews its own work, and the models used are recorded. | Process | High | Open |
| C-010 | Lean rule | A finding blocks only if it is likely in normal use or risks data loss, a leaked secret or a security failure. At most two review rounds per checkpoint. | Process | High | Open |
| C-011 | No live host changes | All work runs on scratch roots. The live controller, store and services are untouched. | Process | High | Open |

### Key Entities

- **Admin settings file**: format version, hat, bus-wide defaults, per-project overrides with role limits and capacities, and program floors.
- **Effective settings**: what the controller computes once at start for each project, with the source of each value.
- **Project policy (version 3)**: team rules only: roles, approvals, grants, lead, instructions and the repo list.
- **Snapshot**: store and settings, bound together by their digests.
- **Command registry entry**: gains a surface class.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An admin changes a setting with 1 file edit and 1 restart, and status then shows the new file's digest. — [build] · no-op passable: no
- **SC-002**: Migrating a store with several differing projects changes 0 effective values and makes 0 current acknowledgements stale. — [build] · no-op passable: no
- **SC-003**: 0 admin commands or setting names appear on an everyday surface, and adding one makes a check fail. — [build] · no-op passable: no
- **SC-004**: After a role's limit is lowered below its number of holders, 100% of holders can continue and 0 new sessions are admitted above the limit. — [build] · no-op passable: no
- **SC-005**: Every refusal added by this mission names an exact repair, which is a command or the members to edit; following it once clears the refusal in every tested case. — [build] · no-op passable: no
- **SC-006**: A pre-cutover snapshot and a cut-over snapshot each restore to a bus that starts with 0 manual edits. — [build] · no-op passable: no

## Assumptions

- The design was read at PR #263 head `aabe81dd` and merged to `main` as `080b8822`. Re-checked 2026-12-21: the merged file is byte-identical, so no amendment is needed.
- Mission B confirmed on 2026-12-21 (m-dkof0hdm1cltuak77udkr5zsia) that its two values stay constants, and that `commitment_away_limit_seconds` is a separate setting this mission may take over.
- D6 foundations lands join-menu text that calls the limit an admin setting (m-1r8t1apfligq8je91kj2qqbv3u). This mission makes that true.
- The file guards against agents editing a repository file. It doesn't guard against a hostile process on the admin's own OS account, which is today's boundary.
- Out of scope: the separate admin credential, a settings UI, notification channels, quiet hours and declared-wait caps.

## Amendments

**2026-12-21, lead decisions (m-awc1jmzlhg0wshr7m8aysqhl03).** Planning research found simpler forms of four parts of the merged design. The lead adopted all four. Each remaining gap is accepted as a rare case. They replace the matching design text; Kent's 13 decisions are unchanged.

- **A-1, differing file at migration.** The found file is renamed aside and both paths are reported. There is no `admin_settings_conflict` refusal. Changes User Story 2 and FR-018.
- **A-2, no `presented_lease_seconds`.** Every renewal path keeps a later stored deadline, and replays renew. Changes FR-012. Accepted gap: a session that calls more slowly than a lowered lease can lapse, and can repeat until it refreshes or rejoins. Widened after the post-plan review and accepted by the lead (m-l4cjphuh55osc6obhmbqwpoema): lowering a lease that far is a deliberate admin act, and a warning is the control.
- **A-3, acknowledgement response unchanged.** Hosted attach takes the current timers from the channel confirmation reply, which already carries them. Accepted gap: a CLI-only session, or a new hosted seat before the shared maintenance scan reaches it, can lapse if the new lease is shorter than that interval.
  - Withdrawn, was FR-013 ("Acknowledgement presents the timers"): As a joining session, I want the acknowledgement that completes my join to present the current timers, so that my first lease and heartbeat agree. The ID is not reused.
- **A-4, pending joins untouched.** The next read presents the current digest and command. Changes User Story 2 and FR-020. Accepted gap: an agent that runs the old command needs one extra read.
