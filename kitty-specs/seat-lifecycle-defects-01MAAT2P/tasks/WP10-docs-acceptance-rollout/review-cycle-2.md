---
affected_files: []
cycle_number: 2
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command: spec-kitty agent tasks move-task WP10 --to approved --mission seat-lifecycle-defects-01MAAT2P --agent codex:gpt-6.2-astra:reviewer-renata
reviewed_at: '2026-12-21T14:02:44Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP10
---

Approved by codex:gpt-6.2-astra:reviewer-renata: approval:WP10

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-21. Implementer: Claude Opus 5.5 sub-agent.

Round 1: REJECT (docs and hand-in accuracy; lean cuts verified clean). Round 2 (cap): REJECT on ONE new plausible docs item: a qualified-role program send reaches the role's OTHER admitted holders (the resolver skips the sender, internal/messaging/messages.go:440). The orchestrator verified it and applied exactly the prescribed wording in b3be9afa.

APPROVED BY THE LEAD'S RULING at the cap (m-1kt6s899jm4id4buo729sebkd2): the round-2 item was docs-only and is fixed in b3be9afa.

Additional test ded823e3 (lead ruling m-2x8fe8zx92i4qgubjsifvokb9s), narrow review: APPROVE.
**APPROVE.** The test exercises the production HTTP handler and a per-test store. After both roles’ instructions change, it independently requires `acknowledgement_stale` on the lead’s read and the worker’s read. The worker’s read must also contain the question’s message ID. The worker then begins and finishes the assignment using the IDs returned by `work/assign`.

The three recorded mutations fail at send, assign, and the lead’s read, respectively. A worker-only read refusal would fail the same HTTP 200 check. A begin refusal would fail the explicit HTTP 200 assertion at line 76. Begin coverage was verified by inspection.

Two **rare, non-blocking** findings:

- At line 21, `SystemClock` makes the test sensitive to a process pause long enough to expire the fixture’s 60-second session lease. A fixed clock would remove that dependency. The requests are sequential, and the inbox check is order-independent.
- At line 63, if both responses omitted the message ID, an empty decoded ID could match an inbox item with an empty ID. Requiring `sent.Message.ID != ""` would close that gap.

Known limitations and notes: the two rare test notes above (SystemClock lease sensitivity; an empty-id match). Quickstart rows 8 and 10 are now observed passes. T044 relies on the final PR's CI (lead ruling); T045 PASS (Claude Code 2.1.353). Not cut (in the hand-in): membership.Service.Current; the resumeContinuity acknowledgement branch. Follow-ups: agent-bus#238, #240, #241.
