---
work_package_id: WP02
title: 'Server: seat questions, menu, projection and the unknown-history fence'
dependencies: [WP01]
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- NFR-002
- NFR-004
- C-001
- C-005
- C-007
planning_base_branch: feat/seat-questions
merge_target_branch: feat/seat-questions
branch_strategy: Planning artifacts for this mission were generated on feat/seat-questions. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-questions unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-questions-01MAK6B2
base_commit: 5d1918a5beeb8fe0470b07367856f1d8afc5ce07
created_at: '2026-12-24T06:12:14.673743+00:00'
subtasks: [T008, T009, T010, T011, T012, T013, T014]
phase: Phase 2 - Server
agent: claude
history:
- at: '2026-12-24T05:24:59Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: [internal/membership/seat_questions.go, internal/membership/seat_questions_test.go]
execution_mode: code_change
model: fable
owned_files: [internal/membership/seat_questions.go, internal/membership/seat_questions_test.go, internal/membership/seats.go, internal/membership/seats_test.go, internal/membership/seat_restart_test.go, internal/api/seat_entry_wiring.go, internal/buildgate/gates_test.go]
role: implementer
---
# Work Package Prompt: WP02 - Server: seat questions, menu, projection and the unknown-history fence

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-questions-01MAK6B2`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP02 --note "..."`.

---

## Objective

Membership derives every seat question on read and serves `GET /v1/seat/questions`. It fills `questions` and `reach` on operator status and menu reads, using one intent index per read, and accepts `all=true` on the menu. The server half of Q5 is an exclusive, operator-only `replace_unknown_history` fence (plan AD-1 to AD-6 and AD-9; research R-1 to R-6).

Read first:
- research R-2 (conditions and `since`), R-3, R-4, R-5, R-6 (server), R-14 (F2, F3, F4, F5, F6, F10);
- data-model.md;
- `internal/membership/seats.go:16-161, 381-397, 441-537`;
- `seat_join.go:76-157`;
- `seat_evidence.go:120-222`;
- `intents.go:40-52`;
- `choices.go`;
- `expiry.go:126, 205-226, 270-285`;
- `core/operator_profile.go`.

## Security properties in this WP

- **S1**: only the operator or the bound session reads a seat's questions. A question shows only an intent the seat owns.
- **S4** (Q5 conditions 1, 2 and 4, a named property for the post-merge Codex review): the server accepts `replace_unknown_history` only from the operator principal. In the writing transaction it requires all of these:
  - the seat is vacant and not held;
  - it still records the expected conversation;
  - its own session is retired with no cause;
  - that session's base is not revoked;
  - no session holding the old conversation is live anywhere.

  It never falls through to `freshEligible`. A plain `seat.start` resume is unchanged.

## Subtasks

### T008 - Red tests first

Write `internal/membership/seat_questions_test.go` and extend `seats_test.go` and `seat_restart_test.go`. Each test names its risk. All of these must fail before T009–T013:
- **Kinds** (one subtest each):
  - an `approval` intent with a matching launch;
  - a `workspace` intent owned through `inConversation` with the agent of the seat's own session;
  - `late_launch` (deadline passed, unbound);
  - `session_lost` with the bound session gone, and again with it rule-retired: the same id and the same `since` (`lease_deadline`);
  - D126 `unknown-history`: vacant, own session retired with `Retirement == nil`, id `<seat>:<session id>`, one operator choice `agent-bus start --seat S --new`, and a prompt containing "replaced" and "not resumed".
- **Controls**:
  - a same-reference intent of a **different agent** is not returned or counted (F5);
  - an `uncertain` seat with a live bound session after an inconclusive stop yields no question (F6);
  - `uncertain` before the deadline while unbound yields no question;
  - late launch wins.
- **Stability**: two reads give the same id and `since`. A read writes no record: compare the store revision.
- **Choices**:
  - "Wait" is dropped and the source numbers are kept;
  - `agent` becomes `seat`;
  - operator commands carry the recorded prefix, while seat choices have an empty prefix;
  - restart and stop carry `--launch L --epoch E`;
  - attach is navigation, terminal seats only;
  - the shell is `powershell` only for an attended seat with a Windows workspace.
- **Access**: the operator reads any seat; the bound session reads its own; an unbound same-project worker gets `forbidden` with `capability: "session"`; `?seat=missing` gets `not_found` with null data.
- **Projection**:
  - an operator status read and a menu read carry `questions` equal to the read's length, and the menu builds the intent index once (count the scans with a test hook, or by a fake);
  - session status reads and configure results carry neither member;
  - hosted reach is an explicit JSON `null`;
  - a scan error propagates as an error, not as `questions: 0`;
  - `menu=true&all=true` includes a retired seat, and the plain menu does not.
