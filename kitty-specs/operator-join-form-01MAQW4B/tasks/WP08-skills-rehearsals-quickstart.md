---
work_package_id: WP08
title: Skill text, rehearsals, docs, caps and quickstart (IC-08)
dependencies:
- WP01
- WP02
- WP03
- WP04
- WP05
- WP06
- WP07
requirement_refs:
- FR-011
- FR-012
- SC-001
- SC-002
- SC-003
- SC-004
- C-001
- C-004
planning_base_branch: feat/operator-join-form
merge_target_branch: feat/operator-join-form
branch_strategy: Planning artifacts for this mission were generated on feat/operator-join-form. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/operator-join-form unless the human explicitly redirects the landing branch.
subtasks:
- T042
- T043
- T044
- T045
- T046
- T047
phase: Phase 4 - Integration
agent: claude
history:
- at: '2026-12-26T01:01:58Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/api/joinform_claude_acceptance_test.go
- internal/api/joinform_codex_acceptance_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/install/skills/agent-bus/shared.md
- internal/install/skills/agent-bus/claude.md
- internal/cli/agent_instructions_test.go
- internal/api/joinform_claude_acceptance_test.go
- internal/api/joinform_codex_acceptance_test.go
- README.md
- docs/concepts.md
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP08 - Skill text, rehearsals, docs, caps and quickstart

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

> **Task-time rulings (plan.md, "Task-time rulings" T-1..T-14) govern this prompt where they differ.**

## Objective

Close the mission on the integrated branch:
- The shared and Claude skill texts tell the model to call `join_form` when the operator invokes agent-bus, and never before. They also tell it to relay the result and never to choose (D9, D11, FR-001, FR-002, FR-009).
- Two end-to-end rehearsals prove the Claude and the Codex paths reach their ready states through the form, with nothing joined on cancel, decline or no form (FR-006, SC-001 to SC-003).
- README and `docs/concepts.md` state the FR-012 limit.
- Every size cap is re-measured. The full CI-faithful gate set and every vector set are green.
- The operator gets a scratch-profile checklist. The lean audit, the PR report and the pre-merge review brief are written.

This WP adds no product Go code. If a rehearsal finds a product defect, stop and report it to the lead with the failing test. Do not fix the product here: the fix belongs to the WP that owns the file.

## Context

Read first, in this order:
- `kitty-specs/operator-join-form-01MAQW4B/plan.md`: "Agent-facing steps (Directive 6)", D9, D10, D11, the "Round-2 folds" section (which governs where it differs), "Test budget" (the two e2e rows) and IC-08.
- `kitty-specs/operator-join-form-01MAQW4B/spec.md`: FR-001 to FR-012, SC-001 to SC-004, C-001, C-004 and C-005.
- `kitty-specs/operator-join-form-01MAQW4B/contracts/join-form-tool.md` and `contracts/join-outcome-codes.md`.
- `kitty-specs/operator-join-form-01MAQW4B/quickstart.md` (the operator checks; this WP turns it into a checklist and does not edit it).
- `kitty-specs/operator-join-form-01MAQW4B/research.md` R3, R5 and R8 (the checks only the operator can run).
- The hand-offs of WP01 to WP07. They record the frozen names this WP relies on: the `codex_config.case` values, the reason names and any known limits.

Requirements: FR-011, FR-012, SC-001, SC-002, SC-003, SC-004, C-001, C-004. Skill side of FR-001, FR-002, FR-005, FR-008 and FR-009.

## Branch Strategy

