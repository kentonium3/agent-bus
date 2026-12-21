---
work_package_id: WP04
title: 'Progress seams: tracked work steps and commitment-tagged messages (IC-04)'
dependencies:
- WP03
requirement_refs:
- FR-003
- FR-004
- NFR-001
- NFR-003
- NFR-004
- C-003
planning_base_branch: feat/commitments
merge_target_branch: feat/commitments
branch_strategy: Planning artifacts for this mission were generated on feat/commitments. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/commitments unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-commitments-01MAB60T
base_commit: d131f966860a7928e2e4b1fa861c42cfe0763567
created_at: '2026-12-21T08:38:44.569432+00:00'
subtasks:
- T023
- T024
- T025
- T026
- T027
- T028
- T029
- T030
phase: Phase 4 - Progress
agent: claude
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/progress.go
create_intent:
- internal/manager/progress.go
- docs/design/slice-1-contracts/vectors/commitment-progress.json
execution_mode: code_change
model: ''
owned_files:
- internal/manager/progress.go
- internal/messaging/api.go
- internal/messaging/messages.go
- internal/messaging/related.go
- internal/messaging/work.go
- internal/messaging/defer.go
- internal/messaging/cancel.go
- internal/wake/tools.go
- docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json
- docs/design/slice-1-contracts/schemas/http/message.send.request.schema.json
- docs/design/slice-1-contracts/schemas/store/messaging-messages.schema.json
- docs/design/slice-1-contracts/vectors/commitment-progress.json
role: implementer
---
# Work Package Prompt: WP04 – Progress seams: tracked work steps and commitment-tagged messages (IC-04)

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

Count exactly two things as progress for a commitment, from any project member (FR-003, Kent Q7):

1. a work step (assign, begin with code `ok`, defer, finish, cancel request or close) on a request whose `work_ref` **equals** a tracked ref (C-003: equality, never parsed);
2. a message whose `relates_to` names the commitment (`{commitment: cm-…}`), sent as `question`, `progress` or `blocker` on CLI, HTTP and MCP (FR-004).

Nothing else counts. Untagged messages never count (SC-003).

Done when the `commitment-progress` vector passes, both response projections in `common.schema.json` accept the commitment relation (post-plan fold 2), `TestToolArguments` has a `cm-` row, and every existing messaging and work vector stays green (FR-001; `msg-work-related` in particular).

Requirement refs: FR-003, FR-004, NFR-001, NFR-003 (cross-project tag is `not_found`), NFR-004, C-003.

## Context

- Research **F-07** (work-step seam, call sites, matching, effect of progress) and **F-08** (`relates_to` widening, send branch, recipients, zero recipients, CLI/MCP), post-plan **fold 2** (response projections). Surfaces: "Changed operation: `message.send`" (recipients table) and "Work operations: progress, no surface change". Data model: `last_progress_at`, `clock_start`, "Progress while paused".
- **Effect of progress** (F-07): `last_progress_at = at`; if not paused, `clock_start = at`; if `stage ≠ none`, the episode ends (stage `none`; clear `due_at`, `entered_at`, `owner_prompt`, `owner_unreachable`, `lead_alert`, `step`; keep `episode`). Progress while paused sets `last_progress_at` only. Replays never reach `Handle`, so they never count.
- Code map (confirm line numbers):
  - `internal/messaging/api.go:48-52` (`StallHook`, the only observer today), `:108` (`RelatesTo *requestRelation`), `:120` (`messageRecord.WorkRef`), `:124-126` (`requestRelation`);
  - `internal/messaging/messages.go:54` (message alert shape — WP05), `:56-60` (runtime store shape of `relates_to`), `:64-69` (send shape), `:65` (`sendKinds`), `:76-92` (`checkSendAddresses`: `to` may be omitted with `relates_to`; `relates_to` with `program` refused), `:133-135` (`array()` with no minimum), `:~310` (`send` → `sendRelated`);
  - `internal/messaging/related.go:79` (`sendRelated`), `:80` (kind check);
  - `internal/messaging/work.go:100` (`work_ref` set on the request), `:103-106` (assign: obligation saved), `:140` (`publishWork` — the only `Deliveries[0]` index), `:175-193` (begin, `ok` vs `unchanged`), `:286` (finish), `:336`;
  - `internal/messaging/defer.go:22`; `internal/messaging/cancel.go:12` (cooperative request), `:109` (closing cancel);
  - `internal/storage/migrate/frozen.go:342` (format-3 `messaging/messages` `relates_to`);
  - `docs/design/slice-1-contracts/schemas/common.schema.json:737` (send/read projection) and `:839` (delivery projection), both requiring `relates_to.request` today;
  - `internal/wake/tools.go:522` (`message_send.relates_to` `$ref` `message_id`, mapped to `--relates-to`); `internal/wake/tools_test.go:203` (`TestToolArguments`), `:138` (definition pin);
  - `internal/api/wire.go:122-123` — `SetStallHook` (add `SetCommitments` beside it).

