# Implementation Plan: Worktree workspace identity and attach policy wedge

**Branch**: `kitty/mission-worktree-workspace-01M8PZTV` → target `fix/worktree-workspace` → PR to `main` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)
**Input**: agent-bus #29 (J2-4, R1-9); lead rulings 2026-11-30 19:44Z.

## Summary

The CLI's workspace reference for a linked git worktree becomes its main worktree root's reference, resolved from local files; every other layout keeps today's rule, and failures fall back to today's rule. The contract documents the rule and the non-git edge cases. The manual recovery path after a policy change works: a standing-only acknowledgement is a success, and attach exits with the exact acknowledge command (automatic resume is #51).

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

1. **Derivation** (`internal/cli/join.go`, `findWorkspaceRoot`; tightened by post-plan review notes): find the nearest ancestor `dir` containing `.git` as today (cwd and ancestor-stat errors still propagate as today). If `.git` is a regular file:
   - read it; the content must start with `gitdir: `; take the whole remainder, strip trailing CR/LF only (keep spaces), reject empty; resolve relative to `dir` if not absolute, then EvalSymlinks, then Clean, giving `gitdirPath`;
   - read `gitdirPath/commondir`; strip trailing CR/LF, reject empty; resolve relative to `gitdirPath` if not absolute, EvalSymlinks, Clean, giving `commonPath`;
   - accept only if `commonPath` is a directory named `.git` whose parent `main` is a directory that itself contains `.git` resolving (EvalSymlinks) to `commonPath`, AND independent metadata agrees: `gitdirPath/gitdir` resolves back to `dir/.git`, and `commonPath/config`'s `[core]` section sets neither `bare = true` nor `worktree =` (a plain line scan); then the root is `main`'s real path;
   - keep relative components (including `symlink/..`) unresolved until EvalSymlinks runs: join with string concatenation plus the OS separator, not `filepath.Join`, before EvalSymlinks;
   - any read, parse, stat or realpath failure in these steps, or any check that does not hold (bare repository, redirected or ambiguous main), returns `dir` (today's rule) with no error.
   A `.git` directory, a `.git` file without `commondir` (separate git dir, submodule), and a worktree of a worktree (same common dir) are covered by the same rule. Inject stat, read and realpath functions for tests. The existing "worktree with a git file" fixture (an empty `.git` file) stays as malformed-marker coverage. Tests assert the on-wire reference (digest) of distinct main and linked roots: equal for a valid layout; the linked root's digest when the common target is broken while its parent exists. Windows drive-letter and UNC inputs go through the production resolver with an injected filesystem (not bare `filepath` calls).
2. **Windows**: `filepath` throughout; the injected-filesystem tests carry Windows-form paths; the CI Windows leg runs them natively.
3. **Contract** (slice-1 `surfaces.md` "Workspace choices", the paragraph beginning "The CLI sends a `workspace_ref` on every join"): the main-worktree rule and fallback; the one-time re-approval, qualified: a fresh scoped join from a worktree whose only mapping is an old linked-worktree reference enters `choosing_workspace`, and a gone-session continuity join with the new unmapped reference answers `state_conflict` until it is approved (a main-root mapping already suffices); the two non-git edge cases; the standing-only acknowledgement for a continuity intent and the follow-up join. Freeze row D33 (renumber at merge if needed); recalibration line "cli 4,100, api 1,750 (lead, 2026-11-30)". The freeze gate does not read D-rows (#47), so FR-005 is verified by review.
4. **R1-9 manual path (ruling c; post-plan round 2 folded)**:
   - **Waiting join recognized and settled** (`internal/cli/recovery.go`, `internal/cli/join.go`, `internal/cli/secrets.go`): an attach-replay allowance, separate from `run.continuity` (whose early return would skip the existing old-bearer-then-base retry), accepts an `ok` join whose intent is `awaiting_acknowledgement` with a null session, a valid intent id and policy digest, and intent and policy project and role matching the predecessor. It returns that reply with no promoted session. While delivery is uncertain the join attempt and key are kept; once the wait is verified, the CLI persists the intent id and scope on the pending candidate, keeps its bearer and `ReplacesSession` and the old session entry, and SETTLES the join journal (so a restart does not replay the waiting receipt under the old key forever).
   - **Supervisor exit at both entry points** (`internal/wake/supervisor.go`): before the startup rebind/refresh (`AttachRecover`) and before the expiry path decodes `Session.ID` (`AttachRejoin`), a waiting reply prints a policy-change message and `agent-bus governance acknowledge --conversation C --intent J --digest D` with the validated values, then takes the terminal exit-2 path. On restart after the acknowledgement: `AttachRecover` finds no journal, the old session's refresh answers `session_expired`, and `AttachRejoin` issues a fresh key with the old session bearer and the same prospective hash; the server rotates and returns the original session id for binding. A restarted live attach still requests fresh channel confirmation.
   - **B1, standing-only acknowledgement** (`internal/cli/attempts.go`, `internal/cli/secrets.go`): the CLI uses the base bearer for every `--intent` acknowledgement, so the case is identified by matching the request's conversation and intent to the original pending candidate whose `ReplacesSession` names the stored predecessor and whose project and role match that membership. Success is a standing receipt with `scope="project"`, `state="current"`, the digest from the recorded acknowledgement body, and `acknowledged_at`; project and role come from the local binding. Continuity evidence is recorded under the acknowledgement attempt BEFORE sending (the acknowledgement's temporary candidate copy clears `Intent` and `ReplacesSession`), so replay works even if another attach already promoted the original candidate. On verified success: publish any retained channel nonce locally, then settle the acknowledgement journal and its temporary copy; preserve the original rotation candidate and predecessor while rotation is pending; a late replay leaves a promoted session intact. A lost reply is retried with `governance acknowledge --attempt A` (same key and body).
   - **CLI schema** (`docs/design/slice-1-contracts/schemas/cli/governance.acknowledge.response.schema.json`): add the HTTP standing alternative alongside mint and discard; tests validate captured `--json` output against it.
   - **Tests** (real retry handler, or a test server keeping immutable receipts per key; the existing fake that mints on acknowledgement and accepts any refresh bearer is not acceptable): a delivered wait on expiry; a lost waiting-join reply recovered at startup; a bounded exit assertion; run the actually displayed command; a dropped committed acknowledgement reply gives one uncertain result, then the same standing and timestamp with `replayed: true` via `--attempt A`; replay after an intervening rotation; assert the old, base, old bearer sequence across join, acknowledgement and follow-up join, a different key on the final join, the same candidate hash, and a live refresh by that candidate for the original session id; the negative case targets non-attach rotation recovery.
5. **Size**: cli 3,978 after #49. Lead gate 4,100; if J2-4 + B1 + the attach exit exceed 4,060, report to the lead before squeezing or raising. The gate row moves to 4,100 in WP01 (sanctioned); WP02 depends on WP01 so both measure against 4,100.

## Work package design

| WP | Scope | Depends on | Lane |
|---|---|---|---|
| WP01 | Derivation (FR-001..FR-004) with the tests in alignment 1; the cli gate row 4,100; contract text, freeze row D33 and recalibration line (FR-005). | none | a |
| WP02 | R1-9 manual path (FR-006, FR-006a, FR-007): standing-only acknowledgement in the CLI with replay; attach exit with the filled-in command; real-CLI tests incl. a lost acknowledgement reply, the restart, and the ordinary-rotation negative case. | WP01 | a |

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

### IC-03 — Manual recovery after a policy change
- **Purpose**: R1-9 manual path (ruling c); automatic resume is #51.
- **Relevant requirements**: FR-006, FR-006a, FR-007; SC-002.
- **Affected surfaces**: `internal/cli/attempts.go`, `internal/cli/secrets.go`, `internal/cli/recovery.go`, `internal/wake/supervisor.go`, possibly `docs/design/slice-1-contracts/schemas/cli/governance.acknowledge.response.schema.json`, tests in `internal/cli` and `internal/wake`.
- **Sequencing/depends-on**: none.
- **Risks**: the acknowledgement bearer for a pending rotation; preserving the attempt.

## Risks

- The mission is created on main before #49 merged; the target branch merges main (with #49) before tasks are finalized, so lanes start from the merged code.
- A design question in R1-9's acknowledgement path stops for the lead.

## Post-plan review disposition

### Round 1 (Codex gpt-6.2-astra, max, read-only, 2026-11-30): NOT READY
Report: `~/agent-bus-work/da71c6be/p1fix/29-postplan-codex.md`. Lead ruling 19:57Z: option (c).
- B1 (standing-only acknowledgement reported as `outcome_unknown`): in scope, alignment 4.
- B2-B4 (automatic resume: recovery wait state, supervisor polling, real-CLI sequence tests): split to agent-bus #51 with the findings as design input.
- Notes adopted: derivation tightening and failure semantics, test non-vacuity (on-wire digests, injected Windows filesystem, empty-marker fixture kept), contract qualification of the re-approval and the standing-only acknowledgement, freeze-gate limitation (#47), gate change on WP01 with WP02 after it.

### Round 2 (Codex gpt-6.2-astra, max, read-only; the last round): NOT READY, all within WP02's scope
Report: `~/agent-bus-work/da71c6be/p1fix/29-postplan-r2-codex.md`. Folded into alignment 1 and 4: settle the verified wait (no indefinite replay of the waiting receipt); exit at both supervisor entry points; bind standing-only success to the original continuity candidate with evidence recorded before sending; `--attempt A` replay; the CLI schema standing alternative (required); real-receipt tests with the bearer and key sequence. Derivation notes: independent metadata check (back-pointing `gitdir`, no bare or `core.worktree`), keep `symlink/..` until EvalSymlinks.
