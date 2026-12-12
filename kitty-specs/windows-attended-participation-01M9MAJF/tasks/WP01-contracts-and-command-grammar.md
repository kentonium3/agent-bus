---
work_package_id: WP01
title: Contracts and command grammar (IC-01)
dependencies: []
requirement_refs:
- NFR-001
- NFR-002
planning_base_branch: feat/windows-attended-participation
merge_target_branch: feat/windows-attended-participation
branch_strategy: Planning artifacts for this mission were generated on feat/windows-attended-participation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/windows-attended-participation unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-windows-attended-participation-01M9MAJF
base_commit: 62d3db7f673c887d28111db92677e34d1850c1d9
created_at: '2026-12-12T05:57:09.814469+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
phase: Phase 1 - Contracts first
history:
- at: '2026-12-12T05:40:11Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent:
- docs/design/slice-1-contracts/schemas/cli/launch.print.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/enroll.advance.response.schema.json
execution_mode: code_change
model: ''
owned_files:
- docs/design/slice-1-contracts/schemas/cli/launch.print.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/enroll.advance.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/install.configure.response.schema.json
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/vectors/cli-local.json
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/catalogue.json
- internal/contracttest/gates/testdata/**
- internal/contracttest/run/**
- internal/cli/commands.go
- internal/cli/help.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 – Contracts and command grammar (IC-01)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter (or any user-defined profile), and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## ⚠️ IMPORTANT: Review Feedback

**Read this first if you are implementing this task!**

- **Has review feedback?**: Check the `review_ref` field in the event log (via `spec-kitty agent tasks status`).
- **You must address all feedback** before your work is complete. Feedback items are your implementation TODO list.
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP01 --note "..."` (stored in the status event log).

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log.]*

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `` `<div>` ``, `` `<script>` ``
Use language identifiers in code blocks: ````go`,````bash`

---

## Delivery posture (quoted verbatim; you write tests in this WP, so it applies to you)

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

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objectives & Success Criteria

Publish the v1 contract for the two new commands before any implementation (charter P2, NFR-001), and register their command grammar so the CLI surface is fixed up front.

Done when:
- Two new response schemas exist and validate: `urn:agent-bus:contract:cli.launch.print.response:1` and `urn:agent-bus:contract:cli.enroll.advance.response:1`.
- The `install.configure` response schema's `unsafe_location` `data.role` enum includes `wake_config`.
- `surfaces.md` has a `launch print` section (next to "The wake channel: agent-bus attach") and an `enroll advance` section (under the join flow), plus the one-sentence `session.join` reuse amendment from post-plan review round 2.
- Five vectors exist in `vectors/cli-local.json` with one index row each in `contract-tests.md`: `cl-launch-new`, `cl-launch-resume`, `cl-launch-unsafe`, `cl-enroll-wait-range`, `cl-enroll-boundary`.
- `freeze.md` has a change-log entry naming all of the above.
- `agent-bus launch print` and `agent-bus enroll advance` parse with the grammar in the contracts and show help. With no handler registered yet, they return the existing `contract.ErrNotBuilt` result (see `internal/cli/render.go:39-41`).
- `go run ./cmd/contract-test validate docs/design/slice-1-contracts` passes and every gate test in `./internal/contracttest/gates` passes.

## Context & Constraints

- Normative sources: `kitty-specs/windows-attended-participation-01M9MAJF/contracts/launch-print.md` and `kitty-specs/windows-attended-participation-01M9MAJF/contracts/enroll-advance.md`. Copy their grammar, result tables and `data` shapes; do not invent fields.
- **No new result codes** (R-06). Every code used is already in `catalogue.json`: `ok`, `unchanged`, `usage_invalid`, `credential_missing`, `unsafe_location`, `busy`, `state_conflict`, `acknowledgement_required`, `outcome_unknown`, `bus_unreachable`, `unsupported`, plus pass-through bus refusals. Only touch `catalogue.json` if the validator requires the new operations to be listed there; do not add codes.
- The `contract` size budget is exact and counts `.go` files under `internal/contract`, `internal/core` and `docs/design/slice-1-contracts` (only `embed.go` there). JSON and Markdown don't count. If you touch no `.go` file there, the budget is unchanged.
- Existing schema examples to copy the style from: `docs/design/slice-1-contracts/schemas/cli/install.configure.response.schema.json`, `session.join.response.schema.json`.
- Existing vector style: the top of `vectors/cli-local.json` (`cl-configure`), using `"surface": "cli"` steps with `argv`, `subst` and `expect` (`exit`, `schema`, `body`).
- **Why the grammar rows are here and not in WP03/WP05:** `internal/cli/commands.go` would otherwise be edited by two parallel lanes. Putting both rows in WP01 keeps `owned_files` disjoint. The grammar is part of the CLI contract, so this is consistent with P2.

## Subtasks & Detailed Guidance

### Subtask T001 – Response schemas

- **Purpose**: Fix the result shape of both commands (NFR-001, NFR-002).
- **Steps**:
  1. Create `schemas/cli/launch.print.response.schema.json` (`$id` `urn:agent-bus:contract:cli.launch.print.response:1`). Envelope as the other CLI response schemas (`schema_version`, `operation` `launch.print`, `status`, `code`, `message`, `data`, `next_step`). Success `data` for `ok` and `unchanged`: `conversation_ref`, `mode` (`new` | `resume`), `wake_config_file`, `workspace`, `executable`, `argv` (array of strings, exactly 7 items in the shape the contract shows), `command`. Refusals: `usage_invalid` (data null), `credential_missing` (null), `unsafe_location` (`{"role": "wake_config", "path": <string>}`), `state_conflict` (null), `busy` (`retry_after_seconds`: 1), `unsupported` (as `install.configure` has it today).
  2. Create `schemas/cli/enroll.advance.response.schema.json` (`$id` `urn:agent-bus:contract:cli.enroll.advance.response:1`). Success `data`: `conversation_ref`, `boundary` (enum `project`, `role`, `workspace`, `approval`, `acknowledgement`, `restart`, `channel`, `ready`), `actor` (`agent`, `operator`, `none`), `intent` (object or null: `id`, `state`, `scope` object-or-null with `project`, `role`), `session` (string or null), `choices` (array of `{label, command (string or null), approver (agent|operator)}`), `instructions` (present only at `acknowledgement`: `project`, `role`, `digest` 64 lowercase hex, `quoted`), `waited_seconds` (integer 0–30). Refusals per the contract's result table; `acknowledgement_required` carries the new boundary in `data`.
  3. In `install.configure.response.schema.json`, add `wake_config` to the `unsafe_location` `data.role` enum. Change nothing else there.
- **Files**: the three schema files above.
- **Notes**: Add no member that could carry a secret: no bearer, prospective secret, proof or nonce fields.

### Subtask T002 – surfaces.md sections

- **Purpose**: The human-readable contract (P2).
- **Steps**:
  1. Add a `launch print` section next to "The wake channel: agent-bus attach": grammar, the new-versus-resume rule, the absolute-executable rule (`exec.LookPath` then `filepath.Abs`, version-checked on that exact path), the rendering rule (Windows `Set-Location -LiteralPath '<P>' -ErrorAction Stop; & '<executable>' '<arg>' …`; elsewhere `cd -- '<P>' && '<executable>' '<arg>' …`; single quotes, `'` and smart single quotes doubled on PowerShell, `'\''` on POSIX), the result table, and "no seat or reservation state, no bus request, no secret read". Note the fallback form the contract allows if `-ErrorAction Stop` does not stop the line on both PowerShell 5.1 and 7.x; WP05 picks one empirically and updates this sentence only if it must.
  2. Add an `enroll advance` section under the join flow: grammar, the algorithm steps 0–6, the convergence rule, the result table and the `data` shape, the secrets rule. Copy from `contracts/enroll-advance.md`, condensed but complete.
  3. **Round-2 amendment** (lead ruling 2026-12-12 05:38Z): in the `session.join` reuse rules (near "A rejoin without a project reuses the pending unscoped intent", around line 816), add one sentence: *An unscoped join whose `bearer_sha256` equals a pending scoped intent's prospective hash returns that intent instead of superseding it; a request with a different hash is unchanged.* WP04 implements it in `internal/membership/join.go`.
- **Files**: `docs/design/slice-1-contracts/surfaces.md`.

### Subtask T003 – Five vectors and their index rows

- **Purpose**: Black-box cases for shape and usage refusals (the plan's test budget, "Vectors" row). Behaviour is owned by the Go tests N1–N4, not by vectors.
- **Steps**:
  1. Add to `vectors/cli-local.json` (keep the suite's existing setup):
     - `cl-launch-new`: absent wake file → `ok`, `mode` `new`, `argv[0]` `--session-id`, `argv[1]` equals the reference written into the file; schema validates.
     - `cl-launch-resume`: rerun with `--resume` → `unchanged`, `argv[0..1]` = `--resume C` with the same `C`.
     - `cl-launch-unsafe`: a group-readable wake file (POSIX fixture) → `unsafe_location`, `data.role` `wake_config`, stdout is one JSON document. If the harness cannot make a group-readable file on Windows, mark it platform-pending for Windows the way existing POSIX-only vectors are marked (find an existing example with `grep -rn "os:" docs/design/slice-1-contracts/vectors | head`).
     - `cl-enroll-wait-range`: `--wait 31` → `usage_invalid`, one JSON document, no request sent.
     - `cl-enroll-boundary`: a project with an open worker role → `ok`, `boundary` `acknowledgement`, `instructions` present, schema validates, no prospective bearer in the output (use the existing secret-marker or `stdout_not_contains` mechanism).
  2. The launch vectors need a `provider_program` that passes the version floor. Reuse the existing fake provider (`internal/contracttest/fakeprovider`) and the way `install configure --provider-program` is set in existing vectors. If a vector needs a harness action that does not exist (for example, chmod a file group-readable), add the smallest action in `internal/contracttest/run` and say so in the commit message. Do not add speculative harness features.
  3. Add one row per vector to `contract-tests.md` under the "Local commands" section, in the existing column format (Vector, What the test asserts, Codes asserted, Cites).
  4. Update any frozen-ID or pin list the gates require (`internal/contracttest/gates/testdata/frozen-vector-ids.txt`, `freeze-rows.txt`, or what the failing gate names). Use the repo's update mechanism if one exists (`grep -n "update" internal/contracttest/gates/freeze_rows_test.go`); do not hand-craft hashes.
- **Files**: `vectors/cli-local.json`, `contract-tests.md`, `internal/contracttest/gates/testdata/*` as required, `internal/contracttest/run/*` only if a harness action is missing.
- **Notes**: These vectors are **expected to fail** `TestConformanceFrozenPackage` in this WP (the commands are not built yet). That is the "red" half of contracts-first. Confirm that exactly these five IDs fail, and that they fail because the command is not built, not because the vector is malformed.

### Subtask T004 – freeze.md change-log entry

- **Steps**: Add one entry under the slice-1 change log naming: the two new response schemas, the `install.configure` role-enum addition, the two `surfaces.md` sections, the `session.join` same-hash reuse sentence, and the five vector IDs. Follow the format of the most recent entries. If `TestFreeze` requires a new freeze ID row, add it as the gate's error message describes.
- **Files**: `docs/design/slice-1-contracts/freeze.md`.

### Subtask T005 – Command grammar and help

- **Purpose**: Fix the CLI surface so WP03 and WP05 only add handlers.
- **Steps**:
  1. In `internal/cli/commands.go`, add two `define` rows with `method` `""` (local command), `noBearer`, status 0, not keyed:
     - `launch.print` with options `wake-config:F [resume] [workspace:P]` (check how existing flag-only options such as `[restart]` or `[yes]` are written);
     - `enroll.advance` with options `conversation:C [project:P] [role:R] [digest:D] [wait:S]`.
     Place `launch.print` next to `attach`, and `enroll.advance` next to `session.join`. `--json` is global; check how other rows handle it.
  2. In `internal/cli/help.go`, add one-line `commandDescriptions` entries for both, if that map is used for every command (follow the neighbours).
  3. Check `agent-bus launch print --help` and `agent-bus enroll advance --help` print usage, and that a plain run returns the not-built result as one JSON document under `--json`.
  4. Measure the `cli` component. It has **zero headroom** (7,199 / 7,199). Raise the `cli` budget in `internal/buildgate/gates_test.go` by exactly the measured delta, with the reason `// WP01 windows-attended-participation: launch.print and enroll.advance grammar rows, measured +N`.
- **Files**: `internal/cli/commands.go`, `internal/cli/help.go`, `internal/buildgate/gates_test.go`.
- **Notes**: Usage validation that the grammar cannot express (`--wait` range, `--digest` together with `--project`/`--role`) belongs to the handler in WP03, not here.

### Subtask T006 – Validate and hand in

- **Steps**:
  1. `go run ./cmd/contract-test validate docs/design/slice-1-contracts`.
  2. `go test -count=1 ./internal/contracttest/... ./internal/cli ./internal/buildgate`.
  3. `go test -count=1 -run '^TestConformanceFrozenPackage$' -v ./internal/contracttest/run`: exactly the five new IDs fail, each because the command is not built.
  4. Record the five expected-red IDs in a progress note: `spec-kitty agent tasks add-history WP01 --note "..."`.

## Test Strategy

No Go test is added in this WP. The vectors are the contract's black-box cases. The contract validator and the gate tests are the checks.

## Risks & Mitigations

- **The vector harness cannot drive a case** (the plan's IC-01 risk): keep vectors to shape and refusal cases as listed. If one of the five truly cannot be expressed, stop and report rather than weaken it.
- **Freeze gates reject the change**: follow the gate's own error message and update mechanism; never edit pin hashes by hand.
- **Grammar row shape**: if `define` cannot express a flag-only option the contract needs, stop and report; do not change the grammar engine.

## Review Guidance

- Schemas match the contracts field for field; no secret-bearing member; no new code.
- The `session.join` amendment sentence is exactly the round-2 rule (same hash adopts, different hash unchanged).
- Exactly five new vectors, five index rows, one freeze entry.
- `cli` budget raised by the measured delta only, with the reason, in the same commit.
- Conformance: only the five new IDs are red, as not built.

## Rules that apply to every work package in this mission

- **Read first:** `kitty-specs/windows-attended-participation-01M9MAJF/spec.md`, `kitty-specs/windows-attended-participation-01M9MAJF/plan.md` (especially "Test budget", "Size-gate impact" and the Implementation Concern Map), `kitty-specs/windows-attended-participation-01M9MAJF/research.md`, `kitty-specs/windows-attended-participation-01M9MAJF/data-model.md`, `kitty-specs/windows-attended-participation-01M9MAJF/contracts/launch-print.md`, `kitty-specs/windows-attended-participation-01M9MAJF/contracts/enroll-advance.md`. The contracts are normative. If code and a contract disagree, stop and report; do not silently pick one.
- **Language:** Go (`go.mod`: Go 1.27.4). No dependency is added, upgraded or removed (charter P12, R-07).
- **No live host changes (C-005).** Do not install services, edit the user's real client configuration, or touch real wake files. Open no credential, token or account file on the host. Never print the process environment. Tests use temporary directories and fixtures only.
- **Git hygiene:** commit in your lane worktree only. No `git stash`, `rebase`, `--force` or `push`. Stage files by name (`git add <path>`), never `git add -A`.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets (P11, FR-005, I-7):** nothing you add may print a bearer, prospective secret, registration secret, launch proof or channel nonce to stdout or stderr.
- **JSON discipline (P6, NFR-002):** under `--json`, stdout carries exactly one JSON document and nothing else, refusals included. Use only catalogued result codes (R-06): no new codes.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds the per-component line budgets (`countLines` counts non-test `.go` lines). If your change takes a component past its budget, raise that one budget by exactly the measured delta, with a one-line reason comment naming this WP, in the same commit as the code. `launcher` and `contract` are exact budgets: they must equal the measured count. Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate` (the log prints `component lines limit`). `internal/buildgate/gates_test.go` is owned by WP01; every other WP may edit **only its own component's budget line** there, as a sanctioned out-of-map edit. Record it in your commit message.
- **Test budget (NFR-006):** the mission has exactly 4 new owning tests (N1–N4) and 1 extension (E1). Do not add any other new top-level `Test` function. Each table row names the risk it guards in its row name or a comment.
- **Contract vectors:** `TestConformanceFrozenPackage` (`internal/contracttest/run/conformance_test.go`) runs every slice-1 vector against a freshly built binary under `go test ./...`. WP01 publishes five new vectors before the code exists, so they fail until their owning WP lands: `cl-enroll-wait-range` and `cl-enroll-boundary` go green in WP03; `cl-launch-new` and `cl-launch-resume` in WP05; `cl-launch-unsafe` in WP06. Every other vector must stay green in every WP. Check with `go test -count=1 -run '^TestConformanceFrozenPackage$' -v ./internal/contracttest/run` and read the failing vector IDs.
- **Before handing in:** `gofmt -l .` is empty; `go build ./...`; `go vet ./...`; `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...` (cross-compile check: CI runs Linux, macOS and Windows); `go test ./...` for the packages you touched plus `./internal/buildgate`; `go run ./cmd/contract-test validate docs/design/slice-1-contracts`.
- **Out-of-map edits:** stay inside `owned_files`. The only sanctioned exceptions are named in this prompt. Anything else needs a one-line rationale in the commit message and a note via `spec-kitty agent tasks add-history WP01 --note "..."`.

## Branch Strategy

- **Strategy**: Planning artifacts were generated on `kitty/mission-windows-attended-participation-01M9MAJF`; completed changes merge into `feat/windows-attended-participation`.
- **Planning base branch**: feat/windows-attended-participation
- **Merge target branch**: feat/windows-attended-participation
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.

> These fields are populated automatically by `spec-kitty agent mission finalize-tasks`.
> Do NOT change them manually unless you are certain the branch topology has changed.

## Progress & Status

Progress, history, and status all live in the status event log
(`status.events.jsonl`) — never in this prompt file. Do **not** hand-edit a
history section here.

- **Record a progress note**: `spec-kitty agent tasks add-history WP01 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP01 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP01 --agent codex --mission windows-attended-participation-01M9MAJF
```
