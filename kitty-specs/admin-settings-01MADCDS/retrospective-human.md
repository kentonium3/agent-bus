# Retrospective: admin-settings-01MADCDS (agent-bus#252)

The orchestrating worker (Claude Opus 5.6) wrote this on 2026-12-23, after the mission reached `main` in agent-bus#355 (merge commit b4a850bb). It holds what the generated records can't show. Process learnings and product follow-ups are separate.

## Outcome

- **Work packages.** All 13 were approved. Every one except WP13 was rejected at least once first. Claude Fable 5.2 built them, except WP09 and part of WP08 (Claude Opus). A different model approved each one: Codex gpt-6.2-astra for eight, Claude Opus 5.6 for WP03, and Claude Sonnet 5.6 for WP07, WP10, WP11 and WP13. The Claude approvals of Claude-built packages are same-vendor reviews.
- **Landing.** The mission landed by the PR route, not `consolidate` (spec-kitty#8480): agent-bus#349 into `feat/admin-settings`, then agent-bus#355 into `main`, both with merge commits.
- **Whole-diff review.** Codex (high) rejected the merged diff with 12 findings. Ten were fixed and two became known limits by the lead's ruling.
- **CI.** The first run after the fix round failed four jobs. The run on the final head, 51405805451, passed all 19 jobs on the first attempt.

## Process learnings

1. **The whole-diff review found what 13 package reviews had not.** Several findings crossed package boundaries, such as a rollback check that ran only after the controller had been stopped. Plan time for a full fix round after it.
2. **Run every printed repair command in a test.** The `role_owner_ambiguous` command was corrected once, approved, and still answered `usage_invalid`. A test that runs the command as printed would have caught it the first time.
3. **Linux gates can't clear path code.** With every local gate clean, CI still failed on Windows drive-letter paths, Windows short names, the macOS `/var` symlink and a locked `store.lock`. For path or lock changes, push early and read the Windows and macOS jobs before calling the round done.
4. **Review test fixes too.** The first fix for those failures repaired the product, but one new test would still have exceeded a 300-character limit on macOS. The reviewer caught it before another CI run was spent.
5. **Ask before accepting a gap as a known limit.** I proposed leaving the relative path and `--statement` gaps. The lead had both fixed, and both fixes were small.
6. **Use merge commits for both PRs.** `doctor workspaces --prune` could then prove all 15 worktrees landed and removed them in one run. Mission B's squash merge had left its lanes unprovable.
7. **An approved mission landed by PR never reaches "done".** `retrospect create` therefore refuses with `MISSION_NOT_COMPLETED`. `mission close --target <branch>` is the route that works, and it also removes the coordination worktree.

## Product follow-ups (not process)

- agent-bus#296: move mission B's windows and the declared-wait caps into admin settings
- agent-bus#271: hosted maintain can let a new seat's lease expire between scans
- agent-bus#297: MCP `tools/list` is close to 1 MiB
- agent-bus#322: opening a truncated store for writing crashes the controller
- agent-bus#355's description lists the other known limits.
