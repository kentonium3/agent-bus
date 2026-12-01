# Implementation Plan: Operator roster selections and per-base governance inspect

**Branch**: `kitty/mission-operator-surfaces-01M8QSKD` → target `fix/operator-surfaces` → PR to `main` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)
**Input**: agent-bus #30 (R1-13, J-12); lead ruling 2026-12-01 03:15Z (A/A). Base main 1f52380; main is merged again after #67 and #66 settle, before tasks.

## Summary

`project.roster` accepts the operator bearer with a required `project`; it becomes a shared-class lockout route; surfaces state that a selection handle authorizes nothing by itself. `governance.inspect` accepts an optional `base` for the operator and evaluates that base's effective policy.

## Technical Context

**Language/Version**: Go 1.27.4, standard library.
**Primary Dependencies**: none added.
**Storage**: none changed (read-only).
**Testing**: `go test ./...`, vet 3 OS, gofmt, hygiene, `contract-test validate` (slice-1, slice-5), managed vectorgates `--select all-ci --require-zero-gaps` with the pinned format-2 `--secondary-bin` (as CI), `TestSizeGate`.
**Target Platform**: Linux, macOS, Windows.
**Project Type**: single Go module.
**Performance Goals**: unchanged.
**Constraints**: C-001..C-003.
**Scale/Scope**: 2 independent WPs.

## Charter Check

| Rule | How met |
|---|---|
| P2 Contracts first | Request schemas, surfaces text, lockout table, freeze row and vectors land with the code. |
| P3 One writer | Roster stays read-only over membership's selections; governance reads identity only through an existing or narrow read interface. |
| P11 Least privilege | Read-only operator surfaces; handles authorize nothing; sessions cannot pass the operator parameters. |
| Lean rule | No new route (option B rejected). |

No violation.

## Engineering Alignment (ruled)

1. **Roster (`internal/roster/roster.go`)**:
   - `Bearers: op.Session | op.Operator`. For the operator: `project` query required (missing → `request_invalid` pointer `/project`); `role` as today; read the project's candidates and waiting selections with no session renewal (operator GETs do not renew). For a session: `project` present → refused (`request_invalid` `/project` `not_allowed`, or the code the plan review confirms matches the contract's conventions); otherwise unchanged (own project from the renewed projection).
   - Grant handling: the session path keeps the `roster` grant; the operator bypasses grants as operator routes do (confirm against the authorize path).
   - Request schema `project.roster.request.schema.json` gains `project` (slug); the route table entry in surfaces (~113) lists "session (grant `roster`) or operator (requires `project`)".
   - Lockout: `project.roster` moves to the shared class; the surfaces lockout table / class text records it.
   - Surfaces (~803): "a selection handle authorizes nothing by itself; `session.offer` still requires the published lead role or the operator".
