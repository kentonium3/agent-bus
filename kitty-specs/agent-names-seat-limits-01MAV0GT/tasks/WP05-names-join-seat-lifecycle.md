---
work_package_id: WP05
title: Names, the join-seat lifecycle and readiness (IC-05)
dependencies:
- WP02
- WP04
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-008
- FR-011
- FR-012
- NFR-001
- NFR-002
- NFR-004
- SC-001
- SC-002
- SC-003
planning_base_branch: feat/agent-names-seat-limits
merge_target_branch: feat/agent-names-seat-limits
branch_strategy: Planning artifacts for this mission were generated on feat/agent-names-seat-limits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/agent-names-seat-limits unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-agent-names-seat-limits-01MAV0GT
base_commit: 82d5d29e00408310e5c3fe6b94de356b6f39f205
created_at: '2026-12-27T10:12:50.274657+00:00'
subtasks:
- T029
- T030
- T031
- T032
- T033
- T034
- T035
- T036
- T037
- T038
phase: Phase 3 - Names
agent: claude
history:
- at: '2026-12-27T07:00:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/membership/names.go
- internal/membership/names_test.go
- internal/api/names_race_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/membership/names.go
- internal/membership/names_test.go
- internal/membership/acknowledge.go
- internal/membership/acknowledge_test.go
- internal/membership/join.go
- internal/membership/join_test.go
- internal/membership/joinchoices.go
- internal/membership/joinchoices_test.go
- internal/membership/seats.go
- internal/membership/seats_test.go
- internal/membership/seat_evidence.go
- internal/membership/remove.go
- internal/membership/api.go
- internal/membership/restart_release_test.go
- internal/api/names_race_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP05 - Names, the join-seat lifecycle and readiness (IC-05)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

> The "Post-plan review round 1 folds" and "round 2 folds" at the end of `research.md` govern this prompt where they differ from sections 1 to 4. In particular: the mint checks `operatorSeatOwns`, never `conversationUnowned` (r2 finding 1); a join seat ends through `endJoinSeat` (r1 finding 6); a rebind uses `applyHold()` (r1 finding 6); the length check in `newJoin` runs only without a launch and on an open pair (r1 finding 8); the server menu does not filter by length (r2 finding 4).

## Objective

A join from a session that commits without a launch creates an attended **join seat** in the mint's transaction. Its id is the agent's name, `<machine>-<project>-<role>-<N>`, where N comes from the `seat_numbers` counter (WP02), skips any existing id, and only ever rises. The seat follows its session: still bound while away, `vacant` when gone or rule-retired (the conversation may come back), `retired` when the session leaves, is retired deliberately or is removed. The same conversation's continuity rejoin rebinds it. A named worker becomes wake-ready. A name over 48 characters is refused `seat_name_too_long` by command. `join.choices` gains `project_full` and `name_too_long`. `seat.configure` raises the counter, can remove a vacant codex join seat, and the default seat menu leaves join seats out.

Read first: `plan.md` D-1, D-2, D-3 (allocation), D-4, D-6, D-9 (server half), D-10, D-12, "Known limits"; `research.md` 1.1-1.7, 3.2, 3a, 4.4 and both fold sections; `data-model.md` E1, E2, E3, E5; `research-postplan-r1.md` findings 3, 6 and 8; `research-postplan-r2.md` findings 1, 4 and 6.

Requirements: FR-001, FR-002, FR-003, FR-008, FR-011 (the server bump), FR-012, NFR-001, NFR-002, NFR-004 (reasons), SC-001, SC-002, SC-003.

## Context (anchors verified 2026-12-27; drift noted)