- **`entry-restart` case `unknown-history-fence`** in `seat_restart_test.go`, through `entryCase`, one subtest per expectation:
  - accepted for the operator;
  - refused without the member;
  - refused for a recorded cause;
  - refused for a revoked base (F3);
  - refused with a live holder of the old conversation on another seat or hand-joined (F2);
  - `conversation_changed` for a stale expected conversation;
  - `operator_stopped` when held (F4);
  - refused for a session principal.

### T009 - Intent index, ownership and derivation (`seat_questions.go`)

- `type intentIndex` holds the pending intents in states `awaiting_approval` and `choosing_workspace`, keyed by `launch_id` and by `(agent, conversation)`. It is built by one scan of `join_intents` per request.
- `func (s *Service) seatQuestions(c *op.Call, r seatRecord, idx *intentIndex) ([]seatQuestion, error)`:
  1. **late_launch**: `r.Reservation != nil && r.BoundSession == nil && deadline <= c.Now`, with id `r.ID + ":" + launch.ID` and `since` = `join_deadline`. If it applies, return it alone.
  2. **session_lost**: `r.BoundSession != nil`. Load the session, apply `effective` (no write), and require state `gone` or `retired`. `since` is `lease_deadline`, or `retirement.at` when the cause is `deliberate` and the session never lapsed.
  3. **D126**: `r.State == "vacant"`, `seatOwnSession` found, `State == "retired" && Retirement == nil`. id `r.ID + ":" + session.ID`, `since` = the session's `updated_at`.
  4. **Intents**: those whose `launch_id` equals the seat's current reservation id, or that are `inConversation(seatSession.Agent, *r.ConversationRef)`. Map each to its kind and keep the intent id. `since` is `created_at`.
- Errors return as errors.

### T010 - Choices and reach

- Map intent choices: drop a choice whose `Command == nil`, map `agent` to `seat`, keep the number.
- Render operator commands with `core.OperatorCommand(profile, powershell, cmd)`. `profile_prefix` is the rendered text before `agent-bus `. Seat choices have an empty prefix.
- Seat-condition choices follow research R-3. Every choice has `runs_on` = the seat's machine.
- Reach follows research R-5, and hosted gets `json.RawMessage("null")`.
- Fixed labels and prompts are constants at the top of the file. The `late_launch` prompt states "the cause is unknown".

### T011 - The `seat.questions` op

- Use `op.Op{Name: "seat.questions", Method: "GET", Bearers: op.Operator | op.Session, OK: 200, PureRead: true, Shape: object(seatMember-like optional), Handle: s.seatQuestionsRead}`. This is the same mask as `seat.status`, so it shares the lockout key (`api/pipeline.go:250-268`).
- The handler:
  - requires exactly `seat`;
  - answers `not_found` for an unknown seat;
  - lets a session through only if `r.BoundSession` is its own id, and refuses any other session with `seatForbidden("session")`;
  - returns `{"questions": [...]}`, with `[]` when empty.
- Register it in `seatOps` directly, and remove the `seatEntryOps` hook.

### T012 - Projection, menu and hooks (`seats.go`)

- Replace the `seatEntryProjection` hook with a direct call, `s.fillQuestions(c, r, entry, idx) error`, made from `seatStatus` (single seat) and `seatMenu` (per row) **only when `c.Principal.Kind == op.Operator`**. `configureResult` doesn't call it.
- `seatMenu` builds one `intentIndex` before its loop and propagates every error.
- `seatQuery` gains `all` (`strEnum("true")`). With `menu=true&all=true`, `seatMenu` includes retired seats. `menuSeats` keeps its default for `HostedSeatSnapshot`, so add a parameter or a sibling.
- In `internal/api/seat_entry_wiring.go`, delete `wireSeatQuestions` and its registration loop entry.

### T013 - The exclusive unknown-history fence (S4)

- `seatConfigureShape` gains `replace_unknown_history` (`boolShape`). Its `Check` refuses it without `expected_conversation`, with pointer `/replace_unknown_history`.
- In `configureSeat` / `freshFence`, when the member is true, run **only** this branch:
  1. If `c.Principal.Kind != op.Operator`, refuse `forbidden`, capability `operator`.
  2. If the recorded conversation isn't `expected`, refuse `conversation_changed` (D121's reason).
  3. If `r.Hold`, refuse `operator_stopped` with `agent-bus seat pause --seat S --release`.
  4. If `r.State != "vacant"`, refuse `not_fresh_eligible`.
  5. Require `seatOwnSession` found with `effective` applied, `State == "retired"` and `Retirement == nil`. Otherwise refuse `not_fresh_eligible`.
  6. If `s.deps.Credentials.BaseRevoked(tx, session.Agent)`, refuse `not_fresh_eligible`, so the next step `agent-bus start --seat S` lets D121 decide fresh or recover.
  7. Run `conversationJoined` on the **old** reference. If any session is live, refuse `not_fresh_eligible`.
  8. Otherwise accept, and replace the conversation exactly as D121's fresh configure does.
