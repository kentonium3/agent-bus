# Contract deltas: Seat list and seat questions (D126)

Every changed surface, with its contract artifacts (charter P2, C-004). These edits land in WP01 before any code that satisfies them. Nothing here is applied during planning. Revised 2026-12-24 after the post-plan review (research R-14).

Freeze row **D126** is new. It is appended after D124 in "Phase-5 contract changes (slice-2)" of `docs/design/slice-1-contracts/freeze.md`, with four cells. The D110 row is not edited (C-006). Schema paths are under `docs/design/slice-4-contracts/` unless named otherwise.

## Deltas

| ID | Surface | Change | Artifacts |
|---|---|---|---|
| QD-1 | `seat.questions` | Built as frozen by D110. Access: the operator, or the bound session only; any other session gets `forbidden`, capability `session`. Same mask and lockout as `seat.status`. A question shows only an intent the seat owns (matching launch, or the own session's agent and conversation). | No schema change. `entry-questions`, `entry-question-access`, `entry-question-busy` → `ci: true`. `entry-questions` `approval` adds a different-agent, same-reference intent that must not appear (F5). |
| QD-2 | Question conditions (amends surfaces.md 559-564) | `late_launch`: a missed deadline while unbound. `session_lost`: a bound session whose effective state is gone or retired, `since` = its `lease_deadline` (or `retirement.at` for a deliberate retirement while live). `uncertain` alone yields no seat-condition question (F6). | surfaces.md text. `entry-questions` `lost` adds a live session with an inconclusive stop that yields no question. |
| QD-3 | Vacant retired seat (amends 555-564 and D121's 494-502) | One `session_lost` with id `<seat>:<retired session id>`. Its one operator choice is `agent-bus start --seat S --new`. Its prompt says the recorded conversation is replaced and the old one is not resumed. | surfaces.md. New `entry-questions` case `unknown-history`. |
| QD-4 | `start --seat S --new` on unknown history (amends D121) | Only when `--seat S` and `--new` are both typed. The choice is captured at the CLI entry and consumed once. A menu-selected seat, an internal start and an attempt recovery never take this path (F1). Before any write, the CLI checks the machine (`insecure_endpoint`), the hold (`operator_stopped`) and the launch prerequisites (F4). It then records a fresh conversation, enrols new and reports `identity_resumed: false`. A plain `start --seat S` is unchanged (`state_conflict` with `seat questions`). Autostart must never use `--new`. | surfaces.md, "Restart a stopped seat (D121)". New `entry-mode` case `unknown-history-new`, with negatives: menu-selected `--new`, off-machine and held, each leaving the reference intact. The plain-start refusal stays with `removed-unknown-history`. |
| QD-5 | `seat.configure` `replace_unknown_history` | Optional boolean, only with `expected_conversation`. An exclusive branch: it never falls through to ordinary fresh eligibility (F2). It is accepted, in the writing transaction, only when all of these hold: operator principal; seat vacant and not held; expected conversation still recorded (else `conversation_changed`); own session retired with no cause; that agent's base not revoked (F3); and no live session holding the old conversation anywhere (F2). Otherwise `state_conflict` `not_fresh_eligible`, next step `agent-bus start --seat S`. Amended 2026-12-24 (post-merge, lead ruling m-zluc70fj18j73mukenye0e2xsa): a held seat is also `state_conflict` `not_fresh_eligible`, with the next step `agent-bus seat pause --seat S --release`, not `operator_stopped`, which the frozen schemas do not have for `seat.configure`. | `schemas/http/seat.configure.request.schema.json`: the property plus `dependentRequired`. New `entry-restart` case `unknown-history-fence`, with negatives: no member, recorded cause, changed conversation, held, revoked base, live holder elsewhere, session bearer. |
| QD-6 | Choice format (reconciles surfaces.md:571) | D107's menu format. `agent` becomes `seat`, and "Wait" is dropped. agent-bus#257 is met by `command`. No warning code is added. | surfaces.md:571 text. |
| QD-7 | Remote read (F4) | `local` is added only to portable choices (server-only operator commands). Machine-bound choices and reach stay labelled for the seat's machine. | surfaces.md text. `entry-questions` `remote` uses an approval question, and asserts that the seat-machine `start` choice has no `local`. |
| QD-8 | `late_launch` evidence | The server says unknown. A CLI on the seat's machine appends the journal's target and dispatch outcome. | surfaces.md text. `entry-questions` `late`. |
| QD-9 | `seat list [--all]`; count and reach | Operator-only menu read, with `all=true`. `questions` and `reach` appear on **operator** status and menu reads only. Session status reads and configure/start results are unchanged (F9). Hosted reach is an explicit `null` (F10). | CLI table row. `entry-list` → `ci: true`; `phases` drops "and status page"; `reach` adds a hosted row. The existing operator status/menu expectations gain the two members (below). |
| QD-10 | `seat attach --seat S` | Thin. It runs the existing launch child's interactive attach as an argv with the terminal's streams, after releasing the journal lock. No input, no launch, no authority. Refusals: `unsupported`; `state_conflict` off-machine (naming the machine) or with no live target; `usage_invalid` with `--json`. | CLI table row. `entry-list` `attach`. |
| QD-11 | Wake relay (slice 4a) | The `!` line under operator choices in the join menu **and** in the continuity approval. After enrolment, one reader per live seated binding reads the questions with the session credential and relays on change. No answer tool (F7). | slice-4a surfaces.md 313-323. `entry-wake-questions` → `ci: true`, with the continuity approval named in `before`. |
| QD-12 | Vector owner | The `entry-questions` driver moves to `internal/api` `TestSeatQuestionsKindsAndAuthority`. | `internal/contracttest/run/seat_entry.go:35`. Owner column in contract-tests.md. |

## Exact repository edits (WP01)

### Slice 4 (`docs/design/slice-4-contracts/`)
- `surfaces.md`:
  - CLI table (283-292): add `seat list`, `seat questions` and `seat attach`;
  - "Read, reach and restart" (553-587): QD-2, QD-3, QD-6 to QD-10, dated "Amended 2026-12-24 (D126)";
  - D121 section (494-502): QD-4, with the autostart sentence.
- `schemas/http/seat.configure.request.schema.json`: QD-5.
- `vectors/seat-entry.json`:
  - flips `entry-questions`, `entry-list`, `entry-question-access` and `entry-question-busy` to `ci: true`, with each note set to "D126.";
  - case edits and additions per QD-1 to QD-5, QD-7 and QD-9;
  - `entry-credential` stays `ci: false`.
- **Existing expectations (F9)**: every operator `seat.status` and menu seat view in an active vector gains `questions` and `reach`.
  - Measured 2026-12-24: 39 entry-member seat views in `cli-start.json` (5), `hosted.json` (12), `seat-acceptance.json` (14), `seat-entry.json` (1), `seat-ready.json` (3) and `seat.json` (4). The review counted 38.
  - WP01 lists the exact operator-read subset in its WP file and leaves session reads and configure/start results unchanged.
  - The `seated` fixture (`vectors/fixtures/seated.json:541`) is updated where its expectation is an operator status read.
- `contract-tests.md`:
  - line 4: 99 → 103;
  - the owner column for the five rows: "seat-questions WPnn";
  - the new cases.

  No "Expected red until" markers are written; the red-until record is in `tasks.md`.
- `README.md:15`: 103, naming D126.

### Slice 4a
- `vectors/seat-entry.json:42`: `ci: true`.
- `contract-tests.md:4`: 41 vectors, 40 active, 1 parked (`entry-channel-boundary`).
- `surfaces.md`: QD-11.
- README count, if any.

### Slice 1
- `freeze.md`: the D126 row after D124.

### Gates (last, in this order)
1. `gates/move_test.go:74-90`: un-park the four slice-4 vectors.
2. `gates/active_ids_test.go:15-60`: move `entry-wake-questions` to `wantIDs`. No new exclusion.
3. `internal/contracttest/run/seat_entry.go:35`: QD-12.
4. After every contract text edit above: `go test ./internal/contracttest/gates -run '^TestSlice4bContractPins$' -update-slice4b-pins`, then `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`. No later WP edits a pinned file.

## D126 row (draft, four cells)

| Item | Change | Location | Reason |
|---|---|---|---|
| D126 | 2026-12-24, seat questions and seat list (agent-bus#361; mission seat-questions-01MAK6B2; lead rulings m-ajdkq6vcw32nxdoxztrq77ueso and m-asif6kql1r8g4nru8ktl4uhccy). Amends D110 and D121. Builds `seat.questions`, `seat list [--all]` and a thin `seat attach`. A question shows only an intent the seat owns. `late_launch` needs a missed deadline while unbound, and `session_lost` a bound session that is gone or retired. A vacant seat whose session is retired with no recorded cause has one `session_lost` question with id `<seat>:<retired session id>`, whose operator choice is `agent-bus start --seat S --new`. Only that typed command, after its machine, hold and prerequisite checks, sends `seat.configure` with the new `replace_unknown_history`. The server accepts it only for the operator, on a vacant unheld seat, for a retired session with no cause and an unrevoked base, with no live holder of the old conversation. A plain start keeps D121's refusal. Autostart must never use `--new`. Choices use D107's format: an intent's `agent` is `seat`, a "Wait" is dropped, agent-bus#257 is met by `command`, and no warning code is added. Only server-only choices get a remote `local` form. Operator status and menu reads gain `questions` and `reach` (hosted `null`). `late_launch` reports an unknown cause, and only a CLI on the seat's machine adds its journal's evidence. `entry-list` no longer reads the cancelled status page. | Slice 4 `surfaces.md`; `schemas/http/seat.configure.request.schema.json`; `vectors/seat-entry.json`, `cli-start.json`, `hosted.json`, `seat-acceptance.json`, `seat-ready.json`, `seat.json`, `fixtures/seated.json`; slice-4a `surfaces.md` and `vectors/seat-entry.json`; `internal/contracttest/run/seat_entry.go`. | Closes agent-bus#361: D121's printed next step led to an empty answer, because a vacant seat has no launch. No store, record family or format change. `entry-credential` stays parked. |
