# Implementation Plan: agent-bus docs phase 1

**Branch**: `kitty/mission-go-docs-phase1-01M9W7K0`, consolidating into `feat/go-docs-phase1`, then a PR into `main` | **Date**: 2026-12-15 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/go-docs-phase1-01M9W7K0/spec.md`

## Summary

Write six documents and twelve hand-authored SVG diagrams that describe agent-bus as built at `main` `267fc8d9`:
- the README front door
- architecture
- concepts
- collaboration
- deployment
- roadmap

The approach is source-first:
- Three code surveys produced a cited claim inventory ([research.md](research.md)). The documents state only inventoried claims, each naming its package or command.
- Reviewers from another vendor check every claim against the code.
- Where the target design differs from the code, the documents say so and link to it.

## Engineering Alignment

Confirmed by the lead on 2026-12-15.
- **Pin:** `267fc8d9`.
- **Two of the brief's "known facts" use the as-built wording** (lead ruling, 2026-12-15; [research.md](research.md) D2):
  - Releases are not compared, only `schema_version` and the store format. Public issue 214 tracks the gap.
  - Install's migrate and rollback steps write the store while the server is stopped.
- **The README keeps its Work and Windows sections** below a new front door.
- **WP split and reviewers** are approved as set out below.
- **Contracts:** none.
- **Review rounds:** at most two per checkpoint (charter lean rule).

## Technical Context

**Language/Version**: Markdown (GitHub-flavoured) and SVG 1.1, hand-authored. The described system is Go 1.27 (`go.mod`), but no Go code changes.
**Primary Dependencies**: none added. The existing hygiene gate (`go run ./cmd/hygiene`) and the existing `go test ./...` suite are used unchanged.
**Storage**: N/A (documentation files only)
**Testing**: The check scripts are committed in this mission's `checks/` directory, written and tested during plan (see [quickstart.md](quickstart.md)). Run them before each push and in every review:
1. `checks/hygiene_gate.sh`: the range scan plus a NUL-safe scan of added, modified and renamed paths, with the private pattern file. It reports 0 blocking hits, and its built-in positive control must be caught (NFR-001). Tested 2026-12-15: clean on the planning commits, control caught.
2. `checks/scope_check.sh`: changed paths match the exact `checks/allowlist.txt`, and `docs/design/README.md` is `+1 -0` (C-001, C-002, FR-012). Tested 2026-12-15: passes on the branch, fails against `origin/main~1` (negative control).
3. `checks/svg_lint.py`:
   - each SVG parses as XML;
   - it has `role="img"` and an `aria-label`;
   - it has no `script`, `style`, `foreignObject`, `image`, event attribute or external `href`;
   - its first drawn element is a full-size `#000` panel;
   - it has 5 to 9 filled rounded boxes, panel and frames excluded;
   - it has real `<text>` (FR-008, NFR-005).
4. `checks/link_check.py`: every relative link and image resolves. Every `issues/N` link has the right depth and names a public issue, open or closed, since the Done lane links closed ones. No absolute GitHub links (NFR-004).
5. A claim check: each document's claims match the [research.md](research.md) inventory or carry a new citation. Codex checks this per WP (NFR-003).
6. `go vet ./...` and `go test ./...` still pass (a ratchet: no code is touched).

Each WP's definition of done includes checks 1-4 passing on its own files.

**Target Platform**: GitHub's repository view, in light and dark themes
**Project Type**: single (documentation within an existing Go repository)
**Performance Goals**: N/A
**Constraints**:
- Public repository.
- No owner handle, private identifier or private-repository link.
- `docs/design/` unchanged except one README line.
- No product code, contract or test changes.
**Scale/Scope**: 6 Markdown documents (one is a rewrite of the README top), 1 style guide, 12 SVG files, 1 line in `docs/design/README.md`.

## Charter Check

The charter is `.kittify/charter/charter.md`. Phase 0 check, rechecked after design: **pass**.

| Charter item | How the plan meets it |
|---|---|
| P6 honest results | Documents state only cited, as-built claims. Unverified claims are listed in the PR, and design differences are stated. |
| P7 nothing hidden; P9 API first | Documents point to read surfaces (`controller status`, `project roster`, `governance inspect`) rather than internals. |
| Public-repo hygiene | Gate before every push. The brief's privacy list is stricter than the charter's permitted list (the charter permits machine and account names; the brief forbids them), so following the brief satisfies both. |
| Review rule | The implementer (Claude Opus 5.5) never reviews. Per-WP and checkpoint reviews use Codex. The newcomer pass uses Claude Sonnet 5.5. Mechanical checks (lint, links, gate) are scripts. |
| Lean rule | At most two review rounds per checkpoint. Only likely-in-use misreadings and privacy leaks block; everything else is a note. |
| Boundary (spec-kitty owns mission state) | The documents describe the bus; they do not describe or duplicate mission state. |