- Planning/base branch: `feat/operator-join-form`. Final merge target: `feat/operator-join-form`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP08 --agent <name> --mission operator-join-form-01MAQW4B`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- Run no Spec Kitty command beyond what the WP lifecycle needs (claim, `mark-status`, move to `for_review`). Do not run tasks, analyze, accept, consolidate or any mission-level command.
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output. Do not work around it.
- Never push to `main`, never `git stash`. Questions for Kent go to the lead, never to Kent directly.
- Real-client checks (T047) are the operator's, on the operator's machine. You prepare them and never run a real provider against a real profile yourself.

## Owned files (exact; disjoint from every other WP)

- `internal/install/skills/agent-bus/shared.md`, `internal/install/skills/agent-bus/claude.md`
- `internal/cli/agent_instructions_test.go`
- `internal/api/joinform_claude_acceptance_test.go` (new), `internal/api/joinform_codex_acceptance_test.go` (new)
- `README.md`, `docs/concepts.md`
- `internal/buildgate/gates_test.go` (the cap rows; every earlier WP raised its own row as a sanctioned edit, and this WP only re-measures)

Read-only here: `internal/install/skills/agent-bus/codex.md` (WP07), every product file, and the attach acceptance harness in `internal/api/attach_acceptance_test.go` and `attach_wait_acceptance_test.go`. Reuse the harness and do not edit it. If it lacks a hook you need, write a small helper in your own new test file.

## Tests this WP owns (plan "Test budget")

| Test | Layer | Risk it guards |
| --- | --- | --- |
| `TestAgentInstructions*` (new wording assertions in `agent_instructions_test.go`) | cli | The skill tells the model to pick, numbers a status line, or calls the form before invocation (FR-002, FR-009, D11) |
| `TestJoinFormClaudeRehearsal` | e2e (api) | The Claude path does not reach ready through the form, or something is offered before the call (FR-006, SC-003, FR-011) |
| `TestJoinFormCodexRehearsal` | e2e (api) | The Codex path does not reach a bound session in a split XDG profile, or cancel, decline or no form joins anything (FR-006, SC-001, SC-002, R2-5) |
| `wait_for_join_test.go`, unchanged | wake | Something is offered or joined before `/agent-bus` (FR-011; run, not edited) |

The rehearsals do not repeat the outcome table of WP05 or the identity table of WP06. They prove the whole path once per provider.

> **Sanctioned out-of-map edit (analysis I9):** WP07 may update the Codex rows of `internal/cli/agent_instructions_test.go` (owned here) when it changes `codex.md`, with a one-line rationale in its commit. WP08 keeps ownership and reconciles the file.

## Subtask T042 - Skill text: shared.md and claude.md

**Purpose**: the skill says exactly the steps of the plan's "Agent-facing steps" table, and nothing that lets the model choose.

**Steps**:
1. Write the wording assertions first, in `internal/cli/agent_instructions_test.go`, and see them fail on the base:
   - Replace `TestAgentInstructionsNumberedExchange` (`:227`). It asserts the old six-step numbered exchange ("Show `data.choices` as a numbered list", "Wait for the operator to pick a number", and so on). Its replacement asserts the new rule: call `join_form` with no arguments when the operator invokes agent-bus, and never before; relay the code, message and next step; never choose a project or role, and never name a conversation.
   - Replace `TestAgentInstructionsAskBeforeLead` (`:204`). Its phrases ("When lead is offered, ask the operator first", "While it is vacant the bus asks") describe the menu that the form replaces. The new assertion: picking lead in the form is the operator's approval, and the skill asks no second question (FR-005). Keep the count check that no source says "defaults to worker" without its condition, if any such sentence survives for the join-by-command path (FR-010).
   - Add an assertion for each of these: on `join_not_accepting`, relay every row of `data.pairs` (R2-new3); if the `join_form` tool is not available, tell the operator to start the session with `agent-bus claude` and join nothing (D9); at boundary `acknowledgement`, read the quoted instructions, then call `join_acknowledge` with the digest the result names.
   - Each test keeps a `// Risk:` comment naming what it guards.
2. `shared.md`, section "Conversation and enrolment", subsection "Numbered choices": replace it with a short "Joining with the form" subsection. Write the steps as numbered instructions to the model, not as a menu to show:
   1. When the operator invokes agent-bus, call `join_form` with no arguments. Never call it at any other time.
   2. The operator answers the form; you cannot see or answer it. Relay the result's code, message and next step.
   3. On `join_not_accepting`, relay every row of `data.pairs` with its reason, in order.
   4. At boundary `acknowledgement`, read the quoted instructions, then call `join_acknowledge` with the digest the result names.
   5. Follow your provider section for the last step.
   Status text is never numbered as a choice (FR-009).
