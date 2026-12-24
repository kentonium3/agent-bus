---
work_package_id: WP04
title: 'Server: seat.adopt, the exit proof, and the pending mark pinned across writers'
dependencies: [WP02, WP03]
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-009
- C-003
- C-005
planning_base_branch: feat/seat-adoption
merge_target_branch: feat/seat-adoption
branch_strategy: Planning artifacts for this mission were generated on feat/seat-adoption. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-adoption unless the human explicitly redirects the landing branch.
subtasks: [T016, T017, T018, T019, T020, T021]
phase: Phase 3 - Server adoption
agent: claude
history:
- at: '2026-12-24T04:52:38Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/membership/seat_adopt.go
- internal/membership/seat_adopt_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/membership/seat_adopt.go
- internal/membership/seat_adopt_test.go
- internal/membership/seats.go
- internal/membership/seats_test.go
- internal/membership/resume.go
- docs/design/slice-5-contracts/schemas/local/log-line.schema.json
- docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP04 - Server: seat.adopt, the exit proof, and the pending mark pinned across writers

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-adoption-01MAHM91`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP04 --note "..."`.

---

## Objective

The server side of adoption in **one transaction**: `seat.adopt` authenticates the operator and the session subject (WP02), checks ownership, creates or validates the terminal seat with its workspace and approval, writes the pending mark, and, only with the exit proof, swaps the session's credential to the client's digest. It never mints or returns a secret. Then pin the mark across every other writer of the seat (plan AD-2 server steps 1-4, AD-3, AD-4, AD-5, AD-6 last bullet; research R-2 step 5, R-3, R-4 table, R-5 table; data-model.md "Seat record" invariants and transitions, "Seat configuration", "`seat.adopt` reply"; contract deltas CD-1, CD-3, CD-13, CD-14, CD-15).

Not in this WP: the restart path (`seatOwnSession`, the `source` guard, departure first and consumption in `bindSeat`, all in `seat_join.go`) is WP05.

Read first:
- `internal/membership/seats.go:75-100` (`seatOps`, how operator ops are declared), `:185-245` (`seatSession`, `conversationJoined`, `conversationUnowned`, `SeatApproval`), `:263` (`seatView`), `:276-371` (`configureSeat`), `:376-394` (`freshFence`);
- `internal/membership/resume.go:100` (`conversationHeld`, the one holder rule);
- `internal/membership/join.go:592-617` (the continuity rejoin and its `ReplaceSession` call at `:617`), `:205`, `:252-259` (how a join compares `workspace_ref` with the newest intent's `Workspace.Reference`);
- `internal/identity/credentials.go:179-187` (`SessionBearer`), `:236-255` (`ReplaceSession`);
- `internal/membership/seat_join.go:161-170` (`seatPrincipal`).

## Subtasks

### T016 - Register `seat.adopt` (contracts first for CD-14 and CD-15)

1. Slice-5 schemas first (they are bound to Go tests, so they land here, not in WP01):
   - `docs/design/slice-5-contracts/schemas/local/log-line.schema.json`: the `operation` enum (`:31`, seat entries near `:95`) gains `seat.adopt`; the `code` enum (`:108`) gains `workspace_mismatch`. The logger registers operations from the routed ops (`internal/api/run.go:110`, `observe.go:20-22`); `internal/platform/log_test.go:44` checks the schema.
   - `docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json`: the change-name enum (seat names at `:712-718`) gains `seat.adopt` (`internal/status/types_test.go:70`).
2. In `seatOps` (`seats.go:75`): `adopt := post("seat.adopt", seatAdoptShape, s.adoptSeat)`, then `adopt.SessionSubject, adopt.Replay = true, s.replayAdoption`, and add it to `ops`. Keep `Policy: joinPolicy` as `post` sets it, so the op is keyed.
3. `seatAdoptShape` lives in `seat_adopt.go`: a closed request shape matching WP01's `seat.adopt.request.schema.json`, both forms.
4. `replayAdoption`: the saved receipt holds no secret by construction. Refuse (`unauthenticated`) unless `c.Subject` is the same session as the saved reply's `adoption.session`; otherwise return the saved result. (WP02 already refuses a subject whose agent and session differ from the body.)

### T017 - Checks before writes (FR-002, FR-003, AD-5)

In `adoptSeat(c *op.Call)`, apply due transitions to the subject's session first (`s.advance`, as `resumeSeat` does at `seat_join.go:31-33`), then run **every** check below before the first seat, approval or mark write (round-2 item 3: a committing refusal commits the transaction's earlier writes, `storage/tx.go:54-57`; only the due transitions may commit with it):

