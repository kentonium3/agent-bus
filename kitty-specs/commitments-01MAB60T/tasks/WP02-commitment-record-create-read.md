---
work_package_id: WP02
title: Commitment record, create and read (IC-02)
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-012
- NFR-001
- NFR-003
- NFR-004
- NFR-006
planning_base_branch: feat/commitments
merge_target_branch: feat/commitments
branch_strategy: Planning artifacts for this mission were generated on feat/commitments. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/commitments unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-commitments-01MAB60T
base_commit: b8fd0721979b020603f725493bf31fabe486638e
created_at: '2026-12-21T05:51:20.947165+00:00'
subtasks:
- T008
- T009
- T010
- T011
- T012
- T013
- T014
- T015
phase: Phase 2 - Commitment record
agent: claude
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/commitments.go
create_intent:
- internal/manager/commitments.go
- internal/membership/owner.go
- docs/design/slice-1-contracts/schemas/store/manager-commitments.schema.json
- docs/design/slice-1-contracts/schemas/store/manager-operator_steps.schema.json
- docs/design/slice-1-contracts/schemas/store/manager-lead_absence.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.create.request.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.create.response.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.read.request.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.read.response.schema.json
- docs/design/slice-1-contracts/vectors/commitments.json
execution_mode: code_change
model: ''
owned_files:
- internal/manager/commitments.go
- internal/manager/api.go
- internal/membership/owner.go
- internal/status/controller.go
- internal/status/types_test.go
- internal/api/routes_test.go
- internal/api/logops_test.go
- internal/contracttest/validate/validate_test.go
- internal/contracttest/gates/frozen_fields_test.go
- docs/design/slice-1-contracts/schemas/store/manager-commitments.schema.json
- docs/design/slice-1-contracts/schemas/store/manager-operator_steps.schema.json
- docs/design/slice-1-contracts/schemas/store/manager-lead_absence.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.create.request.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.create.response.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.read.request.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.read.response.schema.json
- docs/design/slice-1-contracts/vectors/commitments.json
- docs/design/slice-5-contracts/surfaces.md
- docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/local/log-line.schema.json
- docs/design/slice-5-contracts/vectors/status.json
- docs/design/slice-5-contracts/vectors/compact.json
- docs/design/slice-5-contracts/vectors/logs.json
- docs/design/slice-5-contracts/vectors/migrate-report.json
- docs/design/slice-5-contracts/vectors/retention.json
- docs/design/slice-5-contracts/vectors/snapshot.json
role: implementer
---
# Work Package Prompt: WP02 – Commitment record, create and read (IC-02)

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

Store commitments in manager and expose two ops: `commitment.create` (the current lead, the operator, or a member for its own seat or own limit-1 role) and `commitment.read` (any acknowledged member; the operator with `project`). Register all three new manager families now, with their final shapes, so later WPs only write them.

Done when:

- the `commitment-create` vector passes against the built binary, including every must-cover security case assigned to it (plan, Test budget: cross-project `not_found`, stale-acknowledgement replay, self-ownership only, no bearer material);
- controller status lists the three new families, and the slice-5 status vectors and schemas carry the rows (freeze deltas on D95);
- the route table is 56 (`internal/api/routes_test.go:15`, 54 → 56);
- every existing suite stays green; a store written by `main` reopens (the three families are `Additive: true`; NFR-006).

Requirement refs: FR-002 (create, with replay), FR-012 (read), NFR-001, NFR-003 (scoped authority, no secret exposure), NFR-004, NFR-006.

## Context