3. In the same section, keep the join-by-command text that scripted and attended seats rely on (FR-010), but make it apply only when the operator gave a project or a role. Remove "Take lead only when the operator tells you to. When lead is offered, ask the operator first." The form is now the approval (ruling 5). Keep `--role lead` for an operator who names lead on the command line.
4. `claude.md`: add "Claude: joining" with two rules. If the `join_form` tool is not listed, this session has no bus server: tell the operator to start it with `agent-bus claude`, and join nothing (D9, spec US2 scenario 3). After `join_acknowledge`, answer the wake-confirm prompt as the existing "Claude: attach channel" text says.
5. Name no admin command or setting anywhere (P18). `TestEverydaySurfacesNameNoAdminCommandOrSetting` in `internal/wake/surface_test.go` and `TestSkillSignalGuidance` read these files.
6. Codex: `codex.md` is WP07's and says `$agent-bus`. Read it and check that `shared.md` does not contradict it. On a contradiction, report it to the lead; do not edit `codex.md`.

**Files**: `shared.md` (about -15/+15 lines), `claude.md` (+5), `agent_instructions_test.go` (two tests replaced, two or three added).

**Validation**:
- [ ] The new assertions fail on the base and pass after the edit; the hand-off names the failing phrases.
- [ ] `TestAgentInstructionCommandsParse` and `TestSkillRender` still pass. Every remaining `agent-bus ...` example parses.
- [ ] `go test ./internal/wake/ -run 'TestEverydaySurfaces|TestSkillSignalGuidance'` is green.

## Subtask T043 - e2e rehearsal, Claude

**Purpose**: one test proves the Claude path from a bare `attach --wait-for-join` session to ready through the form (FR-006, SC-003). It also proves nothing is offered before the call (FR-011, paired on the same fixture).

**Steps**:
1. New file `internal/api/joinform_claude_acceptance_test.go`, `TestJoinFormClaudeRehearsal`. Build the fixture with the existing harness: `newAttachAcceptanceWithTimeout` (`attach_acceptance_test.go:227`) and `startAttach` (`:595`). Use the `until` and `valid` helpers that `attach_wait_acceptance_test.go` adds. It must have real server handlers, a real client and a running attach.
2. Write a scripted MCP client over the attach process's stdio:
   - `initialize` declaring `capabilities.elicitation.form`, then `notifications/initialized`.
   - Before any call, read the output for a bounded time and assert that no join is offered or started: no intent exists for the conversation and no channel notification names a choice (FR-011).
   - `tools/call join_form` with `{}`. Answer the server's `elicitation/create` with `{action: "accept", content: {scope: <the const of the chosen pair>}}`. Assert that the request lists only accepting pairs and that its message names the not-accepting ones.
   - Read the `join_form` result. At boundary `acknowledgement`, call `join_acknowledge` with the result's digest.
   - Answer the wake-confirm prompt exactly as the skill says. Assert that the session is ready (`wake status` shows ready) and is in the chosen project and role.
3. Second case, same file: one project with one open role still elicits, and nothing joins before submit (SC-003, FR-003). Cancel the form (`action: "cancel"`). Assert `join_cancelled`, no intent and no session. Then call `join_form` again and assert that the form appears again (NFR-002 at the e2e layer, one run only).
4. Every wait is bounded by the harness budget, with no unbounded loop. No failure message prints a value the fixture has not checked for secrets (follow `noSecret` in the harness).
5. Run with the tags the attach acceptance files use. If they need `-tags hostedintegration,contractclock`, run both tags together.

**Validation**:
- [ ] The test passes on the integrated branch and fails on the base, where the `join_form` tool is unknown.
- [ ] `go test -count=3` of this test is green (no ordering flake).

## Subtask T044 - e2e rehearsal, Codex (split XDG profile)

(Analysis I6, T-10.) The rehearsal also records the Codex-mode server's working directory as seen by enrolment, and asserts that an unmapped directory returns the `workspace` boundary as operator work, with no model step.

**Purpose**: one test proves the Codex path end to end: installer entry, then `attach --provider codex`, joined, acknowledged, and one bound `message_read` (FR-006, SC-001). It runs in a split XDG profile with a different default profile present, so the server opens the profile that was installed (R2-5). The no-join cases are covered once at this layer (SC-002).

