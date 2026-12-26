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

## Amendments (2026-12-26)

Added after the WP08 rehearsals; the steps above are unchanged and are read with these.

1. **Safety.** Put `env -u AGENT_BUS_CLIENT_DIR` in front of every command, before the variables above. `AGENT_BUS_CLIENT_DIR` takes precedence over the XDG variables, so an operator shell that has it set would run the install against that profile and not the scratch one.
2. Step 1 names `<SCRATCH>/client`. With the split XDG profile there is no such directory: the profile is `<SCRATCH>/config/agent-bus` and `<SCRATCH>/state/agent-bus`.
3. Step 1 says to map `<SCRATCH>/work` as each project's workspace. There is no separate step: the first join from a directory maps it for that project.
4. The prefix needs the directory of the real `claude` on PATH too, for `<BIN> claude`.
5. Both providers start signed out in the scratch profile; the operator signs in there.
6. Step 7 needs its own scratch bus with one open pair.
7. Also check: picking lead joins as lead with no second question; Codex `/new`; two Codex windows on one thread; an unmapped directory; resume after the away hold.
8. Step 5's "nothing else in the file changed" has no earlier file to compare in a fresh scratch home; the legacy step (6) is where it shows.
