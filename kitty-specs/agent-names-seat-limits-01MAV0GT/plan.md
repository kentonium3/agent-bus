# Implementation Plan: Agent names and seat limits

**Branch**: `kitty/mission-agent-names-seat-limits-01MAV0GT` (lands on `feat/agent-names-seat-limits`, PR into `main`) | **Date**: 2026-12-27 | **Spec**: [spec.md](spec.md)
**Input**: `kitty-specs/agent-names-seat-limits-01MAV0GT/spec.md`. Design and rationale: [research.md](research.md); entities: [data-model.md](data-model.md); contracts: [contracts/contract-changes.md](contracts/contract-changes.md).

## Summary

A join from a session (the D134 form or `enroll advance` by command) now creates an attended **join seat** in the same transaction that mints the session.
- The seat id is the agent's name, `<machine>-<project>-<role>-<N>`. It is reported as `session.seat` in the HTTP join and acknowledgement replies, the roster and session status. The CLI `enroll advance` result and the `join_acknowledge` tool result gain an optional `seat` member, filled from the saved bearer entry for that conversation and session, which holds the seat from the acknowledgement reply, and printed as `Agent name: <seat>` (review r1 #2, corrected r2 #3).
- N comes from a new stored counter per (project, role). It is allocated inside that transaction, skips any id that already exists, and only ever rises, so a number is never reused.
- The name stays with its conversation. Coming back from away in place, a continuity rejoin, or a rule-retired session inside its resume window all rebind the same seat. A fresh conversation is a new agent and gets N+1. There is no resume or takeover choice (Kent, 2026-12-27).
- When the session leaves or is removed, its join seat is retired in the same transaction. While the session is gone or retired by rule, the seat waits vacant for the conversation to come back.

