---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: windows-attended-participation-01M9MAJF
mission_id: 01M9MAJFVAJ158F9W50NZ6P967
generated_at: '2026-12-12T05:55:47.783853+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/windows-attended-participation-01M9MAJF-coord/kitty-specs/windows-attended-participation-01M9MAJF/spec.md
    sha256: ca85673ecd77c4bbad62a87b4dbe092c13195038088af9ce9c9b13a6c331ff28
  plan.md:
    path: .worktrees/windows-attended-participation-01M9MAJF-coord/kitty-specs/windows-attended-participation-01M9MAJF/plan.md
    sha256: 80be56434cdf3274c09b47ccb3fe5aa6301144430d3965227f0008f470017031
  tasks.md:
    path: .worktrees/windows-attended-participation-01M9MAJF-coord/kitty-specs/windows-attended-participation-01M9MAJF/tasks.md
    sha256: 7411479a580cf93ec48756fa57f844533286be5617a2cd8da56aff506baa8d5d
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  high: 0
  medium: 2
  critical: 0
  low: 5
  info: 0
findings:
- id: A1
  severity: medium
  category: inconsistency
  summary: 'The cli and install budget lines in internal/buildgate/gates_test.go (lines 42 and 43) are adjacent. Parallel lanes edit them (cli: lanes a, b, c, d; install: lanes e, f), so a git conflict at consolidate is likely.'
- id: A2
  severity: medium
  category: charter
  summary: 'The round-2 session.join same-hash adoption gets its contract sentence in WP01, but no black-box case runs before the code: WP04 orders T018 (code) before T020 (rows d2, d3).'
- id: A3
  severity: low
  category: inconsistency
  summary: data-model.md was not updated for round 2. I-1 says the server refuses a different hash, but an unscoped different-hash join supersedes. Its claim of no new behaviour is also stale, and plan.md cites I-1 to I-7 while the data model has I-1 to I-9.
- id: A4
  severity: low
  category: underspecification
  summary: N3(c) needs an injectable sleeper, but platform.Clock only has Now(), internal/cli has no sleep seam and the handler signature takes no clock. WP03 does not name the injection point.
- id: A5
  severity: low
  category: coverage
  summary: C-001 (attended only) and C-006 (review independence) are not mapped in any WP's requirement_refs or in the tasks.md coverage table.
- id: A6
  severity: low
  category: underspecification
  summary: launch print with an existing F and no --resume prints a --session-id line for a conversation that may already exist. Claude then refuses the reused id, and nothing tells the operator to use --resume.
- id: A7
  severity: low
  category: inconsistency
  summary: The plan's N2 row runs an unsafe_location refusal, but in WP05 (before WP06's mapping) the POSIX permissive-file run returns state_conflict. This is harmless because N2 asserts only the secret property.
---

## Specification Analysis Report

