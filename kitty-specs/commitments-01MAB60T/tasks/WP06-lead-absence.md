---
work_package_id: WP06
title: Lead absence (IC-06)
dependencies:
- WP05
requirement_refs:
- FR-010
- FR-011
- NFR-001
- NFR-002
- NFR-004
- C-002
- C-006
planning_base_branch: feat/commitments
merge_target_branch: feat/commitments
branch_strategy: Planning artifacts for this mission were generated on feat/commitments. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/commitments unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-commitments-01MAB60T
base_commit: 20aebebba24695e0776d7bfb04059d39b14091dd
created_at: '2026-12-21T10:37:09.056637+00:00'
subtasks:
- T039
- T040
- T041
- T042
- T043
- T044
- T045
phase: Phase 6 - Lead absence
agent: claude
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/absence.go
create_intent:
- internal/manager/absence.go
- docs/design/slice-1-contracts/vectors/lead-absent.json
execution_mode: code_change
model: ''
owned_files:
- internal/manager/absence.go
- internal/membership/api.go
- internal/membership/remove.go
- internal/membership/expiry.go
- internal/membership/helpers_test.go
- internal/messaging/obligations.go
- docs/design/slice-1-contracts/vectors/lead-absent.json
role: implementer
---
# Work Package Prompt: WP06 – Lead absence (IC-06)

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

Raise a project that owes work while its lead stays absent (FR-010, US5): when a project with an active commitment or an open obligation has had no live lead session for `T` (default 600 s; `max(policy lead_absent_seconds, program floor)`, FR-011 floor effect), make **one** operator-step record for that continuous absence and **one** lead alert retained for the next lead that arrives. A lead that returns before `T` raises nothing.

Done when the `lead-absent` vector passes on the contract clock (including the second-create case from post-plan fold 1 and the floor case), and every existing membership, lease-expiry and departure vector stays green.

Requirement refs: FR-010, FR-011 (floor delays the raise), NFR-001, NFR-002 (one step and one alert per absence, across restarts), NFR-004, C-002 (only records and alerts), C-006 (the pre-upgrade absence is a documented limit).

## Context

