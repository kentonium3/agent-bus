# Contracts

This mission implements contracts; it defines no new external interface. The authoritative
contracts are the frozen package `docs/design/slice-1-contracts/` (surfaces.md, catalogue.json,
schemas/, vectors/, contract-tests.md). The internal Go interfaces that WP01 freezes between
components are in [plan.md](../plan.md), "Inter-component interfaces". Any change to the frozen
package is a change request for the lead (spec C-002), never an edit made by this mission.
