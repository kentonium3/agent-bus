---
work_package_id: WP05
title: Enrol menu with a vacant lead (IC-06)
dependencies:
- WP01
- WP04
requirement_refs:
- FR-007
- FR-008
- SC-003
planning_base_branch: feat/join-from-session
merge_target_branch: feat/join-from-session
branch_strategy: Planning artifacts for this mission were generated on feat/join-from-session. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/join-from-session unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-join-from-session-01MAMWND
base_commit: 059485177881ff0eeaed2d50e4d56f86913d9384
created_at: '2026-12-24T22:53:28.174176+00:00'
subtasks:
- T023
- T024
- T025
- T026
- T027
- T028
phase: Phase 2 - Launcher and menu
history:
- at: '2026-12-24T21:21:51Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/enroll
create_intent:
- internal/cli/enroll_menu_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/enroll.go
- internal/cli/enroll_request.go
- internal/cli/enroll_menu_test.go
- internal/cli/enroll_request_test.go
- internal/cli/enroll_recover_test.go
- internal/cli/enroll_retired_test.go
- internal/api/enroll_advance_acceptance_test.go
- internal/api/enroll_join_acceptance_test.go
- internal/api/enroll_recover_acceptance_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP05 - Enrol menu with a vacant lead

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Change `enroll advance`, client side only: label a project whose lead is vacant, put "Lead P (vacant)" first at the role step with no default, and hand back the `--role worker` command when the lead is held, but only for a fresh or demonstrably unscoped join. The server's join menu, its labels and the wake menu do not change.

This is plan package F. It runs after WP04 only because both raise the `cli` cap row, in that order; it needs WP01 for the vectors.

Read first:
- `kitty-specs/join-from-session-01MAMWND/contracts/enroll-menu-d133.md` (the rule; both boundary tables; the shortcut conditions).
- `kitty-specs/join-from-session-01MAMWND/research.md` R9; `kitty-specs/join-from-session-01MAMWND/data-model.md`, "Join menu".
- `internal/cli/enroll.go`: `EnrollAdvance` (how `known`, `started`, `remembered` and `flags` are built, and where `nameEnrollScope` runs) and `enrollMenu`.
- `internal/cli/enroll_request.go`: the remembered request, the cancel marker, `named_project` and `named_role`.
- `docs/design/slice-1-contracts/surfaces.md`, "Enrollment", as WP01 amended it.

Requirements: FR-007, FR-008; SC-003.

## Branch Strategy

