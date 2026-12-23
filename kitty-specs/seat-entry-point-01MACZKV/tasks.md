# Work Packages: Seat entry point

**Inputs**: `kitty-specs/seat-entry-point-01MACZKV/` — spec.md including the 2026-12-21 FR-006/007/014 amendments; plan.md (AD-1..AD-13, Directive 6, IC-01..IC-11); research.md (R-14 mission B seam, R-15 historical sizes, R-17 revised estimate, R-16..R-18 dispositions); data-model.md; contracts/contract-deltas.md (C-1..C-17, one D110 freeze row); quickstart.md (automated 1–25, manual M1–M4).
**Prerequisites**: planner (Claude) validates/finalizes these task artifacts before implementation. This authoring pass does not implement product code or execute the commands printed in the prompts.
**Branches**: planning base and merge target `feat/seat-entry-point`; execution worktrees come from computed lanes in `lanes.json`.
**Implementation host**: Go 1.27.4, stdlib only. Office4 for tmux/real Claude; native Windows CI plus real PowerShell M2; native Linux/macOS service-survival checks. Implementer Claude, profile `implementer-ivan`. Judgment reviewer is a different model at the author's tier or higher, preferably cross-vendor; no cheaper substitute.
**Tests**: contracts first, then one owning test per behaviour. New test/helper names below are planned names; they do not assert existing implementation. Use current harnesses and meaningful refusal/positive controls. No new testing framework.
**Ownership**: frontmatter is exclusive and authoritative. No two WPs own the same file, including wildcard expansion; no WP owns `kitty-specs/`. Unlike the older mission model's exception, out-of-map edits require planner reallocation first. Source shared by several concerns has one owner; that owner prepares the concrete existing-pattern hook/call site, and later WPs implement in disjoint files. No placeholders, new generic framework or duplicate state owner.
**Task tracking**: subtask rows are references, not checkboxes. Runtime evidence belongs in existing status/hand-in channels. Commands in prompts are implementation instructions, not actions taken by this authoring pass.

## Scope cut to vertical slice 1 (added 2026-12-22)

