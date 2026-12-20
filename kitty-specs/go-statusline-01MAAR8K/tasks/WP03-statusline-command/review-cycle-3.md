---
affected_files: []
cycle_number: 3
mission_slug: go-statusline-01MAAR8K
reproduction_command: spec-kitty agent tasks move-task WP03 --to approved --mission go-statusline-01MAAR8K --agent codex:gpt-6.2-astra:reviewer-renata
reviewed_at: '2026-12-20T23:20:23Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

Approved by codex:gpt-6.2-astra:reviewer-renata: approval:WP03

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Verdict: APPROVE, narrow round 3 (lead-approved after the cap, m-selr6f2s8cu4yitcwbd31ckf3q).

**APPROVE** — WP03 round 3, commit `0088d265`. All four checks pass.

| Check | Verdict | Evidence |
|---|---|---|
| 1. Digest cannot authenticate | **PASS** | The API passes the presented bearer text to `Issuer.Lookup`, which hashes it before credential and registration lookup. Presenting the marker digest hashes it again. Neither lookup accepts a client-supplied digest as proof of possession. [API authorization](internal/api/pipeline.go:207) · [Identity lookup](internal/identity/issuer.go:35) |
| 2. Marker mode and location | **PASS** | `stateFile` checks ownership of the state root and role directory. The marker uses `WriteAtomic(path, data, 0600)` at `<state>/statusline/<ref>`. The lock lives at `<state>/statusline-lock/<ref>.lock`, resolving the `x` / `x.lock` collision. [Path checks](internal/cli/policycache.go:13) · [Marker write](internal/cli/statusline.go:203) |
| 3. Rejoin and renewal | **PASS** | Both session ID and bearer digest must match. Changing either clears the marker on the next redraw. An unrelated store rewrite preserves it. A refusal arriving during renewal records the bearer actually sent, so it cannot suppress the replacement. [Request and refusal](internal/cli/statusline.go:139) · [Regression cases](internal/cli/statusline_test.go:313) |
| 4. Five-minute bound | **PASS** | Only an `unauthenticated` reply to `wake.self` creates the marker. A matching marker suppresses requests only while its recorded age is `>= 0` and `< 5m`. Suppressed redraws leave the timestamp untouched. At exactly five minutes the request is eligible again. [Refusal branch](internal/cli/statusline.go:143) · [Expiry check](internal/cli/statusline.go:190) |

The **spent-budget guard passes**. A nonpositive budget returns `bus unreachable` before lock acquisition. `LockWithin` receives only a positive duration, resolving the round‑2 unbounded-wait finding. [Guard and lock call](internal/cli/statusline.go:109)

Read-only source review. `git show --check 0088d265` passed. The Go test and mutation results are the implementer’s.

Known limitation (note): FR-010 and the data model still say the marker is the only local write; to be corrected in the mission review.
