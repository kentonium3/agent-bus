---
work_package_id: WP03
title: Store format 5, the `away` state and its consumers (IC-01)
dependencies: [WP01, WP02]
requirement_refs:
- FR-001
- FR-009
- NFR-004
- SC-002
planning_base_branch: feat/seat-lifecycle-resume
merge_target_branch: feat/seat-lifecycle-resume
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-resume. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-resume unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-resume-01MAD34E
base_commit: 5e67d8680dfe19c2a05b54801cd6297d6b56c666
created_at: '2026-12-22T01:59:05.050076+00:00'
subtasks: [T012, T013, T014, T015]
phase: Phase 2 — Foundation (mission C waits on WP03)
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/storage/
create_intent: [internal/storage/migrate/step5.go, internal/storage/migrate/step5_test.go]
execution_mode: code_change
model: ''
owned_files: [internal/storage/format.go, internal/storage/migrate/**, internal/membership/shapes.go, internal/membership/api.go, internal/membership/summary.go, internal/core/types.go, internal/status/page.go, internal/status/wake.go, internal/status/types.go, internal/cli/client.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 – Store format 5, the `away` state and its consumers (IC-01)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP03 --note "..."` (stored in the status event log).

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log.]*

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `` `<div>` ``, `` `<script>` ``
Use language identifiers in code blocks: ````go`,````bash`

---

## Delivery posture (quoted verbatim from postures/lean-delivery@1.md)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

The source posture has no digest line; this recorded line is copied verbatim from the style template:

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objectives & Success Criteria

Done when:

- [ ] `storage.CurrentFormat = 5` with exactly one new adjacent step, 4 → 5, named `format-5` (NFR-004, AD-6).
- [ ] Every format-4 `retired` session becomes `retirement {cause: "deliberate", ...}`; `away_episode` is never null (A-5, AD-12).
- [ ] Runtime, migration-target and documented shapes agree for every changed family (K-1, K-2).
- [ ] The pre-upgrade snapshot reopens under a format-4 reader with outstanding work intact (NFR-004, contract-standard.md:700-705).
- [ ] Every session-state counter, enum and allowlist in the owned consumers accepts `away` without widening live authority (FR-001, FR-009; K-12). This gives SC-002 its foundation: the same record carries a session through away, gone and resume.

**The format-5 record (what mission C builds format 6 on).** Mission C (`seat-entry-point-01MACZKV`) builds store format 6 on this step, and its `resumeSeat` reads these fields. A `membership/sessions` record at format 5:

```text
schema_version, id, revision, generation, created_at, updated_at, last_change   (RecordMeta, unchanged)
agent, conversation_ref, project, role                                         (unchanged)
state          idle | working | away | gone | left | retired                   (widened: away)
presence       idle | working                                                  (unchanged)
restriction    "none"                                                          (unchanged)
lease_deadline time                                                            (unchanged)
retire_deadline time | null     meaning changed: for a lapse ending in gone at the hold's end,
                                held_until + retirement_seconds; a confirmed stop keeps today's rule
incarnation    integer >= 1     bumped only by a session join (A-4), never by an ordinary-call return
seat           slug | null                                                     (unchanged)
wake           optional object                                                 (unchanged)
away_since     time | null      new; the lapsed lease deadline; cleared on any exit from away
away_episode   integer >= 0     new; never null; incremented at each lapse; 0 after migration
retirement     null | {cause: "rule" | "deliberate", at: time}
                                new; set when retiring (rule: at = retire_deadline); cleared by a resume
returned_at    time | null      new; set on every in-place return (D-2); the inactivity baseline; null after migration
```

`held_until` is derived (`away_since + AwayHold`) and never stored. The other format-5 changes are shape-only: `manager/alerts` admits rule `session_away` with its session subject; `manager/commitments` `pause.source` admits `away`; the alert event embedded in `messaging/messages` admits `session_away`. The membership deadline index gains keys `[unix_ms, "away_hold", sessionID]`; its key layout (`internal/storage/keylayout/keylayout.go:58`, `{PartUint64, PartString, PartString}`) already admits them. Member names and required-ness follow WP01's published schemas exactly; read WP01's hand-in.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments A-1..A-6.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-resume-01MAD34E/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Precedence when artifacts disagree: A-n, then research.md R-17, then R-16, then R-14, then the rest.
- Implementation uses Go 1.27.4 and the existing modules. One explicit migration with no dual reader (P15) and no transitional code (P16): the `retirement` field replaces inference from `last_change`, and after the step nothing reads `last_change` for a cause.
- **Rulings that touch this WP:**
  - A-5: every format-4 `retired` row maps to `{deliberate, at: retire_deadline if present and parseable, else the record's last change time}`. No timestamp is evidence of cause; a row whose `last_change` says `{by: rule, name: retirement}` is still `deliberate`. This supersedes R-2's and R-14 #16's rule-backfill wording.
  - A-4: the record's `incarnation` rule (data-model.md) is documented here; WP08 implements it.
  - A-6: `retirement.cause` is what makes a refusal `session_retired`; WP08 reads it.
- **Mission C** (`seat-entry-point-01MACZKV`) builds format 6 on this step: its step registers `From: 5` and widens your frozen format-5 family set. Keep `format5` a named package-level value in `internal/storage/migrate/frozen.go` beside `format4`, and do not fold format-5 changes into earlier formats. Do not edit `internal/membership/seat_join.go` or `seat_start.go`, which are mission C's.
- **Directive 6:** the bus decides; this WP only stores the state the bus decides with. No consumer infers anything from `away`.
- **Other owners:** WP04 writes `away` and the new fields (`expiry.go`, `sessions.go`, `windows.go`); WP05 the roster; WP06 the alert; WP07 the commitment pause. This WP declares shapes and types and makes readers tolerate the new values.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP03 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- **Expected out-of-map edit (tasks.md):** the counter projection in `internal/api/wire.go:47-49` (WP07). Note: it is a struct conversion, `status.SessionCounts(summary)`, which compiles unchanged if `membership.Summary` and `status.SessionCounts` gain `Away` at the same position. Make the edit only if needed.
- **Further out-of-map edits found at prompt generation** (record each one you make):
  - live runtime shapes that `TestFrozenCurrentFormatMatchesLiveFamilies` (`internal/storage/migrate/families_test.go:22`) requires to equal the frozen format-5 shapes: `internal/manager/alerts.go:20-22` (WP06; rule enum and subject), `internal/manager/commitments.go:95` (WP07; `pause.source`), `internal/messaging/messages.go:55-56` (WP06; embedded alert rule). Change only the shape declarations, not behaviour.
  - format pins raised with the current format, as mission A's 90bd31d7 did: `internal/contracttest/run/testdata/stubtarget/store.go:44` (WP02), `internal/storage/evidence_test.go:37`, `:45`, `internal/storage/families_test.go:54`, `internal/storage/reopen_test.go:232`, `internal/install/machine_apply_test.go:91`, slice-6 vectors that pin `store_format`/`target_format`/`format` 4 (`git grep -l -E '"(store_format|target_format|format)": ?4\b' docs/design/slice-6-contracts`), and the storage size cap in `internal/buildgate/gates_test.go:33` (record the measured value).
  - `docs/design/slice-1-contracts/schemas/store/storage-meta.schema.json:57-59` (WP01 owns the file): this WP raises `format_version.const` to 5 together with `CurrentFormat` (tasks.md D-1).
- gofmt before every push: `gofmt -l .` must print nothing.
- If a vector file named by a freeze row changes, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin.
- No bare issue references: write `agent-bus#231`, never `#231`.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-resume`.
- Merge target: `feat/seat-lifecycle-resume`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP03 --agent codex --mission seat-lifecycle-resume-01MAD34E
```

## Subtasks & Detailed Guidance

### Subtask T012 – Format 5 constant; session record fields; runtime shapes and views

**Purpose**

Declare format 5 and the record, runtime and view shapes that every later WP writes (K-1, K-2; data-model.md "Session record").

**Steps**

1. `internal/storage/format.go:11`: `const CurrentFormat = 5`, in the same commit as the step (T013), so `migrate.Validate()` (`internal/storage/migrate/step.go:139-155`) never sees a broken chain.
2. `internal/membership/api.go:178-192` `sessionRecord`: add, matching WP01's store schema:
   - `AwaySince *string json:"away_since"`;
   - `AwayEpisode uint64 json:"away_episode"`;
   - `Retirement *sessionRetirement json:"retirement"`, with `sessionRetirement{Cause string json:"cause"; At string json:"at"}`;
   - `ReturnedAt *string json:"returned_at"` (tasks.md D-2; WP04 writes it, WP05 reads it).
   Use no `omitempty` if WP01 made the members required-nullable (recommended there); otherwise follow WP01.
3. `internal/membership/shapes.go:127-131` live `membership/sessions` shape: add `away` to the state enum (`strEnum("idle", "working", "away", "gone", "left", "retired")`) and the four members with the same required-ness. `retirement` is a closed object with `cause` in `{"rule", "deliberate"}` and `at` a timestamp.
4. `internal/core/types.go:5-18` `SessionView`: add `Away *AwayView json:"away,omitempty"` with `AwayView{Since string json:"since"; HeldUntil string json:"held_until"}` (data-model.md "Views and readers"). Recommended type name `AwayView`. WP04 populates it in `sessionView` (`internal/membership/sessions.go:155-170`), because `held_until` needs `AwayHold` from `windows.go`, which WP04 creates. Do not create `windows.go` here.
5. `live()` and `departed()` (`internal/membership/sessions.go:17-18`, WP04's file) stay as they are: `away` is neither. Do not edit them.

**Files**

- `internal/storage/format.go`, `internal/membership/api.go`, `internal/membership/shapes.go`, `internal/core/types.go`.

**Validation**

- [ ] The live sessions shape accepts a format-5 row in each of the six states and refuses a null `away_episode`.
- [ ] `retirement.cause` outside `{rule, deliberate}` is `record_corrupt`.
- [ ] `SessionView` marshals no `away` member when it is nil.
- [ ] `migrate.Validate()` passes with `CurrentFormat = 5`.

**Edge cases / notes**

- `retire_deadline` keeps its type; only its meaning changes, and WP04 writes the new value.
- A persisted meaning change needs the migration even where a JSON type is unchanged (mission A T012 note).

### Subtask T013 – The 4 → 5 migration step with the A-5 mapping; frozen shapes; format-4 snapshot

**Purpose**

Implement the offline, idempotent 4 → 5 transform and freeze every changed shape (AD-6, AD-12, A-5; K-2).

**Steps**

1. Create `internal/storage/migrate/step5.go`, following `step4.go:11-73`:
   - `func init()` registers `Step{From: 4, To: 5, Name: "format-5", Apply: applyFormat5}`.
   - `applyFormat5` opens `tx.MigrationBucket("membership")`, scans the `sessions` family keys first (as `step4.go:30-36`), then decodes each row with the frozen format-4 sessions shape.
2. Mapping per data-model.md "Migration 4 → 5":
   - every row: add `away_since: null`, `away_episode: 0`, `returned_at: null`;
   - `idle`, `working`, `gone`, `left`: `retirement: null`; a `gone` row keeps its `retire_deadline`, stalls and alerts unchanged;
   - `retired`: `retirement: {cause: "deliberate", at: <retire_deadline if non-null and parseable, else updated_at>}`.
   The record's last change time is `RecordMeta.UpdatedAt` (`internal/storage/api.go:34-42`); `last_change` itself carries no timestamp. This reading is an inference: name it in the hand-in.
3. Canonicalise (`contract.Canonical`), decode against the frozen format-5 sessions shape before writing, and write the validated bytes directly with `bucket.Put` so revision, generation, timestamps and `last_change` are preserved (`step4.go:56-70`). Undecodable input refuses `record_corrupt` with `{"bucket": "membership", "family": "sessions"}` and leaves the store unchanged.
4. `internal/storage/migrate/frozen.go`: define `format5 = widen(format4, format5Changes)` and append it to `frozenFamilies` (`:29`). `format5Changes` holds:
   - `membership/sessions`: `change(<format-4 sessions shape>, req("state", enum(... "away" ...)), <away_since>, <away_episode>, <retirement>, <returned_at>)`;
   - `manager/alerts`: rule enum plus `session_away` and WP01's session-subject members (today `:176` and the lifecycle widening at `:360`);
   - `manager/commitments`: `pause.source` `enum("operator", "away")` (`:394`);
   - `messaging/messages`: the embedded alert rule enum plus `session_away` and its subject members (`:357-359`).
5. Make the live shapes match (out-of-map, Context) so `TestFrozenCurrentFormatMatchesLiveFamilies` passes.
6. The pre-upgrade snapshot is taken by the existing orchestration (`migrate.go`); confirm the result reports source format 4 and that `ReadManifest` accepts it.

**Files**

- `internal/storage/migrate/step5.go` (new), `internal/storage/migrate/frozen.go`; out-of-map live shape declarations.

**Validation**

- [ ] Only `membership/sessions` rows change bytes; every other family keeps its bytes.
- [ ] A format-4 rule-retired row with a valid recent deadline becomes `deliberate` with `at` = that deadline (A-5).
- [ ] A retired row with a null deadline takes `at` from `updated_at`.
- [ ] Target decoding succeeds before commit; corruption aborts the step.

**Edge cases / notes**

- A gone session removed before its retire deadline gets `at` later than the removal. It is harmless (deliberate never resumes); note it as a known limitation.
- Do not read `last_change` to choose a cause (A-5). Do not add a dual reader or a live-policy lookup.

### Subtask T014 – State consumers accept `away`: summary, status, CLI client counters

**Purpose**

Stop every enum, counter and allowlist from refusing or miscounting an away session (FR-009; K-12).

**Steps**

1. `internal/membership/summary.go:10`: `type Summary struct{ Idle, Working, Away, Gone, Left, Retired int }`, and add `case "away": summary.Away++` to the switch at `:19-32`. Today an unknown state returns `errors.New("unknown session state")` (`:31`); an away row would break every status read.
2. `internal/status/types.go:10-16` `SessionCounts`: add `Away int json:"away"` between `Working` and `Gone`, matching `Summary`'s order so `status.SessionCounts(summary)` (`internal/api/wire.go:47-49`) still converts.
3. `internal/status/page.go:43-44`: the Sessions table gains an `Away` column in the same position.
4. `internal/cli/client.go:388-391`: the `controller.status` `sessions` object requires `away` (`contract.RequiredMember("away", integer)`), matching WP01's slice-5 schema.
5. `internal/status/wake.go:109-119`: the `include_departed` filter hides only `left` and `retired`, so an away session already shows. No logic change is expected; if WP01's wake schema added an away detail to the status item, project it here from `core.WakeSession`.
6. `EndedSessions` (`summary.go:41-51`) uses `departed()`: an away session is not ended, so retention keeps its observations and receipts. Leave it.

**Files**

- `internal/membership/summary.go`, `internal/status/types.go`, `internal/status/page.go`, `internal/status/wake.go`, `internal/cli/client.go`.

**Validation**

- [ ] `Summary` counts an away row and errors on a truly unknown state.
- [ ] `controller.status` JSON carries `sessions.away` and the CLI accepts it.
- [ ] The status page shows the Away column.
- [ ] Wake status lists an away session without `include_departed`.

**Edge cases / notes**

- Do not count away as live anywhere: it holds no live authority (FR-001).
- `internal/api/observe.go:53-54` (rule log allowlist) is not this WP's; WP04 adds `away_hold` when it first logs it.

### Subtask T015 – Migration Go tests: migrate, strict reopen, rollback rehearsal with the format-4 reader

**Purpose**

Prove the step is lossless, strict and reversible before any later WP writes `away` (NFR-004; quickstart row 20).

**Steps**

1. Create `internal/storage/migrate/step5_test.go` in the style of `step4_test.go`. Build a format-4 fixture with `fixtureWithFamilies(t, frozenFamilies[4], ...)` (`migrate_test.go:40`) and `rewriteFormat(t, root, 4)` (`step2_test.go:29`). Seed `seedPending` (`migrate_test.go:258`) for an outstanding delivery and open obligation, and session rows in `idle`, `working`, `gone` (with `retire_deadline`), `left`, `retired` by rule (set `tx.Change(storage.Change{By: "rule", Name: "retirement"})` before the write, as `internal/membership/expiry.go:43-47` does, with a recent valid `retire_deadline`), and `retired` with a null `retire_deadline`.
2. Risk: a session row loses data or the A-5 legacy row resumes. Migrate with `Migrate(root, storage.CurrentFormat, dest)`; assert `FromVersion 4`, `ToVersion 5`, one step `format-5`; assert each row's mapping, both retired rows `deliberate`, `away_episode: 0` everywhere, and every non-session byte unchanged.
3. Risk: the upgraded store fails strict reopen. `storage.Open(root, Families(), storage.Options{ReadOnly: true})`, then read `Summary` through the membership service or the stopped store.
4. Risk: the step cannot be rerun or rolled back. Rerun is a no-op (no steps, no snapshot, identical bytes). Copy the pre-upgrade snapshot back (`copySnapshot`, `migrate_test.go:297`), assert format 4 and strict reopen with a format-4 reader. As `strictFormat3Reader` does (`step4_test.go:82-86`), the frozen format-4 registry stands in for the format-4 binary; the real pinned 218db550 binary is exercised by WP02's K-2 vector. Assert the outstanding delivery and obligation bytes are unchanged.
5. Risk: a corrupt session row half-migrates. A malformed sessions row refuses `record_corrupt` with the store and format unchanged (`step4_test.go:169-189` pattern).
6. Update existing tests that pin the format or the step count (`TestFrozenReaderMigratesPinnedFormat1Store`, `frozen_test.go:27`, already uses `CurrentFormat`; `families_test.go:131` key layouts).

**Files**

- `internal/storage/migrate/step5_test.go` (new), existing tests under `internal/storage/migrate/**`.

**Validation**

- [ ] Every test names the risk it guards in a comment.
- [ ] Rollback reopens as format 4 with outstanding work intact.
- [ ] `go test -count=1 ./internal/storage/...` passes.

**Edge cases / notes**

- One lifecycle test may hold the stages as table rows; do not duplicate what the K-2 vectors own (roster through the product, the real format-4 binary).

## Test Strategy

- Red-first Go tests: write `step5_test.go` and the `Summary` case before the step and the enum changes, and record the base failures (unknown state error; missing step) in the commit message.
- Vectors this WP makes pass, with their pending markers removed from the `contract-tests.md` index (recorded out-of-map edit; the marker is the trailing "Expected red until WP03." sentence, mission A's mechanism): WP02's K-2 migration vectors in `store-migrate.json` (the format-5 migration, the A-5 legacy row, the format-4 rollback rehearsal, the step arrays and journal counts), `store-reopen.json` `st-newer-format-3` (future format 6), slice 5 `migrate-report.json`, and the `away` counter assertions in slice 5 `status.json`. Where a vector's marker also names WP04 or later, delete only "WP03" from it.
- Vectorgate (contractclock candidate, the format-2 and format-4 secondaries from `.github/workflows/ci.yml`):

```bash
go build -tags contractclock -o "$TMPDIR/agent-bus" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMPDIR/agent-bus" --secondary-bin "$TMPDIR/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
```

  Pass WP02's format-4 flag as well. Repeat for `docs/design/slice-5-contracts`; run `docs/design/slice-4a-contracts` and the slice-6 package to catch format pins. The only product failures left must carry a marker for a later WP.
- Targeted: `go test -count=1 ./internal/storage/... ./internal/membership/... ./internal/status/... ./internal/cli/...`, plus the packages of every out-of-map edit; then one untagged `go test ./...`.

## Definition of Done

- [ ] Every listed subtask is complete and the Done when checks are backed by evidence.
- [ ] `CurrentFormat` is 5, the chain validates, and the frozen format-5 set equals the live families.
- [ ] Every out-of-map edit is recorded with `add-history`, including the live shape declarations and format pins.
- [ ] WP03's pending markers are removed and those vectors pass.
- [ ] `gofmt -l .` prints nothing; one untagged `go test ./...` passes.
- [ ] Hand-in states the final format-5 record for mission C, the `updated_at` inference for A-5, and the exact review subject.

## Risks

- Mission C builds format 6 on this step; renaming or reshaping `format5` later breaks its chain.
- A live shape left behind its frozen shape fails strict reopen after migration.
- The format raise touches pins across slices and tests; a missed pin fails CI on one platform only.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Reviewer: Fable 5.2 at the lead's assigned effort, or Opus 5.5 if Fable is unavailable. Never the implementing model (Codex `gpt-6.2-astra`). The review record names the reviewing model and its effort.

- Check the requirement evidence and exact owned-file boundary against tasks.md, and that each out-of-map edit is recorded.
- **Every format-4 `retired` row becomes `deliberate` (A-5):** inspect the migrated bytes of a rule-retired row with a recent valid deadline; no timestamp or `last_change` is read as cause.
- **`away_episode` is never null:** in the store schema, the live shape, the frozen format-5 shape and every migrated row.
- **Runtime, migration-target and documented shapes agree:** `TestFrozenCurrentFormatMatchesLiveFamilies` passes, and the Go shapes match WP01's `membership-sessions`, `manager-alerts`, `manager-commitments` and `events/alert` schemas member for member.
- **The pre-upgrade snapshot reopens under a format-4 reader with outstanding work intact:** the Go rehearsal and WP02's pinned-binary vector both pass.
- Check `format5` is a named value mission C can widen, and that `seat_join.go` and `seat_start.go` are untouched.
- Apply the two-round cap.

Delivery posture for this reviewer brief (quoted verbatim, rule 5):

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.
