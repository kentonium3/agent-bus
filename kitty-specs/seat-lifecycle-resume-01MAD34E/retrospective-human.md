# Retrospective: seat-lifecycle-resume-01MAD34E (agent-bus#225, mission B)

The orchestrating worker (Claude Opus 5.5) wrote this on 2026-12-23, after the mission reached `main` in agent-bus#332 (merge commit 94058895). The generated record is `retrospective.yaml`, next to this file. This note keeps what that record can't see. Process learnings and product follow-ups are listed separately.

## Outcome

- **Work packages.** Fable 5.2 sub-agents built all 10 WPs, and Codex gpt-6.2-astra reviewed them (high effort, then medium in budget mode). Most WPs also had a reviewer-renata pass, and no model reviewed its own build. The mission was accepted.
- **Post-plan review.** It took three Codex rounds: REJECT with 23 findings, REJECT, then a scoped round whose 5 blockers were all folded in.
- **Landing.** The mission landed by the PR route. Landing PR agent-bus#310 went into `feat/seat-lifecycle-resume` and was squash-merged as 5c2179a7.
- **Post-merge pass.** It began with one main merge (44 conflicted files, with both sides kept). Then came:
  - a Codex medium merge review, which led to 4 fixes;
  - one fix round, with no new blockers;
  - two small groups, with no findings;
  - a Codex high whole-diff review, which led to 3 fixes;
  - a last fix round, whose regression a Sonnet 5.5 renata pass confirmed fixed.
- **CI.** agent-bus#332 went green on 3-OS CI (20/20) after a rerun of one job, the agent-bus#333 Windows flake.
- **Acceptance.** M-1, the 8-hour lid-close test, is still open on agent-bus#233, and the lead or the operator runs it.

## Process learnings (for future missions)

1. **Review the plan at the effort level its size calls for, and scope round 3.**
   - The first post-plan rounds were broad and kept finding ownership gaps. Examples: an unowned `wake/notify.go`, old `session join` text pinned in six test files, and base revocation with no identity method.
   - The scoped third round closed quickly.
   - Next time, pass a WP-ownership table into the first round, so ownership gaps surface once.
2. **Any edit to `spec.md` after analysis makes the analysis stale and blocks the next claim.**
   - A lead-approved one-line spec note (6823dad7) made the WP05 re-claim refuse with `analysis_report_required`. That was predicted, and the fix was an r5 delta analysis.
   - Batch such notes, or record the delta analysis in the same step.
   - `record-analysis` rejects severity `info` although the counts include an `info` key. This is a spec-kitty inconsistency, and we worked around it by using `low`.
3. **Parallel lanes still collide on shared tables.**
   - Mission A's learning 1 applied again. The WP10 claim could not auto-merge its dependency lanes, because `contract-tests.md` and `gates_test.go` conflicted (spec-kitty#7880, registry row 151).
   - A manual merge followed by a re-claim worked.
   - The size-cap table should be measured once, at integration.
4. **Use a squash merge only for the landing PR, and merge commits after it.**
   - The landing PR was squash-merged, so `doctor workspaces` can't prove the 10 lane worktrees or `land-wt` landed. The lane tips are ancestors of `land/seat-lifecycle-resume`, whose tree is identical to 5c2179a7 on `main`, but doctor reports them `not_landed`.
   - The final PR used a merge commit, so its worktree pruned cleanly.
5. **Check whether an upstream issue is closed before commenting on it.** A recurrence comment went on spec-kitty#8392 after it had closed. It was fixed upstream after our build. The comment was deleted, and no new issue was needed, because our build predates the fix.
6. **Lock the review bar before the post-merge pass.**
   - Kent's reachable-or-destructive bar of 2026-12-22 turned most later findings into one-line known limits. Those were rare sequences in the window between `held_until` and the sweep.
   - Fix rounds then stayed small, with one round each.
   - Earlier missions without the bar spent rounds on such findings.
7. **A fix round can introduce a regression, so confirm every fix-round commit.**
   - Fix round 2 added a shadowed `err` in the retried read (`callWithRotation`), so a transport error came back as `internal_error`.
   - The Codex fix review caught it, and a one-line fix (6bce1f50) went through a cheap Sonnet confirmation.
8. **Make gates CI-faithful, and include the Go test steps.**
   - Local vectorgate runs on a `git archive` export with pinned bins matched CI on every slice.
   - The recipe has since grown a section on CI's Go test steps, after mission C hit failures it missed. Windows-only behaviour still needs a real CI run.
9. **Name the mission-close target when meta.json's target branch is gone.** After the feature branch retired, `mission close --target retro/<slug>` committed the retrospective on a fresh branch off `main`, ready for a PR.

## Harness ideas

- A plan-review brief generator that lists each WP's owned files next to every file the spec names, so unowned files show up before round 1.
- A `doctor workspaces` mode that proves a squash landing by matching a tree against a named merge commit.

## Product follow-ups (not process)

- agent-bus#233: the M-1 lid-close acceptance test
- agent-bus#296: make the 72 h away hold an admin setting
- agent-bus#308: FR-008
- agent-bus#309: FR-012
- agent-bus#312
- agent-bus#320: catch-up heartbeats across logical-time jumps (slow on Windows)
- agent-bus#333: the Windows `TestStubUnknownCommand` flake
- agent-bus#332's description lists the other known limits.
