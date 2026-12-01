---
work_package_id: WP01
title: Main-worktree workspace derivation, contract text and cli gate
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- NFR-001
- NFR-002
- C-001
- C-003
- C-004
- SC-001
- SC-003
planning_base_branch: fix/worktree-workspace
merge_target_branch: fix/worktree-workspace
branch_strategy: Planning artifacts for this mission were generated on fix/worktree-workspace. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/worktree-workspace unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/join.go
- internal/cli/join_test.go
- internal/buildgate/gates_test.go
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Main-worktree workspace derivation, contract text and cli gate

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Make the CLI's workspace reference for a linked git worktree equal its main worktree's reference, with every other layout and every failure keeping today's rule; raise the cli size gate to 4,100 as ruled; write the contract text and freeze row.

## Context

Read `kitty-specs/worktree-workspace-01M8PZTV/spec.md` and `plan.md` "Engineering Alignment" items 1, 2, 3 and 5, and the "Post-plan review disposition". They are ruled; do not redesign.

Today (`internal/cli/join.go`): `workspaceReference` resolves cwd with EvalSymlinks, `findWorkspaceRoot(cwd, os.Stat)` returns the nearest ancestor with a `.git` (directory or regular file), else cwd; the reference is unpadded base64url of sha256 of that root path. Git's linked-worktree layout: the worktree's `.git` is a file `gitdir: <path>` (often absolute; may be relative); `<gitdir>/commondir` holds a path (usually `../..`, relative to the gitdir) to the main repository's `.git`; `<gitdir>/gitdir` holds the path of the worktree's `.git` file.

Size: cli 3,978 of 4,000 at the base. The gate row moves to 4,100 in this WP (sanctioned by the lead). Report the measured number. The lead's threshold for this mission's total (WP01 + WP02) is 4,060; if WP01 alone would leave less than 40 lines for WP02, report before going on. No golf.

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go`.

## Branch Strategy

- Planning base and merge target: `fix/worktree-workspace`. Work in the lane worktree from `lanes.json`. Never move the mission branch by hand; never rebase.
- Implementation command (orchestrator): `spec-kitty agent action implement WP01 --agent codex --mission worktree-workspace-01M8PZTV`

## Owned files

Only frontmatter `owned_files`. Anything else: STOP and report first.

### Subtask T001: Derivation

**Steps** (plan alignment 1):
1. Keep `findWorkspaceRoot`'s ancestor walk and its error behaviour for cwd and ancestor stat errors.
2. When the found `.git` is a regular file: read it; require the prefix `gitdir: `; take the remainder, strip trailing `\r`/`\n` only, reject empty; build the candidate path by concatenation with the OS separator when relative (do not `filepath.Join`/Clean before EvalSymlinks, so `symlink/..` resolves correctly), EvalSymlinks, then Clean: `gitdirPath`.
3. Read `gitdirPath/commondir` the same way: `commonPath`.
4. Accept only if all hold: `filepath.Base(commonPath) == ".git"`; `main := filepath.Dir(commonPath)` is a directory; `main/.git` EvalSymlinks to `commonPath`; `gitdirPath/gitdir` (trimmed) resolves to the found `dir/.git`; `commonPath/config` has, within its `[core]` section, neither `bare = true` nor a `worktree =` key (plain line scan; case-insensitive keys, whitespace-tolerant). Then the root is `main`'s real path.
5. Any failure or unmet check in steps 2-4 returns the found `dir` and no error.
6. Inject read and realpath functions alongside stat for tests; production passes `os.ReadFile` and `filepath.EvalSymlinks`.

### Subtask T002: Tests (`internal/cli/join_test.go`)

1. Build real-shaped layouts in `t.TempDir()` by writing files (no git executable): a main repo dir with `.git/` (+ `config`), a linked worktree dir with a `.git` file, and `.git/worktrees/<id>/{gitdir,commondir}`.
2. Assert on the on-wire reference (the digest the join body carries), not the root string alone: main and linked worktrees give EQUAL references (this fails on today's code).
3. Relative gitdir; relative commondir; CRLF line endings; a path with spaces; a worktree of a worktree (same common dir).
4. Fallbacks give the linked worktree's own reference and no error: commondir missing; commondir target deleted while its parent exists; main `.git` replaced by a file; bare repo (`core.bare = true`); `core.worktree` set; a back-pointing `gitdir` that does not match; empty `.git` file (keep the existing "git file" fixture as this malformed-marker case).
5. Unchanged cases: `.git` directory; `.git` file without commondir (separate git dir or submodule); no `.git` (cwd).
6. Windows: drive-letter (`C:\...`) and UNC (`\\server\share\...`) inputs run through the production resolver with injected stat/read/realpath fakes (a map-backed fake filesystem), so the tests exercise the real code on every OS. Use placeholder names only (C-004).

### Subtask T003: cli gate

`internal/buildgate/gates_test.go`: the `cli` row limit 4000 → 4100. Commit message reason: "lead recalibration 2026-11-30 (Kent: recalibrate); #29 worktree derivation +15-20 on 3,978". Nothing else in that file.

### Subtask T004: Contract text and freeze row

1. slice-1 `surfaces.md` "Workspace choices", the paragraph beginning "The CLI sends a `workspace_ref` on every join": add the main-worktree rule (a linked worktree uses its main worktree root, found through the worktree's `commondir`), the fallback (any unreadable or ambiguous metadata keeps the worktree's own root), the qualified one-time re-approval (a fresh scoped join from a worktree whose only mapping is an older linked-worktree reference enters `choosing_workspace`; a gone-session continuity join with the new, unmapped reference answers `state_conflict` until it is approved; a main-root mapping already suffices), and the two non-git edge cases (no `.git` anywhere: the current directory, so subdirectories differ; an ancestor `.git`, e.g. a home-directory repository, folds every directory below it into one reference).
2. Also add, in the continuity-acknowledgement text (find where `governance.acknowledge` for an intent is described), one sentence: for a continuity intent the answer is the project standing (current, with the acknowledged digest) and no session; the agent then rejoins to rotate (WP02 implements the CLI side).
3. `freeze.md`: a new row D33 after D32 recording these text changes (cite `worktree-workspace-01M8PZTV` FR-005 and agent-bus #29), and update the recalibration line to "cli 4,100, api 1,750 (lead, 2026-11-30)".
4. `go run ./cmd/contract-test validate docs/design/slice-1-contracts` passes.

## Definition of Done

- T001-T004 recorded done by the orchestrator via `spec-kitty agent tasks mark-status`.
- `go test ./...` green; vet on linux, darwin, windows; gofmt; hygiene; contract validate.
- The equality test fails against the base `join.go` (revert-tested by the reviewer).
- cli measured and reported.

## Risks

- Over-accepting an ambiguous layout: every unmet check falls back.
- Windows path forms: tested through the production code with a fake filesystem.

## Reviewer Guidance

- Each fallback returns no error; only cwd and ancestor-stat errors propagate as before.
- The positive test asserts the on-wire digest and fails on the old code.
