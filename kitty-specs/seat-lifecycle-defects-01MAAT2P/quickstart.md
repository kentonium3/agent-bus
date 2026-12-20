# Quickstart: checking Seat lifecycle defects

Run on a host with Go 1.27.4. Each check names the requirement it proves. Automated checks are Go tests and contract vectors; the two marked **manual** need a real provider session.

## Automated

```sh
go test ./internal/governance/... ./internal/membership/... ./internal/messaging/... ./internal/roster/... ./internal/wake/... ./internal/install/... ./internal/cli/...
go test ./...   # full suite, including the contract vectors
```

| Check | Proves |
|-------|--------|
| Republish with only `expiry` changed: role digests equal, no `instruction_changed` delivered; republish with `instructions` changed: digests differ, one notice | FR-001, SC-001 |
| Program reconfigured with no directive change: program digest equal (ratchet) | FR-001 (program half) |
| Store with acknowledgements current under the old formula, then migrate: all still current; a stale one stays stale; running the migration twice changes nothing | FR-001, NFR-002 |
| Stale lead assigns to a stale worker: succeeds; first reproduce today's `acknowledgement_not_current` refusal on the base commit | FR-002 |
| Stale worker sends, replies, begins and finishes: all succeed with an `acknowledgement_stale` warning | FR-002, FR-004 |
| Program delivery addressed to a seat with a stale program acknowledgement: listed, readable, acknowledgeable | FR-003 |
| Program send by a stale seat: refused `acknowledgement_required` with `data.stale` naming that seat, role and `program:<P>` | FR-005 |
| Read by a current session: no warning (positive control for FR-004) | FR-004 |
| Fake bus returns `not_member` at attach start: one channel notification with code, message and next step; stderr carries all three; exit 2 | FR-006 |
| `launch print --resume` from an unrelated directory: prints the recorded workspace; with none recorded: `workspace_unknown`; with a deleted directory: `workspace_missing` | FR-007 |
| Fake bus forces 10 cycles of `session_expired` → rejoin with no answer: first reproduce >1 outstanding prompt on the base commit, then after the fix exactly 1 | FR-008, NFR-001 |
| Answer the single prompt: readiness fresh, no further prompt | FR-008a |
| Skill text contains `--relates-to` in its progress-on-assigned-work instruction for all three variants | FR-009 |

## Manual

1. **Attach refusal is visible (FR-006, SC-003).** In a scratch bus copy (never the live root), retire a test session, then start Claude with that conversation's wake config. Expected: a `<channel source="agent-bus">` message in the conversation with the refusal code and next step. Record the Claude Code version.
2. **Lid close (FR-008, SC-005), optional for this mission.** #233's 8-hour lid-close acceptance belongs to mission B. Run it here only if a MacBook seat is free.
