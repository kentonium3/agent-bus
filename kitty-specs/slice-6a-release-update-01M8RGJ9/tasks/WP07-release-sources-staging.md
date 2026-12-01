---
work_package_id: WP07
title: 'Install: release manifest, sources (directory and GitHub), trust, confinement, staging'
dependencies:
- WP04
requirement_refs:
- FR-002
- FR-003
- NFR-005
- C-003
planning_base_branch: feat/slice-6a-release-update
merge_target_branch: feat/slice-6a-release-update
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6a-release-update. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6a-release-update unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6a-release-update-01M8RGJ9
base_commit: e8bfd16fcf2744cdfdfd7660c89fbf1b8500adf1
created_at: '2026-12-01T11:35:46.021781+00:00'
subtasks:
- T027
- T028
- T029
- T030
- T031
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/release.go
- internal/install/release_test.go
- internal/install/source.go
- internal/install/source_test.go
- internal/install/source_github.go
- internal/install/source_github_test.go
- internal/install/stage.go
- internal/install/stage_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/release.go
- internal/install/release_test.go
- internal/install/source.go
- internal/install/source_test.go
- internal/install/source_github.go
- internal/install/source_github_test.go
- internal/install/stage.go
- internal/install/stage_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP07: Install: release manifest, sources (directory and GitHub), trust, confinement, staging

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

`kitty-specs/slice-6a-release-update-01M8RGJ9/spec.md` (including its dated amendments), `plan.md`, `research.md` and `data-model.md`.

**Precedence:** in plan.md, the section "Post-plan review R2 revision (2026-12-01)" governs where it differs from the "Post-plan review R1 revision", and both govern where they differ from the earlier text. The same applies to the dated amendments in spec.md, research.md and data-model.md. The lead's rulings D1, D2, D5, D6 and D7 are binding.

## Objective

Read and trust a release: decode the manifest with the R2-10 grammars, fetch from a local directory or this repository's GitHub release with independent limits, check the operator's pin before any network access, and stage verified bytes into the release directory.

## Context

D2 (binding) and R1-10, R1-14, R2-10, R2-13. This WP is tested by standalone Go tests only; the CLI entry points arrive in WP08.

**Depends on:** WP04.

## Standing rules (binding for this WP)

- `GOTOOLCHAIN=go1.27.4` for every Go command.
- **Never print the process environment**: no `env`, `printenv`, `set`, `export -p`, full `go env`, or `os.Environ()` dumps, in commands, tests or logs. Check one named variable at a time, and only whether it is set.
- **Wait on background jobs by PID** (`wait $pid`); never `pgrep -f` loops. Verify that a killed process is gone by its PID.
- **Run `gofmt -l .` (empty output) before any push**; CI fails on it.
- **Any change to a row in `docs/design/slice-1-contracts/freeze.md`** must run `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows` and commit the regenerated pin. Only WP03 owns freeze.md and its pin in this mission.
- **Public repository.** Cite issues repo-qualified (kentonium3/agent-bus#24); never a bare number. No machine, host or account names, private repository names, personal paths, emails, IPs or secrets in code, tests, fixtures, commit messages or notes.
- **No live installs (D5).** Every test and vector uses temporary roots.
- **Shared contract files** (freeze.md and its pin, the frozen-id list, surfaces.md, the contract-tests.md vector index) belong to **WP03** alone. If this WP needs a change there, stop and report it; do not edit them.
- **Gate rows** (`internal/buildgate/gates_test.go`) belong to **WP04**, the first WP that crosses a gate. It lands all four ruled rows as its first edit: platform 1,500 and storage 3,350 with reason `lead recalibration 2026-12-01 (5): 6a after the R2 fold`; cli 4,450 and contract 1,200 with reason `lead recalibration 2026-12-01 (4): 6a and 4a estimates after plan`. Install stays 5,200.
- **Stay inside `owned_files`.** A small out-of-map edit needs a one-line rationale in the handoff.
- On any unexpected spec-kitty behaviour, stop and report the command, its output and `git status --short`.
- **Report the measured size per component** in the handoff: run `go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1` and quote the lines for install, plus the total, against the plan's estimate. If a gate would be crossed, stop and report the numbers; do not squeeze code to fit.

### Subtask T027: Manifest decode and grammars

**Steps**:

`version` `^[0-9]{1,6}\.[0-9]{1,6}\.[0-9]{1,6}(-[0-9A-Za-z.]{1,32})?$`; `file` `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`, rejecting Windows device names (CON, PRN, AUX, NUL, COM1-9, LPT1-9, any case, any extension) and a trailing dot or space on every OS; one artefact per (os, arch); size ≤ 256 MiB; version ordering. Malformed manifest: `release_invalid`. No artefact for this platform: `unsupported` with `data.supported`.

**Files**: `release.go`.

### Subtask T028: Pin and trust

**Steps**:

`--sha256` must be 64 lowercase hex (`usage_invalid` otherwise). No pin: `approval_required` **before any network access**. A manifest whose sha256 differs from the pin: `release_untrusted` (digest mismatch only). A release-published hash is diagnostic only.

**Files**: `release.go`, `source.go`.

### Subtask T029: Local directory source

**Steps**:

Absolute directory only. Open through `os.OpenRoot`; `Stat` on the opened handle must be a regular file (no links or reparse points); read with `LimitReader(size+1)` and require exactly the manifest size then EOF (manifest capped at 64 KiB the same way). A disallowed `--source` form is `usage_invalid`.

**Files**: `source.go`.

### Subtask T030: GitHub source

**Steps**:

`github:<tag>` with a constant base URL for this repository; `url.PathEscape` on the tag and file; a per-instance `http.Client` (default transport, so `HTTPS_PROXY` applies); every hop HTTPS, at most 5 redirects, 5-minute deadline. Transport failure or non-200: `source_unreachable`. A redirect to a non-HTTPS URL: `source_unreachable` with `data.reason: "insecure_redirect"`. Tests with an `httptest` TLS server and a client trusting its root: allowed HTTPS redirect, downgrade refused (`in-plan-source-insecure-redirect` lives here as a Go test), over-limit, deadline.

**Files**: `source_github.go`.

### Subtask T031: Staging

**Steps**:

Create `releases/.staging-<op>/` exclusively (owner-only), write the artefact and `release.json`, hash the bytes actually written, verify against the manifest, then `platform.PublishDir` to `releases/<id>` (id `<version>-<sha256[:12]>`). An existing id is reused only on a full-digest match. Verification failure: `staging_failed`, staging moved to `.failed-<op>`. Write failure: `staging_io_failed` with `data.reason`.

**Files**: `stage.go`.

## Definition of Done

- `go test ./internal/install -run 'Release|Source|Stage'` passes on three OSes.
- Size gate reported for install.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- The handoff lists the measured size per component (or states that no gated component changed).

## Acceptance commands

```bash
gofmt -l .
go test ./internal/install -count=1
go test ./internal/buildgate -run 'TestSizeGate$|TestLinkedModules$|TestImportGraph$' -v -count=1
```

## Risks

- Trusting `Content-Length`; never.
- Opening by name then checking; check the opened handle.

## Reviewer Guidance

Check that nothing touches the network or the release directory before the pin is checked, and that every limit is enforced by bytes read.

## Review notes

Notes from the post-plan round-4 review and later reviews that are not high-severity data-loss or security findings are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6a-release-update-01M8RGJ9`. They consolidate into `feat/slice-6a-release-update`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP07 --agent <name> --mission slice-6a-release-update-01M8RGJ9
```
