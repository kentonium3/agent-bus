---
affected_files: []
cycle_number: 6
mission_slug: slice-4e2b-hosted-live-flip-01M94920
reproduction_command:
reviewed_at: '2026-12-07T05:37:38Z'
reviewer_agent: claude:reviewer-renata
wp_id: WP05
---

# WP05 fold 4, review round 1 of 2: CHANGES REQUESTED (one likely finding)

Reviewer: Claude Opus 5.5 (claude:reviewer-renata), cross-provider. The implementer was Codex gpt-6.2-sol. Reviewed 0635b60 against 26a4623 on 2026-12-07.
Posture: lean-delivery@1 block 0a96fb54.

## Verified green locally

- With the CI candidate wiring, the CI selector `^TestHosted(TTY.*|LiveGuard.*|ProviderSequence)$` passes, including TestHostedLiveGuardJoinWindow.
- TestHostedSuiteAttachJoin passes with the CI tagged build (hostedintegration, no contractclock).
- TestHostedUnredeemedUncertainStatus passes only with a tagged controller built `hostedintegration,contractclock`.
- internal/cli and internal/membership pass with `-tags hostedintegration`.
- internal/contracttest/gates passes (freeze rows and slice-4b pins re-pinned). internal/buildgate passes. gofmt is clean.
- The D80 addition is dated, cites the 05:18Z ruling and r5/r6, and matches the slice-4 README line. The code guard is exactly hosted && explicit redeemed == false, any state the outer filter admits (starting or uncertain).

## F1 (likely): two of the three owning tests never run in CI

TestHostedSuiteAttachJoin and TestHostedUnredeemedUncertainStatus are not selected by any CI step. ci.yml's cmd/agent-bus selectors are:
- `^TestHosted(TTY.*|LiveGuard.*|ProviderSequence)$`;
- `TestHostedLive`;
- `^TestHostedCreateVector$/...`;
- the vectorgate's TestHostedCreateVector rows.
No CI step builds a tagged controller with contractclock, which the uncertain test needs.

This repeats the exact gap fold 4 records in its lean-audit line ("the offline gates never ran a hosted attach join through the live suite"). Both behaviours could regress with CI green.

Fix, both cheap:
1. (a) Own the CLI behaviour where CI already runs it. Add a state column and an `uncertain` + `redeemed: false` row with 0 reports to TestHostedStatusBeforeAttachAvoidsRefusedReport (internal/cli/hosted_closeout_integration_test.go). CI runs it three times with hostedintegration. It is red at 26a4623, because the old guard required `starting`.
   - Under one-owning-test, then drop TestHostedUnredeemedUncertainStatus. Or keep it only if you add a CI build and selector for it. Your call; dropping is the lean choice.
   - It already served as review evidence for my two checks: the forced report is refused and the stop releases.
2. (c) Select TestHostedSuiteAttachJoin in CI from the step that already exports AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN and AGENT_BUS_4D_PRODUCT_BIN. For example, run the compiled hosted-integration.test there with `-test.run '^TestHostedSuiteAttachJoin$'`.
   - Don't add it to the first selector. That step has no tagged-candidate env, and the test FAILS (not skips) without it.

## F2 (plausible; docs now, code post-run): a seat role without `observe` fails attach after the join

hosted attach reports readiness through observation.report, which needs the `observe` grant. This is a contract rule (slice-1 surfaces.md:100 and 965; target-design.md:840), and terminal wake reports too (internal/wake/timers.go:170). But no operator-facing doc says a seat role needs it.
- The readiness report is the attach's last call, so in production a role without `observe` gets as far as join and acknowledgement and then fails.
- hostedAttachReply (hosted_attach_integration.go:206) drops reply.Data, so the agent sees forbidden with no capability.

- Now: one line in the switch PR's operator guidance, next to the launch_join_seconds line: seat roles need the `observe` grant for readiness reports.
- Post-run fix list (A's proposal, agreed): surface data.capability in hostedAttachReply. Consider a grant check before launch, since data-model.md row 9 already describes "grants ... gates before launch".
- Answer to A's question 1: it is documented as a contract rule, not as operator guidance. Put it in the WP06 notes.

## F3 (rare, no action): the registration secret file

It is written under the run's private dir, which teardown-b removes. It is single-use (max 1), consumed by register, and expires in 120 s. It is not in the evidence scan, which is acceptable because it is spent before any capture.

## Process note

A's first safe-commit call returned without committing, and the output was lost to a tail. That is unexpected spec-kitty behaviour. Mention it to the lead with what is known, even unreproduced.
