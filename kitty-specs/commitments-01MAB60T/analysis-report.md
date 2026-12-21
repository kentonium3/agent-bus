---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: commitments-01MAB60T
mission_id: 01MAB60T5RCW4VBA8DS4PBJB2K
generated_at: '2026-12-21T04:08:31.985190+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/commitments-01MAB60T-coord/kitty-specs/commitments-01MAB60T/spec.md
    sha256: eec6740e1697ab45eccefb96c90e1962834d5ae2695363aa4c30be0e622ac53f
  plan.md:
    path: .worktrees/commitments-01MAB60T-coord/kitty-specs/commitments-01MAB60T/plan.md
    sha256: 93ae3b7d622eb386e65fcc05b420d8dc0d544f5b98dc14f0cce4ca504960cfa2
  tasks.md:
    path: .worktrees/commitments-01MAB60T-coord/kitty-specs/commitments-01MAB60T/tasks.md
    sha256: 6840f368cf4dc054b23f3f83faa6204302638b9903ff8185d6e1be32777b5c89
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  critical: 0
  high: 0
  medium: 3
  low: 7
  info: 0
findings:
- id: I1
  severity: medium
  category: inconsistency
  summary: research F-04 puts the limit-1 test inside self-role create authority (checked before validity), but F-03, WP02 T011 and the commitment-create vector expect request_invalid /owner_role role_not_unique for a worker naming its own limit-3 role.
- id: C1
  severity: medium
  category: coverage
  summary: The surfaces refusal lists declare non-shared codes (busy, acknowledgement_required, not_found on create/pause/resume, state_conflict on pause/resume) that validator check 7 needs an owning step for, per operation, but the WP vector step lists do not cover them.
- id: U1
  severity: medium
  category: underspecification
  summary: Only LeadArrived (acknowledge) ends a raised lead absence. A lead that comes back by continuity rejoin leaves the absence raised, and later absences in that project are then never raised.
- id: I2
  severity: low
  category: inconsistency
  summary: data-model.md preamble and WP01 Risks describe downgrade as 'an older binary refuses ... record_corrupt'. They do not include the fold-6 qualification that an older binary may silently ignore the new manager families.
- id: I3
  severity: low
  category: inconsistency
  summary: spec Key Entities still say pause (operator, reason, since) and ladder 'who was told and when'. The data model uses pause {source, reason, since} and entered_at plus message ids (recorded in research F-20 but not reflected in spec).
- id: I4
  severity: low
  category: inconsistency
  summary: spec Assumption on commitment-tagged message recipients covers only the lead self-tag case. Research F-08 and surfaces also record without delivery when no lead is live, and the spec does not say so.
- id: CH1
  severity: low
  category: charter
  summary: "P7 (stale state expires by rule): manager/commitments, operator_steps and lead_absence grow without a retention rule (pruning deferred). The plan's Charter Check P7 row does not mention this, though ended records are history rather than stale state."
- id: U2
  severity: low
  category: underspecification
  summary: commitment.read for the operator names no refusal for an unknown project. commitment.create specifies not_found for the same case.
- id: I5
  severity: low
  category: inconsistency
  summary: WP01 adds ProgramFloors with no live caller until WP05. That contradicts the per-WP integration-check rule, although WP01 T003 states the exception explicitly.
- id: X1
  severity: low
  category: coverage
  summary: 'issue-matrix.json has rows #495 and #496, which are local-agent-bus PR numbers and not agent-bus issues. Context citations agent-bus#237 and #82 have no row. This is a non-gating heads-up for approval time.'
---

## Specification Analysis Report

