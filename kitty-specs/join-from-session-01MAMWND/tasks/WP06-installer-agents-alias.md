---
work_package_id: WP06
title: Installer agents, alias and registration handoff (IC-05)
dependencies:
- WP01
- WP02
- WP05
requirement_refs:
- FR-002
- FR-003
- FR-005
- FR-006
- NFR-001
- NFR-002
- C-004
- SC-005
- SC-006
planning_base_branch: feat/join-from-session
merge_target_branch: feat/join-from-session
branch_strategy: Planning artifacts for this mission were generated on feat/join-from-session. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/join-from-session unless the human explicitly redirects the landing branch.
subtasks:
- T029
- T030
- T031
- T032
- T033
- T034
- T035
- T036
- T037
phase: Phase 3 - Installer
history:
- at: '2026-12-24T21:21:51Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/agentskills.go
- internal/install/agentskills_test.go
- internal/install/alias.go
- internal/install/alias_test.go
- internal/cli/agent_register.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/install/configure.go
- internal/install/configure_test.go
- internal/install/agentskills.go
- internal/install/agentskills_test.go
- internal/install/alias.go
- internal/install/alias_test.go
- internal/cli/render.go
- internal/cli/render_test.go
- internal/cli/agent_register.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP06 - Installer agents, alias and registration handoff

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

`install configure --agents claude,codex` registers the agent on a blank profile through the existing operation, writes each named provider's rendered skill safely, reports every file, offers the `claude` alias, and writes the alias only under `--alias`. Without `--agents` the command behaves exactly as today.

This is plan package E. It is the largest work package of the mission (about 400 non-test lines and the five must-cover security tests). Take the subtasks in order; the red-first tests come first.

Read first:
- `kitty-specs/join-from-session-01MAMWND/contracts/install-configure-agents.md` (the whole contract: grammar, order of work, registration table, files, existing-file table, backups, containment, alias, output, refusals, "Never").
- `kitty-specs/join-from-session-01MAMWND/spec.md` FR-002, FR-003 **with the dated correction of 2026-12-24** (backups go to `<client state dir>/skill-backups/<provider>-<12hex>.md`, never next to the file; the `repaired` result), FR-005, FR-006, NFR-001.
- `kitty-specs/join-from-session-01MAMWND/research.md` R1, R2, R8, R10, R11; `kitty-specs/join-from-session-01MAMWND/data-model.md`.
- `kitty-specs/join-from-session-01MAMWND/plan.md`, "Must-cover security cases".
- `internal/install/configure.go`, `wakeconfig.go` (owner-only parents, atomic publish), `internal/platform/owner_unix.go` (`openOwnerOnlyAt`, the no-follow pattern), `internal/install/seatadd.go` (the existing registration hand-back), `internal/cli/secrets.go` and `bearers.go` (how `identity.register` reads the secret file and stores the base credential).
- WP02's `internal/install/skills.go` (the renderer) and WP04's exported executable function.

Requirements: FR-002, FR-003, FR-005, FR-006, NFR-001, NFR-002, C-004; SC-005, SC-006.

## Branch Strategy

