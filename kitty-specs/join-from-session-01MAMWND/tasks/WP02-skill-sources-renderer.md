---
work_package_id: WP02
title: Skill sources and renderer (IC-02)
dependencies: []
requirement_refs:
- FR-001
- FR-009
- NFR-002
- C-003
planning_base_branch: feat/join-from-session
merge_target_branch: feat/join-from-session
branch_strategy: Planning artifacts for this mission were generated on feat/join-from-session. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/join-from-session unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-join-from-session-01MAMWND
base_commit: 6d9bade62ea495b5fdad1371a5143fde30d887be
created_at: '2026-12-24T21:41:08.931642+00:00'
subtasks:
- T007
- T008
- T009
- T010
- T011
phase: Phase 1 - Contracts and foundations
history:
- at: '2026-12-24T21:21:51Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/skills
create_intent:
- internal/install/skills.go
- internal/install/skills_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/install/skills.go
- internal/install/skills_test.go
- internal/install/skills/agent-bus/shared.md
- internal/install/skills/agent-bus/claude.md
- internal/install/skills/agent-bus/codex.md
- internal/cli/agent_instructions_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP02 - Skill sources and renderer

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Embed the three skill sources in the binary and render one `SKILL.md` per provider, with D91's order and byte-stable output. Add the skill text this mission needs: the numbered exchange (D3), ask before taking lead (D1), and where the conversation reference and the origin come from.

Read first:
- `kitty-specs/join-from-session-01MAMWND/contracts/enroll-menu-d133.md`, section "Skill text".
- `kitty-specs/join-from-session-01MAMWND/contracts/install-configure-agents.md`, "Rendered bytes".
- `kitty-specs/join-from-session-01MAMWND/data-model.md`, "Skill sources" and "Rendered skill".
- `kitty-specs/join-from-session-01MAMWND/plan.md` IC-02; `kitty-specs/join-from-session-01MAMWND/research.md` R7, R8, R9.
- The three sources in `internal/install/skills/agent-bus/`, and `internal/wake/surface_test.go` (the skill-text guard, which reads `../install/skills`).

Requirements: FR-001, FR-009, NFR-002, C-003; decisions D1 and D3.

## Branch Strategy

- Planning/base branch: `feat/join-from-session`. Final merge target: `feat/join-from-session`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP02 --agent <name> --mission join-from-session-01MAMWND`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- Run no Spec Kitty command beyond what the WP lifecycle needs (claim, `mark-status`, move to `for_review`). Do not run tasks, analyze, accept, consolidate or any mission-level command.
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output. Do not work around it.
- Never push to `main`, never `git stash` (use `git show HEAD:path` or a scratch worktree for baselines).
- Questions for Kent go to the lead, never to Kent directly.

## Owned files (exact; disjoint from every other WP)

- `internal/install/skills.go` (new)
- `internal/install/skills_test.go` (new)
- `internal/install/skills/agent-bus/shared.md`
- `internal/install/skills/agent-bus/claude.md`
- `internal/install/skills/agent-bus/codex.md`
- `internal/cli/agent_instructions_test.go`

Not yours: `internal/install/agentskills.go`, `alias.go` and `configure.go` (WP06 writes the rendered bytes to disk; this WP only renders).

## Tests this WP owns (from the plan's test budget)

| Test | Layer | Risk it guards |
|---|---|---|
| `TestSkillRender` (`internal/install/skills_test.go`) | L1 | Wrong section order, or bytes that differ between runs (FR-001, NFR-002) |
| `TestAgentInstructionsAskBeforeLead` (`internal/cli/agent_instructions_test.go`) | L1 | The skill lets an agent take lead alone (FR-009, D1) |
| `TestAgentInstructionsNumberedExchange` (same file) | L1 | The skill picks for the operator, or shows the wake menu in place of the numbered list (D3) |
| `TestEverydaySurfacesNameNoAdminCommandOrSetting` (existing, `internal/wake`; not edited) | L4 | Skill text names an admin command (C-003) |

Every new test starts with a `// Risk:` comment naming the risk in the table. One owning test per behaviour: the render test does not re-check wording, and the wording tests do not re-check order. No security must-cover case is owned here.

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

## Subtask T007 - Wording tests, written first

**Purpose**: fix what the text must say before changing it.

**Steps**:
1. In `internal/cli/agent_instructions_test.go` add `TestAgentInstructionsAskBeforeLead`. It reads the skill sources the way the file's other tests do and requires: lead is taken only when the operator says so; when lead is offered the agent asks the operator first; it never chooses lead alone. Also require that the old sentence "A first call without `--role` defaults to worker" no longer stands unqualified.
2. Add `TestAgentInstructionsNumberedExchange`. Require the six rules of the D3 list in `contracts/enroll-menu-d133.md`: use the `enroll advance` result and not the wake channel's flat menu; open by saying the session is connected to the origin named in the header, as a bare agent on no project; show `data.choices` as a numbered list in the order given; wait for the operator's number; run the picked command exactly, and treat a null command as wait; repeat at the next boundary.
3. Match on short, stable phrases, as the existing wording tests in the file do. Run both: they fail on the current text.
4. Keep `TestAgentInstructionCommandsParse` green: every command line in the skill text must still parse.

**Validation**:
- [ ] Both tests fail before T008 and T009, and pass after.

## Subtask T008 - `shared.md`: numbered exchange and lead

