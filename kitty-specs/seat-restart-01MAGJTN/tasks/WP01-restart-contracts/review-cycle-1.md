---
affected_files: []
cycle_number: 1
mission_slug: seat-restart-01MAGJTN
reproduction_command:
reviewed_at: '2026-12-23T15:12:08Z'
reviewer_agent: claude
wp_id: WP01
---

# WP01 review round 1: changes requested (two wording fixes)

Reviewer: reviewer-renata on Claude Opus 5.5, 2026-12-23. Implementer: Fable 5.2. This is a same-vendor review, routed by the lead to conserve Codex. The verdict was otherwise APPROVE: there are no blockers, and every CD-1 to CD-7 surface, D121, the pins, the markers, the `session.stop` `release` member, `expected_conversation` and the new reasons were checked and are correct. The full review is at ~/agent-notes/agent-bus-go-p5/slice2/wp01-review-r1.md.

Fix these two, then re-pin and resubmit. No other changes.

## S1 (likely, SHOULD-FIX): the `recover` next step can't be expressed
The envelope fixes the message and `next_step.text` for every `unauthenticated` reply. That leaves one `next_step.command` for two commands that run on different machines.
Fix:
- Reword `docs/design/slice-4-contracts/surfaces.md` (about line 469) and the `revoked` case in `docs/design/slice-4-contracts/vectors/seat-entry.json` (about line 698).
- `next_step.command` becomes the operator's `agent-bus identity issue …` command, with the arguments the seat's machine and provider determine.
- The surfaces text says that the `identity register` step on that machine comes from that command's output.
- Re-pin anything that pins those files.

## S2 (plausible, SHOULD-FIX): the trigger for `entry-mode` `removed-unknown-history` is ambiguous
`seat-entry.json` (about line 260) doesn't name the exact server reply that leads to this case, and `surfaces.md` (about line 470) says every other refusal keeps its own next step.
Fix:
- Name the exact server reply (code, reason and seat state) that leads to `removed-unknown-history`. Take it from mission C's existing unknown-history refusal in `internal/cli/start_decision.go`.
- State explicitly that an in-window slot-taken `not_member` (reason `session_retired`, the `retired-resume-slot-taken` case) passes through unchanged with its own next step. B's in-window refusals are never remapped (plan AD-6, round-2 finding 3).

## Lead ruling to note (no WP01 change): `disposition` on OK replies
Lead ruling m-0ct43ayhorcqolm68cb4yyb640: `disposition` is emitted only on restart paths (resume, or fresh after a fresh decision), and a first-ever start stays as today. The optional OK `disposition` in WP01's schema is therefore correct and stays optional. If a WP01 doc line says "every OK reply", reword it to the ruling.

## Known pre-existing failures (not WP01)
With `-tags hostedintegration,contractclock`, two tests fail on base 0e6b638b too:
- the `internal/launcher` import cycle (agent-bus#348);
- `internal/api` `TestHostedRenewGate/stopped` (409), which lab-worker-e is filing.
