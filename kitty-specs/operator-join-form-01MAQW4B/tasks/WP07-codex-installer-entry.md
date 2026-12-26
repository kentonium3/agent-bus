---
work_package_id: WP07
title: Codex installer entry writer (IC-07)
dependencies:
- WP01
requirement_refs:
- FR-001
- C-003
- C-004
planning_base_branch: feat/operator-join-form
merge_target_branch: feat/operator-join-form
branch_strategy: Planning artifacts for this mission were generated on feat/operator-join-form. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/operator-join-form unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-operator-join-form-01MAQW4B
base_commit: 2419c7620d4a4f36d8a8f049726e0a934a5f65f4
created_at: '2026-12-26T02:49:05.184537+00:00'
subtasks:
- T035
- T036
- T037
- T038
- T039
- T040
- T041
phase: Phase 2 - Foundations
agent: claude
history:
- at: '2026-12-26T01:01:58Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/codexconfig.go
- internal/install/codexconfig_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/install/codexconfig.go
- internal/install/codexconfig_test.go
- internal/install/agentskills.go
- internal/install/agentskills_test.go
- internal/install/skills/agent-bus/codex.md
- docs/design/slice-1-contracts/vectors/install-agents.json
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP07 - Codex installer entry writer (IC-07)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

## Lead conditions (2026-12-26): read before anything else

These come from the lead's acceptance of the post-plan round-2 folds. They are not optional, and they decide the order of your commits.

1. **T035 is the first subtask, and it lands in its own commit** before any subtask that writes Codex config. No line of the D7 writer (T037 to T039) exists in the tree, staged or committed, until the T035 commit is made.
2. **T035 pins BOTH `CODEX_HOME` and `HOME`** in the shared installer test fixture (`agentsFixtureEnv`, `internal/install/agentskills_test.go:75-84`). `HOME` (and `USERPROFILE`) are pinned there today; `CODEX_HOME` is not. After T035, the operator's real Codex homes (`~/.codex` and `~/.codex-work`) are unreachable from any test in this package. T035 also adds the Codex config and backup paths to the write-path allowlist in `TestConfigureAgentsWritesOnlyTargets` (`:482-485`) (R2-new1).
3. **Red then green.** The pin is proved by a guard test, `TestCodexHomePinned`, that fails before the pin and passes after it. The failing output and both commit hashes go into the hand-off.
4. **No other WP writes Codex config before T035 is approved.** WP08 is the only other work package that runs the Codex install path (its Codex rehearsal), and it depends on WP07 as a whole.

You never read a real Codex home, a real `config.toml`, or any file under `~/.codex` or `~/.codex-work`, for any reason, including "to see the real legacy shape". The legacy entry is recognised by its shape as plan D7 states it; fixtures are written by hand with `example-` values.

> **Task-time rulings (plan.md, "Task-time rulings" T-1..T-14) govern this prompt where they differ.** In particular T-3: `data.codex_config` also has `readback` (`verified`, `could_not_check` or `mismatch`), and a mismatch is refused with reason `readback_mismatch`.

## Objective

`agent-bus install configure --agents codex` writes exactly the `[mcp_servers.agent-bus]` entry, with its subtables, in the `config.toml` of the `CODEX_HOME` it runs for. It appends the entry when none exists, leaves an identical entry alone, replaces its own differing entry, replaces the legacy Python-bus entry after a whole-file backup, and refuses anything else. Every byte outside the entry is kept. No value of an old entry ever reaches output or a test log. The Codex skill text tells the model to call `join_form` on `$agent-bus`.

