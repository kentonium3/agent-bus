---
work_package_id: WP06
title: Live-harness offline hardening (FR-013)
dependencies: []
requirement_refs:
- FR-013
- SC-005
planning_base_branch: feat/slice-4e2a2-hosted-closeout
merge_target_branch: feat/slice-4e2a2-hosted-closeout
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2a2-hosted-closeout. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2a2-hosted-closeout unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2a2-hosted-closeout-01M9230X
base_commit: 1a6f133466d7087649c6d06b3cd467d69d21d5db
created_at: '2026-12-05T16:32:16.606349+00:00'
subtasks:
- T027
- T028
- T029
- T030
- T031
- T032
history: []
agent_profile: implementer-ivan
authoritative_surface: cmd/agent-bus/
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- cmd/agent-bus/hosted_live_test.go
- cmd/agent-bus/hosted_live_guard_test.go
- cmd/agent-bus/hosted_tty_test.go
- cmd/agent-bus/hosted_create_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP06: Live-harness offline hardening (FR-013)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

- [spec](../spec.md): FR-013 and SC-005.
- [plan](../plan.md): "FR-013 harness hardening".
- The 4e.1 mission (`kitty-specs/slice-4e1-live-harness-01M90B4B/`), especially `live-run.md`, and the carry note in commit `5db5307` ("Deferred to 4e.2: per-log controller_log completeness, case-insensitive home aliases on macOS, bounded reads of every capture").
- Existing harness code:
  - `TestHostedLive` and its capture collection, including the `controller_log` glob (`cmd/agent-bus/hosted_live_test.go:24-60`) and `hostedReadOwnStream` (`:127-145`);
  - `hostedImplicitHomes`, `hostedProtected`, `hostedSafeParent`, `hostedBase.allows`, `hostedCaptureChannels`, `writeHostedEvidence` (`cmd/agent-bus/hosted_live_guard_test.go`);
  - `readHostedTTY` and the BSD `ECHOCTL` EOF case (`cmd/agent-bus/hosted_tty_test.go:212-221`);
  - `TestHostedProviderSequence` and `TestHostedCreateVector` (`cmd/agent-bus/hosted_create_test.go`);
  - T3's home resolution `discoveryBase` (`internal/hostedtransport/discovery.go`) and its test (`discovery_drift_test.go`).

## Standing rules (binding for this WP)

- **Test-only.** No product file changes. No cap change.
- **Offline.** No live T3 or provider call; the live run itself stays in 4e.2b.
- **Red, then green (SC-005).** For each item, write the test first, show it fails on the current harness, then fix the harness. Record the failing and passing output for each in the review notes.
- **Skips never hide a provisioned failure.** Each skip is taken only when its provisioned inputs are absent, with a stated reason. When the inputs are present, a failure still fails.
- **Out-of-map.** If the drift test (T030) must live in `internal/hostedtransport/discovery_drift_test.go` (owned by WP01), keep the edit test-only and name it in the commit with the rationale. Prefer `cmd/agent-bus/hosted_live_guard_test.go`.
- **Hygiene.** `gofmt`. Never print the process environment. Write `kentonium3/agent-bus#N`.

## Objective

Land the five deferred 4e.1 offline harness items and the two provisioned-input skips, so that 4e.2b's live run starts from a hardened harness.

## Subtasks

### T027 — Every expected controller log must be present

- Today the `controller_log` channel is a glob (`suite-*/controller-log-*`), so a missing log for one suite passes silently.
- Make collection enumerate the **expected** controller logs (one per started controller the run knows about) and fail when any is missing or empty. "Present" is per log, not "at least one match".
- Test: a fixture with two expected logs where one is missing fails; with both present it passes.

### T028 — Every capture read is bounded and fails closed

- Audit every read of a capture channel (`argv`, `env`, `stdout`, `stderr`, `controller_log`, `t3_stdout`, `t3_stderr`, the evidence file, marker files). Each read uses a limit (as `hostedReadOwnStream` does with `io.LimitReader`) and treats "over the limit" as a failure, never as truncated success.
- Test: an oversized fixture for each channel type fails closed; a normal-size one passes.

### T029 — Case-insensitive home aliases are refused on macOS

- On a case-insensitive file system (macOS default), a base path that differs from a protected home only by letter case aliases the same directory. `hostedProtected` and `hostedBase.allows` must refuse it.
- Compare resolved paths case-insensitively when the file system is case-insensitive. Detect this with a probe in a temp directory, not by `GOOS` alone.
- Test: on a case-insensitive file system, a case-variant of a protected home is refused; on a case-sensitive one, the test skips with a stated reason.

### T030 — A drift test catches a new home source

- The harness's list of implicit T3 homes (`hostedImplicitHomes`) must stay in step with every home source T3's discovery uses (`discoveryBase`: `T3CODE_HOME`, `HOME/.t3`, the worktree and module `.t3`, and any others).
- Add a test that fails when the transport gains a home source the harness does not protect. For example, enumerate the sources through one shared exported list or a table the test checks both sides against.
- Test: adding a fake source to one side only makes it fail.

### T031 — The BSD EOF echo strip is anchored after the prompt

- BSD `ECHOCTL` echoes EOF as `^D` followed by two backspaces. The strip must match **only** immediately after the prompt, never anywhere else in the output.
- Test: an input whose echoed text contains `^D\b\b` mid-line keeps it; the real EOF echo right after the prompt is stripped.

### T032 — Provisioned-input skips

- `TestHostedProviderSequence`: skip with a reason when the harness-provisioned executables are absent (worker A's FYI, lead 2026-12-04 21:07Z). One guard line.
- `TestHostedCreateVector` subtests `hc-hosted-pairing-restore` and `hc-hosted-create-closed-control`: skip with a reason when the vectorgate's provisioned inputs are absent (lead 2026-12-05 06:15Z). These fail when run directly outside the vectorgate on `main`.
- Test: with inputs absent, each skips with its reason; with inputs present (the vectorgate run), each runs and a forced failure still fails.

## Definition of Done

- [ ] T027–T032 implemented, each with recorded red-then-green output.
- [ ] `go test -tags hostedintegration ./cmd/agent-bus/...`, the full untagged `./...`, the full tagged set and the slice vectorgate pass.
- [ ] No product file changed.

## Reviewer guidance

- Each test really fails on the pre-change harness.
- No skip can hide a provisioned failure.
- Every capture read has a limit and fails closed when it is exceeded.

## Implementation command

```bash
spec-kitty agent action implement WP06 --agent codex --mission slice-4e2a2-hosted-closeout-01M9230X
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2a2-hosted-closeout`. Execution worktrees are allocated per computed lane from `lanes.json`.
