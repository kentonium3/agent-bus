---
work_package_id: WP01
title: 'Harness core: anchor, reserved current_format, run-level probe check, expected-instance materialization'
dependencies: []
requirement_refs:
- FR-001
- FR-002
- NFR-001
- NFR-004
- C-001
- C-002
planning_base_branch: fix/current-format-binding
merge_target_branch: fix/current-format-binding
branch_strategy: Planning artifacts for this mission were generated on fix/current-format-binding. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/current-format-binding unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-current-format-binding-01M8PTFM
base_commit: ed9d3ec20c083cf6451b45dec2702c9d48b117e2
created_at: '2026-11-30T18:19:07.898732+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/**
- internal/contracttest/match/**
- internal/contracttest/load/**
- internal/buildgate/vectorgate/**
- cmd/contract-test/run.go
role: implementer
tags: []
tracker_refs: []
---

# WP01: Harness core: anchor, reserved current_format, run-level probe check, expected-instance materialization

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Give contract vectors a reserved `current_format` variable whose value is the contract's pinned anchor. The anchor is the store-meta schema's `format_version` const. When a binary is supplied, the run also checks that the binary writes that format, and fails before any vector runs if it doesn't. Fields bound to the variable must validate against the schema even after the anchor changes.

## Context

- Read `kitty-specs/current-format-binding-01M8PTFM/spec.md`, `plan.md` (IC-01) and `research.md`, especially **R-5**, which is authoritative: it folds in the post-plan review and the lead's anchor condition.
- Lead condition (18:13Z): the binary is never its own oracle. The value comes from the contract anchor; the probe only checks the binary against it.
- No product code: nothing under the size gate's counted packages may change (see internal/buildgate/gates_test.go). Only internal/contracttest, internal/buildgate/vectorgate and cmd/contract-test may change.
- Recipes the vectors will use (WP03 moves the sites; you prove each recipe works):
  - request-body number: `subst["/http/body/..."] = "current_format"`;
  - argv token: `subst["/cli/argv/N"] = "template:{current_format}"`;
  - expected number: `expect.vars["/data/..."] = "current_format"`;
  - expected filename: `expect.templates` with `store-f{current_format}-...`.

### Subtask T001: Anchor reader

- Add a reader in `internal/contracttest/load` that resolves a package's store-meta schema (`schemas/store/storage-meta.schema.json`), following the `package.json` `base` chain (slice-5 inherits slice-1). It returns the `format_version` const as an integer. A missing or non-integer const is a load error.
- Test it with both real packages and a fixture package without the const.

### Subtask T002: Reserved seed

- In the run setup, seed `current_format` (a JSON number) from the anchor for every executor, beside `root`.
- Make the name reserved. The runtime refuses (a harness error, naming the vector and step) any `bind`, `vars` capture or later overwrite of `current_format`.
- Tests: same-step shadowing refused; a later-step overwrite refused.

### Subtask T003: Run-level probe check

- When a CLI binary is supplied (managed mode), resolve the probe ONCE in the outer run, not per vector. The binary configures a disposable root through its native configure path. Reuse how existing vectors configure a root through the CLI launcher (cli.go): absolute binary, isolated HOME/XDG directories, timeout, Windows SystemRoot. Then read `storage/meta.format_version` through the existing stopped-store reader (storeseam_bbolt.go / store.go).
- If the probe fails, or its value differs from the anchor, the run returns a setup error with zero vector steps executed. Add an explicit setup-error path in the runner's report and in vectorgate (main.go). A setup error is neither a product failure nor a gap, and the run exits non-zero.
- Preserve no-target and preflight-only behaviour, including tests that supply an unused binary.
- External-server mode: no probe; the anchor is used directly.
- Tests: two vectors with one probe (count the probes); a missing binary gives a setup error with zero steps; a probe value differing from the anchor gives a setup error (use a test seam that forces a different anchor or probe value). The last one is the lead's required self-test.

### Subtask T004: Expected-instance materialization

- Before an expected body (or an expected store record body) is schema-validated in the runtime matcher (match/body.go), substitute each field bound to `current_format` with the anchor value. Actual-instance validation stays as it is.
- Test: the same vector bytes, with a stopped-store read of `storage/meta` (as `ret-idle` does) and the field bound, pass against a format-2 schema and against a copy of the schema changed to const 3 with the anchor at 3.

### Subtask T005: Recipe self-tests

- Add a self-test (in the run package, using its existing test harness and fake or real binary pattern) with vectors for each recipe: a body number, an argv token, an expected number, an expected filename. Each recipe also gets a mismatch case that fails as a product failure.

## Definition of Done

- T001 to T005 done and recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- `gofmt -l .` is empty. `go vet ./...` and `go test ./... -count=1` pass; loopback-socket tests may need to run outside a sandbox.
- Both vectorgates still pass with unchanged counts: slice-1 259, slice-5 as on main, both `--require-zero-gaps`. No vector file changes in this WP.
- 0 lines changed in gated components.

## Risks

- Per-vector setup cost: the probe must run once per run, not per vector.
- Windows: the probe's configure must use the native path, so ACLs are real.

## Reviewer Guidance

- The value always comes from the anchor, never from the binary. The probe only gates the run.
- The reserved-name refusal covers every write path.
- Mutation: make the probe value win over the anchor, and the mismatch self-test must fail.

## Refusals

If a permission check or a safety check refuses any action, stop. Don't retry it, reword it or work around it. Report it in your final answer.

## Implementation command

```bash
spec-kitty agent action implement WP01 --agent codex --mission current-format-binding-01M8PTFM
```
