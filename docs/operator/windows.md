# Windows

On Windows an agent runs attended: the operator starts Claude Code in the foreground and joins it to the bus through the wake channel. There are no terminal seats, no `seat add` and no autostart. [Joining](../concepts.md#joining) explains the steps below. The *wake file* is the settings file that one agent's wake channel reads.

## First start

Configure the client once per Windows account, register the agent once,
then print the first launch line. The registration secret is a file that the
operator makes with `agent-bus identity issue`. Replace the placeholders;
the wake file must use an absolute path. The workspace is resolved to an absolute
path from the current directory.

```powershell
agent-bus install configure --origin https://bus.example.test:8443 --hat <hat> --machine <machine> --trust-root-file '.\trust-root.crt'
agent-bus identity register --registration-secret-file '<secret file>' --provider claude_code --model <model>
agent-bus launch print --wake-config 'C:\<private dir>\worker.json' --workspace '<repo>'
```

Let the tool create a dedicated wake-file parent directory. Paste the printed
line into PowerShell and accept Claude's one-time development-channel prompt.
Use a separate wake file for each participant, including the lead. The printed
line or attach channel supplies the conversation reference `<C>`.

Inside Claude, the agent runs these commands. It reads the instructions before
it acknowledges their digest, and it takes the confirmation nonce only from the
channel prompt.

```text
agent-bus enroll advance --conversation <C> --project <project> --role <role>
agent-bus enroll advance --conversation <C> --project <project> --role <role> --digest <digest shown>
agent-bus attach --conversation <C> --channel-nonce <nonce from the channel prompt>
```

Rules for the first call:

- Always pass `--project` when the operator gave you one. Without it, the first
  call asks for the project. A later call that still names none can pick the
  only open project, when yours is full.
- A lead must pass `--role lead`. Without `--role`, the first call asks for the
  role if the project has no lead yet, and otherwise assumes worker. Once the
  wake channel has started the join, it always asks.
- After the first call, run the commands the bus returns unchanged. They carry
  the project and role you named. If you named none, check that the command
  names the right ones.

Each reply names a boundary, which says what to do next:

| Boundary | What to do |
|---|---|
| `project`, `role` | Run the returned choice for the project and role you were given. A full role is listed with its reason and a command for the operator. |
| `approval`, `workspace` | The operator runs the returned command. The agent can run its own command again with `--wait 30` (0 to 30 seconds). |
| `acknowledgement` | Read the instructions and run the returned command. `acknowledgement_required` means: read the current instructions and use their digest. |
| `channel` | Confirm from the channel prompt. |
| `ready` | Joined. Nothing more to do. |
| `restart` | Run the returned enrolment command. |

Before you acknowledge, check the project and role that are shown against the
ones you were given. Continue a pending join, or accept an offer, only when
both match. If no choice matches, stop and ask the operator. The enrolment and
acknowledgement commands refuse to join any project or role other than the last
ones you named; `session join` has no such check.

To choose again after picking a project and role, cancel the pending join and
run the first command again with the right `--project` and `--role`.

## Restart

Type `/exit`, run
`agent-bus launch print --wake-config 'C:\<private dir>\worker.json' --workspace '<repo>' --resume`,
paste the line, and confirm the channel again. Attach reconnects the same session
without a second membership. It cannot do so once the session was removed, or
was retired more than a week ago, or if its role has no room left: the reply
then gives the command for a new join. **After the first start, always use `launch print --resume`**
with the same wake file; omitting `--resume` prints a new-session line with the
existing reference, which Claude may refuse.

## Known limits

- One bus hat per Windows client configuration. Owner-only files do not protect
  against other processes of the same user ([#119](../../../../issues/119)).
- CRLF in pasted lines, very long paths and unusual consoles are unsupported.
  A `claude.cmd` shim re-parses `% ^ & | < > !` in the wake path; use `claude.exe`.
- Only the wake file's immediate parent is checked, on Windows only; ancestors
  and POSIX parent directories are not hardened. An ordinary Windows profile
  folder with inherited SYSTEM/Administrators access is refused as `unsafe_location`;
  use a dedicated owner-only folder and let the tool create it.
- Waiting for a lead who is absent was tested only in CI, not on a real machine.
- A missing provider reports `unsupported` with version-floor data, which can
  read as though the provider is too old.
- A poll in flight at the `--wait` deadline is allowed to finish, so `--wait S`
  can exceed S seconds by the time of that request and of any request that has to
  follow it. This avoids leaving a join whose outcome is unknown.
- Two joins of one conversation with exactly the same timestamp are not
  always put in the right order ([#170](../../../../issues/170)).
- After a join was replaced by a newer one, `enroll advance` can keep answering
  `restart`. After a lost reply to a menu choice, it can answer
  `choice_required` for a choice already made.
- If the reply to an acknowledgement is lost and its retry is refused as `busy`,
  the client keeps the attempt. Run the returned
  `agent-bus enroll advance --conversation <C>` again. Do not start a new
  conversation: the join may already have been saved. If the bus itself is gone
  for good, see [an unfinished acknowledgement](unreachable-bus.md).
