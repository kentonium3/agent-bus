# Implementation Plan: Current-format binding for contract vectors (#25)

**Branch**: `kitty/mission-current-format-binding-01M8PTFM`, landing on `fix/current-format-binding` (from `main` 0709ebb8), then one PR to `main` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

> **Corrected 2026-11-30 (post-merge review):** this summary describes the first design. As built (research R-5, IC map below, `docs/design/contract-standard.md`): the value comes from the contract anchor (the store-meta `format_version` const); a run-level probe (`controller configure` on a temporary root, then a read-only `storage/meta` read) only checks the binary; there is no external preset.

The contract harness gains a `current_format` variable, seeded beside `root` before every vector. Its value comes from the binary under test: one offline probe per run (`controller migrate --plan --json` against a copy of an existing fixture store root, reading `data.to_version`). Against an external server, the value comes from a preset. Vectors use it through the existing mechanisms:
- `vars` to assert a response field equals it;
- `subst` to send it in a body or argv;
- `template:` strings, e.g. `store-f{current_format}-g...`, for names.

Every literal that means "the current format" in the slice-1 and slice-5 vectors moves to the binding. The frozen-vector gates accept a current-format literal replaced by the binding at the same path, by one rule, which replaces the hand-listed D19 and D28 allowances. `contract-test validate` gets an advisory for new hardcodes.

## Engineering Alignment (from the lead's request, 18:10Z)

- There is no product code and no format change.
- D19 and D28 allowances are retired if pointless. The freeze rows D19 and D28 stay as history; a new row records the binding.
- The harness cost counts against contract only if it lands in a gated component. internal/contracttest is not gated.
- After this merges, 5b starts from main with the binding in place (5b drops to 7 WPs).

## Technical Context

**Language/Version**: Go 1.27.4 (GOTOOLCHAIN=go1.27.4)
**Primary Dependencies**: none new
**Storage**: N/A. Vector fixtures only; the probe copies an existing fixture store into the run's temp workspace.
**Testing**: `go test ./...` (including the contracttest gates), `contract-test validate` on both packages, the vectorgate on both packages with `--select all-ci --require-zero-gaps`, and gofmt
**Target Platform**: Linux, macOS, Windows
**Project Type**: single Go module
**Performance Goals**: the probe adds under 2 s per run (NFR-004)
**Constraints**: 0 lines in gated production components (NFR-001); disjoint from #32 (identity, api)
**Scale/Scope**: about 140 vector sites across 8 vector files; the harness's seed, probe and validate check; and the frozen-field gate

## Charter Check

- 9.2 contracts before code: this is a contract-harness change. The vector edits ride on the binding in the same mission, in dependency order.
- Lean rule: reuse `vars`, `subst` and `template:`; no new vector syntax. The only new concept is one seeded variable.
- Review rule: the post-plan review is Codex gpt-6.2-astra (read-only). Codex gpt-6.2-sol implements, Claude Sonnet reviews each WP, and the post-merge review is Codex astra.
- Public-repo hygiene: example values only.

## Project Structure

### Source Code (repository root)

```
internal/contracttest/run/target.go           # seed current_format (probe or preset)
internal/contracttest/run/probe.go (new)      # the offline probe of the binary under test
internal/contracttest/run/*_test.go           # a probe test, and a binding self-test with three vectors (body, argv, snapshot name)
internal/contracttest/validate/*.go           # the advisory for a current-format literal
docs/design/contract-standard.md              # documents the binding
docs/design/slice-1-contracts/vectors/cli-local.json      # cl-migrate-current
docs/design/slice-5-contracts/vectors/{status,restore,snapshot,retention,compact,logs,migrate-report}.json
internal/contracttest/gates/frozen_fields_test.go          # one general rule replaces D19 and D28
docs/design/slice-1-contracts/freeze.md       # one new row
```

## Implementation Concern Map

The post-plan review and the lead's anchor condition reshaped the design. Research R-5 is authoritative where it differs from the Summary above.

### IC-01 — Anchor, reserved binding, run-level probe, expected-instance materialization

- **Files**: internal/contracttest/run (target.go, run.go, a new anchor.go and probe.go, env.go), internal/contracttest/match (body.go), internal/buildgate/vectorgate/main.go (the setup-error path), cmd/contract-test/run.go if needed, plus self-tests.
- **Change**:
  - read the anchor (store-meta schema `format_version` const, resolved through the package base chain);
  - seed `current_format` as a reserved JSON number;
  - when a binary is supplied, probe once in the outer run; a mismatch or failure is a setup error with zero vector steps;
  - materialize bound fields before expected-instance schema validation;
  - refuse vector writes to the reserved name.
- **Tests**: the four recipes (body number, argv token, expected number, expected filename), each with a mismatch case; one probe for two vectors; a missing binary; a probe-versus-anchor mismatch; shadowing and overwrite refused; the same vector bytes against format-2 and format-3 schemas.

### IC-02 — Validate: built-in variable and advisories

- **Files**: internal/contracttest/validate (vars.go, validate.go, a new advisory.go), cmd/contract-test/validate.go.
- **Change**: register the built-in. Read the anchor statically. Add an advisory channel, classified by operation and role, that honours `--files` and leaves the exit status unchanged. Exclude historical steps, refusal evidence and substituted examples, with tests.

### IC-03 — Move the 46 sites; one frozen rule; record

- **Files**: slice-5 vectors status.json, retention.json, logs.json; slice-1 cli-local.json (`cl-migrate-current`); internal/contracttest/gates/frozen_fields_test.go; docs/design/slice-1-contracts/freeze.md; docs/design/contract-standard.md.
- **Change**: move the 46 classified sites (research R-5). Replace the D19 and D28 rewrites with the exact site-list rule and its rejection tests. Add a freeze row; document the binding and its recipes in contract-standard.md.

## Work package shape (for /spec-kitty.tasks)

- **WP01** (IC-01): the harness core.
- **WP02** (IC-02): validate. It depends on WP01 for the anchor reader, or duplicates nothing if the anchor reader lives in a shared package; WP01 owns it.
- **WP03** (IC-03): sites, the gate rule and the docs. It depends on WP01 and WP02.
