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
| **Role** | A named place in a project. Each role has a limit, a capacity, a needs-approval flag, instructions and grants. `lead` is special: the current lead assigns work and receives stall alerts. `worker` is the default role that `agent-bus enroll advance` offers. | `internal/governance` |
| **Program** | A group of projects, with its own directives, a digest and an optional role filter per project. | `internal/governance` |
| **Agent** | A registered agent record: machine, provider (`claude_code` or `codex`), model, up to 16 declared capabilities, and a base credential. | `internal/membership`, `internal/identity` |
| **Conversation** | One provider conversation (for example, one Claude Code chat) on an agent machine, identified by a conversation reference. | `internal/membership` |
| **Session** | A conversation's membership of one project in one role. It records the agent, the conversation reference, project, role, state, presence, lease and retire deadlines, incarnation, seat and wake preferences. Machine, provider and capabilities are read from the agent record, not copied. | `internal/membership` |

**One live session per conversation.** A conversation has at most one live session at a time. A join from a conversation that already has one is refused with `state_conflict`.

**Program admission.** A program admits a session when the session's project is in the program and, if the program lists a role filter for that project, the session's role is in that filter. A project with no filter entry admits every role (`internal/governance/admission`).

Environments are not records. Where things run is covered in [deployment](deployment.md).

## Joining

Joining is a *join intent*: a separate record that walks a conversation through a series of boundaries. `agent-bus enroll advance` drives it and says, at each boundary, who must act next (`internal/cli`, `internal/membership`). The boundaries, in order:

1. **Project or role.** The agent picks a project and role from the offered choices.
2. **Workspace.** The operator maps the conversation's workspace to the project, unless a mapping already exists.
3. **Approval.** The operator approves the join, only if the role needs approval.
4. **Acknowledgement.** The agent reads the role's instructions and acknowledges their exact digest. This creates the session, in state idle, mints its session credential and closes the intent as joined.
5. **Channel.** The agent confirms its wake channel by running `agent-bus attach` with the nonce from the channel's prompt (see [collaboration](collaboration.md)).
6. **Ready.** The wake channel reports the session ready. Nothing more to do.

If an intent is cancelled, expires or is superseded, `enroll advance` offers `restart` to begin a new one.

## A session's life

![Joining is an intent flow that ends in a session; the session is idle or working while its lease is live, gone when the lease lapses, and can rejoin until its retire deadline.](diagrams/e-a-sessions-life.svg)

*There is no "joining" session state; joining is the intent flow.*

| State | Meaning |
|---|---|
| `idle`, `working` | Live. The state follows the session's presence: `work begin` sets working, and releasing the last claim sets idle. |
| `gone` | The lease lapsed. The session can still rejoin. |
| `left` | The session left with `agent-bus session leave`. |
| `retired` | The retire deadline passed, or the session was removed. |

- **Lease.** A live session holds a lease. `agent-bus session refresh` and successful reads renew it (`internal/membership`).
- **Expiry.** When the lease expires, the manager's sweeper runs the membership rule: the session becomes gone, every claim it holds on leased work becomes stalled, and its pending work is flagged `assignee_gone`. At the retire deadline it becomes retired (`internal/membership`, `internal/manager`). Leaving (`session leave`) or being removed has the same effect on the session's claims and pending work.
- **Rejoin.** Only a gone session, before its retire deadline, can rejoin. It keeps its identity: the state returns to idle, the incarnation goes up by one, the session credential is rotated, and the instructions are shown again if the digest changed since the last acknowledgement.
- **Server restart.** The store is durable, so a restart loses nothing. At startup the server catches up overdue deadlines, raises every live lease to at least now plus one lease period, and republishes open alerts (`internal/api`, `internal/membership`). A session does not go gone just because the server was down.

## Where definitions live

![Definitions flow from the charter export and program directives, through governance plan and publish, to sessions that acknowledge the exact digest; a new digest marks older acknowledgements stale.](diagrams/d-where-definitions-live.svg)

*A session acts only under the digest it has acknowledged.*

