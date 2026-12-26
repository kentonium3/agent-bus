---
affected_files: []
cycle_number: 2
mission_slug: operator-join-form-01MAQW4B
reproduction_command:
reviewed_at: '2026-12-26T03:54:51Z'
reviewer_agent: claude:claude-opus-5-5:reviewer-renata
wp_id: WP07
---

# WP07 review round 2: four items folded after the cap (lead ruling, 2026-12-26)

Round 2: reviewer-renata (Claude Opus 5.5) APPROVE; Codex gpt-6.2-astra (medium) CHANGES NEEDED. The review cap is reached. The lead ruled: fix these four in one commit, each new test row shown red first; a mechanical scope check follows; no third review round. Codex's last word was CHANGES NEEDED, and these four are folded after the cap without re-review. The pre-merge Codex review verifies each, item 1 first. Full reviews: wp07-codex2.md and wp07-review2.md in the mission notes.

1. What counts as our entry (Codex blocker, codexconfig.go:115-125). Legacy needs `-m agent_bus.cli` in Python's own option position: the interpreter options come before any script path, and `-m` must appear before the first non-option argument. `python /opt/router.py -m agent_bus.cli mcp` is foreign_entry. Our executable uses host-native basename and case rules: case-insensitive with `.exe` only on Windows, exact on Unix (`AGENT-BUS` on Unix is foreign). Rows: the router script case; the uppercase name on Unix.
2. Four or more consecutive quotes (Codex blocker, rare, codexconfig.go:325). Refuse any line containing four or more consecutive `"` or `'` characters as unsupported_form, before classification. Row: `args = ["""first"""", """second ... """]` with a sample entry inside, which is refused with nothing written.
3. The quoted-name rule is only for our entry (renata S1, Codex should-fix, codexconfig.go:215). Change the condition so that quoted non-bare segments are refused only in our entry's headers and keys (`mine && !plain`). Keep refusing an escaped header that decodes to our entry, and `tools.""`. Flip the row "a quoted name, not a bare key" to expect `created`. Add a row for `[mcp_servers.github.tools."search.code"]`, which installs and is kept byte for byte. Fix the surfaces.md unsupported_form row wording: "a quoted string that is not a bare key", in our entry. Remove the dead tomlQuote branch only if it is truly unreachable.
4. Completion-neutral wording (Codex note; render.go:260, surfaces.md:4289). A codex_config refusal hint must not say the entry was never written. Say the file may or may not have changed, to check it, and that a re-run is safe; name the backup when there is one. Also fix the typo at install-agents.json:133.
