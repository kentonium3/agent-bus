---
work_package_id: WP02
title: Contract shape constructors and wake schemas
dependencies:
- WP01
requirement_refs:
- FR-007
- FR-008
- SC-002
planning_base_branch: feat/136-lean-cleanup
merge_target_branch: feat/136-lean-cleanup
branch_strategy: Planning artifacts for this mission were generated on feat/136-lean-cleanup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/136-lean-cleanup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-lean-cleanup-01M8Z243
base_commit: 56a5e9d8fe4ec47885ee6608d69bab16771cdf35
created_at: '2026-12-04T00:10:32.869731+00:00'
subtasks:
- T005
- T006
- T007
- T008
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/contract/api.go
create_intent:
- internal/wake/testdata/tool-schema-bundles.json
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contract/api.go
- internal/contract/shape_test.go
- internal/cli/client.go
- internal/cli/commands.go
- internal/cli/remove.go
- internal/cli/seat.go
- internal/cli/shapes.go
- internal/membership/join.go
- internal/membership/remove.go
- internal/membership/rules.go
- internal/membership/seat_evidence.go
- internal/membership/seat_start.go
- internal/membership/shapes.go
- internal/storage/families.go
- internal/storage/families_test.go
- internal/storage/inspect_test.go
- internal/storage/reopen_test.go
- internal/storage/snapshotfile_test.go
- internal/identity/shapes.go
- internal/governance/shapes.go
- internal/messaging/ack.go
- internal/messaging/deliveries.go
- internal/messaging/messages.go
- internal/messaging/plan.go
- internal/messaging/read.go
- internal/messaging/reconcile.go
- internal/messaging/work.go
- internal/status/observations.go
- internal/status/wake.go
- internal/manager/alerts.go
- internal/wake/tools.go
- internal/wake/tools_test.go
- internal/wake/testdata/tool-schema-bundles.json
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Contract shape constructors and wake schemas

## ⚡ Do This First: Load Agent Profile

- **Profile ID** — implementer-ivan
- **Name** — Implementer Ivan
- **Role** — implementer
- **Source layer** — built-in
- **Initialization** — I am Implementer Ivan. I write clean, tested, maintainable code that fulfills specifications and architectural guidance. I translate design documents and task descriptions into working software, writing unit tests alongside production code. I collaborate with reviewers to improve quality and with architects to understand constraints. I do not make architectural or product decisions.
- **Primary focus** — Feature implementation, bug fixes, unit tests, code refactoring
- **Secondary awareness** — System architecture constraints, design patterns, performance implications
- **Avoidance boundary** — Architectural decisions, product roadmap, managing other agents
- **Success definition** — Working code that passes all tests, adheres to coding standards, implements the specified requirements, and is reviewed and approved by a reviewer
- **Handoff to** — reviewer
- **Handoff from** — architect, planner, designer
- **Works with** — reviewer, curator
- **Canonical verbs** — implement, fix, refactor, test, debug
- **Mode defaults** — implementation, debugging, refactoring
- **Directive refs** — 010, 043, 044, 045, 051
- **Tactic refs** — dependency-hygiene

The orchestrator has resolved this profile; do not run the profile or charter commands yourself.

## Execution constraints

Codex implements and Claude Sonnet reviews. If the OpenAI filter forces the fallback, Claude Opus implements and Claude Sonnet reviews. The two models must differ. Follow the plan's work package review rules for dispatch eligibility. Run no Spec Kitty command yourself; the repository's git hooks, which call Spec Kitty's commit guard, may run as part of git commit. Open no credential, token or account files, do not use git push or any external network (loopback-only local tests are allowed; the orchestrator runs any loopback test the sandbox blocks). Never print the process environment (no env, printenv, set, or os.Environ dumps).

## Objective

Provide shared constructors for the nine shape consumers and replace wake's copied common definitions.
WP04 completes the install and CLI file edits that overlap its owner-only reader consolidation.

Scope for this package is FR-007 and FR-008.

### T005: Pin constructor semantics and every advertised schema bundle

- Save the WP01 headroom result and a fresh verbose size check before changing contract. Probe each of
  the nine local constructor pairs and all 50 copied common URN entries.
- Use the existing FR-007 shape suites as baseline pins. Capture every advertised tool's actual
  standalone bundled input and output keyed by descriptor name and direction, including the descriptor
  set. Put the fixed baseline bundles in internal/wake/testdata/tool-schema-bundles.json.
- Compare reachable definition names and values, numeric literals and rewritten references. Use a
  representation that preserves JSON numbers and ignores only irrelevant object ordering or whitespace.
  Retain standalone compilation and validation.
- Run the bundle pin against the existing definitions, then commit it green as
  **test(WP02): pin advertised tool schema bundles**.

### T006: Add the contract constructors and migrate their owned consumers

- Put one patterned-string and one required-member constructor beside Shape and Member in
  contract/api.go. Compile the input regexp and allocate a fresh Shape at each call. Preserve the name,
  exact shape pointer, Required flag, member order and historical format-specific fields. Exercise fresh
  allocation and pointer retention in shape_test.go.
- Remove the duplicate constructor bodies in membership/rules.go, storage/families.go,
  identity/shapes.go, governance/shapes.go, messaging/messages.go, status/observations.go and
  manager/alerts.go. Include storage's member and manager's textPattern. Use direct contract calls where
  this WP owns the caller. In membership/rules.go bind the existing private names to the shared
  functions for pattern/required calls in WP03's seats.go and sessions.go so those files compile on
  either permitted starting base. Check the bindings have no writes. Preserve the migration subpackage's
  historical local constructors.
