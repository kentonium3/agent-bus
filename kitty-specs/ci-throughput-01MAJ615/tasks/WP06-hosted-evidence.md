---
work_package_id: WP06
title: Hosted evidence and operating notes
dependencies:
- WP05
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- FR-009
- FR-010
- FR-011
- NFR-001
- NFR-002
- NFR-003
- C-001
- C-002
- C-003
- C-004
- SC-001
- SC-002
- SC-003
- SC-004
- SC-005
- SC-006
- SC-007
planning_base_branch: feat/ci-throughput
merge_target_branch: feat/ci-throughput
branch_strategy: Planning artifacts for this mission were generated on feat/ci-throughput. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/ci-throughput unless the human explicitly redirects the landing branch.
subtasks:
- T030
- T031
- T032
- T033
- T034
phase: E - Acceptance and release evidence
history:
- at: '2026-12-23T20:18:32Z'
  actor: codex
  action: Authored task prompt for operator finalization
agent_profile: analyst-annie
authoritative_surface: kitty-specs/ci-throughput-01MAJ615/
create_intent:
- kitty-specs/ci-throughput-01MAJ615/acceptance.md
execution_mode: planning_artifact
model: sonnet-5.5
owned_files:
- kitty-specs/ci-throughput-01MAJ615/acceptance.md
role: analyst
tags: []
task_type: research
tracker_refs: []
---

# Work Package Prompt: WP06 – Hosted evidence and operating notes

## ⚡ Do This First: Load Agent Profile

Load `analyst-annie` using `/spk-charter-profile-load`, role `analyst`, tool `claude`. Read the current review feedback in the mission event log before resuming a returned package.

## Objectives & Success Criteria

Turn the [quickstart](../quickstart.md) into reproducible evidence for the final PR. Compare *executed steps* as well as named check conclusions. The implementer prepares fixtures, expected results and offline checks. **Only the orchestrator** pushes branches, opens or retargets PRs, cancels or retries jobs, requests dispatches, reads hosted checks and posts evidence. Implementers never push.

**Model choice.** Sonnet 5.5 can compare the supplied receipts against explicit limits and inventories. A separate Opus reviewer checks fixture equivalence, SHAs and the shipping decision.

## Context & Branch Strategy