| Check | Refusal (all existing codes, R-5) |
|---|---|
| body `session`, `agent` equal `c.Subject` | `unauthenticated` (defence in depth; WP02 checks first) |
| the session exists on `conversation_ref` | `not_found`, command `agent-bus session list` |
| the session is not left and is resumable by slice 2's rule (`resumeDecision`, `resume.go`) | `not_member` (`session_retired`), command `seat add` without `--conversation` |
| project and role equal the seat's (add form: the body's) | `state_conflict` |
| machine and provider match (`seatPrincipal`, `seat_join.go:161-170`) | `state_conflict`, no next step |
| the session is unseated (`session.Seat == nil`), and no other seat records C or holds a mark for S (`conversationUnowned`, `seats.go:223-231`, extended to marks); an attended seat that took C counts as seated (C-005) | `state_conflict`, command `agent-bus seat status --seat <other>` |
| the target seat is terminal and vacant, no reservation, no bound session, conversation null or C (this is also `if_conversation`'s rule, FR-009), mark null or naming S | `state_conflict` |
| `workspace_ref` equals the session's newest joined intent's `Workspace.Reference` (pattern at `join.go:252-259`) | `workspace_mismatch` (HTTP 409 from WP01's catalogue), `data.workspace_ref` = the session's reference, command = the exact corrected `seat add … --workspace <path>` with a `<path>` placeholder (KL-6) |
| an intent with no recorded reference | accepted with warning `workspace_unverified` (KL-5) |

The add form builds the seat **in memory** with `seat.configure`'s rules (`seats.go:300-357`): `backend: "terminal"`, the workspace, `role_approval` from `c.Principal.CredentialID` and `c.Now`, `operator_profile`, `autostart`. Reuse those helpers; do not send or call `configureSeat`. An existing vacant seat with the same configuration is validated, not rewritten.

### T018 - The mark, the exit proof and the swap (FR-004, FR-005, FR-006; R-4)

After the checks:

1. **Repeats first** (fold-check 2026-12-23): if the seat's mark is `{session: S, credential: "seat"}` and `SessionBearer(tx, bearer_sha256, agent, S)` is true, answer `moved` again with no write (this also covers an expired receipt). A `seat` mark with any other candidate: `state_conflict`; nothing re-rotates.
2. **Deferred form** (no seat configuration in the body): only after the repeat check, require an existing mark `{session: S, credential: "source"}` on the seat, else `state_conflict`. Recheck `workspace_ref` against the newest joined intent in this transaction (hand continuity may have changed it since `seat add`); a mismatch is `workspace_mismatch` and leaves the hand credential usable.
3. **Exit proof** (FR-006 amendment): the swap runs only when `provider_exited` is true **and** the session is not live **and** the seat has no reservation **and** the mark is null or `source`. Table:

| Session (after due transitions) | `provider_exited: false` | `provider_exited: true` |
|---|---|---|
| away, gone, or rule-retired and resumable | mark `source`; reply `unchanged`, reason `provider_exit_unconfirmed` | swap; mark `seat`; reply `moved`, reason null |
| live (idle, working) | mark `source`; reply `unchanged`, reason `session_live` | refused `session_live`, **nothing written** |

4. **The swap**: `s.deps.Credentials.ReplaceSession(c.Tx, c.Subject.CredentialID, body.BearerSHA256)`. Presence, state, lease, incarnation and claims are untouched; the old credential is revoked.
5. **Monotonic**: a `seat` mark is never written back to `source`. `recorded_at` is set once, at the first write.
6. **Reply**: `{seat: s.seatView(c, r), adoption: {session, credential, reason, candidate}}`, `candidate = hex(SHA-256("agent-bus seat.adopt candidate\x00" + bearer_sha256))`. Never echo `bearer_sha256` itself: it is the server's lookup key and the client's reply screen refuses it.

### T019 - Pin the mark in `seat.configure`; `if_conversation` (FR-009, CD-13)

In `configureSeat` (`seats.go:276-371`):
1. Add `IfConversation *string `json:"if_conversation"`` to the body (`:285` area) and to `seatConfigureShape` (`:50` area). Both `if_conversation` and `expected_conversation` present: `request_invalid`. When present, refuse `state_conflict`, reason `conversation_changed`, command `agent-bus seat status --seat S`, unless the stored `conversation_ref` is null or equal. Check it in this transaction, before the save.
2. While a mark exists and its session has not departed (`!departed()`, `sessions.go:19`), refuse `state_conflict` (command `agent-bus seat status --seat S`) for any change to the seat's conversation, project or role. Today a vacant seat's conversation can be replaced (`:324-326`, `:349`); a marked one cannot.
3. **Removal** (`body.Remove`, `:338-342`): mark `source` → retire the seat and clear the mark (the hand provider is untouched). Mark `seat` and session not departed → `state_conflict`, command `agent-bus start --seat S` (KL-1). Session departed → clear the mark and retire.
4. **Fresh configure** (`body.Expected != nil`, after `freshFence` passes, `:304-308`): clear the mark in the same write. `freshFence` itself finds the marked session through `seatOwnSession`, which WP05 widens; until WP05 lands this branch is reached only by unmarked seats.

### T020 - The seat view and the conversation hold

1. `seatView` (`seats.go:263`): add `Adoption *struct{Session, Credential string}` rendered as `adoption: null | {session, credential}` (CD-3). Do not render `recorded_at` (the schema does not list it).
2. The CLI's live-adoption branch reads the seat view's session state (`cli/start_decision.go:72-74`); `seatSession` (`seats.go:190-201`) already returns an unseated session on the seat's recorded conversation, so a marked seat's view shows the hand session's state. Confirm with a test; change nothing if it holds.
3. `conversationHeld` (`resume.go:100`): a session named by any seat's mark holds C in **every** scope against a **fresh** join (`fresh != nil`), even when gone (finding 4). Today a gone holder blocks only its own scope. The hand provider's own continuity rejoin (`self` is the marked session) is never blocked. Keep it to a few lines: one scan of seats for a mark naming a session in `records`.
4. The mark stays out of `SeatApproval` (`seats.go:236-242`), wake (`wake/poller.go:45-48`) and readiness (`seat_evidence.go:247-259`). Change nothing there.

### T021 - The owning test: `TestSeatAdoptServer`

Create `internal/membership/seat_adopt_test.go` with `TestSeatAdoptServer`, the driver of vector `adopt-server`, one subtest per case name (`entryCase` pattern, `occupancy_test.go:143-148`). Each case names its risk in a comment. Use the existing fake credentials (`helpers_test.go:36-40`) to observe `ReplaceSession` calls.

| Case | Risk | Expect |
|---|---|---|
| `pending-away`, `pending-gone` | a hand provider asleep is cut off (FR-006 amendment) | no flag: mark `source`, `unchanged`, `provider_exit_unconfirmed`; `ReplaceSession` not called |
| `moved-away`, `moved-gone` | the flag does not move the credential | `moved`; old credential revoked; new hash indexed; session state, lease, incarnation unchanged |
| `live-recorded` | a live provider is disturbed (US2) | mark `source`, `session_live`, no swap; the session stays live |
| `live-flag-refused` | the flag bypasses a live lease | `session_live`, and no seat, mark or approval written |
| `wrong-role`, `already-seated`, `attended-taken`, `unknown-conversation` | another agent's or seat's session adopted (FR-002) | the R-5 code; store unchanged |
| `workspace-mismatch` | a seat starts in the wrong workspace (FR-003) | `workspace_mismatch`, `data.workspace_ref`, nothing written |
| `refused-writes-nothing` | a committing refusal persists a half-built seat (round-2 item 3) | an expired rule-retired session: `not_member`; no seat record exists afterwards |
| `replay-secret-free` | a receipt replays a secret or answers another session | replay returns the same data; no field equals any bearer or `bearer_sha256`; a different subject is refused |
| `seat-not-downgraded`, `other-candidate-refused` | double rotation (finding 4) | a repeat with the same candidate answers `moved` with no write; another candidate is `state_conflict` |
| `configure-pinned` | `seat.configure` replaces a marked seat's conversation | `state_conflict` |
| `removal-source`, `removal-seat-refused` | removal strands the only usable credential (KL-1) | `source`: seat retired, mark cleared; `seat`: `state_conflict`, command `agent-bus start --seat S` |
| `deferred-needs-source`, `deferred-workspace-recheck` | the deferred form moves a credential with no recorded adoption, or into a changed workspace (round-2 item 4) | no mark: `state_conflict`; changed reference: `workspace_mismatch`, hand credential still valid |
| `if-conversation` | a second operator profile's seat is overwritten (FR-009) | `if_conversation` ≠ stored: `state_conflict`, `conversation_changed`; null or equal: OK; with `expected_conversation`: `request_invalid` |
| `source-continuity-rejoin` (analyze fold, 2026-12-24) | the mark's hold (T020.3) blocks the live hand provider's own rejoin (FR-004; this would disturb a live provider) | mark `source`: the marked hand session's own continuity rejoin on C succeeds (`self` is never blocked), and its session and credential behave as before adoption |
| `not-operator` (analyze fold, 2026-12-24) | a non-operator caller adopts a session (FR-002, US3 scenario 2) | a valid session subject with a non-operator `Authorization`: `forbidden`; no seat, mark or approval written; `ReplaceSession` not called |

Plus, in `seats_test.go`, one test that a fresh join on C in another scope is refused while a gone session holds a mark (T020.3), and the attended-adoption path in `configureSeat` (agent-bus#330) still passes its existing tests unchanged (C-005).

Remove the "Expected red until WP04." marker for `adopt-server` once green.

## Test strategy

`TestSeatAdoptServer` owns every server adoption rule, at the membership layer. The API layer's subject rules stay owned by WP02's test; the client's handling of each reply is WP06's. Must-cover security cases: `live-flag-refused`, `replay-secret-free`, `other-candidate-refused`, `removal-seat-refused`, `refused-writes-nothing`. Estimate: about 235 non-test lines and about 530 test lines (research R-7: membership 225 + configure 25; tests 470 + 60).

## Definition of Done

- `seat.adopt` is routed, keyed, subject-checked, and does every check before its first write; the exit-proof table holds exactly.
- The mark is monotonic and pinned in `seat.configure` (conversation, project, role, removal), `if_conversation` works, and the fresh configure clears it.
- `conversationHeld` treats a marked session as holding C against fresh joins; wake, readiness and `SeatApproval` are untouched.
- `TestSeatAdoptServer` passes with every case above; its marker is removed; all gates pass; `membership` cap raised by the measured delta in the same commit; freeze pins regenerated for the slice-5 schemas.
- No file outside `owned_files` changed without an `add-history` rationale.

## Risks

- Writing before the last check (committing refusal) leaves a seat behind; `refused-writes-nothing` pins it.
- Echoing `bearer_sha256` would give the client a lookup key in a receipt; the reply uses only the tagged `candidate`.
- Blocking the hand provider's own continuity rejoin while `source` would disturb a live provider (FR-004). `conversationHeld` never blocks `self`.

## Reviewer guidance

- Security property (C-003): after the credential step, only the seat's launch profile holds a usable credential for that session, and nothing secret is ever returned, journaled, replayed or printed. Check: no reply, receipt or refusal field is a bearer or `bearer_sha256`; `ReplaceSession` is called only under the exit proof; the subject credential, not the operator's, is the one replaced.
- Check the exit-proof table cell by cell against the code.
- **Review bar:** Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.
- Review routing: Fable 5.2 builds; a different model (Opus) reviews, with the security lens named. Record the model in the review record.

## Lean delivery posture (quote verbatim to any test author or reviewer)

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

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Gates (CI-faithful; run every command under `nice -n 19`)

These mirror `.github/workflows/ci.yml` (the `test` job's steps at `:39-71`, the slice-1 vector job at `:129-157`, the hosted steps at `:360-394`, and the slice-4 job at `:409-424`). Run them from the lane worktree root.

```bash
export GOTOOLCHAIN=local PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH
test -z "$(gofmt -l .)"                                   # ci.yml:39
nice -n 19 go build ./...                                 # ci.yml:41
nice -n 19 go vet ./...                                   # ci.yml:42
GOOS=windows nice -n 19 go vet ./... && GOOS=darwin nice -n 19 go vet ./...   # CI's matrix builds both
nice -n 19 go test -count=1 <the packages this WP touches>   # targeted first, red-first
nice -n 19 go test ./...                                  # ci.yml:43, untagged
nice -n 19 go test -count=1 -tags hostedintegration ./internal/contract                 # ci.yml:45
nice -n 19 go test -tags contractclock ./internal/api ./internal/contracttest/clockwire  # ci.yml:50
nice -n 19 go test -count=1 -tags hostedintegration ./internal/api ./internal/cli ./internal/install ./internal/hostedtransport/... ./internal/membership   # ci.yml:394
nice -n 19 go test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate   # ci.yml:59
nice -n 19 go test -count=1 -run '^TestMoves$' ./internal/contracttest/gates             # ci.yml:409
for d in slice-1 slice-5 slice-6 slice-4 slice-4a; do nice -n 19 go run ./cmd/contract-test validate docs/design/$d-contracts || break; done   # ci.yml:63-71
```

**Vector gate**, whenever a schema, vector, catalogue entry, store shape or frozen shape changes (WP01, WP03, and any WP that removes a pending marker). `vectorgate` takes one contracts directory per run:

```bash
W=$(mktemp -d)
nice -n 19 go build -tags contractclock -o "$W/agent-bus" ./cmd/agent-bus                                  # ci.yml:135
nice -n 19 go build -o "$W/agent-bus-release" ./cmd/agent-bus                                               # ci.yml:362
nice -n 19 go build -tags hostedintegration,contractclock -o "$W/agent-bus-tagged" ./cmd/agent-bus          # ci.yml:373
nice -n 19 go test -c -tags hostedintegration,contractclock -o "$W/hosted-integration.test" ./cmd/agent-bus # ci.yml:371
for pin in 7e40c52ca0e811e298ecc13864478b6ed42851e0:format2 218db5506eb0c79b94e8ec4179a0628713f6fe15:format4; do  # FORMAT2_PIN, FORMAT4_PIN (ci.yml:12-14)
  mkdir "$W/${pin#*:}-src" && git archive "${pin%%:*}" | tar -x -C "$W/${pin#*:}-src"
  (cd "$W/${pin#*:}-src" && nice -n 19 go build -o "$W/agent-bus-${pin#*:}" ./cmd/agent-bus)
done
nice -n 19 go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus" --secondary-bin "$W/agent-bus-format2" \
  --secondary-format4-bin "$W/agent-bus-format4" --select all-ci --require-zero-gaps --vector-timeout 15m docs/design/slice-1-contracts
AGENT_BUS_4D_PRODUCT_BIN="$W/agent-bus-release" AGENT_BUS_4D_TEST_BIN="$W/hosted-integration.test" \
AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN="$W/agent-bus-tagged" AGENT_BUS_4D_CANDIDATE_BIN="$W/agent-bus" \
  nice -n 19 go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus" --secondary-bin "$W/agent-bus-format2" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps docs/design/slice-4-contracts
for d in slice-4a slice-5; do nice -n 19 go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus" \
  --secondary-bin "$W/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/$d-contracts || break; done
rm -rf "$W"
```

Each run must report `product failures (0)` and `harness gaps (0)`, except slice-4 cases whose `contract-tests.md` cell says "Expected red until WPnn." for a later WP. Report the counts. CI's slice-4 *base* gate (`ci.yml:412-416`) runs the pinned format-3 contracts and is not affected by this mission.

## Working rules (all WPs)

- **Tests red-first.** Write the owning test, watch it fail for the stated reason, then implement. Name the risk each test guards in a one-line comment.
- **Secrets.** No bearer, no SHA-256 of a bearer, and no source proof may reach a response, retry receipt, attempt record, journal, log, checkpoint, refusal data, test log line (`t.Log`, `t.Fatalf` with the value) or rendered output (C-003, NFR-001). Test fixtures that print a value print its name, never the value.
- **Out-of-map rule.** Stay inside `owned_files`. A file owned elsewhere gets only the smallest edit, recorded with `spec-kitty agent tasks add-history WP04 --note "<path and reason>"`.
- **Sanctioned shared edits** (no other WP owns these lines, so they need only the add-history note):
  - `internal/buildgate/gates_test.go`: raise the cap of a package this WP grew, **by exactly the measured delta**, with a reason comment naming this WP (`// seat-adoption WP04: measured +N for ...`), **in the same commit** as the growth (posture amendment). Measure with `nice -n 19 go test -count=1 -v -run TestSizeGate ./internal/buildgate`. The `contract` budget is exact: set it to the measured value whenever `internal/contract` or the embedded contracts change.
  - Generated pins: `internal/contracttest/gates/testdata/freeze-rows.txt` (`go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`) and `slice4b-contract-pins.txt` (`-run '^TestSlice4bContractPins$' -update-slice4b-pins`), regenerated, never hand-edited, whenever this WP changes a file a freeze row or pin covers.
  - `docs/design/slice-4-contracts/contract-tests.md`: remove only the "Expected red until WP04." sentences that name this WP, once the driver test passes.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **The format number is provisional** (lead ruling m-yx340ybl69mlptj1qt4co2ehx8): 8, or 9 if mission agent-bus#354 merges first. Code reads `storage.CurrentFormat`; never write the literal outside the places data-model.md lists under "Where the format number appears".
- **Integration check.** Every new function and seam must be reached from a live entry point (an op in `seatOps()`, a CLI command row, or `seat add`'s handler `seatAdd` in `internal/install/seatadd.go:68`). Code reachable only from tests is a review rejection. Name the entry point in the commit message.

## Branch Strategy

- **Planning base**: `feat/seat-adoption`. **Merge target**: `feat/seat-adoption`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP04 --agent claude --mission seat-adoption-01MAHM91`
