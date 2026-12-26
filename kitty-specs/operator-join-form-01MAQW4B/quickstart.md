# Quickstart: verify the operator join form

These are operator checks in a scratch profile, after the PR's CI is green. Use full paths only, because the scratch profile changes HOME. Placeholders:
- `<SCRATCH>`: an absolute directory, for example `/home/kgale/agent-notes/join-form-check`.
- `<BIN>`: the absolute path of the PR build of `agent-bus`.
- `<CODEX>`: the real Codex binary by full path. On Office4 the dotfiles shim refuses scratch homes, so use `/home/kgale/.codex/packages/app-server-daemon/current/bin/codex`.

Every command below runs with `HOME=<SCRATCH>/home`, `CLAUDE_CONFIG_DIR=<SCRATCH>/home/.claude`, `XDG_CONFIG_HOME=<SCRATCH>/config`, `XDG_STATE_HOME=<SCRATCH>/state`, `CODEX_HOME=<SCRATCH>/home/.codex` and `PATH=<dir of CODEX>:$PATH` set in front of it. The split XDG profile is deliberate (R2-5), and Codex on PATH lets the installer read the entry back.

1. **Scratch bus.** Start an isolated bus root on its own port from `<BIN>`, as in the isolated live-check recipe.
   - Provision the scratch client profile in `<SCRATCH>/client` and register the agent (`<BIN> install configure` with the scratch bus's endpoint and trust flags, as printed by the scratch bus setup, plus `--agents claude,codex --registration-secret-file <SCRATCH>/secret --model example-model`).
   - Create two projects: `example-harbor` (lead vacant) and `example-meadow` (lead held by a scripted session).
   - Map `<SCRATCH>/work` as each project's workspace, and start every session from `<SCRATCH>/work`.
2. **Claude.** Run `<BIN> claude`, then type `/agent-bus`.
   - Expect one form listing `example-harbor · lead`, `example-harbor · worker` and `example-meadow · worker`, with "example-meadow · lead (taken)" in its text.
   - Pick `example-harbor · worker`. Expect the session joined, the instructions acknowledged and the wake confirmed, with nothing typed.
3. **Cancel.** Repeat step 2 and press Esc. Expect `join_cancelled` and nothing joined. Type `/agent-bus` again: the form appears.
4. **No bus server.** Run plain `claude` (no `agent-bus`), then `/agent-bus`. Expect a message telling you to start with `agent-bus claude`, and nothing joined.
5. **Codex.**
   - After step 1's install, check that `<SCRATCH>/home/.codex/config.toml` holds `[mcp_servers.agent-bus]` and that nothing else in the file changed.
   - Run `<CODEX>` from `<SCRATCH>/work`, then type `$agent-bus`.
   - Expect no approval prompt before the form, and the same form.
   - After submit, expect `join_acknowledge` without an approval prompt, then `hand_polling`. A later bus tool, for example `message_read`, asks for Codex's normal approval.
6. **Legacy entry.** Place a copy of a legacy-shaped entry with `example-` values in the scratch `config.toml`, then rerun the install. Expect `codex_config.case` = `replaced_legacy`, a backup under the client state dir, and no `example-` value in the output.
7. **Single choice.** With one project and one open role, the form still appears (FR-003).