Use [SC-001 through SC-007](../spec.md#measurable-outcomes), the [job table](../contracts/jobs.md) and the [shard verifier](../contracts/shard-cli.md#required-os-result). Planning and merge target are both `feat/ci-throughput`. Use the execution worktree allocated from `lanes.json`; the orchestrator handles one final PR to main. WP05 is the only dependency. Before collecting final receipts, agree which code revision will ship.

The project lead owns the scheduled/manual receipts and responds to a red nightly. Those observations are possible after landing. Record a separate pre-shipping verdict and post-landing/pre-rollout verdict.

## Subtasks & Detailed Guidance

### T030 – Establish the acceptance record and its red controls

In `acceptance.md`, define a row per observation in the quickstart. Record event, base/head/tested SHA, run ID, attempt, URL, expected work, observed work and conclusion. Identify synthetic controls explicitly. Prepare the three clean child diffs, red variants, and the one-line permitted-base substitution in the handoff text. Keep disposable changes out of the delivered files.

First assess the empty record: the shipping verdict must be **unproven**. In a scratch copy try a missing Windows slot and a 2,401-second maximum. Both must fail the timing test. Verify that a complete fixture with a 2,400-second maximum passes that particular test. A modelled timing or fixture cannot satisfy the hosted requirement.

### T031 – Demonstrate reduced, full and retargeted PRs

**Orchestrator** creates the disposable base from the agreed delivery candidate, changes only the permitted-base literal there, and returns both SHAs and the one-line diff. Orchestrator opens the prose, API-test-only and frozen-contract child PRs and supplies check/step exports, including both workflows’ IDs. Use the expected families and negative controls from [quickstart §2](../quickstart.md#2-probe-names-and-cancellation-early-then-verify-selection). Verify all 20 exact names appear once. Record the separate fail-full result for a failed selector, including every slot call.

**Orchestrator** exercises the ordinary feature-base control under the delivered main-only policy, retargets that full-run PR to main and reports whether a new run appeared. Never retarget a reduced probe-override PR into main. Have the orchestrator return the failed hygiene, broken document-reader and selected-work fixtures as well as their passing parents. Confirm each red result came from the intended check. Reuse WP04’s cancellation and matrix-name receipts. On cancellation record all 20 conclusions and judge the 19 CI-owned names.

### T032 – Verify complete shards, partial retries and native timings

**Orchestrator** supplies the full final PR’s nine worker records, the three reducer results, logs for the owning migration diagnostic, and a same-run failed-slot retry and dependent reducer. Include each slot's latest native conclusion and unmodified manifest, per-attempt timing and tested SHA. Compute completion minus native job start, including setup, for each worker. List all four Windows durations and their maximum. Report eligible queue delay separately from time waiting for predecessors; identify the source of each interval.

Using those captures offline, reproduce one shard on a matching native OS with the quickstart’s pinned binaries. If this host lacks that OS, the orchestrator obtains a matching native local-worker receipt. Compare actual outcome IDs. Feed copies with a missing outcome, an equal-count duplicate substitution, an unauthorized exclusion and a failed latest slot into the real verifier. Each must turn a passing result red. Archive the mixed-attempt success, with exactly one latest result from each slot, and the latest-failure rejection. Record the model separately from the measured maximum of ≤2,400 seconds.

### T033 – Apply the main merge gate and publish pre-shipping evidence

**Merge gate: no reduction ships until the separate concurrency fix is on main (see #357) and three real overlapping main pushes after that fix have each finished full verification.** Prepare a three-row chronology. The orchestrator obtains proof of inclusion on main, the three tip SHAs, creation/start/end times, actual job inventories and conclusions. Check the first run remained active when the second and third arrived. A probe branch, displaced pending run or cancelled tip fails this gate.

**Orchestrator** opens/updates the final PR, reviews the full run on its actual tested revision and publishes links to the three clean scopes, red controls, WP04 probes, real main overlap and native timings. Record the final head and tested merge SHA separately. The orchestrator arranges the mission-level consolidated-diff review after mission consolidation and before main. If finalization changes the feature tip, the orchestrator binds the final check receipts to that actual tip before main merge. This release gate remains in force after the planning-artifact lane hands off. Keep the evidence-only PR-body updates off the frozen head. If code or the tested integration changes, verify the new candidate and refresh affected evidence. Do not merge the permitted-base override.

### T034 – Record the post-landing rollout handoff

Give the **project lead** the candidate SHA and the exact [post-landing checks](../quickstart.md#1-separate-the-shipping-and-rollout-gates). **Orchestrator**, for the lead, obtains the actual default-main scheduled full run and manually dispatches the rollout candidate, returning run IDs, events, tested SHAs, full native coverage, hygiene, frozen validation/index results and conclusions. Both receipts are due after landing and before the first rollout. The project lead owns follow-up on any red nightly.

Also retain the positive control that a change reducing on a real main-target PR executes full when pushed to main and confirm protected-main check enforcement. Before landing, record these observations as pending with their owner. The orchestrator appends real receipts to the record after landing or links them from the final PR. Pre-merge task review can accept the documented handoff; it cannot assert those outcomes or authorize rollout in their absence.

## Test Strategy

Use fixtures on disk, temporary roots and locally managed test binaries only. Never use a live agent-bus server. Run local Go commands through `nice -n 19 env GOMAXPROCS=8`, including the local shard command in the quickstart. Example for a supplied worker capture:

```sh
nice -n 19 env GOMAXPROCS=8 go run ./internal/buildgate/civerify shards \
  --contracts docs/design/slice-1-contracts --goos windows --count 4 \
  --sha "$TESTED_SHA" --run-id "$RUN_ID" --attempt "$ATTEMPT" --workers "$WORKERS"
```

Run **TimingReceiptCheck** on the orchestrator’s normalized JSON array (`goos`, numeric `slot`, `elapsed_seconds` computed from the hosted start and completion timestamps). This is an offline receipt check. Keep the original timestamps and queue observations alongside it.

```sh
nice -n 19 env GOMAXPROCS=8 jq -e '
  def slots($os): [.[] | select(.goos == $os) | .slot] | sort;
  length == 9 and slots("windows") == [1,2,3,4] and
    slots("linux") == [1,2,3] and slots("darwin") == [1,2] and
    all(.[]; (.elapsed_seconds | type) == "number" and .elapsed_seconds >= 0) and
    ([.[] | select(.goos == "windows") | .elapsed_seconds] | max) <= 2400
' "$TIMINGS"
```

**MainOverlapCheck** compares the three completed runs’ identities, full job lists and timing under T033. Start by replacing the third run with a cancelled or nonoverlapping run in a copy. That evidence must fail. Restore the authentic third run and verify all three pass. **RequiredNamesCheck** compares actual names and counts to the jobs contract; on an ordinary run remove one CI-owned name, and on a cancelled run set one conclusion to success or skipped, and observe failure each time. A name missing from a cancelled run is accepted, because it blocks the merge (ruling of 2026-12-24). A companion-only green result passes this cancellation comparison when all 19 CI-owned conclusions meet the criterion.

Start with the empty or inconsistent evidence in T030 and the red captures in T032. Repeat against the real passing receipts. A missing record stays unproven. This package owns `acceptance.md` only. The orchestrator makes any correction to the quickstart: `finalize-tasks` refuses a planning package that owns an existing mission file (open-kitty/spec-kitty#8508; workaround approved by Kent, 2026-12-23). Report a needed quickstart change in the handoff.

## Definition of Done & Review Guidance

- Independent reviewer can reproduce named scopes, per-slot coverage and elapsed times from the orchestrator’s raw receipts. The slowest Windows shard meets the setup-inclusive limit.
- All prerequisites for shipping are evidenced on their specified branches. The unmodified delivery base permits only main. Any future rollout receipt has a named owner and deadline.
- The final PR carries the immutable candidate's evidence. Status, progress and returned review feedback live in the Spec Kitty event log.