- Every refusal has the next step `agent-bus start --seat S`, except where step 3 names its own. `freshEligible` is not edited.

### T014 - Caps in the same commit

Measure the non-test lines of `internal/membership` and `internal/api`. In `internal/buildgate/gates_test.go`, raise the `membership` line by the measured delta (plan estimate +236), and change the `api` line by its measured delta (estimate -2). Each comment reads: "seat-questions-01MAK6B2 WP02: measured +N (exact) for seat questions, the operator projection and the D126 fence". Edit only those two lines.

## Test strategy

- Membership unit tests are the owning layer for derivation, access and the fence.
- Vectors that turn green in this WP: `entry-question-access`, `entry-question-busy`, `entry-restart` (including `unknown-history-fence`), and the WP01 operator expectations.
- `entry-questions` stays red until WP03, because its owner test lives in `internal/api`.
- Run the CI-faithful slice-4 vectorgate before review.

## Risks

- A same-reference intent of a different agent leaking (F5): T008 pins this.
- A fence fall-through to `freshEligible` (F2): T013 step order and T008's negatives guard this.
- A missed operator expectation from WP01: the vectorgate run shows it. Report the gap to the lead, and don't edit the vector here.

## Reviewer guidance

- S1 and S4 hold for every path. No count reaches a session status reader.
- A read writes nothing. The menu scans intents once.
- `freshEligible` and `restartSeat` are unchanged.

## Definition of Done

- T008's tests went red, then green.
- The listed vectors pass, and the cap lines are raised by the measured delta in the commit that adds the lines.
- `gofmt -l` is empty, and `go vet` and both `go test ./...` runs are clean, apart from the reds owned by later WPs that `tasks.md` lists.

## Branch Strategy

- **Planning base**: `feat/seat-questions`. **Merge target**: `feat/seat-questions`.
- Each execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with `spec-kitty agent action implement WP02 --agent claude --mission seat-questions-01MAK6B2`.
- **Push the lane branch at every WP boundary.** Push over HTTPS with the personal-hat gh credential, never to `main`.

## Working rules (all WPs)

- **Toolchain**: `export PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local`. Run every test with `nice -n 19` and `-p 16`. Example: `nice -n 19 go test -p 16 ./internal/membership/...`.
- **Tests come first.** Write the owning test, watch it fail for the reason it names, then implement. Each test names the risk it guards.
- **Before calling the WP done**:
  - run the targeted tests with their tags;
  - run `go test ./...` untagged, and with `-tags hostedintegration,contractclock`;
  - run `go vet ./...`;
  - run `gofmt -l` on the changed files and make sure it prints nothing. CI fails on gofmt output.
- **Caps are raised in the same commit** (lead, 2026-12-24).
  - Every package cap in `internal/buildgate/gates_test.go` is at its limit.
  - In the commit that adds the lines, this WP raises its own package cap line(s) by the **measured** non-test delta, with the reason in the line's comment. The comment names the mission and WP.
  - Measure with `find <pkg> -name '*.go' ! -name '*_test.go' -print0 | xargs -0 cat | wc -l` (`cli` also counts `cmd/agent-bus`).
  - Edit only your own package's line.
- **Freeze rows and pins.** A WP that edits a file under `docs/design/slice-4-contracts/` or `docs/design/slice-4a-contracts/`, or `freeze.md`, regenerates the pins in the same commit:
  - `go test ./internal/contracttest/gates -run '^TestSlice4bContractPins$' -update-slice4b-pins`
  - `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`

  Only WP01 is expected to edit these files.
- **Out-of-map rule.** Stay inside `owned_files`. If you must touch another WP's file, make the smallest edit and record one line: `spec-kitty agent tasks add-history WP02 --note "<path and reason>"`.
- **No bare issue numbers** anywhere. Write `agent-bus#N`.
- **Never hand-edit** `lanes.json`, `status.json` or `status.events.jsonl`. If a spec-kitty command fails or refuses, stop and tell the lead.

## Lean posture (paste verbatim into every reviewer and test-author brief)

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

## Review bar and routing

- **Review bar**: fix a finding only if normal operation reaches it, or if it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit (spec C-003).
- **Routing**:
  - The implementer is claude on Fable 5.2.
  - The reviewer is reviewer-renata on Opus 5.5: a different model from the same vendor, recorded as such in the review record.
  - **Codex** (gpt-6.2-astra) also reviews this WP at **medium** effort, because it is a security-property WP (S1, S4).
  - Never use the same model on both sides. Record the reviewing model, effort and date in the review record.

