# Data model: guard-bypasses-01MAFF8S

No server data changes. One local file changes its name; its content does not change.

## Remembered request (local, owner-only)

- **Path:** `<state>/enroll-request/<sha256-hex(conversation_ref)>.json`. The name is 64 lowercase hex characters (FR-006). It was `<conversation_ref>.json` until D120.
- **Members** (unchanged, closed schema `urn:agent-bus:contract:local:enroll-request`):
  - `schema_version`
  - `conversation_ref`, which must equal the reference asked for, or the read is refused
  - `project` and `role`: the selected scope
  - `named_project` and `named_role`: the last named scope
- **Invariant:** the last named scope is compared with the scope a join uses before:
  - any first-join send, replay or menu answer;
  - any acknowledgement or acknowledgement replay;
  - attach's first join.
  
  The comparison is part by part, and an empty part matches anything.
- **Removal:** only while the session that triggers it (a promote, a leave or the live-session shortcut) is still the conversation's saved session (FR-005). Cancel keeps its D107 marker behaviour.
- **Old-name files:** never opened or listed. They are ignored and can be deleted (R3).

## Launch-bound join request (HTTP, unchanged schema)

attach's first join with `launch_id` may now carry `project` and/or `role`: the last named parts only. `joinLaunch` refuses any part that differs from the seat reservation with `state_conflict`, before any intent exists.
