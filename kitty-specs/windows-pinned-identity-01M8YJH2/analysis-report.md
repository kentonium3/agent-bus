---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: windows-pinned-identity-01M8YJH2
mission_id: 01M8YJH2H3QTCW383MKP989448
generated_at: '2026-12-03T19:02:53.224866+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/windows-pinned-identity-01M8YJH2-coord/kitty-specs/windows-pinned-identity-01M8YJH2/spec.md
    sha256: 56e982b7944ac3b0be5354b13490f77634d398a84b3a8a429a928b5f290d8a61
  plan.md:
    path: .worktrees/windows-pinned-identity-01M8YJH2-coord/kitty-specs/windows-pinned-identity-01M8YJH2/plan.md
    sha256: 66bb0c9e2be0246dd2485712a0bd2cf09b1128756e081f0e21c8ab336b5b5e8f
  tasks.md:
    path: .worktrees/windows-pinned-identity-01M8YJH2-coord/kitty-specs/windows-pinned-identity-01M8YJH2/tasks.md
    sha256: 0c7c97b9a6d3c25d7ea6db86a7fb59fd1a95231eb77d01a30c2f987fc6f67fe0
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: blocked
issue_counts:
  low: 0
  medium: 5
  critical: 2
  high: 0
  info: 0
findings:
- id: C1
  severity: critical
  category: charter
  summary: The plan assigns judgment work to agents but gives a token estimate only for mechanical command execution, leaving the P1 accounting incomplete.
- id: C2
  severity: critical
  category: charter
  summary: The plan claims P16 alignment without recording or referencing the deletion budget against the predecessor Python system.
- id: I1
  severity: medium
  category: inconsistency
  summary: The plan specifies one swap hook per caller package, while three work packages each require a separate hook in internal/install.
- id: I2
  severity: medium
  category: inconsistency
  summary: All four caller work packages prescribe Windows-only test filenames for tests the amended spec requires to be discovered and skipped at runtime on other platforms.
- id: I3
  severity: medium
  category: inconsistency
  summary: The quickstart prescribes one pre-fix head containing all eight pairs, while the work packages produce separate pre-fix evidence commits.
- id: I4
  severity: medium
  category: inconsistency
  summary: The primary registration scenario still permits success on a directory swap, and the primary audit criterion still applies beyond the lead-approved sites.
- id: U1
  severity: medium
  category: underspecification
  summary: FR-006 assigns unsafe handling to hosted-record capture errors, but the explicit non-absence error test exercises only the lock.
---

## Specification Analysis Report

Mission `windows-pinned-identity-01M8YJH2` maps all 13 active requirements to implementation or verification work. The eight planned Windows swap/control pairs cover the retained caller boundaries. Two charter requirements lack supporting design records. Native Windows red/green results are implementation evidence still to be collected.

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|---|---|---|---|---|---|
| C1 | Charter | critical | `charter.md:10–12`, `plan.md:30–34` | P1 requires a classification and estimated token cost for each agent-facing step. The plan assigns evidence interpretation and security judgment to reviewers, but its sole estimate is zero tokens for executing a command. | List the agent-facing evidence and review steps with their classifications and estimated costs. Identify any shared estimate that covers repeated WP reviews. |
| C2 | Charter | critical | `charter.md:48–49`, `plan.md:33`, `plan.md:65–75` | P16 requires designs to track a deletion budget against the predecessor Python system. The plan estimates Go package growth and accounts for retiring `lstatPinned`, but gives no predecessor-budget reference or mission delta. | Reference the project’s deletion budget and record this mission’s contribution. A zero predecessor-line delta is sufficient if accurate. |
| I1 | Inconsistency | medium | `plan.md:132`, `research.md:23`, WP02 T006, WP04 T016, WP05 T021 | Repair, hosted reads/locks, and staging all live in `internal/install`. Their prompts require `repairSwapHook`, `hostedFeatureSwapHook`, and `stageReleaseSwapHook`, respectively. Following all three prompts violates the plan’s one-variable-per-package design. | Assign one WP ownership of the shared install hook and its boundary/path contract, and make it available to the other WPs’ test-first commits. Keep the service hook separately owned. |
| I2 | Inconsistency | medium | `spec.md:122`, `quickstart.md:14`, WP02–WP05 `create_intent` and hook instructions | Go excludes `*_windows_test.go` on Linux and macOS before test discovery. A `runtime.GOOS` check in those files cannot produce the specified skip, so a missing test and an intentional skip look identical in those runs. | Give the test entry points portable `_test.go` names and isolate Windows-specific fixture code behind platform-specific helpers. Update `owned_files` and `create_intent` together. |
| I3 | Inconsistency | medium | `quickstart.md:20–23`, `tasks.md:63–75,119–121`, WP02 T010, WP03 T015, WP04 T020, WP05 T025 | The quickstart asks for all eight pairs on “the old head.” Each caller WP supplies its own legacy-behavior SHA, and WP05 depends on WP03. No task assembles a common pre-fix head. NFR-001 requires each failing swap and its passing control to share a head. | Make the evidence unit explicit: record the test-only SHA and Windows job **per pair**, then require all 16 passing arms together on the final integrated SHA. If a common legacy SHA is intended, assign its assembly to the orchestrator. |
| I4 | Inconsistency | medium | `spec.md:45,86,117,124–130`, `tasks.md:116,126` | Story 2 still allows overall success for a swapped registration **directory**. FR-011 requires a report and an error that stops repair. SC-003 still demands zero lazy baselines across production, while the ruling limits acceptance to the retained sites. The WPs follow the rulings. | Update the primary scenario to reserve report-and-exclude for individual records. State in SC-003 that the audit retraces all 21 sites and checks eager historical baselines at the retained sites. Preserve the amendment history. |
| U1 | Underspecification | medium | `spec.md:51–61,82`, `plan.md:106–107`, WP04 T017–T020 | The hosted-record swap pair starts with a **successful** capture. The acquisition-attempt test covers a **failed lock** capture. Both can pass while a non-absence error on the initial **record** capture is projected as an absent feature record. | Add a focused hosted-record check that forces a non-absence capture error and asserts `unsafe`, paired with a genuinely absent record that yields the existing absent projection. This is separate from the eight swap pairs. |