- Research **F-01** (families and keys), **F-02** (`cm-`/`os-` ids), **F-03** (record and owner identity), **F-04** (authority table, order of checks, replay), **F-05** (ops are manager's), post-plan **fold 3** (operator actor in record metadata). Data model: `manager/commitments`, `manager/operator_steps`, `manager/lead_absence`, `commitment_view`. Surfaces: the `commitment.create` and `commitment.read` rows.
- Code map (confirm line numbers):
  - `internal/manager/api.go:79` — `Ops()` returns nil today; `Deps` has `Publisher` and `Leads`;
  - `internal/manager/alerts.go:27-29` — the only manager family today (`manager/alerts`); copy its registration style; `internal/storage/api.go:24` — `Family.Additive`; `internal/messaging/api.go:84-88` — the `messaging/capacity` additive precedent;
  - `internal/messaging/capacity.go:41` (replay hook re-checking standing), `:69-77` (minting `cp-` from `contract.NewID`'s random part) — copy both patterns for `cm-` and `os-`; do **not** touch `internal/contract` (exact budget, shared `validPrefix`);
  - `internal/messaging/messages.go:162-164` — `writePolicy` (`HeaderRequired, KeyFromHeader, RenewOnSuccess`) and `readPolicy`;
  - `internal/api/op/op.go:107` — grants are checked for sessions by the framework; these ops take no grant;
  - `internal/membership/lead.go:23-29` (`leadEligible`: state idle or working and lease deadline after `at`) and `:57` (`CurrentLead`), `internal/membership/seats.go:54-61` (`seatConfiguration.Project`), `:90` (`bound_session`), `:94-111` (private seat reads), `internal/roster/api.go:30-33` (`EffectiveStanding`, already exported by membership);
  - `internal/messaging/gate.go:10-22` — the `requireStanding` pattern;
  - `internal/api/pipeline.go:311` and `internal/storage/records.go:132` — the operator `last_change.actor` stamp that fold 3 overrides;
  - `internal/status/controller.go:36-60` — the family → read-op table (`familyReads`);
  - `internal/api/wire.go:103-107` — the roster is built before the manager today.

## Subtasks & Detailed Guidance

### Subtask T008 – Contracts first: store, HTTP and common schemas; slice-5 rows

**Steps.**
1. `common.schema.json` `$defs` (in place): `commitment_id` (`^cm-[0-9a-z]{26}$`) and `commitment_view` (every record member of the data model plus `owner_session`: session id or null). Define `owner` as `oneOf` `{role: slug}` | `{seat: slug}`; `ladder` and `end` exactly as the data model tables.
2. Store schemas (new, copy `store/manager-alerts.schema.json`'s envelope): `manager-commitments`, `manager-operator_steps` (`os-` id, `cause` enum `commitment_unresponsive|lead_absent`, `subject` (`cm-` id or slug), `episode ≥ 1`, `created_at`, `lead_message` message id or null) and `manager-lead_absence` (`project`, `episode ≥ 1`, `since`, `outcome` null|`raised`|`ended`, `step` `os-` id or null). All three shapes are final now; WP05 and WP06 only write them.
3. HTTP schemas for `commitment.create` and `commitment.read` (request and response), following `capacity.request`/`capacity.read`: create request `{schema_version, owner_role | owner_seat (exactly one, oneOf), statement (1–2000), tracks? (0–32 unique, 1–200 each), project? (slug)}`; read request query `{commitment?, project?}`; `ok` data `{commitment}` / `{commitments: [commitment_view]}`. List exactly the refusals in the surfaces table and nothing else; every listed code needs an owning step in `commitment-create` (validator check 7; shared codes excepted per `coverage.go` ~70–73).
4. Slice-1 `surfaces.md`: Transport rows `| commitment.create | POST /v1/commitment/create | session or operator | yes | 201 |` and `| commitment.read | GET /v1/commitment/read | session or operator |  | 200 |`, plus a short section describing both ops (authority, refusal pointers, no bearer material). `internal/contracttest/validate/validate_test.go:443,493`: transport rows 40 → 42; add both to the want map (`:430`).
5. Slice-5 in place (freeze deltas on D95): the `families` table gains `manager/commitments` (read `commitment.read`), `manager/operator_steps` and `manager/lead_absence` (read `controller.status`); the `read` enum gains `commitment.read`; the `last_change.name` enum (both `controller.status.response` schemas) and the log-line `operation` enum (`log-line.schema.json`) gain `commitment.create` and `commitment.read`. Update `docs/design/slice-5-contracts/surfaces.md` where it lists families.
6. The six slice-5 vectors that list families (`status`, `compact`, `logs`, `migrate-report`, `retention`, `snapshot`; grep for `messaging/capacity`) gain the three rows in family order, with count pointers shifted. `TestFrozenFields` (`internal/contracttest/gates/frozen_fields_test.go`) compares them with frozen baselines: add a delta function next to `applyFrozenCapacityChange` (~`:755`) that inserts exactly these three rows and shifts the count pointers, commented `// D95 (2026-12-21, commitments WP02)`. Do not touch the baselines.
7. D95: append the new schema files and the clause "2026-12-21, commitments WP02: commitment.create/read, three additive manager families, slice-5 family rows". Regenerate pins. The wake definition pin moves +2 (`commitment_id`, `commitment_view`) — sanctioned edit, below.

### Subtask T009 – The record and the three families

**Steps.**
1. New `internal/manager/commitments.go`: the record struct (`id, project, owner{role|seat}, statement, tracks, created_by, state, pause, last_progress_at, ladder{stage, episode, clock_start, due_at, entered_at, owner_prompt, owner_unreachable, lead_alert{rule,message}, step}, end{by, at, evidence_ref|reason}`), JSON names exactly as the data model. The operator-step and lead-absence record structs live here too (or in their WP's file later; the **shapes** must be registered now).
2. Register `manager/commitments` (key `[project, id]`), `manager/operator_steps` (key `[project, id]`) and `manager/lead_absence` (key `[project]`), all `Additive: true`, in `managerFamilies()`. The runtime shapes enforce the data-model invariants a shape can express (enums, bounds, `cm-`/`os-` patterns, exactly one owner member).
3. Id minting: `"cm-" + contract.NewID(<letter>)[2:]` and `"os-" + …`, as `capacity.go:69-77` does.
4. A commitment of another project is simply absent under `Get(caller.Project, id)` → `not_found` (F-01). Operator ops that name only an id scan the family (rare).

### Subtask T010 – `OwnerSession` in membership; manager deps

**Steps.**
1. New `internal/membership/owner.go`: `OwnerSession(tx *storage.Tx, project, role, seat string, at time.Time) (session string, live, known bool, err error)` (F-03):
   - role: the project session with that role whose state is idle or working and whose lease deadline is after `at` (the `leadEligible` test, `lead.go:23-29`); `known` true when the role exists in the project's policy;
   - seat: the seat's `bound_session` when that session is live with an unexpired lease; `known` false for an unknown seat or a seat configured for another project (same answer for both, so no other project's seat names leak).
2. `internal/manager/api.go` `Deps` gains a narrow membership interface (`CurrentLead`, `EffectiveStanding`, `OwnerSession`, and the caller's project/role/seat if the op context does not already carry them) and a policy-role read for the limit-1 check (`core.RoleEntry.Limit`, `internal/core/types.go:69-76`; reuse the governance `Role(tx, project, role)` read messaging already calls). Keep interfaces narrow; no test doubles beyond what compiles.
3. `internal/api/wire.go`: construct the manager **before** the roster (F-16; its deps already exist there) and pass the new deps. `memberService.SetLeadHook(managerService)` and the sweeper wiring stay as they are.

### Subtask T011 – `commitment.create`

**Steps.**
1. Op fields: `POST`, bearers session **or** operator, owner `manager`, `writePolicy`, no grant, `OK: 201`, request `Shape`, `Handle`, `Replay`.
2. One function `authorizeCreate(c, req)` called by **both** `Handle` and `Replay` (plan IC-02 risk). Order (F-04): membership of the project (`not_member`), standing (`acknowledgement_required`), authority, then request validity:
   - lead: `CurrentLead(tx, session, project, at)` → may create for any owner;
   - member: allowed only when `owner_seat` equals the caller's seat, or `owner_role` equals the caller's role; otherwise `forbidden` with `capability: "lead"` (it is not told whether that seat exists);
   - operator: must name `project` (`request_invalid` `/project` `missing`); unknown project → `not_found`; a session naming `project` → `request_invalid` `/project` `not_allowed`.
3. Owner validity: `owner_role` whose policy entry has `limit` ≠ 1 → `request_invalid` `/owner_role` `role_not_unique`; unknown role → `/owner_role` `unknown`; unknown or foreign seat → `/owner_seat` `unknown`; both or neither owner → `request_invalid`.
4. Write: `state: active`, `ladder.stage: none`, `episode: 0`, `clock_start = at`, `created_by` = session id or `"operator"`.
5. **Fold 3:** for an operator bearer, run the write under a change whose actor is `"operator"` and restore the previous change afterward (`c.Tx.Change(...)`), so `last_change.actor` never carries the credential id. Write this as one small helper reused by WP03's operator ops.
6. The lead-absence open on create (F-13) is **WP06's**; leave no stub.

### Subtask T012 – `commitment.read`

**Steps.** `GET`, `readPolicy`, session or operator. Session: membership + standing, then all of the caller project's commitments ordered by `created_at` then id, or the one named (`not_found` if not in the project). Operator: `project` required. Each view adds `owner_session` from `OwnerSession(..., at)` (null when not live). Reads write nothing.

### Subtask T013 – Status, routes, log enums

**Steps.**
1. `internal/status/controller.go:36-60`: `manager/commitments` → `commitment.read`; the other two → `controller.status` (like `manager/alerts`). Update `internal/status/types_test.go` (the family list ~`:132` and read mapping ~`:146`).
2. `internal/api/routes_test.go`: 54 → 56 and the two rows.
3. If `TestRoutedOperationLogSchema` (`internal/api/logops_test.go`) flags a new change-name site (for example the fold-3 helper), add an exemption entry tied to that site and count, following `:195-204`.

### Subtask T014 – Owning vector `commitment-create`

Create `docs/design/slice-1-contracts/vectors/commitments.json` (structure of `vectors/capacity.json`; `setup: "team"`) with one vector **`commitment-create`**, steps naming their risk:
1. The lead creates `{owner_seat: <worker seat>, statement, tracks: ["ref-a"]}` → 201, `cm-` id, `created_by` the lead's session.
2. The operator creates with `project` → `created_by: "operator"`; a `store_record_members` step shows `created_by` and `last_change.actor` are `"operator"`, never a `c-` id (must-cover 5).
3. A worker creates for its own seat → ok; for another seat → `forbidden` (must-cover 4); for its own role `worker` (limit > 1) → `request_invalid` `/owner_role` `role_not_unique`.
4. Unknown seat → `/owner_seat` `unknown`; a session naming `project` → `/project` `not_allowed`; both owners → `request_invalid`.
5. Replay with the same key returns the original id and no second record; same key, different body → `retry_key_reused`.
6. A member whose acknowledgement went stale replays its create → `acknowledgement_required` (must-cover 3; copy the stale-acknowledgement setup from `capacity-proposal` step g).
7. `commitment.read` lists both and shows one by id, with `owner_session` equal to the worker's live session.
8. A session of another project reads the id → `not_found` (must-cover 1).
Index the file in `contract-tests.md`; add the ID to `frozen-vector-ids.txt`.

### Subtask T015 – Size gate and validation

Measure and raise caps by measured deltas in the growing commit (estimates: manager +200–240 against 2 headroom, membership +18–25 against 16, status +3, api +6–10). Run the full validation list including the all-ci vector gate for all three contract directories (new families, changed slice-5 vectors).

## Sanctioned shared edits

Out of map, record each in the commit message:
- `common.schema.json`, slice-1 `surfaces.md`, `freeze.md` (D95 clause), `contract-tests.md`, `freeze-rows.txt` (regenerated), `frozen-vector-ids.txt` — owned by WP01; reason: this WP's new definitions, transport rows, freeze clause and vector ID.
- `internal/api/wire.go` (WP01) — manager constructed before roster, new manager deps.
- `internal/wake/tools_test.go` (WP01) — the common-definition pin +2. Bundles change only if a tool reaches a changed definition (none expected).
- `internal/buildgate/gates_test.go` (WP01) — caps you grew.

## Test Strategy

Owning vector `commitment-create`. Go test edits are pins and table rows only (status family list, routes, transport rows, frozen-fields delta, log exemption if flagged).

## Risks & Mitigations

- **Authority drift between handler and replay**: one `authorizeCreate`; step 6.
- **Credential id in metadata**: fold-3 helper; step 2.
- **Cross-project leak**: `[project, id]` key; step 8.
- **Older binary silently ignores the new families** (fold 6): reopen under an older binary is not a compatibility claim; snapshot restore is the rollback. No machinery.

## Review Guidance

- The three families are additive and their shapes match the data model exactly (later WPs must not need a shape change).
- Order of checks matches F-04; replay re-runs it.
- No grant added; no CLI rows here (WP03 owns all `cli.commitment.*`).
- Slice-5 changes are limited to the three family rows and the enum values, with a frozen-fields delta function, not edited baselines.

## Rules that apply to every work package in this mission

- **Read first:** `kitty-specs/commitments-01MAB60T/spec.md`, `plan.md` (Implementation Concern Map, Test budget, WP guidance, Post-plan review), `research.md` (the **"Post-plan review folds" section at the end overrides** any earlier decision it contradicts), `data-model.md` and `contracts/surfaces.md`. Kent's 2026-12-20 rulings on agent-bus#114 stand over the background research (C-001). If code and a contract disagree, stop and report; do not silently pick one.
- **Language:** Go (`go.mod`: Go 1.27.4). Standard library only. No dependency is added, upgraded or removed.
- **One lane, one chain.** WP01→WP02→WP03→WP04→WP05→WP06→WP07 run in order in a single lane; each builds on the previous one's merged code. Every WP touches the shared contract files, so none can run in parallel.
- **No live host changes.** Never touch a live bus root, port, unit or session. Open no credential, token or account file. Never print the process environment. Tests use temporary directories and the contract fixture only.
- **Git hygiene:** commit with plain `git` in your lane worktree only. No `git stash`, `rebase`, `--force` or `push`. Stage files by name (`git add <path>`), never `git add -A`. **Run no Spec Kitty command**; the orchestrator runs every spec-kitty and git-lifecycle command (move-task, mark-status, review, consolidate).
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets and authority (NFR-003):** nothing you add may put a bearer, credential or credential id into a record, result, projection, alert or log. Operator actions record the literal `"operator"` in `created_by`, `end.by`, `pause.source` and in the record's `last_change.actor` (post-plan fold 3). Every session op checks project membership, standing (`acknowledgement_required`) and authority, in that order, and every keyed op's `Replay` hook re-runs the same checks before returning the saved result (research F-04).
- **Never act on work (C-002), opaque refs (C-003), inside the Go system (C-004):** the ladder records and alerts only; tracked refs, evidence refs and reasons are compared for equality only and never parsed; no host-side helper, script or timer, and nothing from the Python watchdog or `promises.json`.
- **Contract discipline (P2, NFR-001) — contracts first:**
  - For each new or changed surface, write its schema, its refusal codes and its **owning black-box vector before the implementation**, and land them in the same commit series as the code. Validator check 7 (`internal/contracttest/validate/coverage.go`) needs an owning vector for every operation/result pair a response schema lists.
  - The freeze row for this mission is **D95** in `docs/design/slice-1-contracts/freeze.md` (D94 is the last existing row, `freeze.md:341`). WP01 creates it. Every later WP appends its schema files and a dated clause to D95 ("2026-12-21, commitments WPnn: …"), then regenerates the pins with `go test ./internal/contracttest/gates -run '^TestFreezeRows' -update-freeze-rows`.
  - `internal/contracttest/gates/testdata/frozen-vector-ids.txt` is edited **by hand**: add each new vector ID (there is no update flag; `frozen_ids_test.go` fails until they are listed). Index each new vectors file in `docs/design/slice-1-contracts/contract-tests.md` like the existing ones.
  - Edit JSON in place: no reserialization churn; unchanged lines stay byte-identical. Use only catalogued result codes (`catalogue.json`); this mission adds none.
  - Before relying on a new vectors file, check the harness loads and runs it: `go build -tags contractclock -o "$W/agent-bus-cc" ./cmd/agent-bus` then `go run ./cmd/contract-test run --logical-time --cli "$W/agent-bus-cc" --only <id> docs/design/slice-1-contracts`. If it does not load, stop and report.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds per-component ceilings of non-test `.go` lines. If your change takes a component past its cap, raise that one cap **by exactly the measured delta**, with a one-line reason comment naming this WP (follow the existing `// WP06: measured +53 for …` style), **in the same commit** as the growth. The `contract` budget (`internal/contract`, `internal/core` and the embedded contracts package) is **exact**: set it to the measured value whenever you touch `internal/core`. Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`. Survey values (research F-18): contract 1370 exact, storage 3409/3409, governance 1380/1396, membership 5330/5346, messaging 3568/3568, roster 347/357, manager 601/603, status 1734/1734, api 2137/2137, cli 8015/8015, wake 2404/2404.
- **Lean posture (NFR-004):** one owning check per behaviour, at one layer. The owning checks are black-box vectors; Go tests only where no vector reaches (plan, Test budget). The mission adds exactly one new top-level Go `Test` function (`TestOperatorChannelStep`, WP05); otherwise extend existing tables. Every test or vector step names the risk it guards. A rare internal fault gets a clear catalogue refusal or one known-limitation line in `README.md`, unless it threatens data or security (C-006). No speculative machinery: no MCP tools for commitment ops, no notification channel, no pruning, no paging, no `manager/episodes` family (plan, "Not in this mission").
- **Integration check:** every new function, interface and seam must be called from a live entry point: an op returned by `Ops()`, the sweeper's rule sources, a hook or setter wired in `internal/api/wire.go`, or a CLI row. Name the entry point for each new seam in your commit message. Code reachable only from tests is a review rejection.
- **Validation before handing in:**
  - `gofmt -l .` is empty;
  - `go build ./... && go vet ./... && go test ./...` (run the suite as `go test -count=1 ./...`; socket tests run in this environment);
  - `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...`;
  - `go test -count=1 -tags contractclock ./...` for packages with clock-tagged tests you touched;
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (and `docs/design/slice-4a-contracts`, `docs/design/slice-5-contracts` when you touched them);
  - **whenever a store shape, a frozen shape or a vector changes**, the all-ci vector gate, which mirrors CI (`.github/workflows/ci.yml:117-144`, `:308`, `:521`). `vectorgate` takes exactly one contracts directory (`internal/buildgate/vectorgate/main.go:62`), so run it once per directory:

    ```bash
    W=$(mktemp -d)
    go build -tags contractclock -o "$W/agent-bus-cc" ./cmd/agent-bus
    mkdir "$W/format2-src"
    git archive 7e40c52ca0e811e298ecc13864478b6ed42851e0 | tar -x -C "$W/format2-src"   # FORMAT2_PIN in ci.yml
    (cd "$W/format2-src" && go build -o "$W/agent-bus-format2" ./cmd/agent-bus)
    for dir in docs/design/slice-1-contracts docs/design/slice-4a-contracts docs/design/slice-5-contracts; do
      go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus-cc" \
        --secondary-bin "$W/agent-bus-format2" --select all-ci --require-zero-gaps "$dir" || break
    done
    ```

    Every run must report `product failures (0)` and `harness gaps (0)`. Remove `$W` afterwards.
- **Out-of-map edits:** stay inside `owned_files` plus the "Sanctioned shared edits" listed in this prompt. Anything else needs a one-line rationale in the commit message.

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

- **Planning base branch**: feat/commitments
- **Merge target branch**: feat/commitments
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.

## Progress & Status

Progress and status live in the status event log (`status.events.jsonl`), never in this file. The orchestrator records them.

Implementation command (the orchestrator runs it):

```bash
spec-kitty agent action implement WP02 --agent claude --mission commitments-01MAB60T
```

## Analysis folds I1 and C1 (tasks.md, 2026-12-21)

Apply the orchestrator's ruling in tasks.md *Analysis folds*; it overrides any earlier line of this prompt that conflicts with it.
