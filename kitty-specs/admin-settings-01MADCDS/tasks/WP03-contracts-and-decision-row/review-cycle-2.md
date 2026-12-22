---
affected_files: []
cycle_number: 2
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T09:16:35Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

# WP03 round 2: changes requested

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-22, on b84d2713. Implementer: Claude Fable 5.2. Round 1 items 1, 3, 4, 5 and 7 are resolved. The round cap is reached; the lead ruled (bus m-apvsetf8djtdj0h2nn2mkjcf3b): fix these five only, then one narrow check of just these five.

1. **Restart in a live-session vector.** Applying a vector's settings by stop, write and start gives live sessions the lease grace of AD-4, so `lead-absent` would fail against a correct build. Apply that vector's settings before the first start, and let its shared presentation assertions use the effective values. Keep sessions uninterrupted in every vector that tests expiry; check the others that carry their own settings.
2. **Over-limit triplet.** Require `limit`, `occupancy` and `source` on each distinguishable role-full outcome, including the acknowledgement that returns to the available menu and the seat's wait-only capacity refusal. Add the all-or-none rule to both `session.offer` schemas and pin a full-role offer in a vector. Keep mission C's repository-choice and stale-restart-pin refusals valid without the triplet.
3. **Two correct refusals rejected.** `seat.start` (HTTP and CLI) must admit `not_member` / `session_retired` without a triplet, in exactly the shape mission B ships: check the envelope if/then on origin/kitty/mission-seat-lifecycle-resume-01MAD34E-lane-h. A late redemption for a role removed from policy is `role_full` with occupancy 0: admit it on `session.join`. Test both. In the vector, assert the command against the returned seat.
4. **Pending restore.** `settings init` on an existing file is a `state_conflict` of its own, without `pending`. Bind `{pending: "restore"}` to `state_conflict` only, with the exact restore command including the snapshot name, and allow the documented `data.command` fallback for local repairs longer than 300 characters.
5. **Combination warning.** Require non-empty `pointers` for `combination_warning` in `settings check`. `project` stays optional.
