---
affected_files: []
cycle_number: 3
mission_slug: seat-entry-point-01MACZKV
reproduction_command:
reviewed_at: '2026-12-22T16:48:13Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP05
---

# WP05 review round 3 — Codex gpt-6.2-astra (MEDIUM, budget ruling), 2026-12-22, read-only, 7f3aa613..7d4dc237 (round 3 built by Claude Fable 5.2)

VERDICT: CHANGES REQUIRED

**Item 2 remains a blocker.** Round 3 fixes the first durable write for new stops. A complete stop already persisted as `recorded` by round 2 still reaches the same recovery path that invoked local `--stop` once in the saved failing test. The server’s eventual `state_conflict` comes too late to protect the provider.

| Item | Status | Evidence |
|---|---|---|
| 1. Attended stop witness | **Pass** | The server requires the attended backend, reserving credential and matching proof. Launch ID and hold epoch gate the entire stop. The real-handler test rejects terminal proof, wrong proof, wrong launch and another operator, then verifies that the valid attended stop releases the seat. The two saved `fail-1*` runs show terminal proof and another operator’s proof each incorrectly receiving HTTP 200 before the fix. `internal/membership/seat_evidence.go:74`, `internal/api/seat_routes_test.go:197`, `:215`, `:224`, `:232`. |
| 2. Start recovery | **Partial · blocker** | New complete stops are first persisted as `pending_reconciliation`. The interruption test uses the options constructed by automatic start, binds a session after the attempt becomes durable, and retries through `session stop --attempt`. It checks zero local terminations and an intact reservation. `fail-2-recovery.txt` recorded one termination. This covers builder question **(c)** for newly written attempts. Existing attempts bypass the changed writer. `internal/cli/start_decision.go:183`, `internal/cli/seat_attempt.go:119`, `:135`, `:138`, `:315`, `internal/cli/start_decision_test.go:543`, `:553`. |
| 3. Original conversation identity | **Pass for the original invocation · retry follow-up** | The decision captures the conversation and any served retirement. The first reread rejects a changed conversation or a changed previously observed retirement. `fail-3-moved-conversation.txt` shows one unwanted configure before the fix. The regression requires zero configures and exactly one start. The in-window test also checks the original next-step command. For **(b)**, comparing the conversation alone is appropriate when the original read supplied no retirement. For **(d)**, the JSON option carries the identity through one invocation. It does not persist it with the attempt. `internal/cli/start_decision.go:218`, `:313`, `:337`, `:340`, `internal/cli/start_decision_test.go:163`, `:210`. |
| 4. Exact menu values | **Pass · no saved first-failure log** | I independently counted the relevant ignore pointers at both commits. Hosted went from 6 to 0 and seat acceptance from 12 to 0. All three hosted choices expect nulls. Each acceptance menu matches the ready seat against `launch.1.conv`, expects `idle`, and checks its vacant peer’s nulls. No `fail-4` artifact was supplied. `docs/design/slice-4-contracts/vectors/hosted.json:626`, `:650`, `:674`, `docs/design/slice-4-contracts/vectors/seat-acceptance.json:656`, `:698`, `:878`, `:989`. |
| 5. Configure checks joined history | **Pass** | Before saving a changed conversation, configure checks history across all sessions. Attended adoption also requires an eligible session in the requested project and role. `fail-5-configure-other-project.txt` shows the foreign claim incorrectly succeeded. The final test checks refusal for both terminal and attended claimants, absence of a stored claimant, and successful adoption in the original project. `internal/membership/seats.go:190`, `:206`, `:354`, `internal/membership/conversation_unique_test.go:114`, `:121`. |
| 6. Any live matching session refuses admission | **Pass · first-failure evidence qualified** | Admission checks every matching session for liveness. Display still selects the newest scoped session. The final test gives the newer gone row a retirement deadline, checks that it displays as `gone`, requires `session_live` for both modes, and verifies no reservation. `fail-6-older-live-masked.txt` shows the old path missed the live row and reached a missing-deadline error. It establishes the missed refusal, but it is not a run of the final corrected fixture. `internal/membership/seats.go:196`, `:207`, `internal/membership/seat_start.go:89`, `:95`, `internal/membership/conversation_unique_test.go:134`, `:141`, `:143`. |

**Findings and disposition**

- **High · blocker — recovery of a previously recorded stop.** At `7f3aa613`, complete absence evidence became durable as `recorded` before the second write changed the state to `pending_reconciliation`. At `7d4dc237`, loading an existing attempt skips preparation and hands the saved state directly to `sendStop`. The saved first failure demonstrates the consequence for that state and a late-bound provider. Fix the read path to recognize complete saved evidence and proceed directly to reconciliation without invoking local `--stop`. Add a regression that loads a round-2-format `recorded` attempt with complete evidence, binds a provider, and asserts zero terminations. `internal/cli/seat_attempt.go:305` at `7f3aa613`, `internal/cli/seat_attempt.go:119`, `:135`, `:138` at `7d4dc237`.
- **Medium · follow-up — same-key retry can lose the original decision.** A start supplied again with the same key plans against the current seat before loading its saved attempt. It checks the saved mode but carries the newly read conversation into refusal handling. If the retry returns the earlier conversation’s `session_retired` refusal, both rereads can agree on the replacement conversation. I verified the client path. Replay of that specific refusal was not established within the permitted files. Add a same-key test covering that condition. Persist the original identity or suppress automatic replacement when a recovered attempt lacks it. `internal/cli/seat_attempt.go:60`, `:90`, `:119`, `:144`, `:181`, `internal/cli/start_decision.go:265`, `:340`.
- **Low · known limit — credential renewal, question (a).** Renewal makes the launcher credential comparison fail, preserving a current lease. D110 records release through lease lapse. Retain that behavior and its documented recovery. `internal/membership/seat_evidence.go:74`, `docs/design/slice-1-contracts/freeze.md:353`.

**Verification.** I inspected the pinned round-3 diff, matched the saved failures to the final assertions, compared the vector JSON at both commits, and checked `git diff --check`. Round 3 adds 30 net non-test Go lines, consistent with the reported cumulative +456. Build, formatting, vet, platform checks, Go tests, hosted integration, hygiene, and unchanged gate failure IDs are the orchestrator’s results. I made no edits and recorded no workflow verdict.
## Lead ruling m-bukrjl1vv20fw94qvv3ldxq762 (choice C)
- Old-format attempt load path: no fix; D110 known limit (pre-release lane-build attempt files are not migrated).
- Same-key retry: fix (persist the decided conversation identity in the attempt; compare on retry; failing-first test for a replayed session_retired). Fable builds; reviewer-renata on Sonnet 5.5 confirms (budget fallback). Nothing new means approve by ruling; anything else becomes a follow-up issue.

## Gate baseline confirmation (orchestrator, 2026-12-22, lead request m-sio8mft8bazy21zw09t6wrk5vu)
Compared failed-step vector ids at 7d4dc237 (round 3) with the earliest saved runs, failure by failure:
- Slice 1, 61 failures: identical to the pre-mission baseline (wp02v/f1.txt) and to the first run (vg1.txt, 2026-12-21).
- Slice 4, 16 failures: identical to the first run (vg4.txt, 2026-12-21) and to the WP05 base 5f17c7a7. Passes rose from 75 to 78 (entry-format-six, entry-role-grant and entry-configure).
- Slice 5, 4 failures: identical to the first run (vg5.txt) and to 5f17c7a7.
- Slice 4a, 4 failures: identical to 5f17c7a7. No earlier 4a run was saved.
No new failures in any slice.
