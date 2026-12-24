---
work_package_id: WP03
title: Base PR selector
dependencies: []
requirement_refs:
- FR-006
- FR-007
- FR-008
- FR-011
- NFR-003
- SC-004
- SC-005
- SC-007
planning_base_branch: feat/ci-throughput
merge_target_branch: feat/ci-throughput
branch_strategy: Planning artifacts for this mission were generated on feat/ci-throughput. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/ci-throughput unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-ci-throughput-01MAJ615
base_commit: 17bcdd3850bd2767e393f48ba0a2ac7034c1a26e
created_at: '2026-12-24T01:01:49.889317+00:00'
subtasks:
- T011
- T012
- T013
- T014
- T015
- T016
phase: Phase 1 - Independent verification tools
history:
- at: '2026-12-23T20:17:22Z'
  actor: codex
  action: Authored the work-package prompt for operator finalization.
agent_profile: implementer-ivan
authoritative_surface: internal/buildgate/ciselect/
create_intent:
- internal/buildgate/ciselect/main.go
- internal/buildgate/ciselect/changes.go
- internal/buildgate/ciselect/classify.go
- internal/buildgate/ciselect/roots.go
- internal/buildgate/ciselect/selector_test.go
execution_mode: code_change
model: opus-5.5
owned_files:
- internal/buildgate/ciselect/main.go
- internal/buildgate/ciselect/changes.go
- internal/buildgate/ciselect/classify.go
- internal/buildgate/ciselect/roots.go
- internal/buildgate/ciselect/selector_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP03 – Base PR selector

## ⚡ Do This First: Load Agent Profile

Load `implementer-ivan` through `/spk-charter-profile-load`, role `implementer`, agent `claude`. On a returned package, read the runtime's review feedback before editing.

## Objective and context

Build the standalone Go selector for the base mechanism in IC-03. Its inputs are three immutable SHAs and files in the tested merge checkout. Its outputs are seven named decisions and a short reason. WP05 alone owns main-base eligibility, the inline preflight and output publication. WP04 owns the checked-in roots table, so WP03 must be reviewable with fixture data.

Read [path rules](../contracts/path-rules.md), [family roots](../contracts/family-roots.md), the [output schema](../contracts/selector.schema.json) and the [paper replay](../research.md). Start with the four replay cases as executable examples.

**Model choice.** Use `opus-5.5` because a wrong merge-tree comparison or missed indirect test driver can silently authorize an omission. An independent Fable reviewer checks the final diff and negative controls.

## Branch strategy

Planning base and merge target are `feat/ci-throughput`. The runtime assigns a worktree per lane from `lanes.json`. The orchestrator runs `spec-kitty agent action implement WP03 --agent claude --mission ci-throughput-01MAJ615`. This package may run beside WP01 and WP02. Implementers never push.

## Subtasks and detailed guidance

### T011 – Establish failing CLI and replay fixtures

In `selector_test.go`, build a small temporary Git repository per case with local identity, a real base and PR head, and a two-parent tested merge. Inject the reviewed roots shape and minimal frozen suites/seat driver declarations as tracked files. Keep all remotes and application servers out of the tests. Compile the actual CLI once for process-exit checks. Start from a compiling full-only implementation with missing behavior if needed to demonstrate behavioral red tests.

Write `TestSelectorReplay` for API tests → test + slice4 (344), service/wake tests and wake helpers → test + slice4a (326, 300), and Markdown/YAML/JSONL under a mission → prose (336). Assert all seven **key/value pairs**, the exact merge SHA and a nonempty stderr reason, including the values for omitted families. Supply sensible fail-first cases for malformed CLI usage and a write failure. Keep production fixtures small enough to inspect in this file.

### T012 – Read both Git comparisons without losing paths

In `changes.go`, collect typed changes from the unique merge base to head and from the actual event base tip to tested merge. Validate checkout HEAD, SHA spelling and ordered parents before using paths. Invoke Git with argument vectors. Consume NUL-delimited names and preserve the path, status and file mode on each relevant side. Use Git objects to inspect the old side when a file has disappeared.