**Steps**:
1. New file `internal/api/joinform_codex_acceptance_test.go`, `TestJoinFormCodexRehearsal`.
2. Pin the profile first, as WP07's T035 does: `t.Setenv` for `HOME`, `USERPROFILE` and `CODEX_HOME`, all under `t.TempDir()`. Set `XDG_CONFIG_HOME` and `XDG_STATE_HOME` to two separate directories under the same temp root. Create a second, different default client profile under `HOME`, so a server that ignores the entry's env opens the wrong one. Assert that the resolved Codex home and `HOME` both lie under `t.TempDir()` before anything runs.
3. Run `install configure --agents codex` against the fixture bus. Read the written `config.toml` and take `command`, `args` and the `env` table from the `[mcp_servers.agent-bus]` entry.
4. Start `attach --provider codex` with exactly that command and args. Its environment is PATH, HOME and only the variables the entry's `env` names, to mirror Codex's filtered environment (R5). No other variable from the test process reaches it.
5. Scripted client: `initialize` with the form capability. Call `join_form` with `_meta.threadId` set to a UUID-shaped example value, and accept a listed pair. Call `join_acknowledge` with the digest and the same thread id. Assert boundary `hand_polling`. Then call `message_read` with the same thread id and assert it succeeds as the bound session.
6. No-join cases on fresh conversations, one row each: `cancel`; `decline`; and an `initialize` that declares no form capability. Each gives its own code (`join_cancelled`, `join_declined`, `join_form_unavailable`), with no intent and no session, and the next `join_form` (with the capability) shows the form (SC-002, NFR-002).
7. Assert that no `example-` value from a legacy entry appears in any output. Use none here: WP07 owns the legacy case. This test only checks that its own fixture's env values are not printed.

**Validation**:
- [ ] Green on the integrated branch. On a branch without WP06, the test fails at the attach start (unknown `--provider`).
- [ ] With the entry's env removed in a local experiment (not committed), the server opens the other default profile and the test fails. Record this check in the hand-off as evidence for R2-5.

## Subtask T045 - README and docs/concepts.md: the FR-012 limit

**Steps**:
1. `docs/concepts.md`, section "Joining" (`:29`): boundary 1 now reads that the operator picks the project and role in a form the bus's own server shows (MCP elicitation). The model only triggers it. Add one paragraph that states the limit plainly (FR-012, C-005): the form prevents accidents and is not a security boundary. A model with a shell can still run the join command or drive the server itself, and a Claude Code `Elicitation` hook can answer a form with no form shown.
2. `README.md`, "Known limitations" (`:85`): one bullet with the same limit, in the project's shorthand. Add one bullet each for any known limit WP01 to WP07 recorded in their hand-offs as user-facing. Write `agent-bus#N` for any issue.
3. Name no admin setting in the concepts text.

**Validation**:
- [ ] `go test ./internal/contracttest/gates/ -run TestLinks` and any README link check stay green.
- [ ] The two texts agree with the surfaces text WP01 wrote.

## Subtask T046 - Caps re-measured, full gate set, every vector set

**Steps**:
1. Caps: measure every row in `internal/buildgate/gates_test.go` on the integrated branch with `<GO> test -count=1 -v -run TestSizeGate ./internal/buildgate`. Raised rows (tasks.md "Order of shared cap rows"): `contract` (exact, WP01), `wake` (WP01, WP03, WP04, WP05, WP06), `cli` (WP01, WP02, WP04), `membership` and `api` (WP02), `install` (WP07). Where the integrated count differs from the sum of the recorded deltas, set the row to the measured count. Use a comment in the row's style ("merge of WP0x lanes: measured N, exact"). Never raise a row above its measured count.
2. Full CI-faithful gate set, by `/home/kgale/agent-bus-go/ci-faithful/ci-faithful-gates.md`. Re-read `.github/workflows/ci.yml` on your tree for the pins first.
   - Export the commit under test with `git archive`; never gate a worktree under edit.
   - Use the pinned `go1.27.4` toolchain with `GOTOOLCHAIN=local`, `nice -n 19` and `-p 16`.
   - Build the secondary binaries from their pins and the `contractclock` candidate.
   - Run the slice-1, slice-4a, slice-5 and slice-4 vectorgate commands, including the slice-4 base check.
   - Run the Go test steps that the recipe's extraction script lists from `ci.yml`.
   - Run `-tags hostedintegration,contractclock` together wherever a job uses both.
3. The standard is zero product failures in every slice. A failure is never a "baseline". If one appears, run the same recipe on the mission's main base (`git merge-base <tree> origin/main`) to find where it came from, and report it to the lead with the failing step.
4. Windows: `GOOS=windows <GO> vet` for `./internal/wake/... ./internal/cli/... ./internal/install/...`. Name the CI Windows test job as not run locally.

**Validation**:
- [ ] Every cap row equals or exceeds its measured count, and exact rows equal it; each changed row has its reason.
- [ ] The hand-off lists each slice's result in the recipe's form (passed N, product failures 0, harness gaps 0).

