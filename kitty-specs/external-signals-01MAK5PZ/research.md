# Research: External signals

Read against `main` at d72f2455 on 2026-12-24. Everything here comes from reading code and contracts; nothing was run. The background design note was critiqued by Claude Sonnet 5.6 (paula-patterns) before this mission.

## R-01 Where the logic lives

- **Decision:** `internal/manager`, in one new file, with one new additive record family.
- **Rationale:** manager already owns the sweeper, the alert path and the lead and member lookups (`manager/ladder.go:84`, `manager/publish.go`). Server components may not import each other, so a new package would need its own bucket owner, sweeper source and import-gate entries.
- **Rejected:** a new `internal/signals` package. It would add four gate changes and gain no isolation.

## R-02 No retry receipts for a report

- **Decision:** `signal.emit` is an unkeyed write. Its identity is (type, level, observed_at). A repeat answers `unchanged`; an older report is refused.
- **Rationale:** the pipeline supports it (`api/pipeline.go:246,458`; precedents `membership/remove.go:46`, `status/wake.go:24`). Reporting a level is idempotent by nature, so this meets charter P5. It avoids a new retry scope, receipts that nothing would ever delete (`status/retention.go:133-148`), and attempt files in the hook's account.
- **Rejected:** an `Idempotency-Key`. It would also not stop a late `urgent` from landing after a newer `clear`.

## R-03 Clock and order

- **Decision:** the CLI stamps `observed_at` once and keeps it through its retries. The server refuses a report more than 120 seconds old, more than 60 seconds ahead of its clock, or older than the newest one applied. It ignores a stored `observed_at` that is later than its own clock.
- **Rationale:** both clocks are the same host's. The last rule covers a clock that moved backwards after a reboot, which would otherwise block a `clear`.

## R-04 Same host only

- **Decision:** an operation can be marked local-only. The pipeline compares the peer's address with loopback and with the connection's own local address, before the lockout and credential checks. Anything else is `forbidden` with reason `not_local`.
- **Rationale:** the controller may listen on a private address (`api/run.go:126-131`), so a local caller's source is normally that address and not loopback. Checking first keeps remote callers out of the lockout counters.
- **Checked:** the live controller listens directly on its private address, with no proxy in front.
- **Limit:** behind a passthrough on the same host, every caller looks local. The credential is then the only control. The guide says so.

## R-05 Producer credential

- **Decision:** a fourth kind, `producer`, in `identity/credentials`, with `capabilities: ["signal:power"]` and no expiry. Issued with the existing client-generated secret flow (`cli/secrets.go:189-199,573-600`).
- **Rationale:** restore already revokes everything in that family and raises the epoch (`identity/reset.go:18-77`, `identity/issuer.go:56-65`). A new family would miss that.
- **Must add:** a `producer` lockout class. The default is `agent` (`identity/lockout.go:17-25`), so a broken hook would lock out agents on that host.
- **Rejected:** stretching `identity issue`, which makes registration keys that live at most 30 days and create agents.

## R-06 Message shape

- **Decision:** kind `alert`, sender component `manager`, rule `external_signal`, and an optional `signal` object. No new message kind, sender component or refusal code.
- **Rationale:** every reader already handles alerts. Existing codes cover each refusal: `forbidden`, `not_found`, `state_conflict` and `request_invalid`, told apart by `data.reason`. A new code would touch about eight pinned files.

## R-07 Acknowledgement means "I'm directing my seats"

- **Decision:** when the lead step ends, the bus reads the lead's delivery once. If it is `acknowledged` and that lead is still live, the seats aren't told. Nothing hooks into `message ack`.
- **Limit:** a lead that acknowledges by habit and does nothing isn't caught. The message text and the skill both say what acknowledging means. This is the main cost of the policy. Kent accepted it on 2026-12-24.

## R-08 Surfaces

- **Decision:** all four commands (`signal issue`, `signal revoke`, `signal emit`, `signal status`) are class admin. The settings group is `signal_delivery`, with `lead_step_seconds`.
- **Rationale:** default help lists everyday and operator commands (`cli/help.go:12-28`), so an operator class would break NFR-005. The surface scan matches setting names as whole words (`wake/surface_test.go:175-198`), so a group called `signals` could clash with the skill's own guidance.
- **Must change:** `SurfaceCommands()` treats any bearer other than none or operator as callable by sessions (`cli/commands.go:183-188`).

## R-09 Store format

- **Decision:** one format step, 8 or 9. It widens the credential kind and the alert shape, and rewrites no rows. The family is additive.
- **Rationale:** any change to a strict stored record bumps the format (slice-6 `surfaces.md`, ARCH-12). Without it, an older binary would report `record_corrupt` instead of `migration_required`.
- **Order:** steps must be adjacent and the chain must end at the binary's format (`storage/migrate/step.go:43,69-79`), so 9 can't build before 8 exists. Lead ruling, 2026-12-24: whichever of #338 and this mission merges first takes 8, the other 9. The step is written so that only the number and its test pins change.
- **Fixture:** a committed store written by the last build of the previous format, as format 7 did (`migrate/testdata/format6`).

## R-10 Prompt wake

- **Decision:** no change to polling. A commit releases waiting reads (`api/longpoll.go:39-62`), and PR #364 fixed the delay for busy seats. The listener must keep the signal from its inbox read, which drops alert details today (`wake/poller.go:188`), and name the type, level and deadline in the event.
- **Measured for PR #364:** at most 7 ms on a scratch bus, for ordinary messages.

## Post-plan review

**2026-12-24, Codex gpt-6.1-sol, high effort, read-only:** sound with changes. The plan was written by Claude Opus 5.6. One round.

| Finding | Outcome |
|---|---|
| Start-up can send an `urgent` whose deadline has passed | Fixed: nobody is newly told after the deadline. Not adopted: replacing a settling `clear` with `unknown`, which would discard the newer report |
| The duplicate rule forbids a needed repeat after a lower level was sent | Fixed in the invariant and the plan |
| A lead that arrives after expiry hears nothing | Fixed: `unknown` counts as an open episode |
| `clear` after expiry was both immediate and settling | Fixed: it settles |
| macOS secret files aren't checked for extended access lists | True, and it applies to every bus secret, so it is outside this mission. NFR-004 no longer claims more than the shared check does. Reported to the lead |
| "Every other route" ignored the public health routes | Wording fixed |
| The wake change is more than text | Wording fixed; the size estimate already allowed for it |
| One reconcile function | Adopted |

Found by the author while applying these: an `urgent` could reach seats at the end of the lead step while a `clear` was already settling. Settling now holds the lead step.

## Dependencies

None added, so there is no supply-chain decision to record.
