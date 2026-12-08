---
affected_files: []
cycle_number: 8
mission_slug: slice-4e2b-hosted-live-flip-01M94920
reproduction_command:
reviewed_at: '2026-12-08T02:15:06Z'
reviewer_agent: claude:opus-5.5:driver-a
wp_id: WP05
---

# WP05 fold 5 (part ii): a finished turn on an attached hosted seat is idle, not absence

Lead order 2026-12-08 02:14Z (discussion-acd6ab10), after live run r7 closed red (evidence dir evidence-r7-vacant-20261208T0203Z).

r7: the attach succeeded live (ready and bound). The session lease lapsed 60 s after the join with no renewer, and seatSessionEnded set the seat to uncertain. The next CLI `seat status` then ran reconcileSeat. hostedEvidence found the attach turn terminal with no non-terminal run and reported Absent, and the server released the seat to vacant.

Fix (ii), CLI evidence only. For a redeemed (attached) hosted seat, a terminal T3 turn with no non-terminal run on the seat's thread is idle evidence, not absence. Absence for such a seat needs the thread or the T3 process to be gone, or the operator's stop path. C-005 closeout behaviour is unchanged for unredeemed seats and after stop.

Test first: reproduce r7 offline (contract clock: join, the attach turn completes, the lease lapses, the CLI seat status reconcile) and assert the seat is NOT released. It must fail at 8a81718 and pass after. CLI seat status must still report correctly for this case.

Out of scope: lease renewal (part i, Kent's item 6). No live run.
Implementer: Codex gpt-6.2-sol. Reviewer: worker B.
