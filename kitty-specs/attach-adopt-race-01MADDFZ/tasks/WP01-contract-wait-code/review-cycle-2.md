---
affected_files: []
cycle_number: 2
mission_slug: attach-adopt-race-01MADDFZ
reproduction_command:
reviewed_at: '2026-12-22T04:38:50Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP01
---

# WP01 review, round 2

Reviewer: Codex gpt-6.2-astra, high effort, static read-only review of `7aef6532`. Verdict: changes requested, one medium wording finding. Nine of the ten round 1 findings are closed, and the wait for the instructions in both vectors is confirmed sound.

## Orchestrator's direction

Fix finding 3 only. In the D113 section, limit the new join to a cancellation confirmed by the first pinned read at startup, and refer to the rule in step 2 instead of restating it. A cancellation seen on a later poll ends with the reply's code, as today. Rewrap the over-long line in the slice 4a `surfaces.md` at the same time. Nothing else changes.

## Codex's report

CHANGES REQUESTED

| # | Status | Result at `7aef6532` |
|---|---|---|
| 1 | Closed | On both reads, `wake status` checks the exact record named in the wait file against the conversation, intent and profile origin. |
| 2 | Closed | The envelope binds `acknowledgement_unsettled` to `refused` and the exact catalogue message and next-step text. The embedded copies agree. |
| 3 | **Open — Medium** | The cancelled current intent correctly bypasses the wait, but the new text permits a fresh join after a later poll. The existing rule permits it only at startup. |
| 4 | Closed | Both vectors wait for the provider’s instructions, mark the stream, and only then send the acknowledgement. |
| 5 | Closed | D113 accurately identifies the two shared definitions that widen HTTP validation. The client still rejects the local code in a server reply. |
| 6 | Closed | The ordinary-refusal test now changes only `data` in a valid control. The added cases cover missing `conversation_ref` and invalid wait-file version, references and deadline. |
| 7 | Closed | Session adoption resumes normal confirmation, including a fresh challenge when this process displayed no nonce. |
| 8 | Closed | The text describes the plan’s accepted interval between a replacement attach taking the lock and clearing `waiting`. |
| 9 | Closed | Both vectors assert zero relay requests across `wake status`. In the saving vector, the replay request is counted before the reset and remains held through the assertion. |
| 10 | Closed | The recovery text names both ways to replay the record. The saving vector’s title describes the lock-held state it actually checks. |

**Finding 3 requires one wording change.** Suppose attach resumes intent A. Its first pinned read returns instructions. A later read reports A cancelled, and the CLI removes the pending entry. A was pending at startup and no join is pending now, so D113 directs attach to start a fresh join. The supervisor clears `cancellationRestart` after the first pass and exits with `state_conflict` on that later cancellation. Restrict the fresh join to cancellation confirmed by the **first pinned read at startup**, as step 2 already specifies. [D113 at surfaces.md:2432](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-a/docs/design/slice-1-contracts/surfaces.md:2432) · [Existing rule at surfaces.md:2254](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-a/docs/design/slice-1-contracts/surfaces.md:2254) · [Supervisor at supervisor.go:526](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-a/internal/wake/supervisor.go:526)

**The mark cannot skip the needs-action notice.** Although `session join` binds `w3.intent` earlier, provider launch deletes that value and installs a fresh instructions capture. The runner resolves `/note` before dispatching the mark. Lookup waits for the capture, which validates the intent against the scoped join. The provider appends the instructions event before releasing that lookup. The mark then snapshots the event count under the provider mutex. Only the following foreground step sends the acknowledgement that can produce the needs-action notice. [Binding replacement](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-a/internal/contracttest/run/env.go:95) · [Substitution before dispatch](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-a/internal/contracttest/run/run.go:521) · [Capture wait](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-a/internal/contracttest/run/provider.go:386) · [Event append](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-a/internal/contracttest/run/provider.go:516) · [Mark](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-a/internal/contracttest/run/provider.go:698)

The three vector expectations agree with WP03 and WP04 as planned. All four lead-required intent and deadline rules remain explicit. I found no additional substantive issue. This was a static, read-only review. I did not run the vectors or independently reproduce the 20-run saving proof.

Model identifier exposed for this review: **GPT-6 (Codex)**