---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-21T22:42:16Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

Reviewer: Codex gpt-6.2-astra, effort high, 2026-12-21  
VERDICT: REJECT

1. **Blocker · likely** — `docs/design/slice-1-contracts/surfaces.md:1110` includes `session.join` in the row that returns `session_expired` for an eligible retired or gone caller. Following the printed command therefore produces the same command again. Split ordinary calls from explicit joins. An eligible heartbeat gets the join command, and an eligible join succeeds with rotation. An in-window caller whose slot or conversation was taken gets tagged `not_member` on either call. Apply that decision before the generic live-conversation conflict at line 786, and align pipeline step 3b at line 219.

2. **Blocker · likely** — `docs/design/slice-1-contracts/surfaces.md:732` omits `away` when counting occupied role slots. The ordered join checks at lines 786–792 also check an away holder only in the requested scope. A fresh join could take a capacity-one slot or reuse the away holder’s conversation in another role. Count away holders and enforce `(agent, conversation)` ownership across projects and roles at fresh admission and redemption.

3. **Blocker · likely** — `docs/design/slice-1-contracts/surfaces.md:1606` prescribes `state_conflict` for a forced cancel of a still-leased delivery held by an away assignee. D10 and O6 permit this exact case. Add effective `away` to the force guard and specify that cancellation withdraws the named delivery without changing the target session.

4. **Blocker · likely** — `docs/design/slice-1-contracts/surfaces.md:1840` puts the away note’s inspection command in the message’s `next_step.command`. The closed stored-message, message-view and alert-event schemas provide no such member. Specify that WP06 appends the rendered command to the alert body at publication, using the receiving lead’s conversation. WP02 can then assert it where the lead actually reads it.

5. **Blocker · likely** — `docs/design/slice-1-contracts/surfaces.md:2164` reports removal as applied whenever readback shows `retired`. A lost removal request against an already rule-retired session satisfies that check even if the session can still resume. Require `retirement.cause == "deliberate"` before reporting `session_record` applied and `addressed_mail` kept. A rule-retired readback leaves both unknown.

6. **Blocker · likely** — `docs/design/slice-1-contracts/surfaces.md:1288` requires a refusal whenever a held read finds a non-live caller. Line 405 requires an empty page when that caller is away. Specify `ok` with empty items for both notified rescans and quiet timeout checks. Neither returns the session. Also qualify the absolute `wake.self` no-write rule at line 445 to permit the external away return required by D109.

7. **Blocker · likely** — `docs/design/slice-1-contracts/surfaces.md:488` omits away sessions from base revocation and omits the `rule` → `deliberate` effect on already retired sessions. Update the revocation transaction and its effects so an away holder’s claims stall immediately and a prior rule retirement becomes deliberate.

8. **Should-fix · likely** — `docs/design/slice-1-contracts/surfaces.md:2147` requires every non-OK replay to replace the bus’s command with `--attempt`, contradicting K-10 and line 2025. Preserve the supplied prerequisite command and carry the handle in `attempt`. Align `docs/design/contract-standard.md:660` and `docs/design/state-machines.md:309` and `:750`.

9. **Should-fix · plausible** — `docs/design/slice-1-contracts/surfaces.md:291` assigns the base/conversation retry scope only to gone continuity joins. Under the table, an away or rule-retired join uses session scope, so base-bearer recovery after a lost rotation reply cannot find its receipt. Extend the existing continuity-join retry scope to all three states.

Both operator roster schemas contain the away projection. The shared refusal schema admits `session_retired` and `fresh_conversation: true`. The 27 embedded MCP definitions match their published sources. D109 is last and preserves D97, D100 and D103. The frozen-vector exception replaces only the exact prior text at 12 named steps and still compares each complete step.

Go tests and contract validation could not start because the read-only filesystem prevented Go from creating its build directory.
