---
work_package_id: WP03
title: Keep, withdraw, pause/resume, the away seam and the CLI (IC-03)
dependencies:
- WP02
requirement_refs:
- FR-004
- FR-008
- FR-009
- FR-015
- NFR-001
- NFR-003
- NFR-004
planning_base_branch: feat/commitments
merge_target_branch: feat/commitments
branch_strategy: Planning artifacts for this mission were generated on feat/commitments. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/commitments unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-commitments-01MAB60T
base_commit: 7672aca73f5b16f55b46d4e61a6f19d8b7cec9b8
created_at: '2026-12-21T07:43:47.187929+00:00'
subtasks:
- T016
- T017
- T018
- T019
- T020
- T021
- T022
phase: Phase 3 - Lifecycle and CLI
agent: claude
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/lifecycle.go
create_intent:
- internal/manager/lifecycle.go
- docs/design/slice-1-contracts/schemas/http/commitment.keep.request.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.keep.response.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.withdraw.request.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.withdraw.response.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.pause.request.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.pause.response.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.resume.request.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.resume.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/commitment.create.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/commitment.read.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/commitment.keep.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/commitment.withdraw.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/commitment.pause.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/commitment.resume.response.schema.json
- docs/design/slice-1-contracts/vectors/commitment-end.json
execution_mode: code_change
model: ''
owned_files:
- internal/manager/lifecycle.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/help.go
- internal/cli/shapes.go
- internal/cli/grammar.go
- docs/design/slice-1-contracts/schemas/http/commitment.keep.request.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.keep.response.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.withdraw.request.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.withdraw.response.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.pause.request.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.pause.response.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.resume.request.schema.json
- docs/design/slice-1-contracts/schemas/http/commitment.resume.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/commitment.create.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/commitment.read.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/commitment.keep.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/commitment.withdraw.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/commitment.pause.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/commitment.resume.response.schema.json
- docs/design/slice-1-contracts/vectors/commitment-end.json
- docs/design/slice-1-contracts/vectors/cli.json
role: implementer
---
# Work Package Prompt: WP03 – Keep, withdraw, pause/resume, the away seam and the CLI (IC-03)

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

End commitments and hold their clock, and give every commitment op a CLI row:

- `commitment.keep` by the owner, with a required `evidence_ref` (FR-009, Kent Q4);
- `commitment.withdraw` by the current lead or the operator, with a reason (FR-009);
- `commitment.pause` / `commitment.resume`, operator only, through the one away seam `SetAway` (FR-008 record part, FR-015);
- CLI rows for all six ops, and the `--relates-to` prefix rule (`cm-` → `relates_to.commitment`, anything else → `relates_to.request`) that WP04's send path needs (FR-004 CLI part).

Done when the `commitment-end` and `commitment-cli` vectors pass, the route table is 60, the existing `msg-work-related` vector stays green (the prefix rule must keep `m-` ids mapping to `request`), and every existing suite is green.

Requirement refs: FR-004, FR-008, FR-009, FR-015, NFR-001, NFR-003, NFR-004.

## Context

- Research **F-04** (authority: keep by the owner; withdraw by the lead or operator; pause/resume operator only), **F-06** (the away seam: `SetAway`, `pause {source, reason, since}`, `source` ∈ {`operator`}), **F-08** (the CLI `--relates-to` prefix rule), post-plan **fold 3** (operator actor). Data model: transitions diagram, "Pause", "Resume", "Keep and withdraw are allowed from any stage, paused or not". Surfaces: the four op rows and the "CLI rows" table.
- Code map (confirm line numbers):
  - `internal/cli/commands.go:65-75` (keyed/common options), `:68` (path built from the op name), `:110-111` (`relates-to` → `relates_to.request`), the `define(...)` rows (`:179`, `:228` for `message.send`);
  - `internal/cli/grammar.go:247-248` — the only nesting rule (`relates_to.` prefix);
  - `internal/cli/commands_test.go:76-77` — one option-list row per op (capacity precedent);
  - `internal/cli/shapes.go` `loadResultShapes`; `internal/cli/help.go` (one sentence per command);
  - WP02's `authorizeCreate` and the fold-3 operator-change helper in `internal/manager/commitments.go`.
- The clock-holding *behaviour* (no stage while paused, abandoned past the away limit, resume restarts the clock) is owned by `commitment-pause` in WP05. This WP owns the record transitions and the refusals only.

## Subtasks & Detailed Guidance

