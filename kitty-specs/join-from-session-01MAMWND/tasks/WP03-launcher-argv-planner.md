---
work_package_id: WP03
title: Launcher argv planner and process replace (IC-03)
dependencies: []
requirement_refs:
- FR-004
- FR-011
- C-004
planning_base_branch: feat/join-from-session
merge_target_branch: feat/join-from-session
branch_strategy: Planning artifacts for this mission were generated on feat/join-from-session. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/join-from-session unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-join-from-session-01MAMWND
base_commit: 992bd40bea54e0697df70dac71b52be00e5c29db
created_at: '2026-12-24T21:41:18.822794+00:00'
subtasks:
- T012
- T013
- T014
- T015
- T016
phase: Phase 1 - Contracts and foundations
history:
- at: '2026-12-24T21:21:51Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/launcher/
create_intent:
- internal/launcher/plain.go
- internal/launcher/plain_test.go
- internal/launcher/replace_unix.go
- internal/launcher/replace_windows.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/launcher/plain.go
- internal/launcher/plain_test.go
- internal/launcher/replace_unix.go
- internal/launcher/replace_windows.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP03 - Launcher argv planner and process replace

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Decide, from the operator's args and whether standard output is a terminal, between three modes: pass-through, an attached start, and a start without the channel. Build the final argv and the environment rule. Provide the process start for each platform: replace the process on Linux and macOS, spawn and wait on Windows.

This WP has no I/O in the planner and no knowledge of the client profile. WP04 calls it.

Read first:
- `kitty-specs/join-from-session-01MAMWND/contracts/launcher-argv.md` (the whole contract; its tables are the test table).
- `kitty-specs/join-from-session-01MAMWND/research.md` R3, R4, R5 and the known limits.
- `kitty-specs/join-from-session-01MAMWND/data-model.md`, "Launch plan" and "Conversation ref".
- `internal/launcher/child.go` (`ProviderArgs`, the seat flags) and `internal/launcher/foreground.go` (`Interactive`).

Requirements: FR-004, FR-011, C-004.

## Branch Strategy

- Planning/base branch: `feat/join-from-session`. Final merge target: `feat/join-from-session`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP03 --agent <name> --mission join-from-session-01MAMWND`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- Run no Spec Kitty command beyond what the WP lifecycle needs (claim, `mark-status`, move to `for_review`). Do not run tasks, analyze, accept, consolidate or any mission-level command.
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output. Do not work around it.
- Never push to `main`, never `git stash` (use `git show HEAD:path` or a scratch worktree for baselines).
- Questions for Kent go to the lead, never to Kent directly.

## Owned files (exact; disjoint from every other WP)

- `internal/launcher/plain.go` (new)
- `internal/launcher/plain_test.go` (new)
- `internal/launcher/replace_unix.go` (new)
- `internal/launcher/replace_windows.go` (new)

Not yours: `internal/launcher/child.go`, `claude.go`, `foreground.go` (read them, do not edit), and `internal/cli/claude.go` (WP04).

## Tests this WP owns (from the plan's test budget)

| Test | Layer | Risk it guards |
|---|---|---|
| `TestPlainArgs` (`internal/launcher/plain_test.go`), one table | L1 | An everyday `claude` use breaks behind the alias (FR-004, FR-011) |

The table is written first (T012). It is not one of the five security must-cover cases, but it is the mission's main guard for FR-011, so write it before the planner and see it fail.

Process replacement and spawn-and-wait are tested once, in WP04's `TestClaudeStart`, through a fake provider. Do not add a second test for them here (one owning test per behaviour).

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

## Subtask T012 - `TestPlainArgs`, written first

**Purpose**: the contract's tables as one table test. Terminal state is an input, so the attached path is reachable in a test.

**Rows the table must hold** (each row: args, terminal yes or no, expected mode, expected argv, expected ref rule):
1. Every example row of the contract's "Examples" table.
2. Every subcommand name in research.md R3, alone (`mcp`, `doctor`, `update`, and the rest), plus one invented bare lowercase word: pass-through.
3. Each of those after a value option (`--model opus mcp list`): pass-through.
4. `-p`, `--print`, `-h`, `--help`, `-v`, `--version`, and a single-dash group containing `p`, `h` or `v`: pass-through.
5. Standard output not a terminal, with otherwise plain args: pass-through.
6. `--bg`, `--background`, `--cloud`, `--desktop`, `--teleport`, `--from-pr`, `--safe-mode`, `--bare`, alone and as `flag=value`: pass-through.
7. `--session-id` with no value, and with a value not in UUID shape: pass-through, args unchanged, no second session flag.
8. `--session-id <uuid>` and `--session-id=<uuid>`: attached, ref is that id, no session flag added.
9. `--resume <uuid>`, `-r <uuid>`, `--resume=<uuid>`: attached, ref is that id, no session flag added.
10. `--fork-session`; bare `--resume`; `--resume <name>`; `--continue`; `-c`; a single-dash group containing `c` or `r`: unattached, args unchanged.
11. `--mcp-config=<v>` and the channels flag in the `=` form: unattached.
12. Plain start, and a start with a prompt and options: attached with a new ref; bus flags appended in the order `--session-id`, `--mcp-config`, `--dangerously-load-development-channels`.
13. The operator's own `--mcp-config ./mine.json`: the launcher's file is inserted as the first value after that token, and no second flag is added. The same for the operator's own channels flag.
14. Args with a `--` token: the bus flags go before it; what follows it is unchanged.

For every row, assert that the operator's own args keep their order and values, and that `--strict-mcp-config` never appears.

**Validation**:
- [ ] The test compiles against the API you choose in T013 and fails before the planner exists.
- [ ] The test starts with a `// Risk:` comment.

