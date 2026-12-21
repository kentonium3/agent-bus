---
work_package_id: WP05
title: 'Ladder engine: stages, alerts, operator steps and retention (IC-05)'
dependencies:
- WP04
requirement_refs:
- FR-005
- FR-006
- FR-007
- FR-008
- NFR-001
- NFR-002
- NFR-004
- NFR-007
- C-002
- C-005
- C-006
- SC-001
- SC-002
- SC-003
- SC-004
planning_base_branch: feat/commitments
merge_target_branch: feat/commitments
branch_strategy: Planning artifacts for this mission were generated on feat/commitments. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/commitments unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-commitments-01MAB60T
base_commit: 062fa6a5e77195dfa14c5e5450f6c2907e938fcc
created_at: '2026-12-21T09:30:36.872929+00:00'
subtasks:
- T031
- T032
- T033
- T034
- T035
- T036
- T037
- T038
phase: Phase 5 - Ladder
agent: claude
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/ladder.go
create_intent:
- internal/manager/ladder.go
- internal/manager/steps.go
- internal/manager/steps_test.go
- docs/design/slice-1-contracts/vectors/commitment-ladder.json
execution_mode: code_change
model: ''
owned_files:
- internal/manager/ladder.go
- internal/manager/steps.go
- internal/manager/steps_test.go
- internal/manager/sweeper.go
- internal/manager/publish.go
- internal/manager/helpers_test.go
- internal/core/due.go
- docs/design/slice-1-contracts/schemas/events/alert.schema.json
- docs/design/slice-1-contracts/vectors/commitment-ladder.json
- README.md
role: implementer
---
# Work Package Prompt: WP05 – Ladder engine: stages, alerts, operator steps and retention (IC-05)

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

Make manager the sweeper's third rule source and escalate quiet commitments exactly once per stage per recipient, across restarts, without ever acting on work:

- **quiet** (FR-005): after one window `W` without progress — one prompt to the owner's live session, one alert to the live lead (one alert total when they are the same session); `owner_unreachable` on the lead alert when the owner is not live;
- **unresponsive** (FR-006): at quiet `entered_at + N×W` — one operator-step record, `OperatorChannel.Step`, one lead alert;
- **abandoned** (FR-007): at unresponsive `entered_at + A`, or at `pause.since + L` while paused (FR-008 clock part) — one reassignment-proposal alert to the lead; nothing else changes (C-002);
- retained lead alerts (no live lead) are delivered once at the next `LeadArrived` or start, if still current (research F-11).

Done when the four vectors in `vectors/commitment-ladder.json` (`commitment-quiet`, `commitment-ladder`, `commitment-pause`, `commitment-restart`) pass on the contract clock, `TestOperatorChannelStep` passes, and every existing slice-1, 4a and 5 suite (the slice 3 request-rule alerts in particular) stays green.

Requirement refs: FR-005, FR-006, FR-007, FR-008, NFR-001, NFR-002 (exactly once, across restarts), NFR-004, NFR-007 (a stage is entered within one sweep interval + 1 s of `due_at`), C-002, C-005 (no notification channel), C-006, SC-001–SC-004.

## Context

- Research **F-09** (manager as rule source; deadlines computed at `Due` time; Apply always advances; stage time `due_at` vs `entered_at`, fold 5), **F-10** (stages, recipients, exactly-once, episodes), **F-11** (retention in the commitment and the step, **not** `manager/alerts`), **F-12** (effective thresholds), **F-14** (`OperatorChannel`), **F-15** (alert event widening). Data model: `ladder` table, invariants, transitions diagram, "Effective thresholds". Surfaces: "Alert event".
- Effective thresholds (data model): `W` = policy `commitment_window_seconds` or 3600; `N` = max(policy `commitment_unresponsive_windows` or 3, program floor); `A` = policy `commitment_abandoned_seconds` or 86400; `L` = policy `commitment_away_limit_seconds` or 259200. Floors come from `governance.ProgramFloors` (WP01). Read them at `Due` time, so a policy change applies at the next check without rewriting deadlines (spec edge case).
- Deadlines (F-09, fold 5), for active commitments only:
  - stage `none`, not paused: quiet at `clock_start + W`;
  - stage `quiet`, not paused: unresponsive at `entered_at + N×W`;
  - stage `unresponsive`, not paused: abandoned at `entered_at + A`;
  - paused, stage ≠ `abandoned`: abandoned at `pause.since + L`.
  Later stages anchor to `entered_at` (the transaction time at which the stage was applied, `messaging/messages.go:266`), never to `due_at`, so shortening `W` after a long silence cannot publish quiet and unresponsive together.
