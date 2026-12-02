# Implementation Plan: Bounded issue queue automation

**Branch**: `codex/agent-bus-queue-automatic` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)

## Summary and Engineering Alignment

Keep the public adapter small: one policy, one direct workflow caller and one
operating guide. Supply trusted type meanings and bounded selectors to the shared
runtime; do not duplicate its classifier, validation, digest or write logic.
The operator authorized automatic administration only after hosted canaries pass.
An explicit repository variable stages intake and schedules without activating
them. Parent owns remote publication, tests and switching enrollment true.

Current topic at planning is `kitty/mission-queue-automatic-enrollment-01M8SF24`;
planning/base and consolidation target are `codex/agent-bus-queue-automatic`.
The helper reports branch_matches_target true. The final remote vehicle is a PR
to main, not a direct push. Fresh baseline is 9d826e7, retaining unrelated work.

## Technical Context

**Language/Version**: GitHub Actions workflow YAML and version-1 policy JSON.  
**Primary Dependencies**: Existing reviewed shared Python runtime, GitHub-hosted Actions, Anthropic federation; no new repository production dependencies.  
**Storage**: Existing public issue metadata and one-day Actions artifacts.  
**Testing**: Actual Actionlint parser, canonical shared policy validation, independent full workflow-schema validation, route truth-matrix review and parent-owned hosted positive/refusal/replay canaries.  
**Target Platform**: Public GitHub repository default branch; no Go product changes.  
**Project Type**: Administrative caller/configuration.  
**Performance Goals**: Existing four-call and 150000-character limits; catch-up two targets, grouping three targets in one inference call.  
**Constraints**: Manual-only activation gate until live verification, exact immutable runtime pin, human-priority preservation, no wider enrollment.  
**Scale/Scope**: One repository, two agents, three event actions and two cron schedules.

## Design

### Trusted policy

Add `type_definitions` with exact keys matching Bug, Feature, Documentation,
Research, RFC and Debt, using the existing triage guide meanings. Include the
documented Bug-over-refactoring and Research-before-remedy distinctions without
hardcoding issue numbers. Increase only max_targets from two to three; preserve
four calls and 150000 input characters. The shared runtime uses two-target
event/catch-up caps and three targets for the one-call grouping mode.

### Manual controls

Keep `mode` choice catchup/group, singular numeric `issue` and boolean
`apply_changes` default false. Add string `issues` default empty and
`expected_actions_digest` default empty. The shared runtime validates the bounded
comma list, mutual exclusion and lowercase 64-hex digest. Direct `with` expressions
forward strings without shell interpolation. Manual canaries use the action guard;
unbound separate previews remain advisory.

### Enrollment and routing

The queue job requires repository `kentonium3/agent-bus` and ref `refs/heads/main`.
Manual dispatch remains available regardless of enrollment. Every automatic route
requires `vars.ISSUE_QUEUE_AUTOMATION_ENABLED == 'true'`. Absence or false is off.
The parent has already set/read back false before publication.
GitHub string equality is case-insensitive: true, TRUE and True enable; false,
FALSE, absent/empty, yes and 1 do not. This uses the standard expression comparison,
not a custom exact-case parser. The operator uses lowercase true/false for clarity.

| Event | Mode | Target | Apply | Manual fields |
|---|---|---|---|---|
| Manual dispatch | selected catchup/group | selected issue or bounded issues | selected boolean, default false | forwarded |
| Issue opened | event | event issue number only | true | empty |
| Issue edited with title/body change | event | event issue number only | true | empty |
| Issue edited without title/body change | none | none | none | none |
| Issue reopened | event | event issue number only | true | empty |
| Daily `17 4 * * *` | catchup | bounded rotating batch | true | empty |
| Weekly `43 5 * * 0` | group | bounded rotating group batch | true | empty |

No issue-comment, labeled, typed or pull-request triggers are introduced. Bot
receipts and label/type writes do not produce the selected event actions; the
GitHub token also prevents recursive workflows for its generated events. The
shared receipt/fingerprint filters avoid redoing unchanged work.

### Serialization, authority and failure

The shared workflow is the sole concurrency owner, keyed by repository ID with
`queue: max` and `cancel-in-progress: false`. Do not add a second caller lock.
Keep top-level permissions empty and job contents read, issues write and
ID-token write. Keep takeover literal false and existing federation variables.
The shared runtime owns same-state checking, digest mismatch refusal before any
write, human override protection, bot receipts, duplicates and parent ownership.
No raw model output, secrets or new authority enter the caller.

