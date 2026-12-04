---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: lean-sweep-2-01M90QTQ
mission_id: 01M90QTQD2M4G296JRGKFS0DY3
generated_at: '2026-12-04T15:17:46.436100+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/lean-sweep-2-01M90QTQ-coord/kitty-specs/lean-sweep-2-01M90QTQ/spec.md
    sha256: 7118b191a3dca4710fdc6a61ac52c016b14ac04f2ed370e8aaed2788a986c0aa
  plan.md:
    path: .worktrees/lean-sweep-2-01M90QTQ-coord/kitty-specs/lean-sweep-2-01M90QTQ/plan.md
    sha256: 534f6c2b53cc07dfe0ebe78d71dd57eec024911ec632a699ae773bca4047e5e4
  tasks.md:
    path: .worktrees/lean-sweep-2-01M90QTQ-coord/kitty-specs/lean-sweep-2-01M90QTQ/tasks.md
    sha256: cccb97e627d2f76f0acf8784778c8f6c372fe29e888cef00fb241edaeb043ce3
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  medium: 0
  critical: 0
  low: 1
  high: 0
  info: 0
findings:
- id: I4
  severity: low
  category: inconsistency
  summary: The plan directs IC-01’s API expiry pin to a different file from the one in the WP02-to-WP03 handoff.
---

## Specification Analysis Report

**Mission `lean-sweep-2-01M90QTQ` is ready for implementation.** All six prior findings are resolved. One new file-reference inconsistency remains. All 23 functional requirements, five non-functional requirements and six success criteria have assigned work and concrete planned checks. This review assessed those checks before implementation.

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|---|---|---|---|---|---|
| I4 | Inconsistency | low | `plan.md:106`, `tasks/WP02-messaging-persistence-and-deadlines.md:119`, `tasks/WP03-cross-slice-rules-and-receiver-caps.md:134` | The plan names `internal/api/{handover,handover_reconcile}_test.go` and directs IC-01 to put its golden claim and expiry pins there. Both WP prompts assign the claim pin to `handover_test.go` and the expiry handoff to `handover_sweep_clock_test.go`. WP02 explicitly retains `handover_reconcile_test.go`. Following the plan alone could send the expiry patch to a file outside the agreed handoff. | Correct `plan.md:106` to name the claim and expiry handoff paths separately and identify the reconciliation tests as WP02 work. The manifests already agree. |

### Remediation verification

| Prior ID | Evidence of resolution |
|---|---|
| C1 | T001 changes only the top-level `ThreadID`, keeps the nested projection valid, and requires `ResponseInvalid` with `MayHaveWritten`. Removing only that comparison must fail the pin. `plan.md:146`, `WP01:119` |
| I1 | The quickstart now handles zero, one or several contract/core crossings against the **then-current** cap. Each crossing requires its diagnostic, exact measured cap and green rerun. Each checkpoint that fits records a pass with the cap unchanged. Closeout uses the caps actually received. `quickstart.md:124–133` |
| U1 | FR-019 and FR-007 each require distinct formatted before/after states with unrelated changes held fixed, reproducible through separate commits or an exact patch against a named revision. FR-019 bears the command injection seam’s cost. Zero savings, growth or failed behavior verification drops the item. `plan.md:199`, `WP01:141`, `WP02:99`, `quickstart.md:127` |
| U2 | T027 compares the frozen contract directories and gate testdata between `c6253109` and the final CI SHA. An isolated expectation edit fails the byte comparison even if the corresponding vector passes. The fixture-support exception is limited to source outside those paths. `spec.md:194`, `quickstart.md:113–120`, `WP04:165–172` |
| I2 | The plan assigns `internal/buildgate/gates_test.go` to WP03. WP04 measures the integrated candidate and receives the final cap edit through a serialized post-merge handoff. `plan.md:90,122`, `tasks.md:74`, `WP04:188` |
| I3 | SC-005 appears in both WP03 and WP04 `requirement_refs`. T020 owns interim crossing evidence. T026–T027 own final cap calculation and verification. `WP03:8–13`, `WP04:8–17`, `tasks.md:126` |

### Coverage summary

The last column identifies what would first expose a regression, a surviving duplicate, an incorrect cap or an unsupported omission. For delivered FRs, each former declaration or call site also has a baseline-positive probe and a final check that must detect its isolated restoration or bypass. `spec.md:87`, `plan.md:128`, `tasks.md:68`

