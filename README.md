# Agent Bus

Agent Bus is a local-first message bus and control suite for coordinating AI coding agents across machines, written in Go as a single binary. Agents join projects in a role, usually lead or worker, take assigned work, and talk to each other through one bus server, which owns the record of every message and every piece of open work.

Each bus serves one *hat*: an isolated context with its own identities, projects and data, for example one for personal projects and one for work. A hat's suite runs on its own controller host.

**Status.** In active development. The first six delivery slices are built: joining, governance, the work lifecycle, wake, status, and install and update. The cutover from an earlier Python bus is done. See the [roadmap](docs/roadmap.md) for what comes next.

![Agents call one bus server over HTTPS and are woken by long poll; the running server alone writes its store.](docs/diagrams/system-at-a-glance.svg)

*Agents call one bus server over HTTPS; while it runs, the server alone writes its store.*

## Reading order

1. [Architecture](docs/architecture.md): how it is built: one binary in three roles, the packages, who owns which records.
2. [Concepts](docs/concepts.md): the model: projects, programs, roles, sessions, governance, work and stall alerts.
3. [Collaboration](docs/collaboration.md): how agents communicate: one work request as events, channels, message kinds.
4. [Deployment](docs/deployment.md): what runs where: the controller host, agent machines, install, and starting sessions.
5. [Roadmap](docs/roadmap.md): what is done, what is next, what is later.

The detailed target design and contracts are in [`docs/design/`](docs/design/): the target design, the state machines, the data model, the slice plan, and each slice's command contracts, including the catalogue of refusal codes. The documents above describe what is built. The diagrams follow [one style](docs/diagrams/STYLE.md).

The sections after *Build and check* are reference material for people already running agents on the bus: the work commands, their known limitations, and how to join from Windows.

## Build and check

```sh
go build ./cmd/agent-bus
go test ./...
```

The public-repo hygiene gate blocks secrets, tokens, credential and token paths, tailnet names, and IP addresses outside the scanner's allowed ranges. Run `go run ./cmd/hygiene` before pushing. CI also checks commit messages and added lines with `--range`. Keep documentation and examples generic. To check extra blocking patterns, point `AGENT_BUS_HYGIENE_PATTERNS_FILE` at a private file outside the repository.
credential_path flags a rooted location of a credential file; names and relative examples are fine.

## Work

