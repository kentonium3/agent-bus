# Research: Admin settings file and admin role

Date: 2026-12-21. Code read at `921e81dd`; design at `080b8822`. Four read-only research agents (Claude Opus 5.6) mapped timers, limits and digests, migration and restore, and commands and contract gates. Items marked **checked** were re-read in the code by the orchestrator. The rest are agent findings that the work packages must confirm. No tests were run.

## R-01 One place supplies timers (agent finding)
- **Finding:** governance `Current`, `Expiry` and `EffectivePolicy` all go through `currentPolicy` (`internal/governance/policies.go:25`). `api.wire` builds the one governance service behind every consumer (`internal/api/wire.go:41`).
- **Decision:** inject one immutable settings value into governance there. `Run` requires the file; `Reset` and tests may pass none, which resolves to the built-ins. Values resolve per lookup, so a project created after start gets the defaults without a restart.
- **Trap:** the effective digest hashes the role entry. Limit and capacity must be overlaid after hashing, or an admin edit would make acknowledgements stale.
- **Import rule:** `internal/adminsettings` imports only `contract`, `core` and `platform`. Extraction lives in `internal/storage/migrate`, which already imports the owner packages.

## R-02 Slots and lowered limits (checked)
- **Finding:** `seatSlot` subtracts one holder and still requires `count < limit` (`internal/membership/seat_start.go:160-178`). Two holders under a limit of 1 are both refused.
- **Decision:** skip the comparison only when the session currently occupies a slot. Every other admission adds occupancy, including mission B's resume of a rule-retired session, which has released its slot.
- **Agent finding:** the adding paths are `joinRoleOpen`, the menu, `session.offer`, both mint branches and a new seat reservation. Several refuse with a bare `state_conflict`; FR-015 applies to each.

## R-03 Leases (checked)
- **Finding:** `renew` writes the new deadline with no guard (`internal/membership/renew.go`). Hosted renewal and the restart floor do guard (`hosted_renew.go`, `floor.go`).
- **Finding:** `replayCurrentExpiry` returns current timers without renewing (`internal/membership/sessions.go`). With lengthened timers, a replay leaves a long heartbeat against a short deadline.
- **Decision (lead, m-awc1jmzlhg0wshr7m8aysqhl03):** no `presented_lease_seconds`. The guard covers every renewal path, verified replays renew, and the restart floor grants at least 90 seconds. The acknowledgement response is unchanged.
- **Checked:** the wake listener refreshes when it adopts a session, and takes its timers from that reply (`internal/wake/supervisor.go`).

## R-04 Digests and acknowledgements (checked unless noted)
- **Finding:** exceptions and programs enter a digest only when the version is exactly 2 (`internal/governance/digest.go`). A stored version 3 passed through would drop live exceptions.
- **Decision:** map the digest's version explicitly to 1 or 2, as the design's semantic rule intends.
- **Finding:** live exceptions depend on time (`internal/governance/exceptions.go`), so one session can have several valid digests over time.
- **Decision:** the remap computes old and new digests at the cutover and at each exception's expiry, and maps `digest` and, where present, `notified_digest`.
- **Finding:** base-scoped `allow` exceptions apply only when the policy's generation is above the last restore's. `step4.go` writes validated bytes directly to preserve it.
- **Decision:** this step does the same for every converted record.
- **Agent finding:** `governance/roles` also stores limit and capacity, and the design omits it. It is converted too.

## R-05 Pending joins (checked)
- **Finding:** a join read presents again when the stored digest differs from the current one (`internal/membership/join.go`). An acknowledgement carrying the stored digest is answered with the read command when the policy has changed (`acknowledge.go`).
- **Decision (lead, same message):** leave these records untouched.

## R-06 Migration (checked)
- **Finding:** a step's `Apply` gets only the transaction, and any refusal inside a step except `record_corrupt` becomes `state_conflict` (`internal/storage/migrate/migrate.go`).
- **Decision (revised after review N4):** publish once from the format 6 view, under the root lock, immediately before the transform, and let catalogued refusals through. The journal's `admin_settings_sha256` is optional, because all formats share its shape (agent finding).
- **Agent finding:** `install apply` hides the child's output, so its report must carry the refusal.

## R-07 Restore (checked)
- **Finding:** restore replaces `store.db`, then the operator bearer (`internal/install/restore.go`). There is no protocol for a second file.
- **Decision (revised after review B4):** a durable `restore.pending.json` record binds the source, originals, backups and staged files, and a rerun resumes it. While it exists, start, `settings init` and `migrate` refuse and name the restore command.
- **Agent finding:** the confirmation for a pre-cutover snapshot must bind the source snapshot's hash, because converted bytes differ on each run.

## R-08 Start, configure and restart (checked unless noted)
- **Finding:** `--restart` stops the unit before anything reads settings (`internal/install/controller_service.go`). **Decision:** validate first.
- **Agent finding:** `configure` writes `endpoint.json` last as the completion marker. **Decision:** settings are written before it.
- **Agent finding:** `systemd` stops retrying only on exit 2, and Windows captures no refusal text. **Decision:** the start refusals exit 2 and are also logged to the service log.

