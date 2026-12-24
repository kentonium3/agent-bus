---
work_package_id: WP04
title: The agent-bus claude command (IC-04)
dependencies:
- WP03
requirement_refs:
- FR-004
- FR-006
- FR-011
- NFR-001
planning_base_branch: feat/join-from-session
merge_target_branch: feat/join-from-session
branch_strategy: Planning artifacts for this mission were generated on feat/join-from-session. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/join-from-session unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-join-from-session-01MAMWND
base_commit: 4ab3679b0deb2b234fcaf0b4a91faf07130d1be0
created_at: '2026-12-24T21:53:55.274051+00:00'
subtasks:
- T017
- T018
- T019
- T020
- T021
- T022
phase: Phase 2 - Launcher and menu
history:
- at: '2026-12-24T21:21:51Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/claude.go
- internal/cli/claude_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/claude.go
- internal/cli/claude_test.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/help.go
- internal/cli/help_test.go
- cmd/agent-bus/main.go
- cmd/agent-bus/main_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP04 - The agent-bus claude command

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

The entry point of `agent-bus claude [args...]`: take the plan from WP03, and for an attached start read the client config, write the per-run MCP config, prune old ones in the verified directory, set or remove `AGENT_BUS_CONVERSATION`, and start the provider. Register the command (operator class) and pre-dispatch it from `main`.

Read first:
- `kitty-specs/join-from-session-01MAMWND/contracts/launcher-argv.md`, sections 4 to 7.
- `kitty-specs/join-from-session-01MAMWND/data-model.md`, "Per-run MCP config" and "Launch plan".
- `kitty-specs/join-from-session-01MAMWND/research.md` R4, R6, R7, R8.
- WP03's `internal/launcher/plain.go` and both `replace_*.go` files (your dependency).
- `cmd/agent-bus/main.go` (how `attach` and `launch-child` are pre-dispatched), `internal/cli/launch_child.go` (an entry that touches the client profile), `internal/install/wakeconfig.go` (the MCP config shape `install configure --wake-config` writes).

Requirements: FR-004, FR-006, FR-011, NFR-001.

## Branch Strategy

