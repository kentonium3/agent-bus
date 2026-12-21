# Implementation Plan: Commitments and the absence ladder

**Branch**: `kitty/mission-commitments-01MAB60T` → `feat/commitments` | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/commitments-01MAB60T/spec.md`

**Note**: This template is filled in by the `/spec-kitty.plan` command. See `packs/built-in/missions/mission-steps/software-dev/plan/prompt.md` for the execution workflow.

The planner will not begin until all planning questions have been answered. Those answers are recorded in this document (Planning alignment) before later phases.

## Summary

Part 1 of agent-bus#114. A **commitment** is a manager-held record: a scope's standing commitment to keep moving toward a stated end, owned by a role or a named seat, with opaque tracked refs. The bus watches it.

- **Progress:** only work steps on a tracked ref and messages whose `relates_to` names the commitment count.
- **Quiet:** after one stall window without progress, the owner's live session is prompted and the lead is always told.
- **Unresponsive:** three windows later, the controller makes an **operator step** and tells the lead.
- **Presumed abandoned:** 24 hours later, or past an operator pause's away limit, the lead gets a reassignment proposal.
- **Lead absent:** a project whose lead stays absent for 10 minutes while it owes work is raised the same way.
- **The bus never acts on work** (C-002).

Technical approach (decisions in [research.md](research.md), records in [data-model.md](data-model.md), surfaces in [contracts/surfaces.md](contracts/surfaces.md)):

- **Manager owns everything new.** Three additive families: `manager/commitments`, `manager/operator_steps`, `manager/lead_absence`. Six ops: `commitment.create|read|keep|withdraw|pause|resume`. Manager becomes the sweeper's third rule source.
- **Narrow seams from the other owners**, wired in `internal/api/wire.go`:
  - messaging reports work steps and tagged messages (`Commitments`);
  - membership reports lead departures (`LeadHook.LeadDeparted`) and resolves owners (`OwnerSession`);
  - governance supplies program floors (`ProgramFloors`);
  - roster shows owned commitments (`Commitments.Owned`).
- **Widened in place, format 3:**
  - `relates_to` accepts `{commitment}`;
  - the alert event carries a commitment or a project;
  - policy `expiry` gains five optional thresholds;
  - programs gain optional `floors`.

## Planning alignment

Discovery was minimized (spec, Confirmed intent). Engineering questions were answered from the record; Kent is away until 2027-01-04.

| Question | Answer | Source |
|---|---|---|
| Who creates? | The current lead, the operator, or a member for its own seat or role | spec FR-002; lead ruling 2026-12-21; research F-04 |
| Commitment id prefix? | `cm-` (`c-` is the bearer id prefix) | research F-02 |
| Where do ladder state and retention live? | In the commitment record and the step record; `manager/alerts` is untouched | research F-09, F-11 |
| How is lead absence timed? | From the lead's departure (`LeadHook.LeadDeparted`), raised by the sweep | research F-13 |
| Tagged message with no live lead? | Recorded without delivery; it still counts as progress | research F-08 |
| Store format? | Stays 3: additive families and optional members | NFR-006 |
| Freeze row? | D95 | research F-19 |

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`), standard library only.
**Primary Dependencies**: none new. Touched packages: `internal/manager` (most of the work), `messaging`, `membership`, `governance`, `roster`, `core`, `cli`, `wake` (descriptor only), `status` (family table), `api` (wiring, route count), `storage/migrate` (frozen format-3 shapes), `contracttest` gates, `buildgate`, and `install` skill text.
**Storage**: the embedded bus store at format 3.
- Three new additive manager families. Widened in place: `messaging/messages` (`relates_to`, `alert`), `governance/policies` (`expiry`) and `governance/programs` (`floors`).
- No migration step. An older binary refuses a store holding new members of a family it knows (`record_corrupt`), but it validates registered families only (`storage/store.go:136`), so it may silently ignore the new manager families: reopening under an older binary does not establish compatibility. The only supported recovery is restoring a `controller snapshot` taken before the first candidate write (D85; fix-forward rule; #82). (Amended 2026-12-21, post-plan review finding 6.)
- The store-reopen check (NFR-006) opens a store written by current `main`.

**Testing**:
- **Owning checks:** black-box contract vectors against the built binary (`cmd/contract-test`), one owning check per behaviour. Timed vectors run on the contract clock (`--logical-time` with a `contractclock` candidate) and set small thresholds in their policy.
- **Go tests** only where no vector reaches: the governance digest table, the wake descriptor and argument tables, the operator-seam call, and the agent-instruction parse test.
- **Local CI mirror:** gofmt; `go vet` for linux, windows and darwin; `go test ./...`; `-tags contractclock`; `-tags hostedintegration`; buildgate; `contract-test validate`; hygiene. The PR's Linux, macOS and Windows checks are the gate (NFR-005). No Actions changes.

**Target Platform**: Linux, macOS and Windows (one binary per OS and architecture).
**Project Type**: a single Go module (`cmd/`, `internal/`, `docs/design/`).
**Performance Goals**:
- A stage is entered within one sweep interval (250 ms, `internal/manager/api.go` `SweepInterval`) plus 1 s of its due time (NFR-007).
- `Due` reads the active commitments, the pending lead-absence records and their thresholds each sweep. That is fine at the expected tens to hundreds of commitments (research F-09). A progress report scans one project's commitments by key prefix.

**Constraints**:
- No bearer material in any record, alert or read; operator actions record `"operator"`.
- Every write is keyed and replay re-checks authority.
- Tracked refs, evidence refs and reasons are opaque.
- The ladder only records and alerts.
- No host-side helper (C-004).
- Size caps are raised only by measured deltas, with the reason, in the commit that grows (NFR-004).
- Two review rounds per checkpoint.

**Scale/Scope**: about 900–1,150 production Go lines across seven work packages (see the WP guidance), plus schemas, vectors, freeze pins and skill text. `manager` roughly doubles.

## Charter Check

*GATE: passed before research; re-checked after design (2026-12-21).*

| Principle | Status |
|---|---|
| P1 Deterministic core, judgment at the edge | The ladder, matching and recipients are mechanical and run in the controller. Agents keep judgment: create, keep, withdraw, and whether to reassign. Agent-facing steps are in the table below. |
| P2 Contracts first | Each WP lands its schemas, D95 freeze clause and owning vector with (and before approval of) its code. Frozen-contract widenings carry dated notes on D95. |
| P3 One writer | Manager alone writes the three new families. Messaging writes messages and reports progress through `Commitments`. Membership reports departures. Governance owns policy and floors. Roster only reads. |
| P4 Explicit state machines | `state` (active → kept \| withdrawn) and `ladder.stage` (none → quiet → unresponsive → abandoned, progress → none), with the transitions enforced in manager (data-model diagram). |
| P5 Idempotent, at-least-once | All five writes are keyed; replays re-check authority. Stage alerts are recorded with the stage in one transaction, so a restart never repeats one (NFR-002). Replays never count as progress. |
| P6 Honest results | `owner_unreachable` is stated, not hidden. A tagged message with no recipient returns `deliveries: []`. A late lead gets the current stage only. Refusals use catalogue codes. |
| P7 Nothing hidden | `commitment.read` shows the full record, including the ladder and the resolved owner session. Steps and absences are readable through `controller.status`. |
| P8 Deep modules, small surfaces | Six ops in one component and no new MCP tool. `relates_to` is reused rather than adding a flag. |
| P9 API first | The CLI and skill text are clients of the HTTP ops. |
| P10 Seams named | `OperatorChannel` (default no-op) and `SetAway` (the operator pause is its only source) are named and not over-built. |
| P11 Least privilege | Pause and resume take the operator bearer only. Members create only for their own seat or role. Cross-project ids are `not_found`. |
| P12 Local first | Nothing external; no notification channel. |
| P14 Observable | New rules appear in the log-line and `last_change` enums; families appear in controller status. |
| P15 Fix forward | Additive families and optional members; the store-reopen evidence covers NFR-006. |
| P16 Deletion | This replaces the Python watchdog's promise path. Its retirement is a follow-on outside this repo (C-004: not bridged). |
| Review rule | Claude implements; Codex at its most capable model reviews every WP and the post-plan and post-merge checkpoints (C-007). |
| Lean rule | One owning vector per behaviour. Rare cases are documented limits (research "Calls recorded", F-11, F-13). |
| Boundary | No mission state is read or written; refs are opaque. |

**Agent-facing steps (P1)**

| Step | Who | Class | Est. tokens per use |
|---|---|---|---|
| `commitment create` | lead, or a member for itself | judgment (statement, owner, refs) | ~300 in, ~400 out |
| Tag progress (`--relates-to cm-…`) | any member | mechanical flag on an existing send | +~15 per message |
| Answer a quiet prompt | owner | judgment | ~200 to read the alert |
| `commitment keep --evidence-ref` | owner | judgment (is the end reached?) | ~150 |
| `commitment withdraw` | lead | judgment | ~150 |
| Act on an abandoned proposal | lead | judgment (reassign or withdraw) | ~300 |
| `commitment read` | anyone | mechanical | ~400–1,500 out |

No violations, so Complexity Tracking is empty.

## Project Structure

### Documentation (this mission)

```
kitty-specs/commitments-01MAB60T/
├── spec.md  plan.md  research.md  data-model.md  quickstart.md
├── contracts/surfaces.md
├── checklists/
└── tasks.md, tasks/  (from /spec-kitty.tasks)
```

### Source Code (repository root)

```
internal/manager/     api.go (Deps, Ops, interfaces), sweeper.go (third source, ruleOwner),
                      publish.go (retained commitment and step alerts on LeadArrived/PublishOpenAlerts);
                      new: commitments.go (record, families, create/read), lifecycle.go (keep, withdraw,
                      pause/resume, SetAway), progress.go (WorkProgress, Tagged), ladder.go (Due/Apply, stages),
                      steps.go (operator steps, OperatorChannel), absence.go (lead absence), owned.go (roster fact)
internal/messaging/   api.go (Commitments interface, setter, relation struct), messages.go (send shapes, store shape,
                      alert shape, PublishAlert rules, commitment branch), related.go, work.go, defer.go, cancel.go
                      (progress calls), obligations.go (OpenWork)
internal/membership/  api.go (LeadHook.LeadDeparted), remove.go, expiry.go (call it); new owner.go (OwnerSession)
internal/governance/  shapes.go (expiry members, floors shape), programs.go (floors, ProgramFloors)
internal/roster/      api.go (Commitments dep), roster.go (candidate.commitments)
internal/core/        types.go (Expiry fields, AlertEvent members), due.go (four rule constants)
internal/cli/         commands.go, help.go, shapes.go, grammar.go (relates-to prefix), agent_instructions_test.go
internal/wake/        tools.go, tools_test.go, testdata/tool-schema-bundles.json
internal/status/      controller.go (three family rows)
internal/storage/migrate/frozen.go (messages relates_to and alert, policies expiry, programs floors)
internal/api/         wire.go, routes_test.go (54 → 60)
internal/install/skills/agent-bus/shared.md
internal/buildgate/gates_test.go; internal/contracttest/gates/testdata/{freeze-rows.txt, frozen-vector-ids.txt}
docs/design/slice-1-contracts/  schemas/{http,cli,store,events}, common.schema.json, vectors/*.json, surfaces.md,
                                freeze.md (D95), contract-tests.md
docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json
docs/design/slice-5-contracts/  controller.status schemas (HTTP, CLI), log-line.schema.json, status vectors
docs/collaboration.md, README.md
```

**Structure Decision**: the existing single-module layout; no new package. New manager files keep each concern reviewable.

## Complexity Tracking

None.

## Implementation Concern Map

### IC-01 — Thresholds and program floors

- **Purpose**: make the five ladder thresholds configurable per project, with program floors on the two operator-facing ones.
- **Relevant requirements**: FR-011, NFR-006.
- **Affected surfaces**:
  - `core.Expiry` (+5 `omitempty` fields) and governance `expiryShape`;
  - program configure request, `ProgramView.Floors` and `ProgramFloors(tx, project)`;
  - `frozen.go` (policies, programs);
  - the common `expiry` and `program_view` definitions, the policies and programs store schemas, and the `program.configure` request and response schemas.
- **Owning checks**:
  - the existing governance digest table gains rows: new members accepted, omission leaves the digest unchanged, defaults (`internal/governance/digest_test.go`);
  - vector **`program-floors`** (`vectors/program.json`): `program.configure` with floors, then read back, with an unchanged digest when they are omitted;
  - the effective-max behaviour is owned by `lead-absent` (IC-06).
- **Sequencing/depends-on**: none.
- **Risks**: a non-`omitempty` field would change every policy and program digest and notify every holder. Mitigation: the digest table asserts the unchanged digest.

### IC-02 — Commitment record, create and read

- **Purpose**: store commitments and let leads, the operator and self-owning members create them, and members read them.
- **Relevant requirements**: FR-002, FR-012, NFR-003, NFR-006.
- **Affected surfaces**:
  - manager `commitments.go`, `api.go` (Deps, `Ops()`), and registration of all three families (shapes fixed now);
  - membership `OwnerSession`;
  - `wire.go` (construct manager before roster; deps);
  - `status/controller.go` (three rows) and the slice-5 status schemas and vectors;
  - `routes_test.go` (+2 here);
  - schemas: `commitment.create` and `commitment.read` (HTTP request and response), the three store schemas, and the common definitions `commitment_id` and `commitment_view`;
  - D95, slice-1 `surfaces.md` transport rows.
- **Owning check**: vector **`commitment-create`** (`vectors/commitments.json`). It covers:
  - create by the lead, by the operator with `project`, and by a worker for its own seat;
  - refusals: a worker for another seat (`forbidden`), a role with limit > 1 (`role_not_unique`), an unknown or foreign seat (`unknown`), `project` on a session (`not_allowed`);
  - replay returns the original; a stale-acknowledgement replay is `acknowledgement_required`;
  - read lists and shows, with `owner_session`;
  - a session of another project reading the id gets `not_found`;
  - the store record has no bearer id.
- **Sequencing/depends-on**: IC-01 (shared common schema and D95 row; single lane).
- **Risks**: authority drift between handler and replay. Mitigation: one `authorizeCreate` function called by both.

### IC-03 — Keep, withdraw, pause/resume, the away seam and the CLI

- **Purpose**: end commitments and hold their clock, and give every op a CLI row.
- **Relevant requirements**: FR-008 (record part), FR-009, FR-015, FR-004 (CLI `--relates-to` prefix).
- **Affected surfaces**:
  - manager `lifecycle.go` (`SetAway`);
  - schemas for keep, withdraw, pause and resume, and the CLI responses for all six ops;
  - `internal/cli` (`commands.go` rows, `help.go`, `shapes.go`, the `grammar.go` `relates-to` prefix rule);
  - `routes_test.go` (+4).
- **Owning checks**:
  - vector **`commitment-end`** (`vectors/commitment-end.json`):
    - keep by the owner with `evidence_ref`;
    - keep without it is `request_invalid`, by a non-owner is `forbidden`, and keep of a kept commitment is `state_conflict`;
    - withdraw by the lead; withdraw by a worker is `forbidden`;
    - pause and resume by the operator; pause with a session bearer is refused; pause twice is `unchanged`;
  - vector **`commitment-cli`** (`vectors/cli.json`): each CLI row parses and maps.
  - The clock-holding behaviour is owned by `commitment-pause` (IC-05). The FR-015 positive control is that pause and resume reach `SetAway` (review check).
- **Sequencing/depends-on**: IC-02.
- **Risks**: the CLI cap is at its limit (8015/8015); the raise is a measured delta. The `relates-to` prefix rule must keep `m-` ids mapping to `request` (existing `msg-work-related` stays green).

### IC-04 — Progress seams

- **Purpose**: count work steps on tracked refs and commitment-tagged messages as progress, and nothing else.
- **Relevant requirements**: FR-003, FR-004, C-003, NFR-003.
- **Affected surfaces**:
  - messaging `Commitments` interface and setter;
  - progress calls in assign, begin (`ok` only), defer, finish and cancel;
  - the `relates_to` commitment branch with its recipients rule;
  - the send shape, runtime store shape and frozen messages shape;
  - manager `progress.go`;
  - `http/message.send.request`, `store/messaging-messages`;
  - wake `message_send.relates_to` → `relates_to_id`, `mcp-tools.schema.json`, `tool-schema-bundles.json`, and the definition pin.
- **Owning checks**:
  - vector **`commitment-progress`** (`vectors/commitment-progress.json`):
    - tagged progress by a worker reaches the lead and moves `clock_start`;
    - the lead's own tag has no recipients;
    - an untagged message does not move it;
    - assign with an equal `work_ref` moves it, a substring does not;
    - a tag of another project's commitment is `not_found`, of a kept one `state_conflict`;
    - kind `note` with a commitment is refused;
  - `TestToolArguments` gains a `cm-` row.
- **Sequencing/depends-on**: IC-03 (CLI prefix rule), IC-02.
- **Risks**:
  - a missed call site lets a step go uncounted. Mitigation: the vector covers assign and begin, and one helper is called at all five points;
  - a zero-recipient message must not break readers (only `publishWork` indexes deliveries; research F-08).

### IC-05 — Ladder engine, alerts, operator steps and retention

- **Purpose**: escalate quiet commitments exactly once per stage per recipient, across restarts, and never act on work.
- **Relevant requirements**: FR-005, FR-006, FR-007, FR-008 (clock), NFR-002, NFR-007, C-002, SC-001–SC-004.
- **Affected surfaces**:
  - manager `ladder.go` and `steps.go` (`OperatorChannel`);
  - `sweeper.go` (`collectDue`, `ruleOwner`);
  - `publish.go` (retained alerts on `LeadArrived` and `PublishOpenAlerts`);
  - `core.AlertEvent` and four rule constants;
  - messaging `PublishAlert` texts and alert shape;
  - `frozen.go` (message alert);
  - `events/alert.schema.json` and `store/messaging-messages` (alert);
  - slice-1 `surfaces.md` exact alert strings;
  - the slice-5 rule enums.
- **Owning checks**: vectors in `vectors/commitment-ladder.json`, on the contract clock:
  - **`commitment-quiet`** (US1): exactly one owner prompt and one lead alert; tagged progress ends the episode; an owner that is the lead gets one alert; an unreachable owner gives `owner_unreachable` to the lead only.
  - **`commitment-ladder`** (US2): unresponsive with one step and one lead alert, then abandoned with one proposal; `work read`, `seat status` and session reads are unchanged (SC-002); progress at abandoned starts a new episode.
  - **`commitment-pause`** (US3): no stage while paused; abandoned past the away limit; resume restarts the clock.
  - **`commitment-restart`** (NFR-002): `server_stop`/`server_start` mid-ladder repeats nothing; an alert retained with no lead is delivered once at the next lead's acknowledgement.
  - Go test `TestOperatorChannelStep` (manager) checks that the seam receives each step.
- **Sequencing/depends-on**: IC-04 (progress), IC-03 (pause), IC-01 (thresholds).
- **Risks**:
  - an `Apply` that writes nothing would loop the sweep. Mitigation: Apply always advances (research F-09);
  - controller downtime fires overdue stages together at restart (documented limit);
  - the `messages.go` alert shape and `frozen.go` are shared with IC-04 (sequential edits).

### IC-06 — Lead absence

- **Purpose**: raise a project that owes work while its lead stays absent.
- **Relevant requirements**: FR-010, FR-011 (floor effect).
- **Affected surfaces**: manager `absence.go` (`LeadDeparted`, Due/Apply for `lead_absent`, the create hook); membership `LeadHook` + calls in `remove.go` and `expiry.go`; messaging `OpenWork`.
- **Owning check**: vector **`lead-absent`** (`vectors/lead-absent.json`, contract clock):
  - a lead heartbeat stop with an active commitment gives one step and one retained alert delivered to the next lead;
  - a return before the threshold raises nothing;
  - a project with nothing owed raises nothing;
  - a program floor above the project value delays the raise to the floor.
- **Sequencing/depends-on**: IC-05 (steps, retention).
- **Risks**: a lead already gone before the upgrade is not raised until the next departure or create (documented limit, research F-13).

### IC-07 — Roster fact

- **Purpose**: show an idle worker's owned commitments as a fact.
- **Relevant requirements**: FR-013.
- **Affected surfaces**: roster `api.go` and `roster.go`; manager `owned.go`; `wire.go`; the `project.roster` response schemas (optional `commitments`).
- **Owning check**: vector **`roster-commitments`** (`vectors/roster.json`): the owner seat's session shows the id; other sessions show no member.
- **Sequencing/depends-on**: IC-02.
- **Risks**: none material. `omitempty` keeps existing roster vectors unchanged.

### IC-08 — Skill text and docs

- **Purpose**: teach agents to create, tag, keep and withdraw commitments, and why untagged progress goes quiet.
- **Relevant requirements**: FR-014.
- **Affected surfaces**: `internal/install/skills/agent-bus/shared.md` ("Commitments" section); `agent_instructions_test.go` minimum count; `docs/collaboration.md`; README (commands and known limitations).
- **Owning check**: `TestAgentInstructionCommandsParse`.
- **Sequencing/depends-on**: IC-03, IC-04.
- **Risks**: none.

### IC-09 — Compatibility and platforms

- **Purpose**: prove nothing existing breaks and an existing store reopens.
- **Relevant requirements**: FR-001, NFR-005, NFR-006, SC-005.
- **Affected surfaces**: none new; slice-5 status vectors (family rows) and the D95 freeze delta list.
- **Owning checks**: all existing slice-1, 4a, 5 and 6 suites (positive control); `store-reopen` with a store written by `main` (cross-binary reopen evidence recorded in the final WP); the PR's three-platform CI.
- **Sequencing/depends-on**: all.

## Test budget

- **Owning vectors (new):** `program-floors`, `commitment-create`, `commitment-end`, `commitment-cli`, `commitment-progress`, `commitment-quiet`, `commitment-ladder`, `commitment-pause`, `commitment-restart`, `lead-absent`, `roster-commitments` (11). Existing vectors change only by the listed freeze deltas (slice-5 family rows).
- **Go tests:** rows in the governance digest table; rows in `TestToolArguments`, `TestToolSchemaBundles` and the definition pin; one new `TestOperatorChannelStep`; the agent-instruction minimum. No other new top-level tests.
- **Must-cover security cases (NFR-003):**
  1. **Cross-project:** a session in project B gets `not_found` for read, keep, withdraw and tag of a project-A commitment (`commitment-create`, `commitment-progress`).
  2. **Operator-only:** pause and resume with a session bearer are refused (`commitment-end`).
  3. **Replay standing:** a create replayed after the acknowledgement went stale is `acknowledgement_required`, and a withdraw replayed by a session that lost lead is `forbidden` (`commitment-create`, `commitment-end`).
  4. **Self-ownership only:** a worker creating a commitment owned by another seat, or by a role it does not hold, is `forbidden`; keep by a non-owner is `forbidden`.
  5. **No bearer material:** a store-record step in `commitment-create` and the operator-created commitment show `"operator"`, never a `c-` id.

## WP guidance (for /spec-kitty.tasks)

**Lanes: one lane, one chain** (WP01 → WP07), as in slice 3. Every WP touches the shared contract files. These are **sanctioned shared edits**, appended in WP order:
- `internal/buildgate/gates_test.go`, `README.md`;
- `docs/design/slice-1-contracts/{freeze.md, surfaces.md, contract-tests.md, schemas/common.schema.json, schemas/store/messaging-messages.schema.json}`;
- `internal/contracttest/gates/testdata/{freeze-rows.txt, frozen-vector-ids.txt}`;
- `internal/storage/migrate/frozen.go`, `internal/api/wire.go`, `internal/api/routes_test.go`;
- the slice-5 `controller.status` and `log-line` schemas, `internal/messaging/messages.go`.

Every other file is owned by exactly one WP.

| WP | Concerns | Owned files (beyond the shared set) | Est. production Go lines |
|---|---|---|---|
| WP01 Thresholds and floors | IC-01 | `internal/governance/{shapes.go, programs.go}`, `internal/core/types.go` (Expiry), `internal/governance/digest_test.go`, store schemas `governance-policies`, `governance-programs`, `program.configure` HTTP/CLI schemas, `vectors/program.json`; also (post-plan review finding 4) `internal/membership/standing.go` (`ProgramView`), the program adapter in `internal/api/wire.go`, and the `program.status` HTTP/CLI response schemas | governance +30–40, contract +5 (exact), storage +2 |
| WP02 Record, create, read | IC-02 | `internal/manager/{api.go, commitments.go}`, `internal/membership/owner.go`, `internal/status/controller.go`, the three manager store schemas, `commitment.{create,read}` HTTP schemas, `vectors/commitments.json`, slice-5 status vectors | manager +200–240, membership +18–25, status +3, api +6–10 |
| WP03 Keep, withdraw, pause, CLI | IC-03 | `internal/manager/lifecycle.go`, `internal/cli/{commands.go, help.go, shapes.go, grammar.go}`, `commitment.{keep,withdraw,pause,resume}` HTTP schemas and all `cli.commitment.*` schemas, `vectors/commitment-end.json`, `vectors/cli.json` | manager +100–130, cli +40–55 |
| WP04 Progress seams | IC-04 | `internal/messaging/{api.go, related.go, work.go, defer.go, cancel.go}`, `internal/manager/progress.go`, `internal/wake/{tools.go, tools_test.go, testdata/tool-schema-bundles.json}`, slice-4a `mcp-tools.schema.json`, `http/message.send.request`, `vectors/commitment-progress.json` | messaging +50–65, manager +40–55, storage +1–2, wake +0–3 |
| WP05 Ladder engine | IC-05 | `internal/manager/{ladder.go, steps.go, sweeper.go, publish.go}`, `internal/core/due.go`, `core/types.go` (AlertEvent), `events/alert.schema.json`, `vectors/commitment-ladder.json`, `internal/manager/steps_test.go` | manager +230–290, messaging +15–20, contract +7–9 (exact), storage +2 |
| WP06 Lead absence | IC-06 | `internal/manager/absence.go`, `internal/membership/{api.go, remove.go, expiry.go}`, `internal/messaging/obligations.go`, `vectors/lead-absent.json` | manager +70–90, membership +8–12, messaging +12–16 |
| WP07 Roster, skill text, docs, compatibility | IC-07, IC-08, IC-09 | `internal/roster/{api.go, roster.go}`, `internal/manager/owned.go`, `project.roster` response schemas, `vectors/roster.json`, `internal/install/skills/agent-bus/shared.md`, `internal/cli/agent_instructions_test.go`, `docs/collaboration.md` | roster +12–18, manager +12–18, api +2 |

**Per-component totals (estimates, before review):**

| Component | Now / cap | Estimated delta |
|---|---|---|
| manager | 601 / 603 | +650–820 |
| messaging | 3568 / 3568 | +77–100 |
| governance | 1380 / 1396 | +30–40 |
| membership | 5330 / 5346 | +26–37 |
| roster | 347 / 357 | +12–18 |
| cli | 8015 / 8015 | +40–55 |
| contract | 1370, exact | +12–14, set to the measured value |
| storage | 3409 / 3409 | +5–6 |
| status | 1734 / 1734 | +3 |
| api | 2137 / 2137 | +8–12 |
| wake | 2404 / 2404 | +0–3 |

Every component except roster, governance and membership is at its cap today, so nearly every WP raises a cap by its measured delta in the same commit. Re-estimate after the post-plan review folds: project experience is that pre-review estimates run 2–4× low.

**Review order:** post-plan Codex review of spec, plan, research, data-model and surfaces before tasks. Each WP gets a Codex review (C-007), then the post-merge Codex review of the whole diff before `feat/commitments` reaches `main`.

## Post-plan review

Codex (gpt-6.1-sol) reviewed the plan on 2026-12-21: ready-with-fixes, six findings, all folded (research.md, *Post-plan review folds*). Lead-absence continuity, response-projection widening, operator actor in record metadata, floors through `program.status`, stage anchoring to actual entry time, and the downgrade note.

## Not in this mission

- **Waits** (deadline-backed, renewal-limited, satisfiable from outside): part 2.
- **Operator notification delivery** (ntfy, pages), operator reminders and quiet hours: the notification-seam mission (Kent Q5, Q9). The `OperatorChannel` default records only.
- **The closed-lid absence source** (#225): it will call `SetAway`; not built.
- **Links to Desired Outcomes** (`serves`), program-scoped commitments, `after`/`starts_at` dependencies and schedules (research §5.1 shapes): later, by Kent Q8.
- **Automatic reassignment or any work transition** caused by the ladder (C-002).
- **Shared `manager/episodes`** for request rules (stall-detection §6.1); `manager/alerts` stays as is.
- Pruning ended commitments; paging `commitment.read`; per-project caps on commitments.
- MCP tools for commitment ops.
- Importing the Python watchdog's `promises.json` (C-004).
- Delivering retained alerts at a continuity rejoin (unchanged retention class; README limit).
