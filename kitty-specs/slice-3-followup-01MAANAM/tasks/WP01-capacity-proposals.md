---
work_package_id: WP01
title: 'Capacity proposals: capacity.request and capacity.read (IC-01)'
dependencies: []
requirement_refs:
- FR-002
- FR-003
- NFR-002
- NFR-003
planning_base_branch: feat/slice-3-followup
merge_target_branch: feat/slice-3-followup
branch_strategy: Planning artifacts for this mission were generated on feat/slice-3-followup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-followup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-3-followup-01MAANAM
base_commit: 5364a32133156030564fe98bf2a2e0089ff284b9
created_at: '2026-12-20T21:37:39.438768+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
phase: Phase 1 - Capacity
history:
- at: '2026-12-20T22:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/capacity.go
create_intent:
- internal/messaging/capacity.go
- docs/design/slice-1-contracts/vectors/capacity.json
- docs/design/slice-1-contracts/schemas/http/capacity.request.request.schema.json
- docs/design/slice-1-contracts/schemas/http/capacity.request.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/capacity.request.response.schema.json
- docs/design/slice-1-contracts/schemas/http/capacity.read.request.schema.json
- docs/design/slice-1-contracts/schemas/http/capacity.read.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/capacity.read.response.schema.json
execution_mode: code_change
model: ''
owned_files:
- internal/messaging/capacity.go
- internal/messaging/api.go
- internal/governance/policies.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/shapes.go
- internal/cli/help.go
- internal/api/routes_test.go
- internal/contracttest/validate/validate_test.go
- internal/wake/tools_test.go
- docs/design/slice-1-contracts/schemas/http/capacity.*
- docs/design/slice-1-contracts/schemas/cli/capacity.*
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/vectors/capacity.json
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/contract-tests.md
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/buildgate/gates_test.go
- README.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 – Capacity proposals (IC-01)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log (`spec-kitty agent tasks status`). Address every item.]*

---

## Objectives & Success Criteria

Add two messaging operations on the already-registered `messaging/capacity` store family:

- `capacity.request`: a project member records a non-binding proposal `{role, proposed_capacity, reason}`; a new proposal by the same proposer for the same role replaces the old one.
- `capacity.read`: any acknowledged member reads its project's proposals plus `effective: [{role, capacity}]` from the current policy.

Done when the `capacity-proposal` (HTTP) and `capacity-proposal-cli` vectors pass against the built binary, `contract-test validate` is green, and roster eligibility is provably unchanged by a proposal.

**Never** write governance, policy or roster state (C-002).

## Context

- Research F-01 (ID and key), F-02 (authority), F-03 (effective capacity), and post-plan folds PP-2 (standing on replay), PP-3 (standing on read), PP-5 (wake definition pin 68→69).
- Slice 3's draft text for these ops is in `docs/design/slice-1-contracts/surfaces.md` around lines 1461–1474, marked "descoped … not implemented". Replace that marking with the real rows.
- The store shape already exists: `internal/messaging/api.go` `Families()` appends `messaging/capacity` (`Additive: true`) with `RecordShape(PatternedString("^cp-[0-9a-z]{26}$"), …)` requiring `project`, `role`, `proposer`, `proposed_capacity` (0–64), `reason` (1–2000), `at`. Store schema: `docs/design/slice-1-contracts/schemas/store/messaging-capacity.schema.json` (already frozen in D89). Do not change the store shape.

## Subtasks & Detailed Guidance

### Subtask T001 – Governance: a project's role entries

**Purpose.** `capacity.read` needs every role of the caller's project with its capacity; no public function returns that today (`Roles(tx)` spans all projects and omits capacity).

