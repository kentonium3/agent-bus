# Mission notes: windows-attended-participation-01M9MAJF

This record is kept outside spec.md, plan.md and tasks.md. Those files are inputs to the analysis report, and editing them would make the report stale.

## 2026-12-12: spec-kitty recurrence (spec-kitty/spec-kitty#5011, #7745)

- **What happened.** The WP01 approval (`move-task --to approved`) refused with: "issue-matrix.json is required before approval. Referenced issues: #132, #119". No issue matrix had been scaffolded at finalize.
- **Workaround.** Applied the registry workaround: rows were created with `spec-kitty agent issue-verdict`.
- **Verdicts (lead ruling, 2026-12-12 07:01Z):**
  - #119: `not-applicable`. Follow-up issue; the C-007 known limitation.
  - #132: `not-applicable`. A known Windows CI flake, which this mission does not change.
- **Result.** The approval then succeeded.

## 2026-12-12: implementation vehicle

- **Division of work (lead direction, 05:58Z).** Codex (gpt-6.1-sol) edits code only, inside the lane worktree, under a workspace-write sandbox. The orchestrator (Claude Opus 5.5, worker A) runs every spec-kitty command and commit outside Codex.
- **Implementer of record:** `codex:gpt-6.1-sol:implementer-ivan`. **Reviewers:** `claude:opus:reviewer`.
- **Sandbox limits.** The Codex sandbox denies loopback sockets, so the orchestrator runs the socket tests and the real-binary vector checks.
- **Real vector check.** `go run ./cmd/contract-test run --cli <built binary> --only <ids> docs/design/slice-1-contracts`. `TestConformanceFrozenPackage` grades against a stub only, so it does not show whether a vector is green.

## 2026-12-12: analysis wording corrections (A3, A5, A7)

These are recorded here instead of in plan.md, data-model.md or tasks.md. Editing those files would make the analysis report stale.

- **A3 (data-model I-1).** The server refuses a scoped join that carries a different bearer hash. An unscoped join with a different hash supersedes the pending intent (N4 row d3). An unscoped join with the same hash adopts the pending scoped intent (WP04; lead ruling 05:38Z). Where plan.md:27 cites "I-1 to I-7", read it as I-1 to I-9.
- **A5 (coverage trace).**
  - C-001 (no Windows launcher or managed seat): checked in the WP07 lean audit, which found no launcher, seat or ConPTY code in the diff.
  - C-006 (review independence): met by the review process. Every WP was implemented by Codex gpt-6.1-sol and reviewed by Claude Opus 5.5.
- **A7 (N2 row wording).** The refusal is a permissive wake file. It returns `unsafe_location` once WP06 lands; before that, on POSIX, it returned `state_conflict`. N2 asserts only that no secret leaks.

## 2026-12-12: rulings made during implementation (lead, via the bus)

- **07:27Z.** `launch print` writes a replacement wake file when the program has moved, with result `changed`. The Windows launch line reports a failed workspace change. Both are in WP06.
- **07:40Z and 07:52Z.**
  - An expired or cancelled intent maps to the `restart` boundary.
  - `dropCancelledJoin` also clears an expired intent's pending entry. This also changes `session join`; N3 row j covers it.
  - `newestIntent` breaks timestamp ties by rank: pending, then other terminal states, then superseded, then ID. The root cause is filed as kentonium3/agent-bus#170.
- **08:27Z.** Two membership join tests had their setup changed to use a different bearer. Their assertions are unchanged. No frozen vector asserted the old supersede-to-menu behaviour.
