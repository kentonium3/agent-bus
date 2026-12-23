---
affected_files: []
cycle_number: 2
mission_slug: d6-foundations-01MAD2JM
reproduction_command:
reviewed_at: '2026-12-22T11:01:15Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP05
---

# WP05 review round 2: REJECT (Codex gpt-6.2-astra high, read-only, 2026-12-22; implementer Claude Fable 5.2)

Report: /tmp/claude-1000/s/114089230074/scratchpad/wp05-review2-out.md. Cap reached; lead's ruling (m-d5kypu9nzqoeaxiv9nkirwezgq): one text-only round for R1-1, R2-1 and the six notes, then a single Codex re-review; any further finding becomes a note and WP05 is approved. No Go behaviour change.

## Must fix (text)
- R1-1: the skill (and README, fresh-start.md examples) always passes `--project` when the operator gave one, citing agent-bus#303 as the reason (without --project, enrolment can pick the only open project when the authorized one is full). At a role choice and before acknowledging, check the displayed project AND role against the assignment; stop on a mismatch. (shared.md:39,45,50,63; README.md:126; fresh-start.md:91,97)
- R2-1: during the client-first rollout an old server's wake offer command binds only the intent; the skill says to defer a wake offer answer unless the command itself names the authorized project and role. (freeze.md:354 rollout note; shared.md:48,54)

## Fold (notes, wording)
- R1-3/4: "no worker default is saved when worker is full"; the acknowledgement keeps the requested or remembered scope (both fields after a selected default); qualify the attach-first example as the unscoped-menu case (with zero or several open projects and none named the boundary is `project`). (surfaces.md:1038,1039; README.md:123; freeze.md:354)
- R1-4/7: D107 limits the guarantee to the three guarded paths subject to the listed exceptions, and says "every reply that returns a menu". (freeze.md:352)
- R1-5: "a role becoming selectable or full changes the menu". (state-machines.md:537)
- R1-6: slot-loss menu is the unreserved case; add workspace (choosing_workspace) and launch-bound (state_conflict) outcomes. (surfaces.md:1069,1082; state-machines.md:544; acknowledge.go:110,145)
- R1-9: "successful session-authenticated read"; "if an `acknowledgement_stale` warning has no `command`". (shared.md:232)
- R2-2: step 0: describe the local guard before the read, the save timing and terminal intents (restart), and the offer scope-conflict precedence over the upstream refusal code. (surfaces.md:1037,1055,1056,1058)

Regenerate the D107 pin if the row changes (only D107's line may change).
