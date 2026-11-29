# Data model: Slice 1 walking skeleton

The store layout, common record fields, keys, transactions, epochs, retry keys and content hashes
are those of `docs/design/data-model.md` and `docs/design/slice-1-contracts/surfaces.md`
("Stored records"), with one schema per family under
`docs/design/slice-1-contracts/schemas/store/`. They are not restated here. This file maps each
record to its owner package, the code that writes it, and the WP that builds it.

## Store records (`<root>/store.db`)

| Bucket / family | Owner package | Written by (operation or rule) | WP |
|---|---|---|---|
| `storage/meta` | `storage` | `controller configure` (create, generation 1, with the operator credential; round 1 #1); every write transaction (generation) | WP03, WP13 |
| `storage/migrations` | `storage` | none in slice 1 (shape only, for strict reopen) | WP03 |
| `storage/retry_keys` | `storage` (written inside the owner's transaction by `api`) | every keyed write; replays (`replays`) | WP03, WP10 |
| `identity/credentials`, `credential_by_hash` | `identity` (a session credential's `revoked_at` is set only when a continuity rejoin supersedes it; departures end access through the session state, D-23) | `controller configure` (operator, in the store's first transaction), `identity.register` (base), `governance.acknowledge` mint and continuity rejoin (session, through `membership.Credentials`), revocations | WP04 |
| `identity/registration_keys` | `identity` | `identity.issue`, `identity.register` (`uses`), `identity.revoke` | WP04 |
| `governance/projects` | `governance` | `project.configure` create | WP04 |
| `governance/roles`, `policies`, `policy_current` | `governance` | `governance.publish` | WP04 |
| `governance/approvals` | `governance` | `project.configure` approve_intent; consumed at mint (`Policies.ConsumeApproval`) | WP04 |
| `membership/agents` | `membership` | `identity.register`, through `identity.Agents` (note 1) | WP05 |
| `membership/join_intents` | `membership` | `session.join`, `governance.acknowledge`, `project.configure` approve (through `governance.Intents`), rule `intent_deadline` | WP05 |
| `membership/sessions`, `session_by_conversation` | `membership` | mint, rejoin, refresh, renewal, presence (`SetPresence` from work begin and finish), leave, remove, revoke by agent, rules `session_lease`, `retirement`, `session_lease_floor`. The record has no `last_notified_at` or `idle_since` member (revised 2026-11-29, round 1 #10): see Derived values | WP05, WP06 |
| `membership/acknowledgements` | `membership` | mint | WP05 |
| `membership/seats` | `membership` | none (slice-4 seam; shape only) | WP05 |
| `membership/deadlines` | `membership` | every lease renewal, floor, mint, gone (retirement entry), intent create | WP05, WP06 |
| `messaging/messages`, `message_ids` | `messaging` | `message.send`, `message.reply`, `work.assign`, `work.finish`, alerts (through `manager.Publisher`) | WP07, WP08 |
| `messaging/deliveries`, `inbox` | `messaging` | send paths; `message.ack`; `work.begin`, `work.finish`, `work.cancel`; `message.reconcile`; stalls (`StallHeldBy`) | WP07, WP08 |
| `messaging/cursors` | `messaging` | `message.ack` with a cursor | WP07 |
| `messaging/obligations` | `messaging` | `work.assign`, `work.finish`, `work.cancel` | WP08 |
| `messaging/deadlines` | `messaging` | `work.assign` (`not_begun`); removed at begin or cancel | WP08 |
| `manager/alerts` | `manager` | `StallHook.Stalled` (`delivery_stalled`), rule `not_begun`, published at the end of the transaction to the lead live at the transition time; lead arrival (`message` set when published) | WP09 |
| `status/observations` | `status` | `observation.report` | WP09 |
| `status/counters` | `status` | none (slice 5; shape only) | WP09 |

Note 1. `identity.register` creates the agent and its base credential in one transaction. The agent
record is `membership`'s, so `identity` calls `membership` through a consumer interface
`identity.Agents` (`CreateAgent(tx, AgentSpec) (agentID, error)`), satisfied by
`membership.Service`. This adds one row to the plan's interface table; WP01 freezes it with the
others.

Every family registers its shape with `storage` (`Families()`), so strict reopen decodes every
record of every family, including the reserved ones. Families are declared `Record` (common
fields stamped by `PutRecord`) or `Index` (`PutIndex` writes exactly `{"schema_version": 1}` or
`{"schema_version": 1, "target": <value>}`): the deadline, inbox, `credential_by_hash`,
`session_by_conversation`, `message_ids` and `policy_current` families are indexes (round 1 #1).

## Derived values (not stored on the session record)

| Value | Source | Owner of the projection |
|---|---|---|
| Session `last_notified_at` | `received_at` of the session's accepted `wake_notification` observation in `status/observations` | `membership` session views, through `Notifications.LastNotified` |
| Roster `idle_since` | in memory, set at each transition to idle, seeded at startup from idle sessions' `updated_at` (CR-4, accepted for slice 1 on 2026-11-29: a read just after a restart shows it reset) | `membership`, through `Sessions.IdleSince` |

## Machine files

| File | Shape (schema id) | Owner package | Written by |
|---|---|---|---|
| `<root>/endpoint.json` | `local.endpoint:1` | `install` | `controller configure`; read by `api` (`controller run`) and `cli` (`--root`) |
| `<root>/operator.bearer`, `trust-root.crt`, `tls-server.crt`, `tls-server.private` | (files) | `install` | `controller configure` |
| `$XDG_CONFIG_HOME/agent-bus/client.json` | `local.client-config:1` | `cli` (format); written by `install configure` through `cli.Local` | WP11, WP13 |
| `$XDG_CONFIG_HOME/agent-bus/bearers.json` (+ `bearers.json.lock`, N4) | `local.bearer-store:1` | `cli` (pending entries with `intent` set survive until acknowledgement or supersession) | WP11, WP12; `install configure` copies the operator bearer through `cli.Local` (WP13) |
| `$XDG_STATE_HOME/agent-bus/attempts/<ref>.json` | `local.attempt:1` | `cli` | WP12 |
| `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce` | (one line) | `cli` writes candidates; `wake` reads and deletes | WP12, WP14 |
| `$XDG_STATE_HOME/agent-bus/policy/<C>.json` (CR-3 option (a), approved 2026-11-29) | the role policy's `expiry` object | `cli` writes on a verified join carrying `policy`; `wake` reads on reconnect and, when it is missing or unreadable, falls back to the state-machines.md timer values with a stderr diagnostic | WP12, WP14 |
| per-conversation MCP config (`--wake-config F`) | `local.wake-config:1` | `install` (an invalid existing file refused before any write) | WP13 |

## In-memory state (never persisted)

| State | Owner | Note |
|---|---|---|
| Channel nonce and its confirmation | `wake` | 32 random bytes; confirmation exists only in the attach process |
| Hinted delivery set | `wake` | per process; a restart may hint again |
| Read notifier | `messaging` | broadcast on commits that add inbox entries; wakes long polls |
| Server clock reading per request | `api` | one `Now` per request, through `platform.Clock` |

## Opaque values

`work_ref` is stored on the message and returned unchanged; no code parses it (FR-020, C-005 of
the slice plan). Conversation references are opaque to the server.
