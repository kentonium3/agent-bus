# Issue triage

Agent-bus uses native GitHub issue types for work classification and labels for priority, component, triage state and optional concerns. This taxonomy covers intended operation both with T3 and without T3; native wake and delivery have a distinct component alongside external integrations. The labels describe intended ownership, not a claim that each capability is implemented.

Triage is manual. There is no automated queue processor configured. A label or issue type does not authorize implementation, merge or changes to a running deployment.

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

Research seeks evidence; an RFC seeks a decision on a concrete proposal. A defect remains a Bug even if its fix requires refactoring. An epic is a grouping flag and retains a primary type. Types are defined at account level; other account types, such as Task, need not be removed to use this set here.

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

Use at most one state label. Ordinary actionable backlog needs none. Transition labels manually when their meaning changes.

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

The six [issue templates](../../.github/ISSUE_TEMPLATE/) select a native issue type and the initial status/needs-triage label through GitHub's built-in template handling. They do not assign priority or start an automated processor. Capture what is known and make missing evidence explicit. Do not include credentials, private conversation history or unredacted personal data.

During review, check applicability against current contracts and decisions. Select a type, priority, primary area and any necessary state or concern labels. Record a short priority rationale and dependencies. Remove needs-triage when initial review is complete. Assignment, contribution coordination and deployment authorization are separate from classification.

The active label set contains 27 labels: four priorities, nine components, four triage states, five concern or grouping labels, three community labels and two closure labels. Work types use the native type field rather than labels. There are no spec-readiness labels or implied workflow gates.
