---
work_package_id: "WP01"
title: "Shared contract widening and normative text (IC-01)"
dependencies: []
requirement_refs:
- "NFR-001"
- "NFR-003"
planning_base_branch: "feat/slice-3-work-lifecycle"
merge_target_branch: "feat/slice-3-work-lifecycle"
branch_strategy: "Planning artifacts for this mission were generated on feat/slice-3-work-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-work-lifecycle unless the human explicitly redirects the landing branch."
subtasks:
- "T001"
- "T002"
- "T003"
- "T004"
- "T005"
phase: "Phase 1 - Contracts first"
history:
- at: "2026-12-12T11:00:00Z"
  actor: system
  action: "Prompt generated via /spec-kitty.tasks"
agent_profile: "implementer-ivan"
authoritative_surface: "docs/design/slice-1-contracts/"
create_intent: []
execution_mode: "code_change"
model: ""
owned_files:
- "docs/design/slice-1-contracts/schemas/http/work.cancel.request.schema.json"
- "docs/design/slice-1-contracts/schemas/http/work.finish.*"
- "docs/design/slice-1-contracts/schemas/cli/work.finish.*"
- "docs/design/slice-1-contracts/schemas/http/message.send.*"
- "docs/design/slice-1-contracts/schemas/cli/message.send.*"
- "docs/design/slice-1-contracts/schemas/events/alert.schema.json"
- "docs/design/slice-1-contracts/schemas/common.schema.json"
- "docs/design/slice-1-contracts/surfaces.md"
- "docs/design/slice-1-contracts/freeze.md"
- "internal/contracttest/gates/testdata/**"
role: "implementer"
tags: []
task_type: "implement"
tracker_refs: []
---
# Work Package Prompt: WP01 – Shared contract widening and normative text (IC-01)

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

Widen the shared contract for slice 3 where no new operation or store format is involved, write the full slice 3 normative text, and open freeze row D83.

Done when:
- `cancel` and `finish` requests, `relates_to`, `expiry`, the alert rules and `obligation_view` are widened;
- `surfaces.md` describes every slice 3 behaviour;
- D83 exists with regenerated pins;
- the MCP bundles are refreshed;
- validate, the gates, wake and storage tests pass;
- no Go production code changed.

## Context & Constraints

- **Normative source:** `kitty-specs/slice-3-work-lifecycle-01M9MWX3/contracts/work-lifecycle.md`, plus the post-plan folds in `research.md`. Copy field names exactly: they bind WP02–WP08.
- **Why the scope is narrow (orchestrator, 2026-12-12).** A first attempt published every slice 3 schema here. It failed four couplings:
  1. validator check 7 (each operation/result pair needs an owning vector);
  2. the route-count tests;
  3. `TestSchemaLayouts` and `TestStorageShapesMatchSchemas` (store schemas mirror the Go record shapes);
  4. the `storage/meta` format anchor.

  Each WP now publishes the schemas of its own surface in the same commit as its code.
- **Sanctioned out-of-map edit:** `internal/wake/testdata/tool-schema-bundles.json` (the bundle refresh).

## Subtasks & Detailed Guidance

### Subtask T001 – Widen existing work requests

**Purpose.** Widen the request shapes of the two existing work operations whose result codes do not change (P2, NFR-001).

**Steps.**
1. `docs/design/slice-1-contracts/schemas/http/work.cancel.request.schema.json`:
   - make `force` an optional boolean (it is `"const": true` today);
   - add an optional `reason`, a string of 1 to 2000 characters;
   - keep `additionalProperties: false`.

   The `work.cancel` **response** schemas belong to WP04, because the new `unchanged` result needs its owning vector.
2. `docs/design/slice-1-contracts/schemas/http/work.finish.request.schema.json`: extend the outcome enum to `["completed","failed","cancelled"]`.
3. Do not create the `work.defer` or `capacity.*` schemas. WP05 and WP07 publish them with their code. In this repository, contract validator check 7 needs an owning vector for every operation/result pair, and the route-count tests compare the published operations with the routes in code. A new operation cannot be published green without its code.

### Subtask T002 – Message relation

**Purpose.** Publish `relates_to` on `message.send` and on the message views.

**Steps.**
1. `docs/design/slice-1-contracts/schemas/http/message.send.request.schema.json`: add an optional `relates_to: {request: <message id>}`, with `additionalProperties: false` inside it. Reference the existing message-ID definition. The rule "only for kinds question, progress or blocker" goes in `surfaces.md`; the server enforces it (WP03).
2. In `common.schema.json`, add `relates_to` as an optional member to the message view and message header definitions, so readers see which request a message relates to.

### Subtask T003 – Shared definitions

**Purpose.** Widen the shared `$defs` that several surfaces reference.