### Agent-facing steps and token cost

Routing, policy lookup, validation, digest comparison, metadata writes and replay
filtering are mechanical, zero model tokens. Classifier and organizer are judgment
steps within four calls per run. Weekly symptom grouping is one judgment call,
never root-cause analysis. Current observed single-target preview/apply inference
cost is approximately half a cent; exact usage and provider billing remain the
authority. No fixed monthly cost guarantee is made.

## Charter Check

| Principles | Assessment |
|---|---|
| P1, P3, P4, P5, P8, P9 | Satisfies: direct caller delegates mechanical state and writes to their existing owner; no parallel implementation. |
| P2, P6, P7, P14 | Satisfies: GitHub's workflow schema plus version-1 policy and manual-input contract; existing JSON results, receipts and usage; explicit off/verified states. |
| P10, P11 | Satisfies: existing provider boundary and immutable federation scope; no new permissions or credentials. |
| P12, P13 | Core Go product unchanged; hosted queue administration already authorized and no new production dependency. |
| P15 | No store format, migration or restore behavior changes. |
| P16 | No transitional production module or predecessor expansion; deletion budget zero. |
| Review/lean/hygiene | Different-model at-least-author-tier judgment reviews, at most two rounds; parser/hygiene checks; no private identifiers added. |

Inline compiled hygiene wording is older than the current narrative charter.
Both can be satisfied here by adding no private machine identifiers. This is
reported, not silently repaired; neither charter nor compiled governance changes.

## Structure and Documentation Synchronization

- `.github/issue-queue.json`: definitions and grouping target cap only.
- `.github/workflows/issue-queue.yml`: gated routes and manual controls; final
  shared source pin is supplied after the shared mission's independent review.
- `docs/triage/README.md`: definitions/limits/cadence, guarded manual procedure,
  enrollment/pause, live-gate status and immutable shared-guide link.
- Mission artifacts: manual-input schema, route contract, research, data model,
  quickstart, acceptance evidence and reviews.

No Go implementation, product architecture/schema catalogue, INDEX or release
roadmap changes are applicable to this administrative caller. The shared mission
owns its synchronized runtime architecture JSON/narrative and runbook.

## Validation and Evidence

1. Validate policy using the actual new shared validator and compare definition
   keys and meanings with the published six-type guide. Baseline policy lacks
   definitions and cannot pass the new expected contract; corrected policy can.
2. Validate actual YAML with Actionlint, then independent SchemaStore workflow
   JSON schema validation and strict concurrency checks of the shared source.
   The old 1.7.12 parser rejects supported `queue: max`; use only its documented
   exact diagnostic exclusion and retain its unfiltered failure, never a broad
   syntax suppression. Parent provisions the independent schema check.
3. Review the actual expression truth matrix above, including absent/false/true
   enrollment, edited-without-body/title, manual booleans and omitted automatic
   selector/digest fields. Do not add a second bespoke expression interpreter.
   Include TRUE/True positive and FALSE/empty/yes/1 negative enrollment values
   under GitHub's documented case-insensitive string-comparison semantics.
4. Run worktree and commit-range hygiene, whitespace and JSON/schema checks.
5. Parent publishes only after independent plan/WP/complete-diff reviews and CI.
   With enrollment false, verify an automatic event is skipped. Controlled
   classification, digest mismatch/match, duplicate and grouping/replay evidence
   precedes activation; then verify real intake and configured schedules.

No hosted success is claimed by local checks. No duplicate is invented among
real reports; test records explicitly say they are disposable automation fixtures
and are closed afterward. Real symptom groups must preserve parent ownership and
document partial-report scope rather than imply a common cause.

## Implementation Concern Map

### IC-01 — Policy and manual contract

FR-001–002. Changes confined to the existing policy and caller inputs; shared
interface dependency is explicit. Preserve manual defaults and current limits.

### IC-02 — Gated routes and operating guide

FR-003–004. Add event/schedule routing and enrollment gate, document verified versus
pending live steps. Requires IC-01 and final reviewed shared source pin before
final whole-diff review. One cohesive work package keeps these surfaces aligned.
