---
affected_files: []
cycle_number: 1
mission_slug: single-attach-per-conversation-01M9ZE2C
reproduction_command:
reviewed_at: '2026-12-16T13:36:55Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP03
---

# WP03 review, round 1 — Codex gpt-6.1-sol (read-only), 2026-12-16

1. **Likely — agent instructions authorize session termination.** `internal/install/skills/agent-bus/claude.md:14` says “then close this session”; `internal/install/skills/agent-bus/shared.md:218` says “Close the duplicate session.” Both direct the agent to manage sessions itself, violating the requested boundary. **Fix:** “Tell the operator that this session received `conversation_held`; ask them to close the duplicate or restart the seat. Do not start, fork, kill, or retry sessions yourself.”

2. **Plausible — shared guidance overstates enforcement scope.** `internal/install/skills/agent-bus/shared.md:218` says any second listener on the same machine refuses, omitting the **same client profile** condition. The contract and D92 explicitly exclude other profiles. **Fix:** qualify both opening sentences with “on the same machine and in the same client profile.”

3. **Plausible — timing evidence becomes a general restart assurance.** `docs/operator/attach-conflicts.md:39–44` asserts that a waiting predecessor scenario “still connects.” T012 demonstrated a sleeping stub connecting after **10032 ms**, and a separate refusing stub failing after **20027 ms** following one respawn. It did not exercise an actual overlapping seat restart. **Fix:** describe these as observations from the measured stub runs; say they demonstrate tolerance of that startup delay, without guaranteeing actual restart success.

4. **Plausible — unmeasured interactive visibility prediction.** `docs/operator/attach-conflicts.md:20–21` acknowledges `/mcp` was unchecked but still predicts its display. No supplied evidence supports that prediction. **Fix:** end with “The interactive `/mcp` panel was not verified.”

The remaining operator guidance covers meaning, measured log locations, remedy, restart precondition, machine/profile scope, and the CLI gap (#227). Log contents, respawn timing, and delayed initialization match the evidence. Leaving Codex guidance unchanged is correct: `internal/install/skills/agent-bus/codex.md:8` specifies manual participation without a managed wake channel.

No files edited; no Spec Kitty commands run.
