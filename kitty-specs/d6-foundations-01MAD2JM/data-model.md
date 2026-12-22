# Data model: Directive 6 foundations

The server stores nothing new. One local file is added; the rest are reply shapes.

## Warning

| Field | Type | Rule |
|---|---|---|
| `code` | warning code | One of the catalogued codes. The same code may repeat in one reply, once per subject. |
| `message` | string, max 300 | The server sends its catalogue text for the code. The client prints what it receives. |
| `command` | string, max 300, optional | One complete `agent-bus` command line. Omitted when there is no single command. Never null or empty. |

Only `acknowledgement_stale` carries a command in this mission.

## Inspection reply

| Field | Type | Rule |
|---|---|---|
| `acknowledge_command` | string, max 400 | Present exactly when the caller is a session. Its scope and digest equal the reply's `scope` and `digest`. |

## Join menu

Returned for an intent in state `available`.

| Field | Type | Rule |
|---|---|---|
| `choices` | list of choice | One per open slot, then "Wait to be assigned". Unchanged shape. |
| `full_roles` | list of full role | The server sends it on every menu, possibly empty, and never in any other state. Optional on the wire: a client reads a missing list as empty. |

## Full role

| Field | Type | Rule |
|---|---|---|
| `project`, `role` | slug | A published role. |
| `limit` | integer, 0 or more | The published limit. |
| `holders` | integer, 0 or more | Sessions that are idle, working or gone. At least `limit`. |
| `message` | string, max 300 | The fixed sentence in AD-6. |
| `command` | string, max 400 | `agent-bus session status --project <project>` |
| `approver` | `operator` | Who can run the command. |

## Remembered enrolment request (local file)

One owner-only file per conversation, written by `enroll advance` under the existing state-file rules.

| Field | Type | Rule |
|---|---|---|
| `schema_version` | 1 | |
| `conversation_ref` | conversation reference | Must match the conversation being enrolled. |
| `project`, `role` | slug or null | What the caller last asked for. At least one is set. |

It holds no credential. It is removed when a session exists for the conversation, and on `session leave` and `session cancel`.

## Invariants

- A conversation that asked for a role is never moved to another by a command the bus supplied.
- Every published role appears exactly once on a menu: as a choice or as a full role.
- A menu is computed when it is returned, except that an identical keyed retry replays its recorded reply.
- No command changes a role limit, and no warning carries an acknowledge command.
