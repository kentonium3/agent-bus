# Research and Decisions

- The production classifier previously received only type names. The shared fix
  accepts trusted `type_definitions`; this adapter supplies the existing six
  meanings. Work-type semantics and component labels remain separate.
- Shared inputs are `issues` and `expected_actions_digest`; output is
  `actions_digest`. The guard compares the prepared effective action set before
  receipts/writes, preserving independent freshness and ownership checks.
- Group inference already uses one call. Keep four-call/150000-character budgets
  and raise target cap only to three; shared catch-up cap derives two.
- Use one repository enrollment variable, default off, rather than publishing a
  second trigger revision after canaries. Parent has verified false. Do not
  activate in this local mission.
- Shared workflow owns the only concurrency group; no second caller lock.
- Current official GitHub workflow syntax supports `queue: max`; Actionlint
  1.7.12 rejects that key. Root verified upstream issues 657 and 746 and provisions
  independent full workflow schema validation plus strict queue/cancel controls.
  Preserve the unfiltered failure and narrowly exclude only this exact known
  unsupported-key diagnostic when checking shared source.
- Avoid a bespoke expression interpreter or new repository dependency solely
  for tests. Actual parser/schema/policy checks, independent truth-matrix review
  and hosted enable/disable canaries validate the changed surface.

## Primary references

- [Workflow syntax and concurrency](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax)
- [GitHub token recursion behavior](https://docs.github.com/en/actions/concepts/security/github_token)
- [Default-branch event execution](https://docs.github.com/en/actions/how-tos/troubleshoot-workflows)
- [OIDC claims](https://docs.github.com/en/actions/reference/security/oidc)
- [Actionlint queue syntax report](https://github.com/rhysd/actionlint/issues/657)
- [Actionlint follow-up](https://github.com/rhysd/actionlint/issues/746)

Root verified these current primary sources during design. Source/installation
identity of Spec Kitty is the prior verified UV git provenance, not a version
banner. No tool installation or host service is changed by this adapter mission.

## Procedural evidence

Before mission create the caller used an absence file scan instead of the skill's
canonical resume probe. This omission was reported to the parent; create succeeded
once and the canonical post-create probe verified the unique returned incomplete
scaffold, matching identity, PR target and topology. No create retry or lifecycle
metadata repair occurred. The parent authorized continuing the prescribed flow.

The compiled AGENT_BUS_PRINCIPLES hygiene wording conflicts with newer narrative
allowances. The task adds no private identifiers, satisfying both; no charter or
compiled state is edited.