## Subtask T047 - Operator checklist, lean audit, PR report, pre-merge review brief

**Steps**:
1. **Operator checklist.** `quickstart.md` is under `kitty-specs/` and is NOT edited by this code WP. If a step there is wrong against the built product, write the amendment in the hand-off for the lead. Prepare the checklist as text in the hand-off, from quickstart steps 1 to 7:
   - Full paths only, never `~`. Use the scratch profile under `<SCRATCH>` with every variable set in front of each command, as quickstart lists, including the split XDG profile.
   - Codex is named by the full real binary path, `/home/kgale/.codex/packages/app-server-daemon/current/bin/codex`, because the dotfiles shim refuses scratch homes (exit 69).
   - The operator also confirms these, which no test can:
     - Claude's real auto-mode check allows the `join_form` call.
     - The real models call the step and wait for it.
     - The form renders a titled `oneOf` select while the server negotiates protocol `2025-06-18` (WP03 note).
     - `approval_mode = "approve"` written as a TOML table in `config.toml` removes the Codex approval prompt (R8 tested only the `-c` form).
     - `agent-bus attach` itself runs under real Codex (R3 ran only a probe script).
     - The Codex server's working directory, and that an unmapped one comes back as operator work (R8).
   - Give the operator a place to record each result. The lead relays the results; you never run a real provider against a real profile.
2. **Lean audit** (posture rule 6): list any machinery added by this mission that no test covers or that normal use does not reach, and propose cuts. Record each overrun against the plan's size estimates and test budget, with its reason.
3. **PR report**: the WP list with what each delivered, the requirement coverage (tasks.md table) with the owning test for each risk, the cap rows and their final counts, the gate results, the known limits, and the operator checks still open.
4. **Pre-merge review brief** (lead condition, 2026-12-26; must be explicit). Draft the brief the lead sends to the pre-merge review: reviewer-renata plus Codex at high effort, read-only, sandboxed, with "do not edit any files". If Codex is rate-limited, the cross-vendor fallback applies: a different-model Claude reviewer, recorded as such. The brief must state, in its first section:
   - The post-plan round-2 folds (plan.md "Round-2 folds": R2-3a, R2-5, R2-6, R2-8, R2-new1, R2-new2, R2-new3 and R2-new4) were folded without a third review round and were never re-reviewed. The reviewers review them first, against the merged code.
   - The identity and credential properties to check:
     - WP05: no scoped advance before an accepted listed pair; the commit point under the join lock; `join_acknowledge` checks project, role, intent and digest.
     - WP06: the conversation comes only from `_meta.threadId`, and a missing or changed id is refused before any credential lookup; no Claude channel command reaches a Codex session.
     - WP07: no legacy env value, path or token path in output or tests; the backup is mode 0600; the file outside the entry is unchanged byte for byte; no test can reach a real Codex home.
   - The review posture block below, quoted verbatim (posture rule 5), and the review bar line.

**Validation**:
- [ ] The brief's first section names the never-re-reviewed round-2 folds by id.
- [ ] The checklist has no `~` and no real-profile path except the Codex binary.

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`; the gate counts non-test `.go` lines. This WP owns the file and adds no product code, so it moves a row only to the measured count of the integrated branch (T046), with the reason in the same commit. A cap is raised only by the measured delta. Never raise a row ahead of its code, and never above its measured count.

## Freeze pins

No `freeze.md` row changes in this WP. If you find one is needed, stop and tell the lead. If a freeze.md row does change, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin (`internal/contracttest/gates/testdata/freeze-rows.txt`) in the same commit.

## Safety rules (every one applies)

- Never print the environment: no `env`, `printenv`, `set` or `os.Environ` dump, in a shell, a test log or a failure message. Check one named variable, set or not, and nothing more.
- Never read credential, bearer, token or stage files. Tests make their own sentinel values in a temporary directory.
- Every test pins `HOME`, `USERPROFILE`, `CODEX_HOME`, `AGENT_BUS_CLIENT_DIR`, `XDG_CONFIG_HOME`, `XDG_STATE_HOME` and `CLAUDE_CONFIG_DIR` under `t.TempDir()` with `t.Setenv`. No test reaches the real profile, `~/.claude`, `~/.agents`, `~/.codex` or `~/.codex-work`.
- No live host change, never the live bus or its files (C-004). Scratch checks on the operator's machine use full paths, never `~`.
- Cite issues as `agent-bus#N`, never as a bare number with a hash sign, in code, comments, commits, the hand-off and the PR report.
- Load, stress and vectorgate runs use `nice -n 19` and `-p 16`: the host carries the live bus. Every wait loop is bounded.

