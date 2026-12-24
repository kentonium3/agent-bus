# Research: Seat list and seat questions

Facts were read at main b00198d5 (seat restart, D121, is on main) on the mission branch `kitty/mission-seat-questions-01MAK6B2` on 2026-12-24. The fact sheet for this mission is kept outside the repository. Line numbers below are at b00198d5.

**Revised 2026-12-24 after the post-plan review (Codex high, REJECT, 12 findings F1–F12).** Each finding is folded in below, and R-14 gives the disposition of each one.

## R-1 Who computes the questions

- **Decision**: membership derives the questions, the question count and reach.
  - The derivation lives in a new `internal/membership/seat_questions.go`.
  - One server work package owns both that file and `seats.go`. So the same package owns the op, the menu loop, the projection call and the fence (F10).
  - Because one package owns both files, the `seatEntryOps` and `seatEntryProjection` hooks (`seats.go:34-39`) are replaced by direct calls (P16).
  - The API needs no wiring, so the unused `wireSeatQuestions` (`api/seat_entry_wiring.go:3-5`) is deleted.
- **Rationale**: every source record (`seats`, `join_intents`, `sessions`) belongs to membership (charter P3). The route comes from the op name.
- **Alternatives considered**: an `internal/api` composition over membership reads. Rejected: it would read membership's records through a second path.

## R-2 Deriving each question kind (no new record)

| Kind | Condition on read | id | since |
|---|---|---|---|
| `approval` | an intent in `awaiting_approval` **owned by the seat** (below) | intent id | the intent's `created_at` |
| `workspace` | an intent in `choosing_workspace` owned by the seat | intent id | the intent's `created_at` |
| `late_launch` | reservation present, `bound_session` null, and the reservation's `join_deadline` is at or before now (F6) | `<seat>:<launch_id>` | `join_deadline` |
| `session_lost` | `bound_session` set, and that session's **effective** state is `gone` or `retired` (F6) | `<seat>:<launch_id>` | the session's `lease_deadline` (the lapse or stop point). It doesn't change from gone to rule-retired (`expiry.go:217-223, 277-281`). For a deliberate retirement while live, it is `retirement.at`. |
| `session_lost` (D126) | seat `vacant`, its own session (`seatOwnSession`, `seat_join.go:76`) `retired` with no `retirement` | `<seat>:<retired session id>` | the session's `updated_at` |

- **Which intent belongs to the seat (F5).** An intent belongs to the seat only when one of these holds:
  - its `launch_id` is the seat's current reservation id;
  - it is `inConversation(agent, conversation)` (`intents.go:47`), where the agent is the agent of the seat's own session (`seatSession`) and the conversation is the seat's recorded conversation.

  A same-reference intent of a different agent, and any intent of a seat with no session and no matching launch, is neither exposed nor counted.
- **Why `uncertain` alone isn't used (F6).** An inconclusive stop sets `uncertain` before the deadline or with a live session (`seat_evidence.go:128`). With F6's rules such a seat has no seat-condition question. A still-starting bound seat is not `late_launch`, because it is bound.
- **Late launch wins**: when `late_launch` applies, the read returns only that question (surfaces.md:563). The F6 conditions make it exclusive with `session_lost` anyway.
- **Stability**: each `since` is a stored member that a pure read never writes.
- **Unknown cause**: the server's `late_launch` prompt says the cause is unknown (ruling Q4).
- **Store**: no family, member or format step. A read writes nothing (`PureRead`, NFR-002).

## R-3 Choices

- **Format**: each choice is a `seat_question` choice (common.schema.json:3347). The CLI and the wake relay render it with D107's menu line, `N. Label (approver)` followed by the command. The renderer is shared (`wake/supervisor.go:636-668`).
- **Approver mapping**: an intent choice with approver `agent` becomes `seat`. A choice with no command (a join "Wait") is dropped, and the remaining choices keep their source numbers.
- **Seat condition choices**:
  - `late_launch`: attach (navigation, terminal backend only), then restart `agent-bus start --seat S --launch L --epoch E`, then stop `agent-bus session stop --seat S --launch L --epoch E`.
  - `session_lost` (bound): restart and stop, pinned the same way.
  - `session_lost` (D126): one operator choice, `agent-bus start --seat S --new` (R-6).
