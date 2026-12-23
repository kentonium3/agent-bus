---
affected_files: []
cycle_number: 3
mission_slug: d6-foundations-01MAD2JM
reproduction_command:
reviewed_at: '2026-12-22T04:19:34Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP03
---

# WP03 review round 3: REJECT (Codex gpt-6.2-astra high, and reviewer-renata on Claude Opus 5.5, read-only, 2026-12-21; implementer Claude Fable 5.2)

Reports: /tmp/claude-1000/s/114089230074/scratchpad/wp03-review3-out.md (Codex); reviewer-renata's report is quoted in the orchestrator's hand-off. Lead's decision (m-fz97oeubtaseadmoygdtk8sk0m, 2026-12-21): change the fallback instead of patching more paths. One final round, reviewed for at most two rounds; if a wrong-role path remains after that, it goes back to the lead before any patch.

## Do exactly these
1. Fallback. At a known intent (any join already started for this conversation), a bare enrolment with nothing remembered never defaults to worker: it stops at the role choice with next_command null, as the --digest fix already does. The first-ever bare call (no intent known) keeps the documented worker default (agent-bus#186).
2. reviewer-renata R3-1: treat an empty remembered request at a known intent like the offer case, so the named role is saved first and the read decides (enroll.go ~156). Add the cached reread (f.client.EnrollJoin) between the offer and `--role lead` in the attach test.
3. Codex stale save: at the deferred save, recheck the file under the bearer-store lock against the value used for selection; if it changed or disappeared, drop the stale selection and re-evaluate from the explicit flags only.
4. Require a non-nil cancelled scope before an observed or verified cancel removes a named request.

## Tests
Each of the three open paths gets a test seen failing before its fix, ending with the assertion that the agent never joined as worker:
- cached offer after attach (attach-created intent, supervisor-style reread caches the worker offer, then `--role lead`, decline, bare enrolment);
- stale save (pending P/lead join, cancel reply lost, `--project P` run, replay, bare enrolment);
- cleared role (a lead request remembered at an unscoped menu cancelled by another process, run killed before printing, bare enrolment).

## Known limitations (contract and D107)
- R3-3: an observed cancel the agent did not run (e.g. an operator cancel seen by attach's poll) clears a matching remembered request; with the new fallback, only the role is lost.
- R3-4: a role-only request is cleared by a cancelled intent in that role in another project; only the role is lost.
- 10 (from round 2) stays.

## Contract and skill text
The lead asked that the fallback rule (a lost role costs one question) and R3-3/R3-4 be written into the contract and the skill text. surfaces.md and the skill text are owned by WP05 (T024-T026); this WP records them for WP05 to carry. In WP03, put the rule in the enroll.advance.response schema description and the enroll-request schema description only.
