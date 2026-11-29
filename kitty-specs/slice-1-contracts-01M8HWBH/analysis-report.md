---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: slice-1-contracts-01M8HWBH
mission_id: 01M8HWBH43VAGTF7ZG809RHFD3
generated_at: '2026-11-28T21:43:53.826236+00:00'
analyzer_agent: claude
input_artifacts:
  spec.md:
    path: .worktrees/slice-1-contracts-01M8HWBH-coord/kitty-specs/slice-1-contracts-01M8HWBH/spec.md
    sha256: b61f2e2fb064f22de997f08500aa7befbdebf70db19bb9045b3be248a830162a
  plan.md:
    path: .worktrees/slice-1-contracts-01M8HWBH-coord/kitty-specs/slice-1-contracts-01M8HWBH/plan.md
    sha256: e1c5e2ee1f931ff9b386ede44a9ed8a91ed6be50bdfb2c5c2438ba8c73a46c84
  tasks.md:
    path: .worktrees/slice-1-contracts-01M8HWBH-coord/kitty-specs/slice-1-contracts-01M8HWBH/tasks.md
    sha256: 7fa0a1a65df375f7939948466d2dcb48b33f8a7e51b996f5bdbf153ffd1514ef
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  medium: 2
  high: 0
  low: 10
  critical: 0
  info: 0
