---
affected_files: []
cycle_number: 1
mission_slug: operator-join-form-01MAQW4B
reproduction_command:
reviewed_at: '2026-12-26T03:29:48Z'
reviewer_agent: claude:claude-opus-5-5:reviewer-renata
wp_id: WP07
---

# WP07 review round 1: changes needed

Reviewers: Codex gpt-6.2-astra, medium effort (different vendor; CHANGES NEEDED) and reviewer-renata on Claude Opus 5.5 (same vendor as the Fable 5.2 implementer; APPROVE with 2 should-fix). Orchestrator triage under the review bar, 2026-12-26. Full reviews: wp07-codex.md and wp07-review.md in the mission notes.

## Fix (normal operation reaches it, or it can lose data, a live provider or credentials)
1. Multiline strings (Codex 1, codexconfig.go:182): track triple-quoted basic and literal strings across the whole file. A line inside one is never a header or key. Add an owning test row: a developer_instructions value containing a sample `[mcp_servers.agent-bus]` block, with the file otherwise unchanged and the real entry added.
2. Backup directory (Codex 3, codexconfig.go:387): create and verify the backups directory through the existing platform.OpenPublicationDir (owner-only, no symlink) and publish through its handle. Add a test row with a symlinked backups dir, which is refused with nothing written.
3. Ownership identity (Codex 4, codexconfig.go:108): "ours" requires the executable to be the agent-bus executable (the path the installer resolves for itself, or the same base name `agent-bus`/`agent-bus.exe`) with the supported invocation. "Legacy" requires the retired Python invocation in argument order (`-m agent_bus.cli ... mcp`). Anything ambiguous is foreign_entry. Add rows for a foreign router whose args are `attach --provider codex`, and for a python module other than agent_bus.cli.
4. Backup collision (Codex 7, codexconfig.go:385): publish backups with no-replace semantics. On a name collision, pick a fresh name; never overwrite an existing backup.
5. Vector env (Codex 8): first, check whether the vector runner (internal/contracttest/run, baseEnv) passes the host's CODEX_HOME (or XDG/APPDATA/USERPROFILE) to cl-install-agents. If it can, the vector could write to a real Codex home: STOP and report that before changing anything. Otherwise, give the cl-install-agents steps an explicit scratch CODEX_HOME and a scratch-only PATH. Use the vector format's env support if it has any; if that needs a harness change, make the smallest one in internal/contracttest/run as a sanctioned out-of-map edit. Then assert readback could_not_check. Windows: pin USERPROFILE as well if the runner sets HOME.
6. PATH pin test (renata S1, codexconfig_test.go:26-46): TestCodexHomePinned also asserts that exec.LookPath("codex") fails after the fixture. Put a stand-in codex on PATH first. Show it red once, by temporarily removing the pin, and record that in the hand-off.

## Cheap folds
7. (Codex 2) Refuse as unsupported_form any mcp_servers header or dotted key that contains a backslash escape or a quoted segment that does not decode exactly to a bare key. Refuse duplicate tables or keys in our entry or the legacy entry before classifying.
8. (Codex 6) Immediately before the rename, re-stat and compare mode and bytes, not bytes only; on a change, refuse with nothing written. Keep the file's current mode.
9. (Codex 9) Refuse an empty quoted tool name (`tools.""`) in preflight.
10. (renata S2) In render.go, add a hint for `codex_config` refusals that names the real causes of unsupported_form: a linked config.toml (for example one managed by dotfiles), an unreadable file, a failed backup, a file changed during install, or a failed write. Say a re-run is safe. Add one line in surfaces.md saying unsupported_form also covers those causes.

## Known limits (one line each in the hand-off and contract-tests.md or surfaces.md; no test)
- Codex 5: a credential input path that equals the Codex config path.
- Codex 10: a refusal after a committed write (readback mismatch, directory-sync error); recovery is the named backup, and for `created` on an existing file, removing the appended entry.
- Codex 6 remainder: an editor save between the final compare and the rename.
