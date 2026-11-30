# Mission Specification: Current-format binding for contract vectors (#25)

**Mission Branch**: `kitty/mission-current-format-binding-01M8PTFM` (lands on `fix/current-format-binding`, cut from `main` at 0709ebb8; then one PR to `main`)
**Created**: 2026-11-30
**Status**: Draft
**Input**: The lead's request of 2026-11-30 18:10Z: split 5b's WP01 and WP02 (the #25 binding, and moving the current-format sites to it) into their own mission and PR, with no product code and no format change. Retire the D19 and D28 allowances if the binding leaves them no purpose. The gates are unchanged.

## Intent Summary (confirmed)

Brief-intake mode: the lead's request is the brief, together with issue #25's own Ask and Acceptance. The operator is not asked in session, by standing rule.

- **Primary actor:** a contract author or maintainer who bumps the store format (next: slice 5b, from 2 to 3).
- **Trigger:** a vector needs to say "the store format this binary writes", in a request body, an expected response, CLI argv or a snapshot file name.
- **Outcome:** the vector uses a harness-supplied binding. A format bump changes zero current-format sites and needs no frozen-field allowance. *(Corrected 2026-11-30 after the post-merge review, per research R-5 and the lead's 18:13Z condition: the value comes from the contract anchor, the store-meta schema's `format_version` const, never from the binary. The binary is only checked against the anchor by a run-level probe.)*
- **Invariant:** literal numbers keep their meaning. Deliberately older or newer formats (0, 9999, the historical 1-to-2 migration) stay explicit literals.
- **Boundary:** no product code, no store format change, no gate change.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A vector names the current format through the binding (Priority: P1)

**Independent Test**: three vectors in a harness test package use the binding: one in an expected body field, one in argv, one in a snapshot name. They pass against the real binary.

**Acceptance Scenarios**:
1. **Given** a contract package, **When** a vector run starts, **Then** the harness binds `current_format` to the package's pinned anchor: the `format_version` constant in the store-meta schema. When a binary is supplied, the harness also probes the format that binary writes, once per run. If the probe and the anchor disagree, or the probe fails, the run stops with a setup error before any vector runs (lead condition 18:13Z: the binary is never its own oracle).
2. **Given** an expected response field, **When** the vector binds it to `current_format`, **Then** the field must equal the binary's current format (a mismatch is a product failure).
3. **Given** argv or a request body, **When** the vector substitutes `current_format`, **Then** the probed value is sent.
4. **Given** a snapshot name template, **When** it embeds `{current_format}`, **Then** the name is built from the probed value.
5. **Given** a run against an external server with no binary to probe, **When** vectors use the binding, **Then** they compare against the anchor directly, with no preset.
6. **Given** any vector, **When** it tries to bind or overwrite `current_format`, **Then** validate and the runtime refuse it: the variable is reserved.

### User Story 2 - Existing current-format literals move to the binding (Priority: P1)

**Acceptance Scenarios**:
1. **Given** every literal that means "the binary's current format" in the slice-1 and slice-5 vectors, **When** the mission lands, **Then** each one uses the binding. The explicitly older and newer literals are unchanged.
2. **Given** the frozen-vector gates, **When** a frozen vector's current-format literal is replaced by the binding at the same path, **Then** the gate accepts it by one general rule, and the hand-listed D19 and D28 allowances are removed.

### User Story 3 - New hardcodes are visible (Priority: P2)

**Acceptance Scenarios**:
1. **Given** `contract-test validate`, **When** a vector puts a literal equal to the current format in a field documented as "current format", **Then** validate reports an advisory, not a failure.

### Edge Cases

- `store-f1-g1-...` snapshot names, which today are matched through `bind`/`template:` from the response, stay as they are where the name is already bound. Only literal current-format names move.
- `st-newer-format-3` asserts that format 3 is refused. It is NOT a current-format literal; it stays as is (5b moves it to format 4).
- The historical `st-migrate-slice1` (from 1 to 2) stays literal: it describes a specific historical step, not the current format.
- A vector run with a probe failure (the binary is missing or the probe errors): the run fails as a harness error before any vector executes.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Anchor, seed and probe check | As a maintainer, I want `current_format` (a JSON number, reserved) seeded from the package's store-meta schema anchor, and the supplied binary probed once per run (it configures a disposable root, and its `storage/meta` is read). A mismatch or a probe failure is a run-level setup error, with zero vector steps executed. | High | Open | [build] | no — self-test: probe and anchor disagree, and the run fails |
| FR-002 | Binding in bodies, argv and names | As a contract author, I want `current_format` usable in expected bodies (equality), request bodies and argv (substitution), and snapshot-name templates. | High | Open | [build] | no — three test vectors, one per use |
| FR-003 | Move the sites | As a maintainer, I want every current-format literal in the slice-1 and slice-5 vectors moved to the binding, with explicit older and newer literals kept. | High | Open | [build] | no — the probe value is checked against the old literal (2) in the same run, so a wrong move fails |
| FR-004 | One frozen-field rule | As a maintainer, I want the frozen-vector gates to accept a current-format literal replaced by the binding at the same path, by one general rule, and the D19 and D28 hand-listed allowances removed from the gate code. | High | Open | [build] | no — the frozen gates fail on the moved vectors without the rule |
| FR-005 | Advisory check | As a contract author, I want `contract-test validate` to report, as an advisory, a literal equal to the current format in a documented current-format field. | Medium | Open | [build] | no — a fixture vector with a literal triggers it |
| FR-006 | Record | As a reader, I want a freeze row recording the binding and the retirement of the D19 and D28 allowances (the D19 and D28 rows stay as history), and the harness documentation (contract-standard or the vector schema notes) describing the binding. | Medium | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | No product change | 0 changed lines in gated production components (the size gate's counted packages), unless a gated component is unavoidable; then it is reported, and contract stays at or under 1,100. | Maintainability | High | Open |
| NFR-002 | No regression | Slice-1 259 and slice-5 vectors pass with `--require-zero-gaps` with the same pass counts as before; `go test ./...` passes; gofmt is clean. | Reliability | High | Open |
| NFR-003 | 3-OS CI | Green on Linux, macOS and Windows. | Reliability | High | Open |
| NFR-004 | Probe cost | The probe adds under 2 s to a vectorgate run. | Performance | Low | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Disjoint from #32 | Don't touch identity, api or the store format. If the freeze table collides with #32's row, whoever merges second renumbers. | Technical | High | Open |
| C-002 | Public repo | No secrets, tokens, token paths, tailnet names or IPs. | Regulatory | High | Open |
| C-003 | Gates | Keep the gates; carry the contract 1,150 row only if the binding pushes contract past 1,100 (lead, 18:10Z). | Business | High | Open |

## Success Criteria *(mandatory)*

- **SC-001**: After this mission, `contract-test validate` reports 0 current-format literal advisories across the slice-1 and slice-5 packages. A format bump then edits the anchor and no current-format site. Named exceptions for 5b, which are not current-format sites: `st-migrate-slice1`'s terminal `to_version` and step-chain length, and `st-newer-format-3` (moves to format 4) — [build] · no-op passable: no (the classified inventory has 46 effective sites on main)
- **SC-002**: The vectorgate pass counts are unchanged (slice-1 259; slice 5 as before) with 0 gaps — [ratchet] · no-op passable: yes

## Assumptions

- *(Superseded 2026-11-30, research R-5.)* The original assumption was to probe `controller migrate --plan` against a fixture store. As built, the probe runs the binary's own `controller configure` on a temporary root once per run and reads `storage/meta` read-only. It only checks the binary against the anchor; it never supplies the value.