## Subtasks & Detailed Guidance

### Subtask T023 – Contracts first

**Steps.**
1. `common.schema.json` (in place): add `$defs/relates_to` = `oneOf [{request: message_id}, {commitment: commitment_id}]`, each `additionalProperties: false`, exactly one member; point **both** projections (`:737` and `:839`) at it (fold 2). Add `$defs/relates_to_id` = `anyOf [message_id, commitment_id]` for MCP.
2. `http/message.send.request.schema.json`: `relates_to` → `$ref` the union. `store/messaging-messages.schema.json`: `relates_to` widened the same way. `cli.message.send.response` is unchanged (surfaces).
3. Slice-1 `surfaces.md` `message.send` section: the commitment relation, the three refusals (`/relates_to` `kind`, `not_found`, `state_conflict`), the recipients table and "every accepted tagged message is progress". State that work-op surfaces are unchanged but count as progress.
4. Slice-4a `mcp-tools.schema.json`: `message_send.relates_to` `$ref` `relates_to_id`, and the description now names a commitment id too (keep it one sentence, describing the class of action). The wake definition pin moves +2 (`relates_to`, `relates_to_id`); refresh the `message_send` (and any other tool whose bundle embeds a message projection — `TestToolSchemaBundles` will name them) entries in `tool-schema-bundles.json` to the advertised bundles.
5. D95 clause "2026-12-21, commitments WP04: relates_to widened to a commitment; work steps and tagged messages are progress". Regenerate pins.

### Subtask T024 – Relation struct, shapes and the `Commitments` seam

**Steps.**
1. `requestRelation` (`api.go:124-126`) gains `Commitment string \`json:"commitment,omitempty"\``; `Request` becomes `omitempty`. Existing records always carry `request`, so their bytes are unchanged (NFR-006).
2. Send shape (`messages.go:64-69`) and runtime store shape (`:56-60`): an object with two optional members plus a `Check` requiring exactly one. Frozen format-3 `messaging/messages` (`frozen.go:342`): the same, in place.
3. Messaging `Deps` gains `Commitments` with setter `SetCommitments` (beside `SetStallHook`):

   ```go
   type Commitments interface {
       WorkProgress(tx *storage.Tx, project, workRef string, at time.Time) error
       Tagged(tx *storage.Tx, project, commitment string, at time.Time) error
   }
   ```

   Nil means "no commitments" (tests that do not wire it keep working). Wire it in `internal/api/wire.go` (`messageService.SetCommitments(managerService)`) and add the compile-time assertion beside `:242`.

### Subtask T025 – Manager `progress.go`

**Steps.**
1. `WorkProgress`: scan the project's active commitments by key prefix `[project]`; for each whose `tracks` contains `workRef` exactly (`slices.Contains`), apply the effect of progress. A substring never matches.
2. `Tagged`: `Get(project, id)`; absent → `not_found` refusal; not `active` → `state_conflict`; else apply the effect of progress. Return refusals as catalogue results the send path surfaces unchanged.
3. One helper `noteProgress(rec *commitment, at)` used by both, and later by nothing else (resume uses `SetAway`).
4. Ended commitments are skipped after decoding (no pruning; research "Calls recorded").

### Subtask T026 – Work-step call sites

**Steps.**
1. One messaging helper loads the request message and calls `WorkProgress` only when its `WorkRef` is non-nil (and `Commitments` is set). Call it at exactly these points, in the same transaction (F-07):
   - `work.assign` after the obligation is saved (`work.go:103-106`);
   - `work.begin` only when the code is `ok` (a repeated begin returning `unchanged` is not a step; `work.go:175-193`);
   - `work.defer` (`defer.go:22`);
   - `work.finish` (`work.go:286`);
   - `work.cancel`: the cooperative request (`cancel.go:12`) and the closing cancel (`cancel.go:109`).
2. Do not store `work_ref` on the obligation (F-07 rejects a frozen-shape change).

### Subtask T027 – The commitment branch of `message.send`

**Steps.**
1. `send` (`messages.go:~310`) branches on the relation member: `request` → `sendRelated` exactly as today; `commitment` → a new branch (in `related.go`):
   - kind must be in `sendKinds`, else the existing `request_invalid` `/relates_to` `kind`;
   - `program` with `relates_to` stays refused (`checkSendAddresses`);
   - `Commitments.Tagged(tx, caller.Project, id, at)` validates and records progress in the same transaction;
   - recipients (surfaces table): with `to`, the existing `resolveRecipients` rules; without `to`, `to = ["role:lead"]` and the current live lead (`LiveLeadAt`); when the sender **is** that lead, or no lead is live, `to = []` with no recipients — recorded without delivery, `deliveries: []`, and the progress still counts (F-08: refusing would make progress uncountable exactly when the lead is away).
