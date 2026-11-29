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
`vectors/join.json` vectors. CR-5 (a new registration-route vector) awaited the lead.

**Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved).** CR-5 is taken: `id-register-other-bearer` in `vectors/identity.json`
(214 vectors, 210 in CI). CR-6: `$defs/choice/properties/command` maxLength rises from 300 to
400. CR-7: the `rec-rejoin-rotation-lost` step 6 actor changes from `worker3` to `worker`. All
three are rows of the freeze.md Phase-4 section.
