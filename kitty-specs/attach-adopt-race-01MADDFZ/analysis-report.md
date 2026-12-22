---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: attach-adopt-race-01MADDFZ
mission_id: 01MADDFZ9YS005PYKBECJJV55K
generated_at: '2026-12-22T03:28:41.631014+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/attach-adopt-race-01MADDFZ-coord/kitty-specs/attach-adopt-race-01MADDFZ/spec.md
    sha256: e7382e3eea9cb03fb10432b7fa8e65a33c44819fe09a27b2e67a3d46dbc87dd2
  plan.md:
    path: .worktrees/attach-adopt-race-01MADDFZ-coord/kitty-specs/attach-adopt-race-01MADDFZ/plan.md
    sha256: 4f9b73da158139d4b17a4abc12c9b94238b1eb7dad0e1a0f7c5313e17c72dcc5
  tasks.md:
    path: .worktrees/attach-adopt-race-01MADDFZ-coord/kitty-specs/attach-adopt-race-01MADDFZ/tasks.md
    sha256: afdadf2e0705fd5fc28e22b79a8f2e8c1d2d9f6c77ac4b4082f3b925200c1cc9
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: blocked
issue_counts:
  high: 1
  critical: 0
  medium: 0
  low: 1
  info: 0
findings:
- id: I9
  severity: low
  category: inconsistency
  summary: C-005 still calls intent expiry the only limit, although FR-005 and WP04 allow an earlier saved deadline to end the wait.
- id: I10
  severity: high
  category: inconsistency
  summary: After Y replaces X’s wait file, WP04 can select a known expiry later than 30 minutes after X’s acknowledgement was recorded.
---

## Specification Analysis Report

**Blocked on I10.** The single-file design is settled. The remaining implementation issue is enforcing the promised 30-minute bound when `attach` returns to X. I9 has one wording discrepancy. C1, C17 and C18 are resolved in the documents.

| ID | Disposition | Evidence |
|---|---|---|
| C1 | Resolved | The plan assigns `saving` to slice 4 and `needs_action` to slice 4a. WP01 must prove `saving` first. It waits for the notification, holds the replay with `hold_request`, reads status after `relay_wait_request`, then calls `relay_release_request`. If it cannot establish that ordering, it stops for the lead’s decision. `plan.md:118–119`, `tasks/WP01-contract-wait-code.md:115–129`. |
| I9 | Open · low | FR-005, the plan, data model, contract and research agree that a saved deadline for the same intent can only move earlier. WP04 tests both directions. C-005 still says “the intent expiry is the only limit.” Calling it the *effective wait deadline* would preserve C-005’s distinction from the handshake timer and align it with FR-005. `spec.md:117,142`, `plan.md:87–94`, `data-model.md:52`, `contracts/wake-wait.md:45`, `research.md:19,53`, `tasks/WP04-attach-waits.md:128–135,167`. |
| I10 | Open · high | The file carries the intent ID. When one record finishes, another unfinished record for the same intent keeps the deadline. WP04 deletes the file once none remain. For two different joins, WP04 correctly lets Y overwrite X’s file. But on return to X, a known real expiry takes precedence, and the saved cap applies only if the file still names X. If that expiry is 45 minutes after X’s acknowledgement, WP04 waits 15 minutes beyond the accepted bound. A longer policy expiry is supported. Carry the bound into the deadline rule and contract, qualify the model’s retention invariant with the overwrite exception, and test X → Y → X with a known later expiry. `spec.md:76,162,168`, `plan.md:87–98`, `data-model.md:23,45–53`, `contracts/wake-wait.md:45`, `research.md:66`, `tasks/WP04-attach-waits.md:128–140,167–168`, `internal/membership/intents.go:130–133`. |
| C17 | Resolved | WP01 publishes the six-field schema. WP03 depends on WP01 and must write the test that validates the actual on-disk bytes before implementing the writer. WP05 separately checks the file produced by a running `attach`. `tasks/WP01-contract-wait-code.md:93–95`, `tasks.md:95–97`, `tasks/WP03-wait-file-and-status.md:78–83`, `tasks/WP05-acceptance.md:126–130`. |
| C18 | Resolved | WP01 owns the CI workflow and the vector gates. It must update the current slice 4 count from 84 to 85 and the exact vector ID list. The historical checkout keeps its count of 60. Those instructions match the two CI invocations. `tasks/WP01-contract-wait-code.md:27–35,131`, `.github/workflows/ci.yml:392–405`, `internal/contracttest/gates/move_test.go:123–132`. |

Read-only review of `3e71024d..7e05e3f0`. The vector proof and runtime tests remain assigned implementation work.

Model: gpt-6.2-astra
