# Implementation Plan: Join from a session: installer, launcher and project-then-role menu

**Branch**: `kitty/mission-join-from-session-01MAMWND` | **Date**: 2026-12-24 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/join-from-session-01MAMWND/spec.md`

## Branch contract

- Current branch at plan start: `kitty/mission-join-from-session-01MAMWND`.
- Planning and base branch: `feat/join-from-session`.
- Completed changes merge into `feat/join-from-session`.
- `setup-plan` reports `branch_matches_target: true`.

## Summary

`install configure --agents claude,codex` renders the embedded agent-bus skill for each named provider and writes it to that provider's user skill directory. On a blank profile it also registers the agent, by handing a registration secret file to the existing `identity.register` operation. It offers a `claude` alias and writes it only under `--alias`. A new operator command, `agent-bus claude`, starts Claude with the bus channel added to the operator's own MCP servers, and passes every other use of `claude` through untouched. `enroll advance` labels a project whose lead is vacant, puts "Lead P (vacant)" first at the role step, and joins as worker without a question when the lead is held.

The evidence behind each choice is in [research.md](research.md). Revision 1 (2026-12-24) folds the 14 findings of the post-plan review; the disposition table is research.md R12. The decisions in short:

| # | Question | Decision |
|---|---|---|
| 1 | One `/agent-bus` | The user skill alone gives `/agent-bus` in Claude Code. The installer writes no `commands/agent-bus.md`. Codex reads `~/.agents/skills/agent-bus/SKILL.md` and invokes it as `$agent-bus`. |
| 2 | Launcher argv | A start is passed through unchanged unless it is recognisably a plain interactive start. The planner walks the args to the first positional, so a subcommand after root options passes through too. Any doubt passes through. Bus flags are appended after the operator's args. See [contracts/launcher-argv.md](contracts/launcher-argv.md). |
| 2a | `--resume <id>`, `--session-id <id>` | The bus channel uses that id. No second session flag is added. Any `--session-id`, valid or not, stops the launcher from adding one. |
| 2b | `--continue`, bare `--resume`, `--resume <name>`, `--fork-session` | The session starts without the channel, with one line on stderr. Attaching is not cheap: Claude does not name the conversation before it starts. |
| 3 | Per-run MCP config | `<client state dir>/claude/<ref>.json`, mode 0600, one file per conversation. Each attached start removes its own UUID-named files there older than 30 days. |
| 4 | Codex conversation ref | The Codex skill section tells Codex to use its own `CODEX_THREAD_ID`. No code and no new command. |
| 5 | Menu change | Client side only, in `enroll advance`. The server's join menu and the wake menu do not change. The worker shortcut applies only to a fresh or demonstrably unscoped join. |
| 6 | Blank machine | `--registration-secret-file F --model M` on `install configure --agents` registers the agent through the existing operation when the profile has none. |
| 7 | Backups | Under `<client state dir>/skill-backups/`, outside every skills tree, verified before the replace. |
| 8 | Numbered exchange (D3) | A presentation rule in the shared skill text; the origin comes from the skill header. |

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library, including `embed`. `golang.org/x/sys` is already required. No new module.
**Storage**: Files only. Skills under the provider's user directory, the per-run MCP config under the client state directory, an optional block in a shell rc file. No store change and no migration.
**Testing**: `go test ./...`; the contract vector harness in `internal/contracttest`; the gates in `internal/buildgate` and `internal/contracttest/gates`. A fake `claude` program records its argv for launcher tests.
**Target Platform**: Linux, macOS and Windows (C-004).
**Project Type**: single Go module, one binary.
**Performance Goals**: The launcher adds no network request and no provider call before it starts `claude`. A pass-through start reads at most the client config.
**Constraints**: Size caps in `internal/buildgate/gates_test.go` are exact today, so every package that grows raises its cap by the measured delta in the same commit. Skill text never names an admin command (C-003). No live host changes (C-002).
**Scale/Scope**: Three code packages grow (`internal/install`, `internal/cli` with `cmd/agent-bus`, `internal/launcher`), plus the slice-1 contract documents. Estimated 775 non-test lines.

## Charter Check

*Checked before research and again after the design. No violation, so Complexity Tracking is empty.*

| Principle | How the plan meets it |
|---|---|
| P1 Deterministic core | Lead vacancy, the worker choice and the role order are computed by `enroll advance` and handed back as exact commands. The agent never infers vacancy from prose. The one judgment left to the agent is asking the operator before taking lead (D1). |
| P2 Contracts first | The contract package lands first: freeze row D133, `surfaces.md`, the `install.configure` response schema and the new vectors. |
| P3 One writer | The installer is the only writer of the installed skills and the alias block. The launcher is the only writer of the per-run MCP config. |
| P5 Idempotent | A repeat install changes no file. The per-run config for a ref is rewritten with identical bytes. The alias block is replaced in place, never appended twice. |
| P6 Honest results | `install configure` returns `unchanged` when nothing changed and names every file with its result. A start without the channel says so in one line. |
| P8 Small surfaces | One new command (`claude`), four new options on an existing command. Registration reuses the existing operation. No new `install skill` command (D91 stays deferred). |
| P11 Least privilege, no secrets | The launcher never reads a bearer. The render takes four allowlisted inputs. The rendered skill, the backups, the MCP config and the alias hold no credential; a test with a distinct sentinel per secret input proves it for each output. The operator bearer and the agent's base credential stay separate. |
| P12 Few dependencies | No new module, so the supply-chain section of the runbook does not apply. |
| P17 One system | The launcher and installer are commands of the one binary, not host scripts. |
| P18 Admin off agent surfaces | `install configure` stays admin and is not named in skill text. `claude` is operator-class. |
| Lean rule | Rare argv forms and rare file states are listed as known limits in research.md, each in one line, with no code. |

**Posture**: `lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e`. The block is pasted verbatim into every reviewer and test-author prompt.

## Project Structure

### Documentation (this mission)

```
kitty-specs/join-from-session-01MAMWND/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── launcher-argv.md
│   ├── install-configure-agents.md
│   └── enroll-menu-d133.md
└── tasks.md             # written by /spec-kitty.tasks, not by this command
```

### Source Code (repository root)

```
cmd/agent-bus/
└── main.go                          # pre-dispatch of "claude", next to "attach" and "launch-child"

