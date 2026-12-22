---
affected_files: []
cycle_number: 1
mission_slug: d6-foundations-01MAD2JM
reproduction_command:
reviewed_at: '2026-12-22T02:22:16Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP03
---

# WP03 review round 1: REJECT (Codex gpt-6.2-astra, high, read-only, 2026-12-21; implementer Claude Fable 5.2)

Full review: findings 1-11 below are from the Codex report. Orchestrator triage under the lean rule (User Story 3 is a security property, so any path that moves the requested role is fixed).

## Must fix
1. (likely) With the requested role full, the first agent choice in the project/role menu starts a join in another role (worker), and running it overwrites the remembered role. The vector cli-enroll-keeps-requested-role pins that wrong choice. Apply the requested-scope filter to the choices on both successful and refused menus (a refused menu currently exposes raw `session join` choices and skips the unpublished-role check). Keep the wait choice and the scoped retry. Correct the vector. (enroll.go:445, enroll.go:202, cli-join.json:436)
2. (plausible) A `--digest` run with nothing remembered that reaches a menu returns a bare `next_command`, and following it enables the worker default. Return `next_command: null` there and require an explicit choice. Extend the existing digest acceptance test by one command to assert that stop. (enroll.go:217-222)
3. (plausible) An agent waiting for lead and offered worker can only reach decline by first taking "Continue ... as worker", which saves worker. On a conflicting offer, give a scoped decline command directly (with the offered project and role) so declining keeps the original request. Keep continue/cancel for an ordinary pending join in another scope. Add the test with an offer in a different role. (enroll.go:158, 199)
4. (plausible) Offer commands are relayed verbatim. A pre-WP02 server sends accept_offer without project/role. Build offer answers locally from conversation, intent ID, project and role before showing them, including on refusals. (enroll.go:202, 278)
5. (plausible) clearCancelledJoin decides which remembered file to remove from whatever pending entries remain. A delayed cancel can erase a newer candidate's remembered role, and a poll that already dropped the entries leaves the old file behind. Capture the cancelled intent's conversation (and the request it belongs to) before the cancel is sent, and on a verified success or replay remove only that request under the lock. Fix secrets_test.go:535, which currently expects the wrong erasure.

## Fold (cheap)
6. A kept acknowledgement entry (no intent ID, old scope) can be reported by ReadConversation as the pending join after a cancel, so asking for the new role gets only "Continue" for the cancelled role. At the scope check, treat acknowledgement-only entries as not an active join; keep them available to recovery. Make the test's kept entry carry the scope production keeps. (secrets.go:273, bearers.go:205, enroll.go:154)
8. Case-insensitive volumes: `Team` and `team` map to one file, and removal does not check the embedded reference. Before removing, read the file and remove only when its conversation_ref matches exactly, or when it cannot be parsed. Do not change stateFile naming (shared with policy and channel files). (enroll_request.go:69)
9. The reread after an acknowledgement refusal can present another role's instructions without the scope check. Route it through the same scope check. (enroll.go:258)
10. A remembered-file removal error after a session is saved turns a completed join into outcome_unknown, and on cancel blocks bearer cleanup. Do not fail the verified outcome or the bearer cleanup on that error; the enrollSession backstop removal retries it. (secrets.go:342, 526; enroll.go:344)
11. Add `enroll-request` to refusal_data's role enum in docs/design/slice-1-contracts/schemas/common.schema.json and check a real refusal envelope against it (one test).

## Declined, recorded as known limitation
7. A same-owner rewrite of the owner-only file from lead to worker passes the checks. Out of the threat model: an attacker writing as the owner already controls bearers.json. One line in the WP03 known limitations; no defence, no test.

Lean rule applies; this is round 1 of at most 2.
