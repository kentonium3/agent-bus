---
affected_files: []
cycle_number: 1
mission_slug: estate-cutover-01M9ND6C
reproduction_command:
reviewed_at: '2026-12-12T19:24:59Z'
reviewer_agent: claude:claude-sonnet-5-5:reviewer-renata
wp_id: WP01
---

# WP01 review feedback, round 1

Reviewer: reviewer-renata (Claude Sonnet 5.5), 2026-12-12. Verdict: CHANGES REQUESTED, one wording fix. Everything else is verified: the D88 wording matches the code, the vectors pin the behaviour (22 and 16 steps), D89 is internally consistent, the freeze pin is regenerated, the schema count is 17, and hygiene is clean.

1. **(likely) D89 reads as shipped behaviour.** WP06 is deferred to the follow-on mission (spec amendment 2026-12-12 evening), so `agent-bus install skill` does not exist yet.
   Fix:
   - In the D89 row's Freeze delta column of docs/design/slice-1-contracts/freeze.md, add: "Contract-first and provisionally numbered (C-005); the implementation is deferred to the follow-on mission, so `TestInstallSkill` does not exist yet."
   - In docs/design/slice-6-contracts/surfaces.md, add one line under the "Skill installation" heading: the contract is published ahead of its implementation (follow-on mission).
   - Regenerate the pin with `go test ./internal/contracttest/gates -run '^TestFreezeRows$' -update-freeze-rows`.
2. **(plausible) Changelog sentences in normative text.** docs/design/slice-1-contracts/surfaces.md has two standalone lines, "Superseded wording corrected by D88 (agent-bus#176)." Fold each one into its paragraph as a trailing "(D88, agent-bus#176)".
3. (rare, no action) The slice-6 README needs no change.
