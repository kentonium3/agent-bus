---
work_package_id: WP06
title: install skill command (FR-002)
dependencies:
- WP01
- WP05
requirement_refs:
- FR-002
- NFR-001
- NFR-002
- SC-002
planning_base_branch: feat/estate-cutover
merge_target_branch: feat/estate-cutover
branch_strategy: Planning artifacts for this mission were generated on feat/estate-cutover. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/estate-cutover unless the human explicitly redirects the landing branch.
subtasks:
- T024
- T025
- T026
- T027
- T028
- T029
- T030
agent: codex
history:
- at: '2026-12-12T15:57:40Z'
  actor: claude-opus-5.5 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/skill.go
- internal/install/skill_test.go
execution_mode: code_change
owned_files:
- internal/install/skill.go
- internal/install/skill_test.go
- internal/install/handlers.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/shapes.go
role: implementer
tags: []
tracker_refs: []
---

# WP06: install skill command (FR-002)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Add the local command `agent-bus install skill`. It installs the `agent-bus` skill (written by
WP05, embedded in the binary) per provider and per hat, so that each effective discovery context
sees **exactly one** `agent-bus` skill (FR-002, NFR-002, NFR-001, SC-002; plan ED-11). The
command:
- **previews** by default, and applies only with `--yes`;
- **refuses** a target holding different content, unless `--replace <sha256>` names that exact
  content;
- **refuses** when any check root already holds an `agent-bus` skill (a shadow);
- **refuses** symlinks;
- **stages** a replacement, backs the old tree up outside every discovery root, publishes, and
  **restores** the old tree if publishing fails;
- writes nothing, and makes no backup, when the content is identical, so a second run is
  byte-identical;
- never reads or writes provider authentication, and prints no secret.

The contract is fixed by WP01: the slice-6 `surfaces.md` subsection "Skill installation" and
`docs/design/slice-6-contracts/schemas/cli/install.skill.response.schema.json`. Its owning check is
the Go fixture test `TestInstallSkill`, which drives the real CLI dispatch.

## Context

Read first, under `kitty-specs/estate-cutover-01M9ND6C/`:
1. `tasks.md`: the renumbering table. plan.md calls this WP "WP07", and the skill WP "WP06".
2. `contracts/install-skill.md`: **your specification**. Command, options, rendered skill, result
   data, refusals and effects (staged publication).
3. `research.md`: decision R-8, Codex finding 4, and the grounding fact "Local CLI dispatch keeps
   only the first value of each option".
4. `data-model.md`: "Skill installation target", with its states and transitions table.
5. `plan.md`: ED-11, "Complexity Tracking" (the fixture-test row), the must-cover rows for the
   installer, and the risks.
6. WP01's merged slice-6 text and schema. If they differ from `contracts/install-skill.md`, they
   win. One example is WP01's `ok` versus `unchanged` choice for an identical apply.

Code anchors (base `main` `90ecc09a`):
- `internal/cli/commands.go:128-160`: the install block of the command table. Options are written
  `name:VALUE`, an optional one is `[name:VALUE]`, and a flag is `[yes]`.
- `internal/cli/commands_test.go:27-50`: `TestCommandTable`, with one row per command listing its
  options in order (for example `"install.verify install-root"`).
- `internal/cli/render.go:38-40`: local dispatch passes only `values[0]` of each option. That is
  why `--check-roots` is a single path-list value (`filepath.SplitList`), not a repeated flag.
- `internal/cli/render.go:19-27`: `Main`, `MainWithHandlers` and `MainWithClock`.
- `internal/install/handlers.go:16-40`: `Handlers()` maps operation names to
  `func(ctx, opts map[string]string, in io.Reader) (contract.Result, error)`.
- `internal/install/finalize_test.go:21-37`: `validateApplyDocument` loads the slice-6 package
  and validates a raw JSON document against a schema `$id`. Copy this pattern.
- `internal/platform/owner_unix.go`: `CreateOwnerOnly`, `CreateOwnerOnlyDir`, `CheckOwnerOnly`
  and `CaptureIdentity` (which uses `Lstat`). There are Windows counterparts in the same package.
  `internal/platform/atomic.go`: `WriteAtomic`.
- Existing install refusals: `contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": role})`
  in `internal/install/controller.go:36` and `wakeconfig.go:101`.
- `internal/hygiene`: the secret scanner (`hygiene.Scan`); the CLI is `go run ./cmd/hygiene`.

## Sanctioned edits and ownership notes

