---
work_package_id: "WP02"
title: "Store widening in place and policy foundation (IC-01)"
dependencies:
- "WP01"
requirement_refs:
- "NFR-006"
- "NFR-002"
- "C-002"
planning_base_branch: "feat/slice-3-work-lifecycle"
merge_target_branch: "feat/slice-3-work-lifecycle"
branch_strategy: "Planning artifacts for this mission were generated on feat/slice-3-work-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-work-lifecycle unless the human explicitly redirects the landing branch."
subtasks:
- "T006"
- "T007"
- "T008"
- "T009"
- "T010"
- "T038"
phase: "Phase 2 - Foundation"
history:
- at: "2026-12-12T11:00:00Z"
  actor: system
  action: "Prompt generated via /spec-kitty.tasks"
agent_profile: "implementer-ivan"
authoritative_surface: "internal/storage/"
create_intent:
- "docs/design/slice-1-contracts/schemas/store/messaging-capacity.schema.json"
execution_mode: "code_change"
model: ""
owned_files:
- "docs/design/slice-1-contracts/schemas/store/**"
- "internal/storage/format.go"
- "internal/storage/migrate/**"
- "internal/core/**"
- "internal/governance/**"
- "internal/messaging/api.go"
- "internal/manager/alerts.go"
- "docs/design/slice-1-contracts/vectors/store-migrate.json"
- "docs/design/slice-1-contracts/vectors/store-reopen.json"
- "internal/buildgate/gates_test.go"
role: "implementer"
tags: []
task_type: "implement"
tracker_refs: []
---
# Work Package Prompt: WP02 – Store widening in place and policy foundation (IC-01)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP02 --note "..."` (stored in the status event log).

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

Widen the current format-3 store shapes in place with every slice 3 member and the capacity family (plan amendment, 2026-12-12), define absent-member defaults, and add the policy threshold and rule constants.

Done when:
- `CurrentFormat` is still 3;
- every new member is optional and accepted by the strict store;
- the existing reopen and migration vectors pass unchanged;
- an omitted `stall_inactive_seconds` resolves to 3600 with unchanged digests;
- the full CI mirror, including slices 5 and 6 and the e2e rehearsals, is green.

## Context & Constraints

- The plan amendment at the end of `plan.md` overrides research R-01 and PP-1.
- **Cross-mission (lead, 2026-12-12):** worker B widens format 3 in place for program messaging. Keep your members disjoint from B's, and widen the current shapes, never a copy.
- **Sanctioned out-of-map edits:**
  - `messages.go`, `deliveries.go`: shape and enum lines only;
  - `internal/storage/families.go` and `keylayout`: capacity family registration;
  - `internal/status/controller.go`: the capacity status entry;
  - the slice-5 status schemas, vectors and freeze gates, as in T038.

## Subtasks & Detailed Guidance

### Subtask T006 – Widen the format-3 shapes in place

**Purpose.** Persist slice 3 state legally under strict records, **without a format step**. This follows the plan amendment of 2026-12-12 (lead ruling, end of `plan.md`), which overrides research R-01.

**Steps.**
1. `internal/storage/format.go`: `CurrentFormat` **stays 3**. Add no migration step; there is no `step4.go`.
2. Add the slice 3 members as **optional** members of the current format-3 shapes, wherever those shapes are defined today. Follow how worker B's program-messaging work widens format 3 in place, if it is visible on this branch; otherwise follow how `pending_since` became optional. The members are:
   - obligations: `cancel_requested_by`, `cancel_requested_at`, `cancel_reason`;
   - deliveries: `last_activity_at`, `episode_seq`, `last_defer`;
   - messages: `relates_to`;
   - alert rule enum: `inactive`, `assignee_gone`;
   - governance expiry: `stall_inactive_seconds`.
3. Add the new family `messaging/capacity`, with members per `data-model.md`. Register its key layout and its `controller.status` entry (read `statusRead`; WP07 switches it to `capacity.read`).
4. **Keep everything disjoint from worker B's members** (program `role_filter`, program deliveries). Add nothing to a shape B is widening except your own members, so the two in-place widenings merge cleanly.
5. If the frozen historical shapes in `internal/storage/migrate/frozen.go` describe format 3 and must accept the new members for the existing migration tests to pass, widen format 3 there in place too (no new format). Explain why in the hand-in.

### Subtask T007 – Absent members on existing records (PP-1 known limitation)

**Purpose.** Records written before slice 3 must keep working (plan amendment, 2026-12-12).

**Steps.**
1. A delivery without `episode_seq` reads as 1 wherever code reads it. Give it one accessor, so WP03–WP06 never see 0.
2. A leased delivery without `last_activity_at` has no inactive deadline until its next begin or related progress. That is the PP-1 known limitation, ruled by the lead; there is no startup backfill. Write one line in `surfaces.md`'s stall text saying so.
3. New deliveries get `episode_seq: 1` when created by assignment.

