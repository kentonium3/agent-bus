---
work_package_id: WP03
title: Codex skill and operator docs (IC-4)
dependencies: []
requirement_refs:
- FR-001
- FR-012
- FR-013
- C-005
- SC-004
planning_base_branch: feat/codex-bus-tools
merge_target_branch: feat/codex-bus-tools
branch_strategy: Planning artifacts for this mission were generated on feat/codex-bus-tools. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/codex-bus-tools unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-codex-bus-tools-no-prompts-01MAXA94
base_commit: 8d410b4060a1b8e0fe7d80054dca3b09a77415da
created_at: '2026-12-28T04:08:57.654931+00:00'
subtasks:
- T014
- T015
- T016
- T017
- T018
phase: Phase 3 - Skill and docs
agent: claude
history:
- at: '2026-12-28T04:00:08Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/skills/agent-bus/
create_intent:
- internal/install/codexskill_test.go
- docs/operator/codex.md
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/install/skills/agent-bus/codex.md
- internal/install/codexskill_test.go
- internal/cli/agent_instructions_test.go
- docs/operator/codex.md
- README.md
- docs/concepts.md
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP03 - Codex skill and operator docs (IC-4)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

> plan.md governs this prompt. Where plan.md's earlier text and its fold sections differ, the latest fold wins: "Post-plan review r2 folds (2026-12-28)", then "Orchestrator rulings on the r1 fold", then "Post-plan review r1 folds".

## Objective

Make the MCP tools the one supported Codex route in what seats and operators read (FR-001, FR-012, FR-013, SC-004):
- the installed Codex skill (`codex.md`) tells a Codex seat to do all bus work with the agent-bus MCP tools and never the shell CLI;
- a new operator page `docs/operator/codex.md` documents the route, the pre-approval list, opting out, the shell route's three settings with what each opens, and the credential read limit;
- README and `docs/concepts.md` link it.

Independent of WP01 and WP02: the code name `location_not_writable` and the 23-name list are fixed by the spec and plan; no gate reads these docs against the catalogue. This WP changes `.md` files and `_test.go` files only (not counted by `internal/buildgate`).

Read first:
- plan.md Decision D and *Post-plan review r2 folds* item 1 (N1); *Rulings* 3 (known limit plus follow-up).
- research.md *D* (the change, the commands with no tool, the operator docs table, the r2 N1 notes).
- The current `internal/install/skills/agent-bus/codex.md` (33 lines), `shared.md` (unchanged, Claude uses it), `internal/install/skills.go:20-48` (`renderSkill`: frontmatter + header + `shared.md` + the provider part).
- `internal/cli/agent_instructions_test.go` in full: it holds several checks on `codex.md` (below).

Requirements: FR-001, FR-012, FR-013, C-005, SC-004, NFR-003 (docs and skill side).

## Owned files