- Move the direct storage test callers: pattern in reopen_test.go and member in families_test.go,
  inspect_test.go and snapshotfile_test.go. Switch the constructor call sites in the owned CLI files.
  Hand the final install/controller.go and cli/config.go constructor substitutions and remaining
  CLI/install consumers to WP04.
- Format the constructors and keep the existing 1,300-line contract cap for the T008 measurement.

### T007: Read common definitions from the existing embed and preserve wake reachability

- Add the narrow raw-definition reader to cli/shapes.go using readSchema and map[string]json.RawMessage.
  Keep CLI result-shape parsing intact. Wake reads the existing common URN prefix through CLI and keeps
  non-common raw entries and descriptor literals.
- Keep UseNumber, input registration by original ref, JSON pointer escaping and independent transitive
  traversal and bundling for each descriptor. The embed has 63 definitions and wake copies 50 today.
  Each descriptor still exposes exactly its original reachable subset.
- Adapt TestToolSchemaDefinitionsMatchContracts in tools_test.go to check the resolved common resources
  and the remaining local entries. Preserve TestToolDescriptors and TestToolArguments. Re-run both
  bundle directions and TestImportGraph and TestEmbeddedContractImports. Keep the existing dependency
  path wake → CLI → embedded contract.

### T008: Verify contract and wake and hand off the remaining constructor sites

- Commit the formatted implementation as **refactor(WP02): share shape constructors and wake schema definitions**.
  Run all named FR-007 and FR-008 pins and the Definition of Done checks. Save exact probe results and
  compile the moved direct test callers. Trace the migrated sites to the shared constructors. Record the
  remaining controller/config edits as the WP04 handoff.
- Measure the refactor commit per quickstart and save per-component signed line savings and the tracking
  total against the WP entry counts. Include contract and CLI receiver costs and any zero or growing rows.
  Record remaining contract margin and compare the count with the plan's 1,289-line baseline and projected
  eight-line increase.

## Context

Read [spec.md](../spec.md), including the Amendments, [plan.md](../plan.md), [research.md](../research.md), and [quickstart.md](../quickstart.md).

IC-02 uses WP01's measured headroom. The frozen input is
docs/design/slice-1-contracts/schemas/common.schema.json. Keep separate evidence for bundle equivalence,
standalone compilation and the absence of copied common definitions.

## Branch strategy

The planning base and merge target are `feat/136-lean-cleanup`. Use the orchestrator-assigned
worktree from finalized `lanes.json`. Never rebase.

Wait for WP01. Integrate WP02 before WP03. WP04 depends on this result for the shared constructors used
at the two remaining constructor-definition sites.

## Owned files

Use the frontmatter `owned_files` and `create_intent`. The orchestrator owns out-of-map
decisions. Raise a needed edit before touching a path outside this list.

WP04 owns internal/install/controller.go and internal/cli/config.go because both define a constructor
pair and the reader removed by FR-014. It also owns the affected install caller files and CLI files
shared with the reader change. WP03 owns internal/membership/seats.go and
internal/membership/sessions.go. WP01 owns internal/cli/bearers.go.

## Definition of Done

- Behavior is preserved through the live entry points. The original production probes find the specified
  copies or declarations on the baseline and confirm their removal at the delivered sites. Trace any
  replacements to their shared implementation and compile affected callers. The named existing tests and
  new pinning cases are green.
- The green characterization commit `test(WP02): pin ...` precedes `refactor(WP02): ...`. Record both
  SHAs, the focused tests actually run and their before/after outcomes.
- At the module root on Linux, macOS (`darwin`) and Windows, use Go 1.27.4 and run
  `test -z "$(gofmt -l .)"`, `go build ./...` and `go vet ./...`. Run
  `go vet -tags contractclock ./...` and
  `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` for the
  affected tagged paths.
- Run
  `go test -count=1 ./internal/{contract,install,cli,membership,storage/...,identity,governance,messaging,status,manager,wake}`
  on each native runner and run the requirement pins in their owning packages. Use the orchestrator for
  native or loopback runs unavailable in the local sandbox.
- Run the unchanged vectorgates for slices 1, 4, 4a, 5 and 6 using [quickstart.md](../quickstart.md) and
  CI parity for store, schema, CLI and install consumers. Use `--logical-time` for candidate slices 1,
  4, 4a and 5, the pinned historical slice-4 baseline on Linux and macOS without that flag, and the
  configured service-enabled native slice-6 checks with the normal binary. Retain existing selections,
  baselines, allowances and traces. Confirm zero new gaps or exclusions.
- `TestSizeGate`, `TestLinkedModules`, `TestImportGraph` and `TestEmbeddedContractImports` pass.
  Record measured line counts and signed net savings per component and the tracking total, including
  receiver costs, zero savings and growth.
- The contract constructors fit the old cap, all advertised descriptor bundles match the baseline and
  WP04 has the remaining file handoff.

## Risks

Caching Shapes could share mutable state. Using CLI's result-shape projection could lose raw numeric
detail. Compiling a schema alone can miss extra definitions, so compare both original and delivered
bundles for every descriptor.

## Reviewer guidance

Claude Sonnet independently reviews this WP. Cap implementation and review at two rounds and
bring unresolved findings to the lead. Check the test-only SHA, refactor SHA, expected assertions,
native commands actually run and any remaining evidence gaps.

Check all constructor pairs against the baseline, including the WP04 handoff, and trace preserved
private bindings to the sole implementation. Compare bundle reachability, numeric values, references and
import edges, and verify contract stays under its existing cap.