2. **Inspect (`internal/governance/inspect.go`)**:
   - Operator form: optional `base` query (base credential id pattern). With it, `EffectivePolicy(tx, project, role, base, now)`; an unknown base (no such base credential, or revoked — the plan review decides which counts as unknown) → `not_found`; without it, unchanged.
   - Session form: `base` present → refused (same convention as roster's `project`).
   - Base existence check via a narrow read dependency (identity owns credentials); if governance has no such dependency today, add the smallest owner interface method in identity and wire it.
   - Request schema `governance.inspect.request.schema.json` gains `base`.
3. **Vectors and contract**: freeze row (next free at integration); new vectors:
   - Operator roster with `project` returns the waiting selection; the slice-1 operator offer vector (`session-offer.json` ~597) runs both steps as the operator with no live lead (changed vector: record exact frozen-field exceptions, or add a new id and keep the old one).
   - Negatives: session with `project`; operator without `project`; a non-lead session offering with an operator-read handle is refused.
   - Shared class: agent failures on `project.roster` lock the shared class, and the operator is admitted on an operator-only route from the same peer.
   - Inspect: operator with `base` having a live exception (effective policy and digest differ from the base-less answer); unknown base `not_found`; session with `base` refused.
   - Prefer HTTP-only vectors (all-ci).

## Work package design

| WP | Scope | Depends on | Lane |
|---|---|---|---|
| WP01 | Roster (alignment 1) with its vectors, schema, surfaces, lockout table, freeze row part | none | a |
| WP02 | Inspect (alignment 2) with its vectors, schema, surfaces, freeze row part | none | b |

Shared files (surfaces.md, freeze.md, contract-tests.md, frozen ids) are split by section; whichever WP lands second merges. If finalize rejects overlapping ownership, WP02 depends on WP01 and owns its sections by sanctioned out-of-map edits posted first.

## Size budget

Estimated after the post-plan review (lead rule). Baselines: roster 300/500, governance 1,255/1,600, identity 940/1,700, api 1,681/1,750.

## Implementation Concern Map

### IC-01 — Operator roster
- **Purpose**: R1-13.
- **Relevant requirements**: FR-001..FR-005.
- **Affected surfaces**: `internal/roster`, slice-1 schemas, surfaces, vectors.
- **Sequencing/depends-on**: none.
- **Risks**: lockout class change; grant handling for the operator.

### IC-02 — Per-base inspect
- **Purpose**: J-12.
- **Relevant requirements**: FR-006.
- **Affected surfaces**: `internal/governance/inspect.go`, possibly a narrow identity read, slice-1 schema, surfaces, vectors.
- **Sequencing/depends-on**: none.
- **Risks**: the unknown-base definition; cross-owner read.

## Post-plan review folds (Codex gpt-6.2-astra round 1, 2026-12-01; lead ruling 03:29Z)

Report: `~/agent-bus-work/da71c6be/p1fix/p30/postplan-r1.md`. These supersede alignment items 1–3 above where they conflict.

- **B1 (ruled a).** The operator form of `project.roster` returns **waiting selections only**: agent view, `waiting_since` and `selection`, with no candidates and no exclusions, through an operator variant of the response schema. D6 (peer readiness only for roster-granted sessions) is unchanged. The descriptor keeps `Grant: "roster"`, which applies to sessions only. The handler branches on `op.Operator` before reading `c.Renewed`. The project comes from the query for the operator, and from the renewed projection for a session.
- **B2: CLI.**
  - `project roster` takes exactly one of `--conversation` or `--project`, and `--role` stays required. With `--project`, the mixed-bearer GET dispatcher selects the operator bearer.
  - `governance inspect` gains `--base`.
  - The pinned option lists are updated. The tests assert the outgoing query and bearer for both commands.
- **B3: lockout.**
  - Step 26 (zero-based) of the existing vector `identity-lockout-class-agent` changes: it becomes a well-formed operator roster success under the agent-class lock. This is a frozen-vector exception, recorded in `frozen_fields_test.go`.
  - A new vector sends 5 countable unknown-bearer failures on roster. Then `governance.status` (another shared route) answers `busy` with Retry-After, and an operator-only route from the same peer succeeds.
- **B4a: a real no-lead offer.**
  - `session-offer-operator` stays as is (it keeps a live lead and the CLI decline/accept coverage).
  - A new vector creates an available intent with no lead joined. The operator reads the roster with `project`, and the vector binds the selection returned. A non-lead session offering with that exact handle is refused, and the operator offer succeeds.
- **B4b: per-base digest.**
  - For the same project and role, bind the selected session's project-scope digest. Operator inspect with `base` must equal it exactly and carry the same grants.
  - Controls: the base-less answer and an unaffected peer.
- **Refusals.**
  - A session passing `project` or `base` (even its own) gets 400 `request_invalid`, pointer `/project` or `/base`, reason `not_allowed`. The negative case uses a live, roster-granted session.
  - An operator missing `project` (with a valid `role`) gets 400 at `/project` with `missing`.
  - `roster-guards` keeps the missing-grant 403.
- **Known base.**
  - A known base is a stored credential id of kind base, revoked included. Identity owns the read `BaseExists(tx, id) (bool, error)`, exposed through a narrow governance interface and injected in API wiring.
  - An absent id, or an id of another kind, gets 404 `not_found`. A malformed id gets 400 at `/base` with `format`.
  - The unknown-base vector uses a known project and role.
- **Program scope.** `scope=program:<id>` keeps the program digest and directives alongside the base-effective grants.
- **Surfaces.**
  - "caller's own roster" becomes "the target project's roster".
  - Add the sentence: "A selection handle authorizes nothing by itself; `session.offer` still requires the published lead role or the operator."
  - Record roster's change to the shared lockout class.
- **Tests.**
  - `TestRosterRequiresCallerProjection` sets `Kind: op.Session` explicitly.
  - Add an operator success with `Renewed == nil`.
  - Register the new vector ids in the frozen list.
- **Sizes (estimated after the review notes, re-estimated after the main integration):**
  - roster 325–350 of 500
  - governance 1,270–1,283 of 1,600
  - identity 976–983 of 1,700
  - membership: no change
  - api 1,690–1,692 of 1,750
  - cli +0–8 (at most 4,195 of the 4,250 that #67 sets)
- **WPs.**
  - WP01 covers roster: server, CLI `--project`, vectors, lockout, surfaces.
  - WP02 covers inspect: identity `BaseExists`, governance, API wiring, CLI `--base`, vectors.
  - Both touch `internal/cli` (different commands) and shared contract docs (different sections).

## Post-plan review round 2 folds (Codex gpt-6.2-astra, 2026-12-01; final round)

Report: `~/agent-bus-work/da71c6be/p1fix/p30/postplan-r2.md`. B1, B3 and B4 are CLOSED. B2 stays OPEN on one point, folded here.

- **Wire format.**
  - Both roster response schemas (HTTP and CLI) put a direct `oneOf` under success `data`, with two closed objects. Both objects require `observed_at`, `revision`, `role` and `available`, with origin and project in the envelope `scope`.
  - The session object also requires `eligible` and `excluded`; the operator object omits both.
  - Every operator `available` row requires `agent`, `waiting_since` and `selection`. Do not reuse the shared `available_agent` definition, where `selection` is optional.
- **Operator empty case.** With nobody waiting, a known project and role return `available: []`, `warnings: []` and envelope `exclusions: []`. The `no_eligible_candidate` warning is never emitted to the operator.
- **CLI acceptance (WP01, closes B2).** An operator case in `TestNonKeyedCommands` receives the narrow 200, exits 0 and emits the exact JSON. The CLI reads its own embedded CLI schema, so updating only the HTTP schema would make `project roster --project … --json` fail with `response_invalid`. The server vector includes a waiting agent and an observed peer, and compares the exact operator body.
- **Frozen compatibility.** Every existing roster success keeps the session branch. The one deliberate change is lockout step 26, recorded in the freeze row and pinned by a targeted assertion.
- **Test fixtures.** `TestRosterSelectionPassThrough` also sets `Kind: op.Session`.
- **Sizes after integrating #66 and #67 plus this mission (to be re-measured):** roster 325–350 of 500, governance 1,287–1,300 of 1,600, identity 976–983 of 1,700, membership 3,243 of 3,300, api 1,690–1,692 of 1,750, cli 4,187–4,195 of 4,250.