**Steps.**
1. `docs/design/slice-1-contracts/schemas/common.schema.json`:
   - `$defs.expiry`: add an optional `stall_inactive_seconds`, an integer from 1 to 31536000. Do **not** add it to `required`; an omitted value means 3600 (PP-2).
   - `$defs.alert`: extend the rule enum with `inactive` and `assignee_gone`. Make the same change in `docs/design/slice-1-contracts/schemas/events/alert.schema.json`.
   - `$defs.obligation_view`: add the optional members `cancellation {requested_by, requested_at, reason?}`, `last_defer {at}` and `stall {rule, since}`, each with `additionalProperties: false`. `stall.rule` has the enum `not_begun`, `inactive`, `delivery_stalled`, `handover_uncertain` and `assignee_gone`.
   - `$defs.refusal_data`: if `reason` is an enum, add `cancel_not_requested`.
2. Do **not** add a `capacity_proposal` definition (WP07) or touch `schemas/store/**` (WP02: the store schemas are pinned to the Go record shapes and the format anchor).
3. **No reserialization.** Edit the JSON so that every unchanged line stays byte-identical, including the existing `\u2028`/`\u2029` escapes and the literal characters in patterns. `git diff` must show only the added members.

### Subtask T004 – surfaces.md and the slice 3 freeze row

**Purpose.** Document all of slice 3 normatively once, and open the freeze row the later WPs extend.

