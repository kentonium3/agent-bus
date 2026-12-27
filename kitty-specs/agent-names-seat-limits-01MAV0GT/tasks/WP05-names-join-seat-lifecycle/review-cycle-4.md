---
affected_files: []
cycle_number: 4
mission_slug: agent-names-seat-limits-01MAV0GT
reproduction_command:
reviewed_at: '2026-12-27T13:18:43Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP05
---

# WP05 reopened: S3 join seats break Mission C attended adoption (2026-12-27)

Found by G3 on CI (draft agent-bus#441), in slice-4 vector `entry-live-new` (seat-entry.json, vector 20), step 0: POST /v1/seat/configure expected 200 and got 409 state_conflict. `entry-live-adoption` has the identical step 0, though it isn't in the CI set.

**Cause:** internal/membership/seats.go:215, `conversationUnowned`, refuses a conversation that any non-retired seat records. Every join now mints a join seat that records its conversation. So the attended adoption path at seats.go:358-367 ("a conversation that has joined anywhere is taken only by attended adoption") is refused for every conversation joined after S3. That is normal operation.

**Lead ruling** (m-3ypuseukfz2y2x9dgvt562zvg8), option (b). Conditions:
1. `conversationUnowned` ignores ONLY the conversation's OWN join seat, and ONLY for attended adoption: the configure path where the conversation has joined, the seat is eligible and the backend is attended. Every other caller and case refuses as before.
2. Tests:
   - A Go test adopts a named live conversation: configure returns 200, then start refuses with session_live.
   - Another conversation's join seat still refuses the configure.
   - The existing takeover test (TestJoinSeatIsNeverAnotherConversations) stays green.
3. Test the adopted launch. After the joined session ends, a start of the adopted seat binds the adopted seat, and the old join seat cannot be rebound, whether through ownJoinSeat, the continuity rebind or the mint. The old join seat ends retired or vacant as WP05 already defines, never bound to the new session.
4. Commitments owned by the old join seat must still alert the lead (owner_unreachable) and stay withdrawable after adoption. Check this against wp05/seat-commitment-retire.md. If they would go silent, STOP and report; do not design around it.
5. The frozen vectors stay unamended. `entry-live-new` and `entry-live-adoption` must pass on the real binary.
6. Expected cost is about +5 lines in membership. Raise the cap only by the measured delta, with the reason.

The docs and plan sentences (an adopted agent is then known by the seat's name, not its join name) are handled outside WP05.