| Requirement key | Has task? | Task IDs | First-failing check or disposition |
|---|---|---|---|
| FR-001 Launch account | Yes | T014, T017, T020 | Change the account after preflight. Authenticated preparation must refuse with zero writes, while the unchanged account launches. An independently seeded journal fingerprint detects loss of the username. |
| FR-002 Handover key | Yes | T015, T018 | Real mint, claim readback, validation and dispatch must agree with the fixed digest. Change either claim key alone and both dispatch and confirmation must stop. |
| FR-003 Wake recovery | Yes | T016, T019 | Observe exactly one bound-session recovery before polling. A recovery-specific failure must log and continue. Refused startup must perform zero recoveries. Repeat through the new fake seam. |
| FR-004 Expiry defaults | Yes | T016, T018 | Missing-policy handover must yield 300 seconds. A present override, found-zero messaging value, scoped/unscoped join and policy read error distinguish the eligibility branches. |
| FR-005 Save and stamp | Yes | T008, T010 | Seed at T1 and mutate at T2. Check T2 in the response, durable evidence, and caller-specific visibility. A forced save failure must suppress later effects. |
| FR-006 Deadline key | Yes | T009, T011 | Compare writer and deletion keys with independently encoded unsigned-millisecond, rule and ID tuples. Policy drift and lease replacement exercise stale-row handling. |
| FR-007 Shared lookups | Yes, conditional | T009, T012–T013 | Present/missing rows, wrong recipient, stored-ID mismatch and replay proof distinguish failure paths. All three families require site probes and a strictly positive isolated saving. |
| FR-008 Claim precedence | Yes, omitted | T013, T027 | The proposed predicate removal saves zero formatted lines. An item-specific implementation change fails the omission check. Retain acknowledged/withdrawn precedence over a live lease. |
| FR-009 Rotation recovery | Yes | T001, T003, T007 | Exercise both callers with bound-session bypass, unavailable bearer storage and successful retry. Check the retry destination and session/bearer updates. |
| FR-010 Remove `CleanCapture` | Yes | T001, T004, T007 | Restoring the declaration fails the cross-tag absence probe. `TestCanaryChannels` exercises the surviving capture paths. |
| FR-011 Remove `deadlineRecord` | Yes | T001, T004, T007 | Restoring the type fails the declaration probe. Messaging compilation and the sampled-epoch test cover the surviving index behavior. |
| FR-012 Remove controller wrapper | Yes | T001, T004, T007 | Probe the removed wrapper and each migrated caller for the original `nil` snapshot and hosted check. Exercise controller, restore, migration and swap callers. |
| FR-013 Remove status export | Yes | T001, T005, T007 | Restoring `HTTPStatuses` fails the absence probe. Same-package tests compare the surviving catalogue HTTP values. |
| FR-014 Remove re-pair alias | Yes | T001, T004, T007 | Restoring the alias or bypassing the contract code fails the site probe. Tagged pairing and managed create check the refusal and envelope. |
| FR-015 Narrow hosted launch return | Yes | T001, T004, T007 | The old result shape fails the source/build check. Individually malformed replies distinguish the private decoder’s guards, including the isolated top-level ID case in C1. |
| FR-016 Unify wake attach | Yes | T001, T004, T007 | Check `Main` forwards zero timing options and the scaled test caller retains its original interval. Restoring the wrapper fails the source probe. |
| FR-017 Share config decoder | Yes | T001, T003 | Shape-invalid but decodable JSON must leave a prefilled destination unchanged. A valid shape with an incompatible destination independently exercises typed-decode refusal. |
| FR-018 Unify catalogue | Yes | T001, T005, T007 | Compare effective keys with the fixed ordinary/Windows base and tagged POSIX extension. Check every tagged row field and the unknown-code panic. |
| FR-019 Hosted-seat snapshot | Yes, conditional | T002, T005–T007 | Check five exact wire keys, separate legacy blocker fields, cancellation, non-nil empty success and populated rows plus close error returning nil outward rows. Charge the seam before testing standalone savings. |
| FR-020 Share store fixture | Yes | T021, T023 | Probe all twelve old declarations and eight consuming suites. Metadata, first-write callback, failure attribution and close-error checks exercise the shared fixture. |
| FR-021 Share certificate setup | Yes | T022, T024 | Verify each fixture’s issuer/trust shape, hostname success and refusal, and artifact loading. Retain the fake CLI process test and probe each former issuance site. |
| FR-022 Share hosted fixtures | Yes | T022, T025 | Require run/pass evidence for the provisioned tagged fence and ownership subtests and actual create results. A skipped fence fails acceptance. Check the distinct read, timeout, release and cleanup behavior. |
| FR-023 Windows swap fixtures | Yes, omitted | T026–T027 | Record the incompatible handle, owner, raw DACL and content observations. An item-specific fixture merge or altered #125 assertion fails the omission check. Retain native Windows coverage. |
| NFR-001 Vectorgates | Yes | T007, T013, T020, T025, T027 | Check configured slices, selections, exclusions and traces, including Slice 4’s 60 baseline and 78 candidate passes. |
| NFR-002 Full CI | Yes | T027 | A missing or failed required job, native leg, or result belonging to another SHA fails closeout. |
| NFR-003 Component reductions | Yes | T005–T007, T020, T026–T027 | Check measured receiver ceilings, strict shrinkage elsewhere, the 18-component sum and independently calculated final caps. A passing gate alone cannot establish shrinkage. |
| NFR-004 Savings report | Yes | T007, T013, T020, T026–T027 | Reconcile before/after counts by component and in total. Include shared support once, report it separately, and account for retained caps. |
| NFR-005 Frozen compatibility | Yes | T001–T027 | Compare frozen inputs across revisions and exercise refusal, ordering, replay, identity and visibility at the changed entry points. |
| SC-001 Measured savings | Yes | T007, T013, T020, T026–T027 | The final production sum must be below 40,826. A flat non-receiver production component with counted source changes fails even when the total falls. |
| SC-002 No-op detection | Yes | T001–T027 | Restore a single removed declaration or bypass one former site. Its own probe must fail independently of the other cuts. |
| SC-003 Literal-key agreement | Yes | T015, T018 | Compare both production paths with the literal digest. Each single-field mismatch must suppress both effects on a fixture that dispatches and confirms when valid. |
| SC-004 Final verification | Yes | T025, T027 | Require native CI, vectors, managed execution, source probes and the frozen-input diff on one final SHA. Changing only a frozen expectation fails the diff. |
| SC-005 Final cap arithmetic | Yes | T020, T026–T027 | Independently compare both receiver caps with exact final counts and every other touched cap with the prescribed formula, including equality. An overly generous cap fails even when `TestSizeGate` passes. |
| SC-006 Conditional dispositions | Yes | T006–T007, T012–T013, T026–T027 | Require four evidence-backed dispositions. Delivered FR-007/019 must independently save lines and preserve behavior. Omitted items must have zero item-specific implementation changes. |