### Subtask T008 – Go record shapes accept the new members

**Purpose.** Records written by later WPs must round-trip.

**Steps.**
1. `internal/messaging/api.go`: add the new optional fields, with exact json names, to `obligationRecord` and `deliveryRecord`. `last_defer` is a small struct `{At, By}`. Add `RelatesTo` to the message record.
2. Add the same members as optional to the messaging store shapes (`messages.go`, `deliveries.go`), and the two rules to the persisted alert enums (`messages.go`, `internal/manager/alerts.go`). These are sanctioned out-of-map edits, limited to shape and enum lines.
3. Add no behaviour.

### Subtask T009 – Expiry key, default helper and rule constants

**Purpose.** Give WP05 and WP06 the threshold and the rule names (PP-2).

**Steps.**
1. `internal/core/types.go`:
   - add `StallInactiveSeconds` to `Expiry`, with json `stall_inactive_seconds,omitempty`;
   - add `InactiveSeconds(e Expiry, found bool) int`, returning 3600 when the policy is absent or the member is omitted or zero;
   - leave `ExpirySeconds` unchanged.
2. `internal/core/due.go`: add `RuleInactive` and `RuleAssigneeGone`, and extend `ruleOrder` if it exists.
3. Governance: the expiry shape accepts an optional `stall_inactive_seconds` (1–31536000). Decode and expose it. **An omitted member must not change an existing policy digest:** prove it with one row in an existing governance digest test table.

### Subtask T010 – Prove the in-place widening

**Purpose.** NFR-006 under the amendment.

**Steps.**
1. **No new top-level Go test and no migration vector.** The existing store-reopen and migration vectors already prove that format-3 records without the new members stay valid; they must stay green and **unchanged**. If one needs changing, explain why it is not a format change.
2. Extend one existing round-trip table, if any exists for messaging or storage shapes, with one row: a delivery and an obligation carrying every new member round-trip. Name the risk it guards ("a slice 3 member is rejected by the strict store").
3. The cross-binary upgrade check (a store written by `main` reopening with open work intact) is run by the orchestrator, not by you.
4. Raise the size budgets of components you grew by exactly the measured delta.

### Subtask T038 – Store schemas, widened in place

**Purpose.** The store schemas mirror the Go record shapes. Widen them in the same commit.

**Steps.**
1. Under `docs/design/slice-1-contracts/schemas/store/`, add the optional members listed in T006 to `messaging-obligations`, `messaging-deliveries`, `messaging-messages`, `manager-alerts` and the governance expiry shape. Add a new `messaging-capacity` schema.
2. `storage-meta` keeps `format_version` const 3; **do not change it**.
3. Edit in place, with no reserialization churn.
4. Register the capacity family in the slice-5 `controller.status` schemas, and in any slice-5 vector or fixture that lists every family. If the slice-5 frozen-contract gates (`frozen_fields_test.go`, `slice4b-contract-pins.txt`) reject that insertion, add the narrowest allowed-change rule citing D83, and regenerate the pins through the gate's own update mechanism. These are sanctioned out-of-map edits.
5. Append every changed schema to freeze row D83 and regenerate the pins. In the same edit, replace the stale D83 sentence "No new operations, store schemas, vectors or Go code in WP01." with an accurate per-WP note (WP01 review F3).
6. `surfaces.md`: WP01 wrote that slice 3 moves the store to format 4. Correct it: the store stays at format 3, widened in place, with older binaries refusing such a store with `record_corrupt`, citing the 2026-12-12 amendment. Also change "Format 3 requires a positive identity_epoch" to "Format 3 and later require ..." (WP01 review F6) only if that sentence still makes sense; otherwise leave it.

## Test Strategy

No new top-level Go test. The existing reopen and migration vectors own compatibility, plus one round-trip table row. The orchestrator runs the cross-binary check.

## Risks & Mitigations

- **A format step slips in:** `CurrentFormat` must stay 3, and `storage-meta` stays const 3.
- **Merge conflict with worker B:** keep the edits disjoint.
- **Digest churn:** omitted members leave digests unchanged.

## Review Guidance

- No format bump and no migration step.
- Every member is optional and disjoint from B's.
- Absent `episode_seq` reads as 1.
- PP-1 is documented as a known limitation.
- Existing reopen and migration vectors are unchanged.
- The CI mirror for slices 1, 4a, 5 and 6, plus the e2e rehearsals, is green.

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

- **Record a progress note**: `spec-kitty agent tasks add-history WP02 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP02 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP02 --agent codex --mission slice-3-work-lifecycle-01M9MWX3
```