internal/launcher/
├── plain.go                         # NEW: the argv planner (pure, no I/O)
├── replace_unix.go                  # NEW: exec that replaces the process
└── replace_windows.go               # NEW: spawn, wait, return the exit code

internal/cli/
├── claude.go                        # NEW: the "claude" entry: config, ref, MCP config, prune, start
├── commands.go, help.go             # the "claude" row (operator), the two new install.configure options
├── render.go                        # text output of install configure with --agents
└── enroll.go                        # project labels, role order, worker choice

internal/install/
├── skills.go                        # NEW: go:embed of skills/agent-bus/*.md and the renderer
├── agentskills.go                   # NEW: targets, containment, compare, mode check, verified backup, atomic write
├── alias.go                         # NEW: the alias line, the rc file, the marked block
├── configure.go                     # --agents, --alias and the registration handoff; the new data fields
└── skills/agent-bus/{shared,claude,codex}.md   # text: ask before lead, where the ref comes from

internal/buildgate/gates_test.go     # one cap line per package that grows

docs/design/slice-1-contracts/
├── freeze.md                        # row D133; "Amended by D133" on D107 and D91
├── surfaces.md                      # enrolment: the lead sentence, the Fallback paragraph and step 5; install configure; the CLI table; the new "claude" section
├── schemas/cli/install.configure.response.schema.json
└── vectors/                         # new vectors; cl-enroll-boundary step 5; see contracts/enroll-menu-d133.md
```

**Structure Decision**: The existing single-module layout. The argv planner lives in `internal/launcher` because that package already owns the provider's argument vector (`ProviderArgs`) and imports only `internal/contract`. The entry that touches the client profile lives in `internal/cli`, as `launch-child` does. Skill rendering and file writing live in `internal/install` beside the sources, so the skill-text guard (`internal/wake/surface_test.go`) keeps finding them at `internal/install/skills`.

## Size caps (estimates, non-test `.go` lines)

The gate counts only non-test `.go` lines. Every cap equals its measured size today. The gate demands exact equality only for `launcher` and `contract`; the other packages must not exceed their cap. Under the project rule a cap still moves only by the measured delta, with the reason, in the commit that adds the lines. Revision 1 raised the estimates for the folded findings; no cap is raised ahead of its code.

| Package (cap today) | Estimate | What for |
|---|---|---|
| `launcher` (1330, exact) | +180 | argv planner with the positional walk and value table about 145; process replace and spawn about 35 |
| `cli` with `cmd/agent-bus` (12375) | +195 | `claude` entry with the restricted prune and the environment rule about 105; registry, class and help rows about 10; `install configure` text output about 25; enrol menu with the shortcut guard about 40; the exported register entry about 10; main dispatch about 5 |
| `install` (10422) | +400 | embed and render about 45; skill targets, containment, mode check, verified backup and write about 160; alias with quoting and `ZDOTDIR` about 95; configure wiring about 55; registration handoff about 45 |
| `membership` (7228), `wake` (3330), `contract` (1752, exact), `platform` (2085) | 0 | The menu change is client side. No new refusal code. `common.schema.json` is not edited. Existing atomic-write and owner-only helpers are reused. |

Total: about +775 (was +620). The `.md` skill sources and all tests are outside the count.

**Order of shared cap lines**, so each package of work pays its own measured delta: `install` is raised by B, then E. `cli` is raised by D, then F, then E. `launcher` is raised by C only.

## Test budget

**Layers.**

| Layer | What it covers | Where |
|---|---|---|
| L1 unit, pure | Launcher argv plan (one table; terminal state is an input). Skill render order and byte stability. Alias block text. Menu labels, order and the worker choice. | `internal/launcher`, `internal/install`, `internal/cli` |
| L2 package, scratch directories | `install configure --agents [--alias]` end to end in a temporary home. `agent-bus claude` against a fake `claude` that records its argv and environment and exits with a chosen code: process replacement in a subprocess on Unix, spawn-and-wait on Windows. | `internal/install`, `internal/cli` |
| L3 contract vectors | Operator-visible output only: the `install configure` fields and the enrol menu with a vacant and a held lead. | `docs/design/slice-1-contracts/vectors` |
| L4 gates | Command table, surface classes, help, freeze-row pins, frozen fields, size caps, the skill-text guard. Existing tests; only their pins change. | `internal/cli`, `internal/contracttest/gates`, `internal/buildgate`, `internal/wake` |
| Manual, scratch HOME | What only the real providers can show: one `/agent-bus` in the picker, also with a hand-made command file; a seeded second MCP server still present; the numbered exchange; `$agent-bus` in Codex. | [quickstart.md](quickstart.md) |

**One owning test per behaviour.** Each names the risk it guards.

| Behaviour | Owning test (layer) | Risk guarded |
|---|---|---|
| FR-001, NFR-002 render | `TestSkillRender` (L1) | Wrong section order, or bytes that differ between runs |
| FR-002 targets and output fields | `TestConfigureAgents` (L2) | A skill lands in the wrong tree, or a second `/agent-bus` entry is written |
| FR-002 unchanged without `--agents` | existing `configure_test.go` cases, unedited | The new options change today's behaviour |
| FR-003 repeat run | `TestConfigureAgentsRepeat` (L2) | A repeat run rewrites files |
| FR-004, FR-011 argv | `TestPlainArgs` (L1, one table). Rows include every subcommand alone and after a value option, a missing and a malformed `--session-id`, and stdout not a terminal. | An everyday `claude` use breaks behind the alias |
| FR-004 start, exit code, MCP config, environment | `TestClaudeStart` (L2). The planner is given "terminal", so the attached path really runs. It checks the attached argv, the variable set when attached and removed otherwise, and the provider's exit code, through process replacement (Unix) and spawn-and-wait (Windows). | The session starts without the channel, the exit code is lost, or a child takes an outer conversation |
| FR-004 prune | a case in `TestClaudeStart` | The prune removes a file that is not the launcher's |
| FR-005 alias block | `TestAliasBlock` (L1), plus one case that sources the scratch rc in a real shell with a spaced executable path (skipped where no zsh or bash exists) | Two blocks, a changed rc file outside the block, or an alias that splits the path |
| FR-007, FR-008 menu | `TestEnrollMenuLeadVacancy` (L1) | Lead offered while held, or a worker default while lead is vacant |
| Worker shortcut guard | one recovery row in the existing menu test: a cancel marker keeps `named_role` `lead`, lead held, worker open | A returned worker command overwrites a role the operator authorised |
| Registration handoff | `TestConfigureAgentsRegisters` (L2): none + file gives `registered`; present gives `present` and the file is not read; none and no file gives `missing` with the command | A blank machine cannot join, or a registration use is spent twice |
| FR-009 and D3 wording | `TestAgentInstructionsAskBeforeLead` and `TestAgentInstructionsNumberedExchange` (existing wording-test file) | The skill lets an agent take lead alone, or picks for the operator |
| FR-010 | `TestFreezeRows`, `TestFrozenFields`, `TestCommandTable` (L4) | A contract change without its row and pin |
| Operator-visible shapes | vectors `cl-install-agents`, `cl-enroll-lead-vacant`, `cl-enroll-lead-held`; `cl-enroll-boundary` step 5 with `--role worker` (L3) | Output drifts from the schema |

**Must-cover security cases.** One test each; none is optional.

| Case | Test | How it proves it |
|---|---|---|
| No credential in any written file or output | `TestConfigureAgentsHasNoSecrets` (install); the same assertion inside `TestClaudeStart` | Three distinct sentinels: the operator bearer, the trust-root bytes and the registration secret. Each is searched for in the rendered skills, the backup, the alias block, the per-run MCP config, the provider argv, and the installer's and launcher's stdout and stderr, on a success and on one refusal. The bearer store and the copied trust root are the only places they may be. |
| Backup before replacing a differing file | `TestConfigureAgentsBacksUp` | A hand-made `SKILL.md` is placed first. After the run the backup holds its exact bytes, is owner-only, lies outside every skills tree, and the result names it. A second case makes the backup directory unwritable: the run refuses and the original file is byte-for-byte intact. |
| Owner-only modes | `TestConfigureAgentsModes`; the mode assertion in `TestClaudeStart` | Each written file and each created parent passes the platform owner check (0600 and 0700 on Unix, the DACL check on Windows). A target with the right bytes and mode 0644 comes back `repaired` and owner-only. |
| Nothing outside the target directories | `TestConfigureAgentsWritesOnlyTargets` | The temporary home is listed before and after; the set of new or changed paths equals the expected set. A link at each level of the chain (`skills`, `skills/agent-bus`, `SKILL.md`; a junction on Windows) is refused with `unsafe_location` and nothing is written through it. A destination that overlaps the trust-root or a secret input is refused. |
| The alias is written only with `--alias` | `TestAliasOnlyWithFlag` | Without the flag the rc file's bytes are unchanged. With it there is one block. A repeat adds none. |

**Not tested**: Claude Code's and Codex's own behaviour (skill discovery, MCP loading, argument parsing). The manual quickstart checks them once in a scratch HOME. Rare argv forms in the known-limits list get no test.

## Implementation Concern Map

`/spec-kitty.tasks` decides the final split. The file lists are disjoint except for `internal/buildgate/gates_test.go`, where each package that grows edits its own cap line (the precedent of earlier missions).

### IC-01 — Contract deltas

- **Purpose**: Publish the changed contract before the code: row D133, the amended sentences, the schema, the CLI table rows and the new vectors.
- **Relevant requirements**: FR-010; the contract side of FR-002, FR-004, FR-005, FR-007, FR-008.
- **Affected surfaces**: `docs/design/slice-1-contracts/freeze.md`, `surfaces.md` (the lead sentence, the Fallback paragraph and step 5 of the enrolment algorithm, `install configure`, the CLI table, the `claude` section), `contract-tests.md`, `schemas/cli/install.configure.response.schema.json`, new vector files `vectors/install-agents.json` and `vectors/enroll-lead.json`, `vectors/cli-local.json` (`cl-enroll-boundary` step 5 gains `--role worker`), `internal/contracttest/gates/testdata/freeze-rows.txt`, `frozen-vector-ids.txt`, and any pin over the files edited here.
- **Sequencing/depends-on**: none.
- **Risks**: Every schema change stays inside the install schema; `common.schema.json` is hashed by the slice-4b pin and loaded by the wake tools, so it is not edited. If a later need forces a common-schema change, this concern owns that pin. Details in [contracts/enroll-menu-d133.md](contracts/enroll-menu-d133.md).

### IC-02 — Skill sources and renderer

- **Purpose**: Embed the three sources and render one `SKILL.md` per provider with D91's order. Add the skill text this mission needs: the numbered exchange (D3), ask before lead (D1), and where the conversation reference and the origin come from.
- **Relevant requirements**: FR-001, FR-009, NFR-002, C-003; decision D3.
- **Affected surfaces**: `internal/install/skills.go` (new) and its test; `internal/install/skills/agent-bus/shared.md`, `claude.md`, `codex.md`; `internal/cli/agent_instructions_test.go`.
- **Sequencing/depends-on**: none.
- **Risks**: The header must name the executable as invoked, not the symlink-resolved path, or the skill points at one release directory and goes stale at the next update. The render takes four inputs only (provider, hat, origin, executable). The text names no installer command and no admin setting.

### IC-03 — Launcher argv planner and process replace

- **Purpose**: Decide, from the operator's args and whether standard output is a terminal, between pass-through, an attached start and a start without the channel, and build the final argv and the environment rule.
- **Relevant requirements**: FR-004, FR-011, C-004.
- **Affected surfaces**: `internal/launcher/plain.go`, `replace_unix.go`, `replace_windows.go` (all new) and tests.
- **Sequencing/depends-on**: none.
- **Risks**: Any doubt resolves to pass-through. The planner holds no list of Claude subcommands; its value table fails toward pass-through when it is stale. The terminal check is an input (`launcher.Interactive`), so tests can drive the attached path.

### IC-04 — The `claude` command

- **Purpose**: The entry point: read the client config, take the plan from IC-03, write the per-run MCP config, prune old ones within the verified directory, set or remove `AGENT_BUS_CONVERSATION`, start the provider.
- **Relevant requirements**: FR-004, FR-006, FR-011, NFR-001.
- **Affected surfaces**: `internal/cli/claude.go` (new) and test; the `claude` row and class in `internal/cli/commands.go`, `help.go` and `commands_test.go`; `cmd/agent-bus/main.go`, `main_test.go`.
- **Sequencing/depends-on**: IC-03.
- **Risks**: A pass-through start must not need a client config and must print nothing.

### IC-05 — Installer: `--agents` and `--alias`

- **Purpose**: Register the agent on a blank profile through the existing operation, write each named provider's skill safely, report every file, offer the alias and write it only on request.
- **Relevant requirements**: FR-002, FR-003, FR-005, FR-006, NFR-001, C-004; SC-001.
- **Affected surfaces**: `internal/install/configure.go`, `configure_test.go`, `agentskills.go` and `alias.go` (new) and tests; `internal/cli/render.go` (text output); the `install.configure` option string in `internal/cli/commands.go` **and its row in `internal/cli/commands_test.go`**; the small exported entry in `internal/cli` that runs `identity.register`.
- **Sequencing/depends-on**: IC-02 for the renderer; IC-04 and IC-06, because all three edit `internal/cli` files and its cap line, in that order.
- **Risks**: Every check (unknown provider, containment, overlap with inputs, unsupported shell under `--alias`) runs before the first write. The rc file keeps its mode. Without `--agents` the result keeps today's data type, so the existing `configure_test.go` helper and cases stay as they are. The operator bearer and the registration secret are never mixed: the secret goes only to the existing operation.

### IC-06 — Enrol menu

- **Purpose**: Project labels with a vacant lead, "Lead P (vacant)" first at the role step, the worker choice when the lead is held.
- **Relevant requirements**: FR-007, FR-008.
- **Affected surfaces**: `internal/cli/enroll.go`, `enroll_request.go` and the enrol tests in `internal/cli` and `internal/api`.
- **Sequencing/depends-on**: none in code. It edits the `cli` cap line after IC-04 and before IC-05.
- **Risks**: D107's guard stays: no join is sent outside the last named scope unless the command run names it. The worker choice is always a command that names `--role worker`, and it is handed back only for a fresh or demonstrably unscoped join. A recovery, a digest retry or a remembered scope keeps D107's fallback.

### IC-07 — Integration, caps and the PR report

- **Purpose**: Re-measure every cap on the integrated branch, run all vectors and gates, run the manual quickstart in a scratch HOME, and write the PR report.
- **Relevant requirements**: FR-010, C-002, C-005, C-006, SC-001 to SC-007.
- **Affected surfaces**: `internal/buildgate/gates_test.go`; the PR description.
- **Sequencing/depends-on**: IC-01 to IC-06.
- **Risks**: The PR report must carry the notes in quickstart.md section 5: the `--continue` and bare `--resume` limit in operator words, the exact edit to the operator's own `claude` shell wrapper (D2), the steps for more than one Claude config tree (C-006), and the result of the picker check with a hand-made command file.

### Decomposition sketch

| Package | Concerns | Can start | Cap lines it edits |
|---|---|---|---|
| A. Contracts | IC-01 | first | none |
| B. Skill sources and renderer | IC-02 | with A | `install` |
| C. Argv planner | IC-03 | with A | `launcher` |
| D. `claude` command | IC-04 | after C | `cli` |
| F. Enrol menu | IC-06 | after D | `cli` |
| E. Installer and registration handoff | IC-05 | after B and F | `install`, `cli` |
| G. Integration and report | IC-07 | last | re-measure only |

Ownership notes: D owns the `claude` row of `commands.go` and `commands_test.go`; E owns the `install.configure` option string and its test row, and runs after D, so the command-table test is never left red. Each package raises only its own measured delta.

## Complexity Tracking

No charter violation to justify.