- This WP **owns** `internal/cli/commands.go` and `internal/cli/commands_test.go` for this
  mission. Change only the `install.skill` define line and its `TestCommandTable` row.
- Nothing outside the owned list changes. This WP also owns `internal/cli/shapes.go` (added
  2026-12-12 after analysis finding I2): if the CLI result renderer needs a per-command shape
  registration for `install.skill`, add it there. Change nothing else in that file.

## Standing rules (binding)

- Commit only in this WP's lane worktree. Never commit on `kitty/mission-*`. Run no Spec Kitty
  command yourself.
- No live host changes (C-011). Tests use `t.TempDir()` roots only. Never touch a real provider
  home, skill directory, any Codex home, or any bearer, token or state file. Never print the
  process environment.
- Write issues as agent-bus#NNN, never as a bare number. Public-repo hygiene: no local paths,
  hostnames, IPs or machine labels in code, tests or messages. Run `go run ./cmd/hygiene` before
  push.
- `gofmt -l .` must print nothing before every push.
- **Size caps (lead ruling):** never edit the budget lines. Until WP08, `TestSizeGate` may fail
  only on:
  - `install` (cap 8,469; `main` measured 8,423; expected +195 to +285);
  - `cli` (cap 7,714 with no headroom; expected +1 to +3).

  Record the measured deltas in the handoff.
- **Freeze rows:** WP01 wrote D89 for this command. If review changes the contract, report it.
  Do not edit `freeze.md`.

## Lean posture

Read `~/agent-notes/agent-bus-go-p5/pm-plan/posture.txt` before you start and apply it. The block,
verbatim:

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

## Go environment

```sh
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off
go version   # must print go1.27.4
```

If the default `go` is older, put a Go 1.27.4 toolchain first on `PATH`, for example the one in
your module cache's toolchain directory. Never download one.

## Subtasks

### Subtask T024: CLI grammar line and table row

**Steps:**
1. In the install block of `internal/cli/commands.go`, after `install.verify` or in alphabetical
   position, add:
   ```go
   define("install.skill", "", noBearer, 0, false, "provider:claude|codex hat:H target:P [check-roots:LIST] [replace:SHA256] [executable:P] [yes]", ""),
   ```
   Check how an enumerated value (`claude|codex`) is written elsewhere in the table, for example
   `presence:idle|working`, and match it.
2. In `TestCommandTable`, add the row
   `"install.skill provider hat target check-roots replace executable yes"`, in the same position.
3. `go test ./internal/cli -run TestCommandTable`.

### Subtask T025: Embed and render

**Purpose:** deterministic bytes per provider, hat and executable.

**Steps:**
1. In `internal/install/skill.go`, embed the WP05 sources:
   ```go
   //go:embed skills/agent-bus/shared.md skills/agent-bus/claude.md skills/agent-bus/codex.md
   var skillSources embed.FS
   ```
2. `renderSkill(provider, hat, executable string) ([]byte, error)`. Concatenate, in order:
   1. the provider file's frontmatter, up to and including its separator line (follow WP05's
      documented separator);
   2. a header of two or three lines: "This skill is installed for hat `<H>`. Run the agent-bus
      executable at `<absolute executable>` for every command below; never change the hat
      configuration.";
   3. `shared.md`;
   4. the provider file's section after the separator.

   Use LF line endings everywhere, so the output is byte-identical across OSes for the same
   inputs.
3. `executable`: if the option is absent, use `os.Executable()`, then `filepath.Abs`. Refuse a
   relative `--executable` with `usage_invalid`.
4. `skill_sha256` is the lowercase hex SHA-256 of the rendered bytes.

### Subtask T026: Inspect the target and the check roots

**Purpose:** decide create, unchanged, replace or refuse before writing anything. The preview and
apply refuse identically.

**Steps:**
1. **Validate options:**
   - `provider` is in {`claude`, `codex`}, `hat` is non-empty, and `target` is absolute; otherwise
     `usage_invalid`;
   - `check-roots`: split with `filepath.SplitList`, drop empty entries, and require each to be
     absolute;
   - `replace`, if given, matches `^[0-9a-f]{64}$`.
2. **Target checks** (use `os.Lstat`, never follow links):
   - `target` must exist, be a directory and not be a symlink; otherwise `unsafe_location` with
     data `{path, role: "target"}`;
   - `<target>/agent-bus` and `<target>/agent-bus/SKILL.md`, if present, must not be symlinks
     (same refusal);
   - the backup area `<target>/../agent-bus-skill-backups`, if present, must be a directory and
     not a symlink.
