# Decision Moment `01M8RGJRNJF21WR8E8T06Y5YAE`

- **Mission:** `slice-6a-release-update-01M8RGJ9`
- **Origin flow:** `specify`
- **Slot key:** `specify.scope.boundary`
- **Input key:** `scope_boundary`
- **Status:** `resolved`
- **Created:** `2026-12-01T09:57:08.402052+00:00`
- **Resolved:** `2026-12-01T09:57:09.793084+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Which surfaces does 6a build, and which are left for 6b?

## Options

_(none)_

## Final answer

Mission input section 1-2: 6a builds install plan, apply, status, verify and rollback, the pointer and journal records, and the release manifest, in a new slice-6 contract package. 6b holds controller start and stop, service units, install repair, install remove, endpoint move, D6-L-11 and kentonium3/agent-bus#21. 6a leaves the restart seam, reported as restart_required.

## Rationale

_(none)_

## Change log

- `2026-12-01T09:57:08.402052+00:00` - opened
- `2026-12-01T09:57:09.793084+00:00` - resolved (final_answer="Mission input section 1-2: 6a builds install plan, apply, status, verify and rollback, the pointer and journal records, and the release manifest, in a new slice-6 contract package. 6b holds controller start and stop, service units, install repair, install remove, endpoint move, D6-L-11 and kentonium3/agent-bus#21. 6a leaves the restart seam, reported as restart_required.")
