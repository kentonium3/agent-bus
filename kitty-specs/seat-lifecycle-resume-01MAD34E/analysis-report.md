---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: seat-lifecycle-resume-01MAD34E
mission_id: 01MAD34E7H562JDEADZWFKCZ7N
generated_at: '2026-12-21T21:12:30.300564+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/seat-lifecycle-resume-01MAD34E-coord/kitty-specs/seat-lifecycle-resume-01MAD34E/spec.md
    sha256: 8ddefa062dee927a4a17adf28e39e1f3673c4aea5c73cadcf32488e8f17a70d0
  plan.md:
    path: .worktrees/seat-lifecycle-resume-01MAD34E-coord/kitty-specs/seat-lifecycle-resume-01MAD34E/plan.md
    sha256: 12c0f70bc93a9489e73b4cdc14a9dd0504d089b1e68d2b42561557d41edb911d
  tasks.md:
    path: .worktrees/seat-lifecycle-resume-01MAD34E-coord/kitty-specs/seat-lifecycle-resume-01MAD34E/tasks.md
    sha256: 70ef49cd2d7f27ab14152233ab690aac3a9b197374353bdf620937dd39f0e4f3
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: blocked
issue_counts:
  high: 2
  medium: 6
  critical: 0
  low: 7
  info: 0
findings:
- id: F1
  severity: high
  category: inconsistency
  summary: WP03 and WP04 do not depend on WP02, yet each one's DoD and independent test need WP02's vectors and runner. The DAG also lets behaviour land before its black-box vectors (charter P2; contract-deltas 'Order').