Mission `windows-attended-participation-01M9MAJF`, coord worktree at c365531, planning SHA 98388b5. Analysed 2026-12-12 by reviewer-renata (Claude Opus 5.5), read-only. This run uses the lean posture (lean-delivery@1, block sha256 0a96fb54…). Each finding is triaged likely, plausible or rare.

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|----|----------|----------|-------------|---------|----------------|
| A1 | Inconsistency (lane merge) | MEDIUM (likely) | `internal/buildgate/gates_test.go:42-43`; tasks.md "Size-gate file"; WP05 Risks | The `cli` budget line (raised in WP01–WP04, lanes a, b, c, d) is directly above the `install` budget line (raised in WP05/WP06, lanes e, f). The two lane chains run in parallel, and git treats edits to adjacent lines as a conflict, so consolidation will probably need a manual merge. Neither file is in those lanes' `write_scope`. `.kittify/config.yaml` sets no commit-guard policy, so the guard defaults to `warn` and these sanctioned edits produce warnings, not blocks. | WP01 owns the file and runs first. In its T005 commit, have it separate the `cli` and `install` rows, for example by moving `install` below `launcher`, so later edits do not touch adjacent lines. Alternatively, raise only `cli` in-lane and defer the `install` raise to WP07. Expect the guard warnings, and record them in the commit messages as the prompts already say. |
| A2 | Charter alignment (P2) | MEDIUM (plausible) | plan.md IC-01/IC-08; WP04 T018 then T020; contracts/enroll-advance.md "Late unscoped join" | Round 2 changes a reuse rule on the existing HTTP surface `session.join`, and the change is security-relevant because adoption is keyed on the bearer hash. WP01 publishes the `surfaces.md` sentence and the `freeze.md` entry, but no vector. The only black-box cases, N4 rows (d2) and (d3), are written in WP04 after the code (T018 comes before T020). P2 is literally met, because `session.join` already has a schema and vectors, so this is not CRITICAL. The spirit of P2, a test before the implementation, is not met for this rule. | Cheapest fix: in WP04, write N4 rows (d2) and (d3) first and record them red, for example with `add-history`, before T018. (d2) already "fails without T018". Optional alternative: a sixth slice-1 `session.join` vector in WP01 that stays red until WP04. That vector would not count against NFR-006, which caps Go tests. |
| A3 | Inconsistency (terminology) | LOW | data-model.md I-1 and its closing line; plan.md:27 | I-1 says the server "refuses a different one". After round 2, an unscoped join with a different hash supersedes the pending intent (row d3), and only a scoped join with a different hash is refused. The data model never mentions same-hash adoption, and plan.md:27 cites "I-1 to I-7" while the data model defines I-1 to I-9. | Wording only: add the round-2 case to I-1 and change the plan's reference to I-1 to I-9. |
| A4 | Underspecification | LOW (plausible) | WP03 Context ("injectable clock and sleeper") and T014; `internal/platform/api.go:5`; `internal/cli/client.go:21` | `platform.Clock` is `Now()` only, and nothing in `internal/cli` injects a sleep (it calls `time.After` directly). The handler signature `func(ctx, opts, stdin)` has no injection point. N3 drives the CLI in-process (`attachAcceptance` with `cli.Local`), so the implementer has to invent the seam. | One sentence in WP03: name the seam (a sleeper carried in the context, or an unexported package variable set by N3), and keep the real-time default. |
| A5 | Coverage | LOW | tasks.md "Requirements Coverage Summary"; WP `requirement_refs` | C-001 (no Windows launcher or managed seat) and C-006 (review independence) appear in no WP and in no coverage row. Both are negative or process constraints, so no task is missing, but the trace is incomplete. | Add two coverage rows. C-001: all WPs, checked by WP07's lean audit (no launcher or ConPTY code in the diff). C-006: the review process (plan "Review rule"). |
| A6 | Underspecification | LOW (plausible) | contracts/launch-print.md result table (`unchanged`, `mode` `new`); quickstart.md "Restart" | Rerunning `launch print` on an existing wake file without `--resume` prints `--session-id C` for a conversation that has probably already started. Claude then refuses the reused session id, and the operator gets no hint. | Known limitation, no test: one line in the quickstart and README saying "after the first start, always use `--resume`". Optionally put the same hint in the human output for `unchanged` with `mode` `new`. |
| A7 | Inconsistency | LOW | plan.md N2 row; WP05 T028 | The plan's N2 row describes "an `unsafe_location` refusal" run. WP05 lands before WP06's mapping, so on POSIX that run returns `state_conflict` until WP06. WP05 already asserts only the secret property, so the test is unaffected. | Wording: "a refused permissive wake file (`unsafe_location` once WP06 lands)". |

### Checked with no finding

- **Lane worktrees and mission docs (requested check).** `planning_commit_sha` 98388b5 contains 0 files under `kitty-specs/windows-attended-participation-01M9MAJF`. The mission branch at c365531 has 25. On spec-kitty 4.0.0rc9, lane worktrees are not cut from `planning_commit_sha`:
  - `specify_cli/lanes/implement_support.py:569-581` parents a new lane on the coordination branch (coord topology), or on `mission_branch` in the legacy topology, preferring `origin/<lane>` when it exists.
  - `planning_commit_sha` is used only as an ancestry gate (`check_claim_ancestry`, `:1042`) and as a merge-step pin.
  - Earlier missions in this repo have the same shape. slice-4e2b-hosted-live-flip and lean-sweep-2 had 0 spec files at their planning SHAs, yet their lane-a branches carry "Add tasks for mission …" and the record-analysis commit in their first-parent history.

  A lane cut from the mission branch therefore has the docs the WP prompts point at under `kitty-specs/…`. No finding, and no prompt change is needed. Residual: the commit guard blocks `kitty-specs/` writes from lanes, which is correct for implementers, who only read them.
- **Test budget (NFR-006).** The plan defines N1 and N2 (WP05), N3 (WP03), N4 (WP04) and E1 (WP06), and tasks.md and the WP prompts assign each exactly once. Every WP prompt bans any other new top-level `Test`, and WP07 T038 audits for one. There are 5 vectors, all in WP01, and each turns green in exactly one WP.
- **Contracts first.** WP01 has no dependencies, and every code WP depends on it directly (WP02, WP05) or through another WP. Schemas, `surfaces.md`, vectors, the freeze entry and the grammar rows all land before any handler. The vectors are knowingly red until their owner lands.
- **owned_files.** The seven WPs' frontmatter sets do not overlap. `internal/cli/render.go` (WP03) and `internal/install/render.go` (WP05) are different files. Two out-of-map edits are sanctioned and named in the prompts: each WP's own budget line in `gates_test.go`, and WP04's single step-2 call in `enroll.go`.
- **Dependency order.** Two chains run in parallel and join at WP07: WP01 → WP02 → WP03 → WP04 → WP07, and WP01 → WP05 → WP06 → WP07. WP04 edits `enroll.go` after WP03 (lane-d depends on lane-c), and WP06's E1 exercises `launch print` after WP05. There are no cycles.
- **Round-2 membership fix in WP04.** The condition WP04 quotes matches `internal/membership/join.go:184-185` on the mission branch. The loop already skips intents owned by another base credential (`:181-183`) and is limited to the same agent and conversation (`conversationIntents`). Adoption keyed on an equal hash therefore widens nothing beyond the same writer. Row (d3) covers the different-hash path, the contract sentence is in WP01 T002 step 3, the freeze entry is in T004, and the `membership` headroom (4 lines) is noted.
- **Charter P1, P3, P16.**
  - P1: the plan's agent-step table classifies every step and estimates its tokens. NFR-003's three runs are shown (A1, A6, A7) and owned by N3(e).
  - P3: pending-join entries are written only through `Client.EnrollJoin` and `prepareSecret`, wake files only by install's publisher, and the attempt-journal lookup is read-only.
  - P16: no transitional code. The deletion budget is stated: 0 predecessor Python lines, which retire at cutover.
  - P2: see A2.
