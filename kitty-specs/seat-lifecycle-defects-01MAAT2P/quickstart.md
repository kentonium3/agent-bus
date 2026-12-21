# Quickstart: checking Seat lifecycle defects

Run on a host with Go 1.27.4. Each check names the requirement it proves. "Reproduce first" means the test is written and seen failing on the base commit (`1e2e6f27`) before the fix. The two **manual** checks need a real provider session. Revised after post-plan review round 1.

## Automated

```sh
go test ./internal/governance/... ./internal/membership/... ./internal/storage/... ./internal/messaging/... ./internal/roster/... ./internal/cli/... ./internal/wake/... ./internal/install/...
go test ./...   # full suite, including the contract vectors
```

| Check | Proves |
|-------|--------|
| Republish with only `expiry` changed: role digests equal, no `instruction_changed`; with `instructions` changed: digests differ, one notice (reproduce first) | FR-001, SC-001 |
| Program reconfigured with no directive change: digest equal (ratchet) | FR-001 (program half) |
| Format 3 store migrated to 4, then strict reopen, roster, snapshot/restore and acknowledge: project acknowledgements read stale with valid digests, program ones unchanged; re-run changes nothing; a corrupt record fails with `record_corrupt` | FR-001 (K-2) |
| Timer-only publish, then a heartbeat: the supervisor runs at the new heartbeat cadence and readiness stays fresh, with no acknowledgement; same after a continuity rejoin (reproduce first: old cadence kept) | FR-001 (K-13) |
| Continuity rejoin with a stale acknowledgement: the acknowledgement stays stale (not written current) | FR-004 |
| A current participant replies to an author whose program acknowledgement went stale: succeeds | FR-003 |
| `session status` for a stale session lists `stale_acknowledgements` with one inspect command per scope; the wake notification carries the same lines | FR-004 |
| Stale lead assigns to a stale worker: succeeds (reproduce first: `acknowledgement_not_current`) | FR-002 |
| Stale worker sends, replies, begins, finishes and defers: all succeed, and a paired authenticated read carries `acknowledgement_stale` (reproduce first: `acknowledgement_required`; clarified 2026-12-20, analyze I2) | FR-002, FR-004 |
| Project message to a stale seat appears in its inbox (ratchet; already true) | FR-003 (project half) |
| Program message sent **after** the recipient's program acknowledgement went stale, by direct, qualified-role and broadcast addressing: delivered, listed, readable and acknowledgeable (reproduce first: `recipient_unknown` or omitted) | FR-003 (program half) |
| Program directive change while the seat is stale in both scopes: the change notice is delivered (reproduce first) | FR-003, FR-004 |
| Continuity rejoin with a stale project acknowledgement: resumes without acknowledgement wait (reproduce first) | FR-002, FR-004 |
| Read by a current session: no warning (positive control) | FR-004 |
| `attach` with a stale session: the wake notification carries the reminder | FR-004 |
| Program send by a stale participant: `acknowledgement_required` naming that session, role and `program:<P>`; reply by a stale caller to an accessible parent: same refusal, not `reply_target_invalid` | FR-005 *(Superseded 2026-12-20, FR-005 amendment in spec.md: the stale party goes only in `data.stale`; the catalogue message is fixed text.)* |
| Fake bus returns `not_member` at attach start: one final channel notification with code, message and next step; stderr carries all three; exit 2 | FR-006 |
| `launch print --resume` from an unrelated directory: seat workspace printed; explicit mismatch → `workspace_mismatch`; no seat and no record → `workspace_unknown`; deleted path → `workspace_missing`; bus unreachable → recorded path with `workspace_unverified` | FR-007 |
| Attended seat, 10 cycles of `session_expired` → rejoin with no answer: exactly 1 outstanding prompt (reproduce first: >1) | FR-008, NFR-001 |
| Seated (launch-bound) session, unanswered past 3 launch deadlines and 2 rejoins: exactly 1 prompt (reproduce first: >1); then answer → readiness accepted by the server-enforced check with the current challenge; late answers change nothing | FR-008, FR-008a |
| Skill text: `--relates-to` in the progress-on-assigned-work instruction of all three variants | FR-009 |

**Amended 2026-12-20 (lead ruling m-260g0loit6brcmb0iiaslj71ih):** `workspace_mismatch` is dropped from this mission. Attended seats have `seat: null` until mission C creates seats, so the check could never fire, and mission C enforces it (agent-bus#238). An explicit `--workspace` is used as given. With the bus unreachable it carries no warning: `workspace_unverified` applies only to the fallback to the recorded workspace.

## Manual

1. **Attach refusal is visible (FR-006, SC-003).** On a scratch bus copy (never the live root), retire a test session, then start Claude with that conversation's wake config. Expected: a `<channel source="agent-bus">` message with the refusal code and next step. Record the Claude Code version.
2. **Lid close (FR-008, SC-005), optional.** #233's 8-hour lid-close acceptance belongs to mission B. Run it here only if a MacBook seat is free.
