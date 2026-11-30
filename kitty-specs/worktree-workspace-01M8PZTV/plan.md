# Implementation Plan: Worktree workspace identity and attach policy wedge

**Branch**: `kitty/mission-worktree-workspace-01M8PZTV` → target `fix/worktree-workspace` → PR to `main` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)
**Input**: agent-bus #29 (J2-4, R1-9); lead rulings 2026-11-30 19:44Z.

## Summary

The CLI's workspace reference for a linked git worktree becomes its main worktree root's reference, resolved from local files; every other layout keeps today's rule, and failures fall back to today's rule. The contract documents the rule and the non-git edge cases. Attach treats a continuity rejoin that answers `awaiting_acknowledgement` with no session like the fresh-join poll state.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`), standard library only.
**Primary Dependencies**: none added.
**Storage**: none (client-side derivation; no store change).
**Testing**: `go test ./...`, `go vet ./...` for GOOS linux, darwin, windows, `gofmt -l`, `go run ./cmd/hygiene .`, `go run ./cmd/contract-test validate docs/design/slice-1-contracts`, the managed vectorgates for slice-1 and slice-5 with `--select all-ci --require-zero-gaps`, `TestSizeGate`.
**Target Platform**: Linux, macOS, Windows (CI matrix).
**Project Type**: single Go module.
**Performance Goals**: at most 5 extra local file reads per join (NFR-001).
**Constraints**: no wire change (C-001); scope J2-4 + R1-9 (C-002); cli gate 4,100 (raised by the lead for this mission; sanctioned edit to `internal/buildgate/gates_test.go` plus the freeze.md recalibration line).
**Scale/Scope**: one derivation function and its tests; one attach state transition and its test; one contract paragraph and a freeze row; 2 WPs.

## Charter Check

| Charter rule | How this plan meets it |
|---|---|
| P2 Contracts first | The contract paragraph and freeze row land in the same PR; there are no vectors for a client-only derivation (the reference is opaque to the server). |
| P6 Honest results | Attach stops reporting `outcome_unknown` for a successful continuity reply. |
| P11 Least privilege | No change: the reference is client-supplied and was never a proof; the binding stays the authenticated base. |
| P12 Few dependencies | No git executable, no new module. |
| Lean rule | Non-git cases documented, not built; the rest of #29 stays open. |
| Public-repo hygiene | Placeholder paths in tests. |

No violation.

## Engineering Alignment (ruled)

1. **Derivation** (`internal/cli/join.go`, `findWorkspaceRoot`): find the nearest ancestor `dir` containing `.git` as today. If `.git` is a regular file:
   - read it; if its first line is `gitdir: <path>`, resolve `<path>` (relative to `dir` if not absolute) to `gitdirPath`;
   - read `gitdirPath/commondir`; if present, resolve its trimmed content relative to `gitdirPath` if not absolute, to `commonPath`;
   - if `filepath.Base(commonPath) == ".git"` and `filepath.Dir(commonPath)` exists as a directory, the root is that parent's real path (EvalSymlinks);
   - on any read, parse or stat failure in these steps, the root is `dir` (today's rule). No error is returned for these failures.
   A `.git` directory, a `.git` file without `commondir` (separate git dir, submodule), and a common dir not named `.git` (bare main repository) keep today's rule. The stat function stays injectable; add an injectable read function for tests.
2. **Windows**: use `filepath` throughout; tests cover a drive-letter path and a UNC path via `filepath.IsAbs` / `filepath.Join` on GOOS windows (table tests guarded by `runtime.GOOS` or pure path functions with Windows fixtures under `//go:build windows` where the stdlib behaviour differs). CI runs the Windows leg.
3. **Contract** (slice-1 `surfaces.md` "Workspace choices", the paragraph beginning "The CLI sends a `workspace_ref` on every join"): add the main-worktree rule, the fallback, that a mapping recorded from a linked worktree's own path re-approves once, and the two non-git edge cases (no `.git` means the current directory, so subdirectories differ; an ancestor `.git` folds directories below it). Freeze row D33 (next after #32's D32; renumber at merge if needed). freeze.md recalibration line becomes "cli 4,100, api 1,750 (lead, 2026-11-30)".
4. **R1-9** (`internal/cli/recovery.go` `verifiedRotation`/`matchesRotation`; `internal/wake/supervisor.go` run loop after `AttachRejoin`): for a continuity attach join (`run.continuity`), an `ok` reply whose intent state is `awaiting_acknowledgement` with a null session and a policy is accepted as a valid continuity outcome (not converted to `outcome_unknown`); the pending rotation and attempt are preserved. The supervisor routes that reply into the existing join loop's `awaiting_acknowledgement` handling (present the policy, acknowledge, poll) instead of returning `response_invalid` for a missing session, then binds the live session as today. Non-continuity rotations keep requiring `joined` with the same session (FR-007). The implementer confirms which bearer the acknowledgement uses (the pending rotation's) against `selectAcknowledgementBearer` and the server's continuity acknowledgement rule before writing code; any mismatch is a design stop.
5. **Size**: cli now 3,978 after #49 (3,944 on the current base); expected +15 to +25 for derivation and +10 to +20 for R1-9. The gate row moves to 4,100 in WP01 (sanctioned). wake (943/1,900) has room.

## Work package design

| WP | Scope | Depends on | Lane |
|---|---|---|---|
| WP01 | Derivation (FR-001..FR-004) with table tests incl. real `git worktree`-shaped fixtures built in `t.TempDir()` (files written by the test, no git executable), relative gitdir and commondir, Windows drive-letter and UNC, moved/deleted main clone fallback, bare main, separate git dir; the cli gate row 4,100; contract paragraph, freeze row D33 and recalibration line (FR-005). | none | a |
| WP02 | R1-9 (FR-006, FR-007): CLI continuity acceptance and supervisor routing; a test through a live, rebound session (fake server: gone session, policy changed, continuity reply `awaiting_acknowledgement` with null session, acknowledgement, then `joined`, then bound live session); existing rotation tests stay green. | none | b |

Per-WP gate as in Technical Context. Codex gpt-6.2-sol implements; a Claude model reviews each WP; Codex astra post-merge.

## Implementation Concern Map

### IC-01 — Main-worktree derivation
- **Purpose**: one reference per clone across its worktrees.
- **Relevant requirements**: FR-001..FR-004; NFR-001; C-001.
- **Affected surfaces**: `internal/cli/join.go`, `internal/cli/join_test.go`.
- **Sequencing/depends-on**: none.
- **Risks**: Windows path forms; cli size.

### IC-02 — Contract text
- **Purpose**: state the rule, fallback, one-time re-approval, non-git cases.
- **Relevant requirements**: FR-005; C-003.
- **Affected surfaces**: `docs/design/slice-1-contracts/surfaces.md`, `freeze.md`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: freeze row number vs other PRs.

### IC-03 — Attach continuity after a policy change
- **Purpose**: R1-9.
- **Relevant requirements**: FR-006, FR-007; SC-002.
- **Affected surfaces**: `internal/cli/recovery.go`, `internal/wake/supervisor.go`, tests in `internal/cli` and `internal/wake`.
- **Sequencing/depends-on**: none.
- **Risks**: the acknowledgement bearer for a pending rotation; preserving the attempt.

## Risks

- The mission is created on main before #49 merged; the target branch merges main (with #49) before tasks are finalized, so lanes start from the merged code.
- A design question in R1-9's acknowledgement path stops for the lead.