- id: F2
  severity: high
  category: inconsistency
  summary: D-2's returned_at session field is missing from WP01's schema step, WP03's format-5 record, shape and migration, and WP04's return steps. The closed record (and mission C's format 6) would be built without it.
- id: F3
  severity: medium
  category: ambiguity
  summary: WP04 T016 holdEnd says 'write `retirement`'. That reads as setting the new retirement record field at gone, but data-model sets that field only when the session retires.
- id: F4
  severity: medium
  category: coverage
  summary: NFR-001 (admin constants unreachable by flag, policy, skill or MCP) has no owning check in quickstart.md; only WP04's Done-when names it.
- id: F5
  severity: medium
  category: coverage
  summary: FR-011 (wake takes the resume path from gone or a resumable retirement, no re-prompt) maps only to lx-away-return-write, which is not a wake test. WP09 T039 step 7 is a check with no test.
- id: F6
  severity: medium
  category: coverage
  summary: Quickstart row 22 names a skill golden test that does not exist. Its substitute, TestAgentInstructionCommandsParse, only parses commands and does not guard FR-014's 'no rule' risk, and WP10 makes the assertion optional.
- id: F7
  severity: medium
  category: coverage
  summary: WP08 T033 step 6 widens acknowledgeContinuity to rule-retired sessions (a security-relevant authority path), but no negative vector or Go test exercises that path.
- id: F8
  severity: medium
  category: inconsistency
  summary: plan.md Charter Check says the post-merge review is 'Codex at xhigh'. Codex gpt-6.2-astra implements every WP, and tasks.md requires 'a model that wrote none of the code'.
- id: F9
  severity: low
  category: inconsistency
  summary: tasks.md D-5 says WP04 declares the away-note lapse call. WP04 T016 and tasks.md's WP06 section put that call site in WP06 as an out-of-map edit to expiry.go.
- id: F10
  severity: low
  category: inconsistency
  summary: Several prompts label owned files as unowned or out-of-map (WP04 api.go, observe.go; WP09 notify.go; WP02's slice-4/4a/5 contract-tests.md), or misstate tasks.md (WP01 'lists none'; WP10 'WP08 owns internal/cli').
- id: F11
  severity: low
  category: inconsistency
  summary: WP01's T001 heading still says 'storage-meta format pin 5' and its Context mentions 'if the lead keeps the format pin in this WP'; D-1 (step 5) keeps the pin at 4.
- id: F12
  severity: low
  category: inconsistency
  summary: D-3 gives WP10 the redraw of e-a-sessions-life.svg, but WP10 T043 says 'Raise the diagram itself with the lead'.
- id: F13
  severity: low
  category: inconsistency
  summary: The M-1 expectation in WP10 T044 (and quickstart) says 'no prompt' and also 'at most one confirm prompt' (NFR-002).
- id: F14
  severity: low
  category: inconsistency
  summary: FR-007 still says a revoked credential is refused with a join-fresh command; A-6 routes revocation to credential recovery, and FR-007 carries no amendment marker.
- id: F15
  severity: low
  category: coverage
  summary: join-resume-away asserts rotation and an incarnation bump but not that the pre-rotation bearer is then refused (the 'superseded credential' half of WP08's security property).
---

## Specification Analysis Report

Mission `seat-lifecycle-resume-01MAD34E`, coordination worktree at `7883f0c7`. I'm an independent analyst and did not write these artifacts. I read spec.md (A-1..A-6), plan.md, research.md (R-11..R-17), data-model.md, contracts/contract-deltas.md, quickstart.md, tasks.md (D-1..D-5), WP01..WP10, lanes.json and the charter. Rulings A-1..A-6 and D-1..D-5 are treated as binding and are not relitigated.

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|----|----------|----------|-------------|---------|----------------|
| F1 | Inconsistency / ordering | HIGH | tasks.md:21, :345, dependency graph :337-341; WP03 frontmatter `dependencies: [WP01]`, WP03:291, :299, :307; WP04 frontmatter `[WP03]`, Test Strategy ("WP02 wrote them"); lanes.json lane-c depends only on lane-a; contract-deltas.md "Order" | tasks.md says "WP01 and WP02 land every schema and vector before the behaviour" and then "WP02 runs alongside WP03 and WP04". WP03's lane is cut from WP01 alone, so it cannot contain WP02's runner flag or vectors. WP03's DoD ("WP03's pending markers are removed and those vectors pass", "Pass WP02's format-4 flag") and WP04's independent test (the K-3 vectors) cannot be met from those bases. The DAG also lets WP03 and WP04 merge before their black-box vectors exist. That would break charter P2 and the contract-deltas rule that each WP's vector lands before its implementation. I rated this high, not critical, because the DAG permits the out-of-order landing but doesn't require it. | Add WP02 to WP03's dependencies (WP04 then inherits it), or move marker removal and vector runs out of WP03/WP04 DoD. The first keeps P2 and is a one-line change. |
| F2 | Inconsistency | HIGH | tasks.md:33 (D-2: "WP01 adds the schema, WP03 the field, WP04 the write and WP05 the read"); data-model.md:23; contract-deltas K-1; WP01 T001 (:138 "the three new session record members", :143); WP03 format-5 record block (:100-112), T012 (:162-165), T013 backfill (:199); WP04 only at :393; WP05:174-175 ("If WP01 and WP03 didn't add it, stop") | The `returned_at` field is required by D-2, data-model and K-1, but WP01 and WP03 enumerate exactly three new members and omit it. The record is closed and its members required-nullable, so following WP01 and WP03 as written yields a format-5 store, schema and migration without `returned_at`. WP05 then has to stop, and mission C would build format 6 on the wrong record. Leased-claim inactivity after a return (R-16 item 4, quickstart row 1) depends on it. | Add `returned_at` (nullable time) to WP01 T001 steps 2-3, WP03's format-5 record block, T012 shape and T013 backfill (`returned_at: null`), and to WP04 T017 step 2's return list. |
| F3 | Ambiguity | MEDIUM | WP04:176 (T016 holdEnd: "delete `away_hold` and write `retirement`"); data-model.md:21, :56, :64 | `retirement` is now both a rule or deadline name and a new record field (`{cause, at}`, set only when retiring). At hold end, data-model writes `retire_deadline` and the retirement deadline entry, not the record field. Setting the field at gone would misclassify gone sessions for WP08's resume decision. | Reword: "delete `away_hold`, write the `retirement` deadline index entry at `retire_deadline`; leave the `retirement` record field null". |
| F4 | Coverage | MEDIUM | spec NFR-001; quickstart.md table (no row); WP04 Done-when :40 | No automated or named owning check proves that no flag, policy member, skill text or MCP tool reaches `AwayHold`/`ResumeWindow`. | Name the owner: a WP04 review check, or one line in WP10's optional skill assertion (F6) plus a grep in the WP04 hand-in. Record it in quickstart. |
| F5 | Coverage | MEDIUM | spec FR-011; quickstart row 5; WP09 T039 step 7, Validation | The FR-011 halves "no re-prompt after an away return" and "wake takes the resume path from gone or a resumable rule retirement" have no wake-layer owning test. Row 5 is a CLI vector, and the WP09 supervisor tests cover only refusal reporting. | Add one wake supervisor test: a heartbeat answered `session_expired` (resumable retired) drives the existing continuity join and continues with no prompt. Or record in quickstart that `join-resume-retired-window` plus the existing gone-rejoin supervisor test own it. |
| F6 | Coverage | MEDIUM | quickstart row 22; tasks.md:330; WP10:113, T042 Edge cases | The named "skill golden test" doesn't exist. `TestAgentInstructionCommandsParse` checks only that commands parse, not that the skill text carries no rule or duration (FR-014, C-004, NFR-001). The assertion that would guard it is optional. | Make WP10's one assertion (the skill files name neither the hold nor the window value) required, and fix the row 22 name in quickstart. |
| F7 | Coverage (security) | MEDIUM | WP08 T033 step 6 (:168); quickstart rows 11a-16; WP08 Reviewer Guidance | The widened `acknowledgeContinuity` is a second entry to the resume authority path. Every listed negative (`join-resume-wrong-session`, `-revoked-base`, `-after-removal`, `-retired-past-window`) drives `session join`. Nothing proves that the acknowledgement path refuses a deliberate, past-window or slot-taken retired session through the shared decision. | Add one membership Go test: acknowledgement continuity on a deliberately retired session and on a past-window session yields the `session_retired` refusal (or recovery) and rotates nothing. |
| F8 | Inconsistency | MEDIUM | plan.md:64 (Charter Check, Review rule); tasks.md:16-18; charter "Review rule" | plan.md says the post-merge review is "Codex at xhigh effort", and Codex gpt-6.2-astra implements every WP. tasks.md says the post-merge reviewer is "a model that wrote none of the code", which is the correct reading of the charter's independence rule. | Align plan.md:64 with tasks.md, naming a non-implementing model for the post-merge review. |
| F9 | Inconsistency | LOW | tasks.md:36 (D-5); tasks.md:253; WP04:120-124, :70; WP06:33-36 | D-5 says WP04 declares "the away-note lapse call". The WP prompts agree with each other that WP06 adds it out-of-map in `expiry.go`. Only D-5 differs. | Amend D-5's wording, or move the call to WP04. Either is fine, as long as both prompts agree. |
| F10 | Inconsistency | LOW | WP04:134, T017 Files (api.go "no owner"/out-of-map) vs WP04 owned_files; WP01 T002 note (observe.go "No WP owns it"); WP09 T039 Files (notify.go out-of-map) vs owned_files; WP02:104-106 (slice-4/4a/5 contract-tests.md "no owner") vs owned_files; WP01:113 ("tasks.md lists none") vs tasks.md:110; tasks.md:330 and WP10 ("WP08 owns `internal/cli`") | The ownership labels in the prose drift from the frontmatter and lanes.json. There is no real overlap: lanes.json write scopes are disjoint. The risk is spurious add-history records, or an implementer hesitating. | Correct the prose. `internal/cli/agent_instructions_test.go` has no owner. |
| F11 | Inconsistency | LOW | WP01 T001 heading (:134) and Context (:115) | The leftover "format pin 5" wording contradicts D-1, which step 5 states correctly. | Drop "storage-meta format pin 5" from the heading, and the conditional in Context. |
| F12 | Inconsistency | LOW | tasks.md:34 (D-3); WP10:188 | D-3 says WP10 redraws the diagram; WP10 T043 says to raise it with the lead. | Follow D-3: redraw in T043. |
| F13 | Inconsistency | LOW | WP10:235; quickstart M-1 step 4; spec NFR-002 | "No prompt" and "at most one confirm prompt" are stated together. | State the NFR-002 bound (at most 1) as the pass criterion, and "no prompt" as expected. |
| F14 | Inconsistency | LOW | spec.md:134 (FR-007); spec.md:204 (A-6) | FR-007 says revocation is refused with a join-fresh command. A-6 sends revocation to credential recovery, but FR-007 has no amendment marker. | Add "(amended 2026-12-21, A-6)" to FR-007. |
| F15 | Coverage (security) | LOW | contract-deltas K-7; WP02 T010; WP08 T033 Validation | `join-resume-away` doesn't assert that the bearer from before the rotation is refused afterwards. Existing rotation tests probably cover the mechanism, so this is low. | Add one assertion step to `join-resume-away`. |

**Coverage Summary Table:**

| Requirement Key | Has Task? | Task IDs | Owning check (quickstart) | Notes |
|-----------------|-----------|----------|---------------------------|-------|
| FR-001 lapse-makes-away | Yes | WP03, WP04, WP05 (T012, T016, T022) | rows 1, 2 | |
| FR-002 one-away-note | Yes | WP01, WP06 (T003, T026-T029) | row 9 | paired gone alarm in `work-away-no-alarm` |
| FR-003 away-returns-by-itself | Yes | WP04 (T017, T018) | rows 3-6, 6a | |
| FR-004 hold-ends-in-gone | Yes | WP04, WP05 (T016, T022) | rows 1, 6a, 7 | |
| FR-005 gone-resumes | Yes | WP08 (T033) | rows 11, 11a | F15 |
| FR-006 rule-retired-within-window | Yes | WP08 (T033-T035) | rows 13, 14 | A-1 |
| FR-007 deliberate-no-resume | Yes | WP04, WP08 (T021, T035, T037) | row 16 | F14 |
| FR-008 commitments-pause | Yes | WP07 (T030-T032) | row 10 | the several-holders case is a WP07 Go test |
| FR-009 away-visible | Yes | WP01, WP03, WP05 | rows 2, 21 | |
| FR-010 lead-ends-hold | Yes | WP04, WP05 (T019, T023) | rows 17, 21 | |
| FR-011 wake-follows-state | Yes | WP09 (T039) | row 5 (not wake) | F5 |
| FR-012 attach-exact-command | Yes | WP09 (T039) | row 19 | |
| FR-013 expiry-next-step-resume | Yes | WP01, WP09 (T003, T038, T041) | rows 12, 18 | |
| FR-014 skill-names-resume | Yes | WP10 (T042) | row 22 (named test absent) | F6 |
| NFR-001 admin-settings | Yes | WP04 (T016) | none | F4 |
| NFR-002 lid-close-acceptance | Yes | WP10 (T044) | M-1 | F13 |
| NFR-003 no-regression | Yes | WP10 (T044) | CI | |
| NFR-004 store-compat | Yes | WP02, WP03 (T006, T011, T013, T015) | row 20 | F1 affects order |
| NFR-005 bounded-transitions | Yes | WP04 (T016, T020) | rows 7, 8 | |
| C-001 wording | Yes | WP01 | review | |
| C-002 seam-with-mission-C | Yes | WP10 (T044), WP03, WP04, WP08 hand-ins | review | |
| C-003 commitments-seam | Yes | WP07 (T031) | row 10 | |
| C-004 directive-6 | Yes | WP09 | row 18 | |
| C-005 lean-no-new-codes | Yes | WP01 | review | |
| C-006 warnings | Yes | WP09, WP10 (T044 step 7) | review | |
| SC-001 | Yes | WP02, WP10 | rows 1, 9; M-1 | |
| SC-002 | Yes | WP03, WP08 | rows 11, 13 | |
| SC-003 | Yes | WP08 | rows 14, 16 | A-1 |
| SC-004 | Yes | WP02, WP09 | row 18 | |
| SC-005 | Yes | WP02, WP04, WP05 | row 17 | A-3 |

**Security property of the widened join (WP04, WP08).** The rejection set covers a wrong session's bearer, a revoked base with a still-resolvable session bearer, removal after rule retirement (with the readback), past the window, a slot taken, a conversation taken across scopes, the tagged-refusal pass-through at the gate (a WP04 pipeline test), no base retransmission in the CLI, and exact-entry binding clearing. Stale epoch stays with the existing issuer tests (R-17 3n, ruled). The gaps are F7 (acknowledgement-continuity entry) and F15 (no post-rotation refusal of the old bearer). Neither leaves the main `session join` path untested.

**Data model vs WP prompts.** The only substantive contradictions are F2 (`returned_at`) and F3 (the overloaded `retirement` name). WP04 T019 step 6 correctly records that the publication-driven note supersedes R-14 #12's "close the note episode".

**Charter Alignment Issues:** No direct charter MUST violation. F1 is a latent P2 (contracts first) risk: the DAG lets WP03 and WP04 land before WP02's black-box vectors. Every WP prompt quotes the lean-delivery posture verbatim, and the third post-plan round was the lead's scoped decision after the two-round cap (R-16), which the charter's Lean rule allows. P3 single writer holds: lanes.json write scopes are disjoint, and cross-owner edits are declared as out-of-map with add-history (F10 is label drift only).

**Unmapped Tasks:** None. Every T001..T044 maps to a K-row, an IC and at least one requirement.

**Metrics:**

- Total Requirements: 30 (FR 14, NFR 5, C 6, SC 5)
- Total Tasks: 44 subtasks in 10 work packages
- Coverage % (requirements with >=1 task): 100%
- Requirements with a named automated or manual owning check: 25 of 30. NFR-001 has none (F4). C-001, C-002, C-005 and C-006 are checked by review only, which is acceptable for governance constraints.
- Ambiguity Count: 1 (F3)
- Duplication Count: 0
- Critical Issues Count: 0
- High Issues Count: 2

**Next Actions:**

- The verdict is **blocked** (2 high). Both fixes are small edits to the tasks artifacts, with no change to the plan:
  - F1: add WP02 to WP03's `dependencies`, then recompute the lanes with the tasks finalize step. Or drop WP02-dependent items from the WP03/WP04 DoD.
  - F2: add `returned_at` to WP01 T001, WP03's format-5 record, T012 and T013, and WP04 T017 step 2.
- Fold the medium items cheaply: F3 is a rewording; F4, F5, F6 and F7 each need one named test or one quickstart line; F8 is a one-line plan correction.
- The low items can be folded in with the same edit, or left as notes.
- Re-run `/spec-kitty.analyze` after the edits, because the recorded report goes stale when tasks change.

Should all of these findings be addressed before implementation? I can suggest exact remediation edits for whichever findings you want to resolve. Nothing has been edited.
