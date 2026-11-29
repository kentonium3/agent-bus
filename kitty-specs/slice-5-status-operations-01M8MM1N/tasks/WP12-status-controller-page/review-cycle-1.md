---
affected_files: []
cycle_number: 1
mission_slug: slice-5-status-operations-01M8MM1N
reproduction_command:
reviewed_at: '2026-11-29T23:47:37Z'
reviewer_agent: claude
wp_id: WP12
---

# WP12 review feedback, round 1 (Claude Sonnet, 2026-11-29)

1. BLOCKER (vector-checked): refusal data is lost when the query has a family but no limit.
   Vectors stat-index-refused (family messaging/inbox) and stat-retry-family-refused (family storage/retry_keys)
   send only `family` and expect request_invalid WITH data {"member":"family"}. Status() checks
   `q.Limit < 1` first (controller.go, top of Status) and returns a bare request_invalid, so Data is nil.
   Verified with a probe test: messaging/message_ids, storage/retry_keys and messaging/messages with Limit 0
   all return request_invalid with nil data. Fix: make the not-listable refusal (index family or
   storage/retry_keys, with data member=family) and the unknown-family not_found win over the limit check, so those
   two vectors pass whether or not WP13 supplies a limit. Add a test for index/retry_keys with Limit 0.
2. BLOCKER (normal use): `limit` is optional in the request schema (dependentRequired only ties it to family),
   and the CLI grammar offers `--family F` alone, but Status refuses Limit 0, and an int cannot tell "absent"
   from an explicit 0 (contract-tests stat-limit-zero: explicit 0 is refused). Decide the seam in this WP:
   either treat absent as 100 here and have WP13 reject an explicit 0/101 when parsing, or document that WP13
   must default an absent limit. WP13's task file does not say either today; state the rule in the Status doc comment
   and (lead) add it to WP13's task file. Pick one so `?family=messaging/messages` works.

NOTES (no change required): paging order. surfaces.md says "ordered by record id"; the code pages in storage key
order via InspectRecords, which for messaging/messages is sequence order, and message ids are random (contract.NewID),
so ids are not ascending across a page. Paging is complete, stable and cursor-correct, and no vector checks id
sort order (stat-messages-page-two uses normalised ids). Handling: reword surfaces.md to "ordered by store key
(sequence for messages)" in a doc follow-up, or sort; do not change the code for this.
