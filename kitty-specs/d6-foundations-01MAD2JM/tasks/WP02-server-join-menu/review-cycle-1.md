---
affected_files: []
cycle_number: 1
mission_slug: d6-foundations-01MAD2JM
reproduction_command:
reviewed_at: '2026-12-22T00:04:05Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP02
---

# WP02 review, round 1: REJECT

Reviewer: Codex gpt-6.2-astra, high effort, read-only, 2026-12-21. Implementer: Claude Fable 5.2. Commit 7254bc64. Orchestrator checked WP02-1 against the code.

## Blocker (fix)

**WP02-1. An offer answer without a scope still accepts whatever is offered now (User Story 3, K-16).** `checkMenuAnswer` (`internal/membership/join.go:260`) lets an `accept_offer` or `decline_offer` with no project through (`body.Project == ""`). The join then takes the intent's current scope (`join.go:188-189`). A read of an `offered` intent also returns the stored choices (`joinResult`, around `join.go:378`), so an offer stored before the upgrade still shows an unscoped accept command. Failure: a lead offer on intent J is shown with the old command. The lead offer is then replaced by a worker offer on J, and the old command accepts worker.

Fix:
1. For `accept_offer` and `decline_offer`, require project and role, and require them to equal the current offer's scope. A missing or different scope is refused like any outdated answer (`staleAnswer`, state_conflict with the current choices). Leave `use_approved_clone` as it is.
2. On a read or refusal that returns an `offered` intent, build the offer choices from the current offer scope (`offerChoices`), not the stored ones. As for menus, saving nothing on a read.
3. Extend `TestOldAcceptCommandCannotAcceptADifferentOffer` with an unscoped accept, which must be refused with nothing accepted. Update vectors that expect an unscoped accept to succeed, including `session-offer.json:386`, and any acceptance steps that send an offer answer without the scope the preceding command showed.

## Notes (fold, cheap)

**WP02-2.** `joinWarnings` drops `scope_not_found` for any `choice`, but `use_approved_clone` is a scoped answer that can start a fresh join. Suppress the warning only for `accept_offer` and `decline_offer` (`join.go:463`).

**WP02-3.** `refusal_data.full_roles` in `common.schema.json` (around :1645) is accepted by every operation using the shared `refusal_data`, for example a `session.cancel` refusal with `{"full_roles":[]}` and no intent. Put the "only when the intent is available" condition where it applies to every envelope that can carry `full_roles`, as the plan's R2-6 intends.

## Note (record only)

**WP02-4.** An identical keyed retry across the upgrade rebuilds warnings with current code, so a scoped decline that once returned `scope_not_found` replays without it. Rare. The orchestrator records it in the review record. No change needed.

Confirmed by the reviewer, no change needed: every menu path computes in-transaction and saves nothing; holder counting matches the limit; each published role appears once (limit 0 included); no session IDs or credentials leak; `session.offer` and `session.cancel` success schemas need no menu field; gate exceptions and the +52 budget are justified.
