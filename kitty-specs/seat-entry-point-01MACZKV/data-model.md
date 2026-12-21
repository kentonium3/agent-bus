# Data Model: Seat entry point

Stored records are JSON in the bus store (bbolt), owned as noted. Format 6 is the store format this mission introduces, after mission B's format 5 (plan AD-5).

## Seat (owner: membership; family `membership/seats`)

Existing fields are kept: `id`, `project`, `role`, `machine`, `backend`, `provider`, `workspace`, `state`, `hold`, `hold_epoch`, `reservation`, `bound_session`, `conversation_ref`, plus the common record metadata.

| Field | Type | New | Rule |
|---|---|---|---|
| `launch_mode` | `"managed"` \| `"attended"` | yes | Set by `seat.configure`; the migration sets `managed` on existing seats. A managed seat needs a backend that supports dispatch (tmux on Linux and macOS). |
| `base` | string \| null | yes | The base credential id pinned by the operator for an attended seat; null for managed seats, whose join is proven by the launch proof. An attended seat binds only a join authenticated by this base. |
| `workspace_ref` | string \| null | yes | The workspace reference computed by the client from `workspace` (symlinks resolved, Git root, main worktree). An attended join's `workspace_ref` must equal it, or the join is refused with `workspace_mismatch`. |
| `autostart` | bool | yes | Read by `autostart run` on the seat's machine. The migration sets false. |
| `conversation_ref` | string \| null | widened | It may now be set by `seat.configure` before any binding: by `seat add`, or by `seat restart` after a removal. Binding no longer overwrites it with a different value. |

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

**Transitions added** (all in membership, one place):

| From | Trigger | To | Guard | Effects |
|---|---|---|---|---|
| `vacant` | An ordinary join matches an attended seat (conversation and pinned base, workspace reference equal) | `starting` | Not held, not retired, not bound to another live session | An attended reservation with `mode: attended` (no dispatch, process or proof) and the existing join deadline. The intent takes project and role from the seat and skips the workspace and role choices. |
| `starting` (attended) | Acknowledgement plus a fresh positive wake observation | `ready` | As for a managed seat | Binds `session.seat` and `seat.bound_session` |
| `uncertain` (attended) | The bound session leaves, or is retired by removal; or the operator reports absent evidence | `vacant` | No live bound session | Clears the reservation and binding |
| `vacant` | Adoption: `seat add --conversation C` finds a live or away session in the same project, role and base | `ready` | The session is unseated | Binds both ways in the same write |

Joins of managed seats are unchanged.

## Attended reservation (inside Seat.reservation)

This is the existing reservation shape with `mode: "attended"`. `launch_id` is minted by the server at the match, and `join_deadline` is the existing constant. `dispatch`, `process`, `launcher` and `launch_proof_sha256` are null. `readiness` works as today.

## Seat question (derived; owner: membership; never stored)

| Field | Type | Rule |
|---|---|---|
| `id` | string | The join intent id, or `<seat>:<launch_id>` for a seat condition. Stable across reads. |
| `seat` | string | |
| `kind` | `approval` \| `workspace` \| `late_launch` \| `session_lost` | Derived from the source record |
| `prompt` | string | Catalogue text for the kind, with the seat and project filled in |
| `choices` | `[{number, label, command, approver}]` | `approver` is `operator` or `seat`. `command` is exact. `number` is presentation only. |
| `since` | timestamp | When the source record entered its condition |

Sources:
- a join intent in `awaiting_approval` or `choosing_workspace` whose conversation is the seat's;
- a seat in `uncertain` whose last rule change was `join_deadline` (kind `late_launch`);
- a seat in `uncertain` whose bound session is away or gone (kind `session_lost`).

A late launch produces only `late_launch`, never also `session_lost`.

## Repo pointer (owner: governance; inside the project policy, export version 2)

| Field | Type | Rule |
|---|---|---|
| `repo` | string | `owner/name`, unique within the list |
| `agents_md` | string | A repo-relative path, no `..` |
| `charter` | string, optional | A repo-relative path, no `..` |

The list is optional and sorted by `repo`. It enters the project approval digest and no acknowledgement digest. `governance inspect` returns it.

## Seat-owned local files (owner: `seat add` on the seat's machine)

| File | Where | Content |
|---|---|---|
| Workspace marker | `<workspace>/.agent-bus-seat` (excluded from Git through `.git/info/exclude`) | `{"seat": "<id>", "bus": "<origin>"}`. Lets a re-run reuse its own clone and refuse any other directory. |
| Attended wake config | `<client state>/seats/<seat>/mcp.json` | The existing wake-config schema; `attach --conversation C` |

## Service unit (owner: service)

The unit gains a closed `kind`: `controller` (existing) or `autostart`. The autostart unit's argv is `agent-bus autostart run --root <client profile>`. Its name is `<prefix>autostart-<hash>`. Controller names are unchanged.

## Constants (admin settings pending #252; never flags, skill text or MCP)

| Constant | Initial value |
|---|---|
| seats root | `<user home>/agent-bus-seats` |
| clone depth | full clone |
| attended join deadline | the existing join-deadline constant |
| consent poll | 30 s at 1 s intervals |
| autostart concurrency | 4 |
