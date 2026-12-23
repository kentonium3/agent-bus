---
affected_files: []
cycle_number: 5
mission_slug: d6-foundations-01MAD2JM
reproduction_command:
reviewed_at: '2026-12-22T05:53:27Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP03
---

# WP03 final round, review 2 of 2: REJECT (Codex gpt-6.2-astra high REJECT; reviewer-renata on Claude Opus 5.5 APPROVE), 2026-12-22. Implementer Claude Fable 5.2.

Reports: /tmp/claude-1000/s/114089230074/scratchpad/wp03-review5-out.md (Codex). Lead's ruling (m-42g98yyumnst35syip40586fsl, 2026-12-22), option A, "name the default"; recorded in D107. The #186 first-call default stays; removing it is a separate product question for Kent.

## Do exactly these
1. Name the default. When a first call defaults to worker, save worker (with the project) as the remembered request, and put `--role worker` on every command handed for that join (approval poll, acknowledgement, restart, outcome_unknown retry, workspace, and any other enrolment-built command).
2. R5-1: on a verified scoped cancel (and an observed one), write the scope-less marker even when no request file exists.
3. R5-2: in enroll.go, keep acknowledgement-only entries (no intent ID, governance.acknowledge) out of the scope used to start or retry a join, even when there is no scope conflict. enroll_recover.go stays unchanged.

## Tests
Tests seen failing first for R5-1 and R5-2, each ending by asserting that no worker join comes from a command that does not say worker (the outgoing join role is worker only if the command run contained `--role worker`). Add one assertion that a defaulted first call's returned commands carry `--role worker`.

## Review
One build round, then one review round (Codex high plus reviewer-renata on Opus). Any new finding is a known limitation unless it is a wrong join from a command that does not name worker; then stop and go back to the lead.
