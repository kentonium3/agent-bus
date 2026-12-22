---
affected_files: []
cycle_number: 1
mission_slug: seat-entry-point-01MACZKV
reproduction_command:
reviewed_at: '2026-12-21T22:49:01Z'
reviewer_agent: claude:claude-fable-5-2:reviewer-renata
wp_id: WP01
---

# WP01 review, round 1: changes requested

Reviewer: Claude Fable 5.2 (reviewer-renata role), 2026-12-21. Implementer: Codex gpt-6.2-astra. The orchestrator, Claude Opus 5.5, made a mechanical change, reactivating five vectors.

## Blockers
- R1-1 (B1): the slice-5 closed enums lack `seat_unready` and `seat.questions`. They are `docs/design/slice-5-contracts/schemas/local/log-line.schema.json` (`operation` :31, `rule` :148) and `docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json` (`$defs/last_change/properties/name`). Add both names, regenerate pins, and name slice 5 in D110. These files are outside WP01; the lead's ruling decides the owner.
- R1-2 (B2): `internal/wake/tools_test.go:211`, `:770`, `:773`. Restore the literal 9007199254740993 (2^53+1), which was changed to 9007199254790993 with no reason.

## Notes to fold (cheap)
- R1-3: `slice-4-contracts/surfaces.md:38` still says "any other difference is state_conflict". List which `seat.configure` members can change in which state, and say whether an omitted autostart, role_approval, operator_profile or conversation_ref keeps or clears the stored value.
- R1-4: `autostart.run.response` `reason` is free text. Make it a closed enum of the AD-6 rows, and carry `identity_resumed` as start and restart do.
- R1-5: add one POSIX operator-profile golden case whose path has a space, and require quoting in the schema pattern.
- R1-6: name the five active "Expected red" vector IDs in D110 or the slice-4 README.
- R1-7: dispatch journals written before the upgrade lack pid, process_start and boot_id. Add one limitation line: they read as `unknown` (leave, never release) until the seat restarts.
- R1-8: add the store's `autostart` requires `backend: terminal` rule to `seat.configure.request.schema.json`.
- R1-9: D110 should say it amends D101 (C-7).
- R1-10: one sentence saying all four question kinds are operator-approved today.

## Accepted as notes, no change
The prose `seat_entry_check` vectors (downstream reviews must check that each owning test asserts its `expect` text); `launch_id` and `hold_epoch` sent singly; `<from the prompt>` until WP12; the clock hook for `entry-autostart-refusals` (WP08); the seats-root fixture path.
