---
affected_files: []
cycle_number: 1
mission_slug: go-docs-phase1-01M9W7K0
reproduction_command:
reviewed_at: '2026-12-15T17:44:32Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP05
---

# WP05 review round 1 (Codex CLI 0.177.4, gpt-6.1-sol, read-only, 2026-12-15)

- **WP05-R1 — WRONG — likely — README.md:3.** “In a role (lead or worker)” presents those as the only roles, contradicting the corrected diagram’s “roles, usually lead and worker.” **Evidence:** `internal/governance/shapes.go:41-43` accepts role slugs; `internal/membership/shapes.go:129` stores the chosen role. **Suggested fix:** “in a role, usually lead or worker.”

- **WP05-R2 — WRONG — plausible — README.md:71.** “Related discussion has no working path today” overstates the CLI/MCP limitation: the HTTPS API implements it. The MCP tool’s actual name is also `message_send`. **Evidence:** `internal/messaging/messages.go:170,325-326` registers and dispatches related sends; `internal/messaging/related.go:79-93` implements them; `internal/wake/tools.go:522` names the MCP tool. **Suggested fix:** say “related discussion is currently unavailable through the CLI and MCP tools.”

- **WP05-R3 — STYLE — plausible — README.md:65.** One bare `#182` remains, although T024 requires converting every issue reference to a relative link. **Evidence:** WP brief, “Subtask T024”; code evidence is not applicable. **Suggested fix:** replace it with `[#182](../../issues/182)`.

- **WP05-R4 — STYLE — plausible — docs/diagrams/roadmap-lanes.svg:26-39.** The changed Later boxes use 13 px names and 11 px descriptions, below the approved 14–17 px and 12–13 px sizes. **Evidence:** `docs/diagrams/STYLE.md:26`; code evidence is not applicable. **Suggested fix:** restore the prescribed sizes and adjust the layout to accommodate them.

All 78 local links and anchors checked across README.md and docs/*.md resolve. No privacy findings were identified. The design README differs from origin/main by exactly one added line.

VERDICT: changes requested.