**Steps.**
1. In `internal/governance/policies.go`, add a read method returning the current policy's `[]core.RoleEntry` for one project (for example `ProjectRoles(tx, project) ([]core.RoleEntry, bool, error)`), reusing the private `currentPolicy` lookup. Return an empty list, not an error, when the project has no policy.
2. In `internal/messaging/api.go`, extend the messaging `Policy` interface (currently `Role` and `Expiry`) with this method. Check every implementation and test double of that interface compiles (grep for the interface's methods in `_test.go` files).

### Subtask T002 – The ops in `internal/messaging/capacity.go`

**Steps.**
1. Create `internal/messaging/capacity.go` with `capacityOps()` returning two `op.Operation` entries, and add it to `Ops()` in `api.go` (`slices.Concat(...)`). Copy the field conventions of `work.defer` and `work.read` in `internal/messaging/work.go`:
   - `capacity.request`: `Method: "POST"`, `Bearers: op.Session`, `Owner: "messaging"`, `Policy: writePolicy`, `Grant: "send"`, `OK: 200`, a request `Shape`, `Handle`, and a `Replay` hook.
   - `capacity.read`: `Method: "GET"`, `Policy: readPolicy`, no `Grant`, `OK: 200`, a request shape with only `schema_version`.
2. **Authority.** Both handlers call `s.caller(c)` and `s.requireStanding(c)` (PP-3: read too). The `Replay` hook for `capacity.request` calls `requireStanding` before returning the stored result, as `replayDefer` does in `internal/messaging/defer.go` (PP-2). Scope is always `caller.Project`; there is no project parameter.
3. **Request.** Validate `role` with the existing `Policy.Role(tx, project, role)`; an unknown role refuses `request_invalid` with pointer `/role` (follow how other handlers build a pointer refusal). Bounds 0–64 and reason length come from the request shape.
4. **Record.** Key `[]any{project, role, proposer}`; `PutRecord("capacity", key, rec)`. ID: `"cp-" + contract.NewID('m')[2:]` (F-01; `contract.NewID` returns `m-` + 26 chars, so the slice keeps the 26-char random part). Do not change `internal/contract` (exact size budget). Stamp the change as the other handlers do: `c.Tx.Change(storage.Change{By: "command", Name: "capacity.request", Actor: &id})`.
5. **Read.** Scan `capacity` with prefix `[]any{project}`; return `{proposals: [...], effective: [{role, capacity}]}` with proposals ordered by role then `at`, and effective from T001 in policy order. A proposal for a role no longer in the policy still appears; it simply has no effective entry.
6. Results carry `Scope: &contract.Scope{Project, Session}` like `readWork`.

### Subtask T003 – Schemas

**Steps.**
1. `common.schema.json` `$defs`: add `capacity_proposal` `{id ^cp-[0-9a-z]{26}$, role (slug), proposer (session_id), proposed_capacity (integer 0–64), reason (1–2000), at (time)}`, all required, `additionalProperties: false`. Edit in place.
2. HTTP request schemas: `capacity.request` `{schema_version, role (slug), proposed_capacity, reason}`; `capacity.read` `{schema_version}`. Copy the `$id`/`$schema` pattern of `work.defer.request.schema.json`.
3. HTTP and CLI response schemas: `ok` data `{proposal}` / `{proposals, effective: [{role, capacity}]}`; list exactly the refusal codes the handler can return (expected: request: `request_invalid`, `forbidden`, `not_member`, `acknowledgement_required`, `retry_key_reused`, `busy`; read: `forbidden`, `not_member`, `acknowledgement_required`, `busy`). Check which of these the pipeline actually returns for a session op by comparing with `work.defer.response.schema.json`; list what is true, and every listed code needs an owning vector (validator check 7, shared codes excepted per `coverage.go` lines ~70–73).
4. `internal/wake/tools_test.go`: `TestToolSchemaDefinitionsMatchContracts` pins the common-definition count at 68; change to the measured count (69) (PP-5). No tool refers to the new definition and no tool is added for capacity (R-08).
5. Append every new schema file to freeze row D89 with a dated note, and regenerate `freeze-rows.txt`.

### Subtask T004 – CLI

**Steps.**
1. `internal/cli/commands.go`: `define("capacity.request", post, sessionBearer, 200, true, "conversation:C role:R proposed-capacity:N reason:T", "")` and `define("capacity.read", get, sessionBearer, 200, false, "conversation:C", "")`. Check the grammar letters in `internal/cli/grammar.go` (integer kinds are `N`, `S`, `SEQ`; pick the text letter other rows use for free text, e.g. `reason:R` on `work.cancel`) and the option→member mapping (`proposed-capacity` → `proposed_capacity` automatically).
2. Add both ops to `internal/cli/shapes.go` `loadResultShapes`, one option-list row each in `internal/cli/commands_test.go`, and help text in `internal/cli/help.go` that says the proposal is advisory and changes nothing until the policy is changed.

### Subtask T005 – Route and transport counts

**Steps.**
1. `internal/api/routes_test.go`: the route table count goes 51→53; add the two routes (`/v1/capacity/request`, `/v1/capacity/read`) to its list.
2. `docs/design/slice-1-contracts/surfaces.md`: add the two Transport table rows (format `| op | METHOD /v1/… | session (grant …) | yes/no | 200 |`) and the CLI table rows; replace the "descoped … not implemented" marking with the real description.
3. `internal/contracttest/validate/validate_test.go`: the transport-row count goes 38→40 and the want map gains both ops.

### Subtask T006 – Owning vectors

**Steps.** Create `docs/design/slice-1-contracts/vectors/capacity.json` (structure like `vectors/work-defer.json`: `{schema_version, suite, title, surface: "http", setup: "team", vectors: [...]}`) with:
- **`capacity-proposal`** (HTTP), steps naming the risk each guards:
  - (a) the worker proposes for `worker`; `capacity read` (as the lead) lists it with effective capacity unchanged;
  - (b) `project roster` eligibility (capacity available) is unchanged after the proposal;
  - (c) a second proposal by the same worker for the same role replaces the first (one entry, new ID);
  - (d) an unknown role → `request_invalid` `/role`; a capacity of 65 → `request_invalid`;
  - (e) a session outside the project cannot propose or read (whatever the pipeline returns: `forbidden` or `not_member`);
  - (f) replay with the same key returns the same proposal ID and no second record;
  - (g) a session whose acknowledgement is stale: replay and read are refused `acknowledgement_required` (copy the stale-acknowledgement setup used by an existing vector; grep vectors for `acknowledgement_required`);
  - (h) `busy` if listed, following how other vectors provoke it, or drop `busy` from the schema if the pipeline cannot return it for these ops.
- **`capacity-proposal-cli`**: the CLI form of propose and read with `--json`, exit 0.
Index the file in `contract-tests.md` and add both IDs to `frozen-vector-ids.txt`.

## Test Strategy

Owning vectors `capacity-proposal` and `capacity-proposal-cli`. No new Go test function; the only Go test edits are count pins and table rows.

## Risks & Mitigations

- **A proposal accidentally changes capacity**: step (b) asserts roster eligibility is unchanged; the handler only writes the `capacity` family.
- **Cross-project leak**: no project parameter exists; step (e).
- **Stale standing replays**: PP-2 replay hook; step (g).

## Review Guidance

- Advisory only; no governance or roster writes.
- One proposal per (project, role, proposer).
- Standing checked on request, replay and read.
- Every listed response code has an owning vector.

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
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.

## Progress & Status

Progress and status live in the status event log (`status.events.jsonl`), never in this file. The orchestrator records them.

Implementation command (the orchestrator runs it):

```bash
spec-kitty agent action implement WP01 --agent claude --mission slice-3-followup-01MAANAM
```
