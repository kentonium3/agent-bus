---
affected_files: []
cycle_number: 1
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-23T08:09:30Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP12
---

# WP12 review, round 1: changes requested

Reviewer: Codex gpt-6.2-astra, medium effort, on f97293c0 (implementer Claude Fable 5.2). REJECT, three findings.

## Fix
**F1. A re-read can replace a credential.** `internal/membership/seat_join.go:173`. A resume launch that needs approval is redeemed and leaves a pending intent. After the operator approves it, the re-read goes on into `rejoin`, which binds the seat and rotates the session credential (`join.go:605`).
**F2. A re-read can be refused `role_full`.** `seat_join.go:146`. The launch is redeemed, its instructions change, its reservation passes the deadline and another join fills the role. The re-read then meets the occupancy comparison, which is for redemption and mint only.
Smallest fix for both: once the proof, principal, base, bearer, conversation and intent are verified (and, for a resume, the resume principal), a re-read returns `pendingJoinResult` for that same intent, before the comparison, `redeemHostedAttach` and `rejoin`. It must not bind, rotate, reserve or create anything. The mint still compares when the replacement is acknowledged.
**F3 (from check 4). A pending resume attach can't re-read.** `internal/cli/hosted_attach_integration.go:168` hardcodes `firstAttachJoin`, which refuses a saved session locally. Keep the original `mode`.
Also from F2: when the re-read is refused, keep its seat-status command (`:169`), as is done for the acknowledgement.

## The lead's rulings (m-0bhvcommrw2ktjkvynbqqfed2w, 2026-12-23), to do now
1. A joined session's stale-digest refusal (`standing.go`) names `agent-bus governance inspect --conversation <C>`, with `--scope program:<P>` for a program scope, and never a digest: "An agent must never be handed a digest for instructions it hasn't read." Use the existing inspect-command helper if there is one. D112 records it as a correction to AD-9's "current acknowledgement command", citing the ruling.
2. Only the expected command changes in `TestAcknowledgeGuards/digest`, `TestMintAcknowledgesEffectivePolicy` and vector `join-approval-gate` step 4 (the join read), and in `TestMarkStaleAndAcknowledge` (the inspect command).
3. Slice-1 surfaces.md: mint guard 2 and the joined-session acknowledgement name these commands: pending join, the join read; joined session, inspect; a conversation started by a seat launch, `agent-bus seat status --seat <S>`, because no command carries a launch proof. Also state that a redeemed hosted launch may join again with its proof and `from_intent`: it can only read the same pending intent, can't create or widen one, and a proof alone is still refused. Put the clause where the attach handle or launch join is described. List it all in D112 only, and re-pin.
   "Add a test for 'proof alone refused' if one doesn't exist": it exists (`hosted_attach_integration_test.go`, `withoutHandle`). Check that it covers a redeemed launch.

## Not fixed here
**The printed join command omits `--workspace-ref`** (`choices.go:81`). slice-1 surfaces.md fixes that command's form, and every join command has had it since 2026-11-30. Proposed to the lead as a known limit.
