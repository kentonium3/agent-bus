# Retrospective: seat-lifecycle-defects-01MAAT2P (agent-bus#225, mission A)

Written 2026-12-21 by the orchestrating worker (Claude Opus 5.5), after the mission reached `main` in agent-bus#251 (d5e63b37). The generated record is `retrospective.yaml` next to this file. This note keeps the learnings that record can't see. Process learnings and product follow-ups are listed separately.

## Outcome

- 10 WPs, implemented by Claude Opus 5.5 sub-agents. Each WP was reviewed by Codex gpt-6.2-astra at high effort, cross-vendor. The mission was accepted with all 10 FRs passing.
- The mission landed by the PR route, not `consolidate`. The landing PR, agent-bus#242, took it into `feat/seat-lifecycle-defects`, and `migrate backfill-merge-commit` recorded the merge.
- The post-merge Codex review took 3 rounds: two REJECTs, then a narrow APPROVE. Its fixes landed in agent-bus#249.
- A single main merge followed, with a narrow Codex review that found no runtime defect. agent-bus#251 then went green on 3-OS CI (20/20).

## Process learnings (for future missions)

1. **Keep parallel lanes off a shared size-budget table.** Several lanes raised caps in `internal/buildgate/gates_test.go`, so every lane merge conflicted on the same lines, and the measured values had to be redone after each merge. Next time:
   - measure caps once, at integration;
   - or give each lane only the cap rows for its own packages.
2. **Review briefs must name every slice gate the change can reach.** Two review rounds missed a slice-1 vector, and Windows CI caught it later. The cause was a brief that listed only the slices the WP was "about". Brief template:
   - list every slice whose vectors touch a changed surface;
   - add a line for the real-binary vectorgate run.
3. **Run the real-binary vectorgate on the merged tree before the final PR.**
   - The main merge caused one failure that no unit test or `validate` could see. The `st-migrate-slice1` delivery stamp's generation moved because the mission's 3→4 step composed with agent-bus#239's stall stamp.
   - Only the all-ci vectorgate run against the built binary found it.
4. **Renumbering freeze rows at the main merge is cheap, so leave mission records alone.**
   - Main took D94 first, so the mission's D94–D102 were published as D95–D103 across 224 references in a single scripted pass.
   - `kitty-specs/` keeps the original numbers. A mapping table in the final PR body bridges them, which kept the mission's review history intact.
5. **The PR route is a complete workaround for a consolidate refusal, but budget for its bookkeeping.**
   - `consolidate` refused the lane resolution commit that the dependency self-heal had asked for (open-kitty/spec-kitty#8392).
   - Landing by PR plus `backfill-merge-commit` worked, but it then needed:
     - a plain-git commit of the backfill record, approved by Kent, because `spec-commit` refused it (open-kitty/spec-kitty#8395);
     - `doctor workspaces --prune` after the final merge into `main`, because landing proofs are checked against `main`;
     - `mission close` to tear down the coordination worktree and write this retrospective. `retrospect create` refuses because the WPs stay `approved`, never `done`, on this route.
   - The lead should merge the PRs on this route with merge commits. A squash-merged fix PR (agent-bus#249) can't be proved landed, so its worktree had to be removed by hand.
6. **A merge that removes a gate can break another feature's frozen behaviour.**
   - The mission removed the project-standing gate (D97). Meanwhile, main's capacity feature (agent-bus#239) froze a refusal that relied on that gate.
   - The build broke at the merge, and the lead ruled to restore the gate for capacity only, pending agent-bus#250.
   - Future missions that remove a shared check should search `main` for new callers before the final merge, not at it.
7. **Run review rounds narrow after round 2.** Each round-3 review ran on a narrow brief covering only the open items (WP01, and the post-merge F2) and closed quickly. Broad third rounds rediscover settled items.

## Harness ideas

- A brief generator that derives the "reachable slice gates" list from the diff (changed surfaces → the vectors that cite them).
- A merge-time check that greps `main` for callers of any function the mission deletes or no-ops.

## Product follow-ups (not process)

- agent-bus#238: `workspace_mismatch` (mission C)
- agent-bus#240: reply retry-scope disclosure
- agent-bus#241: bound the attach `initialized` wait
- agent-bus#246: slice-4a timing flake
- agent-bus#247: pre-upgrade continuity receipt
- agent-bus#248: post-merge F6
- agent-bus#250: capacity vs D97
