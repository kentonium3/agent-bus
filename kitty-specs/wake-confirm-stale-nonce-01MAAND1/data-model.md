# Data Model: Stale wake confirmations no longer loop

No persistent data changes. The model below is the listener's in-memory confirmation state for one `live()` run.

## Entities

- **Handle** (`channelConfirmation.handle`): 32 random bytes, base64url. Held only in the listener's memory. Empty once confirmed.
- **Launch challenge** (`channelConfirmation.challenge`): present only for launch-bound sessions; obtained with the handle; secret.
- **Deadline** (`supervisor.nonceDeadline`): set when a prompt is sent; enforced only for launch-bound sessions.
- **Answer** (candidate file `channel/<C>.nonce`): written by `attach --channel-nonce` or by `governance acknowledge`; removed on every read.

## States and transitions

| From | Event | Condition | To | Effect |
|---|---|---|---|---|
| Start | first check | the listener accepts its own outstanding enrollment answer (acknowledgement path) | Confirmed | readiness starts |
| Start | first check | otherwise, including every seated launch | Awaiting(H) | prompt H sent |
| Awaiting(H) | answer A | A == H, not expired, challenge held if launch-bound | Confirmed | readiness starts; handle cleared |
| Awaiting(H) | answer A | A != H, not expired | Awaiting(H) | answer removed; **no prompt** (changed) |
| Awaiting(H) | tick | launch-bound and deadline passed | Awaiting(H') | prompt H' sent (unchanged) |
| Confirmed | answer A | any | Confirmed | answer removed; **readiness continues, no prompt** (changed) |
| any | listener exits | stdin closed, session ended, refusal | — | the next listener starts from Start |

## Invariants

- Only an answer equal to the current handle confirms (R-21, R-28).
- A confirmation exists only in the listener that compared it.
- Every compared answer is removed.
- `check` runs on the `live()` select loop only, so comparisons and `challenge()` never run concurrently.