findings:
- id: F2
  severity: medium
  category: inconsistency
  summary: WP08 work-destination-no-dedup steps 8 and 9 use <job> as the failure-receipt reference; WP01 pins it as <into>.receipt (the prompt's own orchestrator note says so). Left to the WP08 review.
- id: F3
  severity: medium
  category: underspecification
  summary: WP10 lx-restart-floor-live final gone check lands at floor plus sweep window with zero margin, against the prompt's own 1 s margin rule. Left to the WP10 review.
- id: F4
  severity: low
  category: inconsistency
  summary: 'Residual after 56f9d63: spec C-004 and the data-model ownership diagram still describe section ownership and a wave handoff that A14 replaced; the fragment path is now annotated.'
- id: F6
  severity: low
  category: inconsistency
  summary: WP04 says fake_provider with consent_pending and wake_config never starts attach; WP01 says wake_config always starts attach.
- id: F7
  severity: low
  category: terminology
  summary: WP05 says the acknowledge replay writes the channel confirmation; WP03 pins that file as an untrusted candidate (R-21).
- id: F8
  severity: low
  category: inconsistency
  summary: CR-WP06-1 says the CLI sends no launch_proof; WP05 text recorded as satisfying it attaches the proof when present. Both reach unsupported.
- id: F9
  severity: low
  category: ambiguity
  summary: WP06 asks for a labelled HTTP join step; label is CLI-only and http_step forbids extra members (means request_schema).
- id: F10
  severity: low
  category: inconsistency
  summary: WP03 fake_provider into w3 rebinds w3.conv, w3.intent and w3.digest already bound by earlier steps.
- id: F11
  severity: low
  category: underspecification
  summary: WP12/WP13 OI-44 example-infix run-time check has no exemption for echoed example inputs; may false-fail managed runs (not phase 3).
- id: F12
  severity: low
  category: coverage
  summary: NFR-003 is in WP14 refs but no gate checks new Go code stays in the allowed directories; SC-002's named-new-vector clause is not gated.
- id: F13
  severity: low
  category: inconsistency
  summary: WP11 and WP12 mention change requests in fragment files they do not own, then withdraw it; WP14 widens its out-of-map edits beyond A14 (framed as change requests).
- id: F14
  severity: low
  category: underspecification
  summary: WP04 T019 stops until the lead supplies the provider floor value; WP05 points to the WP03/WP04 prompts for the attach argv (fallback given).
---

## Specification Analysis Report (re-run after 56f9d63)

Mission `slice-1-contracts-01M8HWBH`, spec-kitty build 7d4680135. This re-run follows orchestrator commit 56f9d63, which folded F1 and annotated F4. Inputs: spec.md, plan.md (amendments A1 to A15 override the WP table), data-model.md, tasks.md, wps.yaml, the WP01 to WP14 prompts and the charter. Severity follows the charter lean rule.

**Changes from the first run:**

- **F1 resolved.** WP03 attach prefix step 3 now passes `--connect` (from `relay.connect`) and `--provider-program` (from `provider.program`). This matches WP04's per-conversation form, so the floor check sees the fake provider.
- **F5 withdrawn as a false positive.** The `root` fixture has 5 steps, and `install configure` is at index 4 (`/steps/4`). WP01's "step 4" is the zero-based index, which is correct.
- **F4 reduced to LOW.** The fragment path in spec.md and data-model.md now carries the dated A14 note. Only the C-004 wording and the ownership diagram remain, and the prompts follow A14.

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|----|----------|----------|-------------|---------|----------------|
| F2 | Inconsistency | MEDIUM | tasks/WP08 L329-335 vs L600-602 | Step 8 uses `<job>` as the receipt; the pinned name is `<into>.receipt`. | The WP08 review checks it. |
| F3 | Underspecification | MEDIUM | tasks/WP10 L240, L268-274 | The final `gone` check has zero margin. | The WP10 review checks it. |
| F4 | Inconsistency | LOW | spec.md C-004; data-model.md ownership diagram | Residual section-ownership wording. | Note only; A14 wins. |
| F6 | Inconsistency | LOW | tasks/WP04 L304-305; tasks/WP01 L392-396 | The prompts describe fake_provider start semantics differently. | Align with WP01. |
| F7 | Terminology | LOW | tasks/WP05 L304-306 | WP05 calls the file a confirmation. | Call it a candidate. |
| F8 | Inconsistency | LOW | tasks/WP06 L471-474; tasks/WP05 L497-505 | The prompts word the proof attachment differently. | Note only. |
| F9 | Ambiguity | LOW | tasks/WP06 L304, L308 | WP06 asks for a "labelled" HTTP step. | Read it as `request_schema`. |
| F10 | Inconsistency | LOW | tasks/WP03 L296 | Variables are bound again. | Use a `w3p` prefix. |
| F11 | Underspecification | LOW | tasks/WP12 L318-322; tasks/WP13 L333-335 | The OI-44 check has no exemptions. | Defer to phase 4. |
| F12 | Coverage | LOW | tasks/WP14 L159-160 | NFR-003 and part of SC-002 are not gated. | Check at review time. |
| F13 | Inconsistency | LOW | tasks/WP11 L201; tasks/WP12 L114; tasks/WP14 L140-141 | Wording about fragments and out-of-map edits. | Note only. |
| F14 | Underspecification | LOW | tasks/WP04 L210-216; tasks/WP05 L275-278 | The floor value needs input from the lead. | The lead supplies it before WP04 starts. |

**Coverage Summary Table:**

| Requirement Key | Has Task? | Task IDs | Notes |
|-----------------|-----------|----------|-------|
| FR-001 | Yes | WP02 | |
| FR-002 | Yes | WP03, WP06, WP08, WP10 | |
| FR-003 | Yes | WP01, WP03 | |
| FR-004 | Yes | WP06 | |
| FR-005 | Yes | WP10 | |
| FR-006 | Yes | WP08 | |
| FR-007 | Yes | WP01, WP03, WP04, WP08 | |
| FR-008 | Yes | WP14 | |
| FR-009 | Yes | WP03-WP10, WP14 | |
| FR-010 | Yes | WP14 | |
| FR-011 | Yes | WP11 | |
| FR-012 | Yes | WP11 | |
| FR-013 | Yes | WP12, WP13 | |
| FR-014 | Yes | WP01 | |
| FR-015 | Yes | WP01, WP11 | |
| FR-016 | Yes | WP14 | |
| FR-017 | Yes | WP01, WP04 | |
| FR-018 | Yes | WP06 | |
| FR-019 | Yes | WP01, WP05 | |
| FR-020 | Yes | WP14 | |
| NFR-001 | Yes | WP13 | |
| NFR-002 | Yes | WP14 | |
| NFR-003 | Yes | WP14 | not gated (F12) |
| NFR-004 | Yes | WP11 | |
| NFR-005 | Yes | WP11 | |
| Freeze ids (61) | Yes | WP01, WP03-WP10, WP14 | Each id has exactly one owning WP row. |

**Ownership checks:** each of the 175 package files has exactly one owner, and no parallel WPs overlap. Every `create_intent` path is inside its WP's `owned_files`.

**Amendment citations:** every citation carries the text the implementer needs.

**Charter Alignment Issues:** none.

**Unmapped Tasks:** none.

**Metrics:**

- Total Requirements: 25 (20 FR, 5 NFR), plus 61 freeze ids
- Total Tasks: 14 WPs, 83 subtasks
- Coverage: 100%
- Ambiguity Count: 1
- Duplication Count: 0
- Critical Issues Count: 0 (High: 0)

## Next Actions

- Ready for `/spec-kitty.implement`. F2 and F3 go to the WP08 and WP10 reviews.
