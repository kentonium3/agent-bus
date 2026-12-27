---
work_package_id: WP02
title: Store format 9 (IC-02)
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-010
- NFR-003
- SC-005
- FR-012
planning_base_branch: feat/agent-names-seat-limits
merge_target_branch: feat/agent-names-seat-limits
branch_strategy: Planning artifacts for this mission were generated on feat/agent-names-seat-limits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/agent-names-seat-limits unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-agent-names-seat-limits-01MAV0GT
base_commit: 634b656adce6a5d8a5453b0302344690cc39df89
created_at: '2026-12-27T08:26:57.310707+00:00'
subtasks:
- T011
- T012
- T013
- T014
- T015
- T016
- T017
phase: Phase 2 - Foundations
agent: claude
history:
- at: '2026-12-27T07:00:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/storage/
create_intent:
- internal/storage/migrate/step9.go
- internal/storage/migrate/step9_test.go
- docs/design/slice-1-contracts/schemas/store/membership-seat_numbers.schema.json
- docs/design/slice-1-contracts/schemas/store/membership-join_seats.schema.json
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/storage/format.go
- internal/storage/keylayout/keylayout.go
- internal/storage/keylayout/keylayout_test.go
- internal/storage/migrate/step9.go
- internal/storage/migrate/step9_test.go
- internal/storage/migrate/frozen.go
- internal/storage/migrate/families_test.go
- internal/membership/shapes.go
- internal/membership/shapes_test.go
- internal/status/controller.go
- internal/status/controller_test.go
- internal/status/types_test.go
- docs/design/slice-1-contracts/schemas/store/membership-seat_numbers.schema.json
- docs/design/slice-1-contracts/schemas/store/membership-join_seats.schema.json
- docs/design/slice-1-contracts/schemas/store/storage-meta.schema.json
- docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.status.response.schema.json
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP02 - Store format 9 (IC-02)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

> The "Post-plan review round 1 folds" and "round 2 folds" sections at the end of `research.md` govern this prompt where they differ from research 3.3.

## Objective

Move the store from format 8 to 9. Add two additive families that WP05 writes: `membership/seat_numbers` (Record, keyed `(project, role)`, member `highest`) and `membership/join_seats` (Index, keyed by seat id, value `{"schema_version": 1}`). The offline step rewrites no row and seeds each known pair's counter from existing seat ids by suffix. `controller.status` lists both families.

Read first: `plan.md` D-2, D-3, "Restart and upgrade"; `research.md` 3.1-3.3 and both fold sections (3.3 r1: `Additive`, key layouts, strict reopen; 3.3 r2: `familyReads`, the status schemas, `families_test.go`); `data-model.md` E2 and E3; `contracts/contract-changes.md` C6a and C9.

Requirements: FR-002 (the storage side), FR-010, NFR-003.

## Context (anchors verified 2026-12-27 against the mission base)

- `storage.CurrentFormat = 8` at `internal/storage/format.go:11`.
- `step8.go:13-17` registers `Step{From: 7, To: 8, Name: "format-8"}`; `signalsFormat = widen(signalsSource, signalsChanges(signalsSource), signalsFamily())` at `step8.go:24`; `applySignalsFormat` rewrites no row (`step8.go:31-36`); `signalsFamily()` sets `Additive: true` (`step8.go:86`).
- `frozenFamilies` at `internal/storage/migrate/frozen.go:41` ends with `signalsFormat`.
- Registration refuses a family without a key layout (`internal/storage/families.go:108-110`); the membership layouts are at `internal/storage/keylayout/keylayout.go:51-59`.
- `membershipFamilies()` at `internal/membership/shapes.go:80-148`; `membership/deadlines` is the Index precedent (`versioned()`, line 145); `governance/roles` is the `(project, role)` Record precedent (`internal/governance/publish.go:126-127`).
- `familyReads` at `internal/status/controller.go:33` (membership rows at 50-56); `buildStatus` errors on a registered family missing from it (`controller.go:128-134`).
- `migrate/families_test.go:175` (not 174) maps `len(frozenFamilies)-1` to the signals list.
- `TestSchemaLayouts` (`keylayout_test.go:13-37`) requires a store schema file for every layout and the reverse; `TestStatusDataContract` uses the hard-coded family list `statusContractFamilies` (`status/types_test.go:125-135`).