- Planning/base branch: `feat/join-from-session`. Final merge target: `feat/join-from-session`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP04 --agent <name> --mission join-from-session-01MAMWND`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- This is a security and credential work package: the reviewer's brief names the security properties listed under "Tests this WP owns".
- Run no Spec Kitty command beyond what the WP lifecycle needs (claim, `mark-status`, move to `for_review`). Do not run tasks, analyze, accept, consolidate or any mission-level command.
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output. Do not work around it.
- Never push to `main`, never `git stash` (use `git show HEAD:path` or a scratch worktree for baselines).
- Questions for Kent go to the lead, never to Kent directly.

## Owned files (exact; disjoint from every other WP)

- `internal/cli/claude.go` (new)
- `internal/cli/claude_test.go` (new)
- `internal/cli/commands.go` (the `claude` row and its class)
- `internal/cli/commands_test.go` (the `claude` rows)
- `internal/cli/help.go`, `internal/cli/help_test.go` (the `claude` help row)
- `cmd/agent-bus/main.go`, `cmd/agent-bus/main_test.go` (the pre-dispatch)

**Shared with WP06, by the plan's ownership note**: WP06 later edits one thing in `commands.go` (the `install.configure` option string) and its one row in `commands_test.go`. You own both files; leave the `install.configure` row exactly as it is, so WP06's edit is one clean hunk.

If a registry-wide test in a file outside this list needs a row for `claude` to stay green, that one-row edit is a sanctioned out-of-map edit: make it, and name the file and the reason in the hand-off.

Not yours: `internal/launcher/*` (WP03), `internal/cli/enroll.go` (WP05), `internal/cli/render.go` (WP06).

## Tests this WP owns (from the plan's test budget)

| Test | Layer | Risk it guards | Red first? |
|---|---|---|---|
| `TestClaudeStart` (`internal/cli/claude_test.go`): attached argv, the variable set when attached and removed otherwise, the provider's exit code, through process replacement (Unix) and spawn-and-wait (Windows) | L2 | The session starts without the channel, the exit code is lost, or a child takes an outer conversation | yes |
| The no-secret assertion inside `TestClaudeStart` (must-cover: no credential in any written file or output) | L2 | A credential reaches the MCP config, the provider argv, or the launcher's stdout or stderr | **yes, security** |
| The mode assertion inside `TestClaudeStart` (must-cover: owner-only modes) | L2 | The per-run MCP config or its directory is readable by others | **yes, security** |
| The prune case in `TestClaudeStart` | L2 | The prune removes a file that is not the launcher's (data loss) | **yes, data loss** |
| `TestCommandTable`, `TestEveryCommandHasOneSurfaceClass`, `TestHelpListsByClass`, `TestDispatch` (existing; rows added) | L4 | The command is missing from the table, has no class, or is not pre-dispatched | no |

Write the three assertions marked security or data loss first and see them fail, before the code they guard exists. Every test starts with a `// Risk:` comment.

**The three-sentinel secret scan**, launcher side: the test profile holds three distinct sentinel values, one as the operator bearer, one as the trust-root bytes, one as the registration secret (a file beside the profile). After an attached start, a pass-through start and one refusal (client never configured), search for each sentinel in: the per-run MCP config, the provider argv the fake recorded, and the launcher's stdout and stderr. None may appear. The launcher never reads a bearer at all; the test proves it stays that way.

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

## Subtask T017 - `TestClaudeStart`, written first, with a fake `claude`

**Purpose**: prove the attached path really runs. The plan's review found that a launcher test can pass without testing attachment (research.md R12, finding 14).

**Steps**:
1. The fake provider: a small program the test builds or a test-binary re-exec (`os.Args[0]` with a marker variable). It records its argv and the value of the one variable `AGENT_BUS_CONVERSATION` (set or not, and its value) to a file in `t.TempDir()`, then exits with a chosen code. It records nothing else from its environment.
2. Everything is scratch: `t.Setenv` for `HOME`, `AGENT_BUS_CLIENT_DIR`, `CLAUDE_CONFIG_DIR` and `PATH` (the fake's directory first).
3. The planner is told "terminal" through an injectable seam (a package variable or a parameter that defaults to `launcher.Interactive(os.Stdout)`), so the attached path runs under `go test`, where stdout is not a terminal.
4. Cases:
   - attached, new ref: argv ends with `--session-id <ref> --mcp-config <file> --dangerously-load-development-channels server:agent-bus`; the variable equals the ref; the exit code is the fake's.
   - attached, `--resume <uuid>`: no `--session-id` added; the variable equals the uuid.
   - unattached (`--continue`): argv unchanged, the one fixed line on stderr, the variable removed even when the test set an outer value.
   - pass-through (`mcp list`, `-p "x"`): argv unchanged, nothing printed by the launcher, the variable removed, **no client config needed** (run it in a profile that was never configured).
   - attached on a profile that was never configured: the existing refusal, non-zero exit, the fake never started.
   - `claude` not on the path: `agent-bus: claude is not on the path.` and a non-zero exit.
5. Process replacement cannot run inside the test process. Run the launcher entry in a subprocess (the test binary re-exec pattern) on Unix; on Windows the spawn-and-wait path runs the same way. Both must return the fake's exit code.
6. MCP config assertions: path `<client state dir>/claude/<ref>.json`; content exactly `{"mcpServers":{"agent-bus":{"command":"<P>","args":["attach","--conversation","<ref>"],"env":{}}}}` in the byte form the existing wake config uses; file passes the platform owner check (0600 on Unix), directory 0700; a second attached start of the same ref rewrites identical bytes.
7. Prune case: put in the launcher directory an old `<uuid>.json` (modification time 31 days back), a fresh `<uuid>.json`, an old file with another name, and an old sub-directory named like a uuid. After an attached start only the old `<uuid>.json` regular file is gone. A second sub-case: the launcher directory is a symlink or is not owner-only; the prune removes nothing.

**Validation**:
- [ ] The security and data-loss assertions fail before T019 exists and pass after.
- [ ] No test writes outside `t.TempDir()`.

## Subtask T018 - The entry and the two paths that write nothing

**Steps**:
1. `ClaudeMain(args []string, stdin io.Reader, stdout, stderr io.Writer) int` in `internal/cli/claude.go`, in the style of `LaunchChildMain`. `args` is everything after `claude`.
2. Call the WP03 planner with the args and the terminal check on standard output.
3. Pass-through: start the provider with exactly the args. Write no file, print nothing, read no client config that is required (the program name falls back to `claude` when the config cannot be read), return the program's exit code.
4. Unattached: print the one fixed line on stderr, then start the provider with exactly the args.
5. In both, remove `AGENT_BUS_CONVERSATION` from the child's environment, using WP03's function. Never log or print the environment.

## Subtask T019 - The attached path: config, MCP file, prune

**Steps**:
1. Read the client config (`DefaultLocal`, `ReadConfig`). If the client was never configured, report the existing refusal and exit non-zero. There is no fall-back to plain `claude`.
2. The ref: the one the plan names, or `contract.NewConversationRef()` when the plan says mint.
3. The executable for the MCP config's `command`: the path as invoked, made absolute without resolving symlinks; if the program was found on the path, the path entry (research.md R8). Put this in one small exported function in `claude.go` (for example `InvokedExecutable`), because WP06 needs the same value for the skill header and the alias.
4. Write `<client state dir>/claude/<ref>.json`: owner-only, atomic, with the directory created 0700. Reuse the existing helpers (`platform.WriteAtomic`, `CreateOwnerOnlyDir`, the `stateFile` pattern in `policycache.go`); add no new write primitive. The content holds the executable, the three args and an empty `env`: no bearer, no origin, no path of a credential.
5. Prune, at each attached start: first verify the directory is the launcher's own (a real directory, owner-only, not a link). Then remove only regular files named `<uuid>.json` whose modification time is older than 30 days. Touch nothing else. Ignore errors while removing.
6. Build the argv with WP03's `Argv`, and the environment with `AGENT_BUS_CONVERSATION=<ref>`.

**Edge cases**:
- A ref the operator named (`--resume <uuid>`) and a ref the launcher minted use the same file rule.
- The launcher adds no network request and no provider call before the start (plan, performance goals). Do not call `CheckVersion` here.

## Subtask T020 - Starting the provider

**Steps**:
1. The program is the client config's provider program when the config can be read, otherwise `claude`, found on the path.
2. Not found: print `agent-bus: claude is not on the path.` on stderr, exit non-zero.
3. Call WP03's process start: replace on Linux and macOS, spawn and wait on Windows, returning the exit code.
4. The session runs in the current directory. Do not change directory; this is a plain session, not a seat (D101 does not apply).

## Subtask T021 - Registry, help and the pre-dispatch

**Steps**:
1. `cmd/agent-bus/main.go`: pre-dispatch `claude` next to `attach` and `launch-child`: `cli.ClaudeMain(args[1:], ...)`. Add a row to `TestDispatch` in `main_test.go`.
2. `internal/cli/commands.go`: add `claude` to the `operator` class string, and a `define` row in the style of `attach` (no bearer, no HTTP). Its args are not parsed by the registry; pick the option string that keeps `TestCommandTable` meaningful and say what you chose.
3. `commands_test.go`: the `claude` row in `TestCommandTable`, and whatever `TestEveryCommandHasOneSurfaceClass` needs.
4. `help.go` and `help_test.go`: one help line for `claude`, operator class: "Start Claude Code with the bus channel. Every other use of `claude` passes through unchanged." `--help` after `claude` belongs to Claude (it is a pass-through rule), so the bus help for the command is reached as `agent-bus help` lists it.
5. The skill-text guard (`internal/wake/surface_test.go`) forbids admin names only; `claude` is operator class and must not trip it. Run it.

**Validation**:
- [ ] `<GO> test -count=1 ./internal/cli/ ./cmd/agent-bus/ ./internal/wake/` green.
- [ ] `agent-bus claude mcp list` with the fake on the path gives the fake exactly `mcp list`.

## Subtask T022 - Cap and gates

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`. The gate counts non-test `.go` lines. `launcher` and `contract` must equal their cap exactly; every other package must not exceed its cap.

- Raise a cap only by the measured delta of this WP, in the same commit as the code, with a `// measured +N: <reason>` comment in the row's existing style.
- Never raise a cap ahead of its code, and never touch another package's row.
- The cap rows are the one file shared between work packages. It is not in this WP's `owned_files`; the edit to your own row is the sanctioned out-of-map edit. Record it in the hand-off with the measured count.
- This WP raises the `cli` row only (it covers `internal/cli` and `cmd/agent-bus`; plan estimate: about +120 for the entry, the prune, the rows and the dispatch).
- Order of the `cli` row in this mission: WP04 first, then WP05, then WP06. Each adds its own measured delta on top of the last.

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

1. `gofmt -l .` prints nothing. `<GO> vet ./internal/cli/ ./cmd/agent-bus/ ./internal/launcher/` is clean.
2. Targeted tests of the touched packages: `<GO> test -p 16 -count=1 ./internal/cli/ ./cmd/agent-bus/ ./internal/launcher/`.
3. Anything that counts the touched packages:
  - `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate` (the `cli` row equals its new cap; `launcher` still exact)
  - `<GO> test -count=1 ./internal/wake/` (the surface classes and the skill-text guard read the command table)
  - `<GO> test -count=1 ./internal/contracttest/gates/` (no pin may move)
  - `GOOS=windows <GO> vet ./internal/cli/ ./cmd/agent-bus/` and `GOOS=darwin <GO> vet ./internal/cli/ ./cmd/agent-bus/`
4. One untagged `<GO> test -p 16 ./...` over the whole module, green, before the WP is called verified.

Then commit (scoped `git add` of the files you changed; no `git add -A`), `spec-kitty agent tasks mark-status <T...> --status done --mission join-from-session-01MAMWND` for your subtasks, and move the WP to `for_review`.

## Definition of Done

- [ ] `agent-bus claude` starts the provider attached, with the per-run MCP config and the variable; every other form passes through or starts without the channel, as the contract says.
- [ ] A pass-through start needs no client config and prints nothing.
- [ ] The MCP config and its directory are owner-only; the prune removes only the launcher's own old files in a verified directory.
- [ ] The three-sentinel scan finds no sentinel in the MCP config, the argv, stdout or stderr, on success and on the refusal.
- [ ] `claude` is in the command table as operator class, in help, and pre-dispatched.
- [ ] The `cli` cap is raised by the measured delta, with the comment, in the same commit. All gates above are green.

## Risks and reviewer guidance

- **Security properties for the reviewer's brief**: no credential in any file or output of the launcher; owner-only modes; the prune cannot remove a file that is not the launcher's; a child that is not attached never keeps an outer `AGENT_BUS_CONVERSATION`.
- **Silent downgrade.** An attached start on an unconfigured client must refuse, not fall back to plain `claude`.
- **Pass-through must be silent.** Any byte the launcher prints on a pass-through start breaks `claude -p` output behind the alias.
- **Known limits, no code**: a session longer than 30 days may lose its MCP file (Claude reads it at start); an operator MCP server already named `agent-bus` is not handled; a wrapper named `claude` that calls `agent-bus claude` loops.
