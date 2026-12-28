# Concepts

This document explains the model agent-bus is built on: who is on the bus, how a conversation joins, a session's life, where definitions live, and how work is assigned, tracked and closed. It describes the code on `main`, not the design intent. The processes and packages named here are introduced in [architecture](architecture.md).

## Who is on the bus

![The operator runs one control suite per hat; programs group projects; a project admits lead and worker sessions by role; each live session is one provider conversation run by an agent.](diagrams/a-who-is-on-the-bus.svg)

*A conversation has at most one live session, in one project and role.*

| Term | What it is | Package |
|---|---|---|
| **Operator** | The human who runs the suite: configures it, approves joins that need approval, and reads status. Commands that need the operator credential are marked "operator" below. | `internal/identity` |
| **Control suite** | One bus server and its store, run for one *hat* (one isolated context with its own identities and data). The store is stamped with the hat and the bus origin, and every credential is scoped to that origin and hat. | `internal/install`, `internal/identity` |
| **Project** | The unit of collaboration. Its definition (roles, instructions, grants) comes from governance; see [where definitions live](#where-definitions-live). | `internal/governance` |
| **Role** | A named place in a project. Each role has a needs-approval flag, instructions and grants. Its limit (how many sessions may hold it) and its capacity (how much open work it may hold) are bus settings, which the bus administrator sets. `lead` is special: the current lead assigns work and receives stall alerts. `worker` is the default role that `agent-bus enroll advance` offers. | `internal/governance` |
| **Program** | A group of projects, with its own directives, a digest and an optional role filter per project. | `internal/governance` |
| **Agent** | A registered agent record: machine, provider (`claude_code` or `codex`), model, up to 16 declared capabilities, and a base credential. | `internal/membership`, `internal/identity` |
| **Conversation** | One provider conversation (for example, one Claude Code chat) on an agent machine, identified by a conversation reference. | `internal/membership` |
| **Seat** | A named slot for one session: a project, a role, a machine, a backend (`terminal`, `hosted` or `attended`) and a provider, plus the workspace, the conversation and the standing role approval the operator recorded for it. `agent-bus seat add` creates one; see [deployment](deployment.md#adding-a-seat-with-one-command). A join from a session creates one too, a *join seat*, whose id is the agent's name; see [agent names](#agent-names). | `internal/membership` |
| **Session** | A conversation's membership of one project in one role. It records the agent, the conversation reference, project, role, state, presence, lease and retire deadlines, incarnation, seat and wake preferences. Machine, provider and capabilities are read from the agent record, not copied. | `internal/membership` |

**One live session per conversation.** A conversation has at most one live session at a time. A join from a conversation that already has one is refused with `state_conflict`.

**Program admission.** A program admits a session when the session's project is in the program and, if the program lists a role filter for that project, the session's role is in that filter. A project with no filter entry admits every role (`internal/governance/admission`).

Environments are not records. Where things run is covered in [deployment](deployment.md).

## Joining

Joining is a *join intent*: a separate record that walks a conversation through a series of boundaries. `agent-bus enroll advance` drives it and says, at each boundary, who must act next (`internal/cli`, `internal/membership`). The boundaries, in order:

1. **Project or role.** The operator picks the project and role in a form that the bus's own server shows (MCP elicitation). The agent only triggers it: it calls the `join_form` tool when the operator invokes agent-bus, with `/agent-bus` in Claude Code or `$agent-bus` in Codex. A scripted or attended seat that was given its project and role joins by command instead, as before.
2. **Workspace.** The operator maps the conversation's workspace to the project, unless a mapping already exists.
3. **Approval.** The operator approves the join, only if the role needs approval.
4. **Acknowledgement.** The agent reads the role's instructions and acknowledges their exact digest. This creates the session, in state idle, mints its session credential and closes the intent as joined. This first acknowledgement is required; later ones are advisory (see [standing](#where-definitions-live)).
5. **Channel.** The agent confirms its wake channel by running `agent-bus attach` with the nonce from the channel's prompt. Each wake-channel process sends at most one such prompt (see [collaboration](collaboration.md#wake)).
6. **Ready.** The wake channel reports the session ready. Nothing more to do.

If an intent is cancelled, expires or is superseded, `enroll advance` offers `restart` to begin a new one.

**The join form.** The form lists every project and role that is accepting agents, and names the ones that are not. It is shown even when there is only one choice. Cancelling or declining it joins nothing, and so does a session that cannot show a form. After the operator submits, the agent reads the role's instructions and acknowledges them with the `join_acknowledge` tool (`internal/wake`).

- **Claude Code.** The form needs the bus's server in the session, so the operator starts the session with `agent-bus claude`. In a plain `claude` session the tool does not exist and nothing is joined.
- **Pairs that are not accepting.** The form names each one with its reason: "taken" (the lead role has no free place), "full" (a role other than the lead is at its limit), "project full" (the project is at its seat maximum, which comes before the first two) or "name too long" (the agent's next name for that pair would be longer than 48 characters). A fifth reason, "not open", is reserved and nothing produces it yet.
- **Codex.** The form needs the bus's server entry in the Codex home. The operator sets it up once for each Codex home with `agent-bus install configure --agents codex`, with the same options as the profile's first `install configure`. It installs the skill and writes exactly the `[mcp_servers.agent-bus]` entry of that home's `config.toml`, keeping every other byte; an entry of the retired Python bus is replaced, with a backup of the whole file. Restart Codex afterwards. `install configure` also pre-approves the everyday bus tools, so they run without a prompt; `wake_configure` is not among them ([Codex and the bus](operator/codex.md)). A Codex session reads its inbox during its turn and has no wake channel, so its join ends at hand polling, not at boundaries 5 and 6.

**What the form does not do.** A model with a shell could still run the join CLI or drive the server itself. This prevents accidents; it is not a security boundary. A Claude Code `Elicitation` hook can also answer a form with no form shown. The same holds for names and the limits: the form keeps an agent from joining a full project by accident, and the server refuses the join by command too, but neither makes the form a security boundary.

### Agent names

A join from a session, through the form or by command, names the agent. The acknowledgement that creates the session also creates an attended seat for it, the *join seat*, and the seat's id is the agent's name:

```
<machine>-<project>-<role>-<N>
```

For example, the second worker that joins project `vikunja` from machine `office4` is `office4-vikunja-worker-2`. The name is reported as `session.seat`, the roster and `session status` show it, and `agent-bus enroll advance` prints it as `Agent name: <name>`. A conversation started with `agent-bus start --seat <seat>` is not given a second name: it keeps the seat the operator made.

- **The name stays with its conversation.** The same conversation keeps its name while it is away, when it rejoins with `agent-bus session join --conversation <C>`, and when it resumes after a rule retirement inside the resume window.
- **A fresh conversation is a new agent.** It gets the next number. There is no choice to resume or take over another agent's name.
- **Numbers are never reused.** The bus keeps the highest number given for each project and role. An agent that leaves or is removed keeps its number for good.
- **A name must fit 48 characters.** A pair whose next name would be longer is refused `seat_name_too_long` by command, and nothing is joined. [The name arithmetic](design/admin-settings.md#agent-names-and-the-48-character-limit) shows how the three names add up.
- **A name adds no authority.** A named agent can own a commitment under its own name, and nothing more: it gets no right over another agent's records, and its name does not stand in for the lease on a piece of work.
- **The operator cannot hand a name on.** `agent-bus seat configure` of a join seat is refused with `state_conflict`, except to remove it, and so is a `start` of a vacant one. `agent-bus seat list` leaves join seats out; `agent-bus seat list --all` shows them.

**A seat answers the first three boundaries.** A conversation started with `agent-bus start --seat <seat>` joins under the seat's launch. The project and role come from the seat, and so does the workspace when the seat records one. If the role needs approval and the operator recorded a standing role approval on the seat (`seat add` does), governance issues an ordinary approval for that one launch, with the seat as its basis, and the join does not stop. Without it, the join waits for the operator as before. The agent still acknowledges its instructions and confirms its channel itself (`internal/membership`, `internal/governance`).

**One seat per conversation.** A seat records the one conversation it starts. A conversation that another seat records or has reserved is refused with `state_conflict`.

A seat's state has operator-facing names: `vacant` reads as *requested*, `starting` as *launched* and `ready` as *enrolled*. `agent-bus seat status --seat <seat>` shows the name as `phase`, with the state of the seat's session. The states themselves are in [state machines](design/state-machines.md#seat).

## A session's life

![Joining is an intent flow that ends in a session; a session whose lease lapses is away and keeps its claims until the hold ends, returns in place on its next call, becomes gone at the hold's end or at a confirmed stop, and resumes through session join from away, gone or a rule retirement within the resume window; a live or away session can leave, and a live, away, gone or rule-retired session can be retired deliberately.](diagrams/e-a-sessions-life.svg)

*There is no "joining" session state; joining is the intent flow.*

| State | Meaning |
|---|---|
| `idle`, `working` | Live. The state follows the session's presence: `work begin` sets working, and releasing the last claim sets idle. |
| `away` | The lease lapsed without a confirmed stop. The session keeps its role's slot, its conversation, its seat and its leased claims until the hold ends, and its next call returns it in place. |
| `gone` | The away hold ended, or the session stopped for certain. Its claims stall and its pending work is flagged. The session can still resume. |
| `left` | The session left with `agent-bus session leave`. |
| `retired` | *By rule*: the retire deadline passed. The session can resume within the resume window if its role's slot and its conversation are free. *Deliberately*: the session was removed (`session remove`), its base credential was revoked, or a restore retired it. It never resumes. A session retired before the format-5 upgrade counts as deliberately retired. |

- **Lease.** A live session holds a lease. `agent-bus session refresh` and successful reads renew it (`internal/membership`).
- **Timers.** The project's timers (lease, heartbeat, observation interval, retirement and stall windows) are bus settings, not governance. The bus administrator sets them in the bus settings file, and the server reads that file once, at its start, so a change applies at the next restart ([the bus settings file](operator/admin-settings.md)). Every refresh response and every continuity rejoin carries the project's current timers as `expiry`, and the wake channel's supervisor picks up a change within one heartbeat, without an acknowledgement.
- **Expiry.** When the lease expires, the session becomes away. Nothing stalls: its claims stay leased and its pending work is not flagged. The lead gets one `session_away` note. The away hold runs from the lapse: it is a constant of 72 hours, which [issue 296](../../../issues/296) makes an admin setting. At the hold's end the session becomes gone, with the effects gone has always had: every claim it holds on leased work becomes stalled, its pending work is flagged `assignee_gone`, and its retire deadline counts from the hold's end. At the retire deadline it becomes retired (`internal/membership`, `internal/manager`). Leaving (`session leave`) or being removed has the gone effects at once, also from away.
- **Resume.** Before the hold ends, the session's own next call returns it in place: the state returns to idle, a new lease starts, and the credential and the incarnation stay the same. Any session call does this, including a read. `agent-bus session join --conversation <C>` resumes an away session, a gone session, or a session retired by rule within the resume window. The resume window is a constant of 7 days from the retirement, which [issue 296](../../../issues/296) makes an admin setting. A join keeps the session's identity: the state returns to idle, the incarnation goes up by one and the session credential is rotated. A stale acknowledgement does not hold up the join: the session resumes, the join itself never marks the acknowledgement current, and the session is reminded to re-acknowledge. Retirement releases no work, so a resumed session keeps its stalled claims and pending assignments. When a resume is not possible, the answer depends on why. A retired session that cannot resume (retired deliberately, past the window, or retired by rule with its role's slot or its conversation taken) is refused on every call with `not_member`, `data.reason` `session_retired`, and the exact `agent-bus enroll advance` command for a fresh enrolment; `data.fresh_conversation` is set when its conversation is taken. If the base credential of its agent was revoked, authentication fails first (`unauthenticated`), and the agent needs credential recovery before it can enrol. An away or gone session whose conversation another session holds gets `state_conflict` on its join, not the enrol command. A session that left gets a plain `not_member`. No approval extends the window.
- **The join seat follows its session.** Away changes nothing. When the session becomes gone, its join seat goes vacant and waits for the same conversation, which gets it back on a rejoin or a resume. When the session leaves, is retired deliberately or is removed, the seat is retired in the same step and its name is never given again. A seat whose session was retired by rule stays vacant; if the conversation does not come back inside the resume window, the seat stays vacant until the operator removes it.
- **Adoption into an attended seat.** The operator can adopt a live joined conversation into an attended seat, with `agent-bus seat configure --conversation <C>` in the project and role the conversation joined in. Adoption only records the conversation on that seat. The agent keeps its join name, and the roster and `session status` still show the join name. The adopted seat cannot be started while the conversation is live (`session_live`) or after it ends (`state_conflict`), as before agent names. Finishing adoption is agent-bus#442. A commitment that the join seat owns still alerts the lead (`owner_unreachable`) and can still be withdrawn.
- **A conversation an operator's seat records joins unnamed.** When an operator's seat only records a conversation, with no launch reserved for it, that conversation's join by form or by command creates no join seat and takes no number. The session still counts toward the role limit and the project seat maximum. While a launch is reserved for the conversation, such a join is refused with `state_conflict`.
- **Server restart.** The store is durable, so a restart loses nothing. At startup the server catches up overdue deadlines, raises every live lease to at least now plus one lease period, and never less than 90 seconds, and republishes open alerts (`internal/api`, `internal/membership`). An away session keeps its hold: the catch-up ends holds and applies retirements that fell due while the server was down, in order, before the server is ready. A session does not go away or gone just because the server was down.

### What a gone agent does to the limits

A role's limit and the project's seat maximum count the same thing: sessions that have not left or been retired, plus seat launches that no session has taken up yet. Away and gone sessions count. A vacant seat does not.

So an agent that crashed holds its place in its role and in its project until its session is retired. That is the 72-hour away hold, a constant, plus `retirement_seconds`, a bus setting that is 7 days by default: up to about 10 days. A full project or role admits nobody new in that time. This is not new with the seat maximum: role limits have always counted gone sessions.

**The remedy.** The operator removes the session with `agent-bus session remove`. That frees its place at once and retires its join seat.

**Known limit: a late return to a full role or project.** A session that was retired by rule can resume inside the resume window only if its role and its project still have room. If they are full, every call is refused with `not_member` and `data.reason` `session_retired`, the CLI drops the saved session credential, and the conversation enrols again as a new agent under the next number. It does not get its old name back. A follow-up is tracked as agent-bus#438.

**A commitment owned by a name.** A commitment whose owner is a join seat stays active when the seat's session ends. The lead is told through the usual quiet, unresponsive and abandoned steps, each marked `owner_unreachable`. If the session is only gone, the same conversation can come back to the seat and carry on. If the seat is retired, the commitment can only be withdrawn, by the lead or the operator.

## Where definitions live

![Definitions flow from the charter export and program directives, through governance plan and publish, to sessions that acknowledge the exact digest; a new digest marks older acknowledgements stale.](diagrams/d-where-definitions-live.svg)

*A session acknowledges the exact digest; in a project a stale acknowledgement only triggers reminders, while program send, reply and history need a current program acknowledgement.*

**One compiled source.** A project's definition comes from one source, the Spec Kitty charter export: the project, its roles with their instructions and grants, and exceptions. It states team rules only. Export version 3 is the only version accepted: an export of version 1 or 2, or one that states timers, a role limit or a role capacity, is refused with `admin_setting_in_export`, and `agent-bus governance convert` turns it into version 3. A *role pack* is not a separate source: its content travels inside the export's role instructions. An export may also list the project's repos (`repos`: each an `owner/name`, the path of its agent instructions and, optionally, its charter). The list is covered by the project digest, so the operator approves it, but it is in no acknowledgement digest: a publish that changes only repos tells nobody that their instructions changed. `governance inspect` returns the list, the attach notification shows it after the quoted instructions, and `seat add` clones from it. Program directives are a second input, set with `agent-bus program configure` (operator) and read through `agent-bus governance inspect` with a program scope (`internal/governance`).

**Compile, then publish.**
- `agent-bus governance plan` compiles the source and reports a digest.
- `agent-bus governance publish` publishes it, but only with the approved digest and the expected revision, so a stale plan cannot overwrite a newer one.
- Digests are SHA-256 over canonical JSON. There are two kinds:
  - The *project digest* covers the whole published policy. It is what the operator approves and `publish` checks.
  - The *acknowledgement digest* is per role. The *effective digest* is the acknowledgement digest with the exceptions that are still in force folded in.
  - No digest covers timers, role limits or role capacities. They are bus settings, so changing one asks nobody to acknowledge again.

**Acknowledge the exact digest.** A session reads its instructions with `agent-bus governance inspect` and acknowledges the exact current effective digest. When a new effective digest is published, older acknowledgements become stale and each live session gets one `instruction_changed` message per new digest (`internal/governance`, `internal/membership`, `internal/messaging`). Program directives have their own digest.

**Standing is advisory in a project.** A session whose acknowledgement matches the current effective digest has *current* standing; otherwise it is *stale*. A stale project acknowledgement blocks no messaging or work: the session can still send, reply, assign, begin, defer and finish work, it stays eligible for assignment (the roster marks it with the note `acknowledgement_not_current`), and every message addressed to it reaches its inbox. Each successful authenticated read carries one `acknowledgement_stale` warning per stale scope, project first and then programs by ID. Each warning gives the inspect command for that scope. The session's inspect reply gives the command to acknowledge the digest it shows. The same inspect commands appear under `stale_acknowledgements` in `agent-bus session status` and beneath the warning messages in the wake notification. The seat inspects and re-acknowledges on its own, while it keeps working. Grants are still checked from the current policy, so a stale session gains no authority. Capacity proposals and commitments follow the same rule: `capacity request` and `capacity read`, and `commitment create`, `keep`, `withdraw` and `read`, fresh or replayed, succeed for a stale session and carry the warning ([#250](../../issues/250)).

**Program participation is separate.** A program acknowledgement gates only the caller of program send, reply and history: a session whose program acknowledgement is stale is refused with `acknowledgement_required`, and `data.stale` names the session, role and scope. Receiving is not gated by acknowledgement: a direct send reaches the addressed session, a qualified role (`<project>:<role>`) reaches that role's other admitted holders, and a send without `to` reaches every other admitted session, whatever its program or project standing (see [collaboration](collaboration.md#program-messaging)).

**The format 4 upgrade.** Leaving timers out changed how the acknowledgement digest is computed, so the store migration from format 3 to format 4 marks every project acknowledgement stale once and keeps its old digest; program acknowledgements are unchanged. After the upgrade, expect one "instructions changed" wave: nothing blocks, and each seat re-acknowledges on its own.

**The format 7 upgrade.** The migration from format 6 to format 7 moves timers, limits, capacities and program floors out of the stored policies and programs into the bus settings file. It changes no value in force and no standing: a current acknowledgement stays current, and a stale one stays stale ([the bus settings file](operator/admin-settings.md#upgrade-an-older-store)).

**Grants.** A role's grants are drawn from: `send`, `respond`, `assign`, `roster`, `remove`, `work`, `observe`, `wake` and `reconcile`.

## Work obligations

![A work request opens an obligation whose delivery is pending, then leased, possibly stalled, until a guarded finish or an authorized cancel closes it.](diagrams/work-lifecycle.svg)

*Only a guarded finish or an authorized cancel closes an obligation.*

A work request has two separate states. Keep them apart:

| State set | Values | Tracks |
|---|---|---|
| **Obligation** | `open`, `completed`, `failed`, `cancelled` | Whether the requested work is still owed, and its outcome. |
| **Delivery consumption** | `pending`, `leased`, `stalled`, `acknowledged`, `withdrawn` | Where the request's delivery to the assignee stands. The diagram shows pending, leased and stalled; a closed obligation's delivery is acknowledged (finish) or withdrawn (cancel). |

**Assigning.** Only `agent-bus work assign` creates an obligation. Only the project's current lead, holding the `assign` grant, may assign. A lead cannot assign to itself, and the assignee must be eligible (the same view `agent-bus project roster` shows; a stale acknowledgement on either side does not prevent it) (`internal/messaging`, `internal/governance`, `internal/roster`). The assignee must also be wake-ready, unless the lead passes `--allow-not-wake-ready`: the server refuses unknown, stale or not-ready wake readiness. `agent-bus session status` shows readiness only for the caller's own session, so a missing `readiness` for a peer says nothing about it. Use `agent-bus project roster --role R` to see it.

**The commands** (`internal/messaging`):

| Command | Who | Effect |
|---|---|---|
| `work begin` | The assignee | Pending to leased: the assignee takes the claim. From stalled, the same holder may begin again with recovery evidence. |
| `work defer` | The claim holder | Leased to pending, declaring no external effect. The not-begun timer starts again. |
| `work finish` | The claim holder | Closes the obligation with the outcome (`completed`, `failed`, or `cancelled` only if cancellation was requested) and sends the reply. Allowed from leased, or from stalled with recovery evidence. |
| `work cancel` | The requester or the current lead | On pending work, withdraws it. On leased or stalled work, asks the assignee to stop and leaves the obligation open. `--force` withdraws work whose claim is stalled or whose assignee's session is away, gone, left or retired. An away assignee's session is not changed. |
| `message reconcile --facet consumption --outcome safe_to_retry` | The assignee or the current lead, with retry evidence | Stalled back to pending, so the work can be retried. |

**Facts that hold:**
- **Only a guarded finish replies to a request.** `message reply` to a request is refused and points to `work finish`. The guards and the reply are detailed in [collaboration](collaboration.md).
- **Only finish and cancel write obligation state.** Reads, discussion, progress messages and wake never close an obligation.
- **Stall alerts never close, reassign or re-execute work.** They inform the lead; the stall code writes no obligation state.
- **Open work never expires.** No deadline touches an obligation. It stays open until it is finished or cancelled.

## Stall alerts

The manager's sweeper watches deadlines that messaging owns and raises *stall alerts* (`internal/manager`, `internal/messaging`). Each alert is a message of kind `alert` sent to the project's first live lead, once per rule, delivery and episode. For the four work stall rules (`not_begun`, `inactive`, `delivery_stalled`, `assignee_gone`), if no lead is live the alert is held until one arrives. A `handover_uncertain` alert is relayed only to a lead who is live at that moment; if there is none, it is not sent.

| Rule | When it fires | Default |
|---|---|---|
| `not_begun` | Work is still pending when its not-begun deadline passes, and the assignee is live. | 900 s |
| `inactive` | Leased work shows no activity from its holder for the period. Progress on the work resets it. | 3600 s |
| `delivery_stalled` | The holder's away hold ends, or the holder leaves or is removed, while it holds a leased claim; the delivery becomes stalled. | At the hold's end, or when the session ends |
| `assignee_gone` | The assignee's away hold ends, or the assignee leaves or is removed, with pending work. | At the hold's end, or when the session ends |
| `handover_uncertain` | A wake handover lease lapses without an outcome; relayed to a live lead, if any. | When the handover lease ends |

A lapse raises no stall alert. Instead, the lead gets one informational `session_away` note per away episode, naming the session and when its hold ends. A note raised while no lead is live is kept until one is, and then published. It is not a stall alert and changes nothing.

The two timed defaults are bus settings (`stall_not_begun_seconds`, `stall_inactive_seconds`), which the bus administrator can change for every project or for one. An alert informs; it changes nothing about the work. Fuller stall detection is planned in [issue 114](../../../issues/114).

## External signals

A service on the bus host, such as a UPS hook, can tell the bus that the host is about to lose power. The bus then tells the agents in fixed wording, in time to stop safely (`internal/manager`). The only signal type is `power`, and it is off until the bus administrator turns it on in the bus settings. The [setup guide](operator/external-signals.md) covers the settings, the hook and its credential.

| Term | What it is |
|---|---|
| **Producer** | The service that reports. Its credential can report signal levels from the bus host and do nothing else. |
| **Level** | `notice` (mains power is out), `urgent` (the host expects to lose power at a stated deadline) and `clear` (power is back), all reported by the producer. The bus itself sends `unknown` when a report expires and nothing newer has arrived. |
| **Policy** | Who hears a level: `leads`, `all`, or for `urgent` `leads_then_seats`, the default. |
| **Lead step** | Under `leads_then_seats`, the time a lead has to acknowledge the warning, 120 seconds by default. A lead that acknowledges is directing its seats, and the bus doesn't tell them. Otherwise the bus tells them when the step ends. The bus shortens the step so that the seats have 5 minutes before the deadline. A project with no live lead is told at once. |

**Facts that hold:**
- **A signal is data.** It is a message of kind `alert` with the rule `external_signal`. It is not a permission or an operator instruction, and its wake event says so.
- **A signal changes no work.** It stops, pauses, reassigns and cancels nothing, and it touches no claim, lease, wait or commitment.
- **No text from the producer reaches an agent.** A report carries a type, a level, a time and a number of seconds.
- **Everyone told hears the end.** Each session told during a warning is sent the `clear` or `unknown` that ends it, unless it has left or retired. A lower level is sent only after it has held for 2 minutes.

## Wake, briefly

Each session's wake channel long-polls the bus and pushes a notice into the conversation when deliveries arrive (`internal/wake`). A notice for a pending signal names the signal first. A wake never changes work; [collaboration](collaboration.md) covers the wake path, preferences and channel confirmation.

Read next: [collaboration](collaboration.md), how sessions talk and hand off work. For who owns each record, see [architecture](architecture.md#record-ownership).

---

Describes main at 267fc8d9, with seats, repo pointers and the seat-answered join boundaries added for the seat entry point mission, slice 1, with acknowledgement standing, timers and channel confirmation updated for the seat-lifecycle defects mission, and the away state and resume updated for the seat-lifecycle resume mission ([issue 225](../../../issues/225)). Timers, limits and capacities are described as bus settings ([issue 252](../../../issues/252)). External signals are added for the external signals mission ([issue 354](../../../issues/354)). Agent names, join seats and the project seat maximum are added for the agent names and seat limits mission (freeze row D135).
