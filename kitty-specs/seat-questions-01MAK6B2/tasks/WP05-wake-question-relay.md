---
work_package_id: WP05
title: 'Wake: relay seat questions before and after enrolment'
dependencies: [WP02, WP03, WP04]
requirement_refs:
- FR-007
- NFR-004
- C-007
planning_base_branch: feat/seat-questions
merge_target_branch: feat/seat-questions
branch_strategy: Planning artifacts for this mission were generated on feat/seat-questions. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-questions unless the human explicitly redirects the landing branch.
subtasks: [T026, T027, T028, T029]
phase: Phase 3 - Wake
agent: claude
history:
- at: '2026-12-24T05:24:59Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent: [internal/wake/seat_questions.go, internal/wake/seat_questions_test.go]
execution_mode: code_change
model: fable
owned_files: [internal/wake/seat_questions.go, internal/wake/seat_questions_test.go, internal/wake/supervisor.go, internal/wake/supervisor_test.go, internal/buildgate/gates_test.go]
role: implementer
---
# Work Package Prompt: WP05 - Wake: relay seat questions

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-questions-01MAK6B2`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP05 --note "..."`.

---

## Objective

A seat's agent sees what it waits on, without any way to answer an operator question (FR-007, plan AD-10, research R-9, F7):
- **Before enrolment**: the join menu and the launch-bound continuity approval both show numbered choices, and every operator choice carries "The operator runs this with `!`.".
- **After enrolment**: the bound seat's questions are relayed with the same id, numbers, approvers and commands, and only when they change.

Read first:
- slice-4a `surfaces.md` (the D126 wording from WP01);
- `internal/wake/supervisor.go:274-330` (continuity), `430-680` (join and `joinMenu`) and `746-860` (`live`);
- `poller.go:15-60`;
- `mcp.go:76` (notify);
- `cli/client.go:56-140` (bearer selection).

## Security properties in this WP

- **S2**: the relay executes no choice and adds no tool. The agent's tool list is unchanged.
- The reader uses the **session** credential only: `Client.Call` with `Conversation: s.conversation`. It never uses the operator credential (F7).

## Subtasks

### T026 - Red tests first

- **`seat_questions_test.go`: `TestWakeSeatQuestionsBeforeAndAfterEnroll`**, the owner of `entry-wake-questions`. It has subtests `before` and `after`, named exactly as the vector cases, and uses the wake fakes (`fakes_test.go`).
  - **`before`**:
    - A pending join with `choice_required` notifies the numbered choices, with the `!` line under each operator choice.
    - A continuity resume waiting for approval does the same. Today it logs bare commands (`supervisor.go:316-324`).
  - **`after`**:
    - On a live seated binding with a pending question, the notification shows the same id, numbers, approvers and commands as the session's own `seat questions` read.
    - The fake records that the call carried the conversation and the session bearer.
    - After the fake answers the question, nothing more is relayed for it.
    - The reader starts before channel confirmation (it isn't behind the readiness gate) and stops when the binding's context ends.
    - The tool list is unchanged.
- **`supervisor_test.go`**: update only the existing pinned menu text that gains the `!` line.

### T027 - The `!` line and one renderer

- Factor the choice-line rendering of `joinMenu` (`supervisor.go:636-668`) into one function that takes number, label, approver and command. Under every `operator` choice it adds the line "The operator runs this with `!`.".
- Use that function in `joinMenu`, in the continuity approval branch (send it through `s.peer.notify` with the intent id, once per shown state, as `lastMenu` does), and in T028's relay.

### T028 - The per-binding questions reader (`seat_questions.go`)

- In `live`, when `session.Seat != nil`, start one worker beside the poller with `startWorker`, and stop it in the deferred loop. Don't start it inside the readiness worker.
- Each heartbeat (`s.currentTimers(timing).heartbeat`), the worker calls `s.client.Call(ctx, cli.Request{Operation: "seat.questions", Conversation: s.conversation, Query: {"seat": *session.Seat}})`.
- It renders every question as a title line (id, kind, prompt) followed by T027's choice lines, then notifies only when the rendered text differs from the last one sent.
- A session failure ends quietly. Transport errors are logged once per episode, as the poller does.

### T029 - Cap in the same commit

Raise the `wake` line by the measured delta (estimate +52), with the comment "seat-questions-01MAK6B2 WP05: measured +N (exact) for the seat questions relay".

## Test strategy

- The wake unit layer with fakes. No tmux is needed, so this passes on Windows, and slice 4a gets no new exclusion.
- `entry-wake-questions` turns green in this WP.

## Risks

- **A reader that outlives its binding** would read with a rotated credential. T026 pins the stop.
- **Operator credential use**: T026 asserts the session bearer.

## Reviewer guidance

- No new MCP tool. The reader uses the session bearer, and the notification fires only on change.

## Definition of Done

- T026 tests went red, then green, and `entry-wake-questions` passes on the slice-4a vectorgate.
- The cap is raised in the same commit.
- `gofmt` is empty, and `vet` and both test runs are clean.

## Branch Strategy

- **Planning base**: `feat/seat-questions`. **Merge target**: `feat/seat-questions`.
- Each execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with `spec-kitty agent action implement WP05 --agent claude --mission seat-questions-01MAK6B2`.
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
- **Out-of-map rule.** Stay inside `owned_files`. If you must touch another WP's file, make the smallest edit and record one line: `spec-kitty agent tasks add-history WP05 --note "<path and reason>"`.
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

