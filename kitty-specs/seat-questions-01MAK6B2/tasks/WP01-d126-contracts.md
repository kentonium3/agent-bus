---
work_package_id: WP01
title: 'D126 contracts: amendment, vector flips, new cases, expectations and pins'
dependencies: []
requirement_refs:
- FR-010
- FR-006
- C-004
- C-006
- C-002
planning_base_branch: feat/seat-questions
merge_target_branch: feat/seat-questions
branch_strategy: Planning artifacts for this mission were generated on feat/seat-questions. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-questions unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-questions-01MAK6B2
base_commit: 1a7b2e61ba8eda4b8c23e6394edd34dd602452a8
created_at: '2026-12-24T05:36:15.913831+00:00'
subtasks: [T001, T002, T003, T004, T005, T006, T007]
phase: Phase 1 - Contracts first
agent: claude
history:
- at: '2026-12-24T05:24:59Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-4-contracts/
create_intent: []
execution_mode: code_change
model: fable
owned_files: [docs/design/slice-4-contracts/surfaces.md, docs/design/slice-4-contracts/contract-tests.md, docs/design/slice-4-contracts/README.md, docs/design/slice-4-contracts/schemas/http/seat.configure.request.schema.json, docs/design/slice-4-contracts/vectors/seat-entry.json, docs/design/slice-4-contracts/vectors/cli-start.json, docs/design/slice-4-contracts/vectors/hosted.json, docs/design/slice-4-contracts/vectors/seat-acceptance.json, docs/design/slice-4-contracts/vectors/seat-ready.json, docs/design/slice-4-contracts/vectors/seat.json, docs/design/slice-4-contracts/vectors/fixtures/seated.json, docs/design/slice-4a-contracts/surfaces.md, docs/design/slice-4a-contracts/contract-tests.md, docs/design/slice-4a-contracts/README.md, docs/design/slice-4a-contracts/vectors/seat-entry.json, docs/design/slice-1-contracts/freeze.md, internal/contracttest/gates/move_test.go, internal/contracttest/gates/active_ids_test.go, internal/contracttest/gates/testdata/slice4b-contract-pins.txt, internal/contracttest/gates/testdata/freeze-rows.txt, internal/contracttest/run/seat_entry.go]
role: implementer
---
# Work Package Prompt: WP01 - D126 contracts

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-questions-01MAK6B2`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP01 --note "..."`.

---

## Objective

Land every contract change of D126 before any code (charter P2, spec C-004, FR-010). After this WP:
- the gates are green;
- the five flipped vectors and the new cases are red, because nothing implements them yet;
- the operator `seat.status` and menu expectations that gain `questions` and `reach` are red until WP02.

That red is the intended contracts-first order. The mission's `tasks.md` records which WP turns each one green. No "Expected red until …" marker is written into any pinned file (research R-11, F9).

Read first:
- `contracts/contract-deltas.md` (QD-1 to QD-12, the exact edit list, and the D126 row draft);
- research R-2 to R-11 and R-14;
- data-model.md.

## Subtasks

### T001 - Slice-4 surfaces text

**Purpose**: write the amended contract prose so later WPs build against text, not plan notes.

Edit `docs/design/slice-4-contracts/surfaces.md`:
1. **CLI table (lines 283-292)**: add three rows.
   - `agent-bus seat list` → `seat.status` (menu), options `[--all]`;
   - `agent-bus seat questions` → `seat.questions`, options `--seat S [--conversation C]`;
   - `agent-bus seat attach` → none (local), options `--seat S`.
2. **"Read, reach and restart" (553-587)**: add a dated paragraph, "Amended 2026-12-24 (D126)", covering QD-2, QD-3 and QD-6 to QD-10:
   - **Ownership**: an intent appears only with a matching launch, or the own session's agent and conversation.
   - **Conditions**:
     - `late_launch` needs a missed deadline while the seat is unbound;
     - `session_lost` needs a bound session that is gone or retired, and its `since` is `lease_deadline` (or `retirement.at` for a deliberate retirement while live);
     - `uncertain` alone yields no seat-condition question.
   - **The D126 vacant-seat question**: id `<seat>:<retired session id>`; one operator choice, `agent-bus start --seat S --new`; a prompt that says the recorded conversation is replaced and the old one is not resumed.
   - **Choice format**: D107's. `agent` becomes `seat`, and "Wait" is dropped. agent-bus#257 is met by `command`, and no warning code is added. Replace line 571 ("WP10 reconciles …") with this.
   - **Remote reads**: `local` is added only to server-only choices. Machine-bound choices and reach stay labelled for the seat's machine.
   - **`late_launch` cause**: the server says unknown. Only a CLI on the seat's machine adds its journal's target and dispatch outcome.
   - **Count and reach**: only on operator status and menu reads. Hosted reach is an explicit `null`.
   - **`seat attach`**: thin, with its refusals (QD-10).
