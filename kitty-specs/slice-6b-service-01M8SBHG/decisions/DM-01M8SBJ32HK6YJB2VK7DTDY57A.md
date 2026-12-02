# Decision Moment `01M8SBJ32HK6YJB2VK7DTDY57A`

- **Mission:** `slice-6b-service-01M8SBHG`
- **Origin flow:** `specify`
- **Slot key:** `specify.scope.boundary`
- **Input key:** `scope_boundary`
- **Status:** `resolved`
- **Created:** `2026-12-01T17:48:37.841372+00:00`
- **Resolved:** `2026-12-01T17:48:39.240264+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Which surfaces does 6b build, and which are left for 6c and slice 7?

## Options

_(none)_

## Final answer

Mission input sections 1-2: 6b builds the per-suite service unit on Linux, macOS and Windows, controller start and controller stop, the stop and start around a store-scoped install apply or rollback, and install verify on a live bus. 6c holds install repair, install remove, D6-L-11 suite registration, kentonium3/agent-bus#21 and the abs_path widening; endpoint move is slice 7. 6b leaves a unit lookup by suite and stop/start primitives.

## Rationale

_(none)_

## Change log

- `2026-12-01T17:48:37.841372+00:00` - opened
- `2026-12-01T17:48:39.240264+00:00` - resolved (final_answer="Mission input sections 1-2: 6b builds the per-suite service unit on Linux, macOS and Windows, controller start and controller stop, the stop and start around a store-scoped install apply or rollback, and install verify on a live bus. 6c holds install repair, install remove, D6-L-11 suite registration, kentonium3/agent-bus#21 and the abs_path widening; endpoint move is slice 7. 6b leaves a unit lookup by suite and stop/start primitives.")