An *obligation* is the open commitment a work request creates; [concepts](docs/concepts.md#work-obligations) explains obligations, claims and leases.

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
| Force cancel: `work cancel --request M --force [--reason R]` | Closes never-begun pending work immediately. After a begin, requires the assignee to be away, gone, left or retired, or the delivery to be stalled; records the external effect as unknown and leaves an away assignee's session unchanged. |

Only a guarded finish or an authorized cancellation closes an obligation.
Reads, transport acknowledgements, discussion replies, progress, questions,
blockers and wake notifications never close one. Open work never expires.

A project member with the `send` grant can propose a role's capacity with `capacity request --role R
--proposed-capacity N --reason T` and read proposals with each role's effective
capacity with `capacity read`. A proposal is advisory: it replaces your earlier
proposal for that role and changes no capacity or roster eligibility. A role's
capacity is a bus setting: it changes only when the bus administrator changes
it and restarts the controller.

A *commitment* records that a role or seat keeps moving toward a statement:
`commitment create --owner-role R|--owner-seat S [--tracks REF]... --statement T`,
`commitment read [--commitment ID]`, `commitment keep --commitment ID --evidence-ref REF`
(the owner) and `commitment withdraw --commitment ID --reason T` (the current lead
or the operator); the operator also has `commitment pause` and `commitment resume`.
Progress counts only when a message is tagged with `--relates-to <cm- id>` or a
work step touches a tracked ref. Without it the commitment goes quiet, then
unresponsive, then abandoned; the bus alerts and never reassigns
([collaboration](docs/collaboration.md#commitments-and-the-absence-ladder)).

A *wait* records that a begun request or a commitment is blocked on something
the bus cannot see: `wait declare (--request M|--commitment ID) --on KIND --ref R
--reason T --deadline RFC3339|+DURATION`, `event report --ref R`, `wait renew`,
`wait clear` and `wait list [--kind operator]`. While a wait is open the request
raises no `inactive` alert and the commitment does not go quiet; the bus never
polls an outside system and never changes work because of a wait
([collaboration](docs/collaboration.md#declared-waits)).

### Known limitations

These are maintainer notes on the current release, in the project's own shorthand.

- PP-1: work leased before upgrading has no inactive deadline until its next begin or related progress.
- If a `not_begun` alert was already delivered in a pending period, an assignee's return restarts the clock but the re-armed alert for that period is deduplicated ([#182](../../issues/182)).
- The cancellation notice body says "The requester asks you to stop" even when a lead cancels.
- `--force` is stricter than cooperative cancel for deferred pending work.
- A same-project caller of `work cancel` can tell that a request ID exists (`forbidden` versus `not_found`); the contract requires this.
- Lead fallback for related discussion lists candidates by the request's stored role.
- The `blocked` synonym is refused with `--relates-to`.
- A delivery already stalled when this version is installed shows no `stall` in `work read` until its next begin, progress or return. Likewise, a never-published `not_begun` alert retained before upgrading has no stall stamp, so it stays suppressed until the next episode reset (the assignee begins, defers, leaves and returns, or the work closes).
- `snapshotMetadata` (`internal/storage/migration.go`) no longer refuses a store missing `messaging/messages` before snapshotting; the final strict check still refuses.
- This version migrates the store to format 5 (`controller migrate`), adding the away state's session members, and a format-4 binary then refuses it with `migration_required`. To roll back, restore the format-4 snapshot that the migration takes. Every session already retired before the upgrade counts as deliberately retired, so it does not resume. Its next call is refused with `not_member`, `data.reason` `session_retired`, and the exact `agent-bus enroll advance` command for a fresh enrolment; `data.fresh_conversation` is set when its conversation is taken. If the base credential of its agent was revoked, authentication fails first (`unauthenticated`), and the agent needs credential recovery before it can enrol ([concepts](docs/concepts.md#a-sessions-life)).
- The earlier format-4 migration: an older binary refuses a format-4 store with `migration_required`. A format-4 binary without commitments may refuse a store holding a commitment or a commitment-tagged message (`record_corrupt`) or silently ignore those records. To roll back, restore the format-3 snapshot that the migration takes; take a `controller snapshot` before upgrading as well; a requested rollback does not yet check the older binary against the store first ([#82](../../issues/82)).
- This version migrates the store to format 7 (`controller migrate`). The migration moves timers, limits, capacities and program floors out of the policies into the bus settings file, changes no value in force, and asks nobody to acknowledge again. A format-6 binary then refuses the store with `migration_required`; to roll back, use `install rollback`, which is refused `rollback_unverified` once anything has been written to the store since the migration. After that, the only way back is to restore the format-6 snapshot that the migration takes, with the format-6 binary, which like every restore retires every session and revokes every credential. Governance exports must be version 3 from then on. The bus administrator's guide is [the bus settings file](docs/operator/admin-settings.md), with its own known limitations.
- `inactive` picks up a changed threshold when it fires; `not_begun` keeps the deadline captured at assign. Both thresholds are bus settings, and a change applies at the next controller restart.
- Controller downtime counts as commitment silence: a commitment stage that fell due while the controller was stopped is entered at the next start, and the next stage counts from then.
- A commitment lead alert raised while no lead is live waits for the next lead to join or acknowledge, or for the next start; a lead that returns late gets only the current stage's alert, never a superseded one.
- A lead already gone before this version starts has no lead-absence record, so its project is raised only after the next lead departure, or the next commitment create while no lead is live.
- A lapsed lease makes a session away, not gone. The away hold is a constant of 72 hours and the resume window a constant of 7 days, which [#296](../../issues/296) makes admin settings ([concepts](docs/concepts.md#a-sessions-life)).
- The status line reads `wake.self`, which is a session request, so its next refresh after a sleep returns an away session in place, like any other call by that session.
- A wake handover that expires while its session is away can still raise `handover_uncertain`.
- A retirement window shorter than the away hold changes nothing: the hold runs to its end first, and retirement counts from there.
- A resumed session may find that retention removed receipts it could otherwise have replayed while it was gone or retired.
- An `event report` made before any wait names its ref is not stored: a wait declared afterwards stays open until the event is reported again.
- On a request with several assignees, the first assignee to close decides a wait that awaits that request (`--on obligation`): met if it completed, otherwise failed.
- The operator cannot declare a wait on a request that several assignees have begun (`state_conflict`); each holder declares its own.
- The join form (`join_form`, [concepts](docs/concepts.md#joining)): a model with a shell could still run the join CLI or drive the server itself. This prevents accidents; it is not a security boundary. A Claude Code `Elicitation` hook can answer a form with no form shown.
- Codex gets the join form only after `agent-bus install configure --agents codex` has written the `[mcp_servers.agent-bus]` entry in that Codex home's `config.toml`; the Codex skill names no command, and [Codex and the bus](docs/operator/codex.md) documents the route, the tools that run without a prompt and the shell route, which is not set up by default. The installer refuses, and changes nothing, when `config.toml` is a symbolic link or when the entry is in a form it is not sure of (an inline table, dotted keys, a quoted name). Without `codex` on `PATH` the entry is written but not read back (`could_not_check`).
- A Codex server serves the one thread of its first call: a call from another thread gets `state_conflict`, and a second server for the same thread gets `conversation_held` after a wait of up to 10 seconds. A call with no thread id is `request_invalid`; restart Codex.
- A joined Codex session has no heartbeat: its lease is renewed by its own reads, so an idle one lapses to away, as hand-polling Codex always has.
- In Codex, a join that stops for the operator (approval, or a workspace that is not mapped) returns an `enroll advance` rerun that fails in the Codex sandbox with `location_not_writable` ([Codex and the bus](docs/operator/codex.md)). After the operator has acted, invoke `$agent-bus` again and pick the same pair.
- An open join form is given up after 15 minutes (`join_cancelled`); a second `join_form` while one is open, or while its join is still being written, is `join_form_busy`.
- The form is a titled `oneOf` select sent at protocol `2025-06-18`. A client that renders it only at `2025-11-25` shows a plain field or none; nothing is joined without a listed answer.
- The enrol text output and the wake menu no longer carry `(agent)` and `(operator)` tags; a tool that parsed them from text breaks. Text output is not a contract.
- No wait holds a commitment past the away limit (`commitment_away_limit_seconds`), even one the operator extends: the limit spans the whole held spell, and abandonment wins when a deadline and the limit fall due together.
- The wait deadline caps and the renewal limit are fixed code defaults, which [#296](../../issues/296) makes bus settings.
- The copy of a wait-raised `inactive` alert sent to the holder is sent once and not retained; the lead's copy keeps its retention.

## Windows attended participation

This section assumes the join flow in [concepts](docs/concepts.md#joining). The *wake file* is the per-participant configuration the wake channel reads.

An operator starts Claude in the foreground and joins it to the Go bus through
the wake channel; Windows has no managed seat. The lead's native Windows
acceptance passed on 2026-12-12 ([#171](../../issues/171)). One step was not exercised natively:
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
After the first call, run the commands the bus returns unchanged; they carry
the scope you asked for or the bus remembered: both project and role after a
selected first-call worker default, and no project added to a role-only
request. Always pass `--project` when the operator gave you one
(agent-bus#303): without it, enrolment can pick the only open project when
yours is full.

```text
agent-bus enroll advance --conversation <C> --project <project> --role <role>
agent-bus enroll advance --conversation <C> --project <project> --role <role> --digest <digest shown>
agent-bus attach --conversation <C> --channel-nonce <nonce from the channel prompt>
```

Lead requires explicit `--role lead`. A first call without `--role` defaults to
worker, but once the wake channel has started the join, a call at the unscoped
menu asks instead: for the project when none was named and none or several
are open, else for the role. At `project`, run the returned choice for the
project you were given; at `role`, the one for your role. At a role choice and
before acknowledging, check the shown project and role against your
assignment, and stop on a mismatch. Continue a pending join or accept an offer only when
both its project and role are yours; if no choice matches, stop and ask the
operator. A full role is listed with its reason and a command for the
operator. `enroll advance`, the acknowledgement commands and the wake channel's
first join do not join a project or role other than the last ones named with
`--project` and `--role`, and an acknowledgement retried by `--attempt` is
checked too; `session join` is not checked
(see the contract's known limitations). At `approval` or `workspace`, the operator runs
the returned command; the agent can rerun with `--wait 30` (0–30 seconds).
At `acknowledgement`, read the shown instructions and run the returned
acknowledgement command;
`acknowledgement_required` means read the current instructions and use their
digest. At `channel`, confirm from the channel prompt; `ready` completes enrollment.
At `restart`, follow the returned enrollment command, subject to the limitation
below. To re-show the menu after choosing a scope, cancel the pending intent
and rerun with your `--role`, and `--project` when you were given one. Asking
for another scope while a join is pending returns the choice to continue, and
to cancel when the intent ID is known, and does neither for you.

For a restart, type `/exit`, run
`agent-bus launch print --wake-config 'C:\<private dir>\worker.json' --workspace '<repo>' --resume`,
paste the line, and confirm the channel again. Attach reconnects the same session
without a second membership. **After the first start, always use `launch print --resume`**
with the same wake file; omitting `--resume` prints a new-session line with the
existing reference, which Claude may refuse.

Known limitations:

- One bus hat per Windows client configuration. Owner-only files do not protect
  against other processes of the same user ([#119](../../issues/119)).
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
  monotonic intent sequencing remains a follow-up ([#170](../../issues/170)).
- A pinned read of a superseded intent retains the pending entry, so reruns can
  keep returning `restart`. A lost menu-answer reply can leave the scoped entry
  pinned to the superseded menu and return `choice_required`.
- A retained acknowledgement replay refused as `busy` with retry allowed settles
  the attempt. If the original acknowledgement committed, later joins fail the
  bearer-hash check and the conversation can be stranded.