- **POSIX `cl-launch-unsafe` is viable.** `checkOwnerFile` (`internal/platform/owner_unix.go:128-141`) refuses any mode other than 0600, so a group-readable fixture is refused.
- **Placeholders.** None. The only `TODO` hits are template text in the WP prompts' "Review Feedback" boilerplate.

**Coverage Summary Table:**

| Requirement Key | Has Task? | Task IDs | Notes |
|-----------------|-----------|----------|-------|
| FR-001 attended-path-works-on-windows | Yes | WP07 (T035, T036) | ratchet; Windows proof is CI on the PR plus the lead's acceptance |
| FR-002 print-launch-command | Yes | WP05 (T024–T027) | N1, cl-launch-new/resume |
| FR-003 restart-by-resume-line | Yes | WP05 (line), WP07 (TestRestart) | folded |
| FR-004 powershell-literal-rendering [S] | Yes | WP05 (T025, T027) | N1 incl. canary |
| FR-005 no-secrets-in-output [S] | Yes | WP05 (T028), WP03 (T015 g) | N2, N3(g) with positive controls |
| FR-006 owner-only-config-files [S] | Yes | WP06 (T030–T033) | E1, cl-launch-unsafe |
| FR-007 private-readiness-challenge [S] | Yes | WP07 (T036) | ratchet |
| FR-008 resumable-enrollment | Yes | WP04 (T017, T019, T021) | N4(a, e) |
| FR-009 enrollment-order-default-role | Yes | WP03 (T013) | N3(a) |
| FR-010 one-join-per-conversation | Yes | WP02, WP04 (T018, T020) | N4(b, c, d, d2, d3) |
| FR-011 explicit-lead-no-self-approval [S] | Yes | WP03 (T013, T015) | N3(a, b, c) |
| FR-012 exact-digest-acknowledgement [S] | Yes | WP03 (T014) | N3(d) |
| FR-013 bounded-wait | Yes | WP03 (T014), WP01 (vector) | N3(c), cl-enroll-wait-range |
| FR-014 separate-lead-and-worker | Yes | WP03 (T015 f) | N3(f) |
| NFR-001 contracts-before-code | Yes | WP01 | |
| NFR-002 json-discipline | Yes | WP01, WP05 (N2) | |
| NFR-003 agent-step-cost | Yes | WP03 | N3(e) |
| NFR-004 transitional-code | Yes | WP07 (T038) | lean audit |
| NFR-005 size-gates | Yes | WP07; every WP's measured raise | see A1 |
| NFR-006 test-budget | Yes | WP07 (T038) | |
| NFR-007 acceptance-label | Yes | WP07 (T037) | |
| C-001 attended-only | No | — | A5 |
| C-002 no-seat-pre-reservation | Yes | WP05 | |
| C-003 reuse-no-new-state-owner | Yes | WP02, WP04 | |
| C-004 single-hat | Yes | WP07 | |
| C-005 no-live-host-changes | Yes | WP07; all prompts | |
| C-006 review-independence | No | — | process; A5 |
| C-007 same-user-threat-boundary | Yes | WP07 | |

**Charter Alignment Issues:** A2 (P2, spirit only; MEDIUM, not CRITICAL, because the `session.join` surface already has a schema and vectors). No violation of P1, P3, P6, P11, P12 or P16 was found. The lean posture is applied (tightened, not relaxed) and the charter states this.

**Unmapped Tasks:** none. All 39 subtasks (T001–T039) map to a WP and requirement.

**Metrics:**

- Total requirements: 28 (14 FR, 7 NFR, 7 C)
- Total tasks: 39 subtasks in 7 work packages
- Coverage: 26 of 28 (93%); 100% of FR and NFR
- Ambiguity count: 0
- Duplication count: 0
- Critical issues count: 0

### Next Actions

- No CRITICAL or HIGH finding, so the verdict is ready and implementation may proceed.
- Cheap folds before WP01 starts:
  - A1: separate the budget rows in WP01's own commit.
  - A2: reorder WP04 so rows d2 and d3 go red before T018.
  - A3, A5, A7: wording.
- A4 and A6 are one-line additions to WP03 and to the quickstart and README.
- This report applies no remediation. Any edit to spec, plan, tasks or the WP files needs the lead's approval and makes this report stale (runbook step 7a).
