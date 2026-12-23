---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: declared-waits-01MACX25
mission_id: 01MACX25PDD1WGFED6XGV5ZJH9
generated_at: '2026-12-21T21:18:58.244551+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/declared-waits-01MACX25-coord/kitty-specs/declared-waits-01MACX25/spec.md
    sha256: c071643d16f2d2f1e918af3be384b0ed7c79c15bdfd8065308dd91f372bbc3ef
  plan.md:
    path: .worktrees/declared-waits-01MACX25-coord/kitty-specs/declared-waits-01MACX25/plan.md
    sha256: 77b1ed508d3b9a40cba7a028e910a6c6038f1e5c2a472f9c63a934f7d58851b1
  tasks.md:
    path: .worktrees/declared-waits-01MACX25-coord/kitty-specs/declared-waits-01MACX25/tasks.md
    sha256: 04da4ab1dc4f6a52a11ebe52eb17a1a29595d8d75c841f73f5c809bdfe51010f
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  critical: 0
  medium: 0
  high: 0
  low: 7
  info: 0
findings:
- id: C2
  severity: low
  category: underspecification
  summary: 'Residue on T041-T043 ownership: internal/messaging/messages.go is edited by WP03 and WP04 before its owner WP06 (tasks.md says the first editor owns), T042 does not say whether recipient_role, cause and actions are required members, and the WP03/WP04 size estimates predate T041-T043 (left as they are by decision; the size gate measures actuals).'
- id: I8
  severity: low
  category: inconsistency
  summary: "plan.md keeps unmarked policy-cap text after the agent-bus#252 ruling: Storage, Testing and Test budget (governance digest rows), IC-01 owning checks, the WP01 owned-files row, and IC-02's limit_reached."
- id: I9
  severity: low
  category: inconsistency
  summary: "Residual unmarked wording: research.md 'refused by standing like any write', plan 'Review order' (each WP gets a Codex review), contracts/surfaces.md 'next free D-number', WP06 T038 step 1 (ratchet excepts capacity steps only), next_step commands without --conversation, and older spec/data-model wording (inherited count, wait_renewals names)."
- id: I10
  severity: low
  category: inconsistency
  summary: "#257 handling differs between prompts: WP01 (approved) used the existing warning helper; WP03 T042 says new wait warnings use #257's contract.Warning{Code, Command} type, with no condition on #257 being on main. The 'Start now' rule is in WP01 only, and WP02 also emits the warning."
- id: A1
  severity: low
  category: ambiguity
  summary: tasks.md 'Calls made in this breakdown (confirm or overrule)' lists 13 calls; only call 3 carries a recorded ruling, and call 1 does not list the Requests.Leased method added since.
- id: I11
  severity: low
  category: inconsistency
  summary: "Reference slips: the integration rule cites 'WP01 T004' for the placeholders (they are in T003); WP06 T037 cites 'spec IC-06' (it is in the plan); docs/reviews/directive-6-2026-12-21.md is cited by FR-015..017 but is not on this branch (PR #255)."
- id: N5
  severity: low
  category: inconsistency
  summary: WP02's implementation rulings (delivery optional on the wait.declare request, data.latest_deadline on deadline_too_far) are recorded only in WP02; WP01 T001's wait_subject wording, data-model.md and contracts/surfaces.md carry no dated marker. WP01 and WP02 are approved, so no later WP builds from the old wording.
---

## Specification Analysis Report

Mission `declared-waits-01MACX25`, delta re-check, read-only, at coordination-worktree HEAD `9c391107` (it contains the WP02 rulings section; the request named `ea2508b`, and I found no other planning-artifact change since `30efbab4`). This report replaces the earlier ones.

### Delta since `30efbab4`: WP02 "Rulings made during implementation (2026-12-21)"

**Do the rulings contradict anything WP03 to WP06 rely on? No.**

| Ruling | What later WPs rely on | Result |
|--------|------------------------|--------|
| `data.latest_deadline` on `deadline_too_far` | WP03 to WP06 name `deadline_too_far` nowhere; their vectors declare with deadlines inside the cap. WP06 T035's skill text says only "refused with the next step". | No conflict. It stays inside `request_invalid` data, so the envelope's fixed message is untouched. |
| Request-only declare; `subject.delivery` optional on the request, resolved through `Requests.Holder` | WP04 `Released` and the hold checks, WP01's `Held` / `OpenWaits`, `work.read.waits` and WP06 `Waiting` all match on the **stored** `subject.delivery`. | No conflict: the ruling says the stored wait and the view always carry the resolved delivery. It also matches the CLI in surfaces.md and quickstart.md, which never had a `--delivery` flag. |
| `+DURATION` resolved in `internal/cli/attempts.go` before the retry intent is recorded | WP06 T035 skill commands and the parse minimum use `+DURATION` forms; WP03 and WP04 vectors are HTTP. | No conflict. `internal/cli/attempts.go` exists. |

**Is the WP01 wording where `delivery` was required marked as superseded? No, and it does not matter for the build.** WP01 T001 step 1 still defines `wait_subject` as `{request, delivery}` with no marker. WP01 and WP02 are approved and implemented, and the ruling is recorded in WP02. The stored record and `wait_view` still require `delivery`, so the wording stays true for everything WP03 to WP06 read. Only the request schema differs. I kept it as a low record-keeping finding (N5).

No requirement lost coverage: all 33 keep at least one task.

### Status of earlier findings

