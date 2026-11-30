# Implementation Plan: R2-4: a live deny always wins over an allow

**Branch**: `kitty/mission-r2-4-deny-precedence-01M8PP6H`, landing on `fix/r2-4-deny-precedence`, then one PR to `main` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

`effective()` in `internal/governance/exceptions.go` applies live exceptions in export list order. So a deny of a grant followed by an allow of the same grant leaves the grant present. The fix: collect the applicable live exceptions, apply every allow, then remove every denied grant. The D20 rule that decides which base-scoped allows apply after restore is unchanged. The contract gains one sentence and a freeze row. Both orders are proved through a real send in slice-1 vectors, and the after-restore case through a real send in the HTTP-level restore integration test.

## Engineering Alignment (confirmed by the lead, bus 16:56Z)

- Allows first, then denies: precedence at evaluation, not rejection at publish (spec C-003).
- D20/D25 unchanged.
- One sentence in `surfaces.md`.
- Three proofs through a write: deny-then-allow, allow-then-deny, and after restore. The after-restore proof is a Go HTTP test, because a vector can't reuse a revoked base ID (research R-2; posted to the lead at 17:0xZ).

## Technical Context

**Language/Version**: Go 1.27.4 (GOTOOLCHAIN=go1.27.4)
**Primary Dependencies**: none new (bbolt v1.4.3, x/sys only)
**Storage**: bbolt store. No schema or format change: exceptions already live in the published policy (D22).
**Testing**: `go test ./...`, the governance unit tests, the HTTP-level `internal/api` restore integration test, and the vectorgate over the slice-1 and slice-5 contract packages with `--select all-ci --require-zero-gaps`
**Target Platform**: Linux, macOS, Windows (3-OS CI)
**Project Type**: single Go module
**Performance Goals**: no change. The evaluation stays one pass over the policy's exceptions plus one pass over the denies.
**Constraints**: production growth in governance only, at most 15 lines (NFR-001). api 1,644/1,650 and cli are untouched.
**Scale/Scope**: one function, one unit test file, one integration test function, two vectors, three contract docs

## Charter Check

- 9.2 contracts before code: the contract text, freeze row and contract-tests rows land in the same WP as the code, before the vectors WP.
- 9.3 one writer: no new writes. Evaluation is a read-time computation in `governance`.
- 9.11 secrets / public-repo hygiene: vectors use `example-*` values only, and hygiene runs on the diff.
- Lean rule: no new type, no new option. The change is a reordering inside `effective()`.
- Review rule: the post-plan review is Codex gpt-6.2-astra (read-only). Per WP, Codex sol implements and a Claude Sonnet sub-agent reviews. The post-merge review is Codex astra on the full mission diff, and the reviewer model is never the implementer's.

## Project Structure

### Documentation (this mission)

```
kitty-specs/r2-4-deny-precedence-01M8PP6H/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── checklists/requirements.md
└── tasks/ (from /spec-kitty.tasks)
```

`contracts/` is waived: the mission adds no interface ("contracts": "none" in `meta.json`). The contract-document edits live in `docs/design/slice-1-contracts/`.

### Source Code (repository root)

```
internal/governance/exceptions.go            # effective(): allows, then denies
internal/governance/exceptions_test.go       # both-order and same-scope unit tests
internal/api/reset_slice2_integration_test.go # one new test function: after-restore, both orders, real send
docs/design/slice-1-contracts/surfaces.md    # one sentence (Governance and project operations > Digests)
docs/design/slice-1-contracts/freeze.md      # one new row at the end of the rows table
docs/design/slice-1-contracts/contract-tests.md # two rows after gov-exception-expiry
docs/design/slice-1-contracts/vectors/governance-republish.json # two vectors
```

## Complexity Tracking

None.

## Implementation Concern Map

### IC-01 — Deny precedence in effective grants

- **Files**: `internal/governance/exceptions.go`, `internal/governance/exceptions_test.go`
- **Change**: in `effective()`, the loop keeps its scope, D20 and expiry filtering and its `live` list (the digest input, unchanged and still in export order). It keeps today's allow append inside the loop (first-seen order, skipping a grant already present), but a deny no longer deletes in the loop: it records the denied grant name. After the loop, one stable `slices.DeleteFunc` removes every denied grant (research R-5).
- **Digest**: the digest covers `live` (export order) plus the effective role. Today's digest for any policy without a same-grant conflict is unchanged, because the effective grants in that case are identical, in the same order (research R-1). FR-002 requires the effective grants to be equal across orders. The digest also covers the `live` list, so two exports that differ only in order are different policies, and their digests may differ. The project digest has never been order-insensitive. FR-002's digest clause is therefore narrowed to the **effective grants** and recorded in research R-3.
- **Tests**: the exact conflict-free regression case from research R-5 (grants and the pre-fix digest, computed on origin/main and hard-coded); unit tests for deny-then-allow and allow-then-deny across scope pairs (base deny + project allow, project deny + role allow, same-scope deny + allow); a deny of a grant the role lacks, plus an allow of it; an expired deny letting the allow through; and the existing restore test kept green.
- **Requirements**: FR-001, FR-002, FR-005, NFR-001.

### IC-02 — Contract text

- **Files**: `docs/design/slice-1-contracts/surfaces.md`, `freeze.md` (the `contract-tests.md` rows move to IC-03: a row needs its vector; research R-5)
- **Change**: after "Authorization and roster eligibility use effective grants after applying active allow and deny exceptions.", add: "A live deny that applies removes its grant even when a live allow of the same grant also applies, whatever their order in the export." Add a freeze row (next free D-number at the end of the table; worker A may add one too, and whoever merges second renumbers).
- **Requirements**: FR-006.

### IC-03 — Write-path proof for both orders (vectors)

- **Files**: `docs/design/slice-1-contracts/vectors/governance-republish.json`, `docs/design/slice-1-contracts/contract-tests.md` (two rows after `gov-exception-expiry`), `internal/contracttest/gates/testdata/frozen-vector-ids.txt` (both IDs, sorted)
- **Change**: two vectors modelled on `gov-exception-expiry`: `gov-exception-deny-first` (base deny of `send` for worker3's base, then a project allow of `send`) and `gov-exception-allow-first` (the reverse order). The role's base grants exclude `send`, so the allow alone would grant it. In each, a send from the denied base is `forbidden`, and a send from a second base in the same role is `ok` (the positive control).
- **Requirements**: FR-003, SC-001.

### IC-04 — After-restore proof (HTTP test)

- **Files**: `internal/api/reset_slice2_integration_test.go` (append one test function; don't edit the existing ones)
- **Change**: publish a policy whose worker role lacks `send`, with a base-scoped deny of `send` for the fixture base and a project allow of `send`. Run it once in each order. Restore, re-enable the base as the D20 test does, join, acknowledge, then POST a send and expect `forbidden`. Advance the clock past the deny's `valid_until` (the allow lives longer), re-acknowledge if stale, and expect the send to be `ok`.
- **Requirements**: FR-004, FR-005, SC-002.

## Work package shape (for /spec-kitty.tasks)

- **WP01** (IC-01 + IC-02): the code, unit tests and contract text. Owned: the governance files, `surfaces.md` and `freeze.md`.
- **WP02** (IC-03 + IC-04): the vectors, their contract-tests rows and frozen IDs, and the HTTP restore test. Depends on WP01. Owned: `governance-republish.json`, `contract-tests.md`, `frozen-vector-ids.txt` and `internal/api/reset_slice2_integration_test.go`.

The post-plan review findings are folded in (research R-5).