`TestSelectorChangeBoundary` must distinguish a non-main target tip from local main, preserve spaces/newlines in file names and catch a full trigger present only on the second comparison. Include a contract moved into prose, a cross-package move, a deleted referenced document, an executable or symlink, a missing ref, an ambiguous/incorrect merge and a new or removed package. A valid two-sided rename within the same owner should classify by both paths. An unresolved comparison yields full. These local tests exercise comparison only. WP05 enforces the actual event's base name.

### T013 – Classify prose and ordinary test files

In `classify.go`, start from the full decision. Apply the [path precedence](../contracts/path-rules.md) to the union of changes. Collect test-package owners only once all changes qualify for the narrow path. Match package directories at component boundaries. For additions/deletions confirm that a Go package exists on both relevant sides. Do not evaluate PR code to identify it.

Exercise the seven mission-record suffixes, including `.gitkeep`, under a mission's `contracts/`. In `TestSelectorPrecedence` pair those grants with scripts, executable/shebang records, frozen product assets, data under testdata, a Go embed input/directive and an unknown path. Check both old/new modes and content wherever relevant. If embedding is ambiguous, run full. Test an ordinary production edit outside the release binary: it must run full. Selection needs no dependency closure, extension hook, build tag or environment switch.

### T014 – Resolve direct tested roots and active driver owners

In `roots.go`, load `internal/buildgate/ciroots.json` from the tested checkout and apply its current-tree tested roots and reader edges. Use the wire format and path-pattern semantics in [family roots](../contracts/family-roots.md). Treat external package tests and same-directory test exports as tests of their owning directory. Add all matching families across the changed set, including explicit source readers, and keep the complete three-OS test family.

Parse the literal `seatEntryDrivers` in `internal/contracttest/run/seat_entry.go` with Go's parser. Join active frozen cases invoking `seat_entry_check` by vector ID. Parked cases do not activate a root. In `TestSelectorRoots` change an active vector's driver package, park the vector, and introduce a missing driver, each on a separate fixture. Exercise direct file-reader and directory-prefix boundary cases. A missing table, unknown root shape, unsupported driver declaration or incomplete join must never produce a reduced decision.

### T015 – Emit the CLI decision and enforce standard-library imports

In `main.go`, separate flag parsing and exit status from computing the decision. Emit exactly one JSON record to stdout only after the complete decision is available. Send the reason to stderr. Test the compiled binary's three exit classes from the path contract. A classification ambiguity with a known tested SHA emits a computed full decision. The caller can recover from a command or output failure by running full.

Write `TestSelectorStandardLibraryImports` in the ordinary package tests. Assert the compiled selector source, including applicable build variants, has no local-module or third-party imports. Use the standard library/toolchain for this assertion. A fixture introducing a local helper must fail it. The protected self-edit path list remains in WP05's workflow.

### T016 – Prove fallback and hand off the interface

Run the controls below and supply the orchestrator a local red/green transcript, replay matrix, and examples of one narrow, one prose and one fallback record. WP05 consumes the exit code, tested SHA and family strings. WP03 owns no workflow, mission receipt or hosted operation.

## Local gates and review

Run all commands from the assigned worktree. Use private fixture directories and no live agent-bus server.

```bash
nice -n 19 env GOMAXPROCS=8 go test -count=1 ./internal/buildgate/ciselect
nice -n 19 env GOMAXPROCS=8 go build ./...
nice -n 19 env GOMAXPROCS=8 go vet ./internal/buildgate/ciselect
```

Record the failing tests before changing behavior and their passing output afterward. As local review mutations, drop the second diff, drop the active seat join and change the value for slice4 to the slice4a label. Each must break a named test. Restore each mutant immediately. The reviewer checks that invalid inputs cannot yield omissions, that the base package works before WP04 supplies a real table, and that no production-closure logic or workflow eligibility gate slipped into the CLI. Report progress via the orchestrator/runtime record.