- Planning/base branch: `feat/join-from-session`. Final merge target: `feat/join-from-session`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP05 --agent <name> --mission join-from-session-01MAMWND`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- Run no Spec Kitty command beyond what the WP lifecycle needs (claim, `mark-status`, move to `for_review`). Do not run tasks, analyze, accept, consolidate or any mission-level command.
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output. Do not work around it.
- Never push to `main`, never `git stash` (use `git show HEAD:path` or a scratch worktree for baselines).
- Questions for Kent go to the lead, never to Kent directly.

## Owned files (exact; disjoint from every other WP)

- `internal/cli/enroll.go`
- `internal/cli/enroll_request.go`
- `internal/cli/enroll_menu_test.go` (new)
- `internal/cli/enroll_request_test.go`, `enroll_recover_test.go`, `enroll_retired_test.go`
- `internal/api/enroll_advance_acceptance_test.go`, `enroll_join_acceptance_test.go`, `enroll_recover_acceptance_test.go`

Not yours: `internal/membership/*` and `internal/wake/*` (the server's menu and the wake menu stay as they are; their caps do not move), the vectors (WP01), the skill text (WP02).

If a test outside this list (for example in `internal/e2e` or `internal/wake`) calls `enroll advance` with no role on a fixture with a vacant lead and now stops at the role step, the fix is to name its role in that one call. That is a sanctioned out-of-map edit: make it, and name the file in the hand-off. If the vectors WP01 wrote are wrong against the contract, correcting the vector is also out-of-map: say exactly what changed and why.

## Tests this WP owns (from the plan's test budget)

| Test | Layer | Risk it guards | Red first? |
|---|---|---|---|
| `TestEnrollMenuLeadVacancy` (`internal/cli/enroll_menu_test.go`) | L1 | Lead offered while held, or a worker default while lead is vacant (FR-007, FR-008) | yes |
| The recovery row: a cancel marker that keeps `named_role` `lead`, lead held, worker open; expects no `--role worker` anywhere and a null `next_command` | L1 or the acceptance test, one place only | A returned worker command overwrites a role the operator authorised | **yes, it guards an authorisation** |
| Vectors `cl-enroll-lead-vacant`, `cl-enroll-lead-held`, `cl-enroll-boundary` (written by WP01; made green here) | L3 | Output drifts from the schema and from D133 | they are red on the base by design |

The recovery row is the nearest thing to a security case in this WP: taking a role the operator did not choose. Write it first and see it fail against a naive shortcut. Each test starts with a `// Risk:` comment. One owning test per behaviour: the unit test owns the menu rule; the Go acceptance tests are only updated, not extended.

## Posture (lean-delivery@1, quoted verbatim)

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

---

## Subtask T023 - `TestEnrollMenuLeadVacancy`, written first

**Purpose**: the two boundary tables of the contract as one table test on `enrollMenu` (or on the smallest function that holds the rule after your change).

**Rows**:
1. Project boundary, two projects, P's lead vacant: label `P (lead vacant)`, command `... --project P` with no role. The other project, lead held, worker open, shortcut applies: label is the bare name, command names `--role worker`. The server's wait choice is last.
2. Project boundary, lead held, shortcut does **not** apply: bare label, command without a role.
3. Project boundary, lead not published: bare label; no "lead vacant" note.
4. Role boundary, lead vacant, no role named, first call: choices are `Lead P (vacant)` with `... --project P --role lead`, then every other open role in the server's order with the server's label, then the wait choice. No default: nothing is selected and `next_command` is null.
5. Role boundary, lead held, first call: today's behaviour, worker by default (D107 unchanged).
6. Role boundary, lead held, join opened by attach, shortcut applies: no join is sent; `next_command` is the `--role worker` command when worker is open.
7. Role boundary, lead held, any other started join: no default, `next_command` null (D107's fallback).
8. A call that names a role: unchanged, whether or not lead is vacant.
9. A role the caller named is kept on every project command.
10. The recovery row (see the table above).

**Validation**:
- [ ] Rows 1, 4, 6 and 10 fail before the change; rows 5, 7 and 8 pass before and after.

## Subtask T024 - Project boundary: labels and commands

**Steps**:
1. Lead vacancy of P: the server's menu for this join holds a join choice for P's `lead` role. Read it from the parsed choices in `enrollMenu` (`scopes` already holds project and role per offer). Do not ask the server anything new and do not read `full_roles` to infer it.
2. Label: `P (lead vacant)` when vacant, else `P`.
3. Command: when the lead is held or not published, `worker` is open in P and the shortcut applies, the project command names `--role worker`. In every other case it is the bare `--project P` command, plus a role the caller named.
4. One choice per open project, in the server's order, then the server's wait choice. The de-duplication by command (`seen`) keeps working.

## Subtask T025 - Role boundary: order and the default

**Steps**:
1. With P's lead vacant and no role named: put the lead choice first with the label `Lead P (vacant)`; keep the other open roles in the server's order with the server's labels; then the wait choice.
2. With a vacant lead the first-call worker default does not apply. `defaultWorker` must not select worker in that case: the result stops at the role boundary with `next_command` null.
3. With the lead held or not published, a first call defaults to worker exactly as today.
4. With the lead held, a join that attach opened and that the shortcut covers: send no join; set `next_command` to the `--role worker` command when worker is open.
5. D107's guard stays: no join is sent by a command that does not name its role. The worker choice is always a command that names `--role worker`.
6. The response shape does not change: only labels, order, commands and `next_command` values. `enroll.advance.response.schema.json` is pinned; only WP01 edits it, and only its description, and this WP does not touch it (amended 2026-12-24, orchestrator ruling, 2026-12-24).

## Subtask T026 - The shortcut guard

**Purpose**: the bus picks worker for the caller only for a fresh or demonstrably unscoped join. This is the folded review finding 2.

**All of these must hold**:
- the run has no `--digest`;
- no remembered-request file and no cancel marker exists for the conversation;
- no project or role was ever named for it (`named_project` and `named_role` are empty), apart from a project named on this run;
- a known intent, if there is one, is the unscoped menu that attach's first join opened.

**Steps**:
1. Compute the condition in `EnrollAdvance` from state it already reads (`selectEnrollRequest`, `namedEnrollScope`, `state.Intent`, the options), **before** `nameEnrollScope` records this run's flags, or by comparing against what was read before it. Research R9 names the trap: the scope is recorded before the last-named-role guard runs, and a cancel marker keeps `named_role`.
2. Add to `enroll_request.go` only the small read you need (for example, whether a request file or a marker exists). Do not change the file format (`local.enroll-request` is a contract shape).
3. In every other case (a recovery, a digest retry, a remembered or conflicting scope) nothing is picked: the choices carry no added role and `next_command` is null.

**Validation**:
- [ ] Row 10 of the table test is green: no `--role worker` in any choice, `next_command` null.

## Subtask T027 - Go acceptance tests and the vectors

**Steps**:
1. `internal/api/enroll_advance_acceptance_test.go`: `a_lead_is_never_auto_selected` runs with a published, unheld lead and expects a worker acknowledgement. Under D133 that call stops at the role step. Update it to expect the new menu (lead first, no default); its risk stays: automatic enrollment never takes a privileged role. Update each other subtest the same way: name its role, or expect the new menu. Do not weaken an assertion to make it pass.
2. Do the same in `enroll_join_acceptance_test.go`, `enroll_recover_acceptance_test.go` and the three `internal/cli` enrol test files, only where they fail.
3. Run `<GO> test -p 16 ./...` early, to find callers outside the owned list (see "Owned files").
4. Build a `contractclock` binary and run the slice-1 vectors with the real-binary vectorgate, using the slice-1 command from `.github/workflows/ci.yml` or the project's CI-faithful recipe (ask the lead for its path if you do not have it; use `nice -n 19`). `cl-enroll-lead-vacant`, `cl-enroll-lead-held` and `cl-enroll-boundary` must be green. `cl-install-agents` is still red until WP06; name it as such in the hand-off, never as a pass.

## Subtask T028 - Cap and gates

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`. The gate counts non-test `.go` lines. `launcher` and `contract` must equal their cap exactly; every other package must not exceed its cap.

- Raise a cap only by the measured delta of this WP, in the same commit as the code, with a `// measured +N: <reason>` comment in the row's existing style.
- Never raise a cap ahead of its code, and never touch another package's row.
- The cap rows are the one file shared between work packages. It is not in this WP's `owned_files`; the edit to your own row is the sanctioned out-of-map edit. Record it in the hand-off with the measured count.
- This WP raises the `cli` row only, on top of WP04's value (plan estimate: about +40 for the labels, the order and the shortcut guard).
- `membership` (7228) and `wake` (3330) must not move: the change is client side.

## Freeze pins (the freeze-pin rule)

This WP is not expected to edit `freeze.md` or a pinned file. If it must, the rule is:

- After any `freeze.md` row change, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin (`internal/contracttest/gates/testdata/freeze-rows.txt`) in the same commit. Never hand-edit the pin.
- If a file pinned by the slice-4b pins changes (`internal/contracttest/gates/testdata/slice4b-contract-pins.txt` lists them), run `go test ./internal/contracttest/gates/ -run '^TestSlice4bContractPins$' -update-slice4b-pins` and commit the pin. `common.schema.json` is on that list and is not edited by this mission. `enroll.advance.response.schema.json` is on it too: only WP01 edits it, and only its description; the response shape is unchanged. WP01 regenerates the slice-4b pin for it, so that one moved line comes from WP01 and is not a finding here (amended 2026-12-24, orchestrator ruling, 2026-12-24).
- The pin diff must show only the rows this mission means to change. Any other moved line is a finding: stop and report it.

## Safety rules (every one applies)

- Never print the environment: no `env`, `printenv`, `set` or `os.Environ` dump, in a shell, a test log or a failure message. Check one named variable, set or not, and nothing more.
- Never read credential, bearer, token or stage files. Tests make their own sentinel values in a temporary directory.
- Installer and launcher tries happen only in a throwaway HOME, with scratch `AGENT_BUS_CLIENT_DIR`, `CLAUDE_CONFIG_DIR`, `ZDOTDIR` and rc files under that HOME. In Go tests use `t.TempDir()` and `t.Setenv` for every one of these, so no test can reach the real profile.
- No live host change. Never touch the real `~/.claude`, `~/.agents`, `~/.codex` or shell rc files, and never the live bus or its files.
- Cite issues as `agent-bus#N`, never as a bare number with a hash sign, in code, comments, commits and the hand-off.

## Gates before `for_review`

Run all of these in the lane worktree, and report each result in the hand-off. A gate you cannot run is named with the reason; it is never reported as passed.

Use this toolchain prefix for every Go command (shown once, as `<GO>`):

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local nice -n 19 go
```

1. `gofmt -l .` prints nothing. `<GO> vet ./internal/cli/ ./internal/api/` is clean.
2. Targeted tests of the touched packages: `<GO> test -p 16 -count=1 ./internal/cli/ ./internal/api/`.
3. Anything that counts the touched packages:
  - `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate` (the `cli` row equals its new cap; `membership` and `wake` unchanged)
  - `<GO> test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` (CI runs the api package with this tag)
  - `<GO> test -count=1 ./internal/contracttest/gates/` (no pin may move; the enrol schema is pinned)
  - The slice-1 real-binary vectorgate run of T027, with the three enrol vectors green
4. One untagged `<GO> test -p 16 ./...` over the whole module, green, before the WP is called verified.

Then commit (scoped `git add` of the files you changed; no `git add -A`), `spec-kitty agent tasks mark-status <T...> --status done --mission join-from-session-01MAMWND` for your subtasks, and move the WP to `for_review`.

## Definition of Done

- [ ] Project labels show a vacant lead; a held or unpublished lead carries no note.
- [ ] With a vacant lead the role step lists `Lead P (vacant)` first and nothing is defaulted.
- [ ] With the lead held, a first call defaults to worker as today; an attach-opened unscoped join gets the worker command as `next_command`; every other started join keeps D107's fallback.
- [ ] The recovery row is green: a remembered or named scope is never overwritten by a returned worker command.
- [ ] The three enrol vectors are green on a real binary.
- [ ] The `cli` cap is raised by the measured delta, with the comment, in the same commit. All gates above are green.

## Risks and reviewer guidance

- **Too broad a shortcut** is the main risk: it would join an agent as worker when the operator had authorised lead. Reviewers trace each of the four conditions to a line of code and to row 10.
- **Lead by default.** No path may select lead without an explicit `--role lead`. The lead choice is a command the operator picks; the skill tells the agent to ask first (WP02).
- **Server untouched.** A diff in `internal/membership` or `internal/wake` is a finding.
- **Known limit, no code**: two sessions pick a vacant lead at once; the second gets today's full-role answer and picks again.
- The wake channel's first menu still shows the server's labels (`Join P as lead`). That is accepted (research.md R9).