No violations, so the Complexity Tracking section is omitted.

## Project Structure

### Documentation (this mission)

```
kitty-specs/go-docs-phase1-01M9W7K0/
├── spec.md
├── plan.md              # this file
├── research.md          # decisions and the claim inventory
├── data-model.md        # the documentation set as entities, and the diagram rules
├── quickstart.md        # how to run the checks and review the result
├── checklists/requirements.md
└── tasks.md             # /spec-kitty.tasks output (not created here)
```

### Repository files this mission adds or changes

```
README.md                      # new front door on top; Work and Windows sections kept
docs/architecture.md           # new
docs/concepts.md               # new
docs/collaboration.md          # new
docs/deployment.md             # new
docs/roadmap.md                # new
docs/design/README.md          # +1 line, nothing else in docs/design/
docs/diagrams/STYLE.md         # new
docs/diagrams/system-at-a-glance.svg
docs/diagrams/one-binary-three-roles.svg
docs/diagrams/component-map.svg
docs/diagrams/record-ownership.svg
docs/diagrams/work-lifecycle.svg
docs/diagrams/a-who-is-on-the-bus.svg
docs/diagrams/b-one-work-request.svg
docs/diagrams/c-channels-and-protocols.svg
docs/diagrams/d-where-definitions-live.svg
docs/diagrams/e-a-sessions-life.svg
docs/diagrams/f-environments-and-controller.svg
docs/diagrams/roadmap-lanes.svg
```

**Structure Decision**:
- New documents live directly under `docs/`, beside the existing `docs/design/` (target design and contracts) and `docs/reports/`.
- All diagrams live in `docs/diagrams/` with the style guide.
- Each SVG file name starts with its letter, or with its subject for the non-lettered diagrams.

## Implementation Concern Map

### IC-01 --- Diagram style and the architecture view

- **Purpose**: Fix the shared drawing rules first, then describe how the running system is built. The style guide governs every later diagram, and the architecture document defines the vocabulary the others use.
- **Relevant requirements**: FR-002, FR-007, FR-008, FR-010, FR-011, FR-013 (facts 1-3)
- **Affected surfaces**:
  - `docs/diagrams/STYLE.md`
  - `docs/architecture.md`
  - SVGs: `system-at-a-glance`, `one-binary-three-roles`, `component-map`, `record-ownership`
- **Sequencing/depends-on**: none
- **Risks**:
  - Facts 1 and 2 must use the D2 wording.
  - The plan-page sample caption "a version mismatch is refused, never negotiated" must be reworded.
  - Differences T1-T8 are stated here, and T1 cites issue 214.
  - `system-at-a-glance` is embedded by the README (IC-05) but drawn here, so it shares the architecture vocabulary.

### IC-02 --- The model

- **Purpose**: Explain who is on the bus, where definitions live, a session's life and the work lifecycle.
- **Relevant requirements**: FR-003, FR-008, FR-009 (A, D, E), FR-010, FR-013 (facts 4-6)
- **Affected surfaces**:
  - `docs/concepts.md`
  - SVGs: `work-lifecycle`, `a-who-is-on-the-bus`, `d-where-definitions-live`, `e-a-sessions-life`
- **Sequencing/depends-on**: IC-01 (style rules and vocabulary)
- **Risks**:
  - Diagram D must show the charter export as the compiled source, with the role pack as content inside it (D3).
  - Diagram E must not invent a "joining" session state (M7).
  - The lifecycle sample's "Assigned" box is a request, not an obligation state: the obligation states are open, completed, failed and cancelled. The caption must not imply a fifth state.

### IC-03 --- How agents communicate

- **Purpose**: Show one work request as events, and the channels and protocols agents use, with scope-specific message kinds.
- **Relevant requirements**: FR-004, FR-008, FR-009 (B, C), FR-010, FR-013 (fact 4)
- **Affected surfaces**:
  - `docs/collaboration.md`
  - SVGs: `b-one-work-request`, `c-channels-and-protocols`
- **Sequencing/depends-on**: IC-01
- **Risks**:
  - The wake is a long-poll return, not a hint record (D4).
  - Project-scope `message send` kinds are question, progress and blocker. The program-scope set and aliases follow C2.
  - The MCP gaps (C13) are stated plainly.
  - Cite issue 191 as related only.

