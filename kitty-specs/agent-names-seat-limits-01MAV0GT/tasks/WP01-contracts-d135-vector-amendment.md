---
work_package_id: WP01
title: Contracts, D135 and the scripted vector amendment (IC-01)
dependencies: []
requirement_refs:
- FR-012
- NFR-001
- SC-005
- C-002
- C-005
- FR-001
- FR-007
- FR-008
- FR-009
planning_base_branch: feat/agent-names-seat-limits
merge_target_branch: feat/agent-names-seat-limits
branch_strategy: Planning artifacts for this mission were generated on feat/agent-names-seat-limits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/agent-names-seat-limits unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-agent-names-seat-limits-01MAV0GT
base_commit: 20294c064b071fbbb1e0910911ae2b988c9ae229
created_at: '2026-12-27T07:12:55.675929+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
- T008
- T009
- T010
phase: Phase 1 - Contracts first
agent: claude
history:
- at: '2026-12-27T07:00:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent:
- docs/design/slice-1-contracts/schemas/http/project.limits.request.schema.json
- docs/design/slice-1-contracts/schemas/http/project.limits.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/project.limits.response.schema.json
- docs/design/slice-1-contracts/vectors/names.json
- docs/design/slice-1-contracts/vectors/project-limits.json
- internal/contracttest/amendd135/main.go
- internal/contracttest/amendd135/main_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/coverage-delegation.json
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- docs/design/slice-1-contracts/schemas/http/session.join.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/session.join.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/enroll.advance.response.schema.json
- docs/design/slice-1-contracts/schemas/http/join.choices.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/join.choices.response.schema.json
- docs/design/slice-1-contracts/schemas/http/governance.acknowledge.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/governance.acknowledge.response.schema.json
- docs/design/slice-1-contracts/schemas/http/session.offer.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/session.offer.response.schema.json
- docs/design/slice-1-contracts/schemas/http/project.limits.request.schema.json
- docs/design/slice-1-contracts/schemas/http/project.limits.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/project.limits.response.schema.json
- docs/design/slice-1-contracts/schemas/local/admin-settings.schema.json
- docs/design/slice-1-contracts/vectors/**
- docs/design/slice-4-contracts/schemas/http/seat.start.response.schema.json
- docs/design/slice-4-contracts/schemas/cli/seat.start.response.schema.json
- docs/design/slice-4-contracts/schemas/cli/seat.restart.response.schema.json
- docs/design/slice-4-contracts/schemas/cli/seat.add.response.schema.json
- docs/design/slice-4-contracts/vectors/**
- docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json
- docs/design/slice-4a-contracts/surfaces.md
- docs/design/slice-4a-contracts/vectors/**
- docs/design/slice-5-contracts/schemas/cli/controller.settings.check.response.schema.json
- docs/design/slice-5-contracts/vectors/**
- internal/contract/codes.go
- internal/contract/codes_test.go
- internal/wake/tools.go
- internal/wake/tools_test.go
- internal/wake/testdata/tool-schema-bundles.json
- internal/contracttest/run/run.go
- internal/contracttest/amendd135/main.go
- internal/contracttest/amendd135/main_test.go
- internal/contracttest/gates/frozen_fields_test.go
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/gates/testdata/frozen-superseded-d109.txt
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP01 - Contracts, D135 and the scripted vector amendment (IC-01)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

> The plan's D-1 to D-12 and the "Post-plan review round 1 folds" and "round 2 folds" sections at the end of `research.md` and `contracts/contract-changes.md` govern this prompt where they differ.

## Objective

Publish every contract this mission changes before any product WP (charter P2), and amend the frozen vectors by a committed script, so the vector diff is provably only the rewrite the lead ruled (L1 = (a), with the class list ruled in Q2, m-07odwffex2yemu3ovec1wuusia). Record it all in a new freeze row, D135.

Read first, in this order:
- `kitty-specs/agent-names-seat-limits-01MAV0GT/plan.md`: Summary, D-6, D-7, D-11, D-12, "Known limits", "Restart and upgrade".
- `kitty-specs/agent-names-seat-limits-01MAV0GT/contracts/contract-changes.md` in full, C1 to C10 plus both fold sections. It is the change list; this prompt sequences it.
- `research-postplan-r1.md` finding 12 (classes A to G, the companion changes, the 51-character reviewer name) and `research-postplan-r2.md` finding 6 (classes H to M; K avoided by D-12).

Requirements: FR-012, NFR-001, SC-005, C-002, C-005, and the contract side of FR-001, FR-007, FR-008 and FR-009.

## What is NOT in this WP (moved to WP02)

Go tests tie four schemas to live code that WP02 writes, so WP02 owns them: `schemas/store/membership-seat_numbers.schema.json`, `schemas/store/membership-join_seats.schema.json`, `schemas/store/storage-meta.schema.json` (format 9), and slice-5 `schemas/{http,cli}/controller.status.response.schema.json` (`minItems` 38). Do not create or edit them. D135 still names them (T001), as WP02's artifacts.

**Your WP must leave `go test ./...` green.** The new and amended vectors may be red against today's binary (that is G1's and G2's job), but no Go test may be. If a Go parity test ties a schema you change to code a later WP writes, stop and tell the lead; do not edit product code.

## Branch Strategy

- Planning/base branch: `feat/agent-names-seat-limits`. Final merge target: `feat/agent-names-seat-limits`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP01 --agent <name> --mission agent-names-seat-limits-01MAV0GT`

## Subtask T001 - Freeze row D135

**Purpose**: one row that declares the mission's contract changes.

**Steps**:
1. In `docs/design/slice-1-contracts/freeze.md`, add row D135 from the outline in contracts C10, with every fold applied: item 1 gains the three r2 bullets (operator-seat-only conversation check, the default seat menu leaves out join seats, the hosted disable accepts attended seats); item 2 uses the r2 `join.choices` wording ("The server menu filters by occupancy only"); item 6 uses the r2 old-form wording ("an older form shows an empty reason label"); item 7 gains the plan's known limits (resume to a full project with the agent-bus#438 follow-up, the named reconnect workspace, configure on a vacant join seat, restore can reissue a number, two machines adding one pair at once).
2. Status column: "2026-12-2x, agent-names-seat-limits (mission agent-names-seat-limits-01MAV0GT); lead rulings m-5wu7ma3ytqlvc5uaz46cfc0w1g, m-juq3hzjb67m19bmhlvsb8cs3ur and m-07odwffex2yemu3ovec1wuusia. Amends D107, D110, D112 and D134."
3. Item 5 (artifacts) names the script path `internal/contracttest/amendd135/`, the class list A to L with their counts (class M is added by WP02) (from T006's measured run), the companion changes (T007), and the four WP02 schemas.
4. Add "Amended by D135" to D107, D110, D112 and D134, in the style earlier rows use.
5. Run `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin with the row.

**Validation**: `TestFreezeRows` is green; `TestLinks` is green.

## Subtask T002 - The catalogue code and its copies

**Steps**:
1. `catalogue.json`: add the C1 entry `seat_name_too_long` verbatim (status refused, exit 2, http 409, retry false, owner lifecycle, the message and next step from C1). 85 codes become 86.
2. `internal/contract/codes.go`: the constant `CodeSeatNameTooLong`. The `contract` cap row is exact: 1766 becomes 1768 (two lines). Measure it; if it differs, the measured number goes in, with the reason.
3. `schemas/envelope.schema.json`: add the code to the closed code enum (around line 108; r1 finding 8). Add it to the per-operation `code` enums of `session.join` (http and cli), `governance.acknowledge` (http and cli) and `cli/enroll.advance.response`.
4. `coverage-delegation.json`: add no row. The vector `names-too-long` (T008) reaches the code, so the vector owns it. A delegation row naming a Go test that does not exist yet would fail `delegation_gotest_test.go`.

**Validation**: `<GO> test -p 16 ./internal/contract/ ./internal/schemacheck/` (catalogue, `TestCatalogueEnvelope`) are green.

## Subtask T003 - slice-1 schema amendments

**Steps** (each is a contracts item; read the file before editing):
1. `common.schema.json` (C2): `refusal_data.reason.enum` gains `project_full`; the `limit` description says "the role's or, with reason project_full, the project's limit" (`maximum: 64` stays); the `full_role` description becomes the C2 text (holders now carry the admission occupancy, amending D107). The shape is unchanged.
2. `session.join.response` http and cli (C3 as folded by r1 finding 5): the launch-redemption branch's `reason` const `role_full` becomes `enum: [role_full, project_full]`. Extend the `next_step` rule (http around lines 262-299, cli around 240) to `project_full` **only together with `required: ["reason", "seat"]`**, so an offer acceptance's `choice_required` with `reason: project_full` and no seat command is still valid.
3. `cli/enroll.advance.response` (C3a, pinned): `data` gains an optional `seat`, `oneOf` null or `common:1#/$defs/slug`, not in `required`.
4. `join.choices.response` http and cli (C5): `pairs[].reason.enum` becomes `lead_taken | role_full | project_full | name_too_long | not_open`; the `accepting` description gains the C5 sentence.
5. `local/admin-settings.schema.json` (C6): the project entry gains `"seat_maximum": {"type": "integer", "minimum": 1, "maximum": 64}`.
6. C4 check: read `governance.acknowledge.response` and `session.offer.response` (http, cli) and slice-4 `seat.start.response` (http, cli), `seat.restart.response`, `seat.add.response` (cli). Amend only where an occupancy branch pins `reason` with a const. Leave the `not_member` branch of `seat.start` (`reason: session_retired`) as it is. List in the hand-off what you checked and what you changed.

**Validation**: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and the same for slice-4 are green.

## Subtask T004 - `project.limits` schemas and surfaces

**Steps**:
1. New `schemas/http/project.limits.request.schema.json`: no members, modelled on `signal.status.request`.
2. New `schemas/http/project.limits.response.schema.json` from C7, with the r2 fold: `seat_maximum.value` is `{"oneOf": [{"type": "null"}, {"type": "integer", "minimum": 1, "maximum": 64}]}`. A type array would panic the CLI loader (`internal/cli/shapes.go:209-227`). Code enum: `ok`, `request_invalid`, `request_too_large`, `method_not_allowed`, `unauthenticated`, `forbidden`, `busy`, `internal_error`.
3. New `schemas/cli/project.limits.response.schema.json`: the same `ok` data, and the code enum of `cli/signal.status.response.schema.json` (lines 15-38: the HTTP operator codes plus the CLI-local codes).
4. `surfaces.md` (slice-1): the Transport row `project.limits | GET /v1/project/limits | operator | | 200`, the CLI table row `agent-bus project limits`, and a section "Project limits: agent-bus project limits (D135)" saying it is operator-only, a pure read, with no write surface, and showing configured values (not the commitment clamp; known limit). Also add the D135 text for names, `seat_name_too_long`, `project_full` and the form reasons where the surfaces text describes join results and `join.choices`.

**Validation**: `contract-test validate` green; `TestLinks` green.

## Subtask T005 - slice-4a and slice-5 copies

**Steps**:
1. slice-4a `schemas/local/mcp-tools.schema.json`: `$defs.join_pair.reason.enum` gains `project_full` and `name_too_long` (around line 1818); the MCP envelope copy gains `seat_name_too_long`; the `enroll_data` copy (around line 1609) gains the optional `seat`. The `join_form` and `join_acknowledge` `code` enums gain `seat_name_too_long` where they list join codes.
2. `internal/wake/tools.go`: the embedded copies (envelope at about line 678, `join_pair` at about line 690, `enroll_data`, and each descriptor's code enum such as line 652) match the schema byte for byte. The existing copy tests compare them (`TestToolSchemaDefinitionsMatchContracts`, `TestToolSchemaBundles`). Regenerate `internal/wake/testdata/tool-schema-bundles.json` with the test's update flag (read `tools_test.go` for its name).
3. slice-4a `surfaces.md`: the form reasons "project full" and "name too long" (D134 amended by D135).
4. slice-5 `schemas/cli/controller.settings.check.response.schema.json`: the `values[].name` enum (lines 65-81) gains `seat_maximum`.

**Note**: `tools.go` sits in the `wake` cap row. String edits inside existing lines move no lines; if lines move, raise `wake` by the measured delta.

**Validation**: `<GO> test -p 16 ./internal/wake/ ./internal/schemacheck/` green; `contract-test validate` on slice-4a and slice-5 green.

## Subtask T006 - The amendment script

**Purpose**: rewrite the frozen vectors by class, reproducibly, and refuse anything outside the classes.

**Where**: `internal/contracttest/amendd135/main.go` (package main, standard library only), run as `go run ./internal/contracttest/amendd135 -root <repo> [-check]`. With `-check` it rewrites a copy and fails if the result differs from the tree; without it, it rewrites in place. It prints one line per class with its count. If the import-graph gate (`TestImportGraph`) refuses the location, stop and tell the lead.

**Classes** (r1 finding 12, r2 finding 6, plan D-11). Expected counts are from the review's measurement; your measured counts go in D135, and any difference is reported to the lead before you commit:

| Class | Where | Rewrite | Expected |
|---|---|---|---|
| A | session view in a single-session reply, candidate binary | `"seat": null` -> seat variable | 266 |
| B | session views in `session.status` lists | same | 108 |
| C | session views in fixtures `team`, `lease-expiry-team`, `program_team`, `wake-two-projects`, `wake-program-channel`, `wake-notify-channel` | same; these **bind** the variable | 13 |
| D | sessions minted by the pinned format-4 binary: `format4-team`, `st-migrate-format-4-acknowledgements`, `st-migrate-format-5`, including candidate reads after migration (for example `store-migrate.json:2713`) | **stays null** (counted, unchanged) | 9 |
| E | away alerts `alert.away.seat` | null -> variable, plus body text `seat none` -> `seat {var}` by a `templates` rule (66 texts in 6 files, for example `lead-absent.json:528`) | 53 |
| F | roster `eligible[].seat` | null -> `{"id": var, "state": "ready"}` (as `seat-ready.json:1845`) | 35 |
| G | stored session records (`store.json` st-e, st-c1, st-request-expiry) | null -> variable | 4 |
| H | wait `declared_by` of a session declarer | add `"seat": var` | 158 |
| I | wait `end.by` role strings (`worker` 40, `reviewer` 4, `lead` 1); `operator`, `rule` and session ids unchanged | role -> seat variable | 45 |
| J | `role_owner_ambiguous` in `commitments.json:418` | `next_step.command: null` -> a `templates` rule with `--owner-seat {var}` (the form at `internal/manager/commitments.go:307-326`) | 1 |
| L | `jc-choices-read` reviewer pair (49 characters) | `accepting: false, reason: "name_too_long"`, and its step note | 1 |
| M | slice-5 `controller.status` `families` arrays | **not applied in WP01**: the status schemas that allow the two new rows land in WP02, so WP02 adds the class M rule to this script and applies it there (analysis A1 fold, 2026-12-27). WP01's script leaves these arrays unchanged, and its reproduction check and per-class counts exclude class M. | (WP02) |

There is no class K: the default seat menu leaves out join seats (D-12, WP05), so seat menus do not change.

**Rules**:
- Bind on first sight, keyed by the session-id variable of the same view; compare with `vars` after that. Name seat variables so T007's `notMinted` rule matches them (for example a `.seat` suffix).
- Classify by the setup chain (`extends`) and by which binary served each step (`secondary_executable`), as r1 did; D is recognised that way, never by file name alone.
- **Fail on anything outside the classes**: every `"seat": null` in the vector trees is classified (A to G); every byte the script changes belongs to one class or to T007's companion table. Print the count per class.
- **Length preflight**: fail if any candidate-binary join on an open pair, or any `join.choices` read (the reader's machine with each listed pair), would give a name over 48 characters after the companion changes. Only `jc-choices-read` is expected to trip the second check, which class L handles.
- An outcome change (for example wait-change authority by seat, `internal/manager/waits.go:580`) is not a class. If one shows up, it goes to the lead.

**`main_test.go`**: `TestAmendD135Classes`, with a `// Risk:` comment ("the amendment changes a byte outside its classes"), runs the classifier on a small in-test fixture of each class and of one unclassified `"seat": null`, and expects the latter to fail.

## Subtask T007 - Companion changes

**Steps** (ruled in Q2: (b), (c), (d)):
1. `internal/contracttest/run/run.go` `notMinted` (lines 687-690): exempt seat variables. OI-44 rejects a bound string that contains `example` (`internal/contracttest/match/body.go:249-253`), and every fixture machine starts `example-machine-`. One line, and a comment naming D135.
2. The reviewer machine in `vectors/fixtures/project.json` and `vectors/fixtures/lease-expiry-project.json` (2 occurrences each) and its 2 echoes in `roster.json` becomes `example-m-reviewer` (51 -> 45 characters). Leave `format4-project.json` as it is.
3. Per-vector machine changes for the joins r1 listed (`roster.json` worker3 and worker4 as reviewer; `join.json` worker3 as reviewer; `messaging.json` worker3 as operator; slice-5 `restore.json`; `enroll-lead.json` on `program_team`; the `lease-expiry-team` reviewer joins), only those the preflight still reports after the fixture rename and the join ordering (r1 finding 8: unpublished or full pairs never reach the check).
4. Steps 2 and 3 are a table inside the script, so one run from the base reproduces the whole vector diff. Step 1 is a hand edit.

## Subtask T008 - New vectors

**Steps**:
1. `vectors/names.json`, setup `project`: `names-first-join` (`session.seat` ends `-1`), `names-second-join` (`-2`), `names-retired-not-reused` (leave, then a new conversation gets `-3`), `names-too-long` (`seat_name_too_long` by command on an open pair whose name exceeds 48), `names-continuity-keeps-seat` (a continuity `session.join` keeps the name). Each step's `note` names the risk.
2. `vectors/project-limits.json`: `limits-read`; `limits-forbidden-session`, `limits-forbidden-base`, `limits-forbidden-producer` (`forbidden`, `data.capability: "operator"`); `limits-project-full-join` (a fixture `admin_settings.projects.P.seat_maximum`, an acknowledgement refused `choice_required` with `reason: project_full`); `limits-project-full-choices` (`join.choices` with `project_full`). Read how D112's settings fixture value is set (the precedent at `frozen_fields_test.go:1579`).
3. Add every new id to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` in the file's order; add both files to `contract-tests.md` in the style of the neighbouring rows.
4. These vectors fail against today's binary. Record the failing step of one vector from each file for the hand-off; they turn green in WP03, WP04 and WP05 (G2).

## Subtask T009 - Gate allowances and pins

**Steps**:
1. `internal/contracttest/gates/frozen_fields_test.go`: a D135 allowance, modelled on the D112 ones (around lines 1996-2170), that accepts exactly the class rewrites and the companion changes, and a `...RejectsOtherChanges` control test proving it rejects any other change (precedent `TestFrozenRosterAvailableRejectsOtherChanges`, line 284). Comment it with the risk.
2. Update `frozen-superseded-d109.txt` where the D109 digests cover amended vectors.
3. Regenerate the slice-4b pins: `<GO> test ./internal/contracttest/gates/ -run TestSlice4bPins -update-slice4b-pins` (read `slice4b_pins_test.go` for the exact name). Pinned files you change: `catalogue.json`, `common.schema.json`, `envelope.schema.json`, `session.join.response` (http, cli), `cli/enroll.advance.response`, and the pinned slice-4 vectors the script rewrote. Name every pin that moved in the hand-off; a pin that moved for a file you did not mean to change is a stop.

## Subtask T010 - Caps and gates

Raise `contract` to the measured value (exact row), and `wake` only if `tools.go` lines moved, each with a `// agent-names-seat-limits-01MAV0GT WP01: measured +N (old -> new) for <reason>` note. Then run the gates below.

## Tests this WP owns

| Test | Risk it guards |
|---|---|
| The script's `-check` run, reproducing the diff from the base | the vector diff holds anything outside the ruled classes (SC-005) |
| `TestAmendD135Classes` | an unclassified `"seat": null` passes silently |
| D135 allowance and its `RejectsOtherChanges` control | the allowance hides another frozen-vector change |
| `TestFreezeRows`, slice-4b pins, catalogue and envelope tests, `join_pair` and bundle copy tests | a published copy drifts from its source |

## Size cap

Caps live in `internal/buildgate/gates_test.go` (owned by WP08). Edit only the `contract` row (exact; +2 expected) and, if lines moved, the `wake` row. Raise by the measured delta in the same commit as the code, with the reason. This is the sanctioned out-of-map edit; record it in the hand-off.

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

1. `gofmt -l .` prints nothing. `<GO> vet ./internal/contract/... ./internal/wake/... ./internal/contracttest/...` clean.
2. `go run ./cmd/contract-test validate` on `docs/design/slice-1-contracts`, `slice-4-contracts`, `slice-4a-contracts` and `slice-5-contracts`.
3. `<GO> test -p 16 -count=1 ./internal/contract/ ./internal/wake/ ./internal/schemacheck/ ./internal/contracttest/...` (freeze rows, pins, frozen fields, frozen ids, links, delegation).
4. `<GO> test -p 16 -count=1 -tags hostedintegration,contractclock ./internal/wake/ ./internal/contracttest/...`.
5. `<GO> test -count=1 -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.
6. The reproduction: `git archive` the WP base's `docs/design` into a temp directory under `/home/kgale/agent-notes/consol-tmp`, run the script there, and diff against your branch: only T007 step 1 and the non-vector files differ. Paste the per-class counts.
7. One untagged `<GO> test -p 16 ./...`, green.

Then `spec-kitty agent tasks mark-status T001 T002 T003 T004 T005 T006 T007 T008 T009 T010 --status done --mission agent-names-seat-limits-01MAV0GT` and move the WP to `for_review`.

## Definition of Done

- [ ] D135 is in `freeze.md` with every fold, D107, D110, D112 and D134 say "Amended by D135", and the freeze pin is committed.
- [ ] `seat_name_too_long` is in the catalogue, `codes.go`, the envelope and its MCP and wake copies, and the per-operation enums; `contract` cap is exact.
- [ ] C2, C3, C3a, C5, C6 and C7 are applied; C4 was checked and the result listed.
- [ ] The script is committed, prints a count per class, fails on anything outside them, and reproduces the vector diff from the base.
- [ ] The companion changes are in; no name over 48 characters remains on an open pair.
- [ ] `names.json` and `project-limits.json` exist, are in `frozen-vector-ids.txt` and `contract-tests.md`, and were seen failing against today's binary.
- [ ] The D135 frozen-fields allowance and its control test are green; every pin that moved is listed.
- [ ] `go test ./...` untagged and the tagged runs are green.

## Risks

- **A change outside the classes (likely to be tempting).** Hand-fixing one vector is the shortcut that breaks reproduction. Everything goes through the script's table.
- **A schema tied to later code (plausible).** Stop and tell the lead (the four WP02 schemas are the known cases).
- **Counts differ from the review (plausible).** r1 states 484 nulls in total while its classes A to G add up to 488; report your measured numbers, do not force them.

## Reviewer guidance

- Run the reproduction yourself from the base and compare per-class counts with D135.
- Check every class against the table above, and that D's 9 stayed null.
- Check the `next_step` rule in `session.join.response` requires `seat` for `project_full`.
- Check `project.limits` value is `oneOf`, not a type array.
- Check `notMinted` exempts seat variables only (the ruling limits it to them).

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
