---
work_package_id: WP03
title: 'CLI: seat questions, seat list, dispatch and the typed --seat S --new capture'
dependencies: [WP02]
requirement_refs:
- FR-001
- FR-003
- FR-004
- FR-005
- C-007
planning_base_branch: feat/seat-questions
merge_target_branch: feat/seat-questions
branch_strategy: Planning artifacts for this mission were generated on feat/seat-questions. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-questions unless the human explicitly redirects the landing branch.
subtasks: [T015, T016, T017, T018, T019, T020]
phase: Phase 3 - CLI
agent: claude
history:
- at: '2026-12-24T05:24:59Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent: [internal/cli/seat_questions.go, internal/cli/seat_questions_test.go, internal/cli/seat_list.go, internal/cli/seat_list_test.go, internal/api/seat_questions_test.go]
execution_mode: code_change
model: fable
owned_files: [internal/cli/render.go, internal/cli/seat_questions.go, internal/cli/seat_questions_test.go, internal/cli/seat_list.go, internal/cli/seat_list_test.go, internal/cli/seat.go, internal/cli/commands.go, internal/cli/help.go, internal/api/seat_questions_test.go, internal/buildgate/gates_test.go]
role: implementer
---
# Work Package Prompt: WP03 - CLI: seat questions, seat list, dispatch and the typed capture

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-questions-01MAK6B2`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP03 --note "..."`.

---

## Objective

This WP delivers the real CLI entry points (F11):
- `agent-bus seat questions --seat S [--conversation C]`;
- `agent-bus seat list [--all]`;
- numbered plain output, with local forms for portable choices only and the late-launch journal sentence;
- a dispatch hook that WP04's `seat attach` fills;
- the typed `start --seat S --new` capture that WP04 consumes (F1).

Read first:
- research R-3, R-5, R-6 (client: the capture), R-7, R-8 (dispatch), R-11;
- data-model.md;
- `internal/cli/render.go:30-112, 240-282`;
- `commands.go:65-175`;
- `seat.go`;
- `client.go:56-140`;
- `seat_evidence.go:13-23, 95-130`;
- `operator_profile.go`.

## Security properties in this WP

- **S4 (part)**: the capture fires only when **both** `--seat` and `--new` were typed on `agent-bus start`. A menu-selected seat, `freshStart`'s internal `new: true`, and attempt recovery never set it. No user can type the private option.
- **S2**: a questions read executes no choice.

## Subtasks

### T015 - Red tests first