## Branch Strategy

- Planning/base branch: `feat/agent-names-seat-limits`. Final merge target: `feat/agent-names-seat-limits`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP02 --agent <name> --mission agent-names-seat-limits-01MAV0GT`

## Subtask T011 - `step9_test.go`, written first

**Purpose**: pin lossless, idempotent, suffix seeding before the step exists.

**Schemas first (P2, analysis C1 fold):** before writing any Go code in this WP, write the store schemas of T014 and the `controller.status` schema edits of T015 step 2, then the tests, then the code.

**Steps**:
1. Read `step8_test.go` and `step7_test.go` for the fixture pattern (a format-8 store built in `t.TempDir()`, `Migrate(root, storage.CurrentFormat, snapshots)`, `assertFormat`).
2. `TestStep9` with a `// Risk:` comment naming NFR-003 and FR-010. The format-8 fixture holds:
   - published roles for (`example-proj`, `worker`), (`example-proj`, `lead`), (`example-a`, `b-c`) and (`example-a-b`, `c`);
   - seats `example-m-example-proj-worker-3`, `example-m-example-proj-worker-7` (retired), `example-proj-worker-example-m` (today's `seat add` default, no match), `example-m-example-proj-worker-03` (leading zero, no match), `m-example-a-b-c-4` (fits both hyphen pairs);
   - at least one row in every other family a format-8 store can hold.
3. Assert:
   - every row of every format-8 family is byte-identical after the step;
   - `seat_numbers` has `example-proj/worker` = 7, `example-a/b-c` = 4, `example-a-b/c` = 4, and no row for `example-proj/lead`;
   - `join_seats` has no rows;
   - the migrated store reopens strictly (`ValidateMigrationTarget`, then a strict open as `step8_test.go` does);
   - a second `Migrate` returns `unchanged` and changes nothing.
4. Run it on the WP base and record the failure (no step 9). That is the fail-first evidence.

## Subtask T012 - The two families and their layouts

**Steps**:
1. In `membershipFamilies()` (`shapes.go`), add:
   - `{Name: "membership/seat_numbers", Kind: storage.Record, Additive: true, Shape: storage.RecordShape(nil, RequiredMember("project", slugShape), RequiredMember("role", slugShape), RequiredMember("highest", positive))}`;
   - `{Name: "membership/join_seats", Kind: storage.Index, Additive: true, Shape: versioned()}`.
   Check `storage.Family` for the field name and that `Additive` is honoured for live families (the strict reopen accepts an absent additive family, `store.go:144`).
2. `keylayout.go`: `"seat_numbers": {PartString, PartString}` and `"join_seats": {PartString}` in the membership map. Add both to `TestRoundTrips` in `keylayout_test.go` (`"seat_numbers": "SS"`, `"join_seats": "S"`).
3. Update `shapes_test.go` only if it enumerates the families.

## Subtask T013 - `step9.go` and the frozen format

**Steps**:
1. `step9.go`, following `step8.go`: register `Step{From: 8, To: 9, Name: "format-9", Apply: applyNamesFormat}`; `namesSource = signalsFormat`; `namesFormat = widen(namesSource, nil, seatNumbersFamily(), joinSeatsFamily())`, with frozen copies of the two family declarations (the frozen package never imports membership).
2. `frozen.go`: append `namesFormat` to `frozenFamilies`, with a comment in the existing style ("The format after format 8 is namesFormat (step9.go, D135)").
3. `applyNamesFormat`:
   - Known pairs: every `(project, role)` on a seat record, plus every published role in `governance/roles`, read through `tx.MigrationBucket` (`migration.go:205-213`).
   - For each pair, scan every seat id. A match is an id ending in `-<P>-<R>-<n>` where `n` is positive decimal with no leading zero, and the prefix before it is a non-empty slug. Never parse the machine; match the suffix for each pair, so hyphens are safe. Over-seeding only skips numbers, which is allowed.
   - Write one `seat_numbers` row per pair that has a match, `highest = max n`, as a canonical record with the migration change stamp. Confirm how `PutRecord` and a direct `Put` stamp a row in a migration transaction (`records.go:81-100`; step7 writes validated bytes directly, `step7.go:60-97`) and use the same as step 7.
   - Write no `join_seats` row and rewrite no existing row.
   - Call `ValidateMigrationTarget(namesFormat)`.

## Subtask T014 - Current format 9 and the store schemas

**Steps**:
1. `format.go:11`: `CurrentFormat = 9`.
2. New `docs/design/slice-1-contracts/schemas/store/membership-seat_numbers.schema.json` (E2: record meta plus `project`, `role`, `highest` >= 1, closed) and `membership-join_seats.schema.json` (E3: `{"schema_version": {"const": 1}}`, closed, as `membership-deadlines.schema.json`). Copy the `$id` and title style of the neighbouring files.
3. `storage-meta.schema.json`: `format_version` `const` 8 -> 9 (line 58).
4. Vectors that read the format bind it to `current_format` (D33); WP01 owns the vectors. If `store-migrate.json`, `store-reopen.json` or slice-5 `migrate-report.json` need more than that, it shows at G1 and goes to the lead.

## Subtask T015 - `controller.status`

**Steps**:
1. `internal/status/controller.go` `familyReads`: add `"membership/join_seats": statusRead` and `"membership/seat_numbers": statusRead` in name order.
2. slice-5 `controller.status.response.schema.json` (http and cli): insert two `families.prefixItems` entries after `membership/join_intents`, in name order: `membership/join_seats` (index, read `controller.status`) then `membership/seat_numbers` (record, read `controller.status`), and set `minItems` from 36 to 38 (C6a).
3. `status/types_test.go` `statusContractFamilies`: add both names in order and their kinds.
4. Both schemas are slice-4b pinned. Regenerate `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` with the pins test's update flag. That file is owned by WP01 (approved before you start); the regeneration is a sanctioned out-of-map edit. Only the two status schema pins may move; anything else is a stop.
5. **Class M** (analysis A1 fold, 2026-12-27): add the class M rule to WP01's amendment script (`internal/contracttest/amendd135/`): in the slice-5 `controller.status` `families` arrays (30 arrays in 7 files), add the two rows `membership/join_seats` (index) and `membership/seat_numbers` (record) after `membership/join_intents`, and raise `membership/seats` and the new families' `records` where joins happened before the read. Run the script **from WP01's base, never in place** (analysis I4 fold): its `-check` mode regenerates classes A to M from the pre-mission vectors and must reproduce the committed vector diff exactly. It prints the class M count, and every byte that differs from WP01's result must be class M. Add a class M case to `TestAmendD135Classes`. Add the class M allowance to `frozen_fields_test.go` and the D135 class list in `freeze.md`, and regenerate any pin it moves. All of these are WP01's files, finished by then: they are sanctioned out-of-map edits, listed in your hand-off.

## Subtask T016 - The family matrix

**Steps**: in `migrate/families_test.go:175`, replace `len(frozenFamilies) - 1: signals` with explicit `8: signals` and `9: names`, where `names` is `signals` plus `{membership/join_seats "s" index, membership/seat_numbers "ss" record}` in sorted position (r2 finding 2). `TestFrozenCurrentFormatMatchesLiveFamilies` (line 22) then checks WP02's live and frozen declarations agree.

## Subtask T017 - Caps and gates

Raise `storage`, `status` and `membership` by their measured deltas (estimates: storage +65, status +2, membership +15), each in the commit with its code, with a `// agent-names-seat-limits-01MAV0GT WP02: measured +N (old -> new) for <reason>` note. WP04 and WP05 raise `membership` after you; touch only your three rows.

## Tests this WP owns

| Test | Risk it guards |
|---|---|
| `TestStep9` (new) | the upgrade loses or rewrites a row, seeds by parsing machine names, or is not repeatable (NFR-003, FR-010) |
| `TestFamilies` with explicit formats 8 and 9 | the matrix tests format 9 against the wrong list and skips 8 (r2 finding 2) |
| `TestStatusDataContract`, `controller_test.go` | `controller.status` fails on a format-9 store (r2 finding 2) |
| `TestSchemaLayouts`, `TestRoundTrips` | a family has no layout, so registration refuses it (r1 finding 9) |

One owning test per behaviour; do not repeat the step assertions elsewhere.

## Size caps

Caps live in `internal/buildgate/gates_test.go` (owned by WP08). Edit only `storage`, `status` and `membership`, by the measured delta, in the same commit as the code, with the reason. Record the edit in the hand-off.

## Standing rules for the implementer (every one applies)

- **gofmt before every commit**: `gofmt -l .` prints nothing.
- **Toolchain.** `<GO>` is

  ```sh
  PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go
  ```

  and every `go test` runs with `-p 16`.
- **Tests before `for_review`**: the targeted tests of what you changed, plus anything that counts it (caps, pins, frozen ids, links); the touched packages again with `-tags hostedintegration,contractclock` together (combined-tag files exist); then one untagged `<GO> test -p 16 ./...` over the module. A gate you cannot run is named with the reason, never reported as passed.
- **Test values** start with `example-`.
- **No live bus or host calls.** No live bus, controller, host, account, or real `~/.claude`, `~/.codex` or `~/.agents` file. Tests use `t.TempDir()` and `t.Setenv`. Never print the environment; never read credential, bearer or token files.
- **Freeze rows.** A WP that touches a `freeze.md` row runs `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commits the pin in the same commit. Never hand-edit a pin.
- **Issue references** are written `agent-bus#N`, never a bare number after a hash sign.
- **Workflow.** Run no Spec Kitty command beyond the WP lifecycle (claim, `mark-status`, move to `for_review`). Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command refuses or behaves unexpectedly, tell the lead the exact command and output before running even a printed remedy. Commit with a scoped `git add` of the files you changed (no `git add -A`). Never push to `main`; never `git stash`. Questions for Kent go to the lead.

## Gates before `for_review`

1. `gofmt -l .` prints nothing; `<GO> vet ./internal/storage/... ./internal/status/... ./internal/membership/...` clean.
2. `<GO> test -p 16 -count=1 ./internal/storage/... ./internal/status/ ./internal/membership/`.
3. `<GO> test -p 16 -count=1 -tags hostedintegration,contractclock ./internal/storage/... ./internal/status/ ./internal/membership/ ./internal/api/`.
4. `go run ./cmd/contract-test validate` on slice-1 and slice-5; `<GO> test -count=1 ./internal/contracttest/gates/` (pins, links); `<GO> test -count=1 -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.
5. One untagged `<GO> test -p 16 ./...`, green.

Then `spec-kitty agent tasks mark-status T011 T012 T013 T014 T015 T016 T017 --status done --mission agent-names-seat-limits-01MAV0GT` and move the WP to `for_review`. G1 (the format-9 vectorgate) runs after your approval.

## Definition of Done

- [ ] The amendment script's `-check` run from WP01's base reproduces the whole vector diff, classes A to M (SC-005).

- [ ] `TestStep9` was seen failing on the base and is green: byte-identical rows, suffix seeding with the hyphen and leading-zero cases, no `join_seats` rows, strict reopen, second run `unchanged`.
- [ ] Both families are declared live (`Additive`) and frozen, with key layouts and store schemas; `CurrentFormat` is 9; `storage-meta` says 9.
- [ ] `controller.status` lists both families; both status schemas have 38 items; the two pins moved and nothing else.
- [ ] `families_test.go` names formats 8 and 9 explicitly.
- [ ] Caps raised by measured deltas only; untagged and tagged runs green.

## Risks

- **Parsing the machine (likely to be tempting).** `m-a-b-c-3` fits two pairs; match the suffix per known pair.
- **A family that is not additive (plausible).** The strict reopen then refuses an empty store.
- **Stamping (plausible).** Follow step 7's write path, and check the strict reopen.
- **The store-format collision with the parked seat-adoption mission** is ruled (P1): S3 takes format 9.

## Reviewer guidance

- Run the script's `-check` from WP01's base yourself, and confirm every byte WP02 changed in the vectors is class M.

- Check the step writes nothing outside `seat_numbers`, and that the test compares bytes of every source family.
- Check the hyphen case seeds both pairs and the leading-zero id seeds nothing.
- Check only the two status pins moved.
- Check `familyReads`, both schemas and `statusContractFamilies` list the same 38 families.

## Review routing and posture

- **Implementer**: Fable 5.2 (`claude-fable-5-2`). **Per-WP reviewer**: Claude Opus 5.5 (reviewer-renata), a same-vendor review, recorded as such in the review record.
- Every reviewer and test-author prompt for this WP quotes the posture block below verbatim.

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

**Review bar (verbatim):** Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.