By lead ruling m-yoiwkxeln7liathg6ne8opn3ji (Kent's scope reset, 2026-12-22) and m-hyvm4zi38ahwpsn4q97898n8az, mission C is cut to **vertical slice 1: adding a seat with one command**. On the seat's machine the operator runs `agent-bus seat add --project P --role R`. It creates the clone, the conversation, the wake config and the approval, and prints one launch line. Running that line brings the seat up joined, able to receive work and wake. This replaces #225's nine manual steps.

- **Kept:** WP01–WP05 and WP07 (approved); WP06 (seat add and launch print, the core); and WP12, thinned to the seat-add quickstart and user docs plus manual acceptance. The acceptance is a live run, with the lead, that adds one real Office4 seat. WP12 depends on WP06 only.
- **Deferred to later slices** (canceled in the workflow with this note; their task text is kept for reuse by a later mission; nothing is deleted): WP08 autostart; WP09 seat_unready alerts and the status page; WP10 derived questions, list and wake relay; WP11 restart through mission B. Adoption of an existing conversation (FR-013, `--conversation`) and the provider channel boundary (FR-014) are deferred with them. Their requirements are listed under "Deferred to later slices" in spec.md. Acceptance does not require them.
- **WP06 under the cut:** slice 1 records autostart false, with no `--no-autostart` flag and no Windows autostart message; the field stays for WP08. `--conversation` adoption, Quickstart 17 and the adoption half of T031 are deferred. T030's golden formatting for server question consumers is dropped; the launch-line formatter stays.
- **Vectors:** entry-repo-unknown, entry-foreign-directory and entry-seated-mismatch (slice 4) and cl-launch-seat-workspace (slice 1) pass through WP06. entry-live-adoption is deferred with adoption.
- **Gates:** mission C does not accept or consolidate until every gate passes CI-faithfully (zero product failures) on the integrated tree (ruling m-tr32q95hwhwlfwmb3asokenc0x).
- **Review bar** (Kent, 2026-12-22, m-ywlkz1akmpvh03a56882yv79wt): fix a finding only if normal operation reaches it, or if it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Seat records, format 6 and governance grant contracts | WP01 |  |
| T002 | Unified start, process identity, launch pins and restart contracts | WP01 |  |
| T003 | Provisioning, profile rendering and workspace mismatch contracts | WP01 |  |
| T004 | Repo pointers, questions, list and alert contracts | WP01 |  |
| T005 | Service, consent and provider boundary contracts | WP01 |  |
| T006 | Catalogue, mirrors, runners and one D110 freeze row | WP01 |  |
| T007 | Freeze the format-5 predecessor and target shapes | WP02 |  |
| T008 | Register and apply the 5 to 6 migration | WP02 |  |
| T009 | Migrate, strict reopen and read seat status | WP02 |  |
| T010 | Restore the format-5 snapshot and record cutover limits | WP02 |  |
| T011 | Compile a hand-written repo list | WP03 |  |
| T012 | Keep repo changes out of acknowledgement digests | WP03 |  |
| T013 | Return pointers through inspect | WP03 |  |
| T014 | Serve pointers after quoted instructions at attach | WP03 |  |
| T015 | Share one deterministic start-mode decision | WP04 |  |
| T016 | Refuse attended output/terminal conflicts before reservation | WP04 |  |
| T017 | Run the attended provider through Foreground | WP04 |  |
| T018 | Probe and stop the provider on each OS | WP04 |  |
| T019 | Keep tmux dispatch and recorded conversation intact | WP04 |  |
| T020 | Wire pins and consolidate native protocol evidence | WP04 |  |
| T021 | Configure persisted fields and derive phases | WP05 |  |
| T022 | Reserve only the recorded unique conversation | WP05 |  |
| T023 | Issue a governance-owned ordinary seat grant | WP05 |  |
| T024 | Use seat approval only on the permitted launch-bound joins | WP05 |  |
| T025 | Enforce server launch pins and return complete seat views | WP05 |  |
| T026 | Resolve the add recipe without side effects | WP06 |  |
| T027 | Lock and checkpoint the resolved identity | WP06 |  |
| T028 | Record the requested seat before preparing its workspace | WP06 |  |
| T029 | Clone into owned staging and publish with marker before rename | WP06 |  |
| T030 | Approve the workspace and render the operator launch line | WP06 |  |
| T031 | Refuse launch print workspace mismatch and prove adoption | WP06 |  |
| T032 | Verify and pin the supported real consent exchange | WP07 | [P] |
| T033 | Poll the visible pane and confirm at most once | WP07 | [P] |
| T034 | Extend fake provider with screen and key consumption | WP07 | [P] |
| T035 | Consolidate terminal dispatch and consent journal evidence | WP07 | [P] |
| T036 | Add a closed service Kind while preserving controllers | WP08 |  |
| T037 | Enable and disable native user units | WP08 |  |
| T038 | Wait for the endpoint and enumerate local marked seats | WP08 |  |
| T039 | Implement each reconciliation table row with hold first | WP08 |  |
| T040 | Prove native survival and hand in rollout instructions | WP08 |  |
| T041 | Read launch and absence episodes through membership | WP09 |  |
| T042 | Publish seat-scoped alerts through the existing manager owner | WP09 |  |
| T043 | Render seat phases and session state in the status page | WP09 |  |
| T044 | Ratchet non-seat alerts and consolidate reboot controls | WP09 |  |
| T045 | Derive stable questions from existing membership records | WP10 |  |
| T046 | Render exact commands on the server with execution context | WP10 |  |
| T047 | List seats and provide backend-specific reach and attach | WP10 |  |
| T048 | Discover the seat operator profile for credential_missing | WP10 |  |
| T049 | Relay pending questions before and after enrolment | WP10 |  |
| T050 | Consolidate authority, first-answer and launch-race checks | WP10 |  |
| T051 | Replace the prior launch-bound intent guard with B eligibility | WP11 |  |
| T052 | Bind only the recorded conversation; past-window restart enrols fresh | WP11 |  |
| T053 | Implement seat restart with launch pins and explicit fresh-session branch | WP11 |  |
| T054 | Run identity and adopted-seat integration after B | WP11 |  |
| T055 | Replace placeholder command with provider-driven boundary | WP12 |  |
| T056 | Reduce the skill to question relay and update CLI help | WP12 |  |
| T057 | Document the shipped flow and migration cutover | WP12 |  |
| T058 | Reconcile component size gates to the R-17 ledger | WP12 |  |
| T059 | Collect native suite and every automated-row result | WP12 |  |
| T060 | Complete real Windows flow and aggregate manual checks | WP12 |  |
| T061 | Finish lean audit and review-ready rollout hand-in | WP12 |  |

## Phase 1 — Contracts first

### WP01 — Contracts for every changed surface (C-1..C-17)

**Goal**: Close codes, shapes, authority, command context and vector outcomes for each mechanical decision; D110 is one append-only freeze row. **Priority**: P1. **Independent test**: schema/catalogue validation, existing contract gates and mirror goldens; downstream behavioural reds named by vector ID.
**Prompt**: `tasks/WP01-contracts.md`

T001 Seat records, format 6 and governance grant contracts (WP01)
T002 Unified start, process identity, launch pins and restart contracts (WP01)
T003 Provisioning, profile rendering and workspace mismatch contracts (WP01)
T004 Repo pointers, questions, list and alert contracts (WP01)
T005 Service, consent and provider boundary contracts (WP01)
T006 Catalogue, mirrors, runners and one D110 freeze row (WP01)

**Owns**: `docs/design/slice-1-contracts/**`, `docs/design/slice-4-contracts/**`, `docs/design/slice-4a-contracts/**`, `docs/design/slice-6-contracts/**`, `internal/contract/**`, `internal/core/types.go`, `internal/contracttest/gates/**`, `internal/contracttest/run/**`, `internal/wake/tools.go`, `internal/wake/tools_test.go`, `internal/wake/testdata/tool-schema-bundles.json`, and the two slice-5 schemas above.
**Dependencies**: none. **R-17 allocation**: 180 non-test Go lines; +20% allowance 216. **Risks**: Contract breadth can hide a missing mirror. Use the C-1..C-17 checklist, one D110 row and explicitly assigned downstream behavioural vectors. Keep the prompt below 700 lines; split only with planner-approved disjoint ownership.
**Directive 6**: Close codes, shapes, authority, command context and vector outcomes for each mechanical decision; D110 is one append-only freeze row.

## Phase 2 — Store, launch and provisioning

### WP02 — Store format 6 after mission B

**Goal**: Select the registered 5 → 6 step, materialize declared defaults and reject corrupt records; no compatibility reader. **Priority**: P1. **Independent test**: owning tests for quickstart rows 18.
**Prompt**: `tasks/WP02-store-format-6.md`

T007 Freeze the format-5 predecessor and target shapes (WP02)
T008 Register and apply the 5 to 6 migration (WP02)
T009 Migrate, strict reopen and read seat status (WP02)
T010 Restore the format-5 snapshot and record cutover limits (WP02)

**Owns**: `internal/storage/format.go`, `internal/storage/migrate/**`, `internal/membership/shapes.go`, `internal/governance/shapes.go`.
**Dependencies**: WP01. **R-17 allocation**: 120 non-test Go lines; +20% allowance 144. **Risks**: A valid migration that fails strict reopen is incomplete. Restore means reopening the pre-cutover format-5 snapshot with the format-5 binary, not teaching format 6 to dual-read old data.
**Directive 6**: Select the registered 5 → 6 step, materialize declared defaults and reject corrupt records; no compatibility reader.

### WP03 — Repos in policy and attach instructions

**Goal**: Validate and sort repo pointers, split approval from acknowledgement digest inputs and append pointers outside the acknowledged instructions. **Priority**: P1. **Independent test**: owning tests for quickstart rows 16.
**Prompt**: `tasks/WP03-project-repos.md`

T011 Compile a hand-written repo list (WP03)
T012 Keep repo changes out of acknowledgement digests (WP03)
T013 Return pointers through inspect (WP03)
T014 Serve pointers after quoted instructions at attach (WP03)

**Owns**: `internal/governance/source.go`, `internal/governance/digest.go`, `internal/governance/inspect.go`, `internal/governance/policies.go`, `internal/governance/source_test.go`, `internal/governance/digest_test.go`, `internal/governance/inspect_test.go`, `internal/governance/publish_test.go`, `internal/wake/confirm.go`, `internal/wake/confirm_test.go`.
**Dependencies**: WP01, WP02. **R-17 allocation**: 150 non-test Go lines; +20% allowance 180. **Risks**: Including repos in role/effective acknowledgement input creates a spurious instruction_changed wave. Keep the project approval digest's existing expiry coverage.
**Directive 6**: Validate and sort repo pointers, split approval from acknowledgement digest inputs and append pointers outside the acknowledged instructions.

### WP04 — Attended Foreground protocol and unified start decision

**Goal**: Use one start-mode decision for manual start and autostart, and classify verified provider identity as alive, absent or unknown. **Priority**: P1. **Independent test**: owning tests for quickstart rows 4, 5, 22, 24.
**Prompt**: `tasks/WP04-attended-start.md`

T015 Share one deterministic start-mode decision (WP04)
T016 Refuse attended output/terminal conflicts before reservation (WP04)
T017 Run the attended provider through Foreground (WP04)
T018 Probe and stop the provider on each OS (WP04)
T019 Keep tmux dispatch and recorded conversation intact (WP04)
T020 Wire pins and consolidate native protocol evidence (WP04)

**Owns**: `internal/launcher/api.go`, `internal/launcher/backend.go`, `internal/launcher/child.go`, `internal/launcher/owner_other.go`, `internal/launcher/backend_test.go`, `internal/launcher/terminal_test.go`, `internal/launcher/provider_test.go`, `internal/launcher/foreground*.go`, `internal/launcher/process_identity*.go`, `internal/launcher/owner_windows.go`, `internal/cli/seat.go`, `internal/cli/seat_attempt.go`, `internal/cli/seat_evidence.go`, `internal/cli/launch_child.go`, `internal/cli/commands.go`, `internal/cli/grammar.go`, `internal/cli/seat_start_test.go`, `internal/cli/seat_evidence_test.go`, `internal/cli/launch_child_test.go`, `internal/cli/start_decision*.go`, `internal/cli/attended_start_test.go`.
**Dependencies**: WP01. **R-17 allocation**: 620 non-test Go lines; +20% allowance 744. **Risks**: Holding the launch lock while waiting for the provider deadlocks probes and restarts. Using launcher identity loses evidence when it dies. Unknown evidence must never release the launch.
**Directive 6**: Use one start-mode decision for manual start and autostart, and classify verified provider identity as alive, absent or unknown.

### WP05 — Seat records, IssueSeatGrant and conversation uniqueness

**Goal**: Enforce operator-only configuration, transactional conversation ownership and seat-scoped ordinary grant issuance; phase remains a derived name. **Priority**: P1. **Independent test**: owning tests for quickstart rows 6.
**Prompt**: `tasks/WP05-seat-record-approval.md`

T021 Configure persisted fields and derive phases (WP05)
T022 Reserve only the recorded unique conversation (WP05)
T023 Issue a governance-owned ordinary seat grant (WP05)
T024 Use seat approval only on the permitted launch-bound joins (WP05)
T025 Enforce server launch pins and return complete seat views (WP05)

**Owns**: `internal/membership/seats.go`, `internal/membership/seat_start.go`, `internal/membership/intents.go`, `internal/membership/api.go`, `internal/membership/join.go`, `internal/membership/seat_evidence.go`, `internal/membership/seats_test.go`, `internal/membership/seat_start_test.go`, `internal/membership/seat_grant_test.go`, `internal/membership/conversation_unique_test.go`, `internal/governance/api.go`, `internal/governance/seat_grant*.go`, `internal/api/wire.go`, `internal/api/seat_routes_test.go`, `internal/api/seat_entry_wiring.go`.
**Dependencies**: WP01, WP02, WP04. **R-17 allocation**: 380 non-test Go lines; +20% allowance 456. **Risks**: A grant that bypasses governance, uses seat:<id> as an approval reference, trusts supplied operator identity or approves a past-window resume breaks authority. Conversation uniqueness must be checked within the same transaction as configure and reservation.
**Directive 6**: Enforce operator-only configuration, transactional conversation ownership and seat-scoped ordinary grant issuance; phase remains a derived name.

### WP06 — Retry-safe seat add, operator rendering and launch print

**Slice-1 cut (2026-12-22)** by lead ruling m-yoiwkxeln7liathg6ne8opn3ji (Kent's scope reset, 2026-12-22) and m-hyvm4zi38ahwpsn4q97898n8az: autostart is recorded false, with no `--no-autostart` flag and no Windows message. `--conversation` adoption, Quickstart 17 and T031's adoption half are deferred. T030's golden question formatting is dropped. The section "Scope cut to vertical slice 1" above governs.

**Goal**: Resolve prerequisites before checkpointing, checkpoint before effects, create requested seat before clone, verify and mark before rename, and render one exact profile-prefixed launch line. **Priority**: P1. **Independent test**: owning tests for quickstart rows 1, 2, 3, 15, 17, 25.
**Prompt**: `tasks/WP06-seat-add.md`

T026 Resolve the add recipe without side effects (WP06)
T027 Lock and checkpoint the resolved identity (WP06)
T028 Record the requested seat before preparing its workspace (WP06)
T029 Clone into owned staging and publish with marker before rename (WP06)
T030 Approve the workspace and render the operator launch line (WP06)
T031 Refuse launch print workspace mismatch and prove adoption (WP06)

**Owns**: `internal/install/seatadd*.go`, `internal/install/launchprint.go`, `internal/install/launchprint_test.go`, `internal/install/wakeconfig.go`, `internal/install/wakeconfig_test.go`, `internal/install/handlers.go`, `internal/cli/seat_add*.go`, `internal/cli/operator_profile*.go`, `internal/core/operator_profile.go`, `internal/core/operator_profile_test.go`.
**Dependencies**: WP03, WP05. **R-17 allocation**: 640 non-test Go lines; +20% allowance 768. **Risks**: A checkpoint written before repo choice prevents the prescribed retry. A marker written after rename loses crash recovery. A foreign directory must never be deleted or adopted implicitly.
**Directive 6**: Resolve prerequisites before checkpointing, checkpoint before effects, create requested seat before clone, verify and mark before rename, and render one exact profile-prefixed launch line.

### WP07 — Visible-pane consent confirmation for detached seats

**Goal**: Match only the exact live tmux pane's supported consent screen, send the pinned keys once, or send nothing. **Priority**: P2. **Independent test**: owning tests for quickstart rows 7.
**Prompt**: `tasks/WP07-tmux-consent.md`

T032 Verify and pin the supported real consent exchange (WP07)
T033 Poll the visible pane and confirm at most once (WP07)
T034 Extend fake provider with screen and key consumption (WP07)
T035 Consolidate terminal dispatch and consent journal evidence (WP07)

**Owns**: `internal/launcher/consent*.go`, `internal/contracttest/fakeprovider/**`.
**Dependencies**: WP01. **R-17 allocation**: 140 non-test Go lines; +20% allowance 168. **Risks**: Matching stale scrollback sends unintended keys. If real screen/keys cannot be verified, record FR-007 deferred with the installed version; a fake match cannot substitute for M3.
**Directive 6**: Match only the exact live tmux pane's supported consent screen, send the pinned keys once, or send nothing.

### WP08 — Autostart service kind and one-shot reconciliation

**Deferred to a later slice (2026-12-22)** by lead ruling m-yoiwkxeln7liathg6ne8opn3ji (Kent's scope reset, 2026-12-22) and m-hyvm4zi38ahwpsn4q97898n8az; canceled in the workflow with that note. The text below is kept for reuse.

**Goal**: Apply the AD-6 state/hold/dispatch/boot/process table through the shared start decision, rereading after pinned stop; never infer readiness or wait for it. **Priority**: P2. **Independent test**: owning tests for quickstart rows 13, 14.
**Prompt**: `tasks/WP08-autostart.md`

T036 Add a closed service Kind while preserving controllers (WP08)
T037 Enable and disable native user units (WP08)
T038 Wait for the endpoint and enumerate local marked seats (WP08)
T039 Implement each reconciliation table row with hold first (WP08)
T040 Prove native survival and hand in rollout instructions (WP08)

**Owns**: `internal/service/**`, `internal/install/autostart*.go`, `internal/install/controller_service.go`, `internal/install/controller_service_test.go`, `internal/install/service_steps.go`, `internal/install/service_steps_test.go`, `internal/cli/autostart*.go`.
**Dependencies**: WP04, WP05, WP06, WP07. **R-17 allocation**: 420 non-test Go lines; +20% allowance 504. **Risks**: Service manager process-group teardown can kill detached seats despite a passing unit rendering test. Missing/outstanding journals and unknown probes cannot justify release.
**Directive 6**: Apply the AD-6 state/hold/dispatch/boot/process table through the shared start decision, rereading after pinned stop; never infer readiness or wait for it.

## Phase 3 — Operator surfaces and restart

### WP09 — Server seat_unready alerts and status page

**Deferred to a later slice (2026-12-22)** by lead ruling m-yoiwkxeln7liathg6ne8opn3ji (Kent's scope reset, 2026-12-22) and m-hyvm4zi38ahwpsn4q97898n8az; canceled in the workflow with that note. The text below is kept for reuse.

**Goal**: Raise one seat_unready per (seat, launch, cause) only for a missed launch deadline or exhausted B absence; project status from the owner API. **Priority**: P2. **Independent test**: owning tests for quickstart rows 9.
**Prompt**: `tasks/WP09-seat-alert-status.md`

T041 Read launch and absence episodes through membership (WP09)
T042 Publish seat-scoped alerts through the existing manager owner (WP09)
T043 Render seat phases and session state in the status page (WP09)
T044 Ratchet non-seat alerts and consolidate reboot controls (WP09)

**Owns**: `internal/manager/alerts.go`, `internal/manager/alerts_test.go`, `internal/manager/seat_unready*.go`, `internal/manager/api.go`, `internal/status/page.go`, `internal/status/page_test.go`, `internal/status/controller.go`, `internal/status/types.go`, `internal/status/api.go`, `internal/membership/seat_alert*.go`, `internal/api/seat_alert_wiring.go`, `internal/messaging/messages.go` (lead ruling, 2026-12-21, m-ofjw5pibuvhmsakrjfvuc6brgv).
**Dependencies**: WP05. **R-17 allocation**: 170 non-test Go lines; +20% allowance 204. **Risks**: Treating ordinary away as exhausted absence recreates the closed-lid false alert. Alert deduplication must include cause as well as launch; preserve delivery/commitment/project branches.
**Directive 6**: Raise one seat_unready per (seat, launch, cause) only for a missed launch deadline or exhausted B absence; project status from the owner API.

### WP10 — Derived seat questions, operator commands, list and wake relay

**Deferred to a later slice (2026-12-22)** by lead ruling m-yoiwkxeln7liathg6ne8opn3ji (Kent's scope reset, 2026-12-22) and m-hyvm4zi38ahwpsn4q97898n8az; canceled in the workflow with that note. The text below is kept for reuse.

**Goal**: Derive one stable question per source condition and return exact profile-prefixed, machine/shell-labelled, launch-pinned commands; answers stay with existing authorized operations. **Priority**: P2. **Independent test**: owning tests for quickstart rows 8, 10, 11, 12.
**Prompt**: `tasks/WP10-seat-questions-list.md`

T045 Derive stable questions from existing membership records (WP10)
T046 Render exact commands on the server with execution context (WP10)
T047 List seats and provide backend-specific reach and attach (WP10)
T048 Discover the seat operator profile for credential_missing (WP10)
T049 Relay pending questions before and after enrolment (WP10)
T050 Consolidate authority, first-answer and launch-race checks (WP10)

**Owns**: `internal/membership/questions*.go`, `internal/membership/seat_menu*.go`, `internal/cli/seat_questions*.go`, `internal/cli/seat_list*.go`, `internal/cli/seat_attach*.go`, `internal/cli/attempts.go`, `internal/cli/attempts_test.go`, `internal/wake/supervisor.go`, `internal/wake/supervisor_test.go`, `internal/wake/seat_questions*.go`, `internal/api/seat_questions_test.go`, `internal/api/seat_questions_wiring.go`.
**Dependencies**: WP05, WP06, WP09. **R-17 allocation**: 400 non-test Go lines; +20% allowance 480. **Risks**: The ! instruction relays operator authority and cannot grant it. A second question store, generic answer endpoint or stale unpinned stop creates a competing authority path. A foreground terminal cannot be attached remotely.
**Directive 6**: Derive one stable question per source condition and return exact profile-prefixed, machine/shell-labelled, launch-pinned commands; answers stay with existing authorized operations.

### WP11 — Widen resumeSeat and restart exclusively through mission B

**Deferred to a later slice (2026-12-22)** by lead ruling m-yoiwkxeln7liathg6ne8opn3ji (Kent's scope reset, 2026-12-22) and m-hyvm4zi38ahwpsn4q97898n8az; canceled in the workflow with that note. The text below is kept for reuse.

**Goal**: Resumability within the 7-day window comes from mission B's entry point; removal, revocation or a session past the window selects a fresh conversation on the same seat, and no question is asked (no past-window resume approval exists (Kent's decision, relayed by the lead, 2026-12-21, m-8ofdavaz5zp03r2ieemhz1ed69): past the 7-day window the restart enrols fresh). **Priority**: P2. **Independent test**: owning tests for quickstart rows 20.
**Prompt**: `tasks/WP11-restart-via-mission-b.md`

T051 Replace the prior launch-bound intent guard with B eligibility (WP11)
T052 Bind only the recorded conversation; past-window restart enrols fresh (WP11)
T053 Implement seat restart with launch pins and explicit fresh-session branch (WP11)
T054 Run identity and adopted-seat integration after B (WP11)

**Owns**: `internal/membership/seat_join.go`, `internal/membership/seat_restart*.go`, `internal/cli/seat_restart*.go`, `internal/api/seat_restart_test.go`.
**Dependencies**: WP05, WP09, WP10. **R-17 allocation**: 120 non-test Go lines; +20% allowance 144. **Risks**: Treating rule retirement like operator removal loses a resumable identity. Treating removal/revocation as resumable defeats an explicit operator action. Past the window there is no approval path; the restart enrols fresh.
**Directive 6**: Resumability within the 7-day window comes from mission B's entry point; removal, revocation or a session past the window selects a fresh conversation on the same seat, and no question is asked (no past-window resume approval exists (Kent's decision, relayed by the lead, 2026-12-21, m-8ofdavaz5zp03r2ieemhz1ed69): past the 7-day window the restart enrols fresh).

## Phase 4 — Boundary, docs, acceptance and rollout

### WP12 — Provider channel boundary, skill, docs and acceptance

**Thinned for slice 1 (2026-12-22)** by lead ruling m-yoiwkxeln7liathg6ne8opn3ji (Kent's scope reset, 2026-12-22) and m-hyvm4zi38ahwpsn4q97898n8az. WP12 depends on WP06 only and covers the seat-add quickstart, the user docs, the size reconciliation, the automated-row results, the lean audit, and the live Office4 acceptance that adds one real seat (run with the lead). T055 (provider channel boundary, FR-014), T056 (skill question relay) and T060 (real Windows flow) are deferred; their text is kept in the WP12 prompt.

**Goal**: Select the channel boundary from the provider recorded on the join and mechanically verify all acceptance mappings and size; agents interpret real prompts only. **Priority**: P2. **Independent test**: owning tests for quickstart rows 19, 21, 23.
**Prompt**: `tasks/WP12-boundary-docs-acceptance.md`

T055 Replace placeholder command with provider-driven boundary (WP12)
T056 Reduce the skill to question relay and update CLI help (WP12)
T057 Document the shipped flow and migration cutover (WP12)
T058 Reconcile component size gates to the R-17 ledger (WP12)
T059 Collect native suite and every automated-row result (WP12)
T060 Complete real Windows flow and aggregate manual checks (WP12)
T061 Finish lean audit and review-ready rollout hand-in (WP12)

**Owns**: `internal/cli/enroll.go`, `internal/cli/enroll_boundary_test.go`, `internal/cli/help.go`, `internal/cli/help_test.go`, `internal/wake/attach.go`, `internal/wake/attach_boundary_test.go`, `internal/install/skills/agent-bus/*.md`, `internal/install/skill_seat_flow_test.go`, `docs/deployment.md`, `docs/concepts.md`, `docs/design/state-machines.md`, `internal/buildgate/gates_test.go`.
**Dependencies**: WP01, WP02, WP03, WP04, WP05, WP06, WP07, WP08, WP09, WP10, WP11. **R-17 allocation**: 120 non-test Go lines; +20% allowance 144. **Risks**: Readiness can be stale or missing and must never decide the provider boundary. Passing fake-provider tests cannot satisfy real Windows or native service-survival observations. A size overrun needs a reason, not removal of required behaviour.
**Directive 6**: Select the channel boundary from the provider recorded on the join and mechanically verify all acceptance mappings and size; agents interpret real prompts only.

## Dependency graph

```text
WP01 → WP02 → WP03
WP01 → WP04, WP07
WP01 + WP02 + WP04 → WP05
WP03 + WP05 → WP06
WP04 + WP05 + WP06 + WP07 → WP08
WP05 → WP09
WP05 + WP06 + WP09 → WP10
WP05 + WP09 + WP10 → WP11
WP01..WP11 → WP12
```

WP09 from the requested shape is split into WP09 (alert/status) and WP10 (questions/list/wake); requested WP10 restart is WP11, and requested WP11 acceptance is WP12. Each prompt has 4–7 subtasks and stays well below 700 lines. WP01 keeps all contracts in one six-subtask package so D110, schema mirrors and vector pins have one owner.

**External dependencies (prose only; never dependency-list entries):**

- Mission A / PR #251 is the baseline. The checked tree already has `CurrentFormat = 4`, `migrate/step4.go` and mission A's confirmation/workspace work.
- Mission B owns format 5, session away/hold, resume eligibility and the continuity/session pipeline. There is no past-window join approval (seam change 2026-12-21). WP02 waits for B's frozen merged step; WP03/WP05/WP06/WP08/WP09 inherit that dependency. WP04's protocol/detector-independent code can proceed against frozen contracts, but no duplicate resume path is built. WP09 must not alert on the current pre-B gone-on-lease-lapse behaviour.
- WP11 restart is implemented only after B merges. R-14 gives the seam, not permission to guess B's final entry-point name/refusal codes. Widen C's `resumeSeat`; leave B's `rejoin`, `joinSession`, API session-state gate, continuity retirement checks and expiry changes to B. If B formally uses no format step, the planner reconciles numbering before coding rather than skipping a version.
- WP10 consumes #256's shared menu formatter and #257's envelope command field. WP01 freezes their final delegated shapes; WP12 requires their actual merged behaviour for acceptance. Do not invent competing formatter/envelope structures.
- WP07 must verify real consent text/keys on the implementation host (M3). If unverifiable, FR-007 is explicitly deferred under AD-7; attended seats are excluded by the dated spec amendment.
- Late integrated checks of WP04's mode/lifecycle and WP06's adoption run after WP05/WP11/B consolidate. Their single owning test files remain with WP04/WP06; WP12 collects results. Test fixture contract coverage permits the earlier dependency handoff; it does not authorize claiming the late real integration passed.

**Amendments, 2026-12-21** (lead ruling, 2026-12-21, m-c00eexuuotr8wjaisbe6fwogl4):

- WP01 owns `docs/design/slice-4a-contracts/**`.
- WP01 freezes everything except the shapes from #256 and #257. WP10 adds those to the contract files and to D110. That is WP10's one permitted edit outside its own files.
- WP04 implements the fresh start past the 7-day window. WP08 and WP11 use it.
- Codex gpt-6.2-astra implements and Claude Fable 5.2 reviews (research.md R-19).

**Amendments, 2026-12-21** (lead ruling, m-ofjw5pibuvhmsakrjfvuc6brgv):

- WP01 may update the two hard-coded counts in `internal/schemacheck/check_test.go`, which no package owns.
- WP01 may raise the exact contract budget and the wake cap in `internal/buildgate/gates_test.go` by exactly the measured delta. WP12 still owns that file and reconciles every cap at the end.
- `internal/messaging/messages.go` joins WP09's files, for the stored alert decoder.
- WP01 owns `docs/design/slice-5-contracts/schemas/local/log-line.schema.json` and `docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json`, and adds `seat_unready` and `seat.questions` to their closed lists (lead ruling, 2026-12-21, m-lmwp3vsdpyg5ef7e6nqqz5jyrp). Missions B and #252 add to the same lists.
- `internal/api/observe.go` joins WP09's files: its runtime log allowlist of alert rules gains `seat_unready` (lead ruling, 2026-12-21, m-xz37xmm823puwqtjhtxzrvjzau). Mission B's WP04 also edits this file.
- Contracted vectors that wait on later work are held back with `ci: false` and the note "Expected red until WPnn.", naming the package that turns them on.
- Standing allowance (lead ruling, 2026-12-21, m-hbdrs5w97mhx4gx9we8sa5kv5r): a package from WP02 to WP12 may set `"ci": true` on only the vectors marked "Expected red until <that WP>." and drop the note, remove those IDs from `parkedSliceFourVectors` (`internal/contracttest/gates/move_test.go`), and regenerate the slice-4b pins and freeze rows. Nothing else in those WP01 files. Each reviewer checks that the diff touches nothing else there.
- Standing allowances (lead ruling, 2026-12-21, m-zazey8ilgr720tl5ycu23xpvtg):
  - A package sets the exact caps in `internal/buildgate/gates_test.go` only for the components it changed, to the measured value, with a "Mission C WPnn: measured +N" comment. It touches nothing else there; WP12 reconciles to the R-17 ledger (T058).
  - A package that turns on slice-4 vectors updates the one `passed (N)` count in `.github/workflows/ci.yml`, and nothing else in ci.yml.
- `entry-consent` stays parked, "Expected red until WP08." (lead ruling, 2026-12-21, m-zazey8ilgr720tl5ycu23xpvtg). FR-007 is recorded as built and not yet live-verified. The lead runs M3 at acceptance, before the mission PR.
- WP08 wires consent (lead ruling, 2026-12-21, m-ceju4v447o9tbx5d0iawt9op8v), with one permitted edit outside its files and nothing else:
  - the `Terminal.Consent` call after terminal dispatch;
  - the journal consent field, in `internal/launcher/backend.go` and `internal/cli/seat_attempt.go`;
  - the `entry-consent` selection in ci.yml's `native-tmux-slice4` job.
  WP08 adds one test that fails if Consent is never called after terminal dispatch.
- Pin files (lead ruling, 2026-12-21, m-a68bseva68de8azagsf2r6x8re): a package may update only the rows of a test that pins code it owns, matching its own change. The first case is `internal/cli/commands_test.go` TestCommandTable rows for the options a package registers (WP04: seat.configure, seat.start, session.stop). The orchestrator grants further cases of this exact shape and records each here. The reviewer checks that no other rows changed. Anything that edits another package's behaviour goes to the lead.
- Format pins (lead ruling, 2026-12-21, m-2yp3ufq1ksslkv7c7fjd6nk5yg): WP02 may raise the store format pins from 5 to 6, and `st-newer-format-3`'s future format to 7, in exactly the files listed in research.md R-20 ("Format pins outside WP02's `owned_files`"), plus the freeze rows and pins they cause. Only format numbers change, and the commit lists each file. WP02 also records the allowance in its D110 clause. The reviewer checks that nothing else changed in those files.
- WP04 one-time edits (lead ruling, 2026-12-21, m-94rga4swe1t2pljjfk9168brb9):
  - one narrow seam in `internal/cli/render.go`, routing only attended-preflight refusals to stderr, with a test that every other reply still goes to stdout;
  - `launch-dispatch-journal.schema.json`: pid and process_start required only for attended targets, boot_id for both;
  - slice-4 surfaces.md's pre-upgrade rule scoped to attended journals, with terminal journals keeping the tmux probe.
  The plan's intent wins over the stricter contract text. D110 notes the correction and the pins are regenerated.
- Retirement cause (lead ruling, 2026-12-21, m-hwm3znt7ftwogezw8l6ibx7nni). Mission B's not_member / session_retired is the same for deliberate removal and past-window retirement, so start --seat decides from the session's recorded `retirement {cause, at}` (B's record), read through the seat view before any change:
  - cause rule, past the window: fresh conversation;
  - cause deliberate: leave the seat, with a question;
  - cause rule, inside the window but refused: B's next step.
  WP05 makes the one-time contract edit (`seat_view` gains `session_retirement`, with the mirrors and a D110 note), serves it, and switches WP04's single decision point in `internal/cli/start_decision.go` to it. That is WP05's one permitted edit to WP04's files. Until then, WP04 leaves the seat on session_retired (safe default).
- WP04 rulings (lead ruling, 2026-12-21, m-m40ymt8a1dhhs470xg5uq3gdhx):
  - Size accepted: +790 against 744 allowed (46 over, from Codex's safety fixes), noted in D110; the trim is left to WP12's lean audit.
  - Explicit --new and --resume run the shared decision first on attended seats only; terminal seats keep the server's answer, as frozen vector start-attempt requires.
  - On macOS a pinned stop of a live attended provider returns unknown and signals nothing. WP12 writes this in the operator docs as a known limitation (close the terminal); follow-up kentonium3/agent-bus#276.
- Grants under the pin-file allowance: WP04's three TestCommandTable rows; the cli and launcher caps (WP04, WP07); ci.yml passed (N) (WP04).
- Final slice-4 count (lead ruling, 2026-12-22, m-czr4qxb86p5xgdt9mn10995vxv). After the lane-a → lane-b merge (36c026a8), the slice-4 `all-ci` selection holds 89 vectors: the 84 on main, plus 1 from mission B and 4 from WP01. The package that turns the last slice-4 vector green sets ci.yml's candidate `passed (N)` to 89 and updates the count in slice-4 contract-tests.md. If no other package gets there, WP12 checks it during the T058 reconciliation. The pinned format-3 base assertion `passed (60)` stays unchanged. Also from this ruling:
  - Mission B's WP08 ties `refusal_data.fresh_conversation` to `not_member` with reason `session_retired`, and this mission inherits that at merge. No mission C package adds the constraint.
  - `cl-launch-seat-workspace` (slice 1) stays with WP06.
- WP02 rulings (lead ruling, 2026-12-22, m-dxkq1w0rrl9wjrql457me311ee):
  - Seat-shape split accepted. Strict format-6 reopen requires `autostart`, `role_approval` and `operator_profile`, but the live root shape does not yet, under a named exception with a D110 note. WP05 closes it with a one-time grant (see WP05's definition of done; acceptance is "exception removed").
  - The format-pin allowance is extended to "the 5→6 step's mechanical consequences in expected reports". The reviewer checks every such edit against that.
  - The wider pin-file list is accepted, with the full list in the commit and D110.
  - WP03 must close `repos`, which is silently dropped in plan and publish requests until then.
  - WP09 is granted its `migrate/frozen.go` edit.
  - Size: +141 is within the 144 allowance.
- WP02 review round 1 (lead ruling, 2026-12-22, m-uah7qj89nzea85g2y0gvkhpzfj):
  - `entry-format-six` is parked again, "Expected red until WP05". WP02's test reads the binding through public seat.status; WP05 serves the three members and turns the vector on.
  - The pin allowance also covers future-format fixture inputs (current+1) and the generation operands that follow from the extra step, with their dependent expectations. The reviewer checks each such edit.
  - `st-newer-format-3`'s note cites D110.
- Drift from main (lead ruling, 2026-12-22, m-sxhfu5cx3g8tzvd11ifw2havjq). be47e16e already conflicts with main (59923114) in 17 files. When mission B lands on main, the orchestrator merges main into `feat/seat-entry-point` straight away, as one reviewed merge like 36c026a8. It also does one at any natural pause before then if main gets another big merge (the waits mission is next). It tells the lead each time.
- WP04 reopened for round 5 (lead ruling, 2026-12-22, m-cdnmnexhm7cz8gz4jvxq240eui). Codex's read-only review of the lane-d → lane-e merge (6e350bfa) found defects in WP04's own code. Round 5 fixes:
  - finding 1, WP04's side: refuse an implicit start when session history is unknown; WP05 serves the projection;
  - findings 2, 4, 5, 6, 7, 8 and 9;
  - finding 3: the ci.yml vector-index pin, with the slice-4 count derived from the index if that is a small change, otherwise 91.
  Each high fix (1, 2, 4) gets a test that fails first, and 4 is proven on macOS CI. Fable 5.2 builds; Codex high plus reviewer-renata on Opus 5.5 review. One build and one review, with no sixth round without a ruling. D110 records it. WP05 cannot start until WP04 is approved again (spec-kitty dependencies_not_satisfied).
- WP03 attach repo pointers (lead ruling, 2026-12-22, m-7y1bo30md1l92nf9l2kjeh1ksy). The join result's `role_policy` had no `repos`, and slice 4a freezes join-result shapes, so T014 could not render pointers. WP03 gets a one-time contract amendment, recorded in D110: `role_policy` gains optional `repos` (export-v2 item shape), and join serves it. That covers common.schema.json and its mirrors, pins, the embedded schema map, core.PolicyView, presentedPolicy in join.go, EffectivePolicy, and joinResult in supervisor.go. Repos stay out of the acknowledgement fields, with a test that a repos-only change leaves the acknowledgement digest unchanged. Also granted: the parkedIDs edit in active_ids_test.go and the slice-4a parked list (to turn on entry-attach-pointers), and the slice-4 contract-tests.md row for entry-policy-repos. WP03 leaves ci.yml unchanged; WP04 round 5's derived count covers it. The reviewer checks the amendment against this list.
- WP03 and WP04 round-5 rulings (lead ruling, 2026-12-22, m-yqiipxlhdx20lrcjo37b47t4uf):
  - WP03's builder reverted ci.yml with a file-level `git checkout`, with the intended outcome. Accepted; noted in the review record.
  - WP03's join-serving assertion in `internal/membership/acknowledge_test.go` is kept as a granted out-of-list file and recorded in D110. It was written after the implementation, so it is not a red-first test.
  - WP04 F1's hosted exemption is temporary. WP05's definition of done removes it, with a failing-first test.
  - WP04 at +901 against 744 is recorded in D110 for WP12's lean audit. Clear duplication a reviewer finds is trimmed in round 5.
  - F4: if an old-format macOS journal could stop or duplicate a live provider, that blocks WP04. One extra harmless resume or refusal is a known limit.
- WP04 round 6, the last (lead ruling, 2026-12-22, m-bo2s4oqoeieattyi60b6lqgxkp). Both round-5 reviewers (Codex high and reviewer-renata on Opus) asked for changes. Round 6 scope:
  1. F4 upgrade: compare boot ids only when the recorded one is in the current format. A failing-first test uses a substituted readBootID to feed an old-format id against a live provider and asserts no second start. A native macOS regression is added only if cheap.
  2. The unknown-history refusal applies only to vacant, unheld seats.
  3. The residual F2 replay gaps: dispatched but unsettled, and an unreadable proof.
  4. Codex's epoch race between the reread and the reservation.
  5. jq `ci != false`, and the boot-id refusal moved after checkStart.
  F5's relay and the F9 unknown case are recorded as known test limits. The hosted exemption stays in WP05, stated explicitly in D110. Fable builds; Codex high plus renata review. If round 6 still finds a blocker (a second provider, or a lost or stopped live provider), stop and bring the lead the choices. Anything else becomes a known limitation, and WP04 is approved.
- WP03 approval accepted (lead ruling, 2026-12-22, m-2m080dqva4x00ds7jy234uyu48). WP03's round 3 went past the two-round review cap without a ruling; it is accepted after the fact, and any further round needs a ruling first. WP12's lean audit is granted a new shared test file to hold the test bus fixture duplicated in internal/governance/publish_test.go and internal/wake/confirm_test.go.
- WP04 round 7 (lead ruling, 2026-12-22, m-rmfn07trkg87jtos3naq4np1sl). The round-6 reviewers split: reviewer-renata (Opus 5.5) approved; Codex high found a blocker, where a vanished tmux socket reads `absent` and start's explicit stop ends a live lease. Choice (B): start sends the explicit stop only when the bound session is not live; otherwise it refuses with the seat-status command. plan.md is amended. The test must fail first (terminal seat, live lease, socket file gone, provider running: start must not end the lease). Fable builds; Codex high plus renata review only this change. If it passes with no blocker, WP04 is approved; otherwise stop and return to the lead. D110 records every round-6 known limit, including that "UUID" means length 36 with four dashes and that the server refuses pinned starts until WP05 T025 (which gets the epoch-only fence meaning).
- WP04 round 7, fail safe (lead ruling, 2026-12-22, m-w0j6s0gvzpqstegtox7la5g0l0): with a bound session, an unknown session_state counts as live. Start sends no explicit stop and refuses with the seat-status command, so a lease is never ended on uncertainty. A ready seat with a lapsed lease also gets the refusal; the seat-status command reconciles through the guarded report and releases it. This is added to round 7's change and test, in the same review with both reviewers told. No further round. WP05 narrows the rule once session_state is served (in WP05's definition of done, with a test).
- WP04 round 7, final shape (lead ruling, 2026-12-22, m-0tu18oufish3f7eoh9t8wz3bvm). `seat status` does not reconcile a ready seat (reconcileSeat returns early unless uncertain or starting), so the fail-safe refusal names the explicit `session stop --seat S --launch L --epoch E`, with the warning to check the terminal first: is the provider still running? The operator confirms the release; the bus never ends a lease on uncertainty. If the server itself moves a ready seat with a lapsed lease to uncertain, the refusal says seat status will reconcile it. The rule moves into decideStart (shared by manual start and autostart). Absence proven by a boot-id change is exempt, so a real reboot still releases at once. WP08 step 2 and Quickstart 14 are amended. Tests: autostart with a live session and the socket gone gets no stop; a reboot still releases. The refusal text is improved (K3). D110 records (f), the guard reading unknown until WP05, and Codex's round-6 reverse-reboot limit. Review: renata plus Codex on this round's diff. This ends WP04's rounds; anything left that isn't a lost-provider blocker becomes a known limit.
- WP04 approved (lead ruling, 2026-12-22, m-sctk3mp9fdeabejfta9ahz7120, choice A). The round-7 reviewers split: reviewer-renata on Opus 5.5 approved; Codex high found a bind-before-stop race. The race is recorded as limit (h) in D110 (one authorized commit, ec8b0fb1, with no further review round). WP05 T025 carries three must-fixes that block its approval; mission C cannot merge with any open.
- Main merge timing corrected (lead, 2026-12-22, m-nc6si35xagpqj3uw7gxfdmzemo): this supersedes m-sxhfu5cx3g8tzvd11ifw2havjq for this mission. Main is not merged into the mission or lane branches while lanes are open. After consolidate, main is merged into feat/seat-entry-point once, before the post-merge fix pass and the whole-diff review, and every gate is rerun on the merged tree.
- WP05 grants (lead ruling, 2026-12-22, m-omoqqtjiyi7f2i8foj10b0x347). All seven are granted, and the commit lists every file touched outside WP05's owned files.
  1. Update 36 legacy seat-status and menu expectations in 21 ci:true slice-4 vectors, plus fixture vectors/fixtures/seated.json step 7, for the new members. Use exact values where deterministic; ignore pointers only for conversation_ref and session_state. hosted.json is edited in place, with no reformat.
  2. The vectors accept-stop-lost-reply-replacement (step 1), accept-resume-capacity-and-title (step 8), hc-switch-disabled (step 7) and start-attempt (step 11), and internal/api TestSeatLifecycleReopensAndFences: change each one's setup or mode (a never-joined conversation, or --resume) so it keeps its purpose. Expect state_conflict only where new-over-joined is itself the purpose. Each change is recorded in the commit message.
  3. Three Go tests that assert the old seat shape: gates seat_entry_test.go, membership TestSeatRecordKeepsFormat3Reservation, and migrate step6_test.go TestFormat6ShapeAgreement.
  4. A client-side usage check in internal/cli, so entry-configure turns on in WP05.
  5. entry-live-adoption step 0's expectation becomes session_state idle.
  6. A basis field in internal/governance/project.go's approvalRecord, replacing the SeatPolicies wrapper.
  7. "session_state": nil in the hosted fixture at internal/cli/hosted_create_integration_test.go.
- WP05 round-2 grants (lead ruling, 2026-12-22, m-9qv0yjhbm07ad2bhbon84c5j7i): the seed stops in internal/api/hosted_admission_test.go and internal/membership/hosted_closeout_integration_test.go name their bound session; internal/cli/hosted_resume_integration.go sends an explicit bound_session null; the slice-4 vector stops name bound_session. D110 records two known limits: a client-side-only fresh-start fence, and the 7-day D109 resume window default (agent-bus#296).
- WP05 round 3 (lead ruling, 2026-12-22, m-quk8kwjh3sp7385002tmocdykn): one final round fixes all six Codex round-2 findings, each with a test that fails first: (1) the stop witness is accepted only for an attended reservation and its own launch id; (2) start recovery never terminates a provider on an unconfirmed stop; (3) the in-window fence compares the attempted conversation's identity from the original decision; (4) the remaining menu ignore pointers become exact values; (5) configure checks joined history conversation-wide; (6) resume admission refuses if any matching session is live. Reuse of a proof preimage by a same-UID client is a D110 known limit (same-UID trust boundary, 2026-12-03), not single-use consumption. Up to +60 lines over the 456 allowance are granted; record the measured figure for the WP12 lean audit. A further provider-kill or conversation-overwrite finding after round 3 goes back to the lead; anything else becomes a known limit or a follow-up.

**Model routing from 2026-12-21** (Kent's decision, relayed by the lead, m-yn7by57a0y9h5c7q3cgo4xvegl):

- Packages not yet claimed are built by Claude Fable 5.2, with Opus 5.5 as fallback, and reviewed by Codex gpt-6.2-astra at high effort.
- WP01, built by Codex, is reviewed by Fable 5.2.
- Plan reviews and the post-merge whole-diff review of Claude-built work run on Codex at xhigh, or max where the plan is security-relevant.
- If Codex hits its limit, the review falls back to the Claude model that didn't build the package, and the review record says so.

**MVP**: contracts → B's predecessor migration → repos/seat approval → seat add plus unified start. No interim restart identity path. Autostart, alerts and questions use the same records and deterministic decisions.

## Shared-file ownership and integration

| Shared seam | Sole owner | Concrete handoff |
|-------------|------------|------------------|
| Normative schemas, catalogue, common/core contract types, runners, gates, freeze pins | WP01 | C-1..C-17 before implementation; append D110 last, even after a higher label; never renumber |
| membership/shapes.go and governance/shapes.go | WP02 | Format-6 runtime declarations include later repo, grant and seat fields; later WPs change behaviour in their files |
| launcher/backend.go, child.go, journal and CLI existing seat command grammar | WP04 | Foreground/process identity, optional launch pins, recorded-conversation fields and the narrow consent call site |
| membership/seats.go, seat_start.go, seat_evidence.go, api.go and API wire | WP05 | Transactional guards and ordinary grant wiring; prepare the actual question/menu and seat-alert/status read/callback seams using existing configureHostedReport-style hook pattern, without a new framework |
| membership/seat_join.go | WP11 | Widen resumeSeat last; explicit bind equality. Until then WP05's configure/reservation/save guards prevent a different configured conversation from reaching binding |
| install/handlers.go, core/operator_profile.go | WP06 | Existing-map extension for autostart handlers; pure shell/profile formatter callable by server without importing CLI |
| Consent implementation and fake provider screen mode | WP07 | Disjoint consent.go and fakeprovider tree; WP04 owns the terminal call/journal site |
| status page and alert source/wiring implementation | WP09 | Owner API only; no direct foreign record writes; final question/reach values supplied by WP10 |
| questions/menu derivation and wake supervisor | WP10 | Derived read with no question store/answer route; server-rendered commands; additional wiring in seat_questions_wiring.go |
| enroll/attach boundary, skill/help/docs and measured buildgate caps | WP12 | Recorded-provider predicate; final measured caps and full acceptance evidence |

Registration hooks exist solely for these concrete consumers and follow existing owner registration patterns. No WP may edit another's files to make a downstream check green. A missing seam is returned to its owner before integration, with planner reconciliation if the ownership map must change.

## Automated quickstart ownership

Every row has exactly one WP Definition of Done owner. Multiple tests in one row cover distinct clauses at their owning layers; they are not duplicate implementations of the same assertion. Names are proposed, except existing `TestSizeGate`. Each owner must assert the full quickstart row, including negative and positive controls, using its prompt's files.

| Row | Sole WP owner | Owning test / vector evidence |
|-----|---------------|-------------------------------|
| 1 | WP06 | TestSeatAddLocalRepoAndRetry; TestSeatAddCheckpointIdentity |
| 2 | WP06 | TestSeatAddInterruptedClone; TestSeatAddConcurrentLock |
| 3 | WP06 | TestSeatAddResolveRefusals |
| 4 | WP04 | TestAttendedSeatLifecycle |
| 5 | WP04 | TestTerminalRecordedConversation |
| 6 | WP05 | TestSeatRoleApprovalGrant |
| 7 | WP07 | TestConsentScreenHandshake |
| 8 | WP10 | TestSeatListAndStatusPhases |
| 9 | WP09 | TestSeatUnreadyTriggersAndControls |
| 10 | WP10 | TestSeatQuestionCommandsAndPins; TestSeatQuestionsKindsAndAuthority |
| 11 | WP10 | TestWakeSeatQuestionsBeforeAndAfterEnroll |
| 12 | WP10 | TestOperatorCredentialMissingSeatProfile |
| 13 | WP08 | TestAutostartUnitRendering; TestAutostartKindControllerRatchet |
| 14 | WP08 | TestAutostartReconcileTable; TestAutostartEndpointWait |
| 15 | WP06 | TestLaunchPrintSeatWorkspaceMismatch |
| 16 | WP03 | TestReposHandWrittenExport; TestRepoOnlyRepublishNoAcknowledgement; TestAttachRepoPointers |
| 17 | WP06 | TestSeatAddAdoptionSameIdentity (after WP11) |
| 18 | WP02 | TestFormat6MigrateReopenRestore; TestFormat6CorruptSeat |
| 19 | WP12 | TestSeatFlowSkillText |
| 20 | WP11 | TestSeatRestartUsesMissionB; TestSeatRestartPastWindowFresh; TestSeatRestartRemovedFreshConversation |
| 21 | WP12 | Existing TestSizeGate plus measured R-17 allocation ledger |
| 22 | WP04 | TestStartSeatModeDecision (after WP05/WP11) |
| 23 | WP12 | TestEnrollProviderBoundary |
| 24 | WP04 | TestAttendedPreflightNoReservation; TestProviderIdentitySurvivesLauncher |
| 25 | WP06 | TestSeatAddRenameRecovery |

WP01 supplies black-box vectors and schema coverage for all changed surfaces but does not also claim these acceptance rows. WP12 aggregates the results without taking ownership of rows 1–18, 20, 22, 24 or 25. No automated check is replaced by a manual observation.

## Manual acceptance ownership

| Row | Owner | Required evidence |
|-----|-------|-------------------|
| M1 | WP08; WP12 aggregates | Native Linux, lingering, reboot, marked seat enrolled and requested-only seat unalerted, remote seat list; provider survives runner exit, unit stop, disable and rerun |
| M2 | WP12 | Real Windows PowerShell attended add/start/exit lifecycle, no pasted prompt or approval boundary, exact versions |
| M3 | WP07; WP12 aggregates | Installed Claude Code version, observed supported consent screen/keys, or explicit FR-007 deferral |
| M4 | WP08; WP12 aggregates | Native macOS logout/login, provider survives runner exit, launchctl bootout, disable and rerun |

Lead runs the real checks before the PR leaves draft. Native Linux/macOS/Windows suite evidence is required; cross-compiling does not count as native execution. Use scratch environments; do not add host scripts or units to this repository.

## Requirement mapping

**Slice-1 cut (2026-12-22):** the table below is the original mapping. Under lead ruling m-yoiwkxeln7liathg6ne8opn3ji (Kent's scope reset, 2026-12-22) and m-hyvm4zi38ahwpsn4q97898n8az, the rows served only by WP08–WP11, plus FR-013 and FR-014, are deferred (spec.md, "Deferred to later slices"); the other rows stand.

The following covers every FR-001..FR-014, NFR-001..NFR-003 and C-001..C-005, plus SC-001..SC-006. Contract-delta C-1..C-17 are deliberately distinct from spec constraint C-001..C-005; only spec IDs enter frontmatter.

| Requirement | WPs |
|-------------|-----|
| FR-001 | WP02, WP04, WP05, WP06 |
| FR-002 | WP04 |
| FR-003 | WP02, WP04, WP05 |
| FR-004 | WP05, WP09, WP10 |
| FR-005 | WP09 |
| FR-006 | WP08 |
| FR-007 | WP07 |
| FR-008 | WP11 |
| FR-009 | WP10 |
| FR-010 | WP09, WP10 |
| FR-011 | WP06 |
| FR-012 | WP02, WP03 |
| FR-013 | WP04, WP05, WP06, WP11 |
| FR-014 | WP12 |
| NFR-001 | WP06, WP12 |
| NFR-002 | WP08, WP09, WP12 |
| NFR-003 | WP01, WP02, WP03, WP04, WP05, WP06, WP07, WP08, WP09, WP10, WP11, WP12 |
| C-001 | WP03, WP06, WP08, WP10, WP12 |
| C-002 | WP11, WP12 |
| C-003 | WP04, WP06, WP07, WP08, WP12 |
| C-004 | WP01, WP02, WP03, WP05, WP12 |
| C-005 | WP01, WP05, WP10, WP11, WP12 |
| SC-001 | WP06, WP12 |
| SC-002 | WP04, WP12 |
| SC-003 | WP08, WP09, WP12 |
| SC-004 | WP11, WP12 |
| SC-005 | WP09, WP10, WP12 |
| SC-006 | WP08, WP12 |

All WPs apply C-004 contract-first discipline and the pre-PR lean audit even where those are not the primary frontmatter references. Contract coverage: C-1/C-2 → WP02/WP05; C-3/C-4 → WP04/WP05/WP10; C-5/C-6/C-7 → WP06/WP10; C-8/C-9 → WP03; C-10/C-11/C-12 → WP09/WP10; C-13 → WP09; C-14 → WP08; C-15 → WP07; C-16 → WP11; C-17 → WP12. WP01 owns their schemas/vectors/catalogue/mirrors and single freeze row.

## R-17 size allocation and lean audit

R-15's first two totals/ceilings are superseded. R-17 is about **3,460 added non-test Go lines**, plus about **8,200 test lines**; the 20% mission allowance is 4,152 lines (about 4,150). Schemas/vectors/docs do not count as Go additions. Compare against mission A and separate mission B's own changes; do not charge B twice.

| WP | R-17 component split | Planned Go | +20% allowance |
|----|----------------------|-----------:|---------------:|
| WP01 | Contracts/core codes/shapes | 180 | 216 |
| WP02 | Storage format step, including declaration preparation | 120 | 144 |
| WP03 | Governance repos and attach pointers | 150 | 180 |
| WP04 | Attended 560 + shared CLI 60 | 620 | 744 |
| WP05 | Membership 270 + governance seat grant 110 | 380 | 456 |
| WP06 | Provisioning/workspace/operator rendering | 640 | 768 |
| WP07 | Consent | 140 | 168 |
| WP08 | Service/install/CLI autostart | 420 | 504 |
| WP09 | Manager 90 + status 80 | 170 | 204 |
| WP10 | Membership 130 + shared CLI 180 + wake 90 | 400 | 480 |
| WP11 | Shared CLI restart 120; seat guards replace existing code | 120 | 144 |
| WP12 | Channel boundary 90 + skill/help 30 | 120 | 144 |
| **Total** | **Shared CLI 360; membership 400 counted once** | **3,460** | **4,152** |

These are suballocations of the R-17 component estimate, not additions to it. Shared shape/wiring lines are charged once to their actual owner and reconciled in the measured ledger. Storage's declaration work and contracts/core declarations must not be counted a second time in membership/governance. WP12 updates `internal/buildgate/gates_test.go` to measured package caps, preserving exact-count gates and import rules. Each WP records its delta before the PR. NFR-003 permits a justified recorded overrun; it does not permit unrecorded cap inflation or dropping required behaviour.

Every WP Definition of Done requires contract-vector passes, a lean audit before the PR (cut untested/non-normal-use machinery; no machinery for rare cases), and its size allocation or a reasoned overrun. The mission makes deletable about 1,340 external Python autostart lines plus the helper/unit and hand-kept files; actual estate deletion is a later operator cutover outside this repository.