- Code map (confirm line numbers):
  - `internal/manager/api.go:50-57` (`Leads.LiveLeadAt`, `RuleSource`), `internal/manager/sweeper.go` `Sweep` (`store.View` → `collectDue` ~`:105`, `applyInstant` ~`:118`, re-check and loop), `ruleOwner` ~`:150`;
  - `internal/core/due.go:3-13` (rule constants), `ruleOrder` (default 8 orders new rules after existing ones);
  - `internal/core/types.go:114-119` (`AlertEvent`);
  - `internal/messaging/messages.go:250-276` (`PublishAlert`: subject/body per rule; does not restrict recipient role, so a worker owner can be prompted — Kent Q6), `:54` (message alert shape);
  - `internal/storage/migrate/frozen.go:337-342` (format-3 message alert shape);
  - `internal/manager/publish.go:90-100` (`LeadArrived`, `PublishOpenAlerts`; called at `membership/acknowledge.go:251` and `internal/api/run.go:248`), `~112-120` (`publishOpen` dereferences every alert subject as a delivery — the reason commitment alerts must not use `manager/alerts`);
  - `internal/manager/alerts.go:17-24` (`manager/alerts` key and `^d-` subject; **unchanged**);
  - slice-1 `surfaces.md:~1574` (the exact alert strings table for slice 3 rules).

## Subtasks & Detailed Guidance

### Subtask T031 – Contracts first: alert event, message alert, strings, enums

**Steps.**
1. `schemas/events/alert.schema.json` becomes a `oneOf` (F-15): delivery rules (existing five) with `delivery` required as today; commitment rules (`commitment_quiet`, `commitment_unresponsive`, `commitment_abandoned`) with `commitment` required and `owner_unreachable` (const true) optional **only on `commitment_quiet`**; `lead_absent` with `project` required. `request` stays required (null on the new rules); `episode` stays required.
2. The `alert` member of `store/messaging-messages.schema.json` and the frozen format-3 message alert (`frozen.go:337-342`): rule enum + the four values; `delivery` optional; optional `commitment`, `project`, `owner_unreachable`. In place; existing alerts validate unchanged.
3. Slice-1 `surfaces.md`: an exact subject/body row per new rule, beside the slice 3 rows (~`:1574`). One body per rule; the abandoned body is a reassignment proposal phrased as a decision for the lead ("the bus will not reassign"). The recipient tells an owner prompt from a lead alert.
4. Slice-5 `last_change.name` (both `controller.status.response` schemas) and log-line `operation` enums gain the four rule names.
5. D95 clause "2026-12-21, commitments WP05: alert event widened to commitments and projects; four ladder rules". Regenerate pins. If `TestToolSchemaBundles` fails (bundles embed `event.alert`), refresh the affected tools' baselines.

### Subtask T032 – Core, messaging texts

**Steps.**
1. `core.AlertEvent` gains `Commitment string \`json:"commitment,omitempty"\``, `Project string \`json:"project,omitempty"\``, `OwnerUnreachable bool \`json:"owner_unreachable,omitempty"\``; `Delivery` becomes `omitempty`. Existing alerts always set `delivery`, so their bytes are unchanged; `Request` keeps no `omitempty` (null on new rules).
2. `internal/core/due.go`: `RuleCommitmentQuiet`, `RuleCommitmentUnresponsive`, `RuleCommitmentAbandoned`, `RuleLeadAbsent` (`lead_absent` is used by WP06; define it here with the others).
3. `PublishAlert` (`messages.go:250-276`): four subject/body pairs exactly as T031 step 3; the message alert shape (`:54`) gains the members.
4. `internal/core` is in the exact `contract` budget: set it to the measured value (estimate +7–9).

### Subtask T033 – Effective thresholds

**Steps.** Manager `Deps` gains a policy-expiry read (the `Expiry(tx, project)` messaging already uses) and `ProgramFloors` (governance, WP01); wire both in `internal/api/wire.go`. One function returns `W, N, A, L` (and `T` for WP06) with the defaults above and `max(…, floor)` for `N` (and `T`). Defaults are constants in manager, not in governance (P3).

