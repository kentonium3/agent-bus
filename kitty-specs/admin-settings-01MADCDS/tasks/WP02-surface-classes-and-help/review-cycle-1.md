---
affected_files: []
cycle_number: 1
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T00:11:21Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

# WP02 review, round 1: changes requested

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-21, on 544bbe97. Implementer: Claude Fable 5.2. Triage by the orchestrator (Claude Opus 5.6): all three blockers accepted.

## Fix
1. **Session-callable commands escape the scan** (internal/wake/surface_test.go:88). `seat.status` is classed `operator`, but a session can call it, so its help is agent-facing. Scan the help of every command that a session can call, as well as every everyday command. Derive that from the bearer in the registry, not from a list of names. Keep the class.
2. **`hosted attach` is outside the registry** (cmd/agent-bus/dispatch.go:77). The launcher tells the agent to run it, and it has its own usage text (internal/cli/hosted_attach_integration.go:69 and :81). Scan both real strings, the instruction with synthetic arguments. Check whether any other command is dispatched outside the registry and is agent-facing, and treat it the same way.
3. **`hosted.pair` becomes `admin`** (internal/cli/commands.go:140). Its `--root` form replaces the bus's persistent hosted pairing while the controller is stopped, which is suite configuration. Move it to the admin help and pin its absence from the default help. If the skill text or an everyday help names it, report that instead of adding an exception.

For 1 and 2, plant a setting name and an admin command in the newly covered text and show that the test fails.

## Fix, small
- The default help selects `everyday` and `operator` explicitly (internal/cli/help.go:20), so an unclassed command is never listed.

## Accepted: no change
`launch.print`, `commitment.pause` and `commitment.resume` stay `operator`. `cli.SurfaceCommands` stays. camelCase and names with spaces stay unmatched, by the whole-token rule. The WP05 marker is clear.