- **Profile prefix**: operator choices are rendered with the seat's recorded `operator_profile` through `core.OperatorCommand` (`core/operator_profile.go:20`). Seat choices have an empty prefix.
- **Shell**: `powershell` only for an attended seat whose workspace is a Windows native path. Otherwise `posix`.
- **Remote read (F4)**: only a **portable** choice gets a `local` form. A portable choice is an operator command that acts only on the server: `project configure --approve-intent`, `--approve-workspace`. Its `local` form has runs_on set to the reader's machine and is rendered with the CLI's own profile. A machine-bound choice (`start`, `session stop`, `seat attach`) keeps only its seat-machine form, labelled with that machine. So a remote reader is never offered a replacement it would run off the seat's machine.
- **agent-bus#256 and agent-bus#257 (D107)**: the choice format is D107's. agent-bus#257's warning command is met by each choice's `command`. No warning code is added (lead call). D126 records this, and the D110 row is not edited.

## R-4 Access and lockout

- **Bearer mask**: `seat.questions` uses `GET`, `Bearers: op.Operator | op.Session` and `PureRead`, the same as `seat.status` (`seats.go:94`). The lockout key is `identity.LockoutKey(peer, operation.Bearers)` (`api/pipeline.go:250-268`), so the lockout is shared.
- **Handler**: an operator reads any seat. A session reads only the seat whose `bound_session` is its own id. Any other session gets `forbidden` with `data.capability: "session"`. An unknown seat gets `not_found` with data null.
- **Count and reach on status (F9)**: they are filled only for an **operator** read, by `seat.status` and its menu. A session read of `seat.status`, and every configure or start result built by `seatEntryView`, is unchanged. The bound session reads its questions directly. This keeps the existing session-read vectors unchanged, and no count reaches a reader without the read authority.

## R-5 Reach (operator reads only)

- **Terminal**: when a reservation is present, the seat is not vacant and `reservation.process` is not `absent`, reach is a seat_command `agent-bus seat attach --seat S` on the seat's machine, POSIX, with the recorded prefix. Otherwise it is the plain start command on that machine.
- **Attended**: when `reservation.process` is `alive`, reach is `{runs_on, command: null, label}`, with the label naming the machine and its terminal. Otherwise it is the plain start command on that machine.
- **Hosted**: an **explicit** `reach: null` (F10). The field is set to a raw JSON `null`, so `omitempty` doesn't drop it.
- **Remote reads**: every reach command is machine-bound, so the CLI adds no `local` form to reach (F4). The `{seat_machine, local}` schema branch stays unused in this slice.
- **D121's `alreadyRunning`** (`cli/start_decision.go:249-258`) already prefers the server's reach. A running terminal seat's `start` reply then names `seat attach`.

## R-6 Q5: `--new` on an unknown-cause retirement

The lead ruled Q5 A with six conditions (m-asif6kql1r8g4nru8ktl4uhccy):
1. explicit operator `--seat S --new` only;
2. the server requires operator authority;
3. the prompt says the recorded conversation is replaced and the old one isn't resumed;
4. red-first tests, including that a plain start keeps D121's refusal;
5. a named security property for post-merge Codex;
6. autostart never uses `--new`.

The post-plan review added F1–F4.

**Client**:
- **Capture at the typed entry (F1).** In `cli/render.go`'s typed dispatch of `seat.start` (`render.go:102-104`), when **both** `--seat` and `--new` were typed, the CLI sets one private option to the named seat. No user can type that option; it follows the existing `decidedOption` pattern. A seat chosen from the menu (`chooseSeat`, `seat.go:150`; `seat_attempt.go:84`), `freshStart`'s internal `new: true` (`start_decision.go:275`) and an attempt recovery (`recovery.go:117`) never set it.
- **Consumed once.** `planStart` (`start_decision.go:122`) deletes the option on its first pass, before any key, attempt or reservation exists, so no checkpoint keeps it. It takes the new branch only when all of these hold:
  - the option names this seat;
  - the view is vacant;
  - `session_state` is `retired`;
  - the view serves no `session_retirement`.
- **Checks before any replacement (F4)**, in this order:
  1. the configured machine is the seat's machine, else `insecure_endpoint` as the terminal launch would answer;
  2. the seat isn't held, else `operator_stopped` with `agent-bus seat pause --seat S --release`;
  3. the launch child's `--check` prerequisites pass, else the existing prerequisite refusal.

  Only then does `freshStart` send `seat.configure` with `replace_unknown_history: true`.
