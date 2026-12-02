---
work_package_id: WP01
title: Bind reviewed source and retain manual-only grouping
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- NFR-001
- C-001
- C-002
- C-003
- SC-001
- SC-002
planning_base_branch: codex/queue-prose-contract-pin
merge_target_branch: codex/queue-prose-contract-pin
branch_strategy: Planning artifacts for this mission were generated on codex/queue-prose-contract-pin. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into codex/queue-prose-contract-pin unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
history: []
agent_profile: reviewer-renata
authoritative_surface: .github/workflows
create_intent: []
execution_mode: code_change
model: gpt-6.2-astra
owned_files:
- .github/workflows/issue-queue.yml
- docs/triage/README.md
role: reviewer
tags: []
tracker_refs: []
---

# WP01: Bind reviewed source and retain manual-only grouping

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `reviewer-renata`
- **Role**: `reviewer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Bind agent-bus's existing workflow and operating-guide references to the exact independently reviewed shared source. Remove weekly automatic grouping while retaining manual grouping, automatic issue intake and daily catch-up behind the unchanged activation gate.

## Context

This is the single implementation package for `queue-prose-contract-pin-01M8VNEF`.
The reviewed shared correction resolves a producer/writer prose-contract mismatch.
Its internals and their regression proof belong to the shared-source mission.
This package integrates that correction through the existing caller interface.

The final reviewed source handoff is now available:
`6dedce93940dfab275e25003e087303b335173c5`.
The orchestrator supplies `/tmp/kg-queue-priority-capacity-20261202` as the frozen, read-only source checkout.
Do not substitute another revision or update that checkout.
The old production revision is `8d9f00ef865ccd1f6999f29ed603415520450412`.
Only its two current production references move; historical citations retain their values.
The canonical occurrence map has already been authored and validated.
Use that classification without expanding its replacement scope.

The user approved automatic intake and daily catch-up for agent-bus, kg-automation and rrule-go.
Grouping stays manual, and existing labels are preserved.
This package owns agent-bus's two production files only.
The root orchestrator owns other repositories, remote publication, provider trust and live execution.
The later private manual skill is outside this package.
Do not add further hardening, policy work or rollout mechanisms.

Start implementation through the authoritative workflow command:

```bash
spec-kitty agent action implement WP01 --agent codex --mission queue-prose-contract-pin-01M8VNEF
```

Use the checkout and workflow state returned by that command.
Do not choose a base branch or create a worktree manually.
Read the project's charter and load the required implementation action context.
If a workflow command behaves unexpectedly, preserve the command/output and report it.
Do not fabricate state, edit event logs, or bypass a failing gate.

### Subtask T001: Verify the exact reviewed source handoff

**Purpose**: Establish the immutable source and existing caller contract before changing either production reference.

**Steps**:

1. Read `spec.md`, `plan.md`, `research.md` and `data-model.md` in this mission.
   Apply the approved manual-only grouping amendment wherever older wording differs.
2. Confirm the orchestrator's handoff names exactly
   `6dedce93940dfab275e25003e087303b335173c5`.
   Use the existing review handoff as the source of review authority.
   A matching branch tip alone does not establish independent review.
3. Inspect `/tmp/kg-queue-priority-capacity-20261202` read-only.
   Verify its recorded commit matches the handed-off SHA.
   Do not fetch, checkout, reset, install, regenerate or execute mutation commands there.
4. Inspect the reusable workflow and operations guide at that exact revision.
   Confirm that the caller's referenced source files actually exist.
   Compare the caller's current input names and values with the reusable interface.
5. Confirm that the shared-source review covered the producer/writer contract correction.
   Retain the existing writer guard and the current trust boundary.
   This public package does not reproduce or modify shared implementation internals.
6. Check the canonical occurrence map's two exact production exceptions.
   Confirm their replacement is the handed-off SHA.
   Leave historical records and other occurrences in their classified categories.
7. Record concise verification evidence through the normal workflow handoff.
   Include the exact SHA, inspected source location and interface comparison result.
   Distinguish existing review evidence from checks performed for this integration.
8. If the source, review handoff or map is inconsistent, stop implementation and report it.
   Do not insert a temporary SHA or silently choose a newer source.

**Files**:

- Read `.github/workflows/issue-queue.yml` and `docs/triage/README.md`.
- Read the existing mission occurrence map and source handoff artifacts.
- Read the frozen shared source checkout; do not modify it.
- No production change is expected during this verification subtask.

**Validation**:

- The handoff and frozen checkout resolve to the same exact 40-character SHA.
- Both referenced shared-source files exist at that revision.
- Current caller inputs remain accepted without interface or permission expansion.
- The existing canonical occurrence map covers the two intended references.
- No guessed source or broad historical replacement has occurred.

### Subtask T002: Update the caller and guide within the approved boundary

**Purpose**: Consume the reviewed correction and make grouping exclusively manual while preserving existing intake and catch-up behavior.

**Steps**:

1. In `.github/workflows/issue-queue.yml`, replace the existing reusable-workflow
   source SHA with `6dedce93940dfab275e25003e087303b335173c5`.
   Preserve the source repository and reusable-workflow path.
2. Remove only the weekly grouping cron entry `43 5 * * 0`.
   Retain the daily catch-up cron `17 4 * * *` exactly.
   Do not introduce another scheduled trigger or change schedule frequency.
3. Remove the mode expression's schedule-specific branch that selects `group`.
   The remaining schedule route must select `catchup`.
   Keep manual mode selection and issue-event routing intact.
4. Retain `group` as an available `workflow_dispatch` choice.
   Keep guarded manual apply and takeover false as currently configured.
   Preserve automatic issue intake and its existing event mode.
5. Preserve all other caller inputs, budgets, targets and context limits.
   Preserve the existing activation gate and permissions exactly.
   Do not set the automation repository variable or change provider trust.
6. In `docs/triage/README.md`, update the current shared operations-guide URL
   to the same exact reviewed SHA.
   Preserve the existing source repository and guide path.
7. Amend only the associated operating guidance needed for manual grouping.
   Explain that grouping is selected by manual dispatch.
   Explain that issue intake and daily catch-up remain automatic behind the gate.
   Remove claims that weekly scheduled grouping remains active.
8. State the authorized rollout boundary accurately:
   agent-bus, kg-automation and rrule-go are the three authorized repositories.
   Wider rollout remains on hold.
   Publication and activation timing remain owned by the root orchestrator.
9. Review the complete production diff against the implementation baseline.
   Keep only the two source references, weekly grouping route removal and
   directly corresponding operating guidance.
   Preserve unrelated main-branch content already present in the baseline.

**Files**:

- `.github/workflows/issue-queue.yml`: small source-reference and routing deletion.
- `docs/triage/README.md`: matching guide revision and focused operating guidance.
- No other production file is owned or required.

**Validation**:

- Both current references equal the reviewed SHA and neither retains the old pin.
- The only scheduled cron is the unchanged daily `17 4 * * *`.
- No schedule-to-`group` expression remains.
- Manual `group`, issue intake and daily `catchup` remain available.
- Labels, `.github/issue-queue.json`, rubric, permissions and gate are unchanged.

### Subtask T003: Prove the bounded integration and hand off honest evidence

**Purpose**: Demonstrate a real source update and correct manual-only routing without claiming hosted behavior that has not run.

**Steps**:

1. Run an exact bounded-diff assertion against the implementation baseline.
   Require both source references to equal the final reviewed SHA.
   Permit only the approved routing removal and corresponding guide edits.
   Assert that the two expected production files are the complete changed set.
2. Exercise the assertion's negative control against the old-reference baseline.
   It must reject `8d9f00ef865ccd1f6999f29ed603415520450412`
   as the intended final integration.
   Record that rejection separately from the positive integration result.
3. Assert routing semantics from the final workflow structure:
   manual `group` remains selectable, issue events select `event`,
   and the sole scheduled route selects `catchup`.
   Verify the weekly cron and schedule-to-group branch are absent.
4. Run existing Actionlint and full GitHub workflow schema validation.
   Use the project's established validators and schemas.
   Do not replace full-schema validation with a successful YAML parse.
5. Compare policy, label, rubric, gate and permission values with the baseline.
   Require those values and associated unowned production files to remain unchanged.
   Inspect caller compatibility with the exact frozen shared workflow.
6. Where available, read-only validate the existing queue policy with the
   frozen source's established policy validator and bytecode writes disabled.
   Do not install packages or mutate the frozen source to obtain this check.
   Report unavailable validation accurately rather than inventing a pass.
7. Run the existing public hygiene scanner over the integration diff and
   `git diff --check`.
   Keep private identifiers and unrelated artifacts out of the public change.
8. Return actual check outputs and any limitations to the orchestrator.
   The user-approved timing exception allows local review before positive hosted execution.
   Collection requires the actual default branch, so old hosted runs cannot prove this revision.
   Do not relabel a previous run as a successful run of the new source.
9. Leave remote publication, provider settings, hosted tests, canaries and
   activation to the root orchestrator.
   Passing local checks does not authorize enabling the automation variable.
   Failed live canaries must leave automation disabled.

**Files**:

- Validate the two owned production files and unchanged neighboring policy surfaces.
- Return evidence through the prescribed workflow; do not expand production ownership.

**Validation**:

- The exact-diff check passes the integration and fails its old-pin negative control.
- Actionlint, full schema, routing and unchanged-policy checks have recorded outcomes.
- Hygiene and whitespace checks have recorded outcomes.
- Hosted execution is explicitly pending unless actual new-revision evidence exists.

## Definition of Done

- Both references identify the exact reviewed source; the production diff is bounded.
- Grouping is manual-only; daily catch-up and intake retain their existing gate.
- Policy, labels, rubric, permissions, guarded apply and takeover false are preserved.
- All T003 checks have truthful results and the old-pin negative control rejects.
- The root orchestrator receives source provenance, diff evidence and validation limitations.
- No remote, provider, live-canary or activation action was taken by this implementer.
- Per-subtask completion uses `spec-kitty agent tasks mark-status <Txxx> --status done`
  through the authoritative workflow for T001, T002 and T003; checkboxes are not state.

## Risks

- Mismatched revisions: verify the two references as one atomic review unit.
- Accidental routing deletion: inspect manual, issue and daily schedule paths explicitly.
- Scope drift: reject label, policy, permission and extra hardening changes.
- False hosted confidence: retain the approved timing exception and pending canary condition.

## Reviewer Guidance

Review the complete two-file diff against the implementation baseline and exact frozen source.
Challenge provenance, interface compatibility, diff nonvacuity and unchanged security boundaries.
Verify manual-only grouping and the authorized three-repository guidance agree.
Require genuine negative-control and static-validation evidence.
Treat older hosted runs as historical evidence only; do not infer activation readiness.
Material findings return for correction before approval; the root owns subsequent review and rollout.
