# Agent Bus

Agent Bus is a local-first message bus and control suite for coordinating AI coding agents across machines, written in Go. It is in early development. See [the design docs](docs/design/).

```sh
go build ./cmd/agent-bus
go test ./...
```

The public-repo hygiene gate blocks secrets, tokens, credential and token paths, tailnet names, and IP addresses outside the scanner's allowed ranges. Run `go run ./cmd/hygiene` before pushing. CI also checks commit messages and added lines with `--range`. Keep documentation and examples generic. To check extra blocking patterns, point `AGENT_BUS_HYGIENE_PATTERNS_FILE` at a private file outside the repository.
credential_path flags a rooted location of a credential file; names and relative examples are fine.

## Work

Use `work read` to inspect obligations, then `message read` for the request and
related discussion. Reads do not consume work. Stall alerts report work that is
not begun, inactive, held by a lost holder, or assigned to a gone assignee; they
never reassign or re-execute it.

### Work actions

| Action | Effect on the obligation |
|---|---|
| Read: `work read`, `message read` | Inspect without closing or beginning work. |
| Begin: `work begin` | The assignee takes the execution claim; the obligation stays open. |
| Discuss: `message send --relates-to M` | Send `question`, `progress` or `blocker` to the other party; never closes work. Only related progress from the assignee on leased work resets inactivity. |
| Defer: `work defer --delivery D --no-external-effect` | The current holder declares no external effect started; returns work to pending, restarts the not-begun clock and retains the open obligation and capacity reservation. |
| Finish: `work finish --request M --outcome completed\|failed\|cancelled` | The assignee closes with its honest outcome under claim and recovery guards. `cancelled` requires a recorded cancellation request. |
| Cancel: `work cancel --request M [--reason R]` | The current requester or current lead closes pending work immediately; for leased or stalled work, requests cooperative cancellation and leaves the obligation open. |
| Force cancel: `work cancel --request M --force [--reason R]` | Closes never-begun pending work immediately. After a begin, requires the assignee to be gone, left or retired, or the delivery to be stalled; records the external effect as unknown. |

Only a guarded finish or an authorized cancellation closes an obligation.
Reads, transport acknowledgements, discussion replies, progress, questions,
blockers and wake notifications never close one. Open work never expires.

### Known limitations

- PP-1: work leased before upgrading has no inactive deadline until its next begin or related progress.
- After an assignee returns, a `not_begun` alert already fired in that pending period dedupes the re-armed one; if that alert was retained for want of a lead, it can publish when a lead arrives before the restarted deadline (#182).
- The cancellation notice body says "The requester asks you to stop" even when a lead cancels.
- `--force` is stricter than cooperative cancel for deferred pending work.
- A same-project caller of `work cancel` can tell that a request ID exists (`forbidden` versus `not_found`); the contract requires this.
- Lead fallback for related discussion lists candidates by the request's stored role.
- The `blocked` synonym is refused with `--relates-to`.
- The MCP `message.send` tool does not yet accept `relates_to`; use the CLI (#182).
- Capacity proposals and work-read facts are not in this release (#182).
- `snapshotMetadata` (`internal/storage/migration.go`) no longer refuses a store missing `messaging/messages` before snapshotting; the final strict check still refuses.
- `inactive` picks up a policy threshold change when it fires; `not_begun` keeps the deadline captured at assign.

## Windows attended participation

An operator starts Claude in the foreground and joins it to the Go bus through
the wake channel; Windows has no managed seat. The lead's native Windows
acceptance passed on 2026-12-12 (#171). One step was not exercised natively:
a worker waiting for an absent lead, which CI vectors cover. See the
[command contracts](docs/design/slice-1-contracts/surfaces.md) for details.

After the existing base-identity registration, configure the client once per
Windows account, then print the first launch line. Replace the placeholders;
the wake file must use an absolute path. The workspace is resolved to an absolute
path from the current directory.

```powershell
agent-bus install configure --origin https://bus.example.test:8443 --hat <hat> --machine <machine> --trust-root-file '.\trust-root.crt'
agent-bus launch print --wake-config 'C:\<private dir>\worker.json' --workspace '<repo>'
```

Let the tool create a dedicated wake-file parent directory. Paste the printed
line into PowerShell and accept Claude's one-time development-channel prompt.
Use a separate wake file for each participant, including the lead. The printed
line or attach channel supplies the conversation reference `<C>`.

Inside Claude, run the following, reading the instructions before acknowledging
the displayed digest. Take the confirmation nonce only from the channel prompt.

```text
agent-bus enroll advance --conversation <C>
agent-bus enroll advance --conversation <C> --digest <digest shown>
agent-bus attach --conversation <C> --channel-nonce <nonce from the channel prompt>
```

At `project` or `role`, rerun with the chosen `--project` or `--role`; lead
requires explicit `--role lead`. At `approval` or `workspace`, the operator runs
the returned command; the agent can rerun with `--wait 30` (0–30 seconds).
At `acknowledgement`, read and acknowledge the shown instructions;
`acknowledgement_required` means read the current instructions and use their
digest. At `channel`, confirm from the channel prompt; `ready` completes enrollment.
At `restart`, follow the returned enrollment command, subject to the limitation
below. To re-show the menu after choosing a scope, cancel the pending intent or
pass the new scope explicitly; an unscoped rerun returns the pending choice.

For a restart, type `/exit`, run
`agent-bus launch print --wake-config 'C:\<private dir>\worker.json' --workspace '<repo>' --resume`,
paste the line, and confirm the channel again. Attach reconnects the same session
without a second membership. **After the first start, always use `launch print --resume`**
with the same wake file; omitting `--resume` prints a new-session line with the
existing reference, which Claude may refuse.

Known limitations:

- One bus hat per Windows client configuration. Owner-only files do not protect
  against other processes of the same user (kentonium3/agent-bus#119).
- CRLF in pasted lines, very long paths and unusual consoles are unsupported.
  A `claude.cmd` shim re-parses `% ^ & | < > !` in the wake path; use `claude.exe`.
- Only the wake file's immediate parent is checked, on Windows only; ancestors
  and POSIX parent directories are not hardened. An ordinary Windows profile
  folder with inherited SYSTEM/Administrators access is refused as `unsafe_location`;
  use a dedicated owner-only folder and let the tool create it.
- A missing provider reports `unsupported` with version-floor data, which can
  read as though the provider is too old.
- The controller's Task Scheduler service token is unchanged.
- A poll in flight at the `--wait` deadline is allowed to finish, so `--wait S`
  can exceed S seconds by up to one request timeout. This deliberately avoids
  leaving an uncertain join.
- Intent ordering handles known same-timestamp ties only; store-assigned
  monotonic intent sequencing remains a follow-up (kentonium3/agent-bus#170).
- A pinned read of a superseded intent retains the pending entry, so reruns can
  keep returning `restart`. A lost menu-answer reply can leave the scoped entry
  pinned to the superseded menu and return `choice_required`.
- A retained acknowledgement replay refused as `busy` with retry allowed settles
  the attempt. If the original acknowledgement committed, later joins fail the
  bearer-hash check and the conversation can be stranded.
