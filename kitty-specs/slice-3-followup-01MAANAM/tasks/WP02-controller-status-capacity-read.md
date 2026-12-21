---
work_package_id: WP02
title: Controller status names capacity.read (IC-01)
dependencies:
- WP01
requirement_refs:
- FR-004
planning_base_branch: feat/slice-3-followup
merge_target_branch: feat/slice-3-followup
branch_strategy: Planning artifacts for this mission were generated on feat/slice-3-followup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-followup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-3-followup-01MAANAM
base_commit: 2a12bd597df4a9b6fba56850f2b144faa8498f96
created_at: '2026-12-20T22:06:13.912565+00:00'
subtasks:
- T007
- T008
- T009
phase: Phase 1 - Capacity
history:
- at: '2026-12-20T22:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/status/
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- internal/status/controller.go
- internal/status/types_test.go
- internal/contracttest/gates/frozen_fields_test.go
- docs/design/slice-5-contracts/**
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 – Controller status names capacity.read (IC-01)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log. Address every item.]*

---

## Objectives & Success Criteria

`controller.status` lists every store family with the operation that reads it. The `messaging/capacity` family still says `controller.status` because no read existed; WP01 added `capacity.read`. Point the family at it, and let the slice-5 contracts know the two new op names.

Done when `controller.status` reports `"read": "capacity.read"` for `messaging/capacity`, the slice-5 schemas and vectors agree, and `contract-test validate docs/design/slice-5-contracts` plus the slice-5 conformance run are green.

This is a mechanical contract change with a wide but shallow blast radius. Do it in one commit with one dated freeze note.

## Context

- Issue #182 (FR-006 part): "Switch it to `capacity.read` when the op lands, in `internal/status/controller.go` and the slice-5 `controller.status` schema."
- `docs/design/slice-5-contracts/surfaces.md` (~line 87) says the family reads through `controller.status` "until capacity.read lands".
- The survey (2026-12-20) found every pinned place; re-grep to confirm before editing: `grep -rn '"messaging/capacity"' docs/design/slice-5-contracts internal` and `grep -rn 'statusRead\|"read": "controller.status"' internal/status internal/contracttest`.

## Subtasks & Detailed Guidance

### Subtask T007 – Code

**Steps.**
1. `internal/status/controller.go` `familyReads`: `"messaging/capacity": "capacity.read"`.
2. `internal/status/types_test.go` (~lines 130–152): the switch that sets `family.Read` gains the capacity case.
3. `internal/contracttest/gates/frozen_fields_test.go` (~755–790, `applyFrozenCapacityChange`): it inserts the capacity family with `"read": "controller.status"` into frozen slice-5 family arrays. Update the inserted value to `capacity.read`, keeping the dated D89 comment style and adding a one-line dated note for this change.

### Subtask T008 – Slice-5 schemas and text

**Steps.**
1. `docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json`: the `read` const for the capacity family row (~line 296) becomes `capacity.read`; the `read` enum (~line 355: `controller.status, message.delivery, message.read, session.status, work.read`) gains `capacity.read`; the `last_change.name` enum (~437–500) gains `capacity.request` (records written by WP01 carry it).
2. The CLI `controller.status` response schema (~line 119 `read` const) changes the same way.
3. `docs/design/slice-5-contracts/schemas/local/log-line.schema.json` `operation` enum (~31–80) gains `capacity.request` and `capacity.read` (every op is logged; check how `work.defer` got there).
4. `docs/design/slice-5-contracts/surfaces.md` ~line 87: replace "until capacity.read lands" with the current fact.
5. Both controller.status schemas are pinned in freeze row D89 (`docs/design/slice-1-contracts/freeze.md`): add the dated note and regenerate `freeze-rows.txt` (sanctioned shared edit).

### Subtask T009 – Slice-5 vectors

**Steps.** Update every vector line that pins the capacity family's read op. The 2026-12-20 survey found them in `docs/design/slice-5-contracts/vectors/`: `status.json` (~16 lines), `snapshot.json` (2), `compact.json` (2), `logs.json` (1), `migrate-report.json` (~3), `retention.json` (~5). Change only the value for the `messaging/capacity` entry; every other line stays byte-identical. Prefer a small script that edits only lines matching the capacity family's `read` and verify with `git diff --stat` and a full diff read. Then run the slice-5 conformance (find how slice-5 vectors are run: `go run ./cmd/contract-test run --cli <bin> docs/design/slice-5-contracts` or the package's own test) and `go run ./cmd/contract-test validate docs/design/slice-5-contracts`.

## Test Strategy

No new vector: the existing slice-5 status vectors own controller status; they are updated, not added.

## Risks & Mitigations

- **Over-broad replace** touching another family's `read`: edit by matching the capacity family entry only; read the whole diff.
- **Frozen-vector drift**: the gates tests compare frozen vectors against their recorded form; run `go test ./internal/contracttest/...` and fix pins with their own update flags only, never by hand-editing generated pin files.

## Review Guidance

- Only the capacity family's `read` changed; enums gained the two ops; one dated note.

## Rules that apply to every work package in this mission

- **Read first:** `kitty-specs/slice-3-followup-01MAANAM/spec.md`, `plan.md`, `research.md` (the **"Post-plan review folds" section at the end overrides** any earlier decision it contradicts), `data-model.md` and `contracts/surfaces.md`. Slice 3's record (`kitty-specs/slice-3-work-lifecycle-01M9MWX3/`) is background; where it disagrees with this mission's research F-08 corrections, this mission wins. If code and a contract disagree, stop and report; do not silently pick one.
- **Language:** Go (`go.mod`: Go 1.27.4). Standard library only. No dependency is added, upgraded or removed (charter P12).
- **One lane, one chain.** WP01→WP02→WP03→WP04→WP05 run in order in a single lane; each builds on the previous one's merged code.
- **No live host changes.** Never touch a live bus root, port, unit or session. Open no credential, token or account file. Never print the process environment. Tests use temporary directories and the contract fixture only.
- **Git hygiene:** commit in your lane worktree only. No `git stash`, `rebase`, `--force` or `push`. Stage files by name (`git add <path>`), never `git add -A`. Run no Spec Kitty command; the orchestrator runs every spec-kitty and git-lifecycle command.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets (P11, NFR-003):** nothing you add may put a bearer, credential or secret into a result, projection, descriptor, notice, alert or log.
- **Contract discipline (P2, NFR-001):**
  - Publish the schemas of your own surface in the same commit as its code. Validator check 7 (`internal/contracttest/validate/coverage.go`) needs an owning vector for every operation/result pair the response schema lists.
  - Freeze row for this mission's contract changes is **D89** in `docs/design/slice-1-contracts/freeze.md`: append your schema files and a dated one-line note ("2026-12-20, slice 3 follow-up WPnn: …"), then regenerate `internal/contracttest/gates/testdata/freeze-rows.txt` with `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows` (check the exact test name in `freeze_rows_test.go`).
  - Edit JSON in place: no reserialization churn. Unchanged lines stay byte-identical.
  - Use only catalogued result codes; no new codes.
  - Every new or changed behaviour has exactly one owning black-box vector. Index a new vectors file in `docs/design/slice-1-contracts/contract-tests.md` like the existing ones, and add new vector IDs to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` by hand (there is no update flag; `frozen_ids_test.go` fails until they are listed).
  - Before relying on a new vectors file, check the harness loads and runs it: `go build -o /tmp/<dir>/agent-bus ./cmd/agent-bus` then `go run ./cmd/contract-test run --cli /tmp/<dir>/agent-bus --only <id> docs/design/slice-1-contracts`. If it does not load, stop and report.
- **Sanctioned shared-file edits for every WP** (out-of-map, record them in the commit message): your own row additions to `freeze.md` D89 and the regenerated `freeze-rows.txt`; `frozen-vector-ids.txt`; `contract-tests.md` index rows; budget lines in `internal/buildgate/gates_test.go` for components you grew; your own known-limitations or feature lines in `README.md`.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds per-component ceilings of non-test `.go` lines (`contract` and `launcher` are exact). If your change takes a component past its budget, raise that one budget by exactly the measured delta, with a one-line reason naming this WP, in the same commit as the code. Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`.
- **Test budget (lean posture):** owning checks are vectors. The mission adds **no new top-level Go `Test` function**; extend an existing table only where a vector cannot reach the behaviour. Every test or vector names the risk it guards.
- **Before handing in:**
  - `gofmt -l .` is empty;
  - `go build ./...`, `go vet ./...`, `GOOS=windows go vet ./...`, `GOOS=darwin go vet ./...`;
  - `go test -count=1 ./...` (the full suite; socket tests run in this environment);
  - `go test -count=1 -tags contractclock ./...` for packages with clock-tagged tests you touched;
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (and `docs/design/slice-5-contracts` if you touched it);
  - the full conformance run of every vector file you touched against the built binary.
- **Out-of-map edits:** stay inside `owned_files` plus the sanctioned edits above. Anything else needs a one-line rationale in the commit message.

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

## Branch Strategy

- **Planning base branch**: feat/slice-3-followup
- **Merge target branch**: feat/slice-3-followup
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not create branches or worktrees yourself.

## Progress & Status

Progress and status live in the status event log. The orchestrator records them.

```bash
spec-kitty agent action implement WP02 --agent claude --mission slice-3-followup-01MAANAM
```
