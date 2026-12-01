---
work_package_id: WP01
title: Stage bounded queue enrollment
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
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
planning_base_branch: codex/agent-bus-queue-automatic
merge_target_branch: codex/agent-bus-queue-automatic
branch_strategy: Planning artifacts for this mission were generated on codex/agent-bus-queue-automatic. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into codex/agent-bus-queue-automatic unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
history: []
agent_profile: reviewer-renata
authoritative_surface: .
create_intent: []
execution_mode: code_change
model: gpt-6.2-astra
owned_files:
- .github/issue-queue.json
- .github/workflows/issue-queue.yml
- docs/triage/README.md
role: reviewer
tags: []
tracker_refs: []
---

# WP01 — Stage bounded queue enrollment

## ⚡ Do This First: Load Agent Profile

Run `/spk-charter-profile-load` for the profile assigned in frontmatter before
work. Implementation uses `implementer-ivan`; review handoff uses
`reviewer-renata`. Apply the loaded profile and action-scoped charter context.
Read the mission spec, plan, research, data model and `wps.yaml` before editing.
The mandatory post-plan Codex review approved the plan with no findings.

Enter this package through its authoritative implementation command:

```sh
spec-kitty agent action implement WP01 --agent codex --mission queue-automatic-enrollment-01M8SF24
```

Use the workflow-provided implementation location. Do not manually create or move
worktrees, write lane state or simulate a workflow transition.

## Objective

Stage automatic queue administration for `kentonium3/agent-bus` while keeping
repository enrollment off until the parent completes hosted gates. Deliver one
cohesive change to policy, direct reusable-workflow caller and operating guidance.
Keep manual preview available and preserve the existing human-ownership rules.

## Context and Boundaries

This package owns exactly the three paths in its frontmatter. Other agents may
be working concurrently; preserve their work and do not edit outside these paths.
Changes are direct JSON/YAML and documentation. Add no production code, test
framework, bespoke workflow-expression interpreter or new dependency.

The shared runtime owns collection, validation, classification, action digests,
receipts, duplicate links, grouping, freshness checks and issue writes. This caller
supplies policy and inputs; it must not reimplement those mechanisms.

The shared workflow is the sole concurrency owner. It serializes by repository ID
with `queue: max` and `cancel-in-progress: false`; add no caller concurrency lock.
Preserve existing CI, federation variables, labels, types and runtime protections.

The parent owns remote publication, PR/CI operations, hosted canaries, final source
handoff and activation. Local delivery remains `OFF_STAGED`; do not change the
repository variable or claim any hosted gate passed from offline evidence.

The final shared SHA is not yet known. Retain the existing full source pin
`67e70351dfb98121fe14e44315738e22ab87a452` until the reviewed handoff arrives.
Before finishing, review the actual integrated replacement revision and make the
caller and shared-guide link agree on that full immutable SHA. An absent handoff
is an explicit unresolved integration dependency, never a reason to invent a pin.

## T001 — Supply Trusted Type Meanings and Bounded Policy

Edit `.github/issue-queue.json` using the existing version-1 policy contract.
Add `type_definitions` whose keys exactly match all six configured native types.
Use the current triage guide meanings as the semantic source:

| Key | Required meaning |
|---|---|
| Bug | Existing behavior violates an intended or documented contract. |
| Feature | Adds or changes a user-facing capability. |
| Documentation | Changes documentation without changing product behavior. |
| Research | Gathers evidence to resolve an uncertainty or evaluate options. |
| RFC | Proposes a concrete design or policy for decision. |
| Debt | Improves internal structure or maintainability while preserving intended behavior. |

Keep the Bug-over-refactoring distinction: incomplete diagnosis does not turn a
known contract violation into Research or Debt. Research gathers evidence before
choosing a remedy; an RFC asks for a decision on a concrete proposal. Work type,
priority and component remain separate dimensions. Do not hardcode issue numbers.

Change only the intended target limit to `max_targets: 3`. Preserve `max_calls: 4`
and `max_input_chars: 150000`, together with existing unrelated policy limits.
The shared runtime derives two-target event/catch-up handling and three-target
one-call grouping. Raising the grouping cap does not expand the inference budget.

Acceptance: the actual shared validator accepts the revised policy; its six
meaning keys exactly equal the configured types and match the published guide.

## T002 — Add Manual Controls and Gated Automatic Routes

Edit `.github/workflows/issue-queue.yml` as a direct reusable-workflow caller.
Keep dispatch choices `catchup` and `group`, numeric singular `issue`, and boolean
`apply_changes` defaulting to false. Add string `issues` and
`expected_actions_digest`, both defaulting to the empty string.
Forward manual strings directly with expressions, without shell interpolation.
Shared validation owns comma-list parsing, bounded selection, mutual exclusion
with singular `issue`, and lowercase 64-hex digest validation.

Require repository `kentonium3/agent-bus` and ref `refs/heads/main` for the queue job.
Manual dispatch bypasses the enrollment switch while retaining those boundaries.
Every automatic route additionally requires
`vars.ISSUE_QUEUE_AUTOMATION_ENABLED == 'true'`; absent and false are disabled.
GitHub string equality is case-insensitive: true/TRUE/True enable, while
false/FALSE/absent/empty/yes/1 do not. Use lowercase true/false operationally.
Do not confuse the policy's existing enabled field with enrollment authority.

Implement these routes and no additional trigger families:

