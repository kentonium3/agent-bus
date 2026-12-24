---
affected_files: []
cycle_number: 2
mission_slug: seat-questions-01MAK6B2
reproduction_command:
reviewed_at: '2026-12-24T08:16:37Z'
reviewer_agent: claude
wp_id: WP04
---

# WP04 review feedback: Codex medium security review (gpt-6.2-astra, 2026-12-24), S4

renata (Opus 5.5) approved; S3 is clean in both reviews. Codex raised two S4 findings. Orchestrator dispositions follow.

## F1, plausible: a refused start after a committed replacement (known limit plus an honest next step)
The configure carrying `replace_unknown_history` commits, and then `seat.start` can be refused: the role is full (choice_required, capacity), or the role needs approval and the seat has no standing approval. The seat then records the new conversation with no launch. The operator explicitly chose to replace the old conversation, and it cannot be resumed anyway, so nothing resumable is lost. This keeps D121's two-step fresh order. Moving the replacement into the start transaction is a server and contract change, which is out of scope here.

Required:
1. When the start that follows a replacement is refused, the CLI result says so plainly: the recorded conversation was already replaced by a fresh one, and the operator should run `agent-bus start --seat S` once the role has room or approval. Keep the server's own refusal code and choices, and add the sentence on stderr. In JSON, use only a field the frozen schema allows; if none fits, stderr only.
2. Add a test (red first) with a full role. Assert three things: the refusal carries that sentence; the seat now records the new conversation; and a following plain `start --seat S`, once there is room, takes D121's ordinary fresh path and is NOT refused with the old unknown-history state_conflict. If that plain start is refused, stop and report: then this is a real dead end and needs a ruling.

## F2, plausible: the replacement path ignores --retry-key-file (fix)
`seatAttempt` calls `planStart` before it validates the supplied key. The replacement branch returns early, and `freshStart` builds fresh options. Required: if `--retry-key-file` is supplied together with the typed `--seat S --new` replacement, refuse with usage_invalid before any request, and give a next step that runs the command without the key file. Test it red first: zero configures and zero starts.

Recorded as known limits, no change: the equivalent mutant of the delete at start_decision.go:131; attended seats are terminal-only by design; attach builds the child from the current config.
