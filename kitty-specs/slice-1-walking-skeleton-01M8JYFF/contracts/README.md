# Contracts

This mission implements contracts; it defines no new external interface. The authoritative
contracts are the frozen package `docs/design/slice-1-contracts/` (surfaces.md, catalogue.json,
schemas/, vectors/, contract-tests.md). The internal Go interfaces that WP01 freezes between
components are in [plan.md](../plan.md), "Inter-component interfaces". Any change to the frozen
package is a change request for the lead (spec C-002), never an edit made by this mission.

**Amended 2026-11-29.** The lead took two contract changes, applied by WP01 and recorded in a new
`freeze.md` section "Phase-4 contract changes (slice-1-walking-skeleton)": CR-1 (a join refused
because the conversation's session is live carries `agent-bus session leave --conversation <C>`
as its next step; surfaces.md "Join flow" and the affected `vectors/join.json` vectors) and CR-2
(one sentence in surfaces.md "What a refusal writes"). CR-3 and CR-4 were approved later the same day as notes in that section, and CR-1 covers three
`vectors/join.json` vectors. CR-5 (a new registration-route vector) awaits the lead.
