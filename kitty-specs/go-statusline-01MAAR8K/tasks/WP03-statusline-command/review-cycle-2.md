---
affected_files: []
cycle_number: 2
mission_slug: go-statusline-01MAAR8K
reproduction_command:
reviewed_at: '2026-12-20T23:14:44Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Verdict: REJECT, round 2 of 2 (review cap reached; the lead decides the next step).

**REJECT** — WP03 `b65eeb07`, round 2 of 2. The newest scoped join, exact `session_id` lookup, and odd-width rounding fixes resolve their round‑1 findings. The per-conversation lock serializes ordinary overlapping redraws through marker publication. The five-minute lockout guarantee still fails.

| Rank | Finding |
|---|---|
| **Plausible · blocking** | **An unrelated credential write clears the back-off.** `bearers.json` holds every local session. If B renews after A records `unauthenticated`, A’s next redraw discards its marker and sends A’s unchanged bearer again. The revised test demonstrates this directly: it rewrites the store without changing any credential and expects another request inside five minutes. That contradicts the frozen per-session guarantee. [Marker check](internal/cli/statusline.go:184) · [Test expectation](internal/cli/statusline_test.go:286) |
| **Plausible** | **A renewal during an in-flight request can still hide a live session.** A redraw reads the old bearer, renewal publishes its replacement under the same session ID, then the old request returns `unauthenticated`. The marker is now newer than the store, so the next redraw suppresses the renewed bearer for up to five minutes. The marker contains only the session ID and time, as intended. [Bearer snapshot](internal/cli/statusline.go:54) · [Marker publication](internal/cli/statusline.go:139) |
| **Plausible** | **An exhausted deadline can become an unbounded lock wait.** If stdin and local reads consume the two-second budget, `time.Until(deadline)` can be negative. Both platform implementations interpret a negative timeout as a blocking lock. Return `bus unreachable` before acquiring the lock when the budget is exhausted. [Lock call](internal/cli/statusline.go:113) · [Unix](internal/platform/lock_unix.go:23) · [Windows](internal/platform/lock_windows.go:25) |
| **Rare** | Valid refs `x` and `x.lock` share a path for the first conversation’s lock and the second’s marker. On Unix, clearing that marker can unlink the active lock. [Path construction](internal/cli/policycache.go:13) |

The empty, owner-only lock file is a reasonable second local write, and frozen slice‑4a now names it. **Likely documentation drift:** FR‑010 and the source comment still say the marker is the only local write. [Frozen surface](docs/design/slice-4a-contracts/surfaces.md:137) · [FR‑010](kitty-specs/go-statusline-01MAAR8K/spec.md:82) · [Source comment](internal/cli/statusline.go:20)

Read-only review. `git diff --check` passed. The Go test and mutation results are the implementer’s.
