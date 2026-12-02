# Implementation Plan: Reviewed queue prose contract pin

**Branch**: `kitty/mission-queue-prose-contract-pin-01M8VNEF` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

## Summary

After the orchestrator supplies the final reviewed shared SHA, update the existing shared-workflow reference and matching operations-guide URL; remove the weekly grouping cron and its schedule-to-group expression, then describe grouping as manual-only. The branch is based on fresh public main `e7355a3`; canonical consolidation lands on `codex/queue-prose-contract-pin`. Existing authorization waives repeated discovery; the operational invariants in the specification remain binding.

## Technical Context

**Language/Version**: GitHub Actions YAML and Markdown; no application code change.
**Primary Dependencies**: Existing shared reusable queue workflow, currently pinned to `8d9f00ef865ccd1f6999f29ed603415520450412`; final replacement must be supplied by the orchestrator after consolidated review.
**Storage**: Two existing text files; no new persistent state.
**Testing**: Exact bounded diff assertion (two reference values plus removal of automatic grouping) with old-pin negative control, Actionlint, full workflow schema validation, unchanged-policy assertion, source interface inspection, existing hygiene scanner and independent final-source review.
**Target Platform**: Existing public GitHub Actions runner and Anthropic federated identity arrangement.
**Project Type**: Configuration integration in existing Go repository with `cmd/` and `internal/` and colocated tests.
**Performance Goals**: Preserve current call, target and context budgets exactly.
**Constraints**: No final source guessing, no gate/permission/policy changes; only the explicitly requested weekly grouping schedule and route are removed, no remote or live actions by the author; rollout beyond agent-bus, kg-automation and rrule-go held.
**Scale/Scope**: Two existing production files, plus normal mission evidence.

## Charter Check

The sixteen project principles, design rules, review rule and public hygiene apply. The change preserves the existing single writer, deterministic validation, idempotence and least privilege. It adds no dependencies or domain abstractions. A GPT-6.2-astra reviewer will independently review the final integration authored by GPT-6.2-sol. Both mandatory plain Codex checkpoints run read-only. No new private identifiers are needed, satisfying both narrative and compiled hygiene wording. No new charter exception is proposed.

| Principle | Assessment | Rationale |
|---|---|---|
| P1 deterministic core | Satisfies | Existing mechanical validators remain unchanged; static pin equality costs no inference. Review is the judgment step, bounded to this integration. |
| P2 contracts first | Satisfies | No new surface; existing reusable interface is inspected unchanged. |
| P3 one writer | Satisfies | Existing shared writer retained. |
| P4 state machines | Satisfies | No queue transition changes. |
| P5 idempotence | Satisfies | Existing receipt and replay semantics retained. |
| P6 honest results | Satisfies | Static checks and pending hosted evidence are distinguished. |
| P7 inspectable state | Satisfies | No new hidden state. |
| P8 narrow surfaces | Satisfies | Two existing source references and removal of automatic grouping only. |
| P9 API first | Satisfies | Existing workflow interface retained. |
| P10 named seams | Satisfies | Existing shared runtime integration retained. |
| P11 least privilege | Satisfies | No permissions or identity changes; automatic grouping is removed. |
| P12 dependencies | Satisfies | Existing pinned automation dependency updated; core remains unaffected. |
| P13 distribution | Satisfies | No binary/install changes. |
| P14 observable | Satisfies | Existing usage, diagnostics and receipts retained. |
| P15 fix forward | Satisfies | Reviewed source correction; no data migration or rollback machinery. |
| P16 deletion | Satisfies | No transitional code introduced. |

The user-approved timing exception in [workflow-evidence.md](workflow-evidence.md) changes only the order of hosted execution relative to local review. Actual main-only source collection prevents a genuine positive branch run. Automation stays disabled until the orchestrator publishes the reviewed source and confirms new hosted canaries; older runs are not reused as positive evidence.

## Project Structure