| Event | Mode | Target | Apply | Manual strings |
|---|---|---|---|---|
| workflow_dispatch | selected catchup/group | selected issue or issues | selected boolean, default false | forwarded |
| issues opened | event | event issue number | true | empty |
| issues edited, title or body changed | event | event issue number | true | empty |
| issues edited, neither changed | no job | none | none | none |
| issues reopened | event | event issue number | true | empty |
| schedule `17 4 * * *` | catchup | bounded rotating batch | true | empty |
| schedule `43 5 * * 0` | group | bounded rotating group batch | true | empty |

For schedules provide the shared runtime's unselected batch sentinel rather than
an issue number. Automatic `issues` and `expected_actions_digest` remain empty.
Inspect event-change presence for edited routing; unrelated edits must do no work.
Do not add issue-comment, labeled, typed or pull-request triggers.

Keep top-level `permissions: {}`. The queue job grants only `contents: read`,
`issues: write` and `id-token: write`. Keep `takeover: false` literal and preserve
all existing federation inputs and scope. Do not broaden credentials or authority.

Acceptance: disabled automatic events execute zero administration jobs; the same
enabled counterparts route correctly, and manual preview works in either state.
Evidence for actual execution is parent-owned hosted work, not a local claim.

## T003 — Synchronize the Operating Guide

Update `docs/triage/README.md` so its current-behavior description matches policy
and caller, including staged automatic triggers and the off enrollment switch.
Retain the taxonomy and priority explanations and correct obsolete statements
that all triggers are manual or that grouping cannot inspect three reports.

Document daily catch-up at 04:17 UTC and weekly grouping Sunday at 05:43 UTC.
State two-target event/catch-up and three-target grouping limits, four calls and
150000 aggregate input characters. Grouping records related symptoms without
asserting a shared root cause or taking over existing parents.

Explain singular versus bounded plural manual selection, preview by default,
`actions_digest` output and optional `expected_actions_digest` guarded apply.
A separate unbound preview is advisory because each run performs fresh inference.
Digest matching does not waive freshness, holds or human-override protection.
Mismatched guarded actions must be refused before receipts or issue writes.

Describe the parent-owned activation sequence: publish with enrollment false,
prove disabled routing, run classification and digest mismatch/match canaries,
verify duplicate linking and real grouping plus unchanged replay/readback, then
activate and verify intake and schedules. Mark each hosted gate pending unless
actual evidence is supplied. Wider rollout and private harness enrollment stay off.

Explain pausing automatic work by setting enrollment false and reading it back;
inspect/cancel queued or active runs and verify terminal states as appropriate.
Keep manual preview and existing CI available; disabling the workflow itself is
an emergency stop that also removes manual dispatch.

Keep public evidence/artifact retention guidance and provider-versus-runner cost
separation. If quoting approximately half a cent per observed single-target run,
label it observed usage rather than a guaranteed per-run or monthly price.
Keep the shared operations guide linked to the same reviewed full SHA as caller.

## T004 — Validate Real Contracts, Routing and Integrated Pin

Use actual tools against actual artifacts; retain command results and limitations
in the workflow's permitted evidence surface without expanding this WP's edits.

1. Parse JSON and run the canonical new shared policy validator. Demonstrate the
   old policy lacks the required definitions and the revised counterpart passes.
2. Run actual Actionlint against the caller. Validate workflow structure with the
   parent's independent full SchemaStore workflow-schema check as well.
3. Inspect the actual pinned shared workflow's single concurrency owner, repository
   key, `queue: max` and `cancel-in-progress: false`. If Actionlint 1.7.12 rejects
   supported `queue: max`, retain the unfiltered failure and use only the documented
   exact unsupported-key diagnostic exclusion; never suppress unrelated errors.
4. Independently review actual expressions against the route table: each automatic
   route with enrollment absent, false and true; matching and wrong repo/ref;
   include TRUE/True positive and FALSE/empty/yes/1 negative enrollment values
   using GitHub's documented comparison semantics, not a custom interpreter;
   edited title, body and neither; both manual modes and apply false/true; automatic
   empty selectors/digest and manual forwarding. Add no expression interpreter.
5. Verify exact type keys, limits, least privilege, literal takeover false and no
   caller lock. Check whitespace, scoped diff hygiene and unchanged unrelated CI.
6. After handoff, inspect the real reviewed shared revision's declared inputs and
   policy support, confirm its full pin matches the guide, and repeat relevant
   parser/schema/policy checks against that integrated revision before completion.

Unavailable validation or a missing shared handoff remains pending and explicit.
Parent-run hosted positive/refusal/replay canaries supply execution evidence.

## Definition of Done

All four subtasks satisfy their acceptance conditions across the three owned
files. Policy, route expressions and guide agree; actual integrated-pin validation
passes and material independent review findings are fixed. Local evidence is
reported accurately, with hosted gates and enrollment activation left to parent.
The workflow's review handoff identifies checks run, results and remaining hosted
dependencies. No remote actions or enrollment changes occur in this package.

## Risks

A premature shared pin may lack new inputs or policy validation; retain the
current pin until handoff and inspect the integrated source before finish.
Expression mistakes can bypass enrollment or lose false booleans; compare enabled
and disabled counterparts and inspect actual typed manual input handling.
Double concurrency locks can block reusable calls; keep the shared owner alone.
Parser limitations can hide unrelated syntax errors; retain exact diagnostics.

## Reviewer Guidance

Review the full three-file diff together against FR-001–004 and all referenced
constraints. Focus on automatic gate grouping, repo/main authority, edit filtering,
manual false preservation, selector/digest emptiness on automatic routes, and
immutable pin agreement. Verify no policy budget or permission creep occurred.
Check claims against evidence: local syntax and truth-table review cannot prove
hosted classification, refusal, duplicate/group correctness, replay or activation.