2. Zero recipients is legal: store `to`/`recipients` arrays have no minimum (`messages.go:133-135`), the response `deliveries` has none, and only `publishWork` (`work.go:140`) indexes `Deliveries[0]` and never sees a tagged message. Grep for other `[0]` indexes on deliveries or recipients before relying on this.

### Subtask T028 – MCP `message_send`

**Steps.**
1. `internal/wake/tools.go:522`: `relates_to` `$ref` `relates_to_id`; the flat id still maps to `--relates-to`, so WP03's CLI prefix rule picks the member. Update the description sentence to say a commitment id tags progress.
2. `TestToolArguments` (`tools_test.go:203`): one row with a `cm-` id → `--relates-to cm-…` (risk: the MCP path drops or misroutes commitment tags). Update `TestToolSchemaBundles` baselines as in T023.

### Subtask T029 – Owning vector `commitment-progress`

New `vectors/commitment-progress.json` (`setup: "team"`; no clock needed), steps naming their risk:
1. The lead creates a commitment owned by the worker's seat, `tracks: ["ref-a"]`.
2. The worker sends `progress` with `relates_to {commitment}` and no `to` → delivered to the lead; `commitment.read` shows `last_progress_at` and `clock_start` moved to the send time. The lead reads and acknowledges the message (`message.read`/`message.ack`): the projection shows `relates_to.commitment` (fold 2).
3. The lead tags its own commitment with no `to` → ok, `deliveries: []`, `clock_start` moved.
4. The worker sends an untagged `progress` message → `clock_start` unchanged (SC-003).
5. The lead assigns a request with `work_ref: "ref-a"` → `clock_start` moves; a request with `work_ref: "ref-a-extra"` (substring) → unchanged (C-003).
6. The worker begins the matched request (`ok`) → moves; begins again (`unchanged`) → does not move.
7. A session of another project tags the id → `not_found` (must-cover 1); kind `note` with a commitment → `request_invalid` `/relates_to` `kind`.
8. Withdraw the commitment (lead), then tag it → `state_conflict`.
9. CLI: `agent-bus message send --relates-to cm-…` maps to `relates_to.commitment` (one `cli` step; owns WP03's prefix rule end to end).
Index the file; add the ID to `frozen-vector-ids.txt`.

### Subtask T030 – Size gate and validation

Estimates: messaging +50–65 (cap 3568/3568), manager +40–55, storage +1–2, wake +0–3. Raise each exceeded cap by the measured delta in the growing commit. Run the full validation list including the all-ci vector gate for slice-1 and slice-4a (store shape, frozen shape and MCP descriptors changed) and slice-5.

## Sanctioned shared edits

Out of map, record each in the commit message:
- `internal/storage/migrate/frozen.go`, `internal/api/wire.go`, `common.schema.json`, slice-1 `surfaces.md`, `freeze.md`, `contract-tests.md`, `freeze-rows.txt`, `frozen-vector-ids.txt`, `internal/buildgate/gates_test.go`, `internal/wake/tools_test.go`, `internal/wake/testdata/tool-schema-bundles.json` (WP01) — the relation widening, wiring, freeze clause, IDs, caps, definition pin and bundles.
- `internal/manager/api.go`, `internal/manager/commitments.go` (WP02) — the progress effect on the record and the interface assertion.
- `internal/contracttest/gates/frozen_fields_test.go` (WP02) — only if a frozen vector's expected projection changes (none expected: `relates_to` members are unchanged for request relations).

## Test Strategy

Owning vector `commitment-progress`; one `TestToolArguments` row. Existing messaging, work, work-related, work-stall, work-defer and work-cancel vectors are the FR-001 ratchet; run them all.

## Risks & Mitigations

- **A missed call site leaves a step uncounted**: one helper at all five points; the vector covers assign and begin.
- **Zero-recipient message breaks a reader**: grep for `[0]` indexes; step 3 reads it back.
- **Projection still requires `request`**: fold 2; step 2 reads and acks.
- **Activity mistaken for progress**: only the two sources call the seam; step 4.

## Review Guidance

- Equality only on refs; no `strings.Contains`/prefix logic.
- Replays never call the seam; `unchanged` begin is not a step.
- The tagged-without-recipients case returns `deliveries: []` honestly (P6).
- No new MCP tool; tool count stays 22.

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
spec-kitty agent action implement WP04 --agent claude --mission commitments-01MAB60T
```