## R-09 Commands and surfaces
- **Checked:** the operation pattern allows no hyphen, so the converter is `governance.convert`. Only `agent-bus --help` exists, so admin help is `agent-bus --help admin`.
- **Agent finding:** there are 74 registered commands. 20 are proposed as admin, 15 as operator and 39 as everyday.
- **Agent finding:** every MCP output schema embeds the whole catalogue text, so new catalogue text must not name an admin command or setting. The command is supplied at runtime.
- **Decision:** the surface test matches full admin command paths and exact setting names. Bare words such as "limit" aren't setting names, so `--limit` and "limit 1" pass with no exemption list.
- **Checked:** `internal/api/longpoll.go` offers `agent-bus controller configure` as the next step of an operator's `seat.start`. It is operator-facing and stays.

## R-10 Contracts and tests (agent findings)
- 84 vectors or fixtures publish timers and role limits, and 111 expect timers in responses.
- **Decision:** the runner writes the settings file in `startServerLocked`, from a value that defaults to the base timer set. That adds no steps, so pinned step counts hold. Old binaries get no file.
- `role_entry` is shared by exports and session views, so it is split.
- Pins, counts and size budgets are shared by most work packages. One package owns their regeneration.
- The slice-1 vector gate takes about 30 minutes in CI. Locally it can run as parallel id lists, with one full run for the zero-gap check.

## R-11 Sibling missions
- **Mission B:** format 5. Away sessions count as holders. Its constants file becomes `membership/windows.go`.
- **Mission C (checked):** format 6. It adds a repo list to export version 2 and to the approval digest, but to no acknowledgement digest. Version 3 and the converter must carry it.
- **D6 foundations:** the join menu's limit logic moves into one function, with text that already calls the limit an admin setting.
- **Slot of a rule-retired session:** mission B's spec A-2 and data model say it is released. The lead recalled "retirement releases nothing" and was sent both citations. The plan follows mission B's occupancy count either way.
- **Checked:** D109 is the only row above D105 on a remote branch today. D112 stays as assigned.

## R-12 Post-plan review, round 1
Codex `gpt-6.2-astra`, xhigh, read-only, 2026-12-21, on `312ca7a9`. Author: Claude Opus 5.6. Verdict: REJECT.

**The four round-3 fixes:** 1 sound, with N1. 2 correct for the source snapshot. 3 holds for attended listeners; the stated gap was incomplete. 4 correct, but occupancy was incomplete (B3).

| Finding | Disposition |
|---|---|
| B1 A slow ordinary client lapses repeatedly after a lowered lease | Accepted gap by the lead, with a narrower FR-012 and a `short_lease` warning |
| B2 A replay could renew a later incarnation | Accepted. AD-4 verifies binding and incarnation; D81 kept |
| B3 An ordinary join can take a reserved slot | Accepted. AD-2 uses one occupancy calculation. The hole exists today |
| B4 The marker can't identify its restore | Accepted. AD-7 uses a durable record and resumes |
| B5 A pre-cutover or absent live store loses epoch or join intents | Accepted in AD-7 |
| B6 A stale program acknowledgement could become current | Accepted. AD-8 tags the digest input. Checked in `governance/programs.go` |
| B7 The renamed file could be overwritten | Accepted. AD-3 is create-only |
| N1 Usable commands on digest mismatch | Folded into AD-9 |
| N2 Hosted attach ignores the timers it is given | Folded into AD-5. The CLI-only and first-tick cases stay accepted |
| N3 Extract before floors; keep the unscoped default | Folded into AD-3 |
| N4 No general publish hook | Folded into AD-8 |
| N5 Preflight every stop path; log before refusing | Folded into AD-10 |
| N6 Correct plan and status commands | Folded into AD-11 |
| N7 Scan every everyday command's options | Folded into AD-12 |
| N8 Seed settings once per scratch root | Folded into AD-13 |

## R-13 Post-plan review, round 2
Codex `gpt-6.2-astra`, xhigh, read-only, 2026-12-21, on `0abf75bf`, fixes only. Verdict: REJECT, 2 blockers. Resolved: B5, B6, B7, N4, N5, N8. Partly: B1, B2, B3, B4, N1, N2, N3, N6, N7.

| Finding | Disposition |
|---|---|
| **Blocker, B3:** a launch that never binds keeps its reservation, so counting it everywhere blocks the role for good | Fixed in AD-2: the claim expires at the launch deadline, and the evidence stays |
| **Blocker, B4:** crash cases while writing or clearing the record, a damaged stage with no way out, and which refusal comes first | Fixed in AD-7 and AD-10 |
| B1 and N2: the accepted gaps were understated | Text corrected in AD-4, AD-5 and spec A-3 |
| B2: a saved result must still show current timers (D103) | Fixed in AD-4 |
| N1: hosted attach drops the recovery data | Fixed in AD-9 |
| N3, N6, N7 | Folded into AD-1, quickstart and surfaces, and AD-12 |
| Compact and the shared encoder | Folded into AD-7 and AD-6 |

The lead accepted these fixes on 2026-12-21 without a third round. They have had no independent review yet: the Codex reviews of the AD-2 and AD-7 work packages check them first.