**Steps**:
1. Add the numbered-exchange rule (D3) where enrolment is described. The skill owns how the menu is shown; the CLI output and the wake menu are its data.
2. Replace the sentence "If you were told to join as lead, name the role on the first call. A first call without `--role` defaults to worker" with: the first call defaults to worker only while the lead is held; while it is vacant the bus asks.
3. Add: take lead only when the operator tells you to. When lead is offered, ask the operator first. Never choose it alone.
4. The opening line names the origin "from the skill header". The header is added by the renderer, so the text refers to it and holds no URL of its own.
5. The text names no installer command and no admin setting (C-003). It does not mention `install configure`.

**Validation**:
- [ ] `<GO> test -count=1 -run 'TestEverydaySurfaces|TestSkillSignalGuidance' ./internal/wake/` is green.
- [ ] Plain words, short sentences; no new command is invented.

## Subtask T009 - `claude.md` and `codex.md`: where the conversation reference comes from

**Steps**:
1. `claude.md`: use the shell variable `AGENT_BUS_CONVERSATION` when it is set. Otherwise use the reference the launch command or the attach channel gave, as today. Only if there is neither, use `CLAUDE_CODE_SESSION_ID`. Whether wakes arrive is read from the channel (`wake status`), never from these variables.
2. `codex.md`: use the shell variable `CODEX_THREAD_ID`; if it is empty, ask the operator for a reference. Codex reads work by hand, as its section says today. No channel and no wake is described for Codex.
3. Each provider file keeps its frontmatter (`name: agent-bus`, `description`). `shared.md` has none.
4. Tell the agent to check one named variable only. The skill never tells an agent to print its environment.

## Subtask T010 - `skills.go`: embed and render

**Purpose**: one pure function that returns a provider's `SKILL.md` bytes.

**Steps**:
1. `//go:embed skills/agent-bus/shared.md skills/agent-bus/claude.md skills/agent-bus/codex.md` in `internal/install/skills.go`.
2. The render function takes exactly four inputs: provider (`claude` or `codex`), hat, origin, executable. No options map, no environment read, no clock. An unknown provider is an error.
3. Output order (D91): the provider file's frontmatter; then `# agent-bus`, a blank line and the header line ``Hat: `H`. Origin: `URL`. Executable: `P`.``; then `shared.md`; then the provider section (the provider file without its frontmatter).
4. Normalise only what is needed for stable bytes: one blank line between parts, one trailing newline. State the rule in a comment.
5. The function does not decide what the executable is. WP06 passes the path as invoked (research.md R8). The renderer must not call `os.Executable` or resolve symlinks.
6. `TestSkillRender` in `skills_test.go`: for each provider, the four parts appear in order; the header carries the three inputs; two renders are byte-equal; a different hat changes only the header line; an unknown provider fails. Add one assertion that the rendered bytes contain no value other than the four inputs and the embedded sources (render with marker inputs and check nothing else varies).

**Files**: `internal/install/skills.go` (about 45 lines), `internal/install/skills_test.go`.

**Validation**:
- [ ] `TestSkillRender` green.
- [ ] `<GO> vet ./internal/install/` clean; the embed patterns match all three files.

## Subtask T011 - Cap and gates

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`. The gate counts non-test `.go` lines. `launcher` and `contract` must equal their cap exactly; every other package must not exceed its cap.

- Raise a cap only by the measured delta of this WP, in the same commit as the code, with a `// measured +N: <reason>` comment in the row's existing style.
- Never raise a cap ahead of its code, and never touch another package's row.
- The cap rows are the one file shared between work packages. It is not in this WP's `owned_files`; the edit to your own row is the sanctioned out-of-map edit. Record it in the hand-off with the measured count.
- This WP raises the `install` row only, by its measured delta (plan estimate: about +45 for the embed and the renderer). It is the first raise of the `install` row in this mission; WP06 raises it again later.
- The `.md` sources and tests are outside the count.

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

1. `gofmt -l .` prints nothing. `<GO> vet ./internal/install/ ./internal/cli/ ./internal/wake/` is clean.
2. Targeted tests of the touched packages: `<GO> test -p 16 -count=1 ./internal/install/ ./internal/cli/ ./internal/wake/`.
3. Anything that counts the touched packages:
  - `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate` (the `install` row equals its new cap)
  - `<GO> test -count=1 ./internal/wake/` (the skill-text guard reads the three sources)
  - `<GO> test -count=1 ./internal/contracttest/gates/` (no pin may move)
4. One untagged `<GO> test -p 16 ./...` over the whole module, green, before the WP is called verified.

Then commit (scoped `git add` of the files you changed; no `git add -A`), `spec-kitty agent tasks mark-status <T...> --status done --mission join-from-session-01MAMWND` for your subtasks, and move the WP to `for_review`.

## Definition of Done

- [ ] The renderer returns byte-stable output in D91's order from four inputs only.
- [ ] The skill says: numbered exchange, ask before lead, and where the reference comes from for each provider.
- [ ] The three owned tests are green and each names its risk; the skill-text guard is green.
- [ ] The `install` cap is raised by the measured delta, with the comment, in the same commit.
- [ ] All gates above are green.

## Risks and reviewer guidance

- **Stale executable.** The header must name the executable as invoked, not the symlink-resolved path. This WP guarantees only that the renderer does not resolve it; reviewers check that no `os.Executable` call sits in `skills.go`.
- **Leak by input.** Only four inputs reach the bytes. A fifth parameter, or a read of the options map, is a finding.
- **Drift between providers.** The shared text is one file. A rule copied into both provider files is a finding.
- A hand-copied skill on today's machines differs from the new render; that is expected, and WP06 backs it up.