## Subtask T013 - The planner: reading `head` and pass-through

**Steps**:
1. `head` is the part of the args before the first `--` token, or all of them.
2. Walk `head` once, as section 1 of the contract says: `--flag=value` is one token; a flag in the value table takes one token, an optional token (only if it does not start with `-`), or every following token that does not start with `-`; any other flag takes nothing.
3. The value table is one constant, with a comment that names its source (`claude --help`, version 2.1.358, and research.md R3) so the next update is mechanical. Three groups: one value, optional value, several values.
4. Apply the pass-through rules of section 2. Any one is enough. The first positional rule uses `^[a-z][a-z0-9-]*$`. The planner holds no list of subcommands.
5. **Any doubt resolves to pass-through.** A flag missing from the table leaves its value looking like a positional, and a bare word there passes through.

**API sketch** (adjust names to the package's style; keep the shape):

```go
type PlainMode int // PassThrough, Unattached, Attached

type PlainPlan struct {
    Mode PlainMode
    Ref  string // the id the operator named; empty for a new ref
    Mint bool   // Attached with no named id: the caller mints one
}

func PlanPlain(args []string, terminal bool) PlainPlan
func (p PlainPlan) Argv(args []string, ref, mcpFile string) []string
```

The planner is pure: no file, no environment, no clock, no random source. Minting the ref is WP04's job (`contract.NewConversationRef`). The package keeps importing only `internal/contract`; check `TestImportGraph`.

## Subtask T014 - Conversation choice, the attached argv and the environment rule

**Steps**:
1. Section 3 of the contract, first matching row decides. **Any `--session-id` in `head` means the launcher never adds one.** UUID shape is `8-4-4-4-12` hexadecimal digits.
2. Section 4: the unattached mode returns the args unchanged. The one stderr line is a constant exported for WP04 to print: `agent-bus: bus not attached: this start does not name its conversation. Use --resume <id> to attach.`
3. Section 5: build the attached argv: `head`, then the bus flags, then `--` and the rest when the args had one. The channel value is `server:agent-bus`, the value seats use today.
4. The merge rule for the operator's own `--mcp-config` and channels flag: insert as the first value after the operator's token; add no second flag.
5. Section 6: export the variable name `AGENT_BUS_CONVERSATION` and one function that returns the provider's environment from a base environment, a mode and a ref: set for attached, removed for the other two. Nothing else in the environment changes. The function takes the base environment as an argument and never logs it.
6. `--strict-mcp-config` is never added.

**Validation**:
- [ ] `TestPlainArgs` green, every row.
- [ ] Claude never receives a second session identifier in any row.

## Subtask T015 - Process replace and spawn

**Steps**:
1. `replace_unix.go` (build tag for Linux and macOS): replace the current process with the program, argv and environment given (`syscall.Exec` or the `golang.org/x/sys/unix` equivalent, already a dependency). On success it does not return.
2. `replace_windows.go`: start the program with the same standard streams, wait, and return its exit code.
3. One shared signature, so WP04 calls one function on every platform. A start failure returns an error; the caller prints the fixed message.
4. Resolve the program with `exec.LookPath` semantics in the caller or here, but in one place; say which in the hand-off so WP04 does not repeat it.
5. About 35 lines together. No new module.

**Validation**:
- [ ] `GOOS=windows <GO> vet ./internal/launcher/` and `GOOS=darwin <GO> vet ./internal/launcher/` are clean (cross-compile check).
- [ ] The behaviour test is WP04's `TestClaudeStart`; say so in the hand-off.

## Subtask T016 - Cap and gates

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`. The gate counts non-test `.go` lines. `launcher` and `contract` must equal their cap exactly; every other package must not exceed its cap.

- Raise a cap only by the measured delta of this WP, in the same commit as the code, with a `// measured +N: <reason>` comment in the row's existing style.
- Never raise a cap ahead of its code, and never touch another package's row.
- The cap rows are the one file shared between work packages. It is not in this WP's `owned_files`; the edit to your own row is the sanctioned out-of-map edit. Record it in the hand-off with the measured count.
- This WP raises the `launcher` row only (plan estimate: about +180). `launcher` is an exact row: the cap must equal the measured count, not merely cover it.
- No other work package raises the `launcher` row in this mission.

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

1. `gofmt -l .` prints nothing. `<GO> vet ./internal/launcher/` is clean.
2. Targeted tests of the touched packages: `<GO> test -p 16 -count=1 ./internal/launcher/`.
3. Anything that counts the touched packages:
  - `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate` (`launcher` exact; the import graph unchanged)
  - `GOOS=windows <GO> vet ./internal/launcher/` and `GOOS=darwin <GO> vet ./internal/launcher/`
4. One untagged `<GO> test -p 16 ./...` over the whole module, green, before the WP is called verified.

Then commit (scoped `git add` of the files you changed; no `git add -A`), `spec-kitty agent tasks mark-status <T...> --status done --mission join-from-session-01MAMWND` for your subtasks, and move the WP to `for_review`.

## Definition of Done

- [ ] `TestPlainArgs` holds every row listed in T012 and is green.
- [ ] The planner is pure and holds no subcommand list; the value table is one commented constant.
- [ ] The process start compiles on Linux, macOS and Windows behind one signature.
- [ ] The `launcher` cap equals the measured count, with the comment, in the same commit.
- [ ] All gates above are green.

## Risks and reviewer guidance

- **Wrong side of doubt.** A wrong pass-through only costs a session without the channel. A wrong attach changes an everyday command. Reviewers look for any rule that attaches on a guess.
- **Value swallowing.** `--mcp-config` and the channels flag take several values, so a bus flag placed before the operator's prompt would swallow it. Bus flags go after the operator's args.
- **Known limits get no code and no test**: a one-word lowercase prompt (`claude hello`) passes through; a stale value table can misread a new flag; the `=` form of the two merged flags starts without the channel. They are listed in research.md.
- Rare argv forms beyond the table are not built for (lean rule 1).
