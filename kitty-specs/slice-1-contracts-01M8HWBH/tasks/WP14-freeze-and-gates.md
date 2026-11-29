---
work_package_id: WP14
title: Freeze, splice and gates
dependencies:
- WP01
- WP02
- WP03
- WP04
- WP05
- WP06
- WP07
- WP08
- WP09
- WP10
- WP11
- WP12
- WP13
requirement_refs:
- FR-008
- FR-009
- FR-010
- FR-016
- FR-020
- NFR-002
- NFR-003
- SC-001
- SC-002
- SC-003
- SC-006
- SC-007
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 80fe57d142d114f222402909f43b1d0068bb6619
created_at: '2026-11-28T22:21:41.309585+00:00'
subtasks:
- T077
- T078
- T079
- T080
- T081
- T082
- T083
history:
- at: '2026-11-28T20:43:01Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent:
- docs/design/slice-1-contracts/freeze.md
execution_mode: code_change
model: ''
owned_files:
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/README.md
- internal/contracttest/gates/**
- docs/design/data-model.md
- docs/design/slice-plan.md
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP14 - Freeze, splice and gates

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Splice every wave-1/wave-2 fragment into slice-1 `surfaces.md`, `contract-tests.md` and `README.md`,
apply or reject every change request, merge the freeze rows into a 61-row public `freeze.md`, add the
FR-016 superseded notes, land the `internal/contracttest/gates` tests, prove the whole package
validates with zero errors, delete `fragments/`, and prepare (not perform) the freeze judgment review.

## Context

WP14 is wave 3 and runs alone, after WP01 to WP13 have merged into `feat/slice-1-contracts`. It is the
only writer of the three slice-1 prose files; every other WP handed its prose changes to you as
fragment files under `docs/design/slice-1-contracts/fragments/`. Nothing depends on WP14 except the
mission's acceptance, the freeze judgment review (SC-007) and the PR to `main`.

Rulings and amendments that apply (copied from plan.md; later items win):

- **F7 / FR-020.** R-16 is fixed outside this repository and recorded as `closed`, location "outside
  this repository (audit document)". OI-57 is `retired`: not a contract item.
- **F8 / FR-010.** The public freeze table holds the id, status, a one-line disposition and the package
  location only. No evidence links, private SHAs, reviewer text or register references.
- **F9 / FR-008 / FR-016.** FR-008 (no reverse export, no `rolling_back`) is scoped to
  `slice-1-contracts/`. Each reverse-export or `rolling_back` passage in `docs/design/data-model.md` and
  `docs/design/slice-plan.md` gets the superseded note at its top, and the passages stay.
- **F10 / FR-009.** Retired with a reason counts as frozen.
- **N6.** The FR-016 scan is case-insensitive and matches `reverse\s+export` across line wraps.
- **A2.** WP14's gate checks the move sets directly, independent of the deferred exit status: the
  slice-4 vector ids are exactly the 41 moved ids, and none of them remains in slice 1.
- **A14 (wins over the WP table, the shared-file rule, A1, A3, A6, R2-1, R2-8, R2-9).** One owner per
  file. Fragments are `fragments/WPnn-<topic>.md`; header lines `Target:`, `Section: "<heading>"` or
  `Row: <CLI command>`, `Mode: replace | add-after "<heading>" | remove`, `Builds on:`; body is the
  complete new text. WP14 applies every section fragment and change request, records each change
  request as applied or rejected in `freeze.md`, merges the freeze rows, and then deletes
  `fragments/`. **Two WP14 edits fall outside its `owned_files` and are recorded out-of-map edits, each
  with a one-line rationale in the commit message: deleting `fragments/`, and applying an unforeseen
  change request to a file another WP owns. The commit guard runs in `warn` mode**, and a WP14 gate
  test checks that `fragments/` is gone. Whole-package checks (coverage, index, cross-references, scope
  gates, zero-error `validate`) are WP14 gates, not the wave-2 WPs'.
- **A14 pre-decisions (R-02, R-30).** `message.send.request` requires `session` and `project`;
  `session.remove.request` requires `expected_effects_sha256` exactly when `dry_run` is false. Each
  file owner migrated its own vectors. R2-1's "WP14 adds the members in wave 3" is superseded.
- **A15 R2-1 (narrow-check blocker).** "A14 has already spread the migration across the file owners, so
  WP14 only gates it ... WP14's gate checks the whole package."
- **Fragment conventions added after wave 1 (WP02 defined them).** Partial removal or replacement
  inside a section uses `From: "<exact first line>"` and `Through: "<exact last line>"`; several entries
  in one fragment file are separated by a line containing only `---`. WP01 also uses
  `Scope: body up to the next heading of any level` for a `##` section whose `###` child it does not own.
- **SC-006 hygiene.** No slice-1 text may name `seat.<op>`, `wake.handover_*`, `agent-bus start` or
  `launch-child`, or link to `#seats` or `#terminal-backend`. Fragments keep such strings only in
  `Row:`, `From:`, `Through:` and CR target lines, which you delete rather than insert.
- **C-006 / SC-007.** The freeze judgment review is by a model that did not write most of the package.
  WP14 prepares its input; it does not perform it.

## Owned files

Edit only these files, plus the two recorded out-of-map edits below. Any other need goes as a change
request, which you then apply as a recorded out-of-map edit or reject with a reason in `freeze.md`.

- `docs/design/slice-1-contracts/freeze.md` (new), `surfaces.md`, `contract-tests.md`, `README.md`
- `internal/contracttest/gates/**` (new package and `testdata/`)
- `docs/design/data-model.md`, `docs/design/slice-plan.md` (FR-016 notes; CR-WP10-1)

Recorded out-of-map edits (A14): (1) `git rm -r docs/design/slice-1-contracts/fragments/`; (2) an
unforeseen change request (or an R2-1 miss, T082) applied to a file another WP owns. Each gets one line
in the commit message, for example:
`out-of-map: delete docs/design/slice-1-contracts/fragments/ (A14: merged into freeze.md and the prose files)`;
`out-of-map: vectors/<file> (owner WPnn) CR-WPmm-k: <one-line reason>`. The commit guard is in `warn`
mode: its warnings for these paths are expected; never change its configuration to silence them.

Read but never edit (outside the two edits above): every schema, vector, fixture and `catalogue.json`;
`docs/design/slice-4-contracts/**`; `internal/contracttest/{model,load,validate,match,run}/**`;
`cmd/**`; `.github/**`; `internal/schemacheck/**`; `kitty-specs/**` (spec.md holds the 61-id list).

## Ids closed by this WP

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| R-16 | closed | Closed outside this repository (audit document fix), recorded here | outside this repository (audit document) |
| OI-57 | retired | Not a contract item; tracked outside this repository | outside this repository |

FRs delivered: FR-008 (gate), FR-009 (all 61 rows frozen), FR-010 (public table), FR-016 (notes and
gate), FR-020; NFR-002 (hygiene on the whole tree) and NFR-003 (no server code; the gates are tests).
SC-001, SC-003, SC-004 (verified), SC-006, and the SC-002 counts.

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by
  hand.
- Implementation command:
  `spec-kitty agent action implement WP14 --agent <name> --mission slice-1-contracts-01M8HWBH`
- "Lane base" below is your lane's start commit (`git merge-base HEAD feat/slice-1-contracts` once the
  lane exists). Read base text with `git show <lane base>:<path>`.

### Subtask T077: Splice every fragment into the three prose files

**Purpose.** Produce the frozen `surfaces.md`, `contract-tests.md` and `README.md` from the base text
and the fragments, in dependency order, then rebuild the Contents lists and the README Layout counts.

**Splice rules (apply exactly; they reconcile the conventions the WPs used).**
1. `Section: "<text>"` names exactly one heading line whose text after the `#` marks equals `<text>`.
   A section runs to the next heading of the same or a higher level (so a `##` section includes its
   `###` children), unless the entry has `Scope: body up to the next heading of any level`.
2. `Mode: replace` without anchors: if the body's first line is a heading, it replaces the heading and
   the section (WP09 and WP03 write bodies "heading line included"); otherwise the heading line stays
   and the body replaces everything below it. A body heading that differs from `Section:` renames the
   section (WP03's contract-tests entry does this).
3. `From:`/`Through:` anchors limit the entry to the span from the From line through the Through line,
   inclusive. An anchor matches a line equal to it; failing that, the one line that begins with the
   From text or ends with the Through text. Zero or several matches is a stop: do not guess.
4. `Mode: remove` deletes the section with its heading, or only the anchored span. `Mode: add-after
   "<heading>"` inserts the body (which carries its own heading) after the end of that section.
5. `Row: <command>` targets the one row of the `surfaces.md` "CLI" Commands table whose first cell is
   `` `<command>` `` (`agent-bus` prefix included).
6. Order: WP01, WP02, then WP03 to WP10 in number order, file by file, entry by entry. An entry with
   `Builds on:` is applied after the named fragment. Apply a later anchored entry against the text as
   already spliced. Header notes such as "Applies CR-WP02-5" are records, not instructions.
7. Delete `Target:`, `Section:`, `Row:`, `Mode:`, `Builds on:`, `Scope:`, `From:` and `Through:`
   lines; never insert them. Keep the files' existing style (two-space nested lists, `|---|` tables).
8. Do the splice by hand or with a throwaway script written OUTSIDE the repository (OS temp dir), never
   committed. If two owners' entries overlap with no `Builds on:` between them, stop and ask the lead.

**Fragment inventory (from the WP prompts; confirm each file exists after the merge).** S = surfaces.md,
CT = contract-tests.md, R = README.md. "rp" replace, "rm" remove, "aa" add-after.

| Fragment | Entries | Notes |
|---|---|---|
| WP01-readme.md | R: What a test runs against (rp, Scope); The harness (rp, Scope); Variables; Vector files; Running a step; Matching an expectation; Harness actions; Timing; Offline validation (rp) | covers CR-WP02-7; keeps `### Launch host prerequisites` for WP02 |
| WP01-contract-tests-intro.md | CT: `# Slice-1 contract tests` intro (rp, Scope) | |
| WP02-surfaces-removals.md | S: Seats, Handover, Terminal backend (rm); Rows `agent-bus seat configure`, `agent-bus start`, `agent-bus seat report`, `agent-bus seat pause`, `agent-bus seat status` (rm); CLI (rm From/Through: the start span ending "its own record says."); Not in slice 1 (rp) | writes no Contents entry |
| WP02-contract-tests-removals.md | CT: the Seats, seat-launched worker, External handover facet, Persisted seat vectors sections (rm); Fixtures (rm From/Through: the `seated` row) | |
| WP02-readme.md | R: Layout (rp; 28 operations, four setups, slice-4 row); Launch host prerequisites (WP18 FR-02) (rm) | WP14 recomputes counts |
| WP03-surfaces.md | S: The wake channel: agent-bus attach (rp); Row `agent-bus attach` (rp) | |
| WP03-contract-tests.md | CT: "agent-bus start, the terminal backend and the per-conversation wake channel" (rp; new heading "The per-conversation wake channel: agent-bus attach"; 9 rows) | 5 renamed ids |
| WP04-surfaces.md | S: Local operations (rp); Row `agent-bus install configure` (rp) | provider floor paragraph |
| WP04-contract-tests.md | CT: Local commands: controller configure and run, install configure (rp; +3 rows) | |
| WP05-surfaces-cli.md | S: CLI, about ten From/Through rp entries (Grammar, no-CLI-command sentence, Write controls, Which bearer, Prospective secrets incl. launch-proof sentence, Attempts + table, Attempt replay, Destructive commands, Reads after a transport failure, Connection) | after WP02's CLI span; covers CR-WP02-4, CR-WP06-1 |
| WP05-surfaces-sessions.md | S: Sessions (rp From/Through: `session.remove` paragraph + Rotation recovery) | |
| WP05-contract-tests.md | CT: The command line: grammar, streams, attempts, transport and pass-through (rp); Session refresh, status and removal (rp); aa The command line...: "CLI recovery: rotation, acknowledgement and issuance attempts" | |
| WP06-surfaces.md | S: Identity operations; Governance and project operations; Join flow (rp) | Join flow covers CR-WP02-5 |
| WP06-contract-tests.md | CT: Registration keys and bare-agent registration (rp); Policy plan and publish, Project configuration and join approval (rp only if present); Controller-driven join flow, acknowledgement and mint guards (rp); aa it: "Join from the command line" | |
| WP07-surfaces-messages.md | S: Messages (rp) | Builds on WP02-surfaces-removals.md (Handover rm) |
| WP07-surfaces-cli-rows.md | S: Row `agent-bus message reconcile` (rp) | |
| WP07-contract-tests.md | CT: Send, read, acknowledge, reply and kinds (rp; 32 + 4 rows) | |
| WP08-surfaces.md | S: Work; Roster; Stall alerts (rp); Rows `agent-bus work assign`, `work finish`, `work cancel` (rp) | |
| WP08-contract-tests.md | CT: Assignment, begin, finish, obligations and stall detection; The lead roster and the assignment eligibility rule (rp) | |
| WP09-surfaces.md | S: The envelope in slice 1; Transport; The request pipeline; Retry keys; Health (rp, heading included) | covers CR-WP02-1, -2, -3 |
| WP09-contract-tests.md | CT: HTTP rules shared by every route (rp; 17 + 4 rows) | |
| WP10-surfaces.md | S: Expiry, rules and timing; Observations; Stored records (rp) | Stored records covers CR-WP02-6 |
| WP10-contract-tests.md | CT: Leases, gone, rejoin with continuity, retirement and freshness; Persisted-record vectors (server stopped before every store assertion); Strict reopen of the store at server start (rp); others only if a row changed | |
| WP01..WP10 `-freeze.md` | Rows, Known-red, Change requests (T078, T079) | WP02's Rows table is empty |

WP11, WP12 and WP13 own no fragment. WP12 and WP13 raise any CR in their review hand-off or PR text;
take only CRs the lead forwards to you. Any fragment file not listed here: apply it by the same rules and say so in the
hand-off.

**Steps.**
1. `ls docs/design/slice-1-contracts/fragments/`; compare with the inventory; read every file in full.
2. For every entry, check its target heading, row or anchor exists in the current text before applying.
3. Apply in the order of rule 6. After each WP's fragments, `git diff --stat` and re-read the touched
   sections; do not reflow untouched paragraphs.
4. **Contents lists.** Rebuild `surfaces.md` "## Contents" from the final `##` headings in order (drops
   Seats, Handover, Terminal backend: CR-WP07-3). Rebuild README "## Contents" from its final `##`
   headings. `contract-tests.md` has no Contents list; add none. Anchors use the GitHub slug (lower
   case, punctuation other than `-` dropped, spaces to `-`), as the existing lists do.
5. **README Layout counts** (on top of WP02's Layout fragment and CR-WP01-1): the catalogue row says 37
   codes (check `catalogue.json`); the `vectors/*.json` row gives the suite and vector counts from the
   `contract-test validate` counts line and a file count (expected about 20 suites and 213 vectors:
   173 retained plus 40 new, 4 WP03, 3 WP04, 8 WP05, 9 WP06, 4 WP07, 5 WP08, 4 WP09, 3 WP10; trust the
   tool, not this estimate); the HTTP operations count equals the distinct `schemas/http/*.request`
   operations; store families equals the `schemas/store/*` count; the `contract-tests.md` row names the
   index check of `contract-test validate`, not "a script test".
6. Leave unchanged any section no fragment names (CT: Wake readiness observations..., Leave and
   base-credential revocation..., Fault rehearsals...; R: Coverage rules, Citation tags).

**Files.** `surfaces.md`, `contract-tests.md`, `README.md`.

**Validation.** After the splice: `grep -nE '^## (Seats|Handover|Terminal backend)$' surfaces.md`
prints nothing; no line of the three files starts with `Target:`, `Mode:`, `From:` or `Through:`; the
link gate (T081) passes; `validate` reports no index finding (T082).

### Subtask T078: Apply each change request; record it in freeze.md

**Purpose.** Every CR raised in a `WPnn-freeze.md` (or forwarded by the lead) ends as exactly one line
in `freeze.md` "## Applied change requests".

**Steps.**
1. Collect every `- CR-WPnn-k | target: ... | change: ... | reason: ...` line and every "CR-... applied
   by owner WPmm" note from the ten freeze fragments.
2. For each, decide one result: `applied` (you made the change), `applied by owner WPmm` (verify by
   grep that the owner's merged text or file actually has it; if not, apply it yourself), `not needed`
   (the CR said "only if" and the condition did not hold), or `rejected` (one-line reason; a design
   change belongs to the freeze review, not to you). An owner's own fragment wins over a CR that
   targets the same text.
3. A CR whose target is a WP14-owned file is an ordinary edit. A CR whose target is another WP's file
   (a vector, schema or Go file) is a recorded out-of-map edit: one commit-message line each.
4. Record each in a table `| Change request | Target (owner) | Result | Reason |`, one line per CR,
   sorted by WP then k, no links.

Expected inventory (CRs named in the prompts; conditional ones may not have been raised):

| CR | Target (owner) | Expected result |
|---|---|---|
| CR-WP01-1 | README "Layout" (WP14) | applied: "37 catalogue codes" (T077 step 5) |
| CR-WP02-1 | surfaces "Transport" (WP09) | applied by owner WP09 (route rows, Launch proof bullet gone) |
| CR-WP02-2 | surfaces "Retry keys" (WP09) | applied by owner WP09 (launcher scope, in-progress bullet) |
| CR-WP02-3 | surfaces "The request pipeline" (WP09) | applied by owner WP09 (seat-report example gone) |
| CR-WP02-4 | surfaces "CLI" no-CLI-command sentence (WP05) | applied by owner WP05 |
| CR-WP02-5 | surfaces "Join flow" (WP06) | applied by owner WP06 |
| CR-WP02-6 | surfaces "Stored records" (WP10) | applied by owner WP10 |
| CR-WP02-7 | README What a test runs against, Vector files, Harness actions (WP01) | applied by owner WP01; fix any residue yourself (README is yours) |
| CR-WP02-8 | wake channel launch text (WP03) | only if WP02 raised it; else absent |
| CR-WP03-1 | `governance acknowledge` row keeps `[--channel-nonce N]` (WP06) | not needed if the row is unchanged |
| CR-WP03-2 | README Harness actions `fake_provider`, `attach_restart` (WP14, text WP01) | applied unless WP01-readme already says it |
| CR-WP03-3 | validate check 8 counts `fake_provider` `into` (WP11) | pre-applied in WP11; raised only if `validate` reports `<into>.nonce` undefined; then out-of-map |
| CR-WP05-1 | surfaces wake channel reconnect uses rotation recovery (WP03) | applied by owner WP03 if its text references it; else applied by you |
| CR-WP05-2 | README "Matching an expectation": `elapsed_min_seconds` also on CLI steps (WP14; builds on WP01-readme) | applied |
| CR-WP05-3 | attach argv in WP03/WP04 files | only if raised; out-of-map |
| CR-WP06-1 | surfaces "CLI" launch-proof paragraph (WP05) | applied by owner WP05; see the wording check below |
| CR-WP07-1 | `vectors/store.json` `st-b` ack effects form (WP10) | applied by owner WP10 |
| CR-WP07-2 | `vectors/store.json` `st-c1` nonparty view without `evidence` (WP10) | applied by owner WP10 |
| CR-WP07-3 | surfaces "Contents": drop Handover (WP14) | applied (T077 step 4) |
| CR-WP08-1 | surfaces "Not in slice 1" (WP02 fragment; builds on WP02-surfaces-removals.md) | applied: "cooperative work cancel of begun work" |
| CR-WP08-k | `provider_handover` `into` name | not needed (orchestrator note: WP01 pinned `<into>`, `<into>.receipt`) |
| CR-WP09-k | against WP06's fragment, if the precedence text differs | only if raised |
| CR-WP10-1 | `docs/design/data-model.md` `status/counters` row "Slice 1" cell (WP14) | applied: `yes` -> `no (slice 5)` |
| CR-WP10-k | e.g. "Stall alerts" request-time stalls (WP08) | only if raised |

**CR-WP06-1 wording check (contradiction between two prompts).** CR-WP06-1's text says the CLI sends
`launch_id` "with no `launch_proof` and runs no local proof-file check"; WP05's applied text says the
CLI "attaches `launch_proof` only when the file that `AGENT_BUS_LAUNCH_PROOF_FILE` names exists, and a
missing proof is never refused locally". Both let the server's `unsupported` reach the caller (the
FR-018 point). Record "applied by owner WP05" with the reason "owner text keeps an optional proof
attach; the server refusal is reached either way", and list the difference under the freeze review
notes (T083). Do not rewrite WP05's paragraph.

**Files.** `freeze.md`; the targets above.

**Validation.** Every CR id found by `grep -ho 'CR-WP[0-9]*-[0-9a-z]*' fragments/*.md | sort -u`
appears exactly once in the "Applied change requests" table.

### Subtask T079: Merge the freeze rows into freeze.md (61 rows)

**Purpose.** SC-001, FR-009, FR-010, FR-020.

**Steps.**
1. Concatenate every `## Rows` table from `WP01-freeze.md` to `WP10-freeze.md`, add R-16 and OI-57
   (yours), and check the owners below. A duplicate, missing or unexpected id is a stop: ask the lead,
   do not invent a row.
2. Sort R-ids then OI-ids, each numerically (R-01, R-02, R-04 ... R-40, OI-1, OI-5, OI-19 ... OI-63).
3. Keep each disposition one line, with no links, no evidence references, no reviewer names, no SHAs;
   status `closed` or `retired` only; a `closed` row has a location (file and section, or vector or
   schema id); a `retired` row's location holds the reason's target (for example "slice 5", "later
   slice"). Wording may be refined from the fragment; the status may not change.
4. Check each vector id named in a Location exists in the package (a one-off grep; renamed ids such as
   `attach-*` must be the new names). Fix wording in `freeze.md` only; a wrong owner row is a CR.
5. Write `docs/design/slice-1-contracts/freeze.md`:
   ```markdown
   # Slice-1 freeze table

   <One paragraph: the 61 tracked ids of the slice-1 contract package, each closed or retired at the
   freeze; retired with a reason counts as frozen; locations are package-relative.>

   ## Freeze table

   | Id | Status | Disposition | Location |
   |---|---|---|---|
   | R-01 | closed | ... | surfaces.md "Identity operations" |

   ## Applied change requests

   | Change request | Target (owner) | Result | Reason |
   |---|---|---|---|

   ## Notes for the freeze review

   - <one line per open judgment item, T083; no links>
   ```

The 61 ids and their row owners (28 R-ids, 33 OI-ids; 7 retired: R-15, OI-47, OI-50, OI-52, OI-54,
OI-55, OI-57):

| Owner | Ids |
|---|---|
| WP01 (2) | OI-19, OI-44 |
| WP03 (7) | R-04, R-21, R-28, OI-1, OI-22, OI-38, OI-39 |
| WP04 (4) | R-08, R-25, R-33, OI-63 |
| WP05 (11) | R-05, R-10, R-20, R-26, R-30, R-32, R-35, OI-20, OI-42, OI-43, OI-47 (retired) |
| WP06 (10) | R-01, R-13, R-19, R-24, OI-29, OI-31, OI-32, OI-48, OI-52 (retired), OI-60 |
| WP07 (8) | R-02, R-15 (retired), R-17, R-31, R-36, OI-54 (retired), OI-55 (retired), OI-58 |
| WP08 (6) | R-06, R-11, R-29, OI-37, OI-53, OI-62 |
| WP09 (3) | OI-27, OI-45, OI-46 |
| WP10 (8) | R-38, R-40, OI-5, OI-36, OI-50 (retired), OI-51, OI-56, OI-61 |
| WP14 (2) | R-16, OI-57 (retired) |

WP02, WP11, WP12 and WP13 own no row. The plan's WP table lists OI-37 under WP06; A4 gave it to WP08
(followed). The 61-id list is the spec's "Freeze Id List" (`kitty-specs/.../spec.md`); the gate embeds
it (T081).

**Files.** `docs/design/slice-1-contracts/freeze.md`.

**Validation.** The SC-001 gate (T081) passes; hygiene passes on `freeze.md`.

### Subtask T080: FR-016 superseded notes in data-model.md and slice-plan.md

**Purpose.** FR-016 (F9): mark every reverse-export or `rolling_back` passage outside the package;
keep the passages.

**The note** (spec FR-016; one line, exactly):
`Superseded by fix forward (program charter <SS>9 item 15, 2026-11-28); removed in phase 6.`
where `<SS>` is the single character SECTION SIGN, U+00A7. (This prompt is ASCII-only, so it writes the
character as `<SS>`; copy the line from spec.md FR-016 and embed it in Go as `"\u00a7"`.)

**Steps.**
1. Find hits with a case-insensitive scan over the whole file text, so a wrapped phrase counts:
   `(?is)reverse\s+export|rolling_back`. In the base tree they include `docs/design/data-model.md`
   around lines 78, 97-98, 251, 891, 917, 928-936 (a mermaid block), 1007-1073, 1170-1171, 1211, 1228,
   1263, 1269-1270 and 1313, and `docs/design/slice-plan.md` around lines 94 (a table row) and 372.
   The gate's scan is authoritative, not these numbers.
2. Map each hit to its passage (N6 rule): a hit inside a Markdown table row belongs to that table, and
   the note goes on its own line before the table's header row, followed by one blank line; any other
   hit (prose, list, code fence) belongs to the nearest preceding heading, and the note is the first
   non-blank line after that heading. Lines inside ``` fences are never headings.
3. Insert one note per passage (several hits in one passage share it). Change nothing else.
4. Never add the note inside `docs/design/slice-1-contracts/` (FR-008 makes the package hit-free).

**Files.** `docs/design/data-model.md`, `docs/design/slice-plan.md`.

**Validation.** The FR-016 gate (T081) passes on the real files and fails on its seeded control.

### Subtask T081: internal/contracttest/gates tests over the real tree

**Purpose.** Mechanical checks as Go tests that run on all three CI operating systems (SC-001, SC-006,
FR-008, FR-016, A2, A14). No new modules; standard library only, plus WP11's `load` package if useful.

**Layout.** `package gates` with a `doc.go`. Each gate is a function `checkX(root string) []string`
returning violations (file and line, never file contents beyond the matched token). Each test runs the
gate on the real tree (expects none) and on a seeded control under `gates/testdata/<gate>/` (expects
the named violation). Find the module root by walking up to `go.mod` (WP11 exposes
`load.FindModuleRoot`). Use `filepath` and `filepath.ToSlash` (Windows). Testdata must not trip
hygiene and must not live under `docs/design/`.

**Gates.**
1. **SC-001 freeze table** (`freeze_test.go`). Embed the 61 ids from the spec list as a Go literal
   (comment: copied from the mission spec Freeze Id List). Parse the table under `## Freeze table`
   (header `| Id | Status | Disposition | Location |`). Fail on a missing, extra or duplicate id; a
   status other than `closed`/`retired`; a `closed` row with an empty location; a cell with a link
   (`](` or `://`); rows out of order; R-16 not `closed` with location
   `outside this repository (audit document)`; OI-57 not `retired`. Controls: one file each for
   missing, extra, duplicate, `open` status, empty location.
2. **SC-006 scope** (`scope_test.go`), over every file under `docs/design/slice-1-contracts/`:
   `\bseat\.(configure|start|report|pause|status)\b`, `wake\.handover_`, `agent-bus start\b`,
   `launch-child`, `\]\(#seats\)`, `\]\(#terminal-backend\)`. **FR-008**: `(?i)rolling_back` and
   `(?is)reverse\s+export`. **Counted repeat**: in every schema `pattern` value and
   `patternProperties` key, any `{m}`, `{m,}` or `{m,n}` with m or n over 1000. **Shim**:
   `compilePattern` and `UseRegexpEngine` absent from `internal/schemacheck/`. Control: a seeded tree
   with one hit per pattern, each reported.
3. **FR-016 notes** (`fr016_test.go`): every hit of T080 step 1 in `docs/design/data-model.md` and
   `docs/design/slice-plan.md` sits in a passage that starts with the exact note (T080 step 2 rule).
   Controls: a prose hit and a table hit without the note, each reported; the same with notes, clean.
4. **A2 move sets** (`move_test.go`): the vector ids under `docs/design/slice-4-contracts/vectors/` are
   exactly these 41, and none of them is a vector id in slice 1; `fixtures/seated.json` is in slice 4
   and not in slice 1. `seat` 7: seat-configure, seat-decisions, seat-workspace-approval,
   seat-overlap, seat-late-dispatch, seat-report-guards, seat-stale-launch-ack. `seat-ready` 9:
   sr-unchanged, sr-negative-wake, sr-stale-wake, sr-hold-epoch, sr-case-g, sr-release-uncertain,
   sr-launch-taken, sr-remove-busy-seat, sr-claim-paused. `store-seat` 1: st-h. `handover` 5:
   ho-case-f, ho-guards, ho-uncertain, ho-retry-same-key, ho-reconcile-scope. `cli-start` 16:
   start-happy, start-launch-boundary, start-launch-account-required, start-overlap, start-attempt,
   start-attempt-paused, start-paused, start-no-multiplexer, start-provider-logged-out,
   start-workspace-unusable, start-probe-denied, start-workspace-unset, start-unknown-seat,
   start-consent-pending, start-hint-held, start-attempt-competing. `store` 2: st-c2, st-i. `join` 1:
   join-launch-wrong-principal. Control: a seeded pair of trees with one id left behind.
5. **Fragments gone** (`fragments_test.go`): `docs/design/slice-1-contracts/fragments` does not exist.
   Control: a seeded tree with a `fragments/` directory.
6. **Markdown links** (`links_test.go`): every `](#anchor)` in the three slice-1 prose files and
   `freeze.md` resolves to a heading slug of the same file, and every relative file link resolves on
   disk. This is the cross-reference gate A14 names. Control: a seeded file with a dangling anchor.
7. **R2-1 migration** (`r21_test.go`): see T082; the code lives here.

**Files.** `internal/contracttest/gates/*.go`, `internal/contracttest/gates/testdata/**`.

**Validation.** `GOTOOLCHAIN=go1.27.4 go test ./internal/contracttest/gates/...` passes; temporarily
breaking any real input (for example deleting one freeze row in a scratch copy) makes its gate fail.

### Subtask T082: Full validation, R2-1 gate, then delete fragments/

**Purpose.** SC-002, SC-003, SC-004 and the R2-1 narrow-check gate on the whole package.

**Steps.**
1. `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-1-contracts` must exit 0
   and its counts line must say `errors=0`. Every finding is fixed at its source: a WP14 file directly;
   another WP's file only through a CR you apply as a recorded out-of-map edit, or reject back to the
   owner in `freeze.md` and stop. Known-red lists in the freeze fragments tell you where to look first
   (cli-start residues, removed codes, R-02/R-30 shapes, R-31 ack form, index rows for moved and new
   vectors).
2. `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`
   exits 0 and reports `vectors=41`; copy any warnings into the hand-off (not into a file).
3. `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test run --json docs/design/slice-1-contracts` exits 0
   with `passed` 0, `failed` 0 and `pending` equal to `total` and to the slice-1 `vectors=` count
   (SC-004; WP13's summary is `{"passed", "failed", "pending", "total", "results"}`).
4. **R2-1 gate** (`gates/r21_test.go`), over every step of every slice-1 vector and fixture, nested
   `background`/`schedule` steps included (walk every JSON object that has an `http` member):
   - every HTTP step with `path` `/v1/message/send` carries `session` and `project` in its JSON
     `body`; a `body_text` step carries both member names in its text; exempt only a step with no
     body (`hc-method`) or a non-JSON body whose `note` says so (`hc-not-json`);
   - `hc-unknown-kind` expects `data.pointer` `/kind` with `reason` `format`, and `hc-missing-member`
     expects `/body` with `missing`, and both send `session` and `project`;
   - every `/v1/session/remove` step with `dry_run` false carries `expected_effects_sha256`; if its
     expected `code` is `ok`, that member is substituted (`subst` `/http/body/expected_effects_sha256`)
     from a variable an earlier step of the same vector binds from `/data/effects_sha256` (read
     `vector.schema.json` for the exact `bind` shape); no step with `dry_run` true carries it.
   Control: a seeded suite with one send lacking `project` and one successful removal with a literal
   digest, both reported. CLI `session remove --confirm` steps are checked by eye against the surfaces
   "CLI" Destructive commands text.
5. Remove the fragments: `git rm -r docs/design/slice-1-contracts/fragments` (recorded out-of-map
   edit). Re-run steps 1 and 3 and the gates.

**Files.** `internal/contracttest/gates/r21_test.go` and testdata; any CR targets.

**Validation.** All three commands give the stated exits and counts; the gates pass with `fragments/`
gone.

### Subtask T083: Hygiene, final per-WP gate, freeze review input

**Purpose.** NFR-002 on the whole tree, the per-WP gate for WP14, and the SC-007 review input.

**Steps.**
1. `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` (CI-equivalent; scans the whole tree, `kitty-specs/`
   included; the operator may supply a private pattern list with `--patterns <file>`; never print or
   copy that file's contents). Fix hits in your own files; a hit elsewhere is a CR or a stop.
2. Run the per-WP gate (Reviewer Guidance) on your own result.
3. Write "## Notes for the freeze review" in `freeze.md`: one line per item, public form, no links.
   Items the WPs deferred to this review (add any new ones you find):

| Item | Raised by | What the reviewer decides |
|---|---|---|
| `client-config` launch-only members (`terminal_program`, `launch_account`, `account_switch_program`), the matching `install configure` row options and the "Local files" text | WP01, WP04, WP05 | keep as seam or remove later (not pre-decided) |
| Provider floor value: confirm the lead-given value appears in one "Local operations" paragraph and in `cl-provider-floor`, and is not a placeholder | WP04 | value and where its evidence lives |
| `agent-bus attach --conversation C --channel-nonce N` (live-session confirmation) has no positive vector | WP03 | accept for phase 3 or add a harness form |
| Reserved slice-4 values left in slice 1: reason `seat_paused`, alert rule `handover_uncertain`, `delivery_detail`/`obligation_view` `handover` members, the sessions' `seat` member, Transport grant `wake`, any envelope `seat` scope | WP07, WP08, WP09 | keep as named seams or prune later |
| CR-WP10-1 `status/counters` row in `docs/design/data-model.md` | WP10 | confirm `no (slice 5)` |
| CR-WP08-1 "Not in slice 1" wording (cooperative cancel of begun work) | WP08 | confirm |
| CR-WP07-3 Contents (Handover dropped) and CR-WP01-1 catalogue count (37) | WP07, WP01 | confirm |
| CR-WP06-1 wording versus WP05's proof-file text (T078) | WP05, WP06 | accept owner text |
| Stored restart floor with rule name `session_lease_floor` (versus a computed floor) | WP10 | stored or computed |
| WP05 decisions: read timeouts are `bus_unreachable`; long-poll margin equals `response_timeout_seconds`; already retired is `unchanged` before the digest check | WP05 | confirm |
| R-19 uses the read command, not the policy inline; R-17 `choice_required` with the operator approver; R-02 code `not_member` | WP06, WP07 | confirm |
| "Not held" read as still `pending`; OI-46 check placed before size and authentication | WP03, WP09 | confirm |

4. Prepare the hand-off for the review (in your PR/hand-off text, not a file): the `validate` counts
   lines for both packages, the `run --json` summary, the gates result, the CR table, and the out-of-map
   edit list. Do not perform the review.

**Files.** `freeze.md`.

**Validation.** Hygiene exits 0; every acceptance criterion below holds.

## Acceptance criteria

- [ ] `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./...` passes (gates included).
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./internal/contracttest/gates/...` passes, and every gate has a
      seeded control that fails it.
- [ ] `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-1-contracts` exits 0
      with `errors=0` (the whole package: coverage, index, cross-references).
- [ ] `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`
      exits 0 and reports `vectors=41`.
- [ ] `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test run --json docs/design/slice-1-contracts` exits 0
      with `passed` 0, `failed` 0, `pending` equal to the slice-1 vector count.
- [ ] `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (CI-equivalent; the operator may supply a
      private pattern list with `--patterns <file>`; never print or copy that file's contents).
- [ ] `freeze.md` has exactly 61 rows in order, R-16 and OI-57 as stated, every CR in "Applied change
      requests" once, and the freeze review notes.
- [ ] Each FR-016 passage starts with the note; the passages are otherwise unchanged
      (`git diff <lane base> -- docs/design/data-model.md docs/design/slice-plan.md` shows only note
      lines and the CR-WP10-1 cell).
- [ ] `docs/design/slice-1-contracts/fragments/` does not exist; the Contents lists match the headings;
      the README Layout counts match the tree.
- [ ] `git diff --name-only <lane base>..HEAD` lists only owned files, the deleted `fragments/` files,
      and the out-of-map CR targets named in the commit message.
- [ ] **Narrow-check fix (R2-1, 2026-11-28):** as a WP14 gate after A14 spread the migration: "Inspect
      every retained message.send request, including unlabelled negative vectors; `hc-unknown-kind` and
      `hc-missing-member` carry the expected session and project and assert `/kind` with `format` and
      `/body` with `missing`; successful non-dry-run removals are bound to their preview digest,
      required only when dry_run is false." `gates/r21_test.go` enforces it (T082 step 4). Any miss is
      fixed via a recorded out-of-map edit or rejected back to the owner in `freeze.md`.

## Definition of Done

- T077 to T083 done; completion evidence is `spec-kitty agent tasks mark-status <Txxx> --status done`
  for each.
- All acceptance criteria hold; the commit message lists every out-of-map edit with a one-line
  rationale and ends with the attribution line your harness requires.

## Risks

- **Anchor drift.** A `From:`/`Through:` anchor may no longer match after an earlier splice (WP05's
  CLI entries after WP02's start-span removal). Rule 3: stop on zero or several matches; never guess.
- **Two body conventions.** WP09 and WP03 bodies include the heading line, others do not (rule 2).
  Check the heading count of each section after the splice.
- **"Applied by owner" claims.** Verify every one; a claim without the change is a CR you apply.
- **Count drift.** Plan R2-1 counted four non-dry-run removals outside WP05's files; the prompts leave
  three (WP07 `msg-role`, `msg-not-member`; WP08 `work-remove-holder`), because WP10's `st-a2`
  rewrite removed the `store.json` one. The plan estimated about 203 slice-1 vectors; the prompts add
  40 (about 213). WP02 found 72 slice-4 schemas, not "roughly 47 shared" plus 19. Trust the tree.
- **Renamed vectors.** FR-002 names the five attach vectors by their old `start-*` ids; WP03 renamed
  them `attach-*`. Freeze locations and index rows use the new ids.
- **Stale formats in mission docs.** The mission `data-model.md` and spec Key Entities still say
  `freeze/WPnn.md`; A14 replaced that with `fragments/WPnn-freeze.md` (followed).
- **WP12 change requests** arrive only through the lead (WP12 owns no fragment).
- **Out-of-map edits are invisible to an owned-path diff.** Keep them few and listed.
- **Windows.** Gate tests use no file modes, signals or POSIX-only paths.
- **authoritative_surface** is `docs/design/`, the longest prefix shared by six of the seven owned
  entries; `internal/contracttest/gates/**` has no common prefix with them.

## Reviewer Guidance

Per-WP gate (plan.md, adapted by A14 for WP14):
1. `go vet ./...` and `go test ./...` pass, gates included.
2. `contract-test validate` on slice 1 exits 0 with zero errors (no known-red remains);
   `validate --deferred` on slice 4 reports 41 vectors; `run --json` on slice 1 is all pending.
3. The WP touched only its owned files plus the recorded out-of-map edits (`fragments/` deletion, CR
   targets), each with a one-line rationale in the commit message.
4. `freeze.md` has exactly the 61 ids, none `open`, each `closed` row with a location; R-16 and OI-57 as
   F7 states; every CR recorded once as applied, applied by owner, not needed or rejected.
5. Hygiene passes on the whole tree, `kitty-specs/` included.

**Important for the reviewer:** a review diff limited to WP14's owned paths will not show the
out-of-map edits (the deleted `fragments/` files and any CR applied to another WP's file). Review
`git diff <lane base>..HEAD` in full, and compare it with the out-of-map list in the commit message.

Also check: each spliced section against its fragment (no header lines left, no reflow of untouched
text); no SC-006 string in inserted text; the FR-016 notes exact (with U+00A7) and placed per N6; each
gate's seeded control fails; no evidence links in `freeze.md`. The freeze judgment review itself
(SC-007, C-006) is separate and not part of this WP's review.

## Standing rules

```
- Lean rule (C-005): a review finding blocks only if it is likely in normal use, or could lose or
  corrupt data, leak a secret or break security. At most 2 review rounds per checkpoint.
- Never print the process environment: no env, printenv, set, export -p, or os.environ dumps. To check
  one variable, test whether that single named variable is set, without printing its value.
- Public-repository hygiene (C-001): no host, machine or account names, IPs, personal paths, emails,
  session ids, secrets or token paths in any file, commit message or PR text, and do not name the
  private sibling repository. Use generic placeholders.
- Stay inside owned_files. Never write under kitty-specs/.
- No new third-party Go modules (NFR-005). No server, store or launch implementation (C-002, NFR-003).
- Commit messages end with the attribution line your harness requires.
```