### Coverage Summary Table

| Requirement key | Has task? | Task IDs | Notes |
|---|---|---|---|
| FR-001 `capture-coherent-identity` | Yes | T001–T005 | One no-follow handle on Windows, Unix parity, file and directory identity, reparse handling, sharing and rename. |
| FR-002 `refuse-swapped-dacl-target` | Yes | T006–T007, T010 | Pair 1 checks refusal and byte-identical replacement DACL. Its control repairs the original. |
| FR-003 `bind-evidence-and-root` | Yes | T006, T008–T010 | Pairs 2–3 cover the verified evidence read and the accepted root carried into its first fix. |
| FR-004 `reject-swapped-registration-directory` | Yes | T011–T015 | Pairs 4–5 exercise both directory opens. Individual-record exclusion is preserved. |
| FR-005 `refuse-swapped-staged-release` | Yes | T021–T025 | Pair 8 exercises the existing-final path. T022 also covers the verifier’s own baseline. |
| FR-006 `fail-closed-on-hosted-record-and-lock` | Yes | T016–T020 | Pairs 6–7 cover swaps. T019 covers lock capture failure and confirmed absence. U1 identifies the record-error test gap. |
| FR-007 `retire-lstat-pinned` | Yes | T018–T020 | Hosted callers adopt the platform primitive and remove the legacy helper. |
| FR-008 `prove-each-caller-with-a-control` | Yes | T006, T011–T012, T016–T017, T021 | Eight swap/control pairs. The second registration-open red assertion is the missing directory report, since legacy repair may already abort. |
| FR-010 `carry-first-release-identity` | Yes | T021–T025 | Unsafe identity prevents discard and publication. The unchanged corrupt control exercises recovery. |
| FR-011 `stop-repair-on-units-mismatch` | Yes | T011–T015 | Both through-repair tests require the report, error, and walk-only sentinel outcome. |
| NFR-001 `record-native-windows-red-and-green` | Yes | T010, T015, T020, T025 | Includes the hosted legacy-cache evidence. I3 concerns how the evidence SHAs are recorded. |
| NFR-002 `pass-final-ci-matrix` | Yes | T025 and final orchestrator check | `tasks.md:75,121` assigns the integrated three-OS matrix and slice vector gates to the orchestrator. |
| NFR-003 `meet-package-size-gates` | Yes | T005, T010, T015, T020, T025 | T005 owns the approved platform gate increase from 1,870 to 1,910. The final check uses integrated package counts. |

### Charter Alignment Issues

C1 and C2 concern the plan’s charter check. Both can be resolved in the design record without extending the Windows security guarantee. The scope ruling remains authoritative for FR-009, FR-012, FR-013, NFR-004, and the six deferred review items.

### Unmapped Tasks

None. All 25 numbered tasks map to an active requirement, a caller acceptance scenario, or its verification.

### Metrics

| Metric | Result |
|---|---:|
| Active requirements | 13 (10 functional, 3 non-functional) |
| Numbered tasks | 25 across 5 WPs |
| Requirements with at least one associated task | 13/13 (100%) |
| Ambiguity findings | 0 |
| Duplication findings | 0 |
| Critical issues | 2 |

**Issue-matrix heads-up.** The bare `#125` references, including the required gate comment in T005, will need owning-WP issue-matrix treatment before approval. `#126` identifies deferred work and `#119` is related context. This is informational for analysis.

### Next Actions

Resolve C1 and C2 before `/implement`. Use `/spec-kitty.plan` to complete the charter accounting and settle hook ownership. Align the WP filenames and evidence instructions, refresh the two primary acceptance statements, and add the hosted-record capture-error check to T018. Re-run `/spec-kitty.analyze` after changing the planning inputs.

Should all of these findings be addressed before moving on to implementation? I can suggest concrete remediation edits for the findings you want to resolve.
