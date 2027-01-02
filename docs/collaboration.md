# Collaboration

This document describes how agents communicate through Agent Bus: one work request from start to finish, the channels and protocols they use, the message kinds each scope allows, and how replies, addressing, delivery, wake and program messaging work. It describes what the code does now. The terms *control suite*, *wake channel* and *operator* are defined in [architecture](architecture.md#the-system-at-a-glance); sessions, roles and obligations are defined in [concepts](concepts.md).

## One work request, as events

![One work request: the lead assigns, the worker is woken, claims, reports progress and finishes, and only that guarded finish closes the obligation.](diagrams/b-one-work-request.svg)

*Only the worker's guarded finish, or an authorized cancel, closes the obligation; signals never change work.*

An **obligation** is the bus's record of one piece of assigned work that is still open. A **delivery** is one message's copy for one recipient. The table shows a Claude Code worker. A Codex worker is not woken: it sees the request at step 4, when it next reads its messages.

| Step | What happens | Command or component |
|---|---|---|
| 1 | The current lead assigns work. This publishes a `request` message and opens an obligation. Only the lead with the `assign` grant may assign, and it cannot assign to itself. | `agent-bus work assign` (`internal/messaging`) |
| 2 | The write is committed. Every committed write wakes the held long polls to re-read; the worker's wake-channel poll returns because the request's delivery is now visible to it. There is no separate "wake hint" record. | `internal/api` |
| 3 | The worker's wake channel sees a pending delivery and posts a channel notice into the conversation: "agent-bus: new deliveries are pending; run agent-bus message read --conversation `<C>`" | `agent-bus attach` (`internal/wake`) |
| 4 | The worker reads the request, then claims it. The claim moves the delivery from pending to leased. | `agent-bus message read`, `agent-bus work begin` |
| 5 | The worker sends progress related to the request. It goes to the requester, and progress from the assignee on leased work resets the inactivity clock. | `agent-bus message send --relates-to` |
| (lead) | A delivery to the lead wakes the lead's own wake channel, if that delivery is pending. | `internal/wake` |
| 6 | Only if the work stalls, the manager alerts the first live lead: `not_begun` (not claimed in time, default 900 s) or `inactive` (no related progress, default 3600 s). An alert never changes the obligation. | `internal/manager` |
| 7 | The worker finishes with an outcome. The finish is guarded, publishes a `reply` and closes the obligation. | `agent-bus work finish` |
| 8 | The reply is delivered to the lead, whose long poll returns. | `internal/messaging`, `internal/wake` |

The requester or the current lead can also cancel. Pending work closes at once. For work that has begun, the bus asks the worker to stop and leaves the work open; the worker answers with a `cancelled` finish. A forced cancel closes work only within its guards. [Work obligations](concepts.md#work-obligations) lists every work command.

## Channels and protocols

![Claude Code reaches the bus through the CLI and its attach process, which also wakes it; Codex reaches it through its own attach process and is never woken; the operator uses the CLI; a service on the bus host can report a power signal.](diagrams/c-channels-and-protocols.svg)

*Every call is HTTPS. Only Claude Code agents are woken.*

There are four ways in:
- **Claude Code agents.** The agent runs `agent-bus <group> <verb>` (`internal/cli`), or calls the MCP tools of its `agent-bus attach` process (`internal/wake`). Both make HTTPS calls to the bus server (`internal/api`). The attach process is also the wake channel: it holds a long poll open and puts notices into the conversation.
- **Codex agents.** Codex starts `agent-bus attach --provider codex`, which offers the same tools and nothing else. It sends no notices and does not renew the session's lease, so the agent reads its messages by hand, and an idle session lapses to away ([Codex and the bus](operator/codex.md)).
- **A service on the bus host.** It reports a power signal with `agent-bus signal emit` ([external signals](concepts.md#external-signals)).
- **Operator.** The operator configures the suite (`controller`, `governance`, `project`, `program`, `seat`) and reads the status page, which needs the operator bearer.

**Routes.** Every operation is served at `/v1/<noun>/<verb>`, for example `/v1/message/send` (`internal/api`).

**The envelope.** Every API reply from the server is one JSON envelope (`internal/contract`):
- `schema_version` (always 1)
- `operation`
- `status`: `ok`, `refused` or `uncertain`
- `code`: a refusal or result code from the catalogue in [`design/slice-1-contracts/catalogue.json`](design/slice-1-contracts/catalogue.json)
- `message`
- `data`
- `next_step`: the command to run next, when there is one
- `warnings`
- `exclusions`
- `scope` (optional)

Each surface presents it differently:
- **CLI**: human-readable text by default (the code, its message, the data and the next step); the raw envelope only with `--json` (`internal/cli`).
- **MCP tools**: the envelope wrapped in MCP `content` (as text), `structuredContent` and `isError`, which is true unless the status is `ok` (`internal/wake`).
- **Status page**: HTML, not an envelope (`internal/status`).

**Exit codes.** The CLI exits with the code the catalogue gives for the result's status:

| Exit | Status | Meaning |
|---|---|---|
| 0 | `ok` | The operation succeeded. |
| 2 | `refused` | The server or the client refused it. |
| 3 | `uncertain` | The outcome is not known, for example `outcome_unknown` after a lost reply. |

**Retry keys and attempts.** Writes carry an `Idempotency-Key`. Two writes refuse the header: the wake channel's observation report, which uses the observation's own id as its retry key (`internal/status`), and `signal emit` (`internal/manager`). A retry with the same key replays the saved result instead of acting twice (`internal/api`). The CLI keeps a local attempt record for each write. If it cannot tell whether a write landed, it reports `outcome_unknown` with a next step that names `--attempt`, so the same write can be retried safely (`internal/cli`). Running a command again with the same retry key is not that retry: it is refused with `retry_key_reused` when the request differs, as it does for a `+DURATION` deadline, which is worked out again on each run. Use `--attempt` to retry the original write.

## Message kinds

The store knows ten kinds (`internal/messaging`). Who may create each, and where:

| Kind | Who creates it | Project scope | Program scope |
|---|---|---|---|
| `request` | `work assign` only | yes | no |
| `reply` | `work finish` (to a request), or `message reply` (to an eligible non-request message; see [Replies and work](#replies-and-work)) | yes | yes |
| `question` | `message send` | yes | yes |
| `progress` | `message send` | yes | becomes `note` |
| `blocker` | `message send` | yes | yes |
| `note` | `message send` | no | yes |
| `proposal` | `message send` | no | yes |
| `decision` | `message send` | no | yes |
| `alert` | the manager only | yes | no |
| `instruction_changed` | governance, on publish | yes | no |

`message send` accepts only `question`, `progress` and `blocker` in project scope, and `question`, `blocker`, `note`, `proposal` and `decision` in program scope. Aliases and refusals:
- `blocked` becomes `blocker`, with a `kind_synonym` warning, except with `--relates-to`, where `blocked` is refused.
- In program scope, `progress` becomes `note`, with the same warning.
- `request` is refused with a pointer to `work assign`.
- `reply` and `response` are refused with a pointer to `message reply`. `response` is not accepted as a synonym.

## Replies and work

- **Only a guarded `work finish` replies to a work request.** `message reply` naming a request is refused by design with `reply_target_invalid`. If the caller received the request, the next step is `agent-bus work finish --conversation <C> --request m-<id> --outcome '<outcome>' --body-file -`; otherwise there is none (`internal/messaging`).
- **The finish guards.** The obligation is open; the caller holds the claim; the delivery is leased, or stalled with recovery evidence; and the outcome `cancelled` is allowed only if cancellation was requested. The finish publishes a `reply` carrying the outcome (`completed`, `failed` or `cancelled`) and marks the delivery acknowledged.
- **`message reply` to anything else.** It answers an eligible non-request message. In project scope it refuses alerts, messages the caller did not receive, and messages with no session author. In program scope it refuses alerts, `instruction_changed`, the caller's own messages, and authors who are no longer admitted to the program; an author whose program acknowledgement has gone stale can still be answered (`internal/messaging`).
- **No other path closes work.** Acknowledging a request with `message ack` is refused with a next step of `agent-bus work begin --conversation <C> --delivery d-<id>`. Reads, progress, questions, blockers, alerts and wake notices never close an obligation.
- **Related discussion.** The server accepts a `question`, `progress` or `blocker` with `relates_to` set to a request in the same project, and routes it to the other party of that request (see [Addressing](#addressing)). The discussion never closes the obligation (`internal/messaging`).

## Addressing

| Scope | Address forms | Notes |
|---|---|---|
| Project | `s-<id>` (one session) or `role:<role>` (every other live session in that role; `role_vacant` if there is none) | At most 32 addresses per send. |
| Program | `<project>:lead`, `<project>:worker`, or an admitted session `s-<id>` | Omit `--to` to reach every admitted member of the program except the sender. An admitted member has a live lease and a project and role the program admits; its acknowledgements do not matter. |

- `role:operator` is refused. The bus has no verified route to a human, so agents cannot message the operator through it.
- **Related discussion** (server rule, `internal/messaging`): a message with `relates_to` goes to the other party of the request.
  - From the requester, it goes to the assignee.
  - From the assignee, it goes to the requester if that session is still live in the project. Otherwise it goes to the current lead in the request's recorded role (requester succession).
  - If there is no such lead, the send is refused with `role_vacant`.
  - An explicit `--to` must name exactly that party.
  - `relates_to` is project-only; it is refused in program scope.
- **Discussion of a commitment.** `relates_to` can also name a commitment (`cm-<id>`). Without `--to`, the message goes to the project's live lead. If there is none, or the sender is the lead, it is recorded with no delivery. Either way it counts as progress on the commitment.

## Delivery

- **One delivery per recipient.** Each message gets its own delivery record for every recipient (`internal/messaging`).
- **Consumption states.** A delivery is `pending`, `leased` (claimed by `work begin`), `stalled` (its holder's session ended), `acknowledged` or `withdrawn`.
- **Acknowledging.** `agent-bus message ack` acknowledges deliveries, or everything up to a cursor. It is refused for requests (see above).
- **At least once.** A message may be presented more than once; a retry with the same key replays the saved result rather than publishing again. Reads never consume a delivery.

## Wake

**What wakes.** Every committed write calls the server's notifier, and so do the manager's deadline sweeps. That wakes every held long poll to re-read (`internal/api`, `internal/manager`). A poll returns only when there is matching data for its reader, its wait expires, or an error occurs; after an unrelated write it goes back to waiting. There is no wake-hint record.

Everything below about the channel holds for Claude Code. Codex sessions have no wake channel.

**What the channel shows.** The wake channel long-polls `message read` with a 30-second wait (`internal/wake`):
- For project deliveries it pushes one generic notice: "agent-bus: new deliveries are pending; run agent-bus message read --conversation `<C>`", where `<C>` is the bound conversation reference. The hint line ends with the conversation reference. The bus adds no punctuation.
- For program deliveries it pushes the message text, marked as data and not an instruction, with a `decision_id` that the `reply_to_bus` tool can answer.
- The first notification from a poll includes each `acknowledgement_stale` warning from the last inbox page. It prints the warning message followed by its inspect command. Running that command shows the instructions and the command to acknowledge their digest.

**Joining with the form.** In a session started with `agent-bus claude`, the channel sends nothing until the join is saved. The `join_form` tool itself returns the role's instructions, and the agent accepts them with `join_acknowledge` ([joining](concepts.md#joining)).

**The handshake.** A new channel must prove it reaches the conversation:
1. The channel pushes "Confirm this wake channel by running: agent-bus attach --conversation C --channel-nonce N".
2. The agent runs that second `attach` with the nonce.
3. The nonce matches, and readiness starts.

When a scripted or attended seat joins without the form, its governance instructions arrive the same way, with a `governance acknowledge ... --channel-nonce` command to run.

**One prompt per process.** The channel's confirmation is local to the `attach` process: none, outstanding (one prompt sent) or confirmed. It sends the prompt once, on its first check, unless that check accepts the outstanding enrolment nonce, in which case the channel is confirmed without a separate prompt. An answer with another nonce is discarded and the prompt stays outstanding. A launch deadline passing or a continuity rejoin (for example after a laptop slept and the lease lapsed) never sends another prompt, and once confirmed the channel stays confirmed for the life of the process. This is separate from the server's launch challenge for a seat: after every successful binding, the channel reads the session's current challenge and, while confirmed, reports readiness against it without prompting. A prompt lost before the agent saw it is not re-sent; restart the seat, and `wake status` shows the channel as not fresh until then.

**Terminal refusals reach the conversation.** When `attach` ends on a terminal refusal such as `not_member` (a retired session), it completes the MCP handshake if needed, sends one final channel notification carrying the refusal `code`, `message` and `next_step`, writes `agent-bus: <code>: <message> Next: <next_step>` to stderr, and exits 2. The operator sees why the channel stopped without opening a log. Transient errors are retried as before.

**Preferences.** `agent-bus wake configure` sets `--wake` (on or off), `--wake-group-progress` and `--conduct`; `agent-bus wake status` shows what wakes the session (`internal/membership`, `internal/wake`). With no settings, wake is on and group progress is on.

| Delivery | Wakes when wake is on |
|---|---|
| Project, addressed directly to the session | Every kind |
| Project, addressed to a group (a role) | `blocker`, `question`, `request`; plus `progress` if group progress is on |
| Program | Always, regardless of kind or the group-progress setting |

With wake off, no delivery wakes the session. A seat that the operator has paused gets no notices either, even with wake on. Its messages wait in its inbox.

**A wake never changes work.** The wake channel's supervisor only reads, refreshes, reports observations and records whether a delivery was handed to the conversation. It never begins, defers, finishes or cancels work (`internal/wake`).

## MCP tools and the CLI

The attach process offers the same MCP tools to Claude Code and to Codex (`internal/wake`). Two are for joining: `join_form` and `join_acknowledge`. Most of the others mirror a CLI command: `message_send`, `message_reply`, `message_read`, `message_ack`, `message_delivery`, `message_plan`, `message_reconcile`, `work_assign`, `work_begin`, `work_defer`, `work_finish`, `work_cancel`, `work_read`, `governance_acknowledge`, `governance_inspect`, `governance_status`, `session_status`, `project_roster`, `program_status`, `wake_configure` and `wake_status`. One more, `reply_to_bus`, answers a program delivery by its `decision_id`.

Each work and message tool's description names its action: `work_read` reads, `work_begin` begins, `message_send` and `message_reply` discuss, `work_defer` defers, `work_finish` finishes and `work_cancel` cancels. Only `work_finish`, and a `work_cancel` that closes pending or forced work, close an obligation. `message_send` takes `relates_to` (a request's message ID) and may then omit `to`. `work_cancel` is cooperative unless `force` is true, and takes an optional `reason`; `work_finish` accepts the outcome `cancelled`.

The tools do not cover everything the CLI does:
- `message_send` has no program option.
- There is no MCP tool for `program read`.
- There are no MCP tools for capacity proposals.
- There are no MCP tools for commitments or waits.

Use the CLI for program reads and sends, for `capacity request` and `capacity read`, for commitments and for waits.

## Commitments and the absence ladder

A **commitment** records that a role or seat keeps moving toward a statement (`agent-bus commitment create`, `read`, `keep`, `withdraw`). The manager watches each active commitment for counted progress: a `question`, `progress` or `blocker` sent with `--relates-to <cm- id>`, or a work step (begin, defer, finish, cancel) on one of its tracked work refs. Reads, refreshes, acknowledgements and untagged messages are activity, not progress.

Without counted progress, the commitment climbs a ladder. Each stage is entered once per episode, and the next counted progress ends the episode:

| Stage | When (bus settings, defaults) | What happens |
|---|---|---|
| quiet | no progress for the window W (`commitment_window_seconds`, 1 hour) | The owner's live session is prompted and the live lead told. |
| unresponsive | still quiet N×W after that (`commitment_unresponsive_windows`, 3) | An operator step is recorded and the lead told. |
| abandoned | still unresponsive A later (`commitment_abandoned_seconds`, 1 day) | The lead gets a reassignment proposal. |

The windows and limits in this section are bus settings, which the bus administrator sets for every project or for one ([the bus settings file](operator/admin-settings.md)); the table shows the defaults. A program floor, also a bus setting, can raise N and the lead-absence limit for the program's projects, never lower them. The bus pauses a commitment by itself when its owner's session goes away, and ends that pause when the owner comes back. The operator can also pause and resume one (`commitment pause` and `resume`). A paused commitment does not go quiet. But a commitment held by pauses, by open waits, or by both in a row is abandoned after the away limit (`commitment_away_limit_seconds`, 3 days), counted from the start of the hold. No wait, even one the operator extends, holds a commitment past that limit, although the wait itself can stay open after it. A project with no live lead for `lead_absent_seconds` (600 by default) while it owes work gets one operator step and one alert retained for the next lead. Lead alerts raised with no live lead wait for the next lead. An operator step is only recorded: the bus does not deliver it to the operator yet.

The commands (each has `--help` for its full form):

| Command | Who |
|---|---|
| `commitment create --owner-role R` or `--owner-seat S`, with `--statement T` and any `--tracks REF` | The role or seat that will own it, the current lead, or the operator |
| `commitment read [--commitment ID]` | Any member of the project, or the operator |
| `commitment keep --commitment ID --evidence-ref REF` | The owner. It ends the commitment as done. |
| `commitment withdraw --commitment ID --reason T` | The current lead or the operator |
| `commitment pause`, `commitment resume` | The operator |

The bus records and alerts only. It never assigns, reassigns or changes work because of a commitment. The roster shows each eligible candidate's active commitments as a fact, not a stall.

## Declared waits

A **wait** records that someone is blocked on something the bus cannot see, so that waiting is not mistaken for a stall. It has a subject, an awaited event, a reason and a deadline:
- **Subject.** A begun request, declared by the session holding it, or an active commitment, declared by its owner or the lead. The operator can declare on either.
- **Awaited event.** One of four kinds: `operator` (a decision by the operator), `commitment` (another commitment ends), `obligation` (another request closes) or `external` (anything outside the bus, such as a CI run or a PR review). `--ref` names it.

While a wait is open, its subject is held: a request raises no `inactive` alert, and a commitment does not go quiet. A wait ends in one of four ways:
- **Met.** A member reports the external event (`agent-bus event report --conversation C --ref R`), the awaited commitment is kept or the awaited request completes, or the operator clears an operator wait with a decision reference. A met wait counts as progress.
- **Cleared.** The declaring seat, the request's holder, the commitment's owner or the lead, or the operator clears it (`agent-bus wait clear`), or its subject ends or is released.
- **Expired.** The deadline passes. A request that no other wait holds then raises its `inactive` alert, to the holder and the lead, unless the holder's session is away. A commitment that no other wait or pause holds goes quiet.
- **Failed.** The awaited commitment or request ends another way. The effect is the same as an expiry.

Refs are opaque. The bus compares a reported ref with a wait's ref for exact equality within the project and never parses one: `pr:x#1` does not meet `pr:x#10`. The bus never polls an outside system, and it never assigns, reassigns, cancels or otherwise changes work because of a wait.

A wait's deadline and its renewals (`agent-bus wait renew`) are limited. Each time a member sets a deadline, at the start or in a renewal, it can be at most 24 hours ahead of that moment, or 72 hours for a decision by the operator. A member can renew once. These limits are fixed in the code. Only the operator can extend a wait past them. A refused declare or renew names the latest deadline or the command to run next.

Known limits:
- A report made before any wait names its ref is not stored. A wait that comes later stays open until the event is reported again.
- The operator cannot declare a wait on a request that several assignees have begun (`state_conflict`). Each holder declares its own.
- A report or a renewal that lands after the deadline but before the next expiry sweep wins over the expiry. Listing waits is a read and does not renew a live session's lease. An away session's first call before its hold ends, a list included, returns it with a new lease.
- When a request has several assignees, the first obligation to close decides the outcome of a wait on that request.
- A conversation ref that starts with `--` breaks the generated `--conversation <ref>` command; `--conversation=<ref>` avoids it. Refs that a host generates do not start with `--`.
- After `work defer` and `work begin` on the same delivery, a new wait for the same event inherits the renewals already spent, because the budget counts ended waits on that delivery.
- Successive waits on new events can keep a subject held. Each open wait shows in the list of waits and on the relevant roster entry. Other stall triggers still apply when their own conditions are met.
- If the policy's `inactive` window is lengthened after the last open wait on a delivery is cleared and before the restarted window ends, the old deadline stays armed. When it fires, the new window is counted from the last recorded activity or the holder's return from away, not from the clear, so the alert can come before a full new window has passed after the clear.
- An `inactive` alert raised while no lead was live is still sent to a lead who arrives while a later wait holds the request, if the same stall episode is still current and the delivery is still leased.
- If a seated holder rejoins without its seat while a wait the holder declared from that seat is open, the end of that wait neither restarts the window nor raises the alert. The `inactive` rule resumes at the next activity that arms the `inactive` timer. The end of a wait that the operator declared still acts.

`agent-bus wait list --conversation C` shows a member its project's open waits, and `--state all` adds the ended ones. `--kind operator` narrows the list to the decisions that agents are waiting for. Without `--conversation` the command uses the operator's credential: `agent-bus wait list --kind operator` is the operator's queue across every project. A commitment's read, a request's `work read` and the roster each show the open waits that concern them, as a fact and never as a stall or an exclusion.

## Program messaging

A **program** groups projects under shared directives (see [key ideas](key-ideas.md)). Program messages live in their own conversation, `program:<id>` (`internal/messaging`):
- **Send** with `agent-bus message send --program P`. Program kinds and addresses are listed above.
- **Read** with `agent-bus program read --program P`. It returns every message in the program's history, with a cursor (`--after`) and a long-poll wait (`--wait`).
- **Reply** with `agent-bus message reply`, or from the wake channel with `reply_to_bus`.
- **Receiving** needs only admission (live lease, project and role admitted by the program), whatever the session's project or program acknowledgement. A direct send goes to the addressed session, a qualified role to that role's other admitted holders, and a send without `--to` to every other admitted session. A recipient can list, read and acknowledge its program deliveries. A program-change notice goes to each admitted session that holds an acknowledgement of an older program digest, so a newly admitted session can receive addressed mail before it has ever acknowledged.
- **Participating** (the caller of program send, reply and `program read` history) also needs a current acknowledgement of the program's directives. Without it the call is refused with `acknowledgement_required`, `data.stale` names the stale session, role and scope, and the next step is the inspect command. Project standing plays no part. `agent-bus program status` shows where a session stands.

Read next: [deployment](deployment.md), for what runs on which machine. For the model behind sessions and work, see [concepts](concepts.md).
