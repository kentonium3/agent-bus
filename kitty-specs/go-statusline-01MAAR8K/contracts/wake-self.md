# Contract sketch: wake.self and agent-bus statusline

The frozen text goes in docs/design/slice-4a-contracts (surfaces, catalogue, schemas and vectors) and in slice-1 freeze.md D94. This sketch is the mission-level summary.

## GET /v1/wake/self
- Bearer: session only. 200 on success.
- It takes no query members. Any member is refused as `request_invalid`, naming the member.
- Data: `{"presence", "readiness"}`. Scope: `{origin, project}`.
- It is a pure read. It renews no session and changes no session or lease record. A passed lease is refused with `session_expired`, and the sweep owns the transition. The shared authentication bookkeeping (for example, clearing an earlier failure for the same peer) and telemetry apply to it as to every request, so the store generation can still advance.
- Refusals: `unauthenticated`, `session_expired`, `not_member`, wrong-kind `forbidden`, `request_invalid` (an unknown member gives `pointer: ""`, `reason: "unknown_member"`), `busy`, and the inherited `method_not_allowed`, `request_too_large` and `internal_error`.

## agent-bus statusline
- No options. It reads Claude Code status-line JSON on stdin, up to 64 KiB, and prints one line of at most 80 characters. Exit 0, nothing on stderr.
- Line states: see data-model.md.
