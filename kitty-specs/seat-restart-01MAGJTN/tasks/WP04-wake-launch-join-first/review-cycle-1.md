---
affected_files: []
cycle_number: 1
mission_slug: seat-restart-01MAGJTN
reproduction_command:
reviewed_at: '2026-12-23T16:32:23Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

# WP04 review round 1: changes requested

Reviewer: Codex gpt-6.2-astra at medium effort, 2026-12-23. Implementer: Claude Fable 5.2. Cross-vendor; credential-rotation property. Full review: ~/agent-notes/agent-bus-go-p5/slice2/wp04-review-r1.md.

Confirmed correct, keep as is:
- The credential order (C): promote before return, a single bearer-store mutation, rebind before the seat read, and refresh on the original liveCtx.
- The one refused probe on a live current binding (A): on that path the server consumes no proof or nonce, records no attempt, and changes neither session nor credential (internal/api/pipeline.go about :112-:413).

## Fix 1 (BLOCKER, likely): a refused reservation brings an away session back unbound
internal/wake/supervisor.go (about :166) refreshes on EVERY `forbidden` and every unhinted `state_conflict`. A genuine reservation refusal (for example the plain state_conflict at internal/membership/seat_join.go about :90 or :137) is followed by session.refresh. The refresh calls comeBack, which makes the session idle with a fresh lease and its old credential, and only then does attach check the binding and exit. The bus is left with a live session that is unbound, or still bound to the old launch, while no provider runs.
Fix:
- Refresh ONLY on the live-session refusal: code `forbidden` with `data.capability == "base"`, the pipeline's pre-invoke refusal (pipeline.go about :413).
- Keep the existing authenticated reconnect-hint path, which the server emits for a verified binding.
- Every other refusal returns at once with its own code and next-step command, and ZERO refreshes.
- An away session on its own current binding still gets an unhinted state_conflict today (seat_join.go about :183 hints only for gone or retired). Extending that hint to away is a server change outside WP04 and is being settled with the lead. Do NOT add a client heuristic for it.

## Fix 2 (SHOULD-FIX): make the current-binding vector honest
cli-attach.json `attach-reconnect-current-binding` (about :6431) says "No session.join is sent", but TestAttachLaunchFirst/current-binding requires one refused join, so the gate passes it falsely.
Amend the vector's expect text, with add-history citing T018's "prefer the join" fallback. The new expect says:
- exactly one launch-bound join is sent;
- the bus refuses it `forbidden` (capability base) before any change, and no proof, nonce, session or credential changes;
- one refresh follows, then the seat read.
Then remove its "Expected red until WP04." note and re-pin anything that pins cli-attach.json (TestFreezeRows -update-freeze-rows, slice pins). The lead may rule otherwise; if so, you'll hear before you finish.

## Fix 3 (SHOULD-FIX): add a refusal-routing test
Add one table-driven supervisor test, in launch_first_test.go:
- a genuine reservation refusal (plain state_conflict; also not_member, unauthenticated) returns its original code and command with ZERO refreshes;
- forbidden/base refreshes once and reconnects;
- a reconnect-hinted refusal takes the hint path.
Red first: the first case must fail on 610a4fc1.

## Pre-existing failures (not WP04)
On base 0e6b638b, under -tags hostedintegration,contractclock: agent-bus#348 (launcher import cycle) and internal/api TestHostedRenewGate/stopped (409).