### Subtask T034 – `Due`/`Apply` for the three commitment rules

**Steps.**
1. `manager.Service` implements `RuleSource`. `Due(tx, upTo)` reads active commitments and returns `core.Due{Rule, Subject: <cm- id>, Owner: "manager", Deadline}` per the deadline table, for deadlines ≤ `upTo`. Ended commitments are skipped after decoding.
2. `sweeper.go`: `collectDue` iterates membership, messaging **and manager**; `ruleOwner` gains `case "manager": return s.manager, nil`. `NewSweeper`'s signature is unchanged.
3. `Apply(tx, due)` re-reads the record, recomputes the deadline from the current record and thresholds, and **always writes** (an `Apply` that declines to write would loop the sweep; F-09). Per rule:
   - **quiet**: `episode++`, `stage = quiet`, `due_at = due.Deadline`, `entered_at = at` (transaction time). Resolve `OwnerSession` and `LiveLeadAt` at `at`. Owner session == lead session → one alert to it, recorded as `lead_alert` only. Owner live → `PublishAlert` prompt, `owner_prompt = id`. Owner not live → no prompt, `owner_unreachable = true` (never held, Kent Q9). Lead live → alert (with `owner_unreachable` when set), `lead_alert = {rule, message: id}`; no live lead → `lead_alert = {rule, message: null}` (retained).
   - **unresponsive**: `stage = unresponsive`, `due_at`, `entered_at = at`; write one `manager/operator_steps` record (`os-` id, cause `commitment_unresponsive`, subject the commitment id, the episode, `created_at = at`, `lead_message` id or null), set `ladder.step`, call `OperatorChannel.Step` (T035), publish the lead alert (retained through `step.lead_message` when no lead). Clear `lead_alert` (the step carries this stage's lead alert).
   - **abandoned**: `stage = abandoned`, `due_at`, `entered_at = at` (`episode++` when entered directly from `none` while paused); one lead alert, `lead_alert = {commitment_abandoned, message|null}`. Nothing outside `manager/*` changes except through `PublishAlert` (C-002).
4. Stage, episode and every message id are written **in the same transaction** that publishes the alerts, so a restart never re-enters a stage (NFR-002).
5. Check the stage condition from the record only; liveness changes only who is told.

### Subtask T035 – Operator steps and the `OperatorChannel` seam

**Steps.**
1. New `internal/manager/steps.go`: `type OperatorStep` (the stored step) and

   ```go
   type OperatorChannel interface {
       Step(tx *storage.Tx, step OperatorStep) error
   }
   ```

   `Deps.Operator` optional; nil means the default no-op (the record is the delivery; leads are told over the bus). No ntfy, page or quiet hours (C-005).
2. One `putStep` helper (used by WP06 for `lead_absent`) enforcing at most one step per `(cause, subject, episode)`; a step is immutable except `lead_message`, filled once.
3. New `internal/manager/steps_test.go` with **`TestOperatorChannelStep`** (the one new top-level Go test in the mission): a recording channel receives each step exactly once with the stored members (risk: the seam silently drops steps). Use the existing manager test helpers (`helpers_test.go`).

### Subtask T036 – Retention and delivery of retained alerts

**Steps.**
1. `LeadArrived` and `PublishOpenAlerts` (`publish.go:90-100`) also publish the project's retained commitment and step alerts, after the existing request-rule path, which must not change (FR-001). Use a project-prefix scan of `manager/commitments` and `manager/operator_steps`.
2. Currency (F-11): a commitment lead alert is current while the commitment is active with the same stage and episode; an unresponsive step's alert while the commitment is still `unresponsive` in that episode. (`lead_absent` steps are WP06's.) A late lead gets the current stage only; a superseded alert is never sent.
3. On publish, fill `lead_alert.message` or `step.lead_message` in the same transaction, so a second arrival never repeats it.
4. Do **not** widen `manager/alerts` or `publishOpen` (F-11).

### Subtask T037 – Owning vectors (`vectors/commitment-ladder.json`, contract clock)

Each vector sets small thresholds in its policy (for example `W = 60`, `N = 3`, `A = 300`, `L = 600` seconds) and uses `wait`, `heartbeat_stop`, `server_stop`/`server_start` (see `vectors/work-stall.json`). Assert stage entry within one sweep interval + 1 s of `due_at` (NFR-007). Steps name their risk.