3. **"Restart a stopped seat (D121)" (494-502)**: add the QD-4 paragraph:
   - only a typed `--seat S --new`, captured at the CLI entry and consumed once;
   - the pre-write checks: machine, hold, prerequisites;
   - a plain start is unchanged;
   - **autostart must never use `--new` or set `replace_unknown_history`**.

**Validation**: `go run ./cmd/contract-test validate docs/design/slice-4-contracts` is clean.

### T002 - `seat.configure` request schema

Edit `docs/design/slice-4-contracts/schemas/http/seat.configure.request.schema.json`:
- Add `replace_unknown_history`: `{"type": "boolean", "description": "D126: the operator's explicit start --seat S --new on a vacant seat whose session is retired with no recorded cause. Accepted only for the operator, only with expected_conversation, in an exclusive branch."}`.
- Add `"dependentRequired": {"replace_unknown_history": ["expected_conversation"]}`.

Keep `additionalProperties: false`.

### T003 - Slice-4 vectors: flips and cases

In `docs/design/slice-4-contracts/vectors/seat-entry.json`:
- **Flip to `ci: true`**: `entry-questions` (456), `entry-list` (536), `entry-question-access` (1533) and `entry-question-busy` (1678). Set each note to `"D126."`, or to the case-runner sentence followed by "D126.".
- **`entry-questions` cases**:
  - `approval`: append "A same-reference intent of a different agent is not returned or counted." (F5)
  - `lost`: append "A live bound session with an inconclusive stop yields no question." (F6)
  - `remote`: base it on an approval question, and append "The seat-machine start choice has no local form." (F4)
  - add case **`unknown-history`**:
    - given: "Vacant seat whose session is retired with no recorded cause";
    - when: "Read questions";
    - expect: "One session_lost with id desk:<session id>; prompt says the recorded conversation is replaced and the old one is not resumed; one operator choice agent-bus start --seat desk --new".
- **`entry-list`**:
  - `phases` `when`: "Read status, list and list --all" (the status page is dropped, lead call);
  - `reach`: add "A hosted seat has reach null.".
- **`entry-mode`**: add case **`unknown-history-new`**:
  - given: "Vacant seat whose session is retired with no recorded cause";
  - when: "Run start --seat S --new; then start --project P --role R --new, off-machine and held variants";
  - expect: "The typed command records a fresh conversation on the same seat, enrols new and reports identity_resumed false. A menu-selected --new, an off-machine run, a held seat and a prerequisite failure each leave the recorded conversation unchanged."
- **`entry-restart`**: add case **`unknown-history-fence`**:
  - given: "Vacant seat, own session retired with no cause";
  - when: "seat.configure with replace_unknown_history";
  - expect: "Accepted for the operator. Refused not_fresh_eligible without the member, for a recorded cause, for a revoked base and with a live holder of the old conversation elsewhere; conversation_changed for a stale expected conversation; operator_stopped when held; a session bearer is refused."
- `entry-credential` stays `ci: false`.

**Note**: `entry-mode` and `entry-restart` are already active, so their new cases turn them red until WP04 and WP02. That is intended.

### T004 - Existing operator expectations and the `seated` fixture (F9)

**Purpose**: the runner compares whole JSON bodies (`internal/contracttest/match/body.go:140`). Every operator `seat.status` single-seat or menu expectation in an active vector must gain `questions` and `reach` exactly as WP02 will serve them.

**Steps**:
1. Enumerate. Measured 2026-12-24: 39 entry-member seat views (the review counted 38) in:
   - `cli-start.json` (5)
   - `hosted.json` (12)
   - `seat-acceptance.json` (14)
   - `seat-entry.json` (1)
   - `seat-ready.json` (3)
   - `seat.json` (4)
   - plus `vectors/fixtures/seated.json:541`

   For each view, decide whether it is an **operator `seat.status` or menu read**. Session reads, configure results and start results do **not** change (research R-4).
