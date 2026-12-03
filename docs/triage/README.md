# Issue triage

Agent-bus uses native GitHub issue types for work classification and labels for priority, component, triage state and optional concerns. This taxonomy covers intended operation both with T3 and without T3; native wake and delivery have a distinct component alongside external integrations. The labels describe intended ownership, not a claim that each capability is implemented.

Queue maintenance uses the bounded **Issue queue administration** workflow, the shared runtime pinned in [the caller](../../.github/workflows/issue-queue.yml), and this repository's [policy](../../.github/issue-queue.json). Manual dispatch defaults to preview. Intake and scheduled routes are staged behind the repository variable `ISSUE_QUEUE_AUTOMATION_ENABLED`. GitHub compares this string to `true` without case sensitivity, so `true`, `TRUE` and `True` enable it. An absent value, `false`, `FALSE`, an empty string, `yes` or `1` leaves automatic administration off. Use lowercase `true` and `false` operationally. A label or issue type does not authorize implementation, merge or changes to a running deployment.

## Native issue types

Use one primary type after triage. The six types used by this repository are:

| Type | Meaning |
|---|---|
| Bug | Existing behavior violates an intended or documented contract. |
| Feature | Adds or changes a user-facing capability. |
| Documentation | Changes documentation without changing product behavior. |
| Research | Gathers evidence to resolve an uncertainty or evaluate options. |
| RFC | Proposes a concrete design or policy for decision. |
| Debt | Improves internal structure or maintainability while preserving intended behavior. |

Research seeks evidence before choosing a remedy; an RFC seeks a decision on a concrete proposal. Debt is a selected maintenance task that preserves intended behavior. A known defect remains a Bug even if its diagnosis is incomplete or its fix requires refactoring. These six meanings are supplied to the classifier through `type_definitions` in the trusted policy. An epic is a grouping flag and retains a primary type. Types are defined at account level; other account types, such as Task, need not be removed to use this set here.

## Priority labels

Use exactly one priority on each triaged open issue. An issue awaiting initial triage may have none. Priority expresses intended order, not approval, readiness or a guaranteed delivery date. Apply the same definitions to every work type.

| Label | Description | Assignment rule |
|---|---|---|
| `P0` | Immediate containment: active compromise, data loss, or critical operational outage. | Interrupt planned work. Stop affected operations where necessary; restore safety or service first. |
| `P1` | Next intended work: protects current operations or unlocks an explicitly selected milestone. | Address before ordinary backlog once dependencies clear. A prerequisite qualifies only when its milestone is explicitly selected. |
| `P2` | Normal backlog: worthwhile work without an immediate operational or milestone deadline. | Schedule according to project direction, dependencies and available capacity. |
| `P3` | Low urgency: polish, narrow defects with acceptable workarounds, or optional improvements. | Address when convenient or when related work makes it economical. |

Security is not automatically P0. An unapproved proposal is not automatically P3. A blocked issue retains its priority.

## Component labels

Use one primary area after triage; add a secondary area when an issue crosses a component boundary. GitHub labels do not encode which is primary, so state the primary area in the issue when more than one is assigned.

| Label | Description |
|---|---|
| `area/bus-core` | Message persistence, cursors, transport, and shared CLI, HTTP and MCP plumbing. |
| `area/participation` | Identity, credentials, grants, enrolment, sessions, roles, projects, programs and hats. |
| `area/coordination` | Assignment, claims, obligations, replies, manager detection and escalation. |
| `area/control-suite` | Controller operation, dashboard, roster, health and operator observability. |
| `area/install-update` | Release packaging, installation, upgrades, rollback and cleanup. |
| `area/integrations` | Provider adapters and external integrations, including T3. |
| `area/wake` | Native wake receivers, launchers, delivery health and recovery, including operation without T3. |
| `area/docs` | Documentation organization, navigation, glossary and editorial conventions. |
| `area/tooling` | Build and test infrastructure, contract verification and development tools. |

Identity, grants and membership records belong to participation; roster views belong to control-suite. Hats are separate account or work contexts whose isolation is owned by participation. Persistence and transport belong to bus-core; assignment and obligations belong to coordination. Integration runtime behavior belongs to integrations, while its installation and release mechanics belong to install-update. Native wake and delivery belong to wake; that label does not imply a frozen or retired backend. A Documentation issue about enrolment normally uses participation; area/docs covers the documentation system itself.

## Triage state labels

Use at most one state label. Ordinary actionable backlog needs none. Operators transition decision, blocked and deferred labels when their meaning changes. The queue pilot removes needs-triage only after verified classification; needs-decision holds automated changes.

| Label | Description |
|---|---|
| `status/needs-triage` | Initial classification, relevance or priority still needs review. |
| `status/needs-decision` | A named scope, design or approval decision is required before proceeding. |
| `status/blocked` | A concrete dependency prevents progress; the dependency is identified in the issue. |
| `status/deferred` | Deliberately postponed; rationale and a revisit trigger are recorded in the issue. |

Record the decision owner, dependency or deferral trigger in the issue as applicable. If several constraints apply, use the state describing the next required action and record the others in the body. P2/P3 backlog is not automatically deferred.

## Optional concern and grouping labels