Mission `commitments-01MAB60T` (agent-bus#114 part 1). The coord worktree was at commit `10a25ac` ("Add tasks for mission commitments-01MAB60T"). The analysis covered spec.md, plan.md, research.md, data-model.md, contracts/surfaces.md, tasks.md, tasks/WP01–WP07 and `.kittify/charter/charter.md`. Code paths cited by the artifacts were spot-checked under `internal/`, and every one checked exists. Deliberate calls recorded as dated rulings are not counted as findings unless another artifact contradicts them. Those rulings are the spec Assumptions, the research "Calls recorded" and "Post-plan review folds" sections, and the surfaces "Operator addressing" ruling.

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|----|----------|----------|-------------|---------|----------------|
| I1 | Inconsistency | MEDIUM | research.md:39 (F-04 table), :47 (order of checks); research.md:26 (F-03); tasks/WP02 T011 step 2–3, T014 step 3 | F-04 makes "that role has limit 1" part of the member self-create *authority* test, and checks authority before validity. Under that reading a worker naming its own `worker` role gets `forbidden`. F-03, WP02 T011 (authority = role equality only; limit is a validity check) and the vector step 3 expect `request_invalid /owner_role role_not_unique` instead. | Drop "and that role has limit 1" from the F-04 authority cell, or note that the limit check is a validity check, so the two readings agree. WP02 is the executing text and is internally consistent. |
| C1 | Coverage | MEDIUM | contracts/surfaces.md:137–142 (refusal columns); tasks/WP02 T008 step 3, T014; tasks/WP03 T016 step 1, T021; internal/contracttest/validate/coverage.go (shared list excludes `busy`, `acknowledgement_required`, `not_found`, `state_conflict`) | Check 7 requires a vector step for every (operation, code) pair a response schema lists, unless the code is in the shared list. The surfaces tables list `busy` on all six ops, `not_found` on create (operator, unknown project), pause and resume, `acknowledgement_required` on read, keep and withdraw, and `state_conflict` on pause and resume. The WP vector step lists cover none of these. WP02 T008 does say "every listed code needs an owning step", so the conflict only shows up when the validator runs. | Do one of the following before implementation. (a) Trim each response schema to the codes the op can actually return and the vectors own. (b) Add the missing steps to `commitment-create` and `commitment-end`, following the `busy` step in `vectors/capacity.json`. Either way, re-estimate the vector budget under NFR-004. |
| U1 | Underspecification | MEDIUM | research.md:187 (F-13 fold 1), :148 (F-11 limit); data-model.md:90, :95; tasks/WP06 T041 step 1–3 | Fold 1 opens a new absence only when no record is `null` or `raised`, and closes a `raised` record only in `LeadArrived`. `LeadArrived` fires at acknowledge (`membership/acknowledge.go:251`), not at a continuity rejoin (F-11's documented limit). A lead that returns by rejoin therefore leaves the record `raised`. After that, `LeadDeparted` and the create hook never open another absence for the project. The README limit covers only the delayed alert, not this suppression. | Either close a `raised` absence when its deadline check or the next `LeadDeparted` finds a live lead, or extend the README known-limitation line to state the suppression. A one-line fix fits the lean rule. |
| I2 | Inconsistency | LOW | data-model.md:3; tasks/WP01 Risks; plan.md:55; research.md:283 (fold 6) | The data model and WP01 say an older binary refuses a store holding the new members. Fold 6 (plan Technical Context) adds that an older binary may silently ignore the new families. WP07 T050 already carries the corrected wording. | Add the fold-6 qualification to the data-model preamble. |
| I3 | Inconsistency | LOW | spec.md:152 (Key Entities) vs data-model.md:16, :29–33; research.md:257–263 (F-20 items 4–5) | The spec entity fields `pause (operator, reason, since)` and `ladder (… who was told and when)` drift from the record fields `pause {source, reason, since}` and `entered_at` plus message ids. The change is recorded in F-20 but not in the spec. | Optionally align the spec Key Entities wording. Implementation follows data-model.md. |
| I4 | Inconsistency | LOW | spec.md:172 (Assumptions) vs research.md:104, :264 (F-08, F-20 item 8); contracts/surfaces.md:176 | The spec assumption gives no rule for a tagged message without `to` when no lead is live. Research and surfaces record it without delivery (`deliveries: []`), and that call is deliberate. | Add a dated clause to the spec assumption to close the gap. |
| CH1 | Charter | LOW | charter.md P7; plan.md:92 (Charter Check P7), :381; research.md:270 | Pruning of ended commitments, operator steps and absence records is deferred (a recorded call). Ended records are accurate history, not stale state, so this is not a MUST conflict. The plan's P7 row does not acknowledge it. | Add one clause to the Charter Check P7 row naming the deferral and its roadmap home. |
| U2 | Underspecification | LOW | contracts/surfaces.md:138; tasks/WP02 T012 | The operator `commitment.read` with an unknown `project` has no specified result. Create returns `not_found` for the same case. | State `not_found`, as for create, or an empty list, and cover it in the WP02 vector if it is listed. |
| I5 | Inconsistency | LOW | tasks/WP01 T003 step 5 vs the shared "Integration check" rule in every WP prompt | `ProgramFloors` has no live caller until WP05, and the shared rule makes test-only reachability a review rejection. WP01 names the exception itself. | A reviewer note is enough. Optionally add "except a seam named in the plan with its WP caller" to the shared rule. |
| X1 | Coverage | LOW | issue-matrix.json; spec.md:10 | The matrix rows `#495` and `#496` are local-agent-bus PR numbers cited as research sources, not agent-bus issues. The `agent-bus#237` and `#82` citations (plan, research) are context-only. This is the non-gating #3469 heads-up. | At approval time, record #495 and #496 as `not-applicable` (cross-repo PR context). |

**Coverage Summary Table:**

| Requirement Key | Has Task? | Task IDs | Notes |
|-----------------|-----------|----------|-------|
| FR-001 existing-contract-preserved | Yes | T007, T015, T022, T030, T038, T045, T051 | ratchet in every WP; T051 is the final mirror |
| FR-002 create-a-commitment | Yes | T008–T011, T014 | see I1 and C1 |
| FR-003 progress-only-tagged-or-tracked | Yes | T024–T027, T029 | |
| FR-004 tag-message-cli-http-mcp | Yes | T020, T023, T027, T028, T029 | |
| FR-005 quiet-prompt-owner-tell-lead | Yes | T031–T034, T037 | |
| FR-006 unresponsive-operator-step | Yes | T034, T035, T037 | |
| FR-007 abandoned-proposal-only | Yes | T034, T037 | |
| FR-008 operator-pause-holds-clock | Yes | T018, T021, T034, T037 | |
| FR-009 keep-and-withdraw | Yes | T016, T017, T021 | |
| FR-010 lead-absent | Yes | T039–T044 | see U1 |
| FR-011 thresholds-and-floors | Yes | T001–T006, T033, T044 | |
| FR-012 read-commitments | Yes | T012, T014 | see U2 |
| FR-013 idle-owner-roster-fact | Yes | T046–T048 | |
| FR-014 skill-text | Yes | T049 | |
| FR-015 away-seam | Yes | T018 | owning check is a review check (no-op passable, positive control = pause) |
| NFR-001 contracts-first | Yes | T001, T008, T016, T023, T031, T039, T046 | |
| NFR-002 exactly-once-per-stage | Yes | T034, T036, T037, T043, T044 | |
| NFR-003 scoped-authority-no-secrets | Yes | T011, T014, T017, T021, T027, T029 | all 5 must-cover cases assigned |
| NFR-004 lean-posture | Yes | every size-gate task | see C1 |
| NFR-005 cross-platform-ci | Yes | T051 | gated by lead's PR checks |
| NFR-006 store-compatibility | Yes | T002, T003, T009, T051 | see I2 |
| NFR-007 timing | Yes | T037 | |
| C-001 – C-007 | Yes | per tasks.md coverage table | C-002 is owned by the `commitment-ladder` unchanged-state step; C-003 by the substring step in `commitment-progress` |
| SC-001 – SC-005 | Yes | T037, T051 | |

**Charter Alignment Issues:** No MUST conflicts were found. P1 (agent-facing step table present), P2 (schema and vector first in every WP), P3 (manager is the single writer of the three families), P4 (state machines for the record, the ladder and the absence), P5 (all five writes keyed, replay re-checks authority), P6, P8–P12, P15, the review rule (Claude implements, Codex reviews, different models) and the lean rule are all addressed in the plan's Charter Check and the WP rules. CH1 is a minor P7 documentation gap only. Public-repo hygiene: the only local path in the artifacts (a research evidence pointer) is permitted by the charter.

**Unmapped Tasks:** None. Every T001–T051 maps to at least one requirement through its WP's `requirement_refs` and the tasks.md coverage table.

**Metrics:**

- Total Requirements: 34 (15 FR, 7 NFR, 7 C, 5 SC)
- Total Tasks: 51 subtasks in 7 work packages (one lane, chain WP01→WP07)
- Coverage %: 100% (34/34 requirements have at least one task)
- Ambiguity Count: 2 (U1, U2); no unresolved placeholders (TODO, TBD, ??? and the like) in the analysed artifacts
- Duplication Count: 0
- Critical Issues Count: 0 (High: 0)

### Next Actions

- No critical or high findings, so the computed verdict is `ready`. Implementation may proceed.
- Recommended before WP02 starts (cheap): settle C1 by trimming the refusal lists or adding the vector steps, and reword the F-04 cell (I1). Both affect what the WP02/WP03 implementer must produce.
- Recommended before WP06: decide U1 (a one-line close rule or a README limitation).
- I2–I5, CH1, U2 and X1 are wording fixes that can be folded at any time, or noted for the post-merge review.

## Re-record after remediation (2026-12-21)

The orchestrator settled the three medium findings in ea5749d on the mission branch (tasks.md *Analysis folds*, research F-04 amended, and a pointer section in WP02, WP03 and WP06). The only changes since the first record are those folds: I1 (role uniqueness is a validity check), C1 (every listed refusal code gets an owning vector step or is dropped), U1 (each lead departure starts a fresh absence episode, closing a raised one). The findings stay listed at their original severity for traceability, now resolved; the low findings are left to the owning WPs. This re-record covers the artifacts as of ea5749d.
