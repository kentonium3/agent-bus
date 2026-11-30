# Implementation Plan: Governance and program staleness fixes (#31 rest, #45)

**Branch**: `kitty/mission-governance-staleness-01M8PZBP`, landing on `fix/governance-staleness` (from `main` 0709ebb8), then one PR to `main` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

> **Narrowed to S1 (lead, 19:44Z):** IC-01 (R2-1, R1-22) and IC-03 (R1-23) moved to the queued missions S2 and S3 (handover notes in worker B's notes; post-plan review findings 1-5, 7, 9). This mission delivers IC-02 and IC-04. The work package shape below is superseded by the S1 shape at the end.

Eight confirmed defects are fixed per the lead's rulings (19:36Z and 19:37Z), grouped by shared code into four WPs. Each fix gets a vector, or an HTTP-level Go test where a vector can't reach the state, that fails on 0709ebb8. Contract text changes where behaviour changes.

## Engineering Alignment (lead rulings)

- R1-22 (a): re-presenting a changed policy re-evaluates approval.
- R2-1 (a): the approval is scoped to its project and role; a fresh approval replaces it.
- R1-23 (b): one notice per staleness; surfaces.md names the persisting stale mark.
- J-8 (b): delete the dead program MarkStale write; add a remove-then-re-add vector.
- R2-5 (a) only (19:39Z): offerCaller requires a `lead` role in the current published policy. There's no standing gate and no contract change; the sweep (research R-3) shows the contract gates standing on the five messaging writes only.
- #45: plan's `work assign` offer requires the lead role and the `assign` grant.

## Technical Context

**Language/Version**: Go 1.27.4 (GOTOOLCHAIN=go1.27.4)
**Primary Dependencies**: none new
**Storage**: no schema or format change, except one possibility: R2-1 records an approval's project and role on the intent approval record. That is a widening of an existing record shape. If it changes a frozen store schema, it needs a freeze row and the store vectors; WP1 decides from the store contract and reports.
**Testing**: `go test ./...`; slice-1 and slice-5 vectorgates `--select all-ci --require-zero-gaps`; `contract-test validate`; gofmt
**Target Platform**: Linux, macOS, Windows
**Project Type**: single Go module
**Performance Goals**: none
**Constraints**: membership at most +45 lines (3,083/3,200); api 0 lines; governance and messaging within their gates
**Scale/Scope**: membership (join, acknowledge, offer, standing), governance (publish, programs, project approve), messaging (plan), slice-1 contract text and vectors

## Charter Check

- 9.2 contracts before code: each WP updates its surfaces.md passage and vectors with its code. A vector that fails on 0709ebb8 is the proof.
- 9.3 one writer: approvals stay governance-owned; intents and standing stay membership-owned.
- Lean rule: J-8 deletes about 30 lines; standing is derived, not stored.
- Review rule: Codex gpt-6.2-astra post-plan and post-merge reviews (read-only); Codex gpt-6.2-sol implements; Claude Sonnet reviews each WP with mutation checks.

## Implementation Concern Map

### IC-01 — Join approval lifecycle (R1-22, R2-1)

- **Files**:
  - internal/membership/join.go (present/afterWorkspace ~:297, :459-465);
  - acknowledge.go (re-present ~:98-107, mint guard ~:111-121, resetToMenu ~:142-153);
  - intents.go (present ~:224-231, approval ~:207-217);
  - internal/governance/project.go (approve ~:72-115);
  - surfaces.md (approve states ~:485-491, :627-640).
- **Change**:
  - R1-22: re-presenting uses the same approval decision as the first presentation (afterWorkspace), so an approval-required role moves to `awaiting_approval`.
  - R2-1: the intent approval records its project and role. afterWorkspace and the mint guard honour it only for that scope. The approve path replaces an approval for a different scope, rather than refusing `!exists`.
- **Proof**: a vector where the policy flips to needs_approval mid-join (stranded today); a vector with a cross-scope offer after a lost slot race (completes without approval today); a same-scope retry keeps its approval.

### IC-02 — Digest-derived standing (R2-9, J2-2, J-8)

- **Files**:
  - internal/membership/standing.go (programStatus ~:201);
  - join.go (rejoin continuity ~:384-398);
  - wiring.go (the model: ~:76-84);
  - internal/governance/programs.go (delete markProgramStale ~:57-89);
  - surfaces.md (program standing ~:513-519).
- **Change**: program and rejoin standing come from the acknowledged and current digests: equal means current; different means stale; no acknowledgement means none. Delete the program MarkStale write.
- **Proof**: a gone member across a directive change reads stale; A to B to A rejoin needs no acknowledgement; remove-then-re-add program vector.

### IC-03 — Republication notice (R1-23)

- **Files**: internal/governance/publish.go (~:131-145, notifyRepublication); surfaces.md (~:476-479).
- **Change**: on every committed republication (revision != 0), compute per live session whether its acknowledged digest differs from its effective digest. Mark and notify only those not already stale. That makes the restore-generation special case unnecessary; remove it if the tests agree. surfaces.md: one notice per staleness; the stale mark persists, so the next gated write answers `acknowledgement_required`.
- **Proof**: an identical-republish vector where a lapsed-at-first-publish session gets exactly one notice; an already-stale session gets none.

### IC-04 — Lead authority (R2-5, #45)

- **Files**: internal/membership/offer.go (offerCaller ~:91-109); internal/messaging/plan.go (~:43-45); surfaces.md (offer ~:685-694, plan ~:876-879). If the R2-5 contract change is ruled in: surfaces.md gated writes (~:529), both session.offer response schemas, freeze.md, and possibly internal/api/retry.go:88.
- **Change**:
  - offerCaller requires a `lead` role in the published policy (and current standing, if ruled in);
  - plan offers `work assign` only with the lead role and the `assign` grant; the refusal names `assign` first.
- **Proof**: a removed-lead offer is refused (and its receipt release); a stale-lead offer is refused (if ruled in); a denied-assign plan has no assign offer.

## Work package shape

Two sequential WPs (single_branch topology). WP01 owns the shared contract files; WP02 edits them as sanctioned out-of-map edits, after WP01, recorded in its commit.

- **WP01: membership.** IC-01 (R1-22, R2-1, including governance/project.go approve) and IC-02's membership half (R2-9 rejoin, J2-2 program status). R2-5 (offerCaller: published lead role) moves here because it shares offer.go and session-offer.json with R2-1.
  - Owns: internal/membership/{join,acknowledge,intents,standing,offer}.go and their tests; internal/governance/project.go (approve); slice-1 surfaces.md, freeze.md, contract-tests.md, internal/contracttest/gates/testdata/frozen-vector-ids.txt; vectors join.json, session-offer.json, governance-join.json if needed.
  - Proof: vectors for R1-22, R2-1 and R2-5; Go tests for the J2-2 and R2-9 derivations (WP02 adds the program vectors).
- **WP02: governance and messaging.** IC-02's governance half (J-8: delete markProgramStale; program-standing vectors for J2-2 and J-8: gone-member and remove-then-re-add), IC-03 (R1-23), and #45 (messaging/plan.go).
  - Owns: internal/governance/{publish,programs}.go and their tests; internal/messaging/plan.go and its test; vectors program.json (or the file holding program vectors), governance-republish.json, messaging.json.
  - Sanctioned out-of-map edits, after WP01: surfaces.md (republication and program-standing passages, plan's assign condition), contract-tests.md rows, frozen-vector-ids.txt.

## S1 work package shape (supersedes the above)

Post-plan review findings 6, 8 and 9 are folded in (research R-4).

- **WP01: membership.** R2-9 (rejoin continuity compares digests: join.go:384-398) and J2-2 (program.status derives standing from the acknowledged and current program digests: standing.go:201, modelled on wiring.go:76-84), plus R2-5 (offerCaller requires a `lead` role in the current published policy: offer.go:91, covering the fresh offer and receipt-release replay at :109).
  - Owns: internal/membership/{join,standing,offer}.go and their tests; vectors join.json, session-offer.json, program.json (or the file holding program.status vectors); contract-tests.md; frozen-vector-ids.txt; surfaces.md.
  - Proofs:
    - R2-9: publish B while the worker is live; it goes gone; publish A; rejoin gets immediate continuity (fails on baseline).
    - J2-2: acknowledge the program; go gone; change only directives; program.status reports stale (fails on baseline).
    - R2-5: a removed-lead fresh offer is refused; a removed-lead replay of a previously successful offer is refused; a stale lead whose role is still published can offer (positive).
- **WP02: governance and messaging.** J-8 (delete markProgramStale: programs.go:57-89) and #45 (plan.go:43-45, role first then the assign grant).
  - Owns: internal/governance/programs.go and its tests; internal/messaging/plan.go and its tests; vector messaging.json.
  - Sanctioned out-of-map edits, after WP01: program.json (the remove-then-re-add vector), contract-tests.md, frozen-vector-ids.txt, surfaces.md (the program-standing claim ~:521; plan's assign condition ~:876).
  - Proofs:
    - J-8: keep a second member project; remove and re-add the first with changed directives; standing follows the digests; a Go test asserts reconfiguration makes zero MarkStale calls.
    - #45: a lead without assign gets no assign offer, and gets 'assign'; frozen msg-plan is unchanged; all four role/grant combinations are tested.