**One compiled source.** A project's definition comes from one source, the Spec Kitty charter export: the project, its roles with their instructions and grants, and exceptions. Export versions 1 and 2 are accepted; version 2 adds exceptions and programs. A *role pack* is not a separate source: its content travels inside the export's role instructions. Program directives are a second input, set with `agent-bus program configure` (operator) and read through `agent-bus governance inspect` with a program scope (`internal/governance`).

**Compile, then publish.**
- `agent-bus governance plan` compiles the source and reports a digest.
- `agent-bus governance publish` publishes it, but only with the approved digest and the expected revision, so a stale plan cannot overwrite a newer one.
- Digests are SHA-256 over canonical JSON. The *effective digest* is per role and folds in the exceptions that are still in force.

**Acknowledge the exact digest.** A session reads its instructions with `agent-bus governance inspect` and acknowledges the exact current digest. When a new digest is published, older acknowledgements become stale and each live session gets one `instruction_changed` message per new digest (`internal/governance`, `internal/membership`, `internal/messaging`).

**Standing.** A session with a current acknowledgement has *standing*. Without it, sends, replies, `work assign`, `work begin`, `work defer`, `work finish` and program access are refused with `acknowledgement_required`. The session re-reads and re-acknowledges to recover.

**Grants.** A role's grants are drawn from: `send`, `respond`, `assign`, `roster`, `remove`, `work`, `observe`, `wake` and `reconcile`.

## Work obligations

![A work request opens an obligation whose delivery is pending, then leased, possibly stalled, until a guarded finish or an authorized cancel closes it.](diagrams/work-lifecycle.svg)

*Only a guarded finish or an authorized cancel closes an obligation.*

A work request has two separate states. Keep them apart:

| State set | Values | Tracks |
|---|---|---|
| **Obligation** | `open`, `completed`, `failed`, `cancelled` | Whether the requested work is still owed, and its outcome. |
| **Delivery consumption** | `pending`, `leased`, `stalled`, `acknowledged`, `withdrawn` | Where the request's delivery to the assignee stands. The diagram shows pending, leased and stalled; a closed obligation's delivery is acknowledged (finish) or withdrawn (cancel). |

**Assigning.** Only `agent-bus work assign` creates an obligation. Only the project's current lead, holding the `assign` grant, may assign. A lead cannot assign to itself, and the assignee must be eligible (the same view `agent-bus project roster` shows) (`internal/messaging`, `internal/governance`, `internal/roster`).

**The commands** (`internal/messaging`):

| Command | Who | Effect |
|---|---|---|
| `work begin` | The assignee | Pending to leased: the assignee takes the claim. From stalled, the same holder may begin again with recovery evidence. |
| `work defer` | The claim holder | Leased to pending, declaring no external effect. The not-begun timer starts again. |
| `work finish` | The claim holder | Closes the obligation with the outcome (`completed`, `failed`, or `cancelled` only if cancellation was requested) and sends the reply. Allowed from leased, or from stalled with recovery evidence. |
| `work cancel` | The requester or the current lead | On pending work, withdraws it. On leased or stalled work, asks the assignee to stop and leaves the obligation open. `--force` withdraws work whose claim is stalled or whose assignee's session is gone, left or retired. |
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
| `delivery_stalled` | The holder's session expires, leaves or is removed while holding a leased claim; the delivery becomes stalled. | When the session ends |
| `assignee_gone` | The assignee's session expires, leaves or is removed with pending work. | When the session ends |
| `handover_uncertain` | A wake handover lease lapses without an outcome; relayed to a live lead, if any. | When the handover lease ends |

The two timed defaults can be changed per project in the governance expiry settings (`stall_not_begun_seconds`, `stall_inactive_seconds`). An alert informs; it changes nothing about the work. Fuller stall detection is planned in [issue 114](../../../issues/114).

## Wake, briefly

Each session's wake channel long-polls the bus and pushes a notice into the conversation when deliveries arrive (`internal/wake`). A wake never changes work; [collaboration](collaboration.md) covers the wake path, preferences and channel confirmation.

Read next: [collaboration](collaboration.md), how sessions talk and hand off work. For who owns each record, see [architecture](architecture.md#record-ownership).

---

Describes main at 267fc8d9.
