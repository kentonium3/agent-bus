---
affected_files: []
cycle_number: 1
mission_slug: slice-1-walking-skeleton-01M8JYFF
reproduction_command:
reviewed_at: '2026-11-29T09:59:39Z'
reviewer_agent: claude
wp_id: WP05
---

# WP05 review round 1 (sonnet, 2026-11-29)

1. BLOCKER (CR-6, lead-approved): the composed menu command (conversation 128 + project 48 + role 48 + intent 28) is 324 chars, over the choice `command` maxLength 300. I ran it: join with max-length inputs fails with internal_error ("invalid *contract.Object for storage shape") and rolls back, so the agent gets no menu. Required:
   (1) raise `$defs/choice/properties/command` maxLength 300 -> 400 in docs/design/slice-1-contracts/schemas/common.schema.json (sanctioned contract edit);
   (2) add a CR-6 row to mission A freeze.md "Phase-4 contract changes (slice-1-walking-skeleton)" with the 324-char arithmetic and reason "the composed menu command must always fit its schema";
   (3) in choices_test.go compose the command from maximum-length inputs and validate it against the choice schema (or assert len <= 400);
   (5) `go run ./cmd/contract-test validate docs/design/slice-1-contracts` must exit 0 afterwards.
   (4) Finding: the menu command appears only in `data.choices`, not in envelope `next_step.command` (that is null for choice_required; the leave command is short). Nothing further needs the lead.

NOTES (non-blocking):
- Rejoin supersedes pending intents of the same conversation (join.go rejoin). Not stated for step 4, but no vector contradicts it and it prevents a second live session; document it.
- Hygiene: only accepted pattern 11 hits (module path).