## Gates before `for_review`

Run all of these in the lane worktree and report each result. A gate you cannot run is named with the reason; it is never reported as passed. `<GO>` is:

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local nice -n 19 go
```

1. `gofmt -l .` prints nothing. `<GO> vet ./...` is clean, and `GOOS=windows <GO> vet ./internal/wake/... ./internal/cli/... ./internal/install/...` is clean.
2. Targeted tests:
   - `<GO> test -p 16 -count=1 ./internal/cli/ -run 'TestAgentInstruction|TestWaitWording'`
   - `<GO> test -p 16 -count=1 ./internal/install/ -run TestSkillRender`
   - `<GO> test -p 16 -count=1 ./internal/wake/ -run 'TestEverydaySurfaces|TestSkillSignalGuidance|TestWaitForJoin'`
   - `<GO> test -p 16 -count=1 ./internal/api/ -run 'TestJoinFormClaudeRehearsal|TestJoinFormCodexRehearsal'`, and with `-tags hostedintegration,contractclock` together if the attach acceptance files carry those tags.
3. Anything that counts the touched files: `<GO> test -count=1 ./internal/contracttest/gates/`, `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`, and the full CI-faithful set of T046.
4. One untagged `<GO> test -p 16 ./...` over the whole module, green, before the WP is called verified.

Then commit (scoped `git add` of the files you changed; never `git add -A`), run `spec-kitty agent tasks mark-status T042 T043 T044 T045 T046 T047 --status done --mission operator-join-form-01MAQW4B`, and move the WP to `for_review`.

## Definition of Done

- [ ] `shared.md` and `claude.md` say: call `join_form` on invocation and never before; relay; on `join_not_accepting`, relay every `data.pairs` row; at acknowledgement, call `join_acknowledge` with the digest; without the tool, start with `agent-bus claude`; never choose. The new assertions failed first and now pass.
- [ ] The obsolete numbered-exchange and ask-before-lead assertions are replaced; no skill source numbers a status line or names an admin setting.
- [ ] `TestJoinFormClaudeRehearsal` and `TestJoinFormCodexRehearsal` pass; the Codex one runs in a split XDG profile with a different default profile present; cancel, decline and no capability join nothing.
- [ ] README and `docs/concepts.md` state the FR-012 limit.
- [ ] Every cap row is re-measured; a cap is raised only by the measured delta, with the reason, in the same commit.
- [ ] `gofmt -l .` clean; `go vet` clean, and `GOOS=windows go vet` clean for `./internal/wake/...`, `./internal/cli/...` and `./internal/install/...`.
- [ ] Targeted tests green with their tags (`-tags hostedintegration,contractclock` together where combined-tag files exist), and one untagged `go test ./...` green.
- [ ] The full CI-faithful set shows zero product failures in every slice.
- [ ] Run `TestFreezeRows -update-freeze-rows` and commit the pin if a freeze.md row changes (none expected).
- [ ] The hand-off holds the operator checklist, the lean audit, the PR report and the pre-merge review brief. The brief states that the round-2 folds were never re-reviewed.
- [ ] `mark-status` recorded for T042 to T047.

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

- **Skill drift.** The skill must not keep a sentence that lets the model pick. Reviewers read `shared.md` end to end for "choose", "pick" and "numbered" in join context.
- **Real profile.** A rehearsal that resolves a Codex home or `HOME` outside `t.TempDir()` is a blocker, whatever else passes.
- **Filtered environment.** The Codex rehearsal must start the server with only the variables the entry names. A test that passes because it inherits the test process's environment proves nothing about R2-5.
- **Product fixes.** A product change in this WP is a finding. A defect the rehearsals find goes back to its owning WP.
- **Never re-reviewed.** The round-2 folds reach review for the first time at the pre-merge review. A brief that does not say so is incomplete (lead condition).
- **Known limit candidates** (one line each, no test): a client that renders titled `oneOf` only at protocol `2025-11-25`; an `Elicitation` hook answering for the operator (FR-012 states it).