- Planning/base branch: `feat/join-from-session`. Final merge target: `feat/join-from-session`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP06 --agent <name> --mission join-from-session-01MAMWND`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- This is a security and credential work package: the reviewer's brief names the security properties listed under "Tests this WP owns".
- Run no Spec Kitty command beyond what the WP lifecycle needs (claim, `mark-status`, move to `for_review`). Do not run tasks, analyze, accept, consolidate or any mission-level command.
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output. Do not work around it.
- Never push to `main`, never `git stash` (use `git show HEAD:path` or a scratch worktree for baselines).
- Questions for Kent go to the lead, never to Kent directly.

## Owned files (exact; disjoint from every other WP)

- `internal/install/configure.go`
- `internal/install/configure_test.go` (its existing cases and helper stay as they are)
- `internal/install/agentskills.go`, `internal/install/agentskills_test.go` (new)
- `internal/install/alias.go`, `internal/install/alias_test.go` (new)
- `internal/cli/render.go`, `internal/cli/render_test.go` (text output)
- `internal/cli/agent_register.go` (new: the small exported entry that runs `identity.register`)

**Sanctioned out-of-map edits, by the plan's ownership note** (record each in the hand-off):
- `internal/cli/commands.go`: the `install.configure` option string gains `[agents:LIST] [alias] [registration-secret-file:F] [model:M]`. One hunk; touch nothing else in the file. WP04 owns the file and has finished before you start.
- `internal/cli/commands_test.go`: the one `install.configure` row of `TestCommandTable`, in the same commit, so the command-table test is never red.
- `internal/buildgate/gates_test.go`: your own cap rows (see "Size caps").
- If the `cl-install-agents` vector WP01 wrote is wrong against the contract, correct the vector and say exactly what changed and why.

Not yours: `internal/install/skills.go` and the `.md` sources (WP02), `internal/cli/claude.go` (WP04), `internal/cli/enroll.go` (WP05).

## Tests this WP owns (from the plan's test budget)

| Test | Layer | Risk it guards | Red first? |
|---|---|---|---|
| `TestConfigureAgentsHasNoSecrets` (must-cover 1) | L2 | A credential reaches a skill, a backup, the alias block or the output | **yes, security** |
| `TestConfigureAgentsBacksUp` (must-cover 2) | L2 | A differing file is replaced without a verified backup (data loss); a backup is listed as a second skill | **yes, data loss** |
| `TestConfigureAgentsModes` (must-cover 3) | L2 | A written file or created parent is readable by others | **yes, security** |
| `TestConfigureAgentsWritesOnlyTargets` (must-cover 4) | L2 | A write lands outside the target directories, or through a link | **yes, security** |
| `TestAliasOnlyWithFlag` (must-cover 5) | L2 | The rc file is changed without `--alias` | **yes, security** |
| `TestConfigureAgents` | L2 | A skill lands in the wrong tree, or a second `/agent-bus` entry is written (FR-002) | no |
| `TestConfigureAgentsRepeat` | L2 | A repeat run rewrites files (FR-003, NFR-002) | no |
| `TestConfigureAgentsRegisters` | L2 | A blank machine cannot join, or a registration use is spent twice | no |
| `TestAliasBlock`, plus one case that sources the scratch rc in a real shell with a spaced executable path (skipped where no zsh or bash exists) | L1 | Two blocks, a changed rc file outside the block, or an alias that splits the path (FR-005) | no |
| Existing `configure_test.go` cases, unedited | L2 | The new options change today's behaviour | they stay green throughout |
| Vector `cl-install-agents` (written by WP01; made green here) | L3 | Output drifts from the schema | red on the base by design |

**Red first**: write the five must-cover tests, with the three-sentinel scan, before the code they guard, and see each fail for the right reason. Each test starts with a `// Risk:` comment. One owning test per behaviour; do not repeat an assertion in two tests.

**The three-sentinel secret scan** (`TestConfigureAgentsHasNoSecrets`): three distinct sentinel values, one as the operator bearer (in a bearer file), one as the trust-root bytes, one as the registration secret (in a secret file). Run one success (with a differing skill in place, so a backup is made, and with `--alias`) and one refusal. Search for each sentinel in: both rendered skills, the backup, the alias block and the whole rc file, the installer's stdout and stderr in text and `--json` form, and every new or changed file under the scratch home other than the bearer store and the copied trust root. Those two are the only places a sentinel may be. Also assert that no path of a credential file appears in a skill, a backup name, the alias block or the output.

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

## Subtask T029 - The five must-cover tests, written first

**Purpose**: fix the security and data-loss properties before any write code exists.

**Fixture**: one helper in `agentskills_test.go` that builds a scratch profile: `t.TempDir()` as `HOME`; `t.Setenv` for `HOME`, `AGENT_BUS_CLIENT_DIR`, `CLAUDE_CONFIG_DIR`, `ZDOTDIR`, `SHELL` and the XDG variables; a trust-root file; a bearer file; a stub for `identity.register` (see T034) so no network is used. It returns the options map for `Configure`. Do not change the existing helper in `configure_test.go`.

