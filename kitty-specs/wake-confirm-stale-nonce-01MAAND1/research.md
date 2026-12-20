# Research: Stale wake confirmations no longer loop

## R-1 Where the loop comes from

- **Decision**: the re-prompt is the `found` term in `live()`'s `check` condition `initial || found || expired` (`internal/wake/supervisor.go`). Any compared answer that does not confirm reaches `challenge()`, which mints a new handle and sends a new prompt. After confirmation the handle is empty, so every later answer also stops readiness and re-prompts.
- **Rationale**: read from source at origin/main 2fa2914b, and confirmed by the 2026-12-20 recurrence (agent-bus#192 comments): Mac seats with no launch binding, so no expiry, received 16 and 37 prompts; each in-order answer produced exactly one new prompt.
- **Alternatives considered**: none needed for diagnosis.

## R-2 Discard versus accept-recent-handles

- **Decision**: discard a non-matching answer (no prompt, no readiness, file removed) and keep only the newest handle valid.
- **Rationale**: one valid handle keeps the frozen invariant "only equality with the outstanding handle confirms" and adds no state. The lead accepted it on 2026-12-20.
- **Alternatives considered**: (a) accept any of the last k handles: more state, widens what confirms, and still re-prompts on older answers; (b) widen the 30 s launch-bound expiry: does not affect seats with no launch binding, which is where the loop was seen; (c) make `attach --channel-nonce` report staleness: needs listener-to-CLI signalling and changes the frozen CLI contract, so it is a follow-up (C-001).

## R-3 Security of not rotating on a wrong answer

- **Decision**: not rotating weakens nothing that the threat model protects. This is for the post-plan security review to confirm.
- **Rationale** (corrected after the post-plan Codex review): handles come from `cli.GenerateSecret`, about 256 bits of randomness (it rejects encodings that begin with `-`, so not exactly 2^256 values), so a blind match is negligible. A wrong answer grants no authority and gives no feedback signal, and comparisons are paced at one per check tick. Every new listener generates its own handle. The trust boundary is the OS account (R-01, R-24, K-16); it establishes shared account authority, not a guarantee that every pipe or transcript is readable. Keeping the issued handle after a wrong answer deliberately keeps the outstanding prompt redeemable until confirmation or listener exit. What still holds: a non-matching answer never confirms (R-21, R-28, vector `attach-wrong-nonce`); each listener process confirms only itself; a new listener always starts unconfirmed and prompts.
- **What changes for a confirmed listener**: before, any later answer (including a replay of the consumed handle) withdrew readiness and re-prompted. After, it is ignored. A replay can no longer force a confirmed seat back into the prompt cycle, which removes a same-UID nuisance rather than adding one. A replayed consumed handle still never confirms a different listener, because each listener's handle lives only in its own memory.
- **Alternatives considered**: rotate on mismatch only before confirmation: keeps the loop, rejected.

## R-4 Tests that pin the old rule

- **Decision**: rewrite three tests; add two.
- **Rationale**: a scratch probe on 2026-12-20 (fix applied to an archive of 2fa2914b) ran `go test ./internal/wake/`:
  - `TestWrongNonce`: fails waiting for the second prompt (old rule).
  - `TestLiveWorkersWhileReadIsHeld`: hangs the package until the 600 s timeout, because its `awaitEvent` fatal inside the helper leaves cleanup blocked. The rewrite must use bounded quiet windows.
  - `TestLaunchReadinessKeepsChallengePrivate`: the final step expects a new prompt after re-echoing the consumed handle and instead sees the next readiness report (FR-003 behaviour).
  - `TestAcknowledgeNonce` (all three modes) passes unchanged: a wrong acknowledgement nonce reaches `live()`'s initial check, which still prompts. It is the owning test for the acknowledgement start path (S3) and must stay unchanged.
  - Post-plan review (paula-patterns brief) found no other pin of "mismatch, then new prompt" in `internal/api`, `internal/contracttest` or other slices' docs.
  - Every other test in the package passes.
- **Alternatives considered**: none.

## R-5 Contract and gates

- **Decision**: amend surfaces.md step 3, add freeze.md D93, regenerate the freeze-row pin; leave vectors alone.
- **Rationale**: the vector `attach-wrong-nonce` asserts only no readiness after a wrong acknowledgement nonce (its steps 6 to 10), so it passes under both rules. Precedent for a frozen-prose correction with a D row: D88 (agent-bus#179) and D90 (agent-bus#176).
- **Alternatives considered**: a new vector for the backlog case: the vector harness has no step that writes successive confirmation answers into a live attach; Go tests cover it (see the freeze.md harness-limits note on live-session confirmation vectors).

## R-6 Supply chain

No dependency is added, upgraded or removed, so DIRECTIVE_051 controls do not apply.
