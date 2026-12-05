# Data model · Slice 4e.2a2

## Reservation record (store format 3, additive, D77)

| Field | Type | Written by | Rule |
|---|---|---|---|
| `hosted_create_claim` | optional string (sha256 hex) | membership, from a tagged `seat.report` before `Launch` | Set if empty, accepted if equal, otherwise `state_conflict`. Absent on legacy records, which reopen unchanged. |
| `predecessor_launch_id` | optional string | membership, on a hosted `start --resume` | The joined intent's `LaunchID`. Absent on new starts and legacy records. |

Untagged builds never write either field.

## Attach handle (in memory, tagged)

| State | Entered by | Redeemable | Leaves by |
|---|---|---|---|
| minted (new launch) | a1 mint | yes | redemption, expiry, release prune |
| unarmed (resume launch) | resume mint | **no** (`redeemAttach` refuses) | arm, abandon, join deadline |
| armed | tagged `seat.report` arm, after the own-run check passes | yes | redemption, expiry, release prune |
| abandoned | tagged `seat.report` abandon | no; the handle is deleted | — (seat becomes `uncertain`) |

Arm and abandon are each one-shot: the first of the two to commit wins, and the other refuses with `state_conflict`.

## Hosted seat outcomes

| Trigger | Evidence | Outcome |
|---|---|---|
| `session stop` or `seat status` reconcile | affirmative (C-005) | `releaseLaunch`, seat `vacant`, attach records pruned |
| `session stop` | none, but unbound and placeholder proof (never redeemed) | `releaseLaunch`, seat `vacant`, handle pruned |
| `session stop` or reconcile | anything else | seat `uncertain`, deliveries retained |
| resume pre-dispatch fence | held queued run | refuse `state_conflict` / `t3_paused_work`, zero turns |
| resume pre-dispatch fence | no positive terminal match, or other non-terminal run | refuse, zero turns |
| resume own-run check | unique run with the new message ID, `starting` or `running` | arm |
| resume own-run check | anything else | abandon: seat `uncertain`, nothing delivered |

## Journal

No schema change. A resume launch's journal copies the predecessor's `hosted_create` (D74) and journals its own `hosted_turn` (D76) before dispatch.

## Post-plan review round 1 (2026-12-05)

See plan.md "Post-plan review amendments (round 1)". In brief:
- The handle's `armed bool` is fail-closed: true only on a new-mode mint and after arm.
- An unarmed handle refuses with `busy` and `retry_after`, not `state_conflict` (R1-4).
- Arm and abandon check the launcher credential, the launch ID, the epoch, seat `starting`, `BoundSession == nil` and the placeholder proof (R1-3). Abandon decides from durable state.
- "Opened" (redeemed) is decided from the durable proof, never from the in-memory maps (R1-1).
- Hosted `absent` evidence is honoured only from the launcher credential (R1-6).