**The tests** (exact content in the plan's table "Must-cover security cases"):
1. `TestConfigureAgentsHasNoSecrets`: as described above.
2. `TestConfigureAgentsBacksUp`: a hand-made `SKILL.md` is placed first. After the run the backup holds its exact bytes, is owner-only, lies under `<client state dir>/skill-backups/` and under no skills tree, is not named `SKILL.md`, and the result names it. Second case: the backup directory is unwritable; the run refuses with `unsafe_location`, role `skill_backup`, and the original file is byte-for-byte intact.
3. `TestConfigureAgentsModes`: each written file and each created parent passes the platform owner check (0600 and 0700 on Unix; the DACL check on Windows). A target with the right bytes and mode 0644 comes back `repaired` and owner-only. An existing directory keeps its mode.
4. `TestConfigureAgentsWritesOnlyTargets`: list the scratch home before and after; the set of new or changed paths equals the expected set. A link at each level of the chain (`skills`, `skills/agent-bus`, `SKILL.md`; a junction on Windows) is refused with `unsafe_location`, role `skill`, and nothing is written through it. A destination that overlaps the trust-root file or a secret input is refused. No `commands/agent-bus.md` is created, read or removed (place one by hand and check its bytes and modification time after the run).
5. `TestAliasOnlyWithFlag`: without the flag the rc file's bytes are unchanged and `alias.state` is `offered`. With it there is one block and the state is `applied`. A repeat adds none and reports `unchanged`.

**Validation**:
- [ ] All five fail before T031 to T035 (not merely fail to compile: stub the entry so they reach their assertions, or note which fail at build).
- [ ] No test touches a path outside `t.TempDir()`.

## Subtask T030 - Options, grammar and the checks that run before any write

**Steps**:
1. In `Configure`: parse `--agents` (`claude`, `codex` or both, comma separated, any order; output order is `claude`, then `codex`), `--alias`, `--registration-secret-file`, `--model`.
2. Refuse with `usage_invalid`, before any write: an unknown or empty provider name; `--alias` without `claude`; `--alias` with a shell other than zsh or bash, or on Windows; a relative `CLAUDE_CONFIG_DIR`; one of `--registration-secret-file` and `--model` without the other, or either without `--agents`.
3. **Order of work** (contract): every check; then the client config, as today; then registration; then the skills; then the alias. Nothing is written if a check fails. Containment and overlap checks (T031) are checks, so they run before the client config is written.
4. Without `--agents`, the code path, the result type (`map[string]string`) and the output are exactly today's. The existing tests and the three existing install vectors prove it.
5. Out-of-map hunk: the `install.configure` option string in `internal/cli/commands.go` and its row in `commands_test.go` (see "Owned files").

## Subtask T031 - `agentskills.go`: targets, containment, compare, write

**Steps**:
1. Targets. Claude: `<tree>/skills/agent-bus/SKILL.md`, where `<tree>` is `$CLAUDE_CONFIG_DIR` when set (it must be absolute), otherwise `<home>/.claude`. Codex: `<home>/.agents/skills/agent-bus/SKILL.md`. `<home>` is `platform.ClientHome()`. One run writes to one Claude tree, and the output names it.
2. Containment, for each destination: every path component below the selected root (`<tree>`, or `<home>/.agents`) down to `SKILL.md` is a real directory or regular file: not a symlink and, on Windows, not a junction or other reparse point. Follow the no-follow pattern of `openOwnerOnlyAt`. Failure: `unsafe_location`, `{"role":"skill"}`.
3. Overlap: no destination is, contains or is inside the trust-root file, the operator bearer file, the registration secret file, the client config directory or the client state directory; the two skill destinations do not overlap each other.
4. Existing-file table:
   - absent: write, `created`;
   - same bytes, owner-only: nothing, the modification time is untouched, `unchanged`;
   - same bytes, readable or writable by others: rewrite owner-only, `repaired`;
   - different bytes: back up, verify, replace, `replaced` with `backup`.
5. Write atomically and owner-only (0600), with created parents 0700, using the existing helpers (`platform.WriteAtomic` or the strict form, `CreateOwnerOnlyDir`, `makeParents` in `wakeconfig.go`). Add no new write primitive. An existing directory keeps its mode.
6. The bytes come from WP02's renderer with exactly four inputs: provider, hat, origin, and the executable from WP04's function (as invoked, absolute, symlinks not resolved).
7. No `commands/agent-bus.md` is written, read or removed (research.md R1).

## Subtask T032 - Verified backups

**Steps**:
1. Path: `<client state dir>/skill-backups/<provider>-<first 12 hex of the old content's SHA-256>.md`. This is the FR-003 correction of 2026-12-24: never next to the file, never under a skills tree, never named `SKILL.md`.
2. Directory and file are owner-only.
3. Before the target is replaced, read the backup back and compare it with the old bytes. If it cannot be written or verified, refuse with `unsafe_location`, `{"role":"skill_backup"}`; the original file is untouched.
4. Every differing file is backed up, including one an earlier version of the installer wrote. The name comes from the content, so the same old content is stored once; an existing backup with the same name and bytes is reused.
5. Backups are never removed (known limit).

## Subtask T033 - `alias.go`: the line, the rc file, the marked block

**Steps**:
1. The block:

   ```text
   # >>> agent-bus claude alias >>>
   alias claude=<Q>
   # <<< agent-bus claude alias <<<
   ```

2. `<Q>` in two steps, so a path with spaces or quotes stays one word: quote the executable and `claude` each as one shell word (`cli.ShellCommand`, in `internal/cli/governance_convert.go`), then quote that whole text once more as the alias value. For `/opt/agent bus/agent-bus` the line is `alias claude=''\''/opt/agent bus/agent-bus'\'' '\''claude'\'''`. `TestAliasBlock` pins this exact line.
3. The rc file, from the base name of `$SHELL`: zsh gives `$ZDOTDIR/.zshrc` when `ZDOTDIR` is set, otherwise `<home>/.zshrc`; bash gives `<home>/.bashrc`; any other shell gives none (the line is shown, and `--alias` is refused). Read the two variables by name only.
4. With `--alias`: an rc file without the block gains it at the end; a block with the same line is left alone (`unchanged`); a block with another line is replaced in place. Bytes outside the block never change. The rc file keeps its mode; a new one is created 0600.
5. Under `--alias`, an rc file that is a symlink or not a regular file is refused: `unsafe_location`, `{"role":"rc_file"}`.
6. States: `offered` (not written), `applied`, `unchanged`, `unavailable` (Windows; no `line`). On Windows the alias is not offered.
7. `TestAliasBlock` (L1): the line for a plain and a spaced path; append, leave alone, replace in place; bytes outside the block equal before and after. One more case sources the scratch rc in a real shell (`zsh -ic` or `bash -ic`, with `HOME` and `ZDOTDIR` scratch and a fake `claude`-named launcher) and checks the alias expands to two words; skip it where neither shell exists.

## Subtask T034 - Registration handoff

**Steps**:
1. `internal/cli/agent_register.go`: one small exported entry (about 10 lines) that runs the existing `identity.register` operation through its existing code path and attempt record, given the secret file path, the provider and the model; and, if none exists, one exported read that says whether the profile has a base credential. No second implementation of registration.
2. In `Configure`, after the client config is written:
   - a base credential exists: do nothing, **do not read the secret file**, `registration` is `present`;
   - none, and the file is given: run the entry with provider `claude_code` when `claude` is named, otherwise `codex`, and model `M`; `registration` is `registered`;
   - none, and no file: `registration` is `missing`, with `registration_command` `agent-bus identity register --registration-secret-file <FILE> --provider claude_code --model <MODEL>` (the existing hand-back in `seatadd.go`).
3. The secret is read from its file by the existing operation only. The installer never takes it as an argument value, never prints it and never copies it. The operator bearer and the base credential stay separate entries of the bearer store.
4. A refusal from `identity.register` is returned as this command's refusal, with its code. The config is already written; a rerun is safe.
5. `TestConfigureAgentsRegisters`: none + file gives `registered`; present gives `present` and the file is not read (make the file unreadable or absent and expect success); none and no file gives `missing` with the command. The test stubs the HTTP side (see how `internal/cli` tests stub the transport); it makes no live call.

## Subtask T035 - Output: data fields, codes and text

**Steps**:
1. With `--agents`, `data` gains `executable`, `registration`, `registration_command` (only with `missing`), `claude_config_dir` (when `claude` is named), `skills` (one item per provider: `provider`, `file`, `result`, `backup` only with `replaced`), and `alias` (when `claude` is named). Paths are contract paths (`platform.ToContractPath`), as `wake_config_file` is today. The shape must validate against WP01's schema.
2. Code `ok` when anything changed (config, registration, a skill, the alias), otherwise `unchanged`.
3. `internal/cli/render.go`: the text output adds one line per skill, the registration line and the alias lines, in the form the contract shows under "Text output". The alias text says the alias was not applied, names the rc file, and shows the exact line. On Windows it says the alias is not offered.
4. One text-output case in `render_test.go`. `TestConfigureAgents` checks the `--json` fields and the targets; `TestConfigureAgentsRepeat` checks that a second run changes no file (compare bytes and modification times) and reports `unchanged` for the command and for each skill.

## Subtask T036 - The vector on a real binary

Build a `contractclock` binary and run the slice-1 vectors with the real-binary vectorgate (the slice-1 command from `.github/workflows/ci.yml`, or the project's CI-faithful recipe; `nice -n 19`). `cl-install-agents` must be green, with the three existing install vectors and the three enrol vectors. Report the run in the hand-off with its exact command.

## Subtask T037 - Caps and gates

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`. The gate counts non-test `.go` lines. `launcher` and `contract` must equal their cap exactly; every other package must not exceed its cap.

- Raise a cap only by the measured delta of this WP, in the same commit as the code, with a `// measured +N: <reason>` comment in the row's existing style.
- Never raise a cap ahead of its code, and never touch another package's row.
- The cap rows are the one file shared between work packages. It is not in this WP's `owned_files`; the edit to your own row is the sanctioned out-of-map edit. Record it in the hand-off with the measured count.
- This WP raises two rows, each by its own measured delta: `install` (on top of WP02's value; plan estimate about +355 for targets, containment, backup, write, alias, configure wiring and the handoff) and `cli` (on top of WP05's value; plan estimate about +35 for the text output and the exported register entry).
- This is the last raise of both rows in the mission. Report both measured counts.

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

1. `gofmt -l .` prints nothing. `<GO> vet ./internal/install/ ./internal/cli/` is clean.
2. Targeted tests of the touched packages: `<GO> test -p 16 -count=1 ./internal/install/ ./internal/cli/`.
3. Anything that counts the touched packages:
  - `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate` (`install` and `cli` equal their new caps)
  - `<GO> test -count=1 ./internal/wake/` (the skill-text guard: the installed skill text names no admin command, and the installer is admin)
  - `<GO> test -count=1 ./internal/contracttest/gates/` (no pin may move)
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts`
  - `GOOS=windows <GO> vet ./internal/install/ ./internal/cli/` and `GOOS=darwin <GO> vet ./internal/install/ ./internal/cli/`
  - The slice-1 real-binary vectorgate run of T036
4. One untagged `<GO> test -p 16 ./...` over the whole module, green, before the WP is called verified.

Then commit (scoped `git add` of the files you changed; no `git add -A`), `spec-kitty agent tasks mark-status <T...> --status done --mission join-from-session-01MAMWND` for your subtasks, and move the WP to `for_review`.

## Definition of Done

- [ ] `install configure --agents claude,codex` writes both skills to the right trees, owner-only and atomically, and reports every file.
- [ ] A repeat run changes no file and reports `unchanged`; loose mode gives `repaired`; a differing file gives `replaced` with a verified backup outside every skills tree.
- [ ] On a blank profile with a secret file the agent is registered through the existing operation; with a credential present the file is not read; with neither the command is handed back.
- [ ] The alias is offered, and written only under `--alias`, as one marked block that survives a spaced path.
- [ ] All five must-cover tests and the three-sentinel scan are green, and were red first.
- [ ] Without `--agents` nothing changed: the existing tests and vectors are green and unedited.
- [ ] `cl-install-agents` is green on a real binary. Both caps are raised by the measured delta, with the comment, in the same commit. All gates above are green.

## Risks and reviewer guidance

- **Security properties for the reviewer's brief**: no credential in any skill, backup, alias block or output, on success and refusal; a verified backup before any replace, with the original intact on failure; owner-only files and created parents; no write outside the target directories and none through a link or junction; the rc file changes only under `--alias`.
- **Check order.** Every check runs before the first write. A refusal after a partial write is a finding, except the one case the contract allows: a refusal from `identity.register` after the config was written.
- **Credential mixing.** The operator bearer and the registration secret never meet: the secret goes only to the existing operation.
- **No provider files.** No read or write of a provider's authentication or settings files.
- **Known limits, no code**: `--alias` supports zsh and bash rc files that are regular files; backups are never removed; one profile has one agent, labelled with the first of `claude`, `codex` named at install; a hand-made `commands/agent-bus.md` is not removed.
