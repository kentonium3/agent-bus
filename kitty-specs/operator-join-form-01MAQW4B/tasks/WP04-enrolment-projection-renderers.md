---
work_package_id: WP04
title: Enrolment projection and renderers (IC-04)
dependencies:
- WP01
- WP02
- WP03
requirement_refs:
- FR-003
- FR-009
- FR-010
planning_base_branch: feat/operator-join-form
merge_target_branch: feat/operator-join-form
branch_strategy: Planning artifacts for this mission were generated on feat/operator-join-form. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/operator-join-form unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-operator-join-form-01MAQW4B
base_commit: 7da0a45bfdfb6c69e5495e8b95a70d34c87f2ca1
created_at: '2026-12-26T04:20:45.166652+00:00'
subtasks:
- T018
- T019
- T020
- T021
- T022
- T023
phase: Phase 3 - Projection, join tools, Codex mode
agent: claude
history:
- at: '2026-12-26T01:01:58Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/enroll.go
- internal/cli/enroll_menu_test.go
- internal/api/enroll_advance_acceptance_test.go
- internal/wake/seat_questions.go
- internal/wake/seat_questions_test.go
- internal/wake/supervisor.go
- internal/wake/supervisor_test.go
- docs/design/slice-1-contracts/vectors/cli-local.json
- docs/design/slice-1-contracts/vectors/cli-join.json
- docs/design/slice-1-contracts/vectors/enroll-lead.json
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP04 - Enrolment projection and renderers

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

> **Task-time rulings (plan.md, "Task-time rulings" T-1..T-14) govern this prompt where they differ.**

## Objective