Production surfaces are `.github/workflows/issue-queue.yml` (`uses` SHA, weekly grouping cron removal and removal of the schedule-to-group mode branch) and `docs/triage/README.md` (shared guide URL SHA and manual-only grouping guidance). `.github/issue-queue.json`, all permissions, intake and daily catch-up routing, and unrelated newer main changes are preserved.

Mission evidence lives under `kitty-specs/queue-prose-contract-pin-01M8VNEF/`. No new interface contract is introduced; canonical metadata records `contracts: none` with rationale.

## Approach and occurrence classification

The same old revision occurs in two semantically different locations. Bulk-edit classification is enabled. Before implementation, load the official occurrence-map template, set all eight categories to `do_not_change`, then add exact-path `manual_review` exceptions for the two production files. The map's exact replacement is finalized only when the orchestrator supplies the real reviewed SHA. Historical mission records and other occurrences retain their existing source citations. Validate the map with the installed canonical schema before claiming implementation. Do not put a guessed or temporary source revision into either production file.

The orchestrator has already fixed the scope to these two reference updates and removal of automatic grouping, so no further category ambiguity requires user input. This dependency update is reviewed as a trusted first-party source change: inspect the exact final commit's reusable interface and operations guide, verify no dependency/permission expansion, and rely on the shared mission's independent regression/security review for the implementation. No package install or downloaded execution is required. Supply-chain directive controls are therefore satisfied by immutable source pinning, exact source provenance, static interface comparison and retained permissions; the adversarial supply-chain challenge is explicitly deferred to the mandatory final-source independent review, which must check those assumptions before approval.

## Implementation Concern Map

### IC-01 — Bind public integration to reviewed source

- **Purpose**: Consume the reviewed shared correction consistently without altering queue operation boundaries.
- **Relevant requirements**: FR-001, FR-002, FR-003, NFR-001, C-001, C-002, C-003, SC-001, SC-002.
- **Affected surfaces**: The two existing production files and mission verification evidence.
- **Sequencing/depends-on**: Final reviewed shared SHA supplied by the orchestrator; no implementation before this handoff.
- **Risks**: Mismatched documentation revision, accidentally changed routing or permissions, falsely representing older hosted evidence, or activating before live canaries pass.

## Validation and handoff

1. Assert both exact references equal the final source; the only additional workflow changes remove the weekly grouping cron and schedule-to-group branch. Assert that manual group remains selectable, issues route to event, and the sole daily schedule routes to catchup. Preserve all inputs, permissions, policy and labels; documentation changes explain manual-only grouping and the authorized three-repository rollout boundary. Confirm the same check rejects the current old revision as the intended final integration.
2. Run existing Actionlint and full workflow JSON schema validation; compare caller inputs/outputs with the exact final shared workflow. Read-only validate the existing policy with the final shared policy validator if available through the orchestrator-owned clone, using bytecode writes disabled.
3. Run existing hygiene checks over the mission diff, `git diff --check`, and independent final-source native review.
4. Canonically accept and consolidate, run the mandatory complete-diff plain Codex review, canonical mission review and retrospective; fix material findings before handoff.
5. Return a clean branch and actual evidence to the orchestrator. Publication, provider trust updates and live grouping canaries remain separate orchestrator actions. This mission does not set the automation variable.

## Approved scope amendment

The user explicitly resumed: “Get agent-bus, kg-automation, rrule-go operating. KEEP GROUPING MANUAL and preserve labels. Build private manual skill afterward. Only stop for Anthropic settings.” This supersedes the prior weekly automated grouping route and prior rollout hold for the three named repositories only. The public adapter owns agent-bus; the orchestrator owns the other callers and later private skill. Remove cron `43 5 * * 0` and its explicit schedule-to-group mode expression. Retain cron `17 4 * * *`, manual `group` choice, issue intake, guarded manual apply, takeover false, labels, policy, rubric, gates and permissions. No automatic group route remains. The final shared-source dependency and honest hosted timing conditions remain unchanged.