**Steps.**
1. In `docs/design/slice-1-contracts/surfaces.md`, write the slice 3 normative text for every surface in `contracts/work-lifecycle.md`, including the parts later WPs implement:
   - cooperative cancel (O5) and its authority (the requesting session while current, or the project's current lead; a delegated `assign` grant alone is not enough);
   - the cancellation `question` notice; deferred pending cancel (PP-4); `unchanged` on repeat; the `cancelled` finish guard;
   - `work defer` (D5);
   - `relates_to`: kinds, parties, the successor lead, uniform `not_found`, and the `to` rule;
   - capacity proposals (advisory);
   - the stall rules `inactive` and `assignee_gone` (PP-3/PP-8);
   - the store-format note (WP02 corrects it to format 3 widened in place, per the 2026-12-12 amendment).

   Mark each operation not yet implemented with "(implemented in this mission's later work packages)" only if the document already has a convention for that. Otherwise write it plainly; all of it lands in one PR.
2. In `docs/design/slice-1-contracts/freeze.md`, add row **D83** (2026-12-12, slice 3). It names only the schemas changed in this WP and states that later slice 3 WPs append their schemas to this same row. Regenerate the pins with `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`. Never hand-edit hashes.

### Subtask T005 – MCP bundles, then validate

**Purpose.** The shared-definition changes flow into the advertised MCP tool bundles. Keep them pinned.

**Steps.**
1. `internal/wake` pins every tool's schema bundle in `internal/wake/testdata/tool-schema-bundles.json` (`TestToolSchemaBundles`), and the definition count in `TestToolSchemaDefinitionsMatchContracts` (63). Refresh the bundle file with the package's own regeneration mechanism; if it has none, regenerate it from the code path the test compares against, never by hand. The definition count stays 63, because this WP adds no definition. This is a sanctioned out-of-map edit: WP08 owns `internal/wake/testdata/**`.
2. Check that no existing vector is now contradicted. `work-cancel-begun` still sends `force` and expects today's refusal for non-forced begun work; that stays until WP04. If any vector fails schema validation, stop and report it.
3. Run `go run ./cmd/contract-test validate docs/design/slice-1-contracts`, `go test -count=1 ./internal/contracttest/gates ./internal/wake ./internal/contract/...` and the storage shape tests (`go test -count=1 ./internal/storage/...`). All must pass.

## Test Strategy

No Go test. The checks are `contract-test validate`, `./internal/contracttest/gates`, `./internal/wake` and `./internal/storage/...`.

## Risks & Mitigations

- **JSON reserialization churn:** edit in place, and check that `git diff` shows only additions.
- **Freeze pins:** use the gate's update flag only.
- **Field-name drift:** later WPs bind to these names.

## Review Guidance

- The widened members match `contracts/work-lifecycle.md`.
- `stall_inactive_seconds` is optional.
- The diff contains no reserialization churn.
- No new operation, no store schema and no `capacity_proposal`.
- D83 is open for later WPs, and the MCP bundles are regenerated, not hand-edited.

## Rules that apply to every work package in this mission

- **Read first:** `kitty-specs/slice-3-work-lifecycle-01M9MWX3/spec.md`, `plan.md` (the Implementation Concern Map, the test layers and the cross-mission store-format risk), `research.md`, `data-model.md` and `contracts/work-lifecycle.md`. The **"Post-plan review folds" section at the end of `research.md` overrides** any earlier decision it contradicts. The normative design is `docs/design/state-machines.md` (O1–O6, D1–D11 and serialisation) and `docs/design/target-design.md` (stall detection, roster, and the M5 kinds table). If code and a contract disagree, stop and report; do not silently pick one.
- **Language:** Go (`go.mod`: Go 1.27.4). Standard library only. No dependency is added, upgraded or removed (charter P12).
- **One lane, one chain.** All WPs run in order (WP01→…→WP08) in a single lane, so each WP builds on the previous one's merged code. Do not edit a later WP's files except through the sanctioned out-of-map edits named in your prompt.
- **No live host changes.** Never touch a live bus root, port, unit or session. Open no credential, token or account file. Never print the process environment. Tests use temporary directories and the contract fixture only.
- **Git hygiene:** commit in your lane worktree only. No `git stash`, `rebase`, `--force` or `push`. Stage files by name (`git add <path>`), never `git add -A`.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets (P11, NFR-003):** nothing you add may put a bearer, credential or secret into a result, projection, notice, alert or log.
- **Contract discipline (P2, P6, NFR-001):**
  - **Each WP publishes the schemas of its own surface in the same commit as its code** (orchestrator ruling, 2026-12-12). Validator check 7 needs an owning vector for every operation/result pair, the route-count tests compare the published operations with the code, and the store schemas mirror the Go shapes. So a schema published without its code is red.
  - Sanctioned out-of-map edits for every WP: appending your schemas to freeze row D83 in `freeze.md`, regenerating `internal/contracttest/gates/testdata/freeze-rows.txt` with `-update-freeze-rows`, and adding the definitions your own surface needs to `schemas/common.schema.json`.
  - Edit JSON in place: no reserialization churn. Unchanged lines stay byte-identical.
  - Use only catalogued result codes: no new codes.
  - Every new or changed behaviour has exactly one owning black-box vector, in this WP's own vectors file. Index that file in `docs/design/slice-1-contracts/contract-tests.md`, as the existing files are, and add its IDs to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` using the gate's own update mechanism. Both edits are sanctioned out-of-map edits for every WP.
  - Before relying on a new vectors file, check that the harness loads it (`go run ./cmd/contract-test run --cli <bin> --only <id> docs/design/slice-1-contracts`). If it does not, stop and report.
  - Clock-dependent vectors follow the pattern of the existing `work-not-begun-alert` vector in `vectors/work.json`.
- **Socket tests:** your sandbox cannot open loopback sockets. Write the vectors and HTTP tests, and run what you can (`go build`, `go vet`, unit tests that need no listener, `contract-test validate`). The orchestrator runs the socket-dependent suites (`internal/api`, the conformance run and `-tags contractclock`) outside the sandbox and returns any failures to you. Say in your hand-in which checks you could not run.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds the per-component budgets of non-test `.go` lines.
  - If your change takes a component past its budget, raise that one budget by exactly the measured delta, with a one-line reason naming this WP, in the same commit as the code.
  - `contract` (contract + core + embed) and `cli` are exact budgets: they must equal the measured count.
  - Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`.
  - WP02 owns `gates_test.go`. Every other WP may edit only the budget lines of components it grew, as a sanctioned out-of-map edit, and must say so in the commit message.
- **Test budget (lean posture, plan "Test layers"):**
  - Owning checks are vectors.
  - The whole mission adds **no new top-level Go `Test` function** (plan amendment, 2026-12-12, dropped the two migration tests). Extend an existing table only where a vector cannot reach the behaviour.
  - Every test or vector names the risk it guards.
- **Before handing in:**
  - `gofmt -l .` is empty.
  - `go build ./...`, `go vet ./...`, `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...`.
  - `go test -count=1` on the packages you touched, plus `./internal/buildgate` and `./internal/contracttest/gates`.
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts`.
- **Out-of-map edits:** stay inside `owned_files`. The only exceptions are the sanctioned ones named here and in your prompt. Anything else needs a one-line rationale in the commit message and a note via `spec-kitty agent tasks add-history <WP> --note "..."`.
- **Run no Spec Kitty command yourself if you are the Codex implementer.** The orchestrator runs every spec-kitty and git-lifecycle command.

## Branch Strategy

- **Strategy**: Planning artifacts were generated on `kitty/mission-slice-3-work-lifecycle-01M9MWX3`; completed changes merge into `feat/slice-3-work-lifecycle`.
- **Planning base branch**: feat/slice-3-work-lifecycle
- **Merge target branch**: feat/slice-3-work-lifecycle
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
spec-kitty agent action implement WP01 --agent codex --mission slice-3-work-lifecycle-01M9MWX3
```