### Ownership, sequencing and size

The four manifests contain **133 distinct owned paths across 133 entries**. Dependencies enforce **WP01 → WP02 → WP03 → WP04**. WP01 obtains early serialized patches for the two WP04-owned hosted-create and wake-fake companion files. WP03 receives account, claim and expiry patches after the upstream owners merge. WP04 receives the two earlier-owned store-fixture caller files and the final buildgate edit. I4 affects one plan reference. The two handoff prompts agree on the actual paths. `tasks.md:68–74`, `WP01:161,170`, `WP02:119`, `WP03:134`, `WP04:188`

The 14:52Z amendment governs the size checks. Launcher’s baseline is 785 and its ceiling is **797**. Contract/core’s baseline is 1,321 and its ceiling is **1,327**. Both final caps equal their actual measured counts. Every other component with a counted production change must shrink strictly and receives `min(pre-mission cap, floor(final measured lines × 1.03))`. Untouched production caps stay fixed. The 18-row production sum must shrink independently. The plan’s **40,826 → 40,752** is a projection of 74 lines saved. Acceptance uses the measured final sum. `spec.md:192`, `plan.md:169–205,213`, `quickstart.md:124–133`, `WP04:197`

### Charter alignment and task mapping

No charter conflict or unmapped task was identified. C-001 through C-004 are reflected in the scope, green characterization checkpoints, independent reviewer qualifications, two-round review cap and escalation of measured receiver overages. The post-plan review completed its two rounds. I4 requires only a file-reference correction.

**Issue-matrix heads-up.** The artifacts cite #143, #142, #125 and #136. Account for bare references before the relevant WP approval. The #136 rounding precedent can be marked contextual or `not-applicable` if it owes the mission no work. This is informational for analysis.

### Metrics

| Metric | Count |
|---|---:|
| Functional and non-functional requirements | 28 |
| Requirements with at least one task | 28/28 (100%) |
| Success criteria with at least one task | 6/6 (100%) |
| Subtasks | 27 across 4 WPs |
| Unmapped tasks | 0 |
| Ambiguity findings | 0 |
| Duplication findings | 0 |
| Critical issues | 0 |

### Next actions

Implementation may proceed. Correct the API test paths at `plan.md:106` before the WP03 handoff. If the plan changes, the orchestrator should obtain and record a fresh analysis against the revised input.

Should all of these findings be addressed before moving on to implementation? I can suggest concrete remediation edits for the findings you want to resolve.