- **Plain `start --seat S`** is unchanged at `start_decision.go:404-406`: `state_conflict` with `agent-bus seat questions --seat S`. The existing `removed-unknown-history` test (`start_decision_test.go:166`) keeps owning this with zero mutations (condition 4).

**Server** (`freshFence`, `seats.go:381-397`): `replace_unknown_history: true` is an **exclusive branch** (F2). It never falls through to `freshEligible`. It accepts only when all of these hold in the transaction that writes:
- the principal is the operator (an explicit check, in addition to the operator-only mask);
- the seat is vacant and not held (F4: the hold is checked again);
- the seat still records `expected_conversation` (otherwise reason `conversation_changed`, D121's reason);
- the seat's own session is `retired` with no `retirement`;
- that session's agent base is **not revoked** (F3). A revoked base leaves the decision to D121: a refusal with the next step `agent-bus start --seat S`, which answers `fresh` with `replacement_agents` and runs `checkReplacement`, or answers `recover`;
- **no session holding the old conversation is live anywhere**, using the conversation-wide check `conversationJoined` (`seats.go:207-219`) on the old reference (F2).

Any other case is `state_conflict` with reason `not_fresh_eligible` and the next step `agent-bus start --seat S`. `freshEligible` itself is unchanged, so `seat.start`'s resume never returns `fresh` for unknown history.

**Swap points if the lead rules otherwise**:
- **Client**: the capture in `render.go:102-104`, the branch in `start_decision.go:170` (the `--new` refusal), and `:404` (unchanged).
- **Server**: the exclusive branch in `freshFence` (`seats.go:381`) and `not_fresh_eligible` (`:391`).
- **Q5 B**: drop the member, the capture and the branch. The D126 question then offers navigation only.

**Autostart note (condition 6)**: autostart is not built. When it is, it must never send `--new` and never set `replace_unknown_history`. This is recorded in D126 and in `surfaces.md`.

## R-7 Late launch evidence on the seat's machine (Q4)

- **Server**: `late_launch` says the cause is unknown.
- **CLI**: a CLI whose configured machine is the seat's reads the launch journal for L (`cli/seat_evidence.go:13-23, 102-115`) under a lock of at most 1 s, then releases the lock. It appends one sentence: whether a tmux target is recorded, and the dispatch outcome. Consent is not journalled and is not mentioned. No probe runs.
- **Off the machine**: the prompt stays unknown.

## R-8 Thin seat attach (Q2, F11)

1. Read `seat.status` as the operator.
2. Refuse a hosted or attended seat with `unsupported`.
3. Off the seat's machine, refuse `state_conflict`. stderr names the machine, and the next step is the command to run there.
4. With no reservation, or a vacant seat, refuse `state_conflict` with `agent-bus start --seat S`.
5. Read the launch journal under its lock and **release the lock before entering tmux**. A missing or unreadable journal, or one without a terminal target, is refused `state_conflict` with `agent-bus seat status --seat S`.
6. Run the launch child's interactive attach **as an argv, not shell text**.
   - A small launcher refactor splits `interactiveCommand` (`launcher/child.go:96-102`) into an argv builder and its `ShellCommand` rendering.
   - The argv carries the validated seat, launch id and endpoint, and goes through the account switch when the target names an account.
   - The process gets the CLI's own terminal `os.Stdin`, `os.Stdout` and `os.Stderr`.
   - `Child.Invoke` is not used: it writes JSON to the child's stdin (`child.go:69`).
- The child checks the seat marker and endpoint, then runs `tmux attach-session` (`child.go:203-210, 315-323`). The CLI writes no input. No launch, epoch or record changes. `--json` is refused `usage_invalid`.
- A failed attach is refused `state_conflict` with `agent-bus start --seat S`.
- **Dispatch**: `seat attach` has no route, so it is a local handler. WP03 adds the dispatch hook in `render.go`, and the attach work package sets it from `seat_attach.go`, so an unbuilt attach still answers `ErrNotBuilt`.
- **Tests**: a Go test drives the printed command through the normal CLI entry, with a fake child program. It checks that nothing was written to the child's stdin.

## R-9 Wake relay (FR-007, F7)

- **Before enrolment**:
  - `joinMenu` (`supervisor.go:636`) gains "The operator runs this with `!`." under each operator choice.
  - The launch-bound **continuity** approval path (`supervisor.go:316-324`), which today logs bare commands, uses the same numbered renderer and notification instead.
- **After enrolment**: a questions reader starts **once per live seated binding** in `live` (`supervisor.go:746`), next to the poller and **not** behind the readiness gate (`:786`). It stops when the binding's context ends.
  - Each heartbeat, it calls `Client.Call` with `Operation: "seat.questions"` and **`Conversation: s.conversation`**, so the client picks the session bearer (`client.go:127`) and never the operator's.
  - It notifies only when the rendered set changes.
- **No answer tool** is added.

## R-10 entry-credential (Q3): deferred

- **Estimate**: about 70 CLI lines, plus edits to three CLI response schemas, so that their `credential_missing` data may carry `seat_operator_profile`.
- **Decision**: not small, so deferred with one line. The vector stays parked. Meanwhile a seat's session that runs an operator choice through the CLI gets a plain `credential_missing`.

## R-11 Vector owners, expectations and portability

- **entry-questions**: the driver moves to `internal/api TestSeatQuestionsKindsAndAuthority`, because its remote case needs the CLI (`internal/contracttest/run/seat_entry.go:35`). It runs the real service and the CLI in process, as `internal/api/*_acceptance_test.go` do.
- **entry-list**: `internal/cli TestSeatListAndStatusPhases`, with an in-process server, plus a fake child for `attach`. Its `reach` case gains a hosted row with an explicit `reach: null` (F10).
- **entry-wake-questions**: `internal/wake TestWakeSeatQuestionsBeforeAndAfterEnroll`, with the wake fakes. `before` covers the join menu and the continuity approval, and `after` covers the per-binding reader (F7).
- **Existing expectations (F9)**: the runner compares whole JSON bodies (`contracttest/match/body.go:140`). Operator status and menu reads in active vectors therefore gain `questions` and `reach`. On 2026-12-24 a count of entry-member seat views in active slice-4 vectors gave 39 views in `cli-start.json` (5), `hosted.json` (12), `seat-acceptance.json` (14), `seat-entry.json` (1), `seat-ready.json` (3) and `seat.json` (4), plus the `seated` fixture (`vectors/fixtures/seated.json:541`). The review counted 38. The contracts WP enumerates the exact operator-read subset and updates each one. Session reads and configure/start results are unchanged (R-4).
- **Pins (F9)**: slice-4 Markdown and vectors are pinned (`slice4b_pins_test.go:111`). The contracts WP regenerates the pins **last**, after its final text. No "Expected red until …" markers are written into pinned files: the red-until record lives in `tasks.md`. So no later WP edits a pinned file.
- **Portability**: no case needs tmux. So slice 4 passes on Linux and macOS with zero exclusions, and slice 4a passes on Windows with no new exclusion.
- **entry-list `phases`**: "and status page" is removed (lead call).

## R-12 Size estimate (NFR-003), revised after F10–F12

Non-test Go lines added against b00198d5. Every listed package is exactly at its cap today (measured: membership 6936, api 2485, cli 11411, wake 3227, launcher 1237). **Each WP raises its own package caps by its measured delta, with the reason, in the commit that adds the lines** (F12). WP06 only verifies the integrated counts.

| WP | Package (cap today) | Component | Estimate |
|---|---|---|---:|
| WP02 | membership (6936) | `seat_questions.go`: op and access 25, intent index and ownership 30, kinds 60, choices 40, reach 25, projection 15 | 195 |
| WP02 | membership | `seats.go`: direct projection call scoped to operator reads with errors 10, hooks removed -4, `all=true` 6, `replace_unknown_history` shape 4, exclusive fence 25 | 41 |
| WP02 | api (2485) | delete `wireSeatQuestions` | -2 |
| WP03 | cli (11411) | define, classes and help 12; `render.go` dispatch, attach hook and typed-entry capture 12; `seat questions` with portable local forms 25, journal sentence 20, numbered plain output 25; `seat list` 40 | 134 |
| WP04 | cli | `seat attach` 60; `--new` consume-once branch 12; pre-replacement checks 20; configure member 3 | 95 |
| WP04 | launcher (1237) | argv builder split from `interactiveCommand` | 4 |
| WP05 | wake (3227) | per-binding reader 35, continuity renderer reuse 8, `!` line 4, start and stop 5 | 52 |
| **Total** | | | **519** (budget with +20%: 623) |

Per package: membership +236, api -2, cli +229, launcher +4, wake +52.

## R-13 Security and supply chain

- **Dependencies**: none is added, upgraded or removed, so DIRECTIVE_051's controls have nothing to examine.
- **Security properties** for the per-WP and post-merge reviews:
  - **S1**: only the operator or the bound session reads a seat's questions, and a question shows only an intent the seat owns (R-4, F5).
  - **S2**: a read and the relay execute no choice and send no keys.
  - **S3**: attach sends no input and adds no launch or authority (R-8).
  - **S4**, named for the post-merge Codex review: the unknown-history fresh path runs only on a typed `--seat S --new` consumed once, after the machine, hold and prerequisite checks. The server enforces, in the writing transaction, the operator, vacancy, hold, expected conversation, no recorded cause, an unrevoked base and no live holder anywhere (R-6, F1–F4).

## R-14 Post-plan review: findings disposition (Codex high, 2026-12-24)

| Finding | Rank | Disposition | Where |
|---|---|---|---|
| F1 Q5 loses the explicit seat choice | likely | Fixed: captured at the typed `render.go` entry only with both `--seat` and `--new`, consumed once in `planStart`. The menu-selected and internal `new: true` paths never set it. `unknown-history-new` gains a menu-selected negative. | R-6; contract-deltas QD-3; WP03, WP04 |
| F2 Fence checks too narrow a history | plausible, data loss | Fixed: an exclusive branch, the conversation-wide live check on the old reference, and `conversation_changed` kept. The live-holder and recorded-cause negatives are in `unknown-history-fence`. | R-6; QD-4; WP02 |
| F3 Revoked identity with no cause | plausible, data loss | Fixed: a revoked base refuses in the branch and leaves the decision to D121's fresh-with-`checkReplacement` or recover. A revoked negative is in `unknown-history-fence`. | R-6; QD-4; WP02 |
| F4 Remote `--new` replaces, then fails | likely | Fixed: only portable choices get `local`. The CLI checks the machine, the hold and the `--check` prerequisites before configure, and the server checks the hold again. The remote case asserts the reference is intact. | R-3, R-5, R-6; QD-4, QD-6; WP02, WP04 |
| F5 Unrelated agent's intent appears | plausible, access | Fixed: a matching launch, or `inConversation` with the agent of the seat's own session. A different-agent, same-reference intent is in the questions fixture. | R-2; WP02 |
| F6 `uncertain` alone proves nothing | likely | Fixed: `late_launch` from the missed deadline while unbound, and `session_lost` from the bound session's effective gone or retired state, with `since` = `lease_deadline` (stable from gone to rule-retired). The live, inconclusive-stop control is in `lost`. | R-2; WP02 |
| F7 Wake misses two paths | likely | Fixed: the continuity approval uses the numbered renderer, and one reader per live seated binding passes `Conversation`, outside the readiness gate. Owned by `before` and `after`. | R-9; WP05 |
| F8 Quickstart Q1 fixture impossible | likely | Fixed: the operator read and pre-enrolment wake use a pending continuity approval, and the session read uses the already-bound fixture. | quickstart Q1 |
| F9 Flips leave existing CI red | likely | Fixed: count and reach on operator status and menu reads only. WP01 owns the affected expectations and the `seated` fixture, has no pinned red markers, and regenerates the pins last. | R-4, R-11; WP01 |
| F10 Projection signature and single scan | likely | Fixed: one WP (WP02) owns `seats.go` and `seat_questions.go`, with a direct call, a precomputed intent index per menu read, propagated errors, and an explicit hosted `reach: null`. | R-1, R-5; WP02 |
| F11 Registration doesn't deliver the CLI | likely | Fixed: WP03 owns `render.go` dispatch and the numbered plain output. WP04 owns the argv attach with terminal streams, releases the lock first, and is tested through the normal entry. | R-8; WP03, WP04 |
| F12 Caps raised only in WP07 | likely | Fixed: each WP raises its own caps in the commit that adds the lines, and the acceptance WP verifies. Re-estimated at 519. **Flagged for the lead**: `internal/buildgate/gates_test.go` is then edited by four WPs, one cap line each, which overlaps owned files (D121 avoided this with I3). | R-12; plan WP table |
