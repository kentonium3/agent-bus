---
affected_files: []
cycle_number: 4
mission_slug: d6-foundations-01MAD2JM
reproduction_command:
reviewed_at: '2026-12-22T05:05:51Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP03
---

# WP03 final round, review 1 of 2: REJECT (Codex gpt-6.2-astra high REJECT; reviewer-renata on Claude Opus 5.5 APPROVE), 2026-12-22. Implementer Claude Fable 5.2.

Reports: /tmp/claude-1000/s/114089230074/scratchpad/wp03-review4-out.md (Codex), wp03-renata-r4.md (renata summary). Within the lead's two-review limit for this round (m-fz97oeubtaseadmoygdtk8sk0m); if review 2 finds another wrong-join path, the lead decides before any patch.

## Fix, each with a test seen failing first that asserts the outgoing join role is never worker
- R4-1 (Codex) and N1 (renata), one fix. When a cancel clears a named remembered request, do not leave the conversation as "nothing known": keep a conversation-level marker (for example the remembered-request file reduced to a cleared/started state with no scope, owner-only as before) that counts as a known intent, so every later role-less call asks (next_command null) instead of defaulting to worker. The cancelled scope itself is still deleted. The marker is removed with the file on a completed join and on leave. Test: lead named, operator cancel observed, digest run starts an unscoped join, reply lost, run the returned retry command exactly, and also a bare call typed by the agent: neither sends a worker join.
- R4-2 (Codex). When a known pending scope conflicts with the requested scope, resolve the conflict (the continue/cancel refusal) before replaying a saved acknowledgement in recovery; leave the journaled attempt for an explicit continuation. Do not edit enroll_recover.go (another worker's file): do the conflict check in enroll.go before recovery is reached. Test: bare call reaches worker acknowledgement, the digest run is killed after the acknowledgement is journaled and before it is sent, then `--role lead`: no worker join completes and the run returns the conflict.
- R4-4 (Codex, one line): in enroll_request.go:54 assign the lock call's error first, then `return requested, err`.

## Update descriptions
Replace the "loses only the role" wording in both schema descriptions so it is true after this fix: a cleared request leaves a marker, and a later role-less call asks.

## Carried to WP05 (do not edit here)
R4-3/N2: shared.md and README first-call wording when attach started first.

## Accepted, no change
N3 (continue/cancel names the pending worker join; R2-3 design).