- Research **F-13** (observation point: the sweep's `Due` runs in a read transaction and cannot record when an absence began, so membership reports departures through `LeadHook.LeadDeparted`; the create hook; Due/Apply; `OpenWork`; known limitation) with post-plan **fold 1** folded in (one record per continuous absence; idempotent departures). Data model: `manager/lead_absence` and its transitions; `manager/operator_steps` (cause `lead_absent`, subject the project). Surfaces: the `lead_absent` alert row (recipient: the next lead to arrive).
- WP02 registered `manager/lead_absence` (key `[project]`) and its store schema; WP05 defined `core.RuleLeadAbsent`, its alert text and event shape, `putStep`, the thresholds function (with `T`), and retained-alert publication on `LeadArrived`/`PublishOpenAlerts`. This WP adds the absence record's lifecycle and the `lead_absent` rule.
- Code map (confirm line numbers):
  - `internal/membership/api.go:60-62` — `LeadHook` (`LeadArrived` only today), implemented by manager (`internal/api/wire.go:120`, assertion `:242`); the test double `fakeLeadHook` in `internal/membership/helpers_test.go:123`;
  - `internal/membership/remove.go:119-148` (`depart` for leave, remove and retire; a voluntary leave keeps a future `lease_deadline`), `:122` (removal of an already-gone session), `:144` (the `noteAssignee` departure call);
  - `internal/membership/expiry.go:60-91` (lease-expiry gone path, called from the sweep at the lease deadline), `:91`;
  - `internal/manager/publish.go:90-94` (`LeadArrived`);
  - `internal/messaging/obligations.go` (`messaging/obligations` scan for `OpenWork`).

## Subtasks & Detailed Guidance

### Subtask T039 – Contracts first

**Steps.**
1. Confirm `store/manager-lead_absence.schema.json` (WP02) matches the data model exactly; if WP02's shape is missing anything, stop and report rather than widening it silently.
2. Slice-1 `surfaces.md`: a short "Lead absence" paragraph (who is raised, when, one step and one retained alert per continuous absence, the floor, the known limitation) next to WP05's alert rows.
3. D95 clause "2026-12-21, commitments WP06: lead absence raised from departures and creates". Regenerate pins.
4. Write the `lead-absent` vector (T044) before the implementation.

### Subtask T040 – `LeadHook.LeadDeparted` in membership

**Steps.**
1. `LeadHook` gains `LeadDeparted(tx *storage.Tx, project string, at time.Time) error`. Add the method to `fakeLeadHook` in `helpers_test.go` (record calls if a membership test needs them; otherwise a no-op).
2. Call it beside the existing `noteAssignee` departure calls **only when the departing session's role is `lead`**:
   - `depart` in `remove.go` (leave, remove, retire);
   - the lease-expiry gone path in `expiry.go`.
3. A departure of a session that is already gone (removal at `remove.go:122`, or a lease expiry after a leave) must not call the hook again, or the manager must treat it as a no-op (fold 1: repeated observations are idempotent). Prefer not calling it; say which in the commit message.

### Subtask T041 – Manager `absence.go`: opening and closing

**Steps.**
1. `LeadDeparted(tx, project, at)`: if a lead is still live at `at` (`LiveLeadAt`), do nothing. Otherwise open an absence **only when the project has no record with `outcome` `null` or `raised`** (fold 1): `since = at`, `episode + 1`, `outcome = null`, `step = null`.
2. Create hook: `commitment.create` (WP02's handler) also opens an absence (`since = now`) when no lead is live and none is open. This covers a project whose lead never existed (only possible through an operator-created commitment).
3. Close: in `LeadArrived` (`publish.go:90-94`), when a lead goes live and the project's absence is `null` or `raised`, set `outcome = ended`. (A `null` absence would also end at its deadline; ending it on arrival is fine and simpler to reason about.) The retained `lead_absent` step alert is published there too (T043).
4. Every write is in the caller's transaction; none touches membership, messaging or work state (C-002).

### Subtask T042 – Messaging `OpenWork`

**Steps.** Add `OpenWork(tx *storage.Tx, project string) (bool, error)` in `internal/messaging/obligations.go`: true when `messaging/obligations` holds an open record whose request is in the project. It runs only when an absence deadline is due (rare), so a scan is fine. Wire it into manager's `Deps` in `internal/api/wire.go` (narrow interface in `internal/manager/api.go`).

### Subtask T043 – `Due`/`Apply` for `lead_absent`

**Steps.**
1. Manager's `Due` (WP05's dispatcher) also returns an entry at `since + T` for each absence with `outcome == null`, rule `lead_absent`, subject the project, owner `"manager"`. `T` is read at `Due` time (floor included).
2. `Apply` at that instant always writes (F-09):
   - no live lead at `at` **and** (`OpenWork` or an active commitment in the project) → `outcome = raised`, one operator step via `putStep` (cause `lead_absent`, subject the project, the absence episode, `lead_message: null`), `OperatorChannel.Step`, `step` set; the alert is retained for the next lead;
   - otherwise → `outcome = ended`.
3. Retention (F-11): a `lead_absent` step's retained alert is **always current**. In `LeadArrived` and `PublishOpenAlerts`, publish undelivered `lead_absent` step alerts to the arriving lead and fill `lead_message` in the same transaction (never twice).
4. Restart: the record and the step carry all state; a restart re-reads them and repeats nothing (NFR-002).

### Subtask T044 – Owning vector `lead-absent` (contract clock)

New `vectors/lead-absent.json`, policy `lead_absent_seconds` small (e.g. 60), steps naming their risk:
1. The lead creates a commitment; `heartbeat_stop` the lead's session until its lease expires → after `T` one operator step (`controller.status`) and no alert delivered yet.
2. A second commitment is created by the operator while the absence is raised → still exactly one step (fold 1).
3. A new lead joins and acknowledges → exactly one `lead_absent` alert; a later restart (`server_stop`/`server_start`) delivers nothing more.
4. The lead leaves and a new lead acknowledges before `T` → nothing raised (US5 scenario 2).
5. A project with no active commitment and no open obligation whose lead leaves → nothing raised.
6. A program floor `lead_absent_seconds` above the project value delays the raise to the floor (FR-011; this step owns the effective-max behaviour).
Index the file; add the ID to `frozen-vector-ids.txt`.

### Subtask T045 – README limitation, size gate, validation

**Steps.**
1. `README.md` known limitations: a lead already gone before this version starts has no absence record, so the project is raised only after the next lead departure or commitment create without a live lead (F-13).
2. Measure and raise caps (estimates: manager +70–90, membership +8–12 against its headroom, messaging +12–16 against 0 headroom). Run the full validation list including the all-ci vector gate.

## Sanctioned shared edits

Out of map, record each in the commit message:
- `internal/manager/api.go`, `internal/manager/commitments.go` (WP02) — the `OpenWork` dependency and the create hook.
- `internal/manager/ladder.go`, `internal/manager/publish.go`, `internal/manager/steps.go` (WP05) — the `lead_absent` entries in the `Due`/`Apply` dispatch, closing and retained delivery on `LeadArrived`, step reuse.
- `README.md` (WP05) — the known-limitation line.
- `internal/api/wire.go`, slice-1 `surfaces.md`, `freeze.md`, `contract-tests.md`, `freeze-rows.txt`, `frozen-vector-ids.txt`, `internal/buildgate/gates_test.go` (WP01).
- `internal/api/logops_test.go` (WP02) — only if a new change site is flagged.

## Test Strategy

Owning vector `lead-absent`. Existing `departures`, `lease-expiry` and membership vectors are the FR-001 ratchet for the new hook calls.

## Risks & Mitigations

- **Two raises for one continuous absence**: open only when no `null`/`raised` record exists; step 2.
- **A voluntary leave keeps a future lease deadline**: absence time comes from the departure hook, not lease deadlines (F-13).
- **Pre-upgrade absence**: documented limit (C-006).

## Review Guidance

- The hook fires only for lead departures and is idempotent.
- `Apply` always writes `raised` or `ended`.
- The floor raises `T`; it never lowers it.
- No change to membership or work state from manager.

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
spec-kitty agent action implement WP06 --agent claude --mission commitments-01MAB60T
```

## Analysis fold U1 (tasks.md, 2026-12-21)

Apply the orchestrator's ruling in tasks.md *Analysis folds*; it overrides any earlier line of this prompt that conflicts with it.
