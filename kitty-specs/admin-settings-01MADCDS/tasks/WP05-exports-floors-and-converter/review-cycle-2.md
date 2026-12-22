---
affected_files: []
cycle_number: 2
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T12:12:37Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP05
---

# WP05 round 2: two small converter edits

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-22, on 048973dc. Items 2 to 7 of round 1 are resolved; item 1 is partly resolved. The round cap is reached. The lead ruled (bus m-v91rnoq37m4yg7vgypueawypld): make these two edits, each with a test that fails first, and approve on the lead's ruling with no further Codex round. **These edits are therefore not Codex-reviewed**; the post-merge review at xhigh covers them.

1. **Unknown role member.** Refuse at the member's own pointer (`/export/roles/0/example_unknown`), not at the role. Correct the existing expectation.
2. **Invalid old settings in a version 1 or 2 export.** Refuse at the field's pointer when a timer, limit or capacity is out of its old bounds, or when a member that the old version required is missing. Nothing is dropped silently. Use the existing bounds instead of a second table. The path for a clean version 3 export stays as it is, and every export that was valid before must still convert.
