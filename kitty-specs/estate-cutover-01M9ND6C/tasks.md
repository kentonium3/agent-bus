# Tasks: Estate cutover (tranche 1)

Mission: `estate-cutover-01M9ND6C`.
- **Planning base and merge target:** `feat/estate-cutover`. The mission branch is
  `kitty/mission-estate-cutover-01M9ND6C`. The PR into `main` follows the mission review, and the
  target is cutover-ready on 2026-12-17.
- **Scope:** tranche 1 only (plan.md, "Amendment 2026-12-12: tranche 2 becomes a follow-on
  mission"; spec.md, "Amendment 2026-12-12: observer and watchdog moved to a follow-on mission").
  The follow-on mission owns FR-005, FR-006, NFR-003, NFR-007 and SC-004, the observer contracts,
  the observer server and private PR B.

Sources:
- `plan.md` revision 2 and its amendment: the decisions, "Work packages", "Sanctioned out-of-map
  edits", "Freeze rows and size caps by tranche", "Test budget (posture rule 3)", "Risks" and
  "Known limitations";
- `spec.md` including its amendment (the amendment wins where they differ);
- `research.md` (grounding facts with `file:line`, decisions R-1 to R-11, the Codex dispositions);
- `data-model.md`, `contracts/install-skill.md`, `quickstart.md`.

`contracts/message-activity.md` belongs to the follow-on mission. No WP here implements it.

## Work package renumbering (plan.md to this file)

plan.md numbers the tranche-1 WPs as they were before the amendment. This file and the WP prompts
use the new numbers, so read plan.md's references through this table.

| plan.md (old) | tasks (new) | Title |
|---|---|---|
| WP01 | WP01 | Contracts: agent-bus#176 wording and vectors; `install skill` |
| WP03 | WP02 | One role-admission predicate (agent-bus#173) |
| WP04 | WP03 | Wake progress past oversized pages (agent-bus#174) |
| WP05 | WP04 | Held program read without rescans (agent-bus#175) |
| WP06 | WP05 | Participation skill and example check (FR-001) |
| WP07 | WP06 | `install skill` (FR-002) |
| WP08 | WP07 | Fix-forward docs (FR-010 doc part) |
| WP09 | WP08 | Tranche-1 integration and close |
| WP02, WP10, WP11 | - | moved to the follow-on mission |

## Routing and standing rules

- **Implementer:** Codex (profile `implementer-ivan`) implements every WP, non-interactively
  (C-007). Each prompt is self-contained.
- **Reviewers:** Claude (Opus or Sonnet, per the plan's routing) reviews every WP, and is never
  the implementer's model. The review artifact records the model and the date.
  - Two review rounds per checkpoint for code, and one for test-only or tooling fixes.
  - After the cap, the lead decides.
- **Lean posture:** every prompt tells the agent to read the lean-delivery@1 posture file and
  carries the block verbatim.
- **Size caps (lead ruling, ED-13).** Lanes never edit the `internal/buildgate/gates_test.go`
  budget lines.
  - Until WP08, a lane may show `TestSizeGate` red only for the components it grew, and it
    records the measured delta per component in its handoff.
  - WP08 raises each cap by exactly the measured delta, with the reason.
  - Nothing reaches `main` red.
- **Freeze rows (C-005).** WP01 writes D88 and D89 provisionally. WP08 renumbers them after
  `main`'s last row at merge time and re-pins.
- **Every WP before done:**
  - `gofmt -l .` prints nothing;
  - the targeted tests from its prompt pass;
  - the pins it triggers are regenerated;
  - one untagged `go test ./...` passes, except `TestSizeGate` on its own components;
  - `go run ./cmd/hygiene` passes before push.
- **Hygiene:** no local paths, hostnames, IPs or machine labels in any committed file. Issues are
  written as agent-bus#NNN.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Slice-1 surfaces: retry-repeat wording and program-delivery reconcile wording | WP01 | |
| T002 | Amend `msg-program-replay`: reorder-with-repeats replay and changed-multiplicity refusal | WP01 | [P] |
| T003 | Amend `msg-program-isolation`: reconcile by a grantless session gets `forbidden` | WP01 | [P] |
| T004 | Slice-6 `install skill` surfaces text and `install.skill` CLI response schema | WP01 | [P] |
| T005 | Freeze rows D88 and D89, pins, indexes and the real-binary check on the `main` binary | WP01 | |
| T006 | `internal/governance/admission` package: `Admits`, `Entry` and the table test | WP02 | |
| T007 | Replace the three copies; filter types become aliases; every call site uses `Admits` | WP02 | |
| T008 | `TestRoleAdmissionGuard`, plus the sanctioned `serverEdges` hunk | WP02 | |
| T009 | Regression: `msg-program-*` vectors on the real binary; record size deltas | WP02 | |
| T010 | `readInbox`: explicit `limit`, halving at the same `after`, keeping candidates | WP03 | |
| T011 | Per-binding page limit state, logging at limit 1, never skipping | WP03 | |
| T012 | Poller case: later-page overflow; `TestPagingWithAfter` assertion update | WP03 | |
| T013 | Verify, the positive control on `main`, record deltas | WP03 | |
| T014 | `op.HeldScan` and `op.Call.Held` | WP04 | |
| T015 | Allocate one `HeldScan` per held request and share it across snapshots | WP04 | |
| T016 | `programRead`: scan from `max(after, Position)+1`, record the position on empty pages | WP04 | |
| T017 | `program_read_test.go` held scenario and the `longpoll_test.go` wiring row | WP04 | |
| T018 | `TestHeldProgramReadUnrelatedCommits` (NFR-004) and the held vectors | WP04 | |
| T019 | `shared.md`: executable, hat, enrolment, standing, work and discussion | WP05 | |
| T020 | `shared.md`: program messaging (folded), delivery and retry recovery, page recovery, `launch print` | WP05 | |
| T021 | `claude.md` and `codex.md`: frontmatter and provider sections | WP05 | [P] |
| T022 | `TestAgentInstructionCommandsParse` with its positive control; remove the old test | WP05 | |
| T023 | Remove `docs/agents/program-messaging.md`; token budget and secret check | WP05 | |
| T024 | `install.skill` CLI grammar line and its `TestCommandTable` row | WP06 | |
| T025 | Embed the skill sources and render the provider variants deterministically | WP06 | |
| T026 | Inspect the target and check roots: states, symlinks, conflicts, refusals | WP06 | |
| T027 | Preview and apply: staging, backup, publish, restore on failure | WP06 | |
| T028 | Register the handler; result data matches the CLI schema | WP06 | |
| T029 | `TestInstallSkill` through CLI dispatch, with injected rename failure | WP06 | |
| T030 | Windows paths, owner-only files, secret check, size delta | WP06 | |
| T031 | `docs/design/fresh-start.md` (generic fresh-start procedure) | WP07 | [P] |
| T032 | Extend `checkFR016`: the `importer` pattern and `target-design.md`; controls | WP07 | |
| T033 | Superseded notes where the extended gate asks | WP07 | |
| T034 | Verify and review the doc wording for machine-specific detail | WP07 | |
| T035 | Merge every lane; measure deltas; raise the caps by measured delta | WP08 | |
| T036 | Renumber D88 and D89 after `main`'s last row; re-pin | WP08 | |
| T037 | Joined-candidate run: every CI slice gate, tagged suites, buildgate | WP08 | |
| T038 | Record private PR A's merge and the tranche-1 rehearsal receipt (FR-003, FR-004) | WP08 | |
| T039 | Known limitations and the lean audit in the handoff and PR body | WP08 | |

## Phase 1 - Contracts first

### WP01 - Contracts: agent-bus#176 wording and vectors; `install skill`

Prompt: `tasks/WP01-contracts-first.md`. Plan lane A. Priority: P1 (foundation).

- **Summary:**
  - Correct the two slice-1 statements that no longer match the code (FR-010, agent-bus#176).
  - Amend the two program-messaging vectors to pin the corrected behaviour.
  - Publish the `install skill` command contract in slice 6.
  - Write freeze rows D88 and D89 provisionally.
- **Independent test:** `go test ./internal/contracttest/...` and the slice-1 vectorgate on the
  `main` binary are green. The amended vectors document current behaviour, so they pass before any
  code change.
- **Included subtasks:**

T001 Slice-1 surfaces: retry-repeat wording and program-delivery reconcile wording (WP01)
T002 Amend `msg-program-replay`: reorder-with-repeats replay and changed-multiplicity refusal (WP01)
T003 Amend `msg-program-isolation`: reconcile by a grantless session gets `forbidden` (WP01)
T004 Slice-6 `install skill` surfaces text and `install.skill` CLI response schema (WP01)
T005 Freeze rows D88 and D89, pins, indexes and the real-binary check on the `main` binary (WP01)

- **Sketch:** wording, then vectors, then the slice-6 contract, then the freeze rows and pins.
- **Parallel:** T002 to T004 touch different files.
- **Dependencies:** none.
- **Risks:**
  - an amended vector that is red on `main` means the wording is wrong;
  - an unpinned freeze row breaks `TestFreezeRows`.

## Phase 2 - Fixes and features (parallel lanes)

### WP02 - One role-admission predicate (agent-bus#173)

Prompt: `tasks/WP02-role-admission-predicate.md`. Plan lane B. Priority: P1.

- **Summary:** one governance-owned predicate replaces the three copies of program role admission
  (FR-007). An AST guard keeps it single.
- **Independent test:**
  - the admission table test;
  - `TestRoleAdmissionGuard` (positive control: it reports the three copies on `main`);
  - the `msg-program-*` vectors on the real binary.
- **Included subtasks:**

T006 `internal/governance/admission` package: `Admits`, `Entry` and the table test (WP02)
T007 Replace the three copies; filter types become aliases; every call site uses `Admits` (WP02)
T008 `TestRoleAdmissionGuard`, plus the sanctioned `serverEdges` hunk (WP02)
T009 Regression: `msg-program-*` vectors on the real binary; record size deltas (WP02)

- **Dependencies:** none.
- **Risks:**
  - an alias that changes a JSON tag or a wire shape;
  - guard false positives.

### WP03 - Wake progress past oversized pages (agent-bus#174)

Prompt: `tasks/WP03-wake-oversized-pages.md`. Plan lane B. Priority: P1.

- **Summary:** the wake poller halves its page size at the same cursor on `response_too_large`,
  keeps earlier candidates, and never skips (FR-008, NFR-005, ED-2, ED-3).
- **Independent test:** one `poller_test.go` case with a later-page overflow. It stalls on `main`,
  and after the fix every delivery is woken exactly once.
- **Included subtasks:**

T010 `readInbox`: explicit `limit`, halving at the same `after`, keeping candidates (WP03)
T011 Per-binding page limit state, logging at limit 1, never skipping (WP03)
T012 Poller case: later-page overflow; `TestPagingWithAfter` assertion update (WP03)
T013 Verify, the positive control on `main`, record deltas (WP03)

- **Dependencies:** none.
- **Risk:** a lost candidate or a skipped delivery when the page size changes mid-pass.

### WP04 - Held program read without rescans (agent-bus#175)

Prompt: `tasks/WP04-held-read-scan-position.md`. Plan lane B. Priority: P2.

- **Summary:** a held `program.read` keeps a private scan position across empty snapshots of one
  request. The public cursor is unchanged, and access is rechecked every snapshot (FR-009, NFR-004,
  ED-5).
- **Independent test:**
  - the held scenario in `program_read_test.go` (`Examined == 100`, then revocation);
  - `TestHeldProgramReadUnrelatedCommits` (wait + 1 s with 100 unrelated commits).
- **Included subtasks:**

T014 `op.HeldScan` and `op.Call.Held` (WP04)
T015 Allocate one `HeldScan` per held request and share it across snapshots (WP04)
T016 `programRead`: scan from `max(after, Position)+1`, record the position on empty pages (WP04)
T017 `program_read_test.go` held scenario and the `longpoll_test.go` wiring row (WP04)
T018 `TestHeldProgramReadUnrelatedCommits` (NFR-004) and the held vectors (WP04)

- **Dependencies:** none.
- **Risk:** an advanced position must never bypass the access recheck.
- **Cut order:** this WP may move to the follow-on PR at the noon checkpoint on 12-15 (plan.md,
  "Critical path"). That needs the lead's SC-005 approval.

### WP05 - Participation skill and example check (FR-001)

Prompt: `tasks/WP05-participation-skill.md`. Plan lane C. Priority: P1.

- **Summary:** one `agent-bus` skill in Claude and Codex variants, with shared Go mechanics. The
  program-messaging guidance is folded in, and every runnable example is grammar-checked.
- **Independent test:** `TestAgentInstructionCommandsParse` (positive control: a planted
  `agent-bus work defer` line and an unknown flag are both reported).
- **Included subtasks:**

T019 `shared.md`: executable, hat, enrolment, standing, work and discussion (WP05)
T020 `shared.md`: program messaging (folded), delivery and retry recovery, page recovery, `launch print` (WP05)
T021 `claude.md` and `codex.md`: frontmatter and provider sections (WP05)
T022 `TestAgentInstructionCommandsParse` with its positive control; remove the old test (WP05)
T023 Remove `docs/agents/program-messaging.md`; token budget and secret check (WP05)

- **Dependencies:** none.
- **Risks:**
  - a command or flag the binary lacks;
  - Python restart guidance;
  - a skill too long to load cheaply (budget: about 6,000 tokens per rendered variant).

### WP06 - `install skill` (FR-002)

Prompt: `tasks/WP06-install-skill.md`. Plan lane C. Priority: P1.

- **Summary:** a local command that previews, refuses conflicts and shadows, replaces only with
  the old content's SHA-256, stages and restores on failure, and is byte-identical on a second run
  (FR-002, NFR-001, NFR-002, ED-11).
- **Independent test:** `TestInstallSkill` through CLI dispatch.
- **Included subtasks:**

T024 `install.skill` CLI grammar line and its `TestCommandTable` row (WP06)
T025 Embed the skill sources and render the provider variants deterministically (WP06)
T026 Inspect the target and check roots: states, symlinks, conflicts, refusals (WP06)
T027 Preview and apply: staging, backup, publish, restore on failure (WP06)
T028 Register the handler; result data matches the CLI schema (WP06)
T029 `TestInstallSkill` through CLI dispatch, with injected rename failure (WP06)
T030 Windows paths, owner-only files, secret check, size delta (WP06)

- **Dependencies:** WP01 (the schema) and WP05 (the embedded files).
- **Risks:**
  - a backup that becomes a second visible skill;
  - symlinks;
  - Windows owner-only files;
  - a half-replaced tree.

### WP07 - Fix-forward docs (FR-010 doc part)

Prompt: `tasks/WP07-fix-forward-docs.md`. Plan lane B. Priority: P3.

- **Summary:** the superseded-note gate covers "importer" and `target-design.md`, notes are added
  where it asks, and a generic fresh-start procedure is published (FR-010, C-001, C-004).
- **Independent test:** `TestFR016` with its existing controls plus an importer control.
- **Included subtasks:**

T031 `docs/design/fresh-start.md` (generic fresh-start procedure) (WP07)
T032 Extend `checkFR016`: the `importer` pattern and `target-design.md`; controls (WP07)
T033 Superseded notes where the extended gate asks (WP07)
T034 Verify and review the doc wording for machine-specific detail (WP07)

- **Dependencies:** none.
- **Risk:** machine-specific detail in a public doc.
- **Cut order:** this WP may move to the follow-on PR at the noon checkpoint on 12-15.

## Phase 3 - Integration

### WP08 - Tranche-1 integration and close

Prompt: `tasks/WP08-integration-close.md`. Plan lane A. Priority: P1.

- **Summary:**
  - merge every lane;
  - raise the caps by measured delta;
  - renumber D88 and D89;
  - run the joined candidate;
  - record private PR A's merge and the tranche-1 rehearsal as FR-003 and FR-004 evidence;
  - write the known limitations and the lean audit.
- **Independent test:** every CI slice gate, the tagged suites and the buildgate tests are green
  on the joined candidate.
- **Included subtasks:**

T035 Merge every lane; measure deltas; raise the caps by measured delta (WP08)
T036 Renumber D88 and D89 after `main`'s last row; re-pin (WP08)
T037 Joined-candidate run: every CI slice gate, tagged suites, buildgate (WP08)
T038 Record private PR A's merge and the tranche-1 rehearsal receipt (FR-003, FR-004) (WP08)
T039 Known limitations and the lean audit in the handoff and PR body (WP08)

- **Dependencies:** WP01 to WP07.
- **Risks:**
  - `main` moves, so the freeze numbers shift;
  - private PR A slips past WP08.

## Dependencies and lanes

```
WP01 -> WP06
WP05 -> WP06
WP01, WP02, WP03, WP04, WP05, WP06, WP07 -> WP08
WP02, WP03, WP04, WP05, WP07: no dependencies
```

Plan lanes (the computed lanes are in `lanes.json` after finalize):
- **A:** WP01 on Sun 12-13, then WP08 from Tue 12-15 noon.
- **B:** WP02 and WP03 on Sun, WP04 and WP07 on Mon.
- **C:** WP05 on Sun, WP06 on Mon.

Critical path: WP05, then WP06, then its review, then WP08, then the mission and post-merge
reviews, fixes, the PR with three-OS CI, and the merge.

**MVP:** WP01 and WP02 to WP04, which carry the four agent-bus review findings.


## Amendment 2026-12-12 (evening): WP06 canceled

Ruling: the program lead, 2026-12-12 19:04Z ("Rulings: defer WP06 (A) and off-path items (B)"), under Kent's decision D5 (cutover on 2026-12-13). WP06 (`install skill`, FR-002) is canceled here and moves to the follow-on mission; see the matching amendment at the end of spec.md. WP08 no longer waits on WP06. Its rehearsal (T038) drops the four skill-install checks (preview, apply, unchanged rerun, shadow refusal) and installs the WP05 skill files by plain copy. Enrolment by the skill alone is still exercised. WP01 keeps the D89 `install skill` contract.

### Correction 2026-12-12 (evening), per the lead's ruling 19:04Z (WP06 deferred)

Canceled or moved to the follow-on mission by the amendment above. The passages stay as
registered text; read them through this list:
- the **"WP06 - `install skill` (FR-002)"** section: canceled; the follow-on mission owns it;
- **T024 to T030** (Subtask Index rows and the WP06 list): canceled with WP06;
- the critical-path text **"WP05, then WP06, then its review, then WP08"**: now WP05 and WP07
  approved, then WP08, then the mission and post-merge reviews, fixes, the PR and the merge;
  the dependency lines `WP01 -> WP06` and `WP05 -> WP06` and lane C's "WP06 on Mon" lapse with it;
- WP08's **"Dependencies: WP01 to WP07"**: now WP01 to WP05 and WP07. WP08's frontmatter still
  lists WP06; the canceled dependency is treated as satisfied (WP08 prompt, evening correction);
- the **WP05 prompt's references to WP06** embedding, splitting or rendering its files: for this
  mission the cutover sheets assemble the files by plain copy (quickstart.md, evening note); WP06's
  renderer is follow-on work.