- **`commitment-quiet`** (US1, SC-001, SC-003): worker-owned commitment → after `W` exactly one prompt to the worker and one alert to the lead (count inbox items); untagged worker messages before the deadline do not prevent quiet; tagged progress ends the episode (stage `none`, `clock_start` moved); a lead-owned commitment gives the lead one alert (not two); a stopped owner session gives the lead `owner_unreachable: true` and the owner nothing.
- **`commitment-ladder`** (US2, SC-002): quiet → unresponsive at `entered_at + N×W`: one operator step (visible in `controller.status`), one lead alert → abandoned at `+A`: one proposal alert; `work.read`, seat status and session reads are byte-identical before and after (C-002); progress at abandoned starts a new episode (`episode` 2 at the next quiet). Fold 5 case: after a long silence, shorten `W` by policy republish; quiet fires, and unresponsive does not fire until `N×W` after quiet's `entered_at`.
- **`commitment-pause`** (US3, FR-008): pause a quiet commitment; several windows pass with no stage; abandoned at `pause.since + L` with a proposal; on another commitment, resume → `clock_start` = resume time and quiet comes `W` later.
- **`commitment-restart`** (NFR-002, SC-004): drive to quiet and unresponsive, `server_stop`/`server_start` between stages → no stage alert repeats (inbox counts unchanged after restart); an alert raised while no lead is live is delivered exactly once when the next lead acknowledges, and not again at the next start.

Index the file; add the four IDs to `frozen-vector-ids.txt`.

### Subtask T038 – README limitations, size gate, validation

**Steps.**
1. `README.md` known limitations (the "Work" section's list, `README.md:66`): one line each — controller downtime counts as silence (overdue stages are applied together after a long stop; research "Calls recorded"); a lead returning through a continuity rejoin without acknowledging gets retained commitment alerts at the next acknowledgement or start (F-11).
2. Measure and raise caps by measured deltas (estimates: manager +230–290, messaging +15–20, contract exact +7–9, storage +2). Run the full validation list including the all-ci vector gate for all three directories.

## Sanctioned shared edits

Out of map, record each in the commit message:
- `internal/messaging/messages.go`, `store/messaging-messages.schema.json` (WP04) — alert texts and the widened alert shape.
- `internal/core/types.go`, `internal/storage/migrate/frozen.go`, `internal/api/wire.go`, `common.schema.json`, slice-1 `surfaces.md`, `freeze.md`, `contract-tests.md`, `freeze-rows.txt`, `frozen-vector-ids.txt`, `internal/buildgate/gates_test.go`, `internal/wake/tools_test.go`, `internal/wake/testdata/tool-schema-bundles.json` (WP01) — `AlertEvent`, frozen alert shape, deps wiring, strings, freeze clause, IDs, caps, bundles.
- `internal/manager/api.go`, `internal/manager/commitments.go` (WP02) — `Deps`, `RuleSource` assertion, ladder helpers.
- Slice-5 `controller.status.response` (HTTP and CLI), `log-line.schema.json`, `internal/api/logops_test.go`, `internal/contracttest/gates/frozen_fields_test.go` (WP02) — the four rule names; a log-site exemption if `TestRoutedOperationLogSchema` flags the ladder's rule-named change sites (it will: the change name is the rule, like `manager/alerts.go` `Stalled`).

## Test Strategy

Four owning vectors on the contract clock plus `TestOperatorChannelStep`. The existing slice 3 request-rule vectors (`work-stall`, `work-related`, etc.) are the FR-001 ratchet for the untouched `manager/alerts` path.

## Risks & Mitigations

- **Sweep loop**: `Apply` always advances.
- **Duplicate stage alerts after restart**: same-transaction writes; `commitment-restart`.
- **Erased response window after a threshold change**: `entered_at` anchoring; fold 5 step.
- **Request-rule regression**: no change to `manager/alerts` or `publishOpen`.
- **Downtime fires overdue stages together**: documented limit, not designed for.

## Review Guidance

- No write outside `manager/*` except `PublishAlert` (C-002); `work.read`/seat/session unchanged in the vector.
- Exactly one alert per recipient per stage per episode; one alert when owner = lead.
- Retained alerts superseded by a later stage are never sent.
- `OperatorChannel` is a no-op by default and is called once per step.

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
spec-kitty agent action implement WP05 --agent claude --mission commitments-01MAB60T
```