### Subtask T016 – Contracts first: HTTP and CLI schemas, rows, counts

**Steps.**
1. HTTP request/response schemas for keep, withdraw, pause and resume (copy WP02's create/read files): keep `{schema_version, commitment, evidence_ref (1–200, required)}`; withdraw `{schema_version, commitment, reason (1–2000)}` — no `project`: operator withdraw, pause and resume locate the commitment by its globally unique `cm-` id (surfaces.md *Operator addressing*, ruling 2026-12-21); pause `{schema_version, commitment, reason}`; resume `{schema_version, commitment}`. `ok` data `{commitment: commitment_view}`; pause/resume also list `unchanged`. List exactly the surfaces' refusals.
2. CLI response schemas `schemas/cli/commitment.<verb>.response.schema.json` for **all six** ops (create and read included; WP02 added none), copying `cli/capacity.*` files.
3. Slice-1 `surfaces.md`: four Transport rows (POST, 200) and the eight CLI rows from the surfaces "CLI rows" table, plus the help sentence. `validate_test.go`: transport rows 42 → 46 and the want map. `routes_test.go`: 56 → 60 and four rows.
4. Slice-5 `last_change.name` (both `controller.status.response` schemas) and log-line `operation` enums gain the four op names.
5. D95 clause "2026-12-21, commitments WP03: keep, withdraw, pause, resume, CLI rows for six ops, relates-to prefix". Regenerate pins.

### Subtask T017 – Keep and withdraw (`internal/manager/lifecycle.go`)

**Steps.**
1. `commitment.keep` (session only, `writePolicy`, 200): membership, standing, then the owner test — the caller holds the owner role, or the caller's `seat` equals the owner seat; otherwise `forbidden` with `capability: "owner"`. `evidence_ref` missing → `request_invalid` `/evidence_ref`. Not active → `state_conflict`. Set `state: kept`, `end {by: <session id>, at, evidence_ref}`, `pause: null`. The ladder is never evaluated again (data-model invariant).
2. `commitment.withdraw` (session or operator): session → membership, standing, `CurrentLead` else `forbidden` `capability: "lead"`; operator → fold-3 helper. Not active → `state_conflict`. Set `state: withdrawn`, `end {by: session id | "operator", at, reason}`, `pause: null`.
3. One authorize function per op, called by both `Handle` and `Replay` (F-04). A withdraw replayed by a session that has lost lead is `forbidden` (must-cover 3).
4. Cross-project ids: a session's `Get(caller.Project, id)` misses → `not_found` (must-cover 1 for keep and withdraw).

### Subtask T018 – The away seam and pause/resume

**Steps.**
1. Export `func (s *Service) SetAway(tx *storage.Tx, project, id string, away *Away, at time.Time) error` with `type Away struct{ Source, Reason string }`; `nil` resumes (F-06). It is the **only** writer of `pause`:
   - set: `pause = {source: away.Source, reason, since: at}`; the clock is held (nothing else changes);
   - resume: `pause = nil`, `clock_start = at`, and the ladder returns to `none` (clear `due_at`, `entered_at`, `owner_prompt`, `owner_unreachable`, `lead_alert`, `step`; keep `episode`).
2. `commitment.pause` and `commitment.resume`: operator bearer only (a session bearer gets the framework's bearer refusal), `writePolicy`, 200; already paused → `unchanged` (pause), not paused → `unchanged` (resume); not active → `state_conflict`. Both call `SetAway` (FR-015 positive control: the reviewer checks there is no other path that writes `pause`). Fold 3: `"operator"` actor.
3. `source` is the enum discriminator for future sources (#225 closed lid); this mission only writes `"operator"`. Do not add a registry or interface (P10).

### Subtask T019 – CLI rows, shapes and help

**Steps.**
1. `internal/cli/commands.go`: one `define(...)` per surfaces CLI row (`commitment create|read|keep|withdraw|pause|resume`). Session rows take `--conversation`; operator rows take `--project` where the surfaces say so. Repeated `--tracks REF` maps to the `tracks` array (check how `[to:A]...` repeats on `message.send`). `owner-role`/`owner-seat`/`evidence-ref` map to `owner_role`/`owner_seat`/`evidence_ref` automatically.
2. `shapes.go` `loadResultShapes`: the six ops. `commands_test.go`: one option-list row per op, each with a risk comment (the capacity rows at `:76-77` are the model).
3. `help.go`: one sentence per command, stating that the bus never reassigns or changes work because of a commitment (surfaces).

### Subtask T020 – The `--relates-to` prefix rule

**Steps.**
1. `commands.go:110-111` / `grammar.go:247-248`: when the option value starts with `cm-`, the member is `relates_to.commitment`; otherwise `relates_to.request`, exactly as today. One branch; no new flag (F-08 rejects `--commitment`).
2. Until WP04 widens the send shape the server refuses `relates_to.commitment`; that is expected. The end-to-end owning check is `commitment-progress` (WP04). Here, the existing `msg-work-related` vector is the ratchet that `m-` ids still map to `request`; add one `commands_test.go` table row only if that table checks member mapping.

### Subtask T021 – Owning vectors `commitment-end` and `commitment-cli`

**`commitment-end`** (new `vectors/commitment-end.json`, HTTP, `setup: "team"`), steps naming their risk:
1. The lead creates a commitment owned by the worker's seat.
2. Keep without `evidence_ref` → `request_invalid` `/evidence_ref`; keep by the lead (not the owner) → `forbidden` (must-cover 4).
3. The operator pauses → ok, `pause.source: "operator"`; pause again → `unchanged`; a `store_record_members` step shows `last_change.actor` `"operator"` (must-cover 5); pause with the worker's session bearer → the bearer refusal (must-cover 2).
4. Resume → ok, `clock_start` equals the resume time, stage `none`; resume again → `unchanged`.
5. Keep by the owner with `evidence_ref` → `kept`, `end.evidence_ref` stored; keep again → `state_conflict`.
6. A second commitment: withdraw by the worker → `forbidden`; withdraw by the lead with a reason → `withdrawn`; a session of another project withdrawing or keeping the first id → `not_found` (must-cover 1).
7. A withdraw replayed after the lead lost lead authority → `forbidden` (must-cover 3; copy the lead-change setup from an existing successor-lead vector, e.g. `work-read-facts` step 5).

**`commitment-cli`** (append to `vectors/cli.json`): each of the six CLI rows parses, maps to its op and returns its CLI response shape with `--json` and exit 0 (one step per row; use the operator rows for pause/resume).

Index `commitment-end.json` in `contract-tests.md`; add both IDs to `frozen-vector-ids.txt`.

### Subtask T022 – Size gate and validation

The `cli` cap is at its limit (8015/8015): raise it by the measured delta (estimate +40–55) with the reason in the growing commit; manager +100–130; api only if `routes_test` is the only change (tests do not count). Run the full validation list, including the all-ci vector gate (`cli.json` and a new vectors file changed).

## Sanctioned shared edits

Out of map, record each in the commit message:
- `internal/manager/commitments.go`, `internal/manager/api.go` (WP02) — reuse of the authorize and fold-3 helpers, adding the four ops to `Ops()`.
- `internal/api/routes_test.go`, `internal/contracttest/validate/validate_test.go` (WP02) — route and transport counts.
- Slice-5 `controller.status.response` (HTTP and CLI) and `log-line.schema.json` (WP02) — the four op names.
- `internal/api/logops_test.go` (WP02) — only if `TestRoutedOperationLogSchema` flags a new change site.
- `common.schema.json`, slice-1 `surfaces.md`, `freeze.md`, `contract-tests.md`, `freeze-rows.txt`, `frozen-vector-ids.txt`, `internal/buildgate/gates_test.go` (WP01) — this WP's rows, clause, IDs and caps.

## Test Strategy

Owning vectors `commitment-end` and `commitment-cli`; one `commands_test.go` row per CLI op. `msg-work-related` is the ratchet for the prefix rule.

## Risks & Mitigations

- **Prefix rule breaks `m-` mapping**: `msg-work-related` stays green.
- **CLI cap**: raised only by the measured delta.
- **A second writer of `pause`**: everything goes through `SetAway`; reviewers grep for `Pause =`/`pause` writes.

## Review Guidance

- Keep authority is ownership only (Kent Q4); withdraw is lead or operator; pause/resume operator only.
- Replay re-runs authority for keep and withdraw.
- `SetAway` is the single seam and resume resets the ladder to `none` with `clock_start = at`.
- No MCP tool for commitment ops.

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
spec-kitty agent action implement WP03 --agent claude --mission commitments-01MAB60T
```

## Analysis fold C1 (tasks.md, 2026-12-21)

Apply the orchestrator's ruling in tasks.md *Analysis folds*; it overrides any earlier line of this prompt that conflicts with it.