2. **List every view you update, one by one**, in this WP's history with `add-history`: file, vector id, step, and the `questions` and `reach` values. The lead requires the full list.
3. Set the values from the fixture's state, using data-model.md:
   - `questions`: an integer, usually 0;
   - `reach`: attach for a terminal seat with a live launch; the start command otherwise; the label form for alive attended; explicit `null` for hosted.

   Use the recorded operator profile prefix, which is empty for a null profile.
4. If a view's value can't be derived from the fixture without running code, mark it in your history note, and leave the WP02 implementer a one-line instruction in this WP's history.

**Validation**: `go run ./cmd/contract-test validate docs/design/slice-4-contracts` is clean (schema-valid bodies).

### T005 - Slice 4a

- `docs/design/slice-4a-contracts/vectors/seat-entry.json:42`: set `entry-wake-questions` to `ci: true`. Its `before` case names the continuity approval too: "A pending join or a continuity resume waiting for approval …" (F7).
- `contract-tests.md:4`: 41 vectors, 40 active, one parked (`entry-channel-boundary`). The row at line 91 gets its owner.
- `surfaces.md` 313-323: QD-11 wording. The `!` line goes under operator choices on the join menu and the continuity approval. One reader per seated binding uses the session credential.
- `README.md:14` says "All 36 vectors are active", which is stale. Correct it to the true counts.

### T006 - Freeze row, counts, owner and driver

- `docs/design/slice-1-contracts/freeze.md`: append the **D126** row from `contracts/contract-deltas.md` after D124 (line 367), with exactly four cells and no stray `|`. Do **not** edit D110.
- `docs/design/slice-4-contracts/contract-tests.md:4`: change 99 to 103 active cases.
  - The owner column for `entry-questions`, `entry-list`, `entry-question-access` and `entry-question-busy` becomes `seat-questions WP02/WP03/WP04` as applicable.
  - Add the three new cases under their vector rows.
- `docs/design/slice-4-contracts/README.md:15`: 103, naming D126.
- `internal/contracttest/run/seat_entry.go:35`: `"entry-questions": {"internal/api", "TestSeatQuestionsKindsAndAuthority"}` (QD-12, lead-approved). Add a comment: "D126: the remote case needs the CLI."

### T007 - Gates, then pins last

1. `internal/contracttest/gates/move_test.go:74-90`: remove `entry-questions`, `entry-list`, `entry-question-access` and `entry-question-busy` from `parkedSliceFourVectors`, and update its comment to D126.
2. `internal/contracttest/gates/active_ids_test.go:15-60`: move `entry-wake-questions` from `parkedIDs` to `wantIDs`, in sorted position. Add no exclusion.
3. **Only after every text edit above**, regenerate:
   - `nice -n 19 go test ./internal/contracttest/gates -run '^TestSlice4bContractPins$' -update-slice4b-pins`
   - `nice -n 19 go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`
4. Run `nice -n 19 go test -p 16 ./internal/contracttest/...`. `TestMoves`, `TestSlice4aActiveVectors`, `TestFreezeRows`, `TestSlice4bContractPins` and `TestSeatEntryContractCoverage` are green.

## Test strategy

The gates are this WP's tests. Vector behaviour is red by design. Run the CI-faithful vectorgate once for slice 4 and once for slice 4a. Record which failures are the expected reds (the five vectors, the new cases, and the T004 expectations). Any other failure is a WP01 bug.

## Risks

- **A missed operator expectation** stays red after WP02. T004's one-by-one list is the guard.
- **Pins regenerated before a final text edit** go stale. Regenerate last, and rerun the gates.

## Reviewer guidance

- The D126 row has four cells, sits after D124, and leaves D110 untouched.
- The vector text matches QD-1 to QD-12, and the Q5 conditions are in the `unknown-history-new` and `unknown-history-fence` text.
- T004's list is complete. Session reads were not changed.

## Definition of Done

- All T001–T007 edits are made. Contract validation is clean, and the gates are green.
- The pins and freeze rows are regenerated after the last edit.
- The T004 list is recorded in history.
- Vectors are red only for the cases listed under "Test strategy".

## Branch Strategy

- **Planning base**: `feat/seat-questions`. **Merge target**: `feat/seat-questions`.
- Each execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with `spec-kitty agent action implement WP01 --agent claude --mission seat-questions-01MAK6B2`.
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
- **Out-of-map rule.** Stay inside `owned_files`. If you must touch another WP's file, make the smallest edit and record one line: `spec-kitty agent tasks add-history WP01 --note "<path and reason>"`.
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
  - No Codex per-WP review for this WP; the post-merge Codex review (high) covers it.
  - Never use the same model on both sides. Record the reviewing model, effort and date in the review record.

