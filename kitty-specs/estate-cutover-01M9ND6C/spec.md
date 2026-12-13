# Mission Specification: Estate cutover — Go participation, autostart, watchdog and pre-cutover fixes

**Mission Branch**: `kitty/mission-estate-cutover-01M9ND6C` (lands on `feat/estate-cutover`, PR into `main`)
**Created**: 2026-12-12
**Status**: Draft
**Input**: Lead request (2026-12-12): the slice-7 cutover brief ("drain Python, activate Go, re-enrol the estate") plus the lead's rulings at its top, which override the brief body.

## Intent Summary (brief-intake, discovery minimized)

Discovery was minimized by explicit lead instruction (2026-12-12). The cutover brief plus the lead's rulings is the confirmed intent. Where they differ, the rulings win.

- **Primary actors:** a Claude or Codex agent session that joins the Go bus as a project lead or worker; the operator (Kent), who installs clients and skills per hat and authorizes host changes; the stall watchdog, which observes commitments and nudges owners.
- **Trigger:** the estate on all three machines (the bus host, the Windows machine and the macOS machine) still coordinates through the Python bus. The Go bus has the messaging surface (program messaging merged at `90ecc09a`), but agents have no Go participation skill, the bus-host autostart and the watchdog speak only to Python, and four review findings (agent-bus#173 to agent-bus#176) were routed to land before cutover.
- **Desired outcome:** the Go bus is cutover-ready by 2026-12-17. The code is merged, an isolated rehearsal has passed, the estate census is done and the cutover runbook is written. Kent can then schedule activation as an operator procedure.
- **Key invariants:**
  - No Python data enters Go. There is no importer, no reverse export and no Python history in Go.
  - Every Go participant gets a fresh, bus-issued identity, membership, acknowledgement and wake binding. Old Python session IDs confer no Go authority.
  - Python stays the daily-use bus until Kent activates Go. The lead recommends activation on or after 2027-01-05.
  - Activation (freeze, drain, snapshot, bring-up, re-enrolment, retirement) is an operator procedure. It is outside this mission's code and is documented outside this repository.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - An agent participates in the Go bus through its skill (Priority: P1)

A Claude or Codex session starts on any of the three machines. It loads the installed `agent-bus` skill, enrolls in its project, acknowledges the current instructions, and then handles assigned work and program messages through Go commands only. Claude is woken through the attach channel and answers program messages with `reply_to_bus`. Codex participates manually by reading and listening.

**Why this priority**: without an accurate skill, no session can use the Go bus correctly after cutover. Every other story depends on agents speaking the Go contracts.

**Independent Test**: on an isolated bus, a session that follows only the skill's instructions completes enrolment, one assign → begin → finish cycle, one correlated reply and one program send and read, using commands the shipped binary accepts.

**Acceptance Scenarios**:

1. **Given** a fresh session with the skill installed and an explicitly selected hat, **When** it follows the enrolment steps, **Then** it obtains its conversation reference from the launch or channel context, acknowledges the exact digest presented, and takes the lead role only when explicitly chosen.
2. **Given** an enrolled worker with assigned work, **When** it reads, begins and finishes the work, **Then** the work closes only on finish; a read, a wake, a progress message or a transport acknowledgement never closes it.
3. **Given** an enrolled member of a program, **When** it sends to the program, listens with a bounded wait and replies to a program message, **Then** each step uses the Go program commands, and the skill names the recovery for an uncertain send and for an oversized page.
4. **Given** any runnable example in either skill variant, **When** it is checked against the shipped command table, **Then** it parses; an example naming a command that does not exist (for example a work defer command) fails the check.

---

### User Story 2 - The operator installs skills per hat without duplicates (Priority: P1)

Kent installs the Claude and Codex skill variants for the personal hat and the work hat on each machine. Each session sees exactly one `agent-bus` skill. A repeat run changes nothing. Conflicting content is refused rather than overwritten.

**Why this priority**: duplicate or stale skills (Python variants, project shadows) would teach agents the wrong commands at cutover, silently.

**Independent Test**: one installer fixture with a global root, a hat root and a project shadow. The fixture proves the preview, the refusal on conflicting content, a byte-identical second run and exactly one visible skill per name.

**Acceptance Scenarios**:

1. **Given** an empty discovery context for one provider and hat, **When** the operator previews and then installs, **Then** the preview lists every target, and after install exactly one `agent-bus` skill is visible.
2. **Given** a completed installation, **When** the operator runs the same install again, **Then** every installed file is byte-identical and no backup or new file is created.
3. **Given** a target that already holds different content under the same skill name, **When** the operator installs, **Then** the install refuses, names the conflicting target and leaves it unchanged.
4. **Given** a replaced skill, **When** the operator inspects the target, **Then** an owned backup of the previous content exists, and no provider authentication file was read or written.

---

### User Story 3 - Bus-host autostart brings the roster back after reboot (Priority: P2)

After a bus-host reboot, the existing autostart launcher brings every manifest entry back on the Go bus: launch or resume, readiness, verification rounds and alerts. It keeps its existing safety properties.

**Why this priority**: the bus host runs the bus and most sessions. the operator will be away, so unattended recovery matters, but autostart can be proven after the skill and the fixes.

**Independent Test**: one launcher integration scenario against a stub Go bus proves Go launch or resume, readiness, alert delivery and verify for a two-entry manifest. Native bus-host acceptance (reboot, unit lifetime) is an operations step.

**Acceptance Scenarios**:

1. **Given** a manifest of entries with fresh Go configuration and conversation bindings, **When** the launcher starts at boot, **Then** each entry is launched or resumed once using Go commands, and readiness is judged by a Go call.
2. **Given** an entry whose session was stopped with `/exit`, **When** the launcher runs again, **Then** that entry is not relaunched.
3. **Given** the bus is unreachable for the whole readiness budget, **When** the budget expires, **Then** the launcher records the alert locally and invokes the configured independent alert hook once; with no hook configured it records the local alert only.

---

### User Story 5 - Pre-cutover fixes land before activation (Priority: P1)

The four review findings routed to cutover are resolved: one program role-admission predicate (agent-bus#173), wake progress past an oversized page (agent-bus#174), held program reads that do not rescan history on every wake (agent-bus#175), and corrected contract wording (agent-bus#176).

**Why this priority**: agent-bus#174 can stop wakes entirely, and agent-bus#173 is a security drift risk. The issues require landing before cross-project activation.

**Independent Test**: each fix has one owning check: a predicate table test reaching all call sites, a poller case with an oversized page, a held-read scenario with unrelated writes and a revocation, and the existing contract and freeze validation.

**Acceptance Scenarios**:

1. **Given** each role-filter shape, **When** program status, acknowledgement, send, read and delivery eligibility decide admission, **Then** all reach the same single predicate and agree.
2. **Given** an inbox page whose bodies exceed the response limit, **When** the wake poller reads, **Then** it reduces the page size at the same cursor and wakes for every later delivery, skipping none and duplicating none.
3. **Given** a held program read on a quiet program while unrelated writes occur, **When** each write wakes the listener, **Then** the read examines only records past its private scan position, and still rechecks access; a revocation mid-wait returns no content.
4. **Given** the corrected slice-1 surfaces text, **When** the contract and freeze checks run, **Then** they pass with the affected freeze rows re-pinned.

---

### Edge Cases

- A single delivery alone exceeds the response limit at a page size of one. The poller must not spin silently or skip it. It reports a named, visible refusal for that delivery and records the condition (see Assumptions: decision owner is the plan).
- Access to a program is revoked while a held read is waiting. The read returns no content, even though its private scan position has advanced.
- A skill target is a symlink, or a project shadow holds an older Python `agent-bus` skill. Installation refuses or reports the shadow; it never leaves two visible skills of the same name.
- The work hat is configured on a machine but has no active sessions. Installation still handles that hat explicitly; it is never skipped silently.
- An autostart manifest entry still references a Python-only command or binding. Validation refuses the manifest rather than launching against the wrong bus.
- A watchdog owner binding still names an old Python session ID. Nothing matches; the watchdog reports the unbound owner and does not borrow another identity.
- The bus is down while the watchdog or autostart needs to alert. Local records are written and the independent alert hook is invoked; a bus message alone is not relied on.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Go participation skills | (brief FR-01) As a Claude or Codex agent, I want an installed skill named `agent-bus`, in a Claude variant and a Codex variant with shared mechanics and short provider-specific sections, so that I participate through Go contracts only. The skill teaches: use of the installed absolute executable with an explicitly selected hat configuration; conversation identity taken only from the launch or channel context; following `enroll advance`, acknowledging the exact presented digest, choosing lead only explicitly and stopping at approval or uncertainty boundaries; the distinction between work read, begin, related discussion, cancel and finish, where only finish completes work; program send, bounded program read and listen, correlated replies, delivery inspection and retry-key recovery; the Claude attach channel with program-only `reply_to_bus`, and manual Codex participation; recovery after governance changes, oversized pages and uncertain writes; and `launch print` / resume in place of the Python restart guidance. Role doctrine stays in served governance instructions. Every runnable example is checked against the shipped command table. | High | Open | [build] | no |
| FR-003 | Autostart on Go contracts | (brief FR-03) As the operator, I want the bus-host autostart launcher to launch or resume each manifest entry, judge readiness and send alerts using Go contracts instead of Python commands, with its service dependency naming the Go controller, so that the roster returns on the Go bus after a reboot. Delivered in the private operations repository (see C-003). | Medium | Open | [build] | no |
| FR-004 | Autostart safety kept | (brief FR-04) As the operator, I want the adapted autostart to keep its existing properties (no duplicate launch, a deliberate exit stays exited, sessions outlive the service unit, and the independent alert hook runs whether or not bus delivery succeeds) so that the move to Go loses no recovery guarantee. Delivered in the private operations repository (see C-003). | Medium | Open | [ratchet] | yes — paired with the FR-003 Go launch scenario on the same launcher fixture; native bus-host acceptance owns the deployment properties |
| FR-007 | Single role-admission predicate | (brief FR-07) As the operator, I want program role admission decided by one predicate owned by governance, called by membership and messaging with no other copy remaining, so that access checks cannot drift apart. Resolves agent-bus#173. | High | Open | [ratchet] | no |
| FR-008 | Wake progress past oversized pages | (brief FR-08) As a woken session, I want the wake poller, when an inbox page is refused because its response exceeds the transport limit, to retry from the same cursor with a smaller page size, down to one, and continue past it, so that wakes never stop on one large page. The same recovery is documented for CLI readers of message and program reads. Resolves agent-bus#174. | High | Open | [build] | no |
| FR-009 | Held read without rescans | (brief FR-09) As a program listener, I want a held program read to keep a private last-examined position across empty snapshots of the same request, with the public cursor unchanged and access rechecked on every snapshot, so that each wake examines only newer records. Resolves agent-bus#175. | Medium | Open | [build] | no |
| FR-010 | Contract wording and fresh-start doc | (brief FR-10) As a maintainer, I want the slice-1 surfaces text to state that a program-send retry may reorder entries but must keep repeats, and that program-delivery reconcile returns `not_found` only to callers holding the reconcile grant (others get `forbidden`), with affected freeze rows re-pinned; superseded importer and reverse-export guidance corrected; and a generic fresh-start procedure (no machine-specific detail) documented, so that the contracts match the code. Resolves agent-bus#176. | Low | Open | [folded] | yes — paired with the existing contract and freeze validation and a vector for each corrected statement run against the shipped binary on the same fixture |

**Owning verification** (one check per behaviour, from the brief):

- FR-001: a grammar check over every runnable example in both variants against the shipped command table. Positive control on the same fixture: a planted example with an unknown command or flag fails it.
- FR-002: one installer fixture covering global, hat and project roots, a shadow and conflicting content.
- FR-003: one launcher integration scenario against a stub Go bus. Existing Go lifecycle checks are reused, not duplicated.
- FR-004: the existing autostart tests, unchanged, plus native bus-host acceptance (operations).
- FR-007: the existing role-filter, access and revocation vectors as regression, plus one table test over filter shapes proving every call site reaches the single predicate. That test fails on main's three-copy state.
- FR-008: one poller case with an oversized page that stalls on main and makes progress after the fix, with no skipped or duplicated delivery.
- FR-009: one held-read scenario with unrelated writes and a mid-wait revocation. It measures records examined, which a no-op does not reduce.
- FR-010: existing contract and freeze validation and focused review.

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | No secrets in output | 0 credentials, bearers, tokens, raw retry keys, nonces or credential paths in either skill variant, installer output, autostart or watchdog logs, or observation responses, checked by the existing secret scanner over every new fixture's output. | Security | High | Open |
| NFR-004 | Bounded wait kept | A held program read returns within its declared wait plus 1 s, and never exceeds the server's held-read cap of 60 s, with at least 100 unrelated writes during the wait (after FR-009). | Performance | Medium | Open |
| NFR-005 | Wake progress after oversized page | The next deliverable message after an oversized page is woken within 2 poll cycles of the first refusal, with 0 deliveries skipped or duplicated. | Reliability | High | Open |
| NFR-006 | Lean size budget | About 800 to 1,500 added production Go lines across the mission. Parallel work packages do not edit the shared size-gate line; a single last work package owns the measured cap raise. | Maintainability | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No import or carry-back | No importer, identifier map, reverse export or carry-back machinery. No Python history, bindings, credentials, cursors, obligations or receiver journals enter Go. Approved configuration is recreated explicitly. | Technical | High | Open |
| C-002 | No cutover journal engine | No new cutover journal engine or distributed cutover coordinator. Existing snapshot and install primitives plus a private checklist are the recovery and execution means. | Technical | High | Open |
| C-003 | Python-repo scripts land separately | FR-003 and FR-004 are Python-repo scripts. They stay in this mission's scope but land as a separate kitty-light PR in the private operations repository (private PR A), with both review point-cuts. This repository holds only the Go side. The watchdog adapter (former FR-006) moved to the follow-on mission with its own private PR (amendment 2026-12-12). | Process | High | Open |
| C-004 | Machine-specific docs stay private | The machine-specific census, cutover runbook and checklist live in the private operations repository, never in this public repository. Documents here use general terms and placeholders. | Regulatory | High | Open |
| C-005 | Freeze row numbering | New freeze rows are numbered after main's last row at merge time (currently D87). | Process | Medium | Open |
| C-006 | Size-cap line ownership | Parallel work-package lanes stay off the shared build-gate size-cap line. One last work package owns the measured raise. | Process | Medium | Open |
| C-007 | Model routing | Codex implements. Claude (Opus or Sonnet, never the implementer's model) reviews. | Process | High | Open |
| C-008 | Alert channel is a hook | The independent alert channel is a hook only. This mission chooses no channel; Kent decides. | Business | Medium | Open |
| C-009 | Windows attended | Windows participation stays attended (operator-started, foreground launch and resume). | Technical | Medium | Open |
| C-010 | Out of scope | Out of scope: the status line, managed Codex, endpoint move, Windows terminal supervision, full promises and waits, and the full agent-bus#114 capability. | Business | High | Open |
| C-011 | No live changes | No change to any live bus host, store, installed client or service during this mission. Rehearsals run on isolated roots, hats and ports only. | Operational | High | Open |
| C-012 | No nonexistent commands | The skill offers no command the shipped binary lacks. In particular there is no work defer command; deferral is expressed by discussion or cancel. | Technical | Medium | Open |

### Key Entities

- **Participation skill**: the `agent-bus` instructions an agent loads, in a Claude variant and a Codex variant, with shared mechanics and provider-specific sections.
- **Skill installation target**: one discovery root (global, hat or project) for one provider and hat, holding at most one visible `agent-bus` skill, with an owned backup of any replaced content.
- **Autostart manifest entry**: one bus-host session to launch or resume at boot: label, Go configuration and conversation binding, workspace and role, plus the manifest's alert identity and alert hook.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of runnable examples in both skill variants are accepted by the shipped binary's command table, and 0 reference a Python-only or nonexistent command. — [build] · no-op passable: no
- **SC-003**: In the autostart fixture, every manifest entry is launched or resumed exactly once through Go, and a deliberately exited entry is relaunched 0 times. — [build] · no-op passable: no
- **SC-005**: agent-bus#173, agent-bus#174, agent-bus#175 and agent-bus#176 are each closed by the merged mission PR, with their owning checks green on all three operating systems. — [folded] · no-op passable: yes — paired with the FR-007 to FR-010 owning checks in the same CI run
- **SC-006**: Cutover-ready by 2026-12-17 for this mission's scope: (a) this repository's PR merged into `main` and the autostart kitty-light PR (private PR A) merged into the private operations repository; (b) an isolated rehearsal passed; (c) the estate census is done; (d) the cutover runbook is written. Items (a) and (b) are evidenced by merge commits and a rehearsal receipt. Items (c) and (d) are operations deliverables tracked outside this repository, evidenced by commits in the private operations repository that the mission record links to without copying content. Observer and watchdog readiness is the follow-on mission's criterion, due before 2027-01-05 (amendment 2026-12-12). — [folded] · no-op passable: no

## Assumptions and Dependencies

- **Slice-3 prerequisite, owned elsewhere:** slice 3's accepted FR-01 to FR-10, including useful-progress evidence and inactive-work and gone-assignee detection, are delivered by their own mission. This mission does not re-implement them.
- **Windows acceptance in progress:** agent-bus#171 Windows native acceptance is running on an isolated bus. Its result is a cutover prerequisite, not a deliverable of this mission.
- **Activation timing is Kent's decision.** The lead recommends activation on or after 2027-01-05. Until Kent rules, plans assume January 5 or later, and Python stays the daily-use bus until then.
- **Watchdog is repointed, not rewritten.** Its Python implementation is kept; only observation and nudge adapters change (lead ruling).
- **Hats:** both hats are censused on all three machines, and the work hat gets an explicit disposition (lead ruling). The census is operations work outside this repository.
- **Oversized single delivery:** if one delivery alone exceeds the response limit at a page size of one, the expected behaviour is a visible refusal for that delivery, not a silent skip. The plan phase settles the exact handling, in consultation with the lead.
- **Wake progress threshold:** NFR-005's "2 poll cycles" assumes the size reduction is retried within the same or next cycle. The plan may justify a different bound with the lead's approval.
- **Independent alert channel:** Kent selects and tests the channel. This mission provides only the hook.

## Amendment 2026-12-12: observer and watchdog moved to a follow-on mission

Ruling: the program lead, bus discussion "L1 (b) follow-on mission; L2 keep padding", 2026-12-12. It follows the Codex post-plan review and the lead's earlier ruling that security review rounds are never cut to meet a date. With restricted observation and two security review rounds, the critical path passed 2026-12-17. Restricted observation (brief FR-05) and the watchdog adapter (brief FR-06) therefore move to a follow-on mission, together with their user story, success criterion, non-functional rows, edge case, entities and assumption. That mission reuses this mission's observer design and contract (plan.md, research.md R-6, contracts/message-activity.md) and must land before activation, planned for 2027-01-05 or later. The remaining rows keep their IDs. FR-005, FR-006, NFR-003, NFR-007 and SC-004 are intentionally absent from this mission and are not reused here.

The follow-on spec also takes the plan's required wording changes. The observer is bound to its agent, its project and named owner sessions. It may call only an allowlisted set of operations. Roles holding the observation grant are never program-eligible, enforced in the single role-admission predicate. Nudges are limited to a question to one named owner. Observation returns no body and no subject. Activity counts every message the owner sent in the project, directed or broadcast. Rebinding an owner is a replacing governance publish.

Moved text, as specified before this amendment:

Former user story: The watchdog nudges stalled commitments through restricted observation (Priority: P2)
The existing Python watchdog keeps its promises, windows, blocks, weekly due-by logic and episode suppression. It now observes owners' latest sent activity on the Go bus through a restricted, metadata-only observation interface, and nudges through Go under its own scoped identity.
**Why this priority**: continuous-drive and weekly commitments are real obligations. Assigned-work inactivity detection does not cover them. Without this, cutover loses coverage.
**Independent Test**: one end-to-end adapter fixture extends the existing watchdog checks. A stalled owner yields one nudge per window, a blocked promise yields none, a weekly row reports met or missed from a subject-prefix match, and the observer is refused outside its approved project and owners.
**Acceptance Scenarios**:
Scenario: **Given** an observer identity approved for project P and owner S, **When** it asks for S's latest sent activity in P, **Then** it receives a timestamp and message metadata, and no message body.
Scenario: **Given** the same observer, **When** it asks about an owner outside its approval or another project, **Then** the request is refused and returns no metadata.
Scenario: **Given** a weekly promise and an owner message whose subject starts with the promise's prefix after the opening time, **When** the watchdog evaluates the week, **Then** it reports `met`, and with no such message after the deadline it reports `missed` and nudges.
Scenario: **Given** a stalled promise, **When** the watchdog runs repeatedly within one window, **Then** it sends one nudge through Go under its own identity, never a lead's or worker's.

Former edge case: An observer identity asks about an owner who has never sent a message. It gets an explicit "no activity" result, not an error and not another owner's data.

Former FR-005 (Restricted observation): (brief FR-05) As a watchdog observer identity, I want, for an approved project and approved owners, the latest sent activity of each owner and whether an owner sent a message whose subject starts with a given prefix since a supplied opening time, through the bus's normal server interface, so that I can detect stalled commitments without reading content. It returns metadata only (time, kind, subject or match flag), never message bodies. Access is least-privilege: granted per observer identity, scoped to approved projects and owners, distinct from roster or history permissions, and never served by direct store access. Requests outside scope are refused with no data. · High · Open · [build] · no

Former FR-006 (Watchdog repointed to Go): (brief FR-06) As the program lead, I want the watchdog to observe and nudge through Go under fresh, separately scoped observer identities, one per watched project, keeping its recency windows, bounded blocks, weekly due-by evaluation and episode suppression, and starting with fresh monitoring state and explicitly rebound owners, so that continuous-drive and weekly commitments stay covered after cutover. Delivered in the private operations repository (see C-003). · Medium · Open · [build] · no

Former FR-005 verification: one public-interface case covering both halves on one fixture: approved observation returns correct metadata, and out-of-scope project or owner is refused. The refusal half is paired with the approved half, because a no-op refuses everything.

Former FR-006 verification: one end-to-end adapter fixture extending the existing watchdog checks.

Former NFR-003 (No bodies in observation): 0 message bodies (or body excerpts) in any observation response across the FR-005 vectors, including a message whose body contains the watched subject prefix. · Security · High · Open

Former NFR-007 (Observer least privilege): An observer identity can call 0 operations other than observation and the nudge send for its own project, verified by the refusal vectors. · Security · High · Open

Former Observer identity: a bus-issued identity for one watchdog project, granted observation of approved owners in that project and a nudge send, and nothing else.

Former Observation record: the metadata returned about an owner: latest sent time and kind, or a subject-prefix match flag since an opening time. It never carries a message body.

Former SC-004: In the watchdog fixture, a stalled promise yields exactly one nudge per window, a blocked promise yields 0, a weekly promise reports `met` and `missed` correctly, and out-of-scope observation returns 0 records. — [build] · no-op passable: no

Former Observation grant shape: the least-privilege grant for FR-005 (how an observer is approved for owners and projects) is designed in the plan and reviewed against the lead's ruling: metadata only, server API only, never store access.

## Amendment 2026-12-12 (evening): install skill deferred to the follow-on mission

Ruling: the program lead, bus discussion "Rulings: defer WP06 (A) and off-path items (B)", 2026-12-12 19:04Z, under Kent's decision D5 the same day that the cutover runs on 2026-12-13. The `install skill` command (brief FR-02) moves to the follow-on mission, together with its non-functional row and success criterion, so that the cutover binary carries no new installer code. WP06 is canceled in this mission. The cutover sheets install the approved WP05 skill files with a plain copy step. WP01 keeps the `install skill` contract (provisional freeze row D89) as contract-first work for the follow-on. FR-002, NFR-002 and SC-002 are intentionally absent from this mission and are not reused here.

Moved text, as specified before this amendment:

Former FR-002 (Per-hat skill installation): (brief FR-02) As the operator, I want to install the skills per provider and per hat with a target preview, refusal of conflicting content, repeatable installation, an owned backup of replaced content and exactly one visible skill per name in each effective discovery context (global, hat and project roots), so that no session sees a duplicate or stale skill. Installation never reads or writes provider authentication. · High · Open · [build] · no

Former NFR-002 (Idempotent installation): A second install run with unchanged inputs leaves every target byte-identical and creates 0 new files or backups. · Reliability · High · Open

Former SC-002: In the installer fixture, every provider and hat combination shows exactly one visible `agent-bus` skill, and a second run is byte-identical. — [build] · no-op passable: no

### Correction 2026-12-12 (evening), per the lead's ruling 19:04Z (WP06 deferred)

Addendum to the evening amendment above, after a fresh /spec-kitty.analyze run. The following
active text moves to the follow-on mission with FR-002. It is left in place as registered text and
is not part of this mission's scope:
- **User Story 2** ("The operator installs skills per hat without duplicates"), its acceptance
  scenarios and its **Independent Test** (the installer fixture);
- the FR-002 bullet under **Owning verification** ("one installer fixture covering global, hat and
  project roots, a shadow and conflicting content");
- the **edge case** on skill targets ("A skill target is a symlink, or a project shadow holds an
  older Python `agent-bus` skill ..."). In this mission the cutover runbook's plain-copy step and
  the rehearsal check by hand that no other `agent-bus` skill is visible to the hat;
- the **Key Entity** "Skill installation target".

**NFR-001:** its "installer output" clause applies in the follow-on mission. In this mission
NFR-001 covers the skill text (both variants, WP05 T023) and the rehearsal output, including PR A's
fixture output (WP08 T038 step 3).