- Mint: `acknowledge.go:207-252`; the unseated path reaches it from `acknowledge.go:150-168` (`conversationFree` at 150, `roleOccupancy` at 158, `returnToMenu` at 166); `resetToMenu` 183-194; `conversationFree` 199-205.
- `acknowledgementWarnings` at `acknowledge.go:281-296` keys `wake_not_observed` on `session.Seat == nil`.
- `bindSeat` `seat_join.go:352-356` calls `rotateSeatReadiness` (358-368), which dereferences `r.Reservation` (line 366): never use it for a join seat.
- `conversationUnowned` `seats.go:215-223` (r2 cites 213-223); `saveSeat` 241-243; `scanSeats` 245; `configureSeat` 268-373 (provider check at 294, new-seat case at 305, remove at 339-343, adoption `conversationUnowned` at 350); `applyHold` 443-448; `seatMenu` 513-548; `menuSeats` 551-563; `HostedSeatSnapshot` 565-589 calls `menuSeats(tx, false)` directly.
- `seatSessionEnded` `seat_evidence.go:212-222`; called from `gone` (`expiry.go:240`) and `depart` (`remove.go:168`).
- `ReadinessAllowed` `seat_evidence.go:263-288` (r1 cites 261-271); `boundLaunch` 290-296.
- `supersedeRule` `remove.go:137-140` (r1 cites 136-139). **Drift:** it has a second caller, `RetireAgentSessions` at `presence.go:197` (base revocation). Calling `endJoinSeat` inside `supersedeRule` covers both callers.
- `newJoin` `join.go:312-368`; `joinRoleOpen` 372-382 (WP04 changed its body); the continuity branch at `join.go:589-602` drops `session.Seat` when there is no launch seat.
- `joinChoices` `joinchoices.go:38-73`: `roleOccupancy` per role at line 55, the reason switch at 59-66 (r2 cites 58 and 62-69).
- Agent record (`machine`, `provider`) and seat record: `api.go:157-164`, `225-238`; `loadMembershipRecord` `sessions.go:38`.

## Branch Strategy

- Planning/base branch: `feat/agent-names-seat-limits`. Final merge target: `feat/agent-names-seat-limits`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP05 --agent <name> --mission agent-names-seat-limits-01MAV0GT`

## Subtask T029 - Owning tests, written first

**Steps**: in a new `internal/membership/names_test.go` (reuse `helpers_test.go` and the patterns of `join_test.go`, `remove_test.go`, `expiry_test.go`), each test with a `// Risk:` comment:
1. `TestNames`: two fresh conversations on machine `example-m` join `example-proj`/`worker` (worker limit at least 2 in the fake settings) and get `example-m-example-proj-worker-1` then `-2` in `session.seat`; the seat is `attended`, `ready`, bound, no reservation, workspace null, provider from the agent record; `join_seats` has both ids; the mint reply keeps `wake_not_observed`. Risk: FR-001, SC-001.
2. `TestNamesNeverReused`: leave `-2`, retire `-1`'s seat by `seat.configure --remove`, reconfigure an operator seat to another pair, refuse a join after N was read; the next join gets a higher number every time. An operator seat already named `example-m-example-proj-worker-3` is skipped. Risk: FR-002, SC-003.
3. `TestContinuityRebindsOwnJoinSeat`: a gone session's continuity `session.join` rebinds its seat (`ready`, or `paused` when held); a rule-retired session inside its window does too; a session whose `session.Seat` names an **operator** attended seat (not in `join_seats`) is never bound without a launch; a join seat that records another conversation is not taken. Risk: FR-003, SC-002, binding an operator seat without a launch.
4. `TestEndJoinSeat`: gone -> `vacant` (conversation kept); left -> `retired`; `session remove` of a live, a gone and a rule-retired session -> `retired`; base revocation (`RetireAgentSessions`) of a rule-retired session -> `retired`. Risk: r1 finding 6, a vacant join seat never released.
5. `TestJoinSeatReadiness`: a named worker's ordinary readiness (no launch id, confirmation or nonce) is allowed by `ReadinessAllowed`; a launched seat still needs its launch proof. Risk: r1 finding 3.
6. `TestSeatNameTooLong`: a machine whose name gives 49 characters on an open pair is refused `seat_name_too_long` by `newJoin` with nothing committed; a launch join is never length-checked; at mint (N gained a digit) the refusal is `Committing()` and the intent is back at the menu. Risk: FR-008, NFR-001.
7. Run them on the base and record the failures.

And `internal/api/names_race_test.go`, `TestJoinNumbersRace`: 20 goroutines join one project and role through the API harness (`helpers_test.go`; worker limit 20 in the settings), all succeed, the 20 numbers are distinct and are exactly 1 to 20. Risk: NFR-002.

## Subtask T030 - The allocator and the counter

**Steps** (research 3.2, data-model E2):
1. New `internal/membership/names.go`. Family name constants `seatNumbersFamily = "membership/seat_numbers"`, `joinSeatsFamily = "membership/join_seats"`.
2. `nextName(tx, machine, project, role) (name string, n int, err error)`: read `highest` (0 when no row); loop `n++`, `name = machine + "-" + project + "-" + role + "-" + strconv.Itoa(n)`; when `len(name) > 48` return `seat_name_too_long`; when a seat with that id exists in any state (retired included) continue. Read-only: `join.choices` and `newJoin` call it to preview.
3. `allocateName(tx, ...)`: `nextName`, then put `seat_numbers(P,R).highest = n` (record id `P + "/" + R`, the `governance/roles` precedent). Only the serialized writer runs it, so two joins never get one N.
4. `bumpCounter(tx, project, role, id string)`: when `id` ends in `-<project>-<role>-<n>` (positive, no leading zero, non-empty prefix), raise `highest` to at least `n`. Used by T037.

