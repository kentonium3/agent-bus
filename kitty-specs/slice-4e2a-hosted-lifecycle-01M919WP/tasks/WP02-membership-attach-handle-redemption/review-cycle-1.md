---
affected_files: []
cycle_number: 1
mission_slug: slice-4e2a-hosted-lifecycle-01M919WP
reproduction_command:
reviewed_at: '2026-12-05T02:35:13Z'
reviewer_agent: claude:claude-sonnet-5-5:reviewer-renata
wp_id: WP02
---

# WP02 review round 1 (Claude Sonnet 5.5, 2026-12-05): changes requested, lean cleanup only

The verdict on correctness and security is APPROVE. Single use, no durable storage and untagged inertness all hold. The lead (ruling 2026-12-05 02:34Z) ordered one cleanup pass:

1. Remove `attachOwner *Service` from `seatLaunch` and the `attachKey` struct. Key the in-memory handle table by launch ID (per Service if the tests need it), and record redeemed launches as a set of redeemed proof digests that `hostedAttachOpened` checks against `launch.Proof`. Drop the assignments in `seat()` and `scanSeats`.
2. Simplify the `isJoin`/`field` juggling in `hostedAttachOp`.
3. Replace the `redeemed` bool and its write-back in `OnCommitted` with deleting the consumed handle entry plus the redeemed-digest set. This also prunes consumed handles.
4. In the new Project hook, use the `, ok` form for `result.Data.(json.RawMessage)` and refuse on mismatch, rather than an unchecked assertion.

Lower the membership cap in `internal/buildgate/gates_test.go` to the new measured delta in the same commit. Behaviour and tests stay the same otherwise.