3. **Target state:**
   - `SKILL.md` absent: `create`;
   - present and byte-equal to the render: `unchanged`;
   - present and different: `replace` only if `--replace` equals its SHA-256; otherwise
     `state_conflict` with `{path, existing_sha256}`.
   - **Extra files:** if `<target>/agent-bus/` holds anything besides `SKILL.md`, decide and
     document it. **Recommended:** treat it as "different" (it is not ours), so a replace moves
     the whole directory to the backup.
4. **Check roots:** for each root, if `<root>/agent-bus/SKILL.md` exists (identical or not):
   `state_conflict` with `{path, existing_sha256}`. A symlink there gives `unsafe_location` with
   role `check`. Each absent root is reported as a target entry with `role: "check"` and
   `action: "absent"`.
5. **Reads are limited** to `<target>/agent-bus/**` and `<root>/agent-bus/SKILL.md`. Nothing else
   is read: no provider settings, no auth files, no directory walks outside those paths.

### Subtask T027: Preview and apply with staged publication

**Steps:**
1. Without `yes`, return the decision as `ok` with `applied: false`. Write nothing, and create no
   directory.
2. With `yes`:
   - **`unchanged`:** write nothing, change no modification time, create no backup or staging.
     Return `applied: true` (or WP01's documented form).
   - **`create` or `replace`:**
     1. Create the backup area `B = <target>/../agent-bus-skill-backups` owner-only
        (`platform.CreateOwnerOnlyDir`).
     2. Write the new tree to `B/staging-<random>/agent-bus/SKILL.md`, owner-only.
     3. For `replace`, rename `<target>/agent-bus` to `B/<UTC yyyymmddThhmmssZ>-<sha12 of old>/agent-bus`.
     4. Rename the staged `agent-bus` directory to `<target>/agent-bus`.
     5. If step 4 fails, rename the backup back to `<target>/agent-bus`, remove the staging
        directory, and return `internal_error` with null data. The target is unchanged.
     6. Remove the now-empty staging directory.
   - Use a package-level seam for step 4 only, so the test can inject the failure:
     `var publishRename = os.Rename`. Keep it unexported, with a comment naming the test.
3. The backup area is a sibling of the target, so no provider scans it, provided the target is
   the provider's skills directory. Say so in a code comment, and note that the private runbook
   names the real roots.
4. Never delete a backup.

### Subtask T028: Register the handler; result shape

**Steps:**
1. Add `"install.skill": installSkill` to `Handlers()` in `handlers.go`.
2. Result `data` follows the WP01 schema exactly: `provider`, `hat`, `applied`, `skill_sha256`,
   `targets` (target first, then check roots in input order), `backup`.
   - `backup` is the backup directory path after a replace, otherwise null.
   - Paths are absolute and native.
3. Refusal data follows the schema's closed shapes. Use `contract.Refuse(...).WithData(...)`, as
   the other install handlers do.

### Subtask T029: `TestInstallSkill` through CLI dispatch

**Purpose:** the single owning check for FR-002, NFR-002 and the installer half of NFR-001.

**Steps:**
1. Name the test and its risks in the comment: "a duplicate or stale agent-bus skill becomes
   visible, a replace loses content, or the installer touches provider credentials".
2. Drive everything through
   `cli.MainWithHandlers(args, stdin, &stdout, &stderr, Handlers())` with `--json`, not by calling
   the handler directly.
3. **Fixture** under `t.TempDir()`: roots `global/skills`, `hat/skills` and `project/skills`; the
   target is `hat/skills`. Put a `credentials.json` holding a synthetic secret string beside the
   target, in `hat/`.
4. **Sequence, asserting the exit code, the envelope code and the exact `data`:**

   | # | Action | Expected |
   |---|---|---|
   | 1 | preview, with `--check-roots "<global>"+ListSeparator+"<project>"` | `create`, two `absent` checks, `applied: false`; nothing written |
   | 2 | apply with `--yes` | `create`; `SKILL.md` exists and equals the render |
   | 3 | apply again | identical bytes and mtime; no new files anywhere under the temp root (compare a full file list); NFR-002 |
   | 4 | plant a shadow in the **second** check root (`project/skills/agent-bus/SKILL.md`), then apply | `state_conflict` with that path; the target is unchanged |
   | 5 | remove the shadow; plant foreign content in the target; apply without `--replace` | `state_conflict` with its SHA-256 |
   | 6 | apply with `--replace <sha>` | `replace`; the backup holds the foreign content; the target holds the render |
   | 7 | foreign content again, `--replace`, with `publishRename` injected to fail | `internal_error`; the target holds the foreign content again; no staging directory left |
   | 8 | make the target a symlink to another dir | `unsafe_location`, role `target` |

5. Validate every JSON output against
   `urn:agent-bus:contract:cli.install.skill.response:1`, using the `validateApplyDocument`
   pattern from `finalize_test.go`.
6. **Credentials and secrets:**
   - `credentials.json` is byte-identical at the end, and its access time is not relied on;
   - no output contains the synthetic secret string;
   - run `hygiene.Scan` over the written `SKILL.md` and the captured outputs, if its API takes
     paths. Otherwise assert that the secret string is absent.
7. Skip only the symlink step on Windows if creating symlinks needs privileges there, with
   `t.Skip` and a reason. Every other step runs on all three OSes.

**Validation:** `go test ./internal/install -run TestInstallSkill -v`.

### Subtask T030: Platform checks, size, and the whole suite

**Steps:**
1. **Windows:**
   - `filepath.SplitList` uses `;`;
   - paths in `data` are native;
   - owner-only creation goes through the `internal/platform` helpers, never `os.MkdirAll` with
     mode bits alone.
2. Run `go test ./internal/install ./internal/cli ./cmd/agent-bus`.
3. `go test ./internal/buildgate -run TestSizeGate -v`: record the install and cli deltas.
4. Run the untagged `go test ./...` once. Only `TestSizeGate` on install or cli may fail.
5. **Handoff:** the deltas, the choices made (extra files in the target; `ok` versus
   `unchanged`), and any contract question for WP01's text.

## Verification (literal commands)

```sh
gofmt -l .
go test ./internal/install -run TestInstallSkill -v
go test ./internal/install ./internal/cli ./cmd/agent-bus
go run ./cmd/contract-test validate docs/design/slice-6-contracts
go test ./internal/buildgate -run TestSizeGate -v
go test ./...
go run ./cmd/hygiene
```

## Definition of Done

- The driver records T024 to T030 done.
- `agent-bus install skill` exists, with the WP01 grammar, and appears in `TestCommandTable`.
- The preview writes nothing. The apply creates, replaces with a backup, or does nothing when the
  content is identical. A failed publish restores the old tree.
- Every refusal in the contract is implemented, with closed data.
- `TestInstallSkill` passes through CLI dispatch, covering all eight steps, with schema validation
  and the credential and secret checks.
- The untagged suite is green apart from `TestSizeGate` on install or cli. The deltas are
  recorded.

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| plausible | The backup lands inside a discovery root and becomes a second visible skill | The sibling backup area; the runbook names the real roots; reviewer check |
| plausible | A half-replaced tree after a failure | Staged publication plus restore; test step 7 |
| plausible | The repeated-flag trap returns (only the first value is used) | One `--check-roots` list; test step 4 uses the second entry |
| plausible | A symlink is followed into a provider home | `Lstat` everywhere; test step 8 |
| plausible | Windows owner-only behaviour differs | The `internal/platform` helpers; CI runs on all three OSes |
| rare | A rendered skill differs between OSes because of line endings | LF only, by construction |

## Reviewer Guidance

- Compare the behaviour against `contracts/install-skill.md` and WP01's schema, row by row.
- Read every filesystem call. Each must stay inside `<target>/agent-bus`, the backup area, or
  `<root>/agent-bus/SKILL.md`, and none may follow a symlink.
- Check that the restore path really runs in the test, and that the target content after step 7
  is the old content.
- Check that a second run creates nothing: the test compares a full file list.
- **Reviewer:** Claude (Opus or Sonnet, per the plan's routing), never the implementer's model.
  Record the model and the date. Paste the lean posture block verbatim into the review prompt. Two
  review rounds per checkpoint.

## Implementation command

```bash
spec-kitty agent action implement WP06 --agent codex --mission estate-cutover-01M9ND6C
```

## Branch Strategy

- **Planning base and final merge target:** `feat/estate-cutover`.
- **Worktrees:** allocated per computed lane from `lanes.json`. This WP is in plan lane C, day 2
  (Mon 12-14), after WP05 and WP01. It is on the critical path: its review must finish by noon on
  Tue 12-15 so WP08 can start.
- Never commit on `kitty/mission-*`; commit only in this WP's lane worktree.
