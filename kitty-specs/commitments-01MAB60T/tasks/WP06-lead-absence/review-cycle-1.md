---
affected_files: []
cycle_number: 1
mission_slug: commitments-01MAB60T
reproduction_command:
reviewed_at: '2026-12-21T11:55:04Z'
reviewer_agent: codex
wp_id: WP06
---

# WP06 review feedback, cycle 1 (Codex gpt-6.1-sol, 2026-12-21, read-only)

## Blocking (likely)
1. Command attribution is erased. internal/manager/absence.go:40: the absence open/replace/close writes copy the triggering change but set actor to null. Example: an operator-created commitment with no live lead opens an absence attributed to commitment.create with actor null. The mission requires operator writes to record "operator" in last_change.actor (NFR-003 forbids credential ids, not attribution). Session-command attribution is also lost.
   Fix with one of these, preferring the first if it holds:
   (a) Attribute absence writes consistently with asRule(lead_absent) in putAbsence (Codex estimates this saves about 5 lines). The structured logging contract emits once per distinct recorded rule, not once per hook call. If TestSweepLogsRepeatedRuleAtEachCommit then fails, check whether its expectation is still correct under that contract. Change the test only if the contract supports the change, and say why in the commit.
   (b) Otherwise keep the triggering command attribution and substitute "operator" for the operator's credential id. Session actors keep the session id, as other records do.
   Either way, add an owning assertion for this metadata: a store_record_members step on the absence record in the lead-absent vector, covering at least the operator-create case.

## Not blocking (notes, no change needed)
- The live-at-deadline branch and the leave/remove hook coverage gaps are recorded as notes.
- The retained-step scan is accepted as necessary under U1.