An admin sets `projects.<P>.seat_maximum` (1 to 64; unset means no limit) in the admin settings.
- It is checked inside `roleOccupancy`, which already counts holders plus live reservations, so every admission site role limits use also enforces the project total.
- A full project gets the reason `project_full`, which wins over a full role. The server menu and `joinRoleOpen` move to the same count, so the form and admission cannot disagree.
- A name that would exceed the 48-character seat-id limit is refused `seat_name_too_long` by command (in `newJoin` for a join with no launch on an open pair, and again at mint). The form lists the pair as not accepting (`name_too_long`, `join.choices` only). The server menu lists pairs by occupancy alone, so an explicit or default `enroll advance` reaches the refusal (review r2 #4). The code is added to the shared envelope enum, its MCP copy and the CLI response-code list (review r1 #8).

An operator-only read, `project.limits` (`GET /v1/project/limits`, `agent-bus project limits`), returns each project's maximum and role limits with their source. It is a pure read and has no write surface.

The store moves to format 9: two new additive families, `membership/seat_numbers` and `membership/join_seats`, with their key layouts, seeded by an offline migration step (review r1 #9).

## Technical Context

**Language/Version**: Go 1.27.4 (repo toolchain `go1.27.4`), standard library only
**Primary Dependencies**: none new
**Storage**: the bus store (`internal/storage`), moving from format 8 to 9. It gains the new Record family `membership/seat_numbers`, keyed (project, role), and the Index family `membership/join_seats`, keyed by seat id. The seat record schema is unchanged. The admin settings file gains `projects.<P>.seat_maximum`.
**Testing**: `go test` unit tests (membership, adminsettings, governance, storage/migrate, wake, cli, install); a 20-way concurrent-join race test (NFR-002); a migration fixture test (lossless, idempotent); contract vectors (new `names.json` and `project-limits.json`, plus the scripted `"seat": null` amendment); and real-binary vectorgate runs G1 and G2 during the mission. The final gates are CI-faithful (`~/agent-bus-go/ci-faithful`), with the slice-1 vectorgate in 8 network-namespace shards.
**Target Platform**: Linux, macOS and Windows, matching current builds. Windows and macOS are verified in CI.
**Project Type**: single Go module (`cmd/agent-bus`, `internal/...`)
**Performance Goals**: a join stays one transaction. The menu and `join.choices` compute occupancy once per read, not once per role (research 4.3).
**Constraints**: C-001..C-006. Directive 6: codes and next steps, and the model only relays. Seat ids stay slugs of at most 48 characters. Size caps move by measured deltas.
**Scale/Scope**: about 25 production files; 1 new operation; 1 new catalogue code; 2 new store families; 1 new admin setting; 1 new freeze row (D135) amending D107, D110, D112 and D134.

## Charter Check

| Principle | How the plan meets it |
| --- | --- |
| P1 Deterministic core | Every name, number, refusal and reason is computed by the server. The model only relays results. Step table below. |
| P2 Contracts first | WP01 lands every schema, catalogue, freeze-row and vector change, including the scripted vector amendment, before the product WPs. |
| P3 One writer | Membership alone writes `seat_numbers`, `join_seats` and join seats. Governance alone serves the limits read. |
| P4 Explicit state machines | Join seats use the existing seat states only. Their transitions are in data-model.md E1 and research 1.2. |
| P5 Idempotent | The allocation is inside the mint transaction, and a replayed acknowledgement returns the saved result. The migration reruns as `unchanged`. |
| P6 Honest results | `project_full` and `seat_name_too_long` carry `limit`, `occupancy` and `source`, or the length, with a next step. |
| P7 Nothing hidden | The limits are readable through `project.limits` and `controller settings check`. Names are visible in the roster, session status and seat list. |
| P8 Small surfaces | One read operation, no write surface, no new seat member, no seat.configure request change. |
| P11 Least privilege | `project.limits` takes operator bearers only and is a `PureRead` (security review: WP03). |
| P18 Admin settings off agent surfaces | The form says "project full", and the menu text names the admin setting the same way role limits do today (D112 precedent). No agent surface can change it. |

No violations. The accepted limit, that the form prevents accidents but is not a security boundary, is stated in the docs (C-006, FR-013).

## Agent-facing steps (Directive 6)

| # | Step | Surface | Classification | Est. tokens |
| --- | --- | --- | --- | --- |
| 1 | Open the join form | `join_form` | mechanical | ~80 in, 300-600 out |
| 2 | Pick project and role | operator in the form | judgment (operator) | 0 |
| 3 | Acknowledge the presented instructions | `join_acknowledge {digest}` | mechanical | ~60 in, ~400 out (the name is `session.seat`) |
| 4 | Join by command | `enroll advance ... --project P --role R`, then `--digest D` | mechanical | 300-800 |
| 5 | The same conversation comes back | attach in place, or `session join --conversation C` | mechanical | 0-300 |
| 6 | Relay `join_not_accepting` (pairs with reasons, including project full and name too long) | form result | mechanical | 150 + 25 per pair |
| 7 | Relay `seat_name_too_long` / `project_full` refusals | command result | mechanical | 120-500 |
| 8 | Read the limits (operator only) | `agent-bus project limits` | mechanical | 150 + 30 per role |

No step asks the model to choose, name or number anything.

## Design decisions

Each item is detailed, with code citations, in research.md.

- **D-1 Seat at mint** (research 1.1). An unlaunched mint calls `nameSeat`:
  - It reads the agent's machine and provider and allocates N. The conversation rule stays `conversationFree` (per agent, D109), which the mint already applies. In addition, `operatorSeatOwns` refuses a conversation that an **operator** seat records or that a reservation holds. It is `conversationUnowned`'s scan with join seats skipped, so different agents with one conversation reference, and a fresh enrolment after the resume window, are admitted (review r2 #1; vectors `join-conversation-per-agent`, `join-resume-retired-past-window`).
  - It saves an attended seat, `ready`, bound to the new session, with a null workspace and no reservation, and puts `join_seats[name]`.
  - It does not use `bindSeat`, which dereferences the reservation.
  - `acknowledgementWarnings` keys `wake_not_observed` on `intent.launch_id == null`, instead of `session.seat == null`.
- **D-2 Join-seat index** (research 1.6). A vacant join seat cannot be told safely from an operator attended seat by its id or its shape, and normal operation would reach that case. So an index family marks join seats. The pinned seat schema is unchanged.
- **D-3 Counter and format 9** (research 3.1-3.3). `seat_numbers(P,R).highest` is allocated by a loop that skips existing ids and refuses a name over 48 characters with nothing counted.
  - Format 9 seeds each known pair by matching seat-id **suffixes**. It never parses machine names, so hyphens are safe, and over-seeding only skips numbers.
  - `seat.configure` raises the counter when it creates an id that fits its own pair.
- **D-4 Seat follows its session** (research 1.2, 1.3, 3a).
  - A gone session's seat goes to `vacant`. A departed session's seat (left, retired deliberately, removed) goes to `retired`. Away changes nothing.
  - This is done in `seatSessionEnded`'s new branch for seats with no reservation.
  - The continuity rejoin (join.go:589-602) rebinds a join seat that records the same conversation, instead of dropping it (FR-003).
  - Known limit (rare): a seat whose resume window has closed stays vacant until the operator retires it.
  - A join seat ends through one helper, `endJoinSeat` in names.go. It acts only on a seat in `join_seats` that records the session's conversation and is bound to the session or to nothing. `seatSessionEnded` (gone → vacant; left or retired → retired) and `supersedeRule` (removing a rule-retired session → retired) both call it, so `session remove` of a gone or rule-retired session retires its seat (review r1 #6).
  - A rebind uses `applyHold()`, so a paused join seat stays paused.
- **D-5 Project maximum in `roleOccupancy`** (research 4.1-4.3).
  - The setting is read through an optional `ProjectLimits` interface on `Policies`, so the presented policy and its digest are untouched.
  - `project_full` wins over a full role.
  - The menu and `joinRoleOpen` use the same occupancy predicate (amending D107's holders-only menu). The menu does not filter by name length (review r2 #4).
  - Only `seat_join.go:264` needs a one-line edit to keep its reason.
- **D-6 Codes and reasons** (research 4.4).
  - New catalogue code `seat_name_too_long`.
  - New `refusal_data.reason` value `project_full`.
  - New `join.choices` reasons `project_full` and `name_too_long`, with form words "project full" and "name too long".
- **D-7 `project.limits`** (research 5). Owned by governance, with `Bearers: op.Operator` and `PureRead: true`. Any other bearer is refused `forbidden {capability: operator}` by the pipeline, as for `signal.status`. The CLI result schema spells the maximum as `oneOf` null or integer, because the CLI loader does not take an integer type array (cli/shapes.go:209-227). Its code enum is signal.status's operator list plus the CLI-local codes. WP06 registers the command and its result shape (review r2 #5).
- **D-8 `install seat add` numbering** (research 3.4, option c, ruled P2). The client computes N from `seat list --all` by suffix, and the server bump keeps the counter honest. A same-machine race is refused `state_conflict`, and a rerun takes the next number (known limit). A rerun first resumes an unfinished local `provision.json` with the same recipe, so an interrupted add never moves to a new number (review r1 #11).
- **D-9 Unlaunched bound seats** (research 1.5). `wakeSeat.Reservation` becomes a pointer, and a bound seat without a reservation is read as unlaunched. Attach sets the launch and drops the enrolment nonce only when there is a reservation. On the server, `ReadinessAllowed` applies the unseated rule to a session whose seat is bound to it with no reservation, so a named worker becomes wake-ready (review r1 #3).
- **D-10 Codex** (research 1.7). Mint writes codex join seats directly, so seat.configure stays closed to attended codex seats. A `remove` that repeats the seat's own recorded provider skips the provider check, so an operator can retire a vacant codex join seat.
- **D-11 Scripted vector amendment** (lead ruling L1; classes from review r1 #12).
  - WP01 commits a script that rewrites frozen vectors by class:
    - session views in replies, in status lists and in fixtures: `"seat": null` → the seat variable, bound on first sight (keyed by the view's session-id variable) and compared with `vars` after that;
    - away alerts: `away.seat` → the variable, and the body text `seat none` → `seat {var}` by a `templates` rule;
    - roster `eligible[].seat`: null → `{"id": var, "state": "ready"}`;
    - stored session records: null → the variable;
    - wait `declared_by` of a session declarer: add `seat` (class H, 158);
    - wait `end.by` role strings → the seat variable (class I, 45);
    - the `role_owner_ambiguous` command in `commitments.json` → its `--owner-seat` template (class J, 1);
    - `jc-choices-read`'s reviewer pair → `accepting: false, reason: name_too_long` (class L, 1);
    - controller.status `families`: two new rows, and record counts where joins happened (class M, 30 arrays in 7 files).
  - Seat menus are not a class (D-12). The length preflight covers candidate joins on open pairs and every `join.choices` read. An outcome change, such as a wait authority change, is not a class: G2 or G3 shows it, and it goes to the lead (review r2 #6).
  - Sessions minted by the pinned format-4 binary keep null.
  - The script fails if any candidate join on an open pair would make a name over 48 characters.
  - Companion changes (lead ruling Q2, m-07odwffex2yemu3ovec1wuusia: approved (a) to (d), recorded in D135 as part of L1; the script states a count per class and fails on anything outside the classes; the WP01 reviewer checks each class; the notMinted exemption is limited to seat variables): the `notMinted` rule for seat variables, the shorter reviewer machine in the `project` and `lease-expiry-project` fixtures (51 → 45 characters), and per-vector machine changes for the joins the script lists.
  - The WP01 review checks the diff against these rules, and that the script reproduces it exactly from the base. D135 records the classes, the companion changes and the script path.

- **D-12 Join seats and other seat readers** (review r2 #6, #7). The default seat menu (`seat.status?menu=true` without `all`) leaves out seats listed in `join_seats`, because a join seat cannot be started (D121). `seat list --all` shows them, and `install seat add` numbering reads that list. The hosted-disable check accepts `attended` as a known backend (lead ruling m-xd936c1b06omojocyku5tb7ydq).

### What a gone agent's seat does to the project maximum (lead's question)

A vacant seat never counts. Occupancy is sessions that have not departed (away and gone included) plus live, unbound seat reservations, and a join seat has no reservation.
- **Gone agent:** a crashed agent's session counts as a holder until it is retired. That is after the 72 h away hold plus `retirement_seconds` (default 7 days, configurable; Kent 2026-12-27), so up to about 10 days.
- **Not new:** this is D109's existing role-limit behaviour, and the maximum only makes it visible.
- **Remedy:** the operator runs `agent-bus session remove`, which also retires the join seat (D-4). The admin docs say so (WP08).

### Known limits (post-plan review r1, accepted under the review bar)

- A rule-retired session that comes back to a full role or project gets `session_retired` (D112's exception, unchanged). The CLI drops its session bearer, and the conversation re-enrols under the next number (lead ruling Q1, m-07odwffex2yemu3ovec1wuusia: known limit, no D112 amendment; named in the admin docs beside the gone-seat note; follow-up agent-bus#438).
- A reconnect of a named session (lead ruling Q3: known limit) does not send `workspace_ref` (D67), so a conversation that comes back from another clone keeps its old workspace mapping.
- ~~An operator `seat configure` on a vacant join seat can change its pair or conversation. The returning conversation then goes on unnamed.~~ No longer holds (2026-12-27, WP05 review round 2, lead m-wrfsfkees8m45tfn6i4u5qhjh5): every `seat.configure` of a join seat except its remove is refused, and so is a `seat.start` that would reserve a launch on a vacant one (D135).
- After `controller restore`, numbers given after the snapshot can be given again.
- Two machines adding a seat for one pair at the same moment can both take the same N, with different machine prefixes.

## Restart and upgrade: what takes effect when

| Change | Takes effect after |
| --- | --- |
| Client side: attach accepting an unlaunched seat; `join.choices` and form reasons; `agent-bus project limits` | **First:** reinstall the client on every machine and restart every `agent-bus attach`. An old attach against the new controller ends a new join's binding with `state_conflict`, and an old form shows an empty reason label for `project_full` and `name_too_long`. The old CLI accepts them as strings (review r2 #8). A new client against the old controller is fine. |
| Store format 9 | **Second:** stop the controller, install the new binary, then run the offline `agent-bus controller migrate --root <root>`. It takes a snapshot, reruns as `unchanged`, and is refused while the server runs. The new binary refuses a format-8 store with `migration_required`. |
| Names, counter, seat lifecycle, project maximum enforcement, `project.limits` | **Third:** start the controller on format 9. |
| A `seat_maximum` edit | A settings edit, `controller settings check`, then `agent-bus controller start --restart`. There is no live reload, as for every admin setting. |

The upgrade order (all clients and attaches, then the controller) goes in the admin docs (WP08) and the PR body (lead ruling 2026-12-27). Nothing in this mission touches the live bus. Its rollout is Kent's decision (C-004).

## Project Structure

### Documentation (this mission)

```
kitty-specs/agent-names-seat-limits-01MAV0GT/
├── spec.md
├── plan.md                         # this file
├── research.md                     # technical design and rationale
├── data-model.md                   # entities E1-E6
├── contracts/contract-changes.md   # C1-C10: schemas, catalogue, vectors, D135 outline
├── quickstart.md                   # scratch-bus walkthrough
└── tasks.md                        # /spec-kitty.tasks output
```

### Source Code (repository root)

```
internal/membership/   names.go (new), acknowledge.go, join.go, joinchoices.go, choices.go,
                       occupancy.go, seats.go, seat_join.go, seat_evidence.go, shapes.go, api.go
internal/storage/      format.go; migrate/step9.go (new), migrate/frozen.go
internal/adminsettings/settings.go, validate.go, file.go, findings.go
internal/governance/   settings.go, limits.go (new), publish.go (ops line)
internal/wake/         poller.go, supervisor.go, joinform.go, tools.go
internal/cli/          commands.go, joinchoices.go
internal/install/      seatadd.go
internal/contract/     codes.go
docs/design/           slice-1-contracts (catalogue, common.schema, session.join, join.choices,
                       project.limits schemas, coverage-delegation, freeze.md D135, surfaces.md,
                       vectors), slice-4a-contracts (mcp-tools.schema.json join_pair, surfaces),
                       slice-5-contracts (controller.settings.check response), admin-settings.md
```

## Size caps (estimates, non-test `.go` lines; every touched component is at its cap today)

| Component | Cap | Est. delta | WP |
| --- | --- | --- | --- |
| contract (exact) | 1766 | +2 | WP01 |
| storage | 4985 | +65 | WP02 |
| adminsettings | 1201 | +30 | WP03 |
| governance | 1809 | +55 | WP03 |
| membership | 7313 | +200 | WP04 (~45), WP05 (~155) |
| wake | 4080 | +25 | WP06 |
| cli | 12771 | +15 | WP06 |
| install | 11521 | +25 | WP07 |

Each WP raises its cap row by the measured delta in its own commit, with a comment.

## Test budget

There is one owning test per behaviour (lean posture). The must-cover security and state cases are:
- `project.limits` refuses every non-operator bearer kind (base, session, registration, producer) and makes no domain write. Its handler runs in a `PureRead` transaction; the pipeline's lockout bookkeeping is expected.
- A named worker's ordinary readiness report is applied, and it appears in the default roster (r1 #3).
- `session remove` of a gone session and of a rule-retired session retires its join seat (r1 #6).
- The 20-way race test runs with the worker limit at least 20.
- `join-conversation-per-agent` and `join-resume-retired-past-window` pass unchanged (r2 #1).
- controller.status on a format-9 store, and the migrate family matrix at 8 and 9 (r2 #2).
- The hosted disable is not blocked by an attended seat (r2 #7).
- The format-9 migration is lossless and byte-identical for existing families, seeds by suffix (hyphen cases included), and reruns as `unchanged`.
- A continuity rejoin rebinds only a join seat that records **its own** conversation. An operator seat is never bound without a launch.
- A 20-way concurrent join gives distinct, increasing numbers.
- Retiring a session or seat never frees its number.
- The form and admission agree in every tested state (NFR-004 table test).

## Implementation Concern Map

### IC-01 — Contracts, freeze and the vector amendment
Catalogue, common schema, session.join, join.choices, the project.limits schemas, the controller.settings.check enum, the mcp-tools `join_pair` enum, coverage delegation, the store-family schemas, freeze row D135, surfaces text, the new vectors, and the scripted `"seat": null` amendment with its script. Covers FR-007 (contract), FR-008 (code), FR-009 (schema), C-005 and SC-005.

### IC-02 — Store format 9
The two families, the step, frozen.go and CurrentFormat. Covers FR-002 (storage), FR-010, NFR-003.

### IC-03 — Admin seat maximum and the limits read
adminsettings and governance. Covers FR-005, FR-009, NFR-005.

### IC-04 — Admission count and the project maximum
occupancy, the menu, `joinRoleOpen`, the seat_join reason. Covers FR-006, FR-007 (server menu), NFR-004.

### IC-05 — Names and the join-seat lifecycle
names.go, mint, continuity, `seatSessionEnded`, the configure bump, the codex remove, `join.choices` reasons, the warning key. Covers FR-001, FR-002, FR-003, FR-008, FR-012, NFR-001, NFR-002.

### IC-06 — Client surfaces
Attach with an unlaunched seat, the form words, the `project limits` command, the Go copy of `join_pair`. Covers FR-007 (form), FR-009 (CLI).

### IC-07 — `install seat add` numbered default
Covers FR-011.

### IC-08 — Docs and lean audit
admin-settings.md and the operator docs: the restart and upgrade order, the name rules and the 48-character limit, the `session remove` remedy, and the not-a-security-boundary note. Covers FR-013, C-006.

### Decomposition sketch
- WP01 (IC-01).
- Then WP02 (IC-02), WP03 (IC-03) and WP04 (IC-04) in parallel.
- **G1:** a real-binary vectorgate run after WP01 and WP02, scoped to the format-9 vectors (`store-migrate.json`, `store-reopen.json`, slice-5 `migrate-report.json`) and the schema and pin gates. Named-join vectors are expected red until WP05.
- Then WP05 (IC-05; needs WP02 and WP04).
- **G2:** a vectorgate run after WP03 to WP05, scoped to the HTTP vectors. CLI, attach and slice-4a wake vectors are expected red until WP06.
- Then WP06 (IC-06) and WP07 (IC-07).
- **G3:** the full CI-faithful vectorgate (8 shards) after WP06 and WP07, before WP08. Zero product failures.
- Then WP08 (IC-08).

Codex reviews: WP03 (operator authentication) and WP05 (seat binding and state release), at medium effort. The other WPs, WP02 included, get Opus per-WP reviews (lead routing, m-xd936c1b06omojocyku5tb7ydq, under the 12-23 Codex budget ruling).

Plan approved by the lead after the post-plan cap, with no third round (m-xd936c1b06omojocyku5tb7ydq, 2026-12-27).

## Complexity Tracking

| Item | Why needed | Simpler alternative rejected because |
| --- | --- | --- |
| A stored counter family (format 9) | "Never reused" across retire and reconfigure (ruling E). | Deriving N from seat ids breaks on reconfiguration, operator ids and hyphenated names (research 3). |
| The `join_seats` index | Telling a vacant join seat from an operator attended seat, so a rejoin never binds an operator seat without a launch. | A new seat member changes the pinned seat schema and every seat vector. Shape or id derivation is unsafe (research 1.6). |
| The scripted vector amendment | Every ordinary join now carries a seat id (FR-001). | An `agent_names` setting would exist only to keep fixtures unchanged (lead ruling L1). |
| Attach change for an unlaunched seat | A bound seat without a reservation exists only after S3. | Giving join seats a fake reservation would make them count toward occupancy and need launch evidence. |

## In-mission rulings during implementation (added 2026-12-27)

Each entry cites the ruling and adds to the plan above without rewriting it.

- **A name adds no authority** (lead m-deml3vbtncz9stoog2ynvkwklc, restated in m-ts2360m6fgdossejs6pf8ejphl). A name must not add authority that protects someone else's records or outlives a safety check.
  - Waits: a join seat gets no declarer authority at `internal/manager/waits.go:580`, so a named declarer that has lost its lease is refused. The frozen wait-end step 113 stays as it is, and `TestJoinSeatAddsNoWaitAuthority` owns the rule.
  - Seat-owned commitments are a deliberate grant: a named worker may create and operate a commitment whose `owner_seat` is its own name (`internal/manager/commitments.go:251`). It reaches nobody else's records. `TestSeatOwnedCommitmentIsItsOwnersOnly` shows a non-lead session cannot create, keep, withdraw or wait on a commitment owned by another seat. Both rulings are recorded in D135.
- **A commitment owned by a join seat whose session ends** (the lead's condition in m-ts2360m6fgdossejs6pf8ejphl; traced in code by the WP05 implementer):
  - It stays active and does not vanish. Its owner is not live (`internal/membership/owner.go:24`).
  - It is not silent. The commitment ladder still moves through quiet, unresponsive and abandoned, and notifies the lead at each step with `owner_unreachable` set (`internal/manager/ladder.go:244-268`). The first notice comes one quiet window after the clock starts, not when the session ends.
  - The lead or an operator can withdraw it (`internal/manager/lifecycle.go:147-166`). No operation changes a commitment's owner, for any kind of owner.
  - When the session is gone, the seat is vacant, and the same conversation gets it back on a rejoin or resume. When the session left, was retired, was removed or was superseded, the seat is retired for good and the name is never reused, so the commitment can only be withdrawn.
  - This is the behaviour a commitment owned by an unbound operator seat already had. S3 makes it reachable for every joined session.
  - Known limits, with no change: a departed member's commitment can only be withdrawn; `commitment.create` accepts an `owner_seat` naming a join seat that is already vacant or retired; the roster doesn't list a retired owner, so its commitment shows under nobody.
- **Class N covers slices 1, 5 and 6** (lead m-cjz7xtvu4aelukce9sq40l5wd6 and m-jqut8ruh225t5g90cq47mgg2nd). The slice-6 gate is CI-only on this host and was proven on draft PR agent-bus#440: passed 80/79/80, with 0 product failures. **Class O** is the reserved-slot prose (m-9wth4jttwilfjs2x0emo2fsbud). The **class H extension** covers the waits step 72 seed and wait-end steps 106, 107 and 144 (m-deml3vbtncz9stoog2ynvkwklc).

### Known limits found during implementation (added 2026-12-27, accepted under the review bar)

- Counter exhaustion: an operator seat whose suffix is 2^53-1 makes `join.choices` offer a name that no mint can persist (WP05 Codex review, round 1).
- The rebind of a join seat does not compare the seat's project and role. It is unreachable now that a join seat cannot be reconfigured (WP05 Opus review, round 1).
- `internal/manager/waits.go:525`: once the lease has moved to another session of the role, ending the old wait no longer resumes or raises the delivery. Join seats narrow this; they grant nothing (WP05 Opus review, round 1; noted to the lead).
- `seat add`: a choice command in the two-checkpoint refusal could exceed maxLength 400 with a long workspace path. `choice_required` would word that refusal better than `state_conflict`. Two concurrent no-seat adds with the same recipe end up as one seat, with no data lost (WP07 review).
- WP04: no Go test covers a mint refusing a reservation made between join and acknowledge, because reserved-slot now refuses at the join.

### Size-cap overruns, for the WP08 lean audit

- membership, WP05: +254 against an estimate of +155. The plan's review fixes added helpers (ownJoinSeat, nameRefused, nextAgentName, operatorSeatOwns), plus the seatMenu filter, JoinSeat, the takeover guards and comments.
- storage, WP02: +109 against +65. Step 9, plus step 8 validating its own target.
- install, WP07: +55 against +25. The checkpoint-resume scan and its two refusals.
- governance, WP03: +71 against +55. Three typed response structs.

### Attended adoption after S3 (added 2026-12-27, G3 regression; lead rulings m-3ypuseukfz2y2x9dgvt562zvg8, m-fcohrgy5gthzygx8uysv6rtemv, m-4ut3fxwxycg5s3kx2kxblitu08)

- G3 on CI found that S3's join seats refused Mission C's attended adoption (slice-4 vector `entry-live-new`). WP05 was reopened to fix it (fe217ab6, 069b479f).
- In the attended-adoption configure path only, the conversation's own join seat is not an owner, and a session seated on it counts as eligible. Another conversation's join seat still refuses. Only a seat that is not itself a join seat admits a session from another seat in its view.
- Adoption only records the conversation on the attended seat. The agent keeps its join name, and roster and session status show the join name. As before S3, the adopted seat cannot be started while the conversation is live (`session_live`) or after it ends (`state_conflict`). Finishing adoption is agent-bus#442.
- Commitments owned by the join seat still alert the lead (`owner_unreachable`) and stay withdrawable.
- A conversation that an operator seat only records (no outstanding reservation) joins unnamed, as before S3: no join seat and no number. It still counts toward the role limit and the project maximum. A reservation still refuses at the mint.
- Known limits (review bar): no test covers a newer session seated on a second join seat (the code is right; the round cap was reached). A too-long name on a reserved conversation is refused as `seat_name_too_long` rather than `state_conflict`; both refuse.
- Size cap: membership +32 more (7645 -> 7677) for the fix.
- Gate gap: G1 to G3 ran slices 1 and 5 locally, and slice 4 only on CI. From now on, slice 4 runs in the local gates.

### Landing route (added 2026-12-27)

- `spec-kitty consolidate` refused lane-c as stale against lane-b, over the cap table and the slice-4b pins, and rolled back cleanly. This is open-kitty/spec-kitty#8480; a read-only merge-tree replay showed that every later lane would refuse the same way.
- Kent approved landing through a PR instead on 2026-12-27, relayed by the lead (m-wij9ushx6xqnexmk4459w0zl35, with the correction in m-aij8oi2rohu7wwi5kpe5n6s660).
  - The landing branch merged lane-h, which holds every approved lane, with the mission branch (70b50cde).
  - It was merged into the target `feat/agent-names-seat-limits` by agent-bus#445, as merge commit 81c625fd with first parent f187d543.
  - The merge was recorded with `migrate backfill-merge-commit --attest-first-landing-commit`, with evidence `merge-commit-parent-attested`. Its uncommitted record was committed with plain git (open-kitty/spec-kitty#8395).
- Post-merge review, Codex gpt-6.2-astra at high effort, two rounds:
  - Fixes 32155ff0 and 655e9488: join-seat reach is null, the counter rises on reconfigure, and the docs, vectors and schema were corrected. The Opus 5.5 re-review approved.
  - The rest is recorded as known limits in the PR, with follow-up agent-bus#444 for the same-machine seat-add race.
