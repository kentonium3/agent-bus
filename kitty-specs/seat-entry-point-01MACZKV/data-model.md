# Data Model: Seat entry point

Stored records are JSON in the bus store (bbolt), owned as noted. Format 6 is the store format this mission introduces, after mission B's format 5 (plan AD-5). This version was revised on 2026-12-21 after post-plan review round 1 (research.md R-16).

## Seat (owner: membership; family `membership/seats`; schema `docs/design/slice-1-contracts/schemas/store/membership-seats.schema.json`)

These existing fields are kept: `id`, `project`, `role`, `machine`, `backend`, `provider`, `workspace`, `state`, `hold`, `hold_epoch`, `reservation`, `bound_session`, `conversation_ref`, plus the common record metadata.

| Field | Type | New | Rule |
|---|---|---|---|
| `backend` | `"terminal"` \| `"hosted"` \| `"attended"` | widened | `attended` runs the provider in the invoking terminal through `agent-bus start --seat S` (plan AD-2). `terminal` stays the detached tmux backend, Linux and macOS only. |
| `autostart` | bool | yes | Read by `autostart run` on the seat's machine. Allowed only with `backend: terminal`. The migration sets false. |
| `role_approval` | `{by: "operator", at}` \| null | yes | Written only by an operator `seat.configure` for a role that requires approval. A launch-bound join for this seat's reserved conversation is approved as `seat:<id>`. Cleared when the seat's project or role changes. The migration sets null. |
| `operator_profile` | `{config_home, state_home}` \| null | yes | Non-secret paths of the client profile that held the operator credential when `seat add` ran. Used only to render operator commands for this seat. Null means the default profile. The migration sets null. |
| `conversation_ref` | string \| null | widened | It may be set by `seat.configure` before any binding: by `seat add`, by adoption, or by `seat restart` after a removal. `start --new` uses it when it has never joined. Binding never overwrites it with a different value. |

**State**: unchanged (`vacant`, `starting`, `ready`, `paused`, `uncertain`, `retired`).

**Derived `phase`** (read-only, never stored):

| state | phase |
|---|---|
| vacant | requested |
| starting | launched |
| ready | enrolled |
| paused | paused |
| uncertain | uncertain |
| retired | retired |

**Transitions**: unchanged. The attended backend goes through the same reservation (`vacant` → `starting`), readiness (`starting` → `ready`), deadline (`starting` → `uncertain`) and evidence (`uncertain` → `vacant` on process absent plus dispatch ended) transitions as the terminal backend. Its process evidence comes from the `agent-bus start` process that runs the provider in the foreground: alive while the provider runs, absent when it exits.

**Changed guards**:
- `seat.start` new mode: the existing refusal for roles that require approval (`internal/membership/seat_start.go:91`) is lifted when the seat carries `role_approval`. The new conversation is `conversation_ref` when that has never joined.
- `resumeSeat`: accepts a session that mission B's resume entry point accepts (away, gone, rule-retired within the window), instead of requiring a prior launch-bound joined intent.
- `session.stop`, `seat.start` resume and `seat restart` accept an optional expected `launch_id` and `hold_epoch`. They refuse `state_conflict` on mismatch.

## Join intent (owner: membership; existing)

A launch-bound intent for a seat with `role_approval` records `approval: {by: "seat:<id>", at}` in the write that admits it. Grant checks at join and acknowledgement then see an approved intent (`internal/membership/intents.go:200`, `internal/membership/acknowledge.go:118`). No other change.

## Seat question (derived; owner: membership; never stored)

| Field | Type | Rule |
|---|---|---|
| `id` | string | The join intent id, or `<seat>:<launch_id>` for a seat condition. Stable across reads. |
| `seat` | string | |
| `kind` | `approval` \| `workspace` \| `late_launch` \| `session_lost` | Derived from the source record. One kind per condition. |
| `prompt` | string | Catalogue text for the kind, with the seat and project filled in |
| `choices` | `[{number, label, command, approver, navigation}]` | `approver` is `operator` or `seat`. `command` is exact, rendered with the seat's `operator_profile` for operator choices, and pinned with `--launch L --epoch E` when it mutates a seat. `navigation: true` marks a choice that only opens a terminal (attach) and answers nothing. `number` is presentation only. |
| `since` | timestamp | When the source record entered its condition |

Sources:
- a join intent in `awaiting_approval` or `choosing_workspace` whose conversation is the seat's;
- a seat in `uncertain` whose last rule change was `join_deadline` (kind `late_launch`);
- a seat in `uncertain` whose bound session is away, gone or retired, or whose recorded conversation's session was removed (kind `session_lost`).

A late launch produces only `late_launch`.

## Seat alert (owner: manager)

`seat_unready`, a seat-scoped alert. The alert schema gains a seat form: `{rule, seat, launch_id, cause: "join_deadline" | "absence_exhausted", since}`, with no delivery id. Its episode key is `(seat, launch_id, cause)`, so it fires once per launch and cause. It routes to the project lead like other alerts.

## Repo pointer (owner: governance; inside the project policy, export version 2)

| Field | Type | Rule |
|---|---|---|
| `repo` | string | `owner/name`, unique within the list |
| `agents_md` | string | A repo-relative path, no `..` |
| `charter` | string, optional | A repo-relative path, no `..` |

The list is optional and sorted by `repo`. It enters the project approval digest and no acknowledgement digest. `governance inspect` returns it, and attach appends it to the instructions notification, outside the acknowledged text.

## Seat-owned local files (owner: `seat add` on the seat's machine)

| File | Where | Content |
|---|---|---|
| Provisioning checkpoint | `<client state>/seats/<seat>/provision.json` | `{seat, project, role, machine, backend, repo or workspace, conversation, retry_key, step}`. Written before any effect; resumed by an identical re-run. |
| Workspace marker | `<workspace>/.agent-bus-seat`, also in the staging directory `<seats root>/<project>/.<seat>.partial`, and excluded from Git through `.git/info/exclude` | `{"seat": "<id>", "bus": "<origin>"}` |

Launch material (proof, private MCP config, dispatch journal) is unchanged. The attended backend writes it under the invoking profile's state directory.

## Service unit (owner: service)

The unit gains a closed `kind`: `controller` (existing) or `autostart`. The autostart unit's argv is `agent-bus autostart run`, with the profile selected by `XDG_CONFIG_HOME` and `XDG_STATE_HOME` in the unit environment, because `--root` selects a bus endpoint, not a profile. Its name is `<prefix>autostart-<hash>`. The unit's options:
- systemd: `Type=oneshot`, `RemainAfterExit=yes`, `KillMode=process`;
- launchd: `RunAtLoad`, `AbandonProcessGroup`.

Controller names and records are unchanged.

## Constants (admin settings pending #252; never flags, skill text or MCP)

| Constant | Initial value |
|---|---|
| seats root | `<user home>/agent-bus-seats` |
| clone | full clone of the default branch |
| consent poll | 30 s at 1 s intervals |

The join deadline stays the project policy's existing value (`internal/membership/seat_start.go:132`).
