---
affected_files: []
cycle_number: 2
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command: spec-kitty agent tasks move-task WP05 --to approved --mission seat-lifecycle-defects-01MAAT2P --agent codex:gpt-6.2-astra:reviewer-renata
reviewed_at: '2026-12-21T03:32:41Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP05
---

Approved by codex:gpt-6.2-astra:reviewer-renata: approval:WP05

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Round 2: APPROVE. Implementer: Claude Opus 5.5 sub-agent.

**APPROVE** — WP05 round 2 of 2, commit `f025cc3e`. All three round-one findings are resolved.

| Round-one rank | Finding | Verification |
|---|---|---|
| Likely · blocking | Reply concealment | `msg-program-reply` step 15 expects `422 reply_target_invalid` while `other_lead` is stale and the worker author is excluded. The handler conceals every caller-admission refusal, then checks target kind, author and author admission before checking the caller’s acknowledgement. A non-admitted caller gets the same refusal as for a missing parent. |
| Plausible · coverage | Saved receipt on replay | `msg-program-replay` step 4 repeats the original send with the same key and body before re-acknowledgement. It expects `409 acknowledgement_required` with only stale-session details. The shared send/reply replay handler checks access before returning the saved receipt. |
| Plausible · coverage | Duplicate change notice | `msg-program-notice-project-stale` step 3 repeats the identical configure body under a fresh key and expects `unchanged` at revision 2. The next inbox read expects exactly two notices, one project and one program, with `more: false`. |

Program send, history and replay still require both admission and current acknowledgement through `access`. Fresh reply enforces both checks in the concealment order above. The pre-existing retry-scope disclosure remains tracked as agent-bus#240.

Static review only. I did not run `go test` or independently reproduce the implementer’s test results.

Out-of-map: WP01 vector edits in program-messaging.json (inbox step 21 correction, reply step 15, replay step 4, notice step 3). Lean-audit note: membership.Service.Current unused.