Fixed and still fixed: I1, I2, I3, I4, I5, I6, I7, C1, U1, U2, U3, N1, N2, N3. Dropped as spent: N4 (a numbering and listing nit in WP02's prompt; WP02 is now approved). Open, all low: C2, I8, I9, I10, A1, I11. New, low: N5.

### Findings

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|----|----------|----------|-------------|---------|----------------|
| C2 | Underspecification | LOW | tasks/WP03 "Sanctioned shared edits" (T042 line), T042 step 2; tasks/WP04 T043 sanctioned line; tasks.md "Shared-file ownership" | `messages.go` is "WP06 owns it later" while WP03 and WP04 edit it first. T042 does not state whether `recipient_role`, `cause` and `actions` are required. Size estimates predate T041-T043 (accepted). T042's new `alert_command` def moves the common-definition count pin in `internal/wake/tools_test.go`, which is not in WP03's list. | Optional: add a tasks.md ownership row for `messages.go`; state the requiredness in T042. |
| I8 | Inconsistency | LOW | plan.md Storage, Testing, IC-01 owning checks, IC-02, Test budget, WP01 table row | Unmarked policy-cap and `limit_reached` text. WP01 says its prompt wins. | Mark or strike. |
| I9 | Inconsistency | LOW | research.md L112; plan.md "Review order"; contracts/surfaces.md L3, L8; tasks/WP06 T038 step 1; WP01 T001 step 3; spec.md US3 scenario 3, US5, Key Entities; data-model.md L38, L73 | Wording that current rulings replaced, without markers. None changes what a WP builds. | Mark or reword in one pass. |
| I10 | Inconsistency | LOW | tasks/WP01 rules ("Start now; #257 lands later"); tasks/WP03 T042 step 1 | WP01 is approved on the existing helper. T042 tells WP03 to use #257's `contract.Warning{Code, Command}` for wait warnings without saying what to do if #257 is not yet on `main`. | Copy the rule to every WP; make T042's sentence conditional on #257 being on `main`. |
| N5 | Inconsistency | LOW | tasks/WP01 T001 step 1 (L161); data-model.md `subject`; contracts/surfaces.md `wait.declare` row and refusals; tasks/WP02 "Rulings made during implementation" | The two contract-visible rulings (optional `delivery` on the request, `data.latest_deadline`) are in WP02 only. The planning contract documents do not mention them. Nothing later builds from the old wording. | Optional: add one dated line to surfaces.md and data-model.md, or leave the WP02 section as the record. |
| A1 | Ambiguity | LOW | tasks.md "Calls made in this breakdown" | Twelve calls await confirmation; `Leased` is not in call 1. | Record the confirmation and add `Leased`. |
| I11 | Inconsistency | LOW | Integration-check rule in every WP; tasks/WP06 T037 step 3; spec.md FR-015..FR-017 | "WP01 T004" should be T003; "spec IC-06" should be plan IC-06; the Directive 6 review document is not on this branch. | Fix the two references. |

**Coverage Summary Table:**

| Requirement Key | Has Task? | Task IDs | Notes |
|-----------------|-----------|----------|-------|
| FR-001 existing-contract-preserved | Yes | size-gate and validation tasks, T038 | |
| FR-002 declare-on-request | Yes | T001-T005, T022, T023 | |
| FR-003 declare-on-commitment | Yes | T001-T005, T016 | |
| FR-004 report-external-event | Yes | T007, T009, T012 | |
| FR-005 automatic-meet-and-fail | Yes | T010, T018, T023 | |
| FR-006 operator-decision-meets | Yes | T008, T012 | |
| FR-007 clear | Yes | T008, T018, T023 | |
| FR-008 expiry-enters-quiet | Yes | T015, T017, T018, T022, T023 | |
| FR-009 suspend-dont-close | Yes | T016, T018, T023 | |
| FR-010 bounded-deadlines-renewals | Yes | T002, T004, T008 | |
| FR-011 read-waits | Yes | T004, T018, T025, T034 | |
| FR-012 capacity-and-commitments-follow-d97 | Yes | T028-T031, T040 | |
| FR-013 skill-text | Yes | T035 | |
| FR-014 commitments-cleanup | Yes | T036 | |
| FR-015 read-shows-next-stage | Yes | T041 | |
| FR-016 alerts-say-who-why-command | Yes | T042 | C2 |
| FR-017 progress-recorded-for | Yes | T043 | |
| NFR-001 to NFR-008 | Yes | as in tasks.md coverage table | |
| C-001 to C-008 | Yes | rules in every WP | |
| SC-001 to SC-006 | Yes | T026, T019, T012, T012, T019, T030/T038/T040 | |

**Charter Alignment Issues:** none.

**Unmapped Tasks:** none.

**Code-base check:** the envelope schema and catalogue confirm `next_step` is null on `ok`; the `forbidden` branch fixes `message` and `next_step.text`, which WP02 T007 now follows. `docs/design/slice-1-contracts/vectors/waits.json` is not in the coordination worktree (WP01's code is on its lane branch), so the new step was checked against the prompt text only.

**Metrics:**

- Total Requirements: 33 (17 FR, 8 NFR, 8 C), plus 6 success criteria
- Total Tasks: 43 across 6 work packages
- Coverage % (requirements with >=1 task): 100%
- Ambiguity Count: 1 (A1)
- Duplication Count: 0
- Critical Issues Count: 0
- Findings: 7 (0 critical, 0 high, 0 medium, 7 low)

## Next Actions

- No critical, high or medium finding. WP03 can start.
- The seven low findings are wording and bookkeeping.
- Any edit to spec, plan, tasks or WP files makes this report stale.
