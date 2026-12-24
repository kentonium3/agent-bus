# Quickstart: prove the slice on a scratch bus

Run everything on a scratch root. Never use the live controller.

1. **Set up.** Configure a scratch root. Add `"signal_delivery": {"power": {}}` to its settings and start the controller. Create three projects: A with a lead and a worker, B with a lead and a worker, C with a worker only. Attach all five sessions.
2. **Issue.** `signal issue --name ups --type power --secret-out F`. Check that `signal status` shows the producer as valid.
3. **Harmless test.** `signal emit --type power --level clear --credential-file F` answers `unchanged`, and nobody is messaged. This is also a one-off setup check, never a scheduled one (corrected 2026-12-24: a scheduled `clear` during a real outage would tell everyone the power is back).
4. **Raise.** `signal emit --type power --level urgent --deadline-seconds 600 --credential-file F`.
   - Both leads and C's worker get a wake event that names `power urgent` and the deadline.
   - Acknowledge as A's lead only.
5. **Wait 120 seconds.** B's worker is told. A's worker isn't. `signal status` shows A `lead_directing`, B and C `seats_told`.
6. **Restart** the controller. The status is unchanged and nobody is messaged again.
7. **Clear.** Emit `clear`. After 120 seconds, both leads and the workers of B and C hear it. A's worker doesn't, because its lead stopped it; the message to A's lead asks it to tell its seats.
8. **Limits.** Try the credential on `message read` and `identity list`. Both are refused. Revoke it, emit again, and see `unauthenticated`.
9. **Other policy.** Set `urgent` to `{"deliver": "all"}`, restart, and raise again. All five hear at once.
