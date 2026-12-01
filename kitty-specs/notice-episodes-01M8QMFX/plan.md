# Implementation Plan: Republication notice episodes (R1-23)

**Branch**: minted mission branch, landing on `fix/notice-episodes` (from `main` 1f523809), then one PR to `main` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)

## Summary

Every committed republication evaluates every live session. Standing comes from digests (S1). The persisted stale mark is used only to deduplicate notices: a session is notified exactly when its mark is newly set, in the same transaction. The mark is cleared when its effective digest equals its acknowledgement again, which ends the episode, so a later change notifies again. The identical-publication shortcut goes; the removed-role digest becomes stable across publications.

## Engineering Alignment (rulings)

- R1-23 (b): one notice per staleness.
- Q1: an episode ends when the effective digest equals the acknowledged digest again (A, B, A, C notifies at B and C).
- The restore-generation handling in EffectivePolicy is kept (R2-4 and D20 semantics are unchanged).

## Technical Context

**Language/Version**: Go 1.27.4 (GOTOOLCHAIN=go1.27.4)
**Primary Dependencies**: bbolt and x/sys only
**Storage**: no schema change expected. The stale mark already exists on acknowledgement records. If clearing it needs a new member, that's a store-schema change: stop and report.
**Testing**:
- `go test ./...`;
- governance and membership unit tests;
- HTTP-level Go tests in internal/api for the lease-lapse case (a controlled clock, a sweep, the restart floor);
- slice-1 vectors in governance-republish.json;
- the vectorgate with `--secondary-bin`.
**Target Platform**: Linux, macOS, Windows
**Project Type**: single Go module
**Performance Goals**: a republication touches each live session once (unchanged complexity)
**Constraints**: governance 1,600 (1,185 now), membership 3,200 (3,097 now); no api change expected (1,689/1,750)
**Scale/Scope**: governance/publish.go, membership/standing.go (MarkStale, plus mark clearing), the slice-1 surfaces text, and governance-republish.json

## Charter Check

- 9.3 one writer: membership owns acknowledgement records and the stale mark; governance calls its MarkStale seam.
- Contracts first: WP01 carries the surfaces text and the freeze row, with the code that passes them (green per WP, as in 5b).
- Review rule: the post-plan and post-merge reviews are Codex gpt-6.2-astra; Codex gpt-6.2-sol implements; Claude Sonnet reviews each WP with mutations.

## Implementation Concern Map

### IC-01: Notice dedup by mark, and episode end
- `membership/standing.go` MarkStale (~:63-100): return a session ID only when the stale mark is NEWLY set (not already stale), in the same transaction as the notice.
- Clear the mark when a session's effective digest equals its acknowledged digest again: at acknowledgement (existing) AND at a republication evaluation where digests match. That ends the episode.
- The removed-role digest (`governance/publish.go` ~:171) is stable across repeated publications. A session whose role is absent compares against the removed-role digest, not an empty one.

### IC-02: Evaluate every republication
- `governance/publish.go` ~:131-145: remove the `changed` shortcut, so every committed republication (revision > 0) calls `notifyRepublication`.
- Keep the restore-generation handling in EffectivePolicy.

### IC-03: Contract and vectors
- `surfaces.md` (~:476-479 and the gated-writes paragraph): one notice per staleness episode; the episode end; the persisted mark, so the next gated write answers `acknowledgement_required` after the grant check.
- Amend `gov-republish-key-reuse` (governance-republish.json ~:2266) to one notice, keeping its key-reuse, revision and rollback assertions, with a freeze row and a narrow frozen-field exception.
- New vectors:
  - the expired exception, then an identical republication twice: one notice;
  - A, B, A, C: notices at B and C only;
  - the removed role republished repeatedly: one notice.
- An HTTP Go test for the lease-lapse case (a controlled clock, a sweep, and the restart floor `membership/floor.go:11`).
- An identical republication after a restore that reactivates a base allow notifies; a retained base deny with an unchanged effective digest doesn't (unit tests).

## Work package shape (after the post-plan review; research R-3 is authoritative)

| WP | Scope | Depends |
|---|---|---|
| WP01 | IC-01 and IC-02 with R-3 items 1-5: newly-set-or-outgoing-equality notices; continuity reconciliation; State-only mark updates; the sentinel on every !hasRole; the shortcut removed. Surfaces text, the freeze row, the gov-republish-key-reuse amendment plus its field pin (item 7), unit tests (restore allow and deny, removed role on the second publication) | none |
| WP02 | The new public vectors (A, B, A, C; expiry plus identical-twice; the removed role), contract-tests rows and frozen IDs; the HTTP Go tests (lease-lapse with catch-up and the floor; rollback at the second recipient and the same-key retry; gone continuity A, B, gone, A, C) | WP01 |

Sizes: measured governance 1,255, membership 3,165/3,200. The membership gate is with the lead.