Change the client-side `enroll advance` projection and the three text renderers, and nothing on the server:
- **D4.** A fresh, wholly unscoped `enroll advance` (no `--project`, no `--role`, no `--digest`, no remembered request) stops at the project boundary with `choice_required` even when only one project is open. Today's single-project auto-pick ends for that run only.
- **D5.** In the `enroll advance` projection only, command-less waits ("Wait to be assigned", "Wait for approval") move out of `data.choices` into `data.waits` (`[{message}]`, the shape WP01 froze). `renderEnroll`, wake `choiceLines` and wake `joinMenu` number only entries that carry a command, print waits as plain status lines, and drop the `(agent)` and `(operator)` tags (agent-bus#430 items 1 and 2).
- **FR-010.** Every explicit command keeps its outcome: role-only, a remembered scope, `--digest` continuations, retries, `--project --role`, and the project-only conditional worker default (D107, D133).

Read first, in this order:
- `kitty-specs/operator-join-form-01MAQW4B/plan.md`: D4, D5, the "Test budget" rows for FR-009 and D4/FR-010, IC-04, and "Round-2 folds" (none amends D4 or D5, but check).
- `kitty-specs/operator-join-form-01MAQW4B/spec.md`: FR-003, FR-009, FR-010, SC-004.
- `kitty-specs/operator-join-form-01MAQW4B/data-model.md`, section "Enroll response change".
- `kitty-specs/operator-join-form-01MAQW4B/research.md` R6 (the auto-pick and the numbered waits).
- WP01's frozen `docs/design/slice-1-contracts/schemas/cli/enroll.advance.response.schema.json` (`data.waits`) and the `surfaces.md` enrolment text WP01 wrote for D4 and D5. Your code must match them; if they disagree with this prompt, they win and you tell the lead.

Requirements: FR-003 (CLI side), FR-009, FR-010.

## Context

- WP05's `join_form` drives the scoped advance (`--project P --role R`) and consumes `data.choices` and the boundaries. It depends on this WP, so the projection must be settled here.
- The server's join menu (`internal/membership/choices.go:42`, `joinMenu`) is unchanged: it still returns the wait entry in `choices`. The client moves it. The supervisor's all-full detection (`internal/wake/supervisor.go`, the `len(joined.Choices) == 1 && joined.Choices[0].Command == nil` title test inside `joinMenu`) reads the server's choices and is unchanged.
- The skill text (`internal/install/skills/agent-bus/shared.md`) and `internal/cli/agent_instructions_test.go`, which still describe the numbered exchange, are WP08's. Do not edit them here.
- The `cli-join-menu-verbatim` vector in `cli-join.json` pins the server's menu verbatim. It does not change. Change only vector steps whose argv is `enroll advance`.

## Branch Strategy

- Planning/base branch: `feat/operator-join-form`. Final merge target: `feat/operator-join-form`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP04 --agent <name> --mission operator-join-form-01MAQW4B`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- Run no Spec Kitty command beyond what the WP lifecycle needs (claim, `mark-status`, move to `for_review`).
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output. Do not work around it.
- Never push to `main`, never `git stash`. Questions for Kent go to the lead, never to Kent directly.

## Owned files (exact; disjoint from every other WP)

- `internal/cli/enroll.go`
- `internal/cli/enroll_menu_test.go`
- `internal/api/enroll_advance_acceptance_test.go` (only assertions D4 or D5 breaks)
- `internal/wake/seat_questions.go`, `internal/wake/seat_questions_test.go`
- `internal/wake/supervisor.go` (`joinMenu` only), `internal/wake/supervisor_test.go`
- `docs/design/slice-1-contracts/vectors/cli-local.json`, `cli-join.json`, `enroll-lead.json` (only `enroll advance` steps)

Sanctioned out-of-map edits, each recorded in the hand-off with a one-line reason:
- your own `cli` and `wake` rows in `internal/buildgate/gates_test.go` (owned by WP08);
- a row of `docs/design/slice-1-contracts/contract-tests.md` (owned by WP02), only if its text names the old auto-pick or numbered waits;
- a row in `internal/contracttest/gates/testdata/frozen-vector-ids.txt` (owned by WP02), only if you add a vector id. Changing an existing vector needs no row.

## Tests this WP owns (plan "Test budget")

| Test | Layer | Risk it guards |
| --- | --- | --- |
| `TestEnrollMenuLeadVacancy`, amended | cli | The auto-pick survives for a fresh unscoped run, or an explicit command changes its outcome (D4, FR-003, FR-010) |
| `renderEnroll` golden (new case in `enroll_menu_test.go`) | cli | A status line is numbered as a choice, or an internal tag is shown (FR-009) |
| `choiceLines` and `joinMenu` goldens (`seat_questions_test.go`, `supervisor_test.go`) | wake | The same, in the wake channel (FR-009) |
| Changed `enroll advance` vector steps | L3 | The real binary's enrol output drifts from the frozen schema |

One owning test per behaviour. The API acceptance file is not an owning layer here: amend only what D4 or D5 breaks.

## Subtask T018 - Amended `TestEnrollMenuLeadVacancy`, written first

**Purpose**: state D4 and D5 in the owning test before the code, and see it fail.

**Steps**:
1. In `internal/cli/enroll_menu_test.go`, `TestEnrollMenuLeadVacancy` (`:44`) drives `enrollMenu` directly with `first` (the `defaultWorker` argument) and `shortcut`. D4 is decided by the caller at `enroll.go:387-388` (`first := opts["digest"] == "" && !known`) together with what was requested, so add the D4 rows in the second table (the one with `attach`, `file`, `digest`, `project`), which runs the whole command:
   - "D4 fresh unscoped, one project": one open project, no `--project`, no `--role`, no digest, no remembered request -> code `choice_required`, boundary `project`, the project listed, `next_command` null. Today this auto-picks (`enroll.go:677-683`, `if project == "" && len(projects) == 1`). This row must fail on the base.
   - One row each that must stay as today: role-only (`--role worker`), a remembered request, a `--digest` run, `--project p --role worker`, and `--project p` alone with the lead held (the D107/D133 conditional worker default). Name the risk on each.
2. Add D5 assertions to the first table's expectations: `wait` must no longer appear in `choices`; instead `data.waits` holds `{"message": "Wait to be assigned"}` (use the exact text the server menu sends; read `internal/membership/choices.go:13,15`). Update `menuShown` so it reports waits separately and the existing rows keep their meaning.
3. Add a `renderEnroll` golden (new test `TestRenderEnrollStatusLines` in the same file): a reply with two choices that carry a command, one operator-only choice, one wait and one full role. The expected text numbers only the two command entries, prints the wait and the full role as unnumbered status lines, shows no `(agent)` or `(operator)` tag, and keeps "The operator runs this with `!`." after the operator-only command.
4. Run the file on the base: the D4 row, the D5 assertions and the golden fail; every unchanged row passes. Record the failing names for the hand-off.

**Files**: `internal/cli/enroll_menu_test.go` (~80 lines added or changed).

**Validation**:
- [ ] Each new row carries a `// Risk:` comment naming FR-003, FR-009 or FR-010.
- [ ] The failures on the base are only the D4 row, the D5 assertions and the golden.

## Subtask T019 - D4: the fresh, wholly unscoped run asks

**Purpose**: end the single-project auto-pick for exactly one kind of run.

**Steps**:
1. In `enrollMenu` (`internal/cli/enroll.go:643`), the auto-pick is at `:677-683`: with `requested.Project == ""` and one project in `projects`, `project` is set to it and the boundary becomes `role`.
2. The condition belongs to the caller, because only `enrollAdvance` knows whether the run is wholly unscoped: neither `--project` nor `--role` was given on this run, no `--digest`, and no remembered request or named scope from an earlier run (`known` and the saved request file read before `:387`). Pass that as one boolean (for example `ask`) into `enrollMenu`, or compute it next to `first`. Keep the signature change small and update every caller.
3. When it holds, skip the auto-pick: boundary `project`, the project choice listed with its command (including `--role worker` when the D133 shortcut applies, as today), `next_command` null, and the result code `choice_required`, as a multi-project fresh run returns today.
   - Note (2026-12-26, post-merge Codex review): the result code named here is not what the contract or the code gives. The frozen CLI code table gives `ok` for a reached boundary, and the merged CLI returns `ok` at the `project` boundary with no auto-pick. That behaviour is correct; read `ok` for `choice_required` in this step.
4. Do not touch the D133 shortcut rules, the vacant-lead labels or the `--role` handling. A run that named `--project` still gets the D107/D133 conditional worker default.

**Files**: `internal/cli/enroll.go` (~10 lines).

**Validation**:
- [ ] The D4 row passes; every unchanged row of both tables still passes.
- [ ] `go test ./internal/cli/ -run 'TestEnroll'` is green.

**Edge cases**:
- A retry of a fresh unscoped run after a lost reply must reach the same boundary, not a different one: the retry has no remembered scope either, so it asks again. If the attempt recovery path supplies a scope, it is no longer wholly unscoped and keeps today's behaviour.

## Subtask T020 - D5: waits leave `data.choices`

**Purpose**: the `enroll advance` result stops presenting a status as a choice.

**Steps**:
1. Add `Waits []enrollWait \`json:"waits"\`` to `enrollData` (`enroll.go:78`), with `enrollWait{Message string \`json:"message"\`}`. Match WP01's schema exactly: if it marks `waits` required, always send it (empty array, never null); if optional, follow its presence rule.
2. In `enrollMenu`, the command-less agent entries are collected into `waits` (`:651-656`) and appended to `data.Choices` at the end (`data.Choices, data.FullRoles = append(append(above, data.Choices...), waits...), &full`). Put them in `data.Waits` instead, as `{message: label}`.
3. Check every other place that builds `enrollData.Choices` (approval, workspace, offer, acknowledgement boundaries): any command-less entry there moves too. An entry with a command stays in `choices`.
4. Leave `data.full_roles` as it is: it is not a choice, and WP01 did not move it.
5. The server's `choices` and the wake menu inputs are unchanged. Do not touch `internal/membership`.

**Files**: `internal/cli/enroll.go` (~15 lines).

**Validation**:
- [ ] The D5 assertions of T018 pass.
- [ ] `go run ./cmd/contract-test validate docs/design/slice-1-contracts` is green.
- [ ] The CLI shape tests (`go test ./internal/cli/ -run 'TestShapes'`) are green.

## Subtask T021 - Renderers: number only commands, no tags

**Purpose**: FR-009 in all three text surfaces.

**Steps**:
1. `renderEnroll` (`internal/cli/enroll.go:741`) prints every choice as `Label (Approver)[: command]` and every full role as `Message (Approver): command`. Change it to:
   - number the choices that carry a command, `1.`, `2.`, ..., in order, with the command after the label;
   - after an operator-only command, the line "The operator runs this with `!`." (same text as wake `choiceLines`);
   - print each wait in `data.waits`, then each full role, as an unnumbered status line with no tag; a full role keeps its command on the next line when it has one.
2. `choiceLines` (`internal/wake/seat_questions.go:15`) prints `N. Label (approver)`. Drop the tag. Its callers number choices: change `joinMenu` (`internal/wake/supervisor.go:648`) and `relayQuestions` so a choice without a command is printed as a status line, unnumbered, and the numbers count only command entries. Keep the "The operator runs this with `!`." line for operator commands.
3. `joinMenu` builds `shown`, the dedup key that decides whether the notification is sent again. Its text will change; that is fine, but it must be identical for two identical menus and must still change when a choice, its command or the intent state changes. Keep the full role holder count out of it (FR-011 comment).
4. Do not change the titles, the all-full title test, or `isJoinMenu`.
5. Golden tests: one `choiceLines` case and one `joinMenu` case with a wait and an operator command, in the owned test files. Update existing wake assertions that expected the tag, each with a `// Risk:` comment.

**Files**: `internal/cli/enroll.go` (~15 lines), `internal/wake/seat_questions.go` (~5), `internal/wake/supervisor.go` (~10), the two wake test files.

**Validation**:
- [ ] The `renderEnroll` golden and both wake goldens pass.
- [ ] `go test ./internal/wake/` is green, including `TestWakeSeatQuestionsBeforeAndAfterEnroll` and the `wait_for_join_test.go` tests unchanged (FR-011).
- [ ] `TestEverydaySurfacesNameNoAdminCommandOrSetting` is green.

## Subtask T022 - Enrol vectors, fail-first on the base

**Purpose**: the real binary's `enroll advance` output matches D4 and D5.

**Steps**:
1. Find every vector step whose argv is `enroll advance` in `cli-local.json` (`cl-enroll-boundary`, `:2294`), `cli-join.json` (`cli-enroll-keeps-requested-role`, `:318`, and any other enrol step) and `enroll-lead.json` (`cl-enroll-lead-vacant` `:9`, `cl-enroll-lead-held` `:549`).
2. For each step, decide what changes:
   - D5: a "Wait to be assigned" entry in an enrol step's `choices` moves to `waits` (`:370`, `:458`, `:527`, `:679` in `enroll-lead.json`; `:435`, `:499` in `cli-join.json` if those steps are enrol steps, not `session join`).
   - D4: a step that runs a fresh unscoped advance against one open project now stops at the project boundary with `choice_required`. Where a later step relied on the auto-pick, add `--project` to its argv rather than adding a step, and say so in the step's `note`.
3. Leave `cli-join-menu-verbatim` and every `session join` step untouched: they pin the server's menu.
4. **Fail-first**: build a `contractclock` binary from your WP base (`go build -tags contractclock -o <scratch>/agent-bus ./cmd/agent-bus`) and run the slice-1 vectorgate command from `.github/workflows/ci.yml` (the slice-1 job). Each changed step must fail on the base, and only at the D4 or D5 assertion. Then rebuild from your branch: all green. Save both step lists for the hand-off.
5. If a row of `contract-tests.md` names the auto-pick or the wait as a choice, amend it (sanctioned out-of-map edit).

**Files**: the three vector files.

**Validation**:
- [ ] `go run ./cmd/contract-test validate docs/design/slice-1-contracts` is green.
- [ ] `TestFrozenVectorIDs` is green (no id changed).
- [ ] The hand-off lists each changed step, its fail on the base and its pass on the branch.

**Edge cases**:
- Paths and platform members differ by OS: assert only what is the same on Linux, macOS and Windows.

## Subtask T023 - `cli` and `wake` caps and gates

Raise your rows after WP02 (`cli`) and WP03 (`wake`) have raised theirs, which your dependencies guarantee. Expected deltas: `cli` about +30, `wake` about +10. Measure; do not use the estimate.

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`; the gate counts non-test `.go` lines.
- Raise a cap only by the measured delta of this WP, in the same commit as the code, with a `// <WP>: measured +N (old -> new, exact) for <reason>` comment in the row's existing style.
- Never raise a cap ahead of its code, and never touch another package's row.
- The file is owned by WP08; your own row is the sanctioned out-of-map edit. Record it in the hand-off with the measured count.

## Freeze pins

No `freeze.md` row changes in this WP. If you find you need one, stop and tell the lead. If a freeze.md row does change, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin in the same commit. `enroll.advance.response.schema.json` is slice-4b pinned and is WP01's: do not edit it.

## Safety rules (every one applies)

- Never print the environment: no `env`, `printenv`, `set` or `os.Environ` dump, in a shell, a test log or a failure message. Check one named variable, set or not, and nothing more.
- Never read credential, bearer, token or stage files. Tests make their own sentinel values in a temporary directory.
- Tests use `t.TempDir()` and `t.Setenv` for `HOME`, `AGENT_BUS_CLIENT_DIR`, `XDG_CONFIG_HOME` and `XDG_STATE_HOME`, so no test reaches the real profile.
- No live host change, never the live bus or its files, never the real `~/.claude`, `~/.agents` or `~/.codex`.
- Cite issues as `agent-bus#N`, never as a bare number with a hash sign, in code, comments, commits and the hand-off.
- Load, stress and vectorgate runs use `nice -n 19` and `-p 16`: the host carries the live bus.

## Gates before `for_review`

Run all of these in the lane worktree and report each result. A gate you cannot run is named with the reason; it is never reported as passed. `<GO>` is:

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local nice -n 19 go
```

1. `gofmt -l .` prints nothing. `<GO> vet ./internal/cli/... ./internal/wake/... ./internal/api/...` is clean, and `GOOS=windows <GO> vet ./internal/cli/... ./internal/wake/...` is clean.
2. Targeted tests: `<GO> test -p 16 -count=1 ./internal/cli/ ./internal/wake/`, and `<GO> test -p 16 -count=1 ./internal/api/` plus `<GO> test -p 16 -count=1 -tags hostedintegration,contractclock ./internal/api/` (the combined-tag files read the enrol projection).
3. Anything that counts the touched code:
   - `go run ./cmd/contract-test validate docs/design/slice-1-contracts`
   - `<GO> test -count=1 ./internal/contracttest/gates/`
   - `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`
   - the slice-1 vectorgate run on a `contractclock` build of your branch (T022)
4. One untagged `<GO> test -p 16 ./...` over the whole module, green, before the WP is called verified.

Then commit (scoped `git add` of the files you changed; never `git add -A`), run `spec-kitty agent tasks mark-status T018 T019 T020 T021 T022 T023 --status done --mission operator-join-form-01MAQW4B`, and move the WP to `for_review`.

## Definition of Done

- [ ] A fresh, wholly unscoped `enroll advance` with one open project returns `choice_required` at the project boundary (D4, FR-003); the row failed on the base.
- [ ] Role-only, remembered, `--digest`, retry, `--project --role` and `--project`-only runs keep their outcomes (FR-010), each with a row in `TestEnrollMenuLeadVacancy`.
- [ ] `data.choices` holds only entries with a command; waits are in `data.waits` as frozen by WP01 (D5).
- [ ] `renderEnroll`, `choiceLines` and `joinMenu` number only command entries, show waits as status lines, show no `(agent)` or `(operator)` tag, and keep "The operator runs this with `!`." (FR-009); the three goldens pass.
- [ ] The server's menu, the supervisor's all-full detection and `cli-join-menu-verbatim` are unchanged.
- [ ] Changed enrol vector steps failed on the base and pass on the branch; the evidence is in the hand-off.
- [ ] `gofmt -l .` clean; `go vet` and `GOOS=windows go vet` clean for `./internal/cli/...` and `./internal/wake/...`.
- [ ] Targeted tests green with their tags (`-tags hostedintegration,contractclock` together for `internal/api`), and one untagged `go test ./...` green.
- [ ] The `cli` and `wake` caps are raised only by the measured delta, with the reason, in the same commit as the code.
- [ ] Run `TestFreezeRows -update-freeze-rows` and commit the pin if a freeze.md row changes (none expected).
- [ ] `mark-status` recorded for T018 to T023.

## Review posture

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

Review bar: Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.

## Risks and reviewer guidance

- **Scope of D4.** Reviewers check that only the wholly unscoped run changes. A role-only run, a remembered scope or a digest continuation that now asks is a regression of FR-010 and breaks scripted seats.
- **Server untouched.** No file under `internal/membership` changes, and the wake all-full title test still reads the server's `choices`.
- **Dedup key.** `joinMenu`'s `shown` must change exactly when the menu does. A key that changes on every poll re-sends the notification each time.
- **Operator instruction kept.** Dropping the `(operator)` tag must not drop "The operator runs this with `!`.": that is the only text that stops a model running an operator-only command.
- **Vectors.** Only `enroll advance` steps change. A diff in `cli-join-menu-verbatim` or a `session join` step is a finding.
- **Skill text.** `shared.md` still describes a numbered exchange until WP08. That mismatch is expected in this WP and is not a finding here.
- **Known limit candidates** (one line each, no test): a third-party client that parsed the tags from `renderEnroll` text; text output is not a contract.
