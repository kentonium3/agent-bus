---
affected_files: []
cycle_number: 1
mission_slug: d6-foundations-01MAD2JM
reproduction_command:
reviewed_at: '2026-12-22T10:14:30Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP05
---

# WP05 review round 1: REJECT (Codex gpt-6.2-astra high, read-only, 2026-12-22; implementer Claude Fable 5.2)

Full report: /tmp/claude-1000/s/114089230074/scratchpad/wp05-review-out.md. Text-only fixes; no Go behaviour change.

## Must fix (User Story 3)
1. Skill, README, surfaces.md, D107: "run the choice for the role" must keep the authorized project. At `project`, choose the authorized project; at `role`, the authorized role; continue or accept only when both project and role match; if no choice matches, stop and ask the operator. Keep: never cancel without direction to change role; after a cancel restart with the authorized --role (and project when given). (shared.md:50,54; README.md:133; surfaces.md:1037; freeze.md:354)
2. fresh-start.md:82,103: remove the shared literal `--role worker` acknowledgement example; tell each participant to read the instructions and run the command returned for its conversation. Correct the claim about a choices-only call: an explicit --role is remembered even when the call returns only choices.

## Fold (cheap wording)
3. Do not promise "running next_command again joins once a slot opens": retry a supplied command when present, and choose the authorized role if asked. State when the default is saved (before the scoped menu answer that selects an open worker). (shared.md:52; surfaces.md:1035)
4. The returned scope is the requested scope (a discovered only-project is not added); qualify the guard with its documented exceptions; "Continue, and Cancel when the intent ID is known". (README.md:123,135,145; surfaces.md:1039; freeze.md:352)
5. A change to the ordered choices can wake a waiting seat; a holder-count change alone is silent. Remove Cancel from the approval row. (state-machines.md:537,541; surfaces.md:2384)
6. Distinguish a digest that never matched the presentation (state_conflict) from a policy change after presentation (choice_required with reread; enrolment then acknowledgement_required; slot loss returns the current menu and full_roles). (state-machines.md:545; surfaces.md:1067,1080)
7. "One choice per role with a free slot"; apply recomputation to replies that return a menu (bearer-mismatch refusals carry only data.intent). (surfaces.md:748,754)
8. "cannot answer an offer for a different project or role". (surfaces.md:985)
9. Skill: if a warning has no command or the inspect reply has no acknowledge_command (old server during the client-first rollout), tell the operator and defer acknowledgement. Rollout note: the failure applies to otherwise successful session-authenticated reads carrying the stale warning. (shared.md:231,235; freeze.md:354)
10. D107: name the two HTTP accept request bodies in the whole-vector pin exception. (freeze.md:352)

Any change to the D107 row needs its pin regenerated with the gate flag and rechecked without it. Lean rule applies; this is round 1 of at most 2.