Read first, in this order:
- `kitty-specs/operator-join-form-01MAQW4B/plan.md`: D7 (the whole decision), D9 and D11 (skill text), and "Round-2 folds" R2-5, R2-6, R2-new1 and R2-new4. The round-2 folds govern where they differ from D7.
- `kitty-specs/operator-join-form-01MAQW4B/research.md` R5 (how Codex registers servers; the legacy entry; the filtered environment) and R8 (`$agent-bus`, not `/agent-bus`; per-tool `approval_mode`).
- `kitty-specs/operator-join-form-01MAQW4B/quickstart.md` steps 5 and 6 (what the operator will check).
- What WP01 froze: `docs/design/slice-1-contracts/schemas/cli/install.configure.response.schema.json` (`data.codex_config` `{file, case, backup?, readback}`, with `case` one of `created`, `unchanged`, `replaced`, `replaced_legacy`; the refusal role `codex_config` with `reason` `foreign_entry`, `unsupported_form` or `readback_mismatch` (T-3)), the `install configure` text in `docs/design/slice-1-contracts/surfaces.md`, and freeze row D134 (which amends D133's "no provider settings file is read or written" to except exactly this entry). The schema is the contract. If it disagrees with this prompt, the schema wins; tell the lead.

Requirements: FR-001 (the Codex install side: "the installer makes the form tool available, with no per-run options typed by the operator"), C-003 (no sandbox path check is loosened; this WP touches none), C-004 (no live change; tests use scratch homes only).

## Context

- Codex has no bus MCP server today. WP06 adds the server mode `attach --provider codex`; this WP makes Codex start it. Codex runs MCP servers outside its shell sandbox (research R3), so nothing in the sandbox needs loosening.
- `codex mcp add` cannot set per-tool approval or a timeout, and it cannot replace the legacy entry with a backup (plan, Complexity Tracking). So the installer edits the entry as a whole table. There is no TOML library (charter P12): the entry is located and rewritten by line, and every other line is kept byte for byte.
- Codex passes a filtered environment to MCP servers: PATH and HOME pass, other variables do not (research R5). That is why the entry carries an `env` table naming the profile the install used (R2-5). It is a profile directory, never a token path (P11).
- Today's installer code: `requestAgents` (`internal/install/agentskills.go:47-95`) resolves `p.home` through `platform.ClientHome()` (`internal/platform/client_paths.go:24-29`: `$HOME`, else `os.UserHomeDir()`), and `check` (`:100-121`) places the Codex skill under `<home>/.agents`. `apply` (`:211-278`) runs after the client config is written and builds the response data. `Configure` calls `agents.check` at `internal/install/configure.go:135-136` and `agents.apply` at `:163-164`.
- The client profile resolves in `internal/platform/client_paths.go:31-47` (`clientDir`): `AGENT_BUS_CLIENT_DIR` when set (absolute only), otherwise `XDG_CONFIG_HOME` / `XDG_STATE_HOME`, otherwise `<home>/.config` / `<home>/.local/state`, each with `agent-bus` appended. R2-5 follows exactly this resolution.
- WP08's Codex rehearsal runs this path in a split XDG profile with a different default profile present. Your R2-5 rows are what make that rehearsal open the right profile.

## Branch Strategy

- Planning/base branch: `feat/operator-join-form`. Final merge target: `feat/operator-join-form`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP07 --agent <name> --mission operator-join-form-01MAQW4B`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.
- This WP runs in parallel with WP02 and WP03, and later alongside WP04 to WP06. It shares no owned file with them. The only shared file is the `install` row of `internal/buildgate/gates_test.go` (T041).

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count. This is a credential and configuration WP: the reviewer brief names the properties under "Reviewer guidance".
- Run no Spec Kitty command beyond the WP lifecycle (claim, `mark-status`, move to `for_review`).
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output.
- Never push to `main`, never `git stash`. Questions for Kent go to the lead.

## Owned files (exact; disjoint from every other WP)

- `internal/install/codexconfig.go` (new): the resolver, preflight, entry renderer and writer.
- `internal/install/codexconfig_test.go` (new): `TestCodexHomePinned` and `TestCodexConfigEntry`.
- `internal/install/agentskills.go`: call the Codex entry step from `check` and `apply`; add `data.codex_config`.
- `internal/install/agentskills_test.go`: the fixture pin and the allowlist (T035); assertions on `codex_config` in existing tests only where they now fail.
- `internal/install/skills/agent-bus/codex.md`: the Codex skill text (T040).
- `docs/design/slice-1-contracts/vectors/install-agents.json`: vector `cl-install-agents` (T039).

Sanctioned out-of-map edits, each recorded in the hand-off with a one-line reason: your own `install` cap row in `internal/buildgate/gates_test.go` (owned by WP08); a row of `docs/design/slice-1-contracts/contract-tests.md` (owned by WP02) only if its text names the old `cl-install-agents` behaviour.

Not yours: `shared.md` and `claude.md` (WP08), every schema and `surfaces.md` (WP01), `configure.go` (call into it from `agentskills.go`; if a change there is unavoidable, keep it to the call site and record it as out-of-map), `internal/platform` (use it, do not change it), `internal/wake` (WP03, WP05, WP06).

## Tests this WP owns (plan.md "Test budget")

| Test or vector | Layer | Risk it guards |
|---|---|---|
| `TestCodexHomePinned` | install (guard) | A test run reaches a real Codex home (`~/.codex`, `~/.codex-work`) or the real HOME (R2-new1, lead condition) |
| `TestCodexConfigEntry` | install (L2) | The Codex config is damaged, or legacy values leak (D7, R2-5, R2-6) |
| `TestConfigureAgentsWritesOnlyTargets` (existing, allowlist grows) | install | A write lands outside the target directories |
| Vector `cl-install-agents` (changed) | L3 | The `--agents` output drifts from the frozen schema |
| `TestAgentInstructions*` reading `codex.md` (WP08 owns the file) | cli | The Codex skill text names an admin command or numbers status lines |

Must-cover security cases (each red first): no legacy or fixture value in output; no real Codex home touched; no byte outside the entry changed; a foreign or unsupported entry refused with nothing changed. One owning test per behaviour: do not repeat the D7 assertions in the vector or in `configure_test.go`.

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

---

## Subtask T035 - FIRST, own commit: pin `CODEX_HOME` and `HOME`; guard test red then green

**Purpose**: make it impossible for any test in this mission to read or write a real Codex home, and prove it, before a single line that writes Codex config exists (lead condition; R2-new1).

**Steps**:
1. In `internal/install/codexconfig.go` (new), add only the pure resolver. No write path, no file read:
   ```go
   // codexHome is the Codex home this install acts on (D7): $CODEX_HOME, else <home>/.codex.
   func codexHome(home string) string
   ```
   It reads `os.Getenv("CODEX_HOME")`; an empty value falls back to `filepath.Join(home, ".codex")`. Decide whether a relative `CODEX_HOME` is refused (`usage_invalid`, as `CLAUDE_CONFIG_DIR` is at `agentskills.go:80-84`); recommended: refuse it, matching the existing rule. If you add that rule here, the guard covers it with one row.
2. In `internal/install/codexconfig_test.go` (new), write `TestCodexHomePinned` first:
   - `t.Setenv("CODEX_HOME", "/example-outside/codex-home")` and `t.Setenv("HOME", "/example-outside/home")` (and `USERPROFILE` on Windows) BEFORE calling `agentsFixture(t)`. These sentinels are paths that do not exist; never use a real path.
   - Then assert that `codexHome(p.home)` and `platform.ClientHome()` both lie under the fixture's temp root (`p.home`, which is `filepath.EvalSymlinks(t.TempDir())`, `agentskills_test.go:60-61`). Compare cleaned absolute paths with a prefix-plus-separator check, not a bare string prefix.
   - The test comment names the risk: "a test run reaches a real Codex home (~/.codex, ~/.codex-work) or the real HOME".
3. **Red run.** Commit nothing yet. Run `<GO> test -count=1 -run TestCodexHomePinned ./internal/install/`. It must fail on the Codex-home assertion (the fixture does not set `CODEX_HOME`, so the sentinel survives). The HOME assertion already passes, because `agentsFixtureEnv` pinned HOME before this mission: record both facts. Save the failing output (test name and assertion line; no environment dump) for the hand-off.
4. **The pin.** In `agentsFixtureEnv` (`agentskills_test.go:75-84`) add `"CODEX_HOME": filepath.Join(p.home, "codex-home")`. Use a directory distinct from `<home>/.codex` so a test can tell "the install honoured CODEX_HOME" from "it fell back to HOME"; add a `codexHome` field to `agentsProfile` if a later test needs the path. Keep `HOME` and `USERPROFILE` as they are.
5. **The allowlist.** In `TestConfigureAgentsWritesOnlyTargets` (`:482-485`), the `want` list will gain the Codex config file (`codex-home`, `codex-home/config.toml`) once T039 writes it. Add those entries in T039, not now, or the test goes red in T035; but in T035 add a one-line comment above `want` naming the two Codex paths and the backup directory (`<client state dir>/codex-config-backups`) that T039 adds, so the reviewer sees the allowlist is planned. If you prefer to add them now behind an explicit "not yet written" check, do so only if the test stays green at the T035 commit.
6. **Audit.** Find every test that can reach `install configure` with `--agents` naming codex outside `agentsFixture`. Start from `grep -rln -e '--agents' -e '"agents"'` over `internal/install`, `internal/cli`, `internal/api`, `internal/e2e` and `cmd`. Today's candidates to check (most are probably unrelated uses of the word): `internal/api/hosted_admission_test.go`, `internal/api/renew_test.go`, `internal/cli/render_test.go`, `internal/cli/claude_test.go`, `cmd/agent-bus/hosted_create_test.go`. For each that does reach the Codex path, route it through `agentsFixture` or add `t.Setenv` of BOTH `CODEX_HOME` and `HOME` to a `t.TempDir()`. A file outside your owned files that needs this is a sanctioned out-of-map edit of one or two lines; record it. List every file checked and the verdict in the hand-off.
7. **The contract-test harness.** `baseEnv` (`internal/contracttest/run/cli.go:60-75`) passes `HOME`, `XDG_CONFIG_HOME` and `XDG_STATE_HOME` of the actor's scratch directories and no `CODEX_HOME` on Linux and macOS, so a vector's install resolves `<scratch home>/.codex`. On Windows, a service run that spawns the scheduler passes the full parent environment (`:67-68`), which could carry a real `CODEX_HOME`. `cl-install-agents` is not a service run, so it is not affected. Record this as a one-line known limit in the hand-off; do not change the harness (it is not yours, and no vector reaches that branch with `--agents`).
8. **Green run, then commit.** Run the guard again: it passes. Run `<GO> test -count=1 ./internal/install/` (whole package green). Commit with a scoped `git add` of `codexconfig.go`, `codexconfig_test.go`, `agentskills_test.go` (and any audited file), message naming R2-new1 and the lead condition. Record the commit hash. This commit contains no code that writes or reads a Codex config.

**Files**: `codexconfig.go` (resolver only, ~10 lines), `codexconfig_test.go` (guard, ~40 lines), `agentskills_test.go` (one map entry, one comment).

**Validation**:
- [ ] The red output shows `TestCodexHomePinned` failing on the Codex-home assertion, with the HOME assertion passing.
- [ ] The green run passes; the whole `internal/install` package is green at this commit.
- [ ] `git show --stat <T035 commit>` lists no writer code; the next commit is the first that writes Codex config.
- [ ] The audit list is in the hand-off.

## Subtask T036 - The D7 owning test, written first

**Purpose**: one table-driven test, `TestCodexConfigEntry`, that owns every D7, R2-5 and R2-6 risk, written and seen failing before the preflight and writer exist.

**Steps**:
1. Every fixture value starts with `example-`: server names, commands, env values, paths, comments. The legacy entry is hand-written to the shape plan D7 names: a `command` running a Python interpreter (for example `command = "/example-venv/bin/python3"`), `args` containing `"-m"`, `"agent_bus.cli"` and `"mcp"`, an `env` subtable with an `example-` token-path value, and two `tools.*` subtables. Never copy anything from a real file.
2. A shared base `config.toml` for the cases has: a leading comment, a `model = "example-model"` key, an unrelated `[mcp_servers.example-other]` table with its own `env` subtable, a comment line between tables, a trailing table after the agent-bus entry, and no final newline in one variant (the writer must not add or drop one outside the entry).
3. Rows, each naming its risk in a comment:
   - **absent**: no entry. Result `case` `created`; the entry is appended; the bytes before it are unchanged.
   - **ours, identical**: the entry exactly as the installer writes it. `case` `unchanged`; the file's bytes and modification are untouched (compare bytes; do not rely on mtime alone).
   - **ours, differing** (for example an old `command` path): `case` `replaced`; only the entry's lines change.
   - **legacy with subtables**: `case` `replaced_legacy`; the whole entry including `env` and `tools.*` subtables is gone and the new entry stands in its place; a backup exists under `<client state dir>/codex-config-backups/config.toml.<UTC stamp>` with mode 0600 and the exact old bytes; `data.codex_config.backup` names it.
   - **second run is a no-op**: after any successful row, a second `Configure` gives `case` `unchanged` and no second backup.
   - **foreign entry** (a `[mcp_servers.agent-bus]` whose command is neither ours nor the legacy Python shape): refused `unsafe_location`, data `{role: codex_config, reason: foreign_entry}`; the file is byte-identical and no backup exists.
   - **inline table** (`mcp_servers.agent-bus = { command = "..." }` or `[mcp_servers]` with `agent-bus = {...}`) and **dotted key** (`mcp_servers.agent-bus.command = "..."` under the root or under `[mcp_servers]`): refused `unsupported_form`, nothing changed.
   - **ours with extra keys** (an entry otherwise ours with, say, `startup_timeout_sec = 5` or an unknown `tools.example-tool` key other than `approval_mode`): refused `unsupported_form`, nothing changed (R2-6).
   - **reinstall keeps operator policy** (R2-6): an entry of ours whose `tools.join_form.approval_mode` the operator set to `"prompt"`, plus an operator-added `[mcp_servers.agent-bus.tools.message_read]` with `approval_mode = "approve"`. After reinstall with a new executable path, `command`, `args`, `env` and `tool_timeout_sec` are rewritten and both `approval_mode` values are exactly as left.
   - **env per R2-5**, three rows: (a) `AGENT_BUS_CLIENT_DIR` set (the fixture's default) gives `env = { AGENT_BUS_CLIENT_DIR = "<client dir>" }` only; (b) `AGENT_BUS_CLIENT_DIR` unset and both `XDG_CONFIG_HOME` and `XDG_STATE_HOME` set gives exactly those two; (c) all three unset gives no `env` key at all. `t.Setenv` cannot unset: use `os.Unsetenv` with a `t.Cleanup` that restores the prior value, and never print the value.
   - **no value leaks**: for every row, the JSON output, the text output and any refusal contain none of the fixture's `example-` values from the old entry (scan the outputs for each such value; the new entry's own paths are allowed).
   - **mode kept**: a config at 0640 stays 0640 after replace (skip the mode assertion on Windows, as other install tests do).
4. Run it: it fails because the step does not exist. Save the failing names for the hand-off.

**Files**: `codexconfig_test.go` (~200 lines including fixtures).

**Validation**:
- [ ] Every row fails on the base for the right reason (missing step, not a fixture mistake).
- [ ] No fixture value is real; the test never reads outside `t.TempDir()`.

Additional T036 fixture row (analysis I1): a fake `codex` on PATH whose `mcp get --json` returns a different command gives the `readback_mismatch` refusal; no `codex` on PATH gives `readback: could_not_check`.

## Subtask T037 - Preflight: locate the whole entry and classify it

**Purpose**: find every line that belongs to `mcp_servers.agent-bus` and decide which of D7's four cases applies, without a TOML library.

**Steps**:
1. Read `<codexHome>/config.toml` with an owner-checked read (follow `platform.ReadOwnerFile` as the skill code does, `agentskills.go:203`); a missing file means case 1 with empty content; a link or non-regular file is refused `unsafe_location` role `codex_config` (reason `unsupported_form`).
2. Scan line by line with a minimal table-header recogniser: a line whose first non-space character is `[` starts a table; `[[...]]` is an array of tables. The entry is the header `[mcp_servers.agent-bus]` plus every following line up to the next header that is not `[mcp_servers.agent-bus.<x>]` or `[mcp_servers.agent-bus.tools.<t>]`. Accept quoted header forms only if you can do so exactly (`[mcp_servers."agent-bus"]`); otherwise treat them as `unsupported_form`.
3. Detect the forms D7 refuses: `agent-bus` defined as an inline table or by dotted keys anywhere (at the root, under `[mcp_servers]`, or under another table that resolves to it). When in doubt, refuse `unsupported_form`: a refusal changes nothing and the operator can fix the file; a wrong edit damages it.
4. Classify a found entry by its `command` and `args` lines:
   - ours: `command` equals the executable this install writes, or any absolute path whose `args` is exactly `["attach", "--provider", "codex"]`, and every key is one the installer writes (`command`, `args`, `env` subtable, `tool_timeout_sec`, `tools.<t>.approval_mode`); any other key gives `unsupported_form` (R2-6).
   - legacy: `command` runs a Python interpreter (base name `python`, `python3` or `python3.<n>`, with or without `.exe`) and `args` contains `agent_bus.cli` and `mcp`.
   - anything else: `foreign_entry`.
5. Keep the classification's data free of values: the refusal carries only `role` and `reason`. Never put a line of the old entry into an error, a log line or a test failure message.

**Files**: `codexconfig.go` (+~70 lines).

**Validation**: the classification rows of `TestCodexConfigEntry` pass (absent, ours, legacy, foreign, inline, dotted, extra keys).

## Subtask T038 - The writer

**Purpose**: render the entry and write the file atomically, changing only the entry's lines.

**Steps**:
1. Render the entry, in this order, with TOML basic strings escaped for backslashes and quotes (Windows paths):
   ```toml
   [mcp_servers.agent-bus]
   command = "<executable>"
   args = ["attach", "--provider", "codex"]
   tool_timeout_sec = 900
   [mcp_servers.agent-bus.env]
   AGENT_BUS_CLIENT_DIR = "<client dir>"
   [mcp_servers.agent-bus.tools.join_form]
   approval_mode = "approve"
   [mcp_servers.agent-bus.tools.join_acknowledge]
   approval_mode = "approve"
   ```
   The `env` table follows R2-5 exactly: the variables the install resolved through, and nothing else. No token path, no bearer, no secret (P11). Every other tool keeps Codex's normal approval (ruling 4): write no other `tools.*` table.
2. Reinstall of our own entry (R2-6): rewrite `command`, `args`, `env` and `tool_timeout_sec`; carry over every existing `tools.<t>` table with its `approval_mode` exactly as it was, including tables the installer did not write and values the operator changed. Only when a `tools.join_form` or `tools.join_acknowledge` table is missing is it added with `"approve"`.
3. Splice: the new file is the bytes before the entry, the rendered entry, and the bytes after it. Case 1 appends, adding one newline separator only if the file does not already end with one. Compare the result with the current bytes; equal means `unchanged` and no write.
4. Legacy case: before writing, copy the whole old file to `<client state dir>/codex-config-backups/config.toml.<UTC stamp>` (stamp `20060102T150405Z`), mode 0600, read it back and compare, as `backUpSkill` does (`agentskills.go:189-209`). The client state dir is `local.ProtectedPaths()[1]` (`agentskills.go:101-102`). A failed backup refuses `unsafe_location` role `codex_config` and writes nothing.
5. Write atomically with temp file plus rename in the same directory, keeping the existing file's mode (a new file gets 0600). `platform.WriteAtomic` (`internal/platform/atomic.go:11`) takes the mode; pass the old mode. Create `<codexHome>` with `makeParents` only for case 1.
6. Run the preflight and the backup inside `check` (before the first write of the run, like the skill backups, so a refusal leaves everything as it was), and the write inside `apply`. Re-read the file in `apply` before writing; if it changed since `check`, refuse rather than overwrite (the same late rule the skills use, `agentskills.go:233-249`).

**Files**: `codexconfig.go` (+~90 lines).

**Validation**: the replace, legacy, no-op, R2-6, R2-5 and mode rows pass; the byte-for-byte diff outside the entry is empty in every row.

## Subtask T039 - `install configure --agents codex`: output, refusal, readback, vector

**Purpose**: wire the step into the command and its output, read the entry back through Codex when available, and keep the vector in step.

**Steps**:
1. In `agentsPlan` (`agentskills.go:28-41`), add the Codex entry plan; resolve `codexHome(p.home)` in `requestAgents` when `codex` is named (`:91-93`).
2. In `apply`, add `data["codex_config"] = {file, case, backup?, readback}` with paths through `platform.ToContractPath`, `backup` only for `replaced_legacy`, exactly as WP01's schema freezes it. A changed entry sets `changed`.
3. Readback: if `codex` is on PATH (`exec.LookPath`), run `codex mcp get agent-bus --json` with the same environment the install ran in, and check that `command` and `args` match what was written. A mismatch or a failed run is reported as the schema allows (WP01 froze the member; if no member exists for the readback result, report it in the the frozen `readback` member (T-3: `verified`, `could_not_check`, or `mismatch`, which is refused `unsafe_location` role `codex_config` reason `readback_mismatch` after the write, naming the backup) and tell the lead). Without `codex` on PATH, the step is `could_not_check`. Never print the readback's output.
   - In tests, put a fake `codex` script on a temp PATH that prints a fixed `example-` JSON, or leave PATH without one for the `could_not_check` row. Never run a real Codex binary in `go test`.
4. Allowlist: add `codex-home`, `codex-home/config.toml` to `want` in `TestConfigureAgentsWritesOnlyTargets` (`:482-485`), and the backup directory to the legacy row's expected listing. Existing tests that assert `p.run` output shapes gain `codex_config` only where they fail.
5. Vector `cl-install-agents` (`docs/design/slice-1-contracts/vectors/install-agents.json`): the first step now reports `codex_config` with `case` `created`, the repeat step `case` `unchanged`. Put `/data/codex_config/file` in each step's `ignore` list (paths differ by platform, as `/data/skills/<n>/file` already are, `:86-91`, `:165-170`); assert `case`. Update each step's `note` to name the risk.
   - **Fail-first**: build a `contractclock` binary from the WP base and run the slice-1 vectorgate command from `.github/workflows/ci.yml` (slice-1 job), with `nice -n 19`. `cl-install-agents` must fail only at the new `codex_config` assertions. Then build from your branch: it passes. Save both step names for the hand-off.
6. If `contract-tests.md`'s row for `install-agents.json` names only skills, amend it (sanctioned out-of-map edit, file owned by WP02).

**Files**: `agentskills.go` (+~30 lines), `agentskills_test.go`, `install-agents.json`.

**Validation**:
- [ ] `go run ./cmd/contract-test validate docs/design/slice-1-contracts` is green.
- [ ] `TestConfigureAgentsWritesOnlyTargets` is green with the new paths and nothing else.
- [ ] The vector failed on the base at `codex_config` only and passes on the branch.

## Subtask T040 - `codex.md` skill text

**Purpose**: the Codex skill tells the model what to do on `$agent-bus` (D9, D11; research R8).

**Steps**:
1. In `internal/install/skills/agent-bus/codex.md`, state: when the operator invokes `$agent-bus`, call the `join_form` tool with no arguments; never call it before the operator invokes the skill; relay the result's code, message and next step; never choose a project or role.
2. On the `acknowledgement` boundary, read the quoted instructions and call `join_acknowledge` with the digest the result names; at `hand_polling`, read the inbox with the `message_read` tool. (The shared rules live in `shared.md`, which WP08 writes; keep Codex-only facts here and do not duplicate shared ones.)
3. If `join_form` is not available in this session, say the bus is not set up for Codex in this Codex home and ask the operator to set it up (the operator docs say how), and join nothing (D9 as amended by analysis C1). The skill text must not name `install configure` or any other admin command (P18): `TestEverydaySurfacesNameNoAdminCommandOrSetting` scans it. The install command goes in README and `docs/concepts.md` (WP08).
4. Codex's entry is `$agent-bus`, a skill mention. Never write `/agent-bus` as something to type in Codex (R8: the TUI refuses it).
5. Name no admin command or setting (P18); the existing everyday-surface test reads this file. Do not number any status line (FR-009).
6. Run `<GO> test -count=1 -run 'TestAgentInstructions|TestSkillRender' ./internal/cli/ ./internal/install/`. A `TestAgentInstructions*` assertion that pins old Codex wording belongs to WP08's file (`internal/cli/agent_instructions_test.go`): if one fails, stop and tell the lead with the assertion; do not edit WP08's file.

**Files**: `codex.md` (~15 changed lines).

**Validation**: `TestSkillRender` and the everyday-surface test are green; the text says `$agent-bus`, `join_form`, `join_acknowledge` and the install command, and nothing else new.

## Subtask T041 - Cap and gates

Measure `internal/install` with the size gate, raise the `install` row by the measured delta only (expected about +160), with the reason, in the same commit as the code. Then run the gates below.

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`. The gate counts non-test `.go` lines.

- Raise a cap only by the measured delta of this WP, in the same commit as the code, with a `// measured +N: <reason>` note in the row's existing style.
- Never raise a cap ahead of its code, and never touch another package's row.
- The cap row is the sanctioned out-of-map edit (the file is owned by WP08). Record the measured count in the hand-off.

## Freeze pins (the freeze-pin rule)

This WP changes no `freeze.md` row; WP01 added D134. If you find a row must change, stop and tell the lead. If one does change, run `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin in the same commit. No file this WP owns is on the slice-4b pin list; if `TestSlice4bContractPins` moves, stop and report.

## Safety rules (every one applies)

- **Never read a real Codex home.** No test, script or manual check reads `~/.codex`, `~/.codex-work` or any `config.toml` outside a `t.TempDir()` or a scratch directory you created. The legacy shape comes from plan D7, not from a real file.
- Never print the environment: no `env`, `printenv`, `set` or `os.Environ` dump, in a shell, a test log or a failure message. Check one named variable, set or not.
- Never put a value of an old entry (env value, path, token path) into output, an error, a log or a test failure message. Failure messages name the row and the key, never the value.
- Never read credential, bearer, token or stage files. Tests make their own sentinel values.
- No live host change. Never touch the live bus, the real `~/.claude`, `~/.agents`, `~/.codex` or shell rc files. Tests use `t.TempDir()` and `t.Setenv` for `HOME`, `USERPROFILE`, `CODEX_HOME`, `AGENT_BUS_CLIENT_DIR`, `XDG_CONFIG_HOME`, `XDG_STATE_HOME`, `CLAUDE_CONFIG_DIR` and `ZDOTDIR`.
- Never run a real `codex` binary from a test. On Office4 the dotfiles shim refuses scratch homes anyway (research R5).
- Fixture values use `example-` names.
- Cite issues as `agent-bus#N`, never a bare number with a hash sign.

## Gates before `for_review`

Run all of these in the lane worktree and report each result in the hand-off. A gate you cannot run is named with the reason; it is never reported as passed.

`<GO>` is:

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local nice -n 19 go
```

1. `gofmt -l .` prints nothing. `<GO> vet ./internal/install/...` is clean, and `GOOS=windows <GO> vet ./internal/install/...` is clean (the writer handles Windows paths and modes).
2. Targeted tests: `<GO> test -p 16 -count=1 -run 'TestCodexHomePinned|TestCodexConfigEntry|TestConfigureAgents|TestSkillRender' ./internal/install/`, then the whole package `<GO> test -p 16 -count=1 ./internal/install/`.
3. Targeted tests with their tags: `<GO> test -p 16 -count=1 -tags hostedintegration ./internal/install/` (the package has `*_hostedintegration` files), and `-tags hostedintegration,contractclock` together if any install test file carries both tags.
4. Anything that counts or reads what you changed:
   - `<GO> test -count=1 -run 'TestAgentInstructions|TestEverydaySurfaces' ./internal/cli/ ./internal/wake/` (they read the skill sources)
   - `go run ./cmd/contract-test validate docs/design/slice-1-contracts`
   - `<GO> test -count=1 ./internal/contracttest/gates/`
   - `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`
   - the slice-1 vectorgate run of T039 step 5 on a `contractclock` build of the branch.
5. One untagged `<GO> test -p 16 ./...` over the whole module, green, before the WP is called verified.

Then commit with a scoped `git add` of the files you changed (no `git add -A`), run `spec-kitty agent tasks mark-status T035 T036 T037 T038 T039 T040 T041 --status done --mission operator-join-form-01MAQW4B`, and move the WP to `for_review`.

## Definition of Done

- [ ] **T035 landed first, in its own commit**, before any commit containing writer code. The hand-off gives both hashes (the T035 commit and the first writer commit) and `git log --oneline` shows the order.
- [ ] **T035 red/green evidence** is in the hand-off: `TestCodexHomePinned` failing on the Codex-home assertion before the pin (HOME already passing, stated), and passing after; `agentsFixtureEnv` pins both `CODEX_HOME` and `HOME`.
- [ ] The T035 audit lists every test file checked for the Codex install path, with the verdict; any out-of-map edit is recorded.
- [ ] `TestCodexConfigEntry` was seen failing on the base and is green: absent, identical, differing, legacy with subtables and backup at 0600, no-op second run, foreign, inline, dotted, extra keys, R2-6 policy kept, R2-5 three env rows, no value leaks, mode kept.
- [ ] `data.codex_config` matches WP01's schema (`case` `created`, `unchanged`, `replaced` or `replaced_legacy`; `backup` only with `replaced_legacy`); refusals use `unsafe_location` with role `codex_config` and reason `foreign_entry`, `unsupported_form` or `readback_mismatch` (T-3).
- [ ] Readback runs through `codex mcp get agent-bus --json` only when `codex` is on PATH, else `could_not_check`; no test runs a real Codex.
- [ ] `cl-install-agents` failed on the base at `codex_config` only and passes on the branch.
- [ ] `codex.md` says `$agent-bus`, `join_form` and `join_acknowledge`, and asks the operator to set up Codex when `join_form` is missing. It names no admin command or setting (P18, analysis C1).
- [ ] `gofmt -l` is clean; `go vet` and `GOOS=windows go vet ./internal/install/...` are clean.
- [ ] Targeted tests with their tags and one untagged `go test ./...` are green.
- [ ] The `install` cap row is raised only by the measured delta, with the reason, in the same commit as the code.
- [ ] If a `freeze.md` row changed (none expected): `TestFreezeRows -update-freeze-rows` was run and the pin committed.
- [ ] `mark-status` recorded T035 to T041 as done.

## Risks

- **A test reaches a real Codex home (plausible, destructive).** Guarded by T035's pin and guard and its audit. Any new test that runs `Configure` must go through `agentsFixture`.
- **A legacy value leaks (plausible, credential).** The legacy entry can carry a token path in `env`. The no-leak row scans every output; failure messages name keys, never values.
- **Bytes outside the entry change (plausible, destructive).** Trailing newline, CRLF line endings, comments between tables, and a final table after the entry are all fixture variants. Keep CRLF lines as CRLF; render the entry with the file's dominant line ending.
- **An unusual but valid form is edited instead of refused (rare).** Quoted keys, comments on the header line, and arrays split across lines inside the entry: when the scanner is not sure, it refuses `unsupported_form`.
- **Readback output format (rare).** `codex mcp get --json` was seen in research R5 with Codex 0.171.0 only. A different shape is reported as a failed readback, never as a pass.
- **The Windows service branch of the vector harness passes the parent environment (rare).** Recorded as a known limit (T035 step 7).
- **Unverified in this WP: per-tool `approval_mode` written as a table in `config.toml`.** Research R8 tested only the `-c` override. WP08's quickstart step 5 checks it in a scratch TUI; note it in the hand-off.

## Reviewer guidance

This is a credential and configuration WP. The reviewer brief names these properties, and the review checks each:
- **No legacy value leaks**: no env value, path or token path from an old entry appears in output, refusal data, logs or test failure messages; fixtures use only `example-` values.
- **No real Codex home touched**: `agentsFixtureEnv` pins `CODEX_HOME` and `HOME`; the guard test was red before and green after; the T035 commit precedes every writer commit; no test runs a real `codex`.
- **No byte outside the entry changes**: the byte-for-byte rows pass, the write is atomic, and the mode is kept.
- **Refuse rather than guess**: foreign, inline, dotted and extra-key entries change nothing.
- **R2-5 and R2-6**: the `env` table names only the variables the install resolved through; operator-set `approval_mode` values survive a reinstall.
- **Scope**: no change to `configure.go` beyond a call site, to `internal/platform`, or to any sandbox path check (C-003); cap delta matches a measurement and touches only `install`.
