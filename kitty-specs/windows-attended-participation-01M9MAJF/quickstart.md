# Quickstart: a Windows participant on the Go bus (attended)

**Status:** unaccepted until the lead's native acceptance on Office3 passes (NFR-007). Placeholders are generic. Machine-specific runbooks stay outside this repository.

## Operator, once per Windows account

```powershell
agent-bus install configure --origin https://bus.example.test:8443 --hat <hat> --machine <machine> `
  --trust-root-file <path>\trust-root.crt
```

(Registration of the base identity is unchanged and not covered here.)

## Operator, start a participant

```powershell
agent-bus launch print --wake-config <private dir>\worker.json --workspace <repo>
```

- Paste the printed single line into PowerShell. It changes to the workspace and starts Claude with `--session-id <C>`, the wake configuration and the agent-bus channel.
- On the first run, accept Claude's one-time development-channel prompt.
- Each participant gets its own wake file. For the lead, use another file such as `lead.json`.

## Agent, inside the new conversation

```text
agent-bus enroll advance --conversation <C>
agent-bus enroll advance --conversation <C> --digest <digest shown>
agent-bus attach --conversation <C> --channel-nonce <nonce from the channel prompt>
```

Those three runs are enough when no choice is needed: a single project with an open worker role, no approval and a mapped workspace.

Otherwise the result names the boundary and the next command:
- `project` and `role`: rerun with `--project P` or `--role R`. Take the lead role only with an explicit `--role lead`.
- `approval` and `workspace`: the operator runs the printed command, and the agent reruns with `--wait 30`.
- `acknowledgement_required`: the instructions changed. Read the new ones and acknowledge the new digest.

## Restart

1. In Claude, type `/exit`.
2. Run `agent-bus launch print --wake-config <same file> --resume`, then paste the printed line.

Attach reconnects the same session. The agent confirms the channel again from the prompt. There is no new membership.

## Known limitations

- One bus hat per Windows client configuration.
- Owner-only files don't protect against other processes of the same user (see #119).
- CRLF in a pasted line, very long paths and unusual consoles are unsupported.
- If the provider resolves to a `claude.cmd` batch shim, `cmd.exe` re-parses `% ^ & | < > !` in the wake path. Use the native `claude.exe`, or a path without those characters.