- **`internal/api/seat_questions_test.go`: `TestSeatQuestionsKindsAndAuthority`**, the owner of `entry-questions` (QD-12).
  - It runs the real service and the CLI client in process, like `internal/api/*_acceptance_test.go`.
  - It has one subtest per vector case, named exactly as the cases: `approval`, `workspace`, `late`, `lost`, `remote`, `unknown-history`. `checkHostedTest` requires one passing subtest per case.
  - It reads `AGENT_BUS_SEAT_CASES` when set (see `internal/membership/seat_restart_test.go`'s `entryCase` pattern).
  - The `approval` case sends the session bearer to the operator route over HTTP and expects `forbidden`. The CLI path's `credential_missing` is known limit KL-3.
  - The `remote` case: the seat-machine `start` choice has no `local` form, and the approval choice's `local` form uses the reader's profile and machine.
- **`internal/cli/seat_list_test.go`: `TestSeatListAndStatusPhases`**, the owner of `entry-list`.
  - Subtests `phases`, `reach` and `attach`, in process. `attach` stays red until WP04.
  - It checks: a retired seat only with `--all`; every row's `questions` equals the length of its own `seat questions` read; the reach shapes, including hosted `null`; and a session credential refused `forbidden`.
- **Capture test** (`seat_questions_test.go` or a render test): through the normal CLI entry, with argv:
  - `start --seat S --new` sets the private option to `S`;
  - `start --project P --role R --new` (menu) does not;
  - a typed `--option-name` for the private key is a usage error.

### T016 - Command definitions, classes and help

- `seat.go`: add `define("seat.questions", get, sessionOrOperatorBearer, 200, false, "seat:SEAT [conversation:C]", "")`.
- Add `seat.list` and `seat.attach` as local commands with no method: `"[all]"` and `"seat:SEAT"`. Follow how other local commands are defined. Check `controller.status` and `status.line` for the pattern.
- Add a result shape for `seat.questions`.
- `commands.go` classes: add `seat.questions seat.list seat.attach` to `operator`.
- `help.go`: one line each.

### T017 - Dispatch in `render.go`

- In the local-handler map (`LocalHandlers`, `render.go:248-282`):
  - `"seat.list"` goes to the WP03 handler;
  - `"seat.attach"` goes through a package hook `var seatAttachHandler Handler`. When the hook is nil, the command answers `contract.ErrNotBuilt`. WP04 sets the hook from `seat_attach.go`.
- In the method dispatch (`render.go:100-111`), route `seat.questions` to the WP03 client function, the same way `seat.status` routes to `reconcileSeat`.
- **Typed capture** (F1): at the typed `seat.start` dispatch (`render.go:102-104`), before `client.seatWrite`, set `w.Options[explicitNewOption] = w.Options["seat"]` when `inv.values["seat"] != nil && inv.values["new"] != nil`. Declare `explicitNewOption` beside `decidedOption`, with a value no parser can produce.

### T018 - `seat questions`

- Call `seat.questions`, with the conversation when one is given, so the session bearer is used.
- **Remote read**: when `cfg.Machine != question.seat machine`, add `local` only to portable choices (`project configure --approve-intent`, `--approve-workspace`). `local` has `runs_on` = `cfg.Machine`, and the prefix comes from the CLI's own profile, empty for the default profile.
- **Journal sentence**: for `late_launch` when `cfg.Machine` is the seat's machine:
  - lock the journal with `lockLaunchWithin(L, time.Second)`, read it with `readDispatchJournal`, then unlock;
  - append "On this machine the launch journal records a tmux target: yes|no; dispatch: completed|abandoned|none.";
  - never probe, and never mention consent.
- **Plain output** (no `--json`): for each question, print its id, kind and prompt, then each choice as `N. Label (approver)` followed by the command. Under an operator choice, print "Runs on <machine>". JSON passes the envelope through unchanged.

### T019 - `seat list`

- Read `seat.status` with `menu=true`, plus `all=true` when `--all` is given, as the operator.
- Return `{"seats": [...]}` with every row's required members. Plain output is one line per seat: id, phase, `session_state`, `questions` and the reach command or label.
- A session credential gets `forbidden` from the server's menu rule.

### T020 - Cap in the same commit

Measure the `cli` package (`internal/cli` plus `cmd/agent-bus`), and raise the `cli` line in `internal/buildgate/gates_test.go` by the measured delta (estimate +134). Use the comment "seat-questions-01MAK6B2 WP03: measured +N (exact) for seat questions, seat list and dispatch".

## Test strategy

- The `internal/api` owner test is the layer for `entry-questions`.
- The `internal/cli` list test is the layer for `entry-list`.
- `entry-questions` turns green in this WP, along with `entry-list` `phases` and `reach`.

## Risks

- **The capture firing for a menu-selected seat** (F1): T015 pins both paths.
- **An unbuilt attach**: it must answer `ErrNotBuilt`, never fall through to transport.

## Reviewer guidance

- Remote `local` forms appear only on portable choices.
- The capture is the only place the private option is set.

## Definition of Done

- T015 tests went red, then green. `entry-questions` passes, and so do `entry-list` `phases` and `reach`.
- The cap is raised in the same commit.
- `gofmt` is empty, and `vet` and both test runs are clean, apart from the reds `tasks.md` assigns to later WPs.

## Branch Strategy

- **Planning base**: `feat/seat-questions`. **Merge target**: `feat/seat-questions`.
- Each execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with `spec-kitty agent action implement WP03 --agent claude --mission seat-questions-01MAK6B2`.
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
- **Out-of-map rule.** Stay inside `owned_files`. If you must touch another WP's file, make the smallest edit and record one line: `spec-kitty agent tasks add-history WP03 --note "<path and reason>"`.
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
  - **Codex** (gpt-6.2-astra) also reviews this WP at **medium** effort, because it holds the S4 typed-entry capture.
  - Never use the same model on both sides. Record the reviewing model, effort and date in the review record.

