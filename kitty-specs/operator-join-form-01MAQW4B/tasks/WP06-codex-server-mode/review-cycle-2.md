---
affected_files: []
cycle_number: 2
mission_slug: operator-join-form-01MAQW4B
reproduction_command:
reviewed_at: '2026-12-26T11:21:48Z'
reviewer_agent: claude:claude-opus-5-5:reviewer-renata
wp_id: WP06
---

# WP06 review round 2 (the cap): one fix folded after the cap

Reviewers on d067f9b9, 2026-12-26:
- renata, Claude Opus 5.5: APPROVE.
- Codex gpt-6.2-astra, medium effort: CHANGES NEEDED.

Implementer: Claude Fable 5.2.

The lead ruled (a), m-jttl75784xcvjnurpfzkjoaf50: fix item 1 in one commit, with its new row shown red first, then a mechanical scope check and the full gates. There is no third review round.

## Fix: Codex item 1 (likely, confirmed by the orchestrator)
A resume after the 72-hour away hold keeps the session id and stores a rotated bearer (vector join-resume-gone-cli). bind() in codex.go returns early when `session == m.bound`. BindSession's check compares the whole entry and tuple (internal/cli/client.go:52-55), so every later call returns not_member until Codex restarts.

Required:
- Rebind whenever the saved entry for the fixed thread's conversation has changed, not only when its id has. For example, drop the same-id shortcut and call BindSession on every admitted call: it is a local read, and that read already happens.
- Conditions from the lead:
  - The rebind reads only the saved entry for the confirmed thread's conversation.
  - The threadId check is untouched.
- Add one new row in which the session id is the same, the bearer is rotated, and the next call is served bound, not not_member. Show it red on d067f9b9 first.

## Known limits (record one line each; no test)
- Codex item 2 (plausible): a call admitted under session A can run as session B when a rejoin outside the server lands between admission and the worker. There is no Go data race; mu serialises access to t.live. The pre-merge Codex review will re-rate it against the whole diff.
- Codex item 3 (rare): join_form can find an already-joined thread through its own state read without attempting the bind. The next call retries.
- renata round-2 rare items, as recorded in wp06-review.md:
  - A locally cleared saved session keeps the old binding, and bearer calls are refused.
  - A session at the acknowledgement boundary binds before it is acknowledged; the bus enforces the acknowledgement.

## Record
Codex's last word was CHANGES NEEDED. This fix is folded after the cap without re-review. The pre-merge Codex brief names items 1, 2 and 3.
