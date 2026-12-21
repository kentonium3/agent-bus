---
affected_files: []
cycle_number: 1
mission_slug: go-statusline-01MAAR8K
reproduction_command:
reviewed_at: '2026-12-20T23:12:40Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Verdict: REJECT, round 1.

**REJECT** for WP03 commit `795dd57d`. The bearer goes through the tuple check and one `callTarget` call with no rotation retry. The blockers are the pending-join selection and the five-minute lockout guarantee.

| Rank | Finding |
|---|---|
| **Likely** | **A scoped join can display bare `joining`.** The join path deliberately retains the old menu entry and appends the newly selected project. The status line returns on the first match, so it can display the old entry. Scan newest first and add the two-entry case to the existing line table. `internal/cli/statusline.go:59`, `internal/cli/secrets.go:199`, `internal/cli/secrets.go:216`, `internal/cli/bearers.go:205` |
| **Plausible · blocking** | **Two redraws can each add a lockout failure for the same session.** Both can observe a missing marker and send before either receives `unauthenticated`. Atomic publication protects the marker contents only after the replies arrive. The supplied mutation and back-off test cover sequential redraws. The frozen contract explicitly promises at most one failure per five minutes. `internal/cli/statusline.go:100`, `internal/cli/statusline.go:114`, `internal/cli/statusline.go:121`, `docs/design/slice-4a-contracts/surfaces.md:136` |
| **Plausible** | **Bearer renewal can hide a live session for five minutes.** Renewal replaces the bearer while preserving the session ID. If the old bearer receives `unauthenticated` during that transition, the marker also suppresses the new bearer. The implementation follows the frozen same-ID rule, but the plan promises recovery on the next redraw. Correct the documented limitation or revise the marker contract if next-redraw recovery is required. `internal/cli/renew.go:144`, `internal/cli/statusline.go:161`, `kitty-specs/go-statusline-01MAAR8K/plan.md:156` |
| **Plausible** | **Input without the exact `session_id` field can trigger a request.** Go’s `encoding/json` matches struct fields case-insensitively, so `SESSION_ID` alone can select a stored conversation. NFR-004 requires a missing `session_id` to yield `not joined` with zero requests. Decode the key exactly and add one row to the existing input table. `internal/cli/statusline.go:85`, `kitty-specs/go-statusline-01MAAR8K/spec.md:91` |
| **Rare** | With 41 runes available for two long labels, integer division gives the project 20 and the role 21. The suffix stays whole and the line fits, but the test gives the extra rune to the role despite the requested project minimum of half. `internal/cli/statusline.go:190`, `internal/cli/statusline_test.go:151` |

I agree with the single two-second deadline across stdin and the call. It preserves the response bound when stdin consumes part of the budget. The outcome switch and output construction also check out: live output requires `ok` and an allowlisted presence, and the rendered line uses validated local labels and fixed wording. This was a read-only review. The test and mutation results are the implementer’s.
