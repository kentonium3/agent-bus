---
affected_files: []
cycle_number: 1
mission_slug: commitments-01MAB60T
reproduction_command:
reviewed_at: '2026-12-21T06:59:49Z'
reviewer_agent: codex
wp_id: WP02
---

# WP02 review feedback, cycle 1 (Codex gpt-6.1-sol, 2026-12-21, read-only)

## Blocking
1. (likely) Incomplete read projection. internal/manager/commitments.go:184 (commitmentView) drops RecordMeta: created_at, updated_at, revision, generation and last_change; the common schema's commitment view excludes them too. The mission defines commitment_view as the stored record plus owner_session. Return the persisted metadata in the create and read responses (schema + code), and extend the owning vector assertions (commitment-create and commitment-create-seat) to check them.
2. (plausible) Foreign-seat case uncovered. docs/design/slice-4-contracts/vectors/commitments-seat.json (~:268) has only success steps. Add a step where the lead or operator names an existing seat configured for ANOTHER project, asserting the same `/owner_seat` `unknown` refusal as an absent seat (no cross-project acceptance or disclosure), with a risk note.

## Comment fix (orchestrator ruling on Codex finding 3)
3. internal/buildgate/gates_test.go:39: the repo convention sets the cap to the new measured count, and the comment states the measured growth (precedent: api's "+13 measured (+1 above prior cap)"). Manager went 601 -> 1019, which is +418 measured, 416 over the prior cap. After the fixes above, re-measure, set the cap to the new count, and word the comment "commitments WP02: measured +N (+M over prior cap) ...".

Codex accepted declared deviations 1 to 4. Authorization, replay, standing and D95 handling passed static review.
