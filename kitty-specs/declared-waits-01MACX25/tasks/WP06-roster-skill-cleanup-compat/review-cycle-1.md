---
affected_files: []
cycle_number: 1
mission_slug: declared-waits-01MACX25
reproduction_command:
reviewed_at: '2026-12-22T04:05:32Z'
reviewer_agent: codex
wp_id: WP06
---

# WP06 review cycle 1 — Codex gpt-6.2-astra (high), 2026-12-21. Implementer Fable 5.2. VERDICT: REJECT

Two likely findings block approval of `b18e662b`.

1. **The CLI accepts conflicting alternatives in a successful reply.** An owner containing both `role` and `seat` passes because the validator returns success on the first complete set of required members. A wait subject containing `commitment`, `request` and `delivery` passes for the same reason. Both objects match zero branches of their frozen schemas. The mixed `declared_by` form also falls back to presence-only validation, so even `declared_by: 7` passes. Fix the named T036 forms narrowly. Require exactly one compatible branch, reject fields belonging to a competing branch, and validate `declared_by` as `"operator"` or an object with `role` and optional `seat`. Add these cases to the existing malformed-response table. [internal/cli/shapes.go:257](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-f/internal/cli/shapes.go:257) · [internal/cli/shapes.go:262](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-f/internal/cli/shapes.go:262)
2. **The Waits skill promises a command the bus does not always return.** An agent declaring an external wait with `--deadline +25h` is told to follow `next_step` for what to run. The owning CLI vector returns `next_step.command: null` and supplies the usable timestamp in `data.latest_deadline`. The skill also says a report meets every open wait on the ref and predicts an alert whenever a wait expires. A report meets only external waits in that project, and another open hold can suppress the alert. Fix the prose to teach the action directly: use the offered deadline, follow a supplied command when present, reuse the external ref from the declaration, and inspect `met` or the subject read for the outcome. All nine command examples parse, and the section exposes no admin setting. [shared.md:142](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-f/internal/install/skills/agent-bus/shared.md:142) · [shared.md:150](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-f/internal/install/skills/agent-bus/shared.md:150) · [cli.json:7517](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-f/docs/design/slice-1-contracts/vectors/cli.json:7517)