## Subtask T031 - The seat at mint

**Steps** (research 1.1 as folded):
1. `nameSeat(c, r *intentRecord, session *sessionRecord) error` in `names.go`:
   - load the agent record `r.Principal.Agent` (`loadMembershipRecord[agentRecord]`, as `seatPrincipal`, `seat_join.go:161-170`) for `machine` and `provider`;
   - `operatorSeatOwns(tx, r.ConversationRef)`: the `conversationUnowned` scan **skipping seats in `join_seats`**; a conversation an operator seat records, or that a reservation holds, is refused `state_conflict` with `data.seat`. Never call `conversationUnowned` here: it would break `join-conversation-per-agent` and the fresh enrolment past the window (r2 finding 1);
   - `allocateName`;
   - save the seat with `saveSeat`: the E1 fields (`attended`, the agent's provider, workspace null, `ready`, hold false, epoch 0, reservation null, `bound_session` the new id, `conversation_ref` the conversation, autostart false, approvals and profile null);
   - put `join_seats[name] = {"schema_version": 1}`;
   - `session.Seat = &name`. No readiness rotation.
2. `bindJoinSeat(seat *seatRecord, session *sessionRecord)`: sets `session.Seat`, `BoundSession`, `ConversationRef`, then `seat.applyHold()`. About six lines.
3. In `mint` (`acknowledge.go`), when `seat.ID == ""`, call `nameSeat` before `CreateSession`. A Codex agent is named the same way (D-10: the store shape allows `codex` for every backend).
4. `acknowledgementWarnings`: decide `wake_not_observed` by `intent.launch_id == null` (`data["intent"]`, `core.IntentView.LaunchID`), in both the live and the replay branch.

## Subtask T032 - `seat_name_too_long`

**Steps**:
1. In `newJoin`, after `joinRoleOpen` found the pair open and only when `r.LaunchID == nil`, preview the name with `nextName`; over 48 is refused `seat_name_too_long` and commits nothing. An unpublished or full pair goes to the menu first, as today. A launch keeps its configured seat id.
2. At mint, `allocateName` refusing (N gained a digit since the preview) returns the refusal `Committing()` after `resetToMenu`, so the intent is back at the menu.
3. The server menu (`joinMenu`) does not check length (r2 finding 4): `enroll advance` sends a scoped answer only for a pair the menu offers, so an overlength open pair must be offered for this refusal to be reached.

## Subtask T033 - `endJoinSeat`

**Steps** (r1 finding 6):
1. `endJoinSeat(tx, session sessionRecord, retire bool) error` in `names.go`: act only when `session.Seat` is in `join_seats`, the seat records `ConversationRef == session.ConversationRef`, and `BoundSession` is null or the session. Set `retired` when `retire`, otherwise `vacant`; clear `BoundSession`; keep `ConversationRef`.
2. `seatSessionEnded` (`seat_evidence.go:212`): before the `BoundSession` test, when the seat has no reservation, call `endJoinSeat` with `retire` set for `left` or `retired` and return.
3. `supersedeRule` (`remove.go:137`): call `endJoinSeat(..., true)`. This covers `session remove` of a rule-retired session and base revocation (`presence.go:197`).
4. Away changes nothing (`expiry.go` does not call `seatSessionEnded` for away).

## Subtask T034 - The continuity rejoin

**Steps** (research 1.4 as folded): in `join.go`, ahead of the `else if session.Seat != nil` branch at line 597, add: when `session.Seat` names a seat in `join_seats` that is not retired, records `ConversationRef == session.ConversationRef`, and has `BoundSession` null or the session, call `bindJoinSeat` and save it. Otherwise behave as today (drop the link; the session goes on unnamed; reached only after an operator retired or reconfigured the seat, a known limit). `acknowledgeContinuity` and its `retainedLaunchSeat` call do not change.

## Subtask T035 - Readiness for a named worker

**Steps** (r1 finding 3): in `ReadinessAllowed` (`seat_evidence.go:263`), when `session.Seat != nil` but the seat is bound to this session with no reservation (the derived test, exact for bound seats: `BoundSession == session && Reservation == nil`), apply the unseated rule (`launchID == "" && confirmation == "" && nonce == ""`). Launch-proof checks stay for seats with a reservation. The client half (attach) is WP06.

## Subtask T036 - `join.choices` reasons

**Steps**:
1. In `joinChoices`, compute `occupancies` once and use WP04's helper per pair (the r2 performance note).
2. Reasons, in precedence order: `project_full` (the project is at its maximum), then `lead_taken` or `role_full`, then `name_too_long` (the asking agent's machine with `nextName` for an otherwise accepting pair). Constants beside `reasonLeadTaken` and `reasonRoleFull`.
3. Extend `joinchoices_test.go` with rows for `project_full` (wins over a held lead) and `name_too_long`; it remains the owning test of `join.choices` (C-006 "writes nothing" still holds: `nextName` is read-only).

## Subtask T037 - `seats.go`

**Steps**:
1. **Configure bump** (D-3): in `configureSeat`, when a new seat is created (`case r.ID == ""`, line 305) and saved, call `bumpCounter(tx, body.Project, body.Role, body.Seat)`. Behaviour only; the request schema is unchanged.
2. **Codex remove** (D-10): the provider check at line 294 is skipped for `body.Remove` on an existing seat when `body.Provider == r.Provider`. `seat.configure` stays closed to creating attended codex seats.
3. **Default seat menu** (D-12): in `seatMenu`, when `c.Query["all"] != "true"`, leave out seats listed in `join_seats`. Filter in `seatMenu`, **not** in `menuSeats`: `HostedSeatSnapshot` (line 566) calls `menuSeats(tx, false)` and must keep the unfiltered list (r2 finding 7).
4. Adoption (`configureSeat` line 350) keeps `conversationUnowned` unchanged: a configure that adopts a conversation a join seat records is refused `state_conflict` with `data.seat` (D135; tell agent-bus#338 after merge, the lead's step).

## Subtask T038 - Existing tests, caps and gates

1. Existing tests that asserted `session.seat == null` or no `wake_not_observed` change for an ordinary join: amend minimally (the expected value becomes the name), never weaken an assertion, list each with its reason in the hand-off. Owned: `acknowledge_test.go`, `join_test.go`, `seats_test.go`, `restart_release_test.go`; any other file is a sanctioned out-of-map edit, recorded.
2. Raise `membership` by the measured delta (about +140 to +155), after WP02 and WP04, with the reason.

## Tests this WP owns

| Test | Risk it guards |
|---|---|
| `TestNames` | an ordinary join has no name, or the seat has the wrong shape (FR-001, SC-001) |
| `TestNamesNeverReused` | a retire, reconfigure or refused join frees a number; a used id is given (FR-002, SC-003) |
| `TestJoinNumbersRace` (api, 20 goroutines) | two joins get one number (NFR-002) |
| `TestContinuityRebindsOwnJoinSeat` | the same conversation loses its name; an operator seat is bound without a launch (FR-003, SC-002) |
| `TestEndJoinSeat` | a removed or departed session leaves its join seat vacant forever (r1 finding 6) |
| `TestJoinSeatReadiness` | a named worker never becomes wake-ready (r1 finding 3) |
| `TestSeatNameTooLong` | an overlength name is minted, or a launch is length-checked (FR-008, NFR-001) |
| `joinchoices_test.go` rows | the form shows the wrong reason (NFR-004, FR-007) |
| vectors `join-conversation-per-agent`, `join-resume-retired-past-window`, unchanged (G2) | the mint's conversation check breaks valid joins (r2 finding 1) |

## Size caps

Caps live in `internal/buildgate/gates_test.go` (owned by WP08). Edit only the `membership` row, by the measured delta, with the reason, in the same commit as the code.

## Standing rules for the implementer (every one applies)

- **gofmt before every commit**: `gofmt -l .` prints nothing.
- **Toolchain.** `<GO>` is

  ```sh
  PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go
  ```

  and every `go test` runs with `-p 16`.
- **Tests before `for_review`**: the targeted tests of what you changed, plus anything that counts it (caps, pins, frozen ids, links); the touched packages again with `-tags hostedintegration,contractclock` together (combined-tag files exist); then one untagged `<GO> test -p 16 ./...` over the module. A gate you cannot run is named with the reason, never reported as passed.
- **Test values** start with `example-`.
- **No live bus or host calls.** No live bus, controller, host, account, or real `~/.claude`, `~/.codex` or `~/.agents` file. Tests use `t.TempDir()` and `t.Setenv`. Never print the environment; never read credential, bearer or token files.
- **Freeze rows.** A WP that touches a `freeze.md` row runs `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commits the pin in the same commit. Never hand-edit a pin.
- **Issue references** are written `agent-bus#N`, never a bare number after a hash sign.
- **Workflow.** Run no Spec Kitty command beyond the WP lifecycle (claim, `mark-status`, move to `for_review`). Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command refuses or behaves unexpectedly, tell the lead the exact command and output before running even a printed remedy. Commit with a scoped `git add` of the files you changed (no `git add -A`). Never push to `main`; never `git stash`. Questions for Kent go to the lead.

## Gates before `for_review`

1. `gofmt -l .` prints nothing; `<GO> vet ./internal/membership/... ./internal/api/...` clean.
2. `<GO> test -p 16 -count=1 ./internal/membership/ ./internal/api/ ./internal/roster/ ./internal/manager/ ./internal/status/`.
3. `<GO> test -p 16 -count=1 -tags hostedintegration,contractclock ./internal/membership/ ./internal/api/`, and `-tags contractclock ./internal/api/`.
4. `<GO> test -count=1 ./internal/contracttest/gates/`; `<GO> test -count=1 -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.
5. A slice-1 HTTP vectorgate run on a `contractclock` build of your branch (flags from the slice-1 job in `.github/workflows/ci.yml`, `nice -n 19`), for `names.json`, `project-limits.json`, `join.json` (the two r2 finding 1 vectors) and `roster.json`. Report the result; the full G2 is the orchestrator's.
6. One untagged `<GO> test -p 16 ./...`, green.

Then `spec-kitty agent tasks mark-status T029 T030 T031 T032 T033 T034 T035 T036 T037 T038 --status done --mission agent-names-seat-limits-01MAV0GT` and move the WP to `for_review`.

## Definition of Done

- [ ] Every owning test above was seen failing on the base and is green, the race test with 20 joins.
- [ ] The mint creates the join seat in its own transaction, never through `bindSeat`, and checks `operatorSeatOwns` only.
- [ ] `endJoinSeat` runs from `seatSessionEnded` and `supersedeRule`; a rebind uses `applyHold()`.
- [ ] `ReadinessAllowed` admits a named worker's ordinary readiness.
- [ ] `seat_name_too_long` from `newJoin` (no launch, open pair) and at mint (committing, back to the menu).
- [ ] `join.choices` reasons in the stated precedence; one count per read.
- [ ] The configure bump, the codex remove and the `seatMenu` filter are in; `HostedSeatSnapshot` is unfiltered.
- [ ] Amended existing tests are listed with reasons; `membership` cap raised by the measured delta; untagged and tagged runs green.

## Risks

- **`conversationUnowned` at mint (likely to be tempting).** It scans every agent; use `operatorSeatOwns`.
- **Binding an operator seat without a launch (security of state).** Only `join_seats` ids are rebound.
- **Filtering `menuSeats` (plausible).** It would hide join seats from the hosted snapshot.
- **A wait authority change** (`manager/waits.go:580` admits a named declarer by seat): not a script class; if G2 shows one, it goes to the lead.
- Known limits (one line each, no defence): a join seat whose window closed stays vacant; the D121 fresh path could convert a vacant join seat; pre-S3 sessions stay unnamed.

## Reviewer guidance

- Check every path that ends a session reaches `endJoinSeat` (gone, leave, deliberate retire, remove of a live, gone or rule-retired session, base revocation).
- Check the rebind's three conditions (in `join_seats`, same conversation, unbound or self).
- Check the allocator skips existing ids in every state and writes the counter only on commit.
- Codex (medium): focus on seat binding and state release; try to bind an operator seat or another conversation's seat, and to leave a join seat bound after its session ended.

## Review routing and posture

- **Implementer**: Fable 5.2 (`claude-fable-5-2`). **Per-WP reviewer**: Claude Opus 5.5 (reviewer-renata), a same-vendor review, recorded as such in the review record. **Also a Codex review at medium effort**, because this WP carries seat binding and state release (lead routing m-xd936c1b06omojocyku5tb7ydq; one level lower than high, by the amendment below).
- Every reviewer and test-author prompt for this WP quotes the posture block below verbatim.

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

**Amendments in force:**
- Tightened: Codex reviews run one effort level lower (Kent, 2026-12-01).
- Tightened: size caps in `internal/buildgate` are soft; a cap is raised only by the measured delta, with the reason, in the same commit (Kent, 2026-12-01).
- Tightened: the design spike sizes for the thin slice and its seams; anything speculative goes in the roadmap-fit list.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

**Review bar (verbatim):** Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.