See frontmatter. `internal/install/codexskill_test.go` is the new skill test file (not `codexconfig_test.go`, which is WP02's, and not `launchprint_test.go`, which no WP owns). `README.md` and `docs/concepts.md`: only the Codex sentences named below.

## Security property

NFR-003 and charter public-repo hygiene: no bearer value, token path, store file name (`bearers.json`, attempt or lock file names) or real path in any new text. Name directories generically ("the client config directory", "the client state directory"); use placeholders.

## Subtasks

### T014 - Rewrite `codex.md` for the MCP route

New opening section *Codex: use the bus tools*: in Codex, do all bus work with the agent-bus MCP tools; never run the `agent-bus` shell CLI (in Codex's sandbox it fails with `location_not_writable` or `bus_unreachable`); the shell examples in the shared part of this skill name the tool by its command, `agent-bus message read` being `message_read` (dots and spaces become underscores); the tools take no conversation argument, the Codex thread is the conversation.

- Remove the *Codex: conversation reference* section (no `CODEX_THREAD_ID` use).
- *Codex: manual participation* becomes tool calls: `message_read` with `wait_seconds` and `after`, `work_read` with `view: assigned`. No fenced `agent-bus` block anywhere in `codex.md`.
- **Commands with no MCP tool** (program read, session refresh and leave, capacity, commitments, the wait commands, event reporting): when the work needs one, tell the operator and stop; do not run the shell CLI. **Word this so `TestAgentInstructionWaitCommandsAreSessionScoped` passes** (`agent_instructions_test.go:119-150`: any `wait list|declare|renew|clear` or `event report`, case-insensitive, must be followed by ` --conversation <C>`): say "the wait commands" and "event reporting", not a command form.
- **Keep, verbatim**, the join section phrases that `TestAgentInstructionsJoinFormResults` requires (`:283-296`): "When the result stops for the operator at `approval` or `workspace`", "the operator invokes `$agent-bus` again and picks the same pair", "Do not run the `enroll advance` rerun". Keep the rest of *Codex: joining with `$agent-bus`*.
- Must not contain: "ask the operator first", "as a numbered list", "pick a number", "Numbered choices", "bare agent"; "defaults to worker" only as "defaults to worker only while the lead is held" (`:218-260`); nothing in the forbidden signal list of `internal/wake/surface_test.go:374`.

### T015 - `agent_instructions_test.go`: `codex.md` minimum 0

`TestAgentInstructionCommandsParse` (`:15-31`) has `minimum := map[string]int{"shared.md": 53, "claude.md": 1, "codex.md": 3}` and `want := max(1, minimum[name])`. Change it so `codex.md`'s minimum is 0 and the floor of 1 does not apply to `codex.md`; `shared.md` and `claude.md` keep theirs. State the reason in a comment: the risk that floor guards (a documented command the CLI refuses) cannot arise in a file with no command; the new test in T016 owns "no shell command in `codex.md`". Change nothing else in the file.

### T016 - New skill test file `internal/install/codexskill_test.go`

One owning test per behaviour, each with a `// Risk:` comment:
- the rendered Codex skill (through `renderSkill`, so the shipped bytes are checked) names the MCP route: it says to use the agent-bus MCP tools and not the shell CLI (risk: a Codex seat told to take the route that fails in the sandbox; FR-012, SC-004);
- `codex.md` has no fenced block containing an `agent-bus` command and no `CODEX_THREAD_ID` (risk: the shell route reintroduced);
- NFR-003 scan over the rendered Codex skill and `docs/operator/codex.md` (read as `../../docs/operator/codex.md`): no `bearers.json`, no attempt or lock file name, no home-directory path (risk: credential locations published).
Do not duplicate checks `internal/cli/agent_instructions_test.go` already owns.

### T017 - New `docs/operator/codex.md`

Follow the style of the existing pages in `docs/operator/` (for example `unreachable-bus.md`). Sections:
1. **The supported route**: the agent-bus MCP tools through `agent-bus install configure --agents codex`; restart Codex afterwards.
2. **What runs without a prompt**: the 23 tools (the two join tools and the 21, listed) and the held-out `wake_configure`, which still prompts (Kent's ruling). One sentence each (post-plan r1 item 10): some pre-approved tools wake or notify other seats (for example `message_send`, `work_assign`); a per-tool `approve` applies whatever Codex's `approval_policy` says; uninstall leaves the entry in `config.toml`.
3. **Opting a tool out**: set `approval_mode = "prompt"` in its `[mcp_servers.agent-bus.tools.<t>]` subtable; a value you set is kept by every reinstall; deleting the subtable lets the next configure add `approve` again; a bare subtable (no `approval_mode`) is kept and that tool prompts. A `default_tools_approval_mode` in the entry is refused by the installer, which changes nothing.
4. **The shell route, not set up by default**: the table from research.md *D* (`sandbox_workspace_write.writable_roots` listing the client config and state directories with `sandbox_mode = "workspace-write"`; `sandbox_workspace_write.network_access = true`; a `prefix_rule` for the agent-bus executable in a Codex rules file), each with what it opens. The installer writes none of them.
5. **Known limits**: Codex's read-only sandbox can read the files in the client config directory, the bus credential files included (accepted as a same-user trust boundary; docs only, C-005); commands with no MCP tool (as in T014) cannot be run by a Codex seat on the supported route; a refused shell-route write reports `location_not_writable`.
No store file name, no real path, placeholders only.

### T018 - README and `docs/concepts.md`

- README *Known limits*, the Codex bullets (about `:114-117`): link `docs/operator/codex.md`; in the bullet on the `enroll advance` rerun, replace the reference to the sandbox refusing it with the new code (`location_not_writable`) and the link. Keep the rest.
- `docs/concepts.md`, the **Codex** bullet (about `:46`): one sentence that `install configure` pre-approves the everyday bus tools (not `wake_configure`) and a link to `docs/operator/codex.md`.
- The links gate (`internal/contracttest/gates/links_test.go`) must pass.

## Test command

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go test -p 16 ./...
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go test -p 16 -tags hostedintegration,contractclock ./internal/cli/... ./internal/install/... ./internal/wake/... ./internal/contracttest/gates/...
```

Targeted first: `go test ./internal/cli/ -run AgentInstruction`, `go test ./internal/install/ -run 'Skill|Codex'`, `go test ./internal/wake/ -run Surface`, `go test ./internal/contracttest/gates/ -run Link`. `gofmt -l .` must print nothing. Pin regeneration: none (this WP owns no pin).

Every new test names the risk it guards in a `// Risk:` comment (posture rule 2).

## Posture (quote verbatim to every reviewer and test author)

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

## Branch strategy

Planning branch `feat/codex-bus-tools`; final merge target `feat/codex-bus-tools`. The execution worktree is allocated per computed lane from `lanes.json`. Implement with:

```bash
spec-kitty agent action implement WP03 --agent claude --mission codex-bus-tools-no-prompts-01MAXA94
```

## Definition of Done

- `codex.md` sends seats to the MCP tools, has no shell command, keeps the required join phrases, and passes every check in `agent_instructions_test.go`.
- `codex.md` minimum 0 in `agent_instructions_test.go`; the new skill tests pass.
- `docs/operator/codex.md` with the five sections; README and `docs/concepts.md` link it.
- Both test commands green; `gofmt -l .` empty; no file outside the owned list changed.

## Risks

- The no-tool sentence tripping the wait-scope check (T014).
- Removing a phrase another test pins (T014 list).
- A store file name or path in the docs (NFR-003).

## Reviewer guidance

Read the rendered Codex skill as a seat would: does it ever send the seat to the shell? Check the docs table against research.md *D*; check no file name or path; check the floor change in `agent_instructions_test.go` is limited to `codex.md`.