### IC-04 --- Deployment and roadmap

- **Purpose**: Show what runs where, and where the project is going.
- **Relevant requirements**: FR-005, FR-006, FR-008, FR-009 (F), FR-010
- **Affected surfaces**:
  - `docs/deployment.md`
  - `docs/roadmap.md`
  - SVGs: `f-environments-and-controller`, `roadmap-lanes`
- **Sequencing/depends-on**: IC-01
- **Risks**:
  - An environment is not a record in code; only a session's agent carries machine, provider and capabilities. The resource pool is dashed and labelled planned.
  - Roadmap links must be relative and only to public issues (114, 191, 200, 202, 204, 214). Items without an issue say so.
  - The lanes are a proposal for the operator's review.

### IC-05 --- Front door and cross-linking

- **Purpose**: Rewrite the README top as the entry point and reading order, add the one-line pointer in `docs/design/README.md`, and make every cross-link resolve.
- **Relevant requirements**: FR-001, FR-012, NFR-002, NFR-004
- **Affected surfaces**: `README.md`, `docs/design/README.md`
- **Sequencing/depends-on**: IC-01, IC-02, IC-03, IC-04 (it links to all of them)
- **Risks**:
  - The two existing owner-handle references (`README.md:102,116`) become relative links (D5).
  - The Work and Windows sections stay intact.
  - The newcomer-read pass (NFR-004) runs after this concern, across all six documents.

## Review and verification plan

| Point | Reviewer | Scope | Gate |
|---|---|---|---|
| Post-plan | Codex (`codex exec`, read-only sandbox) | spec.md, plan.md, research.md, data-model.md, against the code at the pin | Findings folded in before tasks |
| Each WP | Codex, read-only | The WP's documents and SVGs: every claim checked against the code and research.md | At most two rounds; blockers fixed |
| Newcomer pass | Claude Sonnet 5.5 (not the implementer's model) | All six documents read cold | Undefined terms and gaps fixed |
| Accept | `spec-kitty accept` plus checks 1-6 | The whole mission on the mission branch | Must pass before consolidate |
| Post-consolidate | Codex, read-only | Whole diff `origin/main..feat/go-docs-phase1` | Every factual correction is made, and checks 1-6 pass again, before the PR. Only claims that cannot be checked from the repository (for example rendered appearance) may be listed as unverified |
| Before every push | Scripts | Checks 1-4 | 0 blocking hits |

If Codex is rate-limited, the fallback is a Claude model other than Opus 5.5, recorded as a degraded check with the models named (C-004).

**Changes after acceptance** (post-plan review F10). Post-consolidate fixes land as follow-up commits on `feat/go-docs-phase1`, recorded against the mission with `spec-kitty mission follow-up`. Each fix reruns checks 1-6 and gets a Codex re-check of the changed claims (at most one more round, under the lean rule). The PR lists every follow-up commit, so the operator's review covers what changed after acceptance.

## Post-plan review record

- **Reviewer:** Codex CLI 0.177.4, model `gpt-6.1-sol`, read-only sandbox, 2026-12-15. The implementer is Claude Opus 5.5, so this is a different vendor.
- **Findings:** 10, of which 3 were blockers. All were verified against the code by the planner, and all are resolved:

| ID | Severity | Resolution |
|---|---|---|
| F01 | blocker | D2 now separates versioned write bodies (`version_unsupported`), unversioned reads, and client reply validation (`response_invalid`) |
| F02 | blocker | A15: `install apply` swaps the pointer first, then migrates, and rolls back if the store is unhealthy |
| F03 | blocker | C12: kind filters are project-only; program deliveries are presented whenever wake is on |
| F04 | should-fix | D2 store-writer wording widened to offline maintenance: install apply and rollback, controller migrate, restore and compact |
| F05 | should-fix | M16a added: stalled recovery by begin or finish with evidence, or reconcile to pending |
| F06 | should-fix | C7: requester succession to the current lead, and `role_vacant` |
| F07 | should-fix | `checks/hygiene_gate.sh`: quoted paths, NUL-safe list including renames, empty-list guard, positive control |
| F08 | should-fix | `checks/scope_check.sh` with an exact allowlist and a `+1 -0` check on the design README |
| F09 | should-fix | Scripts committed and tested during plan; issue links may be open or closed |
| F10 | should-fix | Accept-stage checks, and a defined path for post-acceptance fixes (above) |