| Label | Description |
|---|---|
| `epic` | Groups related issues under a shared outcome and acceptance criteria. |
| `security` | Concerns authorization, credentials, privacy or protection of data and execution. |
| `platform/windows` | Work specific to Windows behavior or native verification. |
| `platform/macos` | Work specific to macOS behavior or native verification. |
| `platform/linux` | Work specific to Linux behavior or native verification. |

Platform labels identify specific applicability; do not list every supported platform on ordinary cross-platform work. Security is a cross-cutting concern and does not replace a component label.

## Community contribution labels

| Label | Description |
|---|---|
| `good first issue` | Small, well-scoped work suitable for a first contribution. |
| `help wanted` | Contributions are welcome; scope and acceptance criteria are documented. |
| `accessibility` | Accessibility barriers affecting use of the product or its documentation. |

Community labels supplement the issue type, priority and component. They do not assign an issue or guarantee review capacity. Before marking a good first issue, provide enough context for a contributor to begin without private project knowledge.

## Closure labels

| Label | Description |
|---|---|
| `duplicate` | Closed because another linked issue tracks the same work. |
| `wontfix` | Closed by an explicit decision not to pursue; rationale is recorded. |

## Capture and review

The six [issue templates](../../.github/ISSUE_TEMPLATE/) select a native issue type and the initial status/needs-triage label through GitHub's built-in template handling. They do not assign priority. Once automatic enrollment is enabled, issue submission can trigger the queue workflow described below. Capture what is known and make missing evidence explicit. Do not include credentials, private conversation history or unredacted personal data.

During review, check applicability against current contracts and decisions. Select a type, priority, primary area and any necessary state or concern labels. Record a short priority rationale and dependencies. Remove needs-triage when initial review is complete. Assignment, contribution coordination and deployment authorization are separate from classification.

For manual review, dispatch `catchup` or `group` and leave `apply_changes` false. Use `issue` for one issue, or leave it at zero and use `issues` for a comma-separated explicit selection. Leave both unselected for the bounded rotating batch. Catch-up and intake handle at most two targets; grouping handles at most three complete reports in one model call. The existing four-call and 150000-input-character budgets remain unchanged. Human priorities and unrelated labels are preserved, and priority takeover stays disabled.

Inspect the validated proposal, usage and `actions_digest` from preview. To bind an apply to those administrative actions, provide that digest as `expected_actions_digest` with the same selection and set `apply_changes` true. Each dispatch collects current evidence and performs fresh inference. A different action set is refused before any receipt or issue write. The digest binds administrative effects rather than exact explanatory comment wording; it does not waive freshness, holds or human-override checks. Without the optional digest, a separate preview is advisory. Independently inspect type, labels, priority, links and bot receipt after application.

When enrolled, new and reopened issues trigger targeted intake. An edited issue triggers intake only when its title or body changed; label, type and bot-comment changes do not trigger intake. Daily catch-up runs at **04:17 UTC**. Grouping is manual only: select `group` through workflow dispatch when needed. Automatic routes apply their validated fresh proposals and do not forward manual selectors or action guards. The shared workflow serializes repository work without canceling waiting runs, and unchanged receipts avoid repeat model calls and comments.

The organizer links evidence-backed duplicates without closing issues. Grouping reuses an appropriate existing parent where possible, preserves parent ownership, and creates only neutral symptom trackers. Similar reported symptoms do not establish a common root cause. Multi-finding issues must retain their other scope when only one finding belongs to a group.

Before activation, keep `ISSUE_QUEUE_AUTOMATION_ENABLED=false`, verify disabled intake, and record hosted classification, guarded-apply refusal/success, duplicate links, grouping, independent readback and unchanged replay. Only after those gates pass should the operator set the variable to `true` and verify real intake plus schedule configuration. This publication stages that capability; it does not by itself attest that every live gate passed. The approved rollout covers agent-bus, kg-automation and rrule-go; enrollment beyond those repositories remains on hold.

Public GitHub-hosted runner usage and Anthropic inference are separate services. Recent single-target pilot inference runs cost approximately half a US cent each, based on their observed usage; candidate context and output size can change that amount. Preview and fresh apply each incur inference when eligible work exists. Usage summaries and provider billing are authoritative, rather than a fixed per-run or monthly guarantee. Federation uses the caller repository and exact shared workflow revision; credentials belong in job memory, and provider configuration identifiers are repository variables. See the [shared operations guide](https://github.com/kentonium3/kg-automation/blob/6dedce93940dfab275e25003e087303b335173c5/docs/runbooks/issue-queue-agents.md) for enrollment, receipts, interrupted-write handling and usage reporting.

Pause new automatic work by setting `ISSUE_QUEUE_AUTOMATION_ENABLED=false` and reading it back. This does not cancel work already queued or running: inspect those runs, cancel them when a full pause is required, and verify terminal states. Manual checks remain available. For an emergency stop, disable only **Issue queue administration** and cancel its active or queued runs. Keep existing CI workflows available.

This is a public repository: workflow logs are public, and signed-in repository readers can download snapshots, validated proposals and separate bounded rejected-proposal diagnostic artifacts during their one-day retention period. Only public issue evidence belongs in this workflow. Hosted gates are recorded by their actual workflow runs and independent readback; local syntax or policy checks alone do not prove live behavior.

The active label set contains 27 labels: four priorities, nine components, four triage states, five concern or grouping labels, three community labels and two closure labels. Work types use the native type field rather than labels. There are no spec-readiness labels or implied workflow gates.
