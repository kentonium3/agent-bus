# Research: governance and program staleness

## R-1 Survey (read-only, 0709ebb8)
All 8 defects are confirmed in code. The traces and file:line references are in the survey notes (worker B's notes, 2026-11-30 ~19:35Z). The minimal fixes and sizes are in plan.md's IC map. membership has +25 to +35 lines of headroom against its 117.

## R-2 Rulings (lead, 19:36Z, 19:37Z, 19:39Z)
R1-22 (a), R2-1 (a), R1-23 (b), J-8 (b), R2-5 (a) only, #45 as proposed.

## R-3 Standing-gate sweep (FR-009)
- **Contract:** surfaces.md L461-462 (staleness governs acknowledgement, notification and the authorization gate) and L529-533 "Gated writes": message.send, message.reply, work.assign, work.begin and work.finish only; freeze D4 counts ten gated-write responses. L539-540 exempts reads, inspection and acknowledgement. The pipeline (L153+) has no standing step.
- **Session-callable writes outside messaging, all EXEMPT by contract:** session.offer, session.remove, session.leave, session.refresh, governance.acknowledge, identity.renew, observation.report. session.join continuity rechecks the digest. program.configure and the governance and identity writes are operator-only. session.cancel takes a base bearer only. There are no roster writes, and manager has no ops.
- **Decision (19:39Z):** no change. Offer is not standing-gated by contract; revisit if lead writes outside messaging grow (a note in #31).

## R-4 Post-plan review (Codex gpt-6.2-astra) and the split (lead, 19:44Z)
- Findings 1-5 and 7 (R2-1 schema and legacy compatibility, R1-22 transitions, R1-23 episodes, frozen vector amendments) moved to S2 and S3, with handover notes.
- S1 folds in:
  - finding 6 (proofs that distinguish the defects: B live, gone, A for R2-9; directives-only change for J2-2; a second member project and zero MarkStale calls for J-8; update surfaces' stored program-standing claim);
  - finding 8 (offer fix covers the fresh path and the replay; positive stale-lead case; residuals filed as #50);
  - finding 9 (ownership and budgets measured per WP).
- Q3: role first, so frozen msg-plan is unchanged.
