# Contract: the enrol menu with a vacant lead, and freeze row D133

## The rule

The change is in `enroll advance` only. The server's join menu (`session.join`), its labels and the wake menu are unchanged.

**Lead vacant in project P** means: the server's menu for this join holds a join choice for P's `lead` role. That is the existing occupancy rule: the role is published and its holders are below its limit.

### Project boundary

One choice per open project, in the server's order, then the server's `Wait to be assigned`.

| P's lead | Label | Command |
|---|---|---|
| vacant | `P (lead vacant)` | `agent-bus enroll advance --conversation C --project P` |
| held or not published, and P's `worker` is open | `P` | `agent-bus enroll advance --conversation C --project P --role worker` |
| held or not published, and `worker` is not open | `P` | `agent-bus enroll advance --conversation C --project P` |

A role the caller named is kept on every command, as today, and then no `--role worker` is added.

### Role boundary, no role named

| P's lead | Choices | Default |
|---|---|---|
| vacant | 1. `Lead P (vacant)`, command `… --project P --role lead`. Then every other open role of P in the server's order, with the server's label. Then `Wait to be assigned`. | None, also on a first call. `next_command` is null. |
| held or not published, first call | As today | Worker, named as `--role worker` (D107, unchanged) |
| held or not published, join already started (for example by attach) | As today | No join is sent. `next_command` is the `--role worker` command when `worker` is open. |

Unchanged: a call that names a role; a project that publishes no lead; `full_roles`; every other boundary.

### What the operator sees

```text
1. vikunja (lead vacant)
2. agent-bus
3. Wait to be assigned
```

Choosing 2 joins `agent-bus` as worker with no further question. Choosing 1 shows:

```text
1. Lead vikunja (vacant)
2. Join vikunja as worker
3. Wait to be assigned
```

## Skill text (shared.md)

- Replaces "If you were told to join as lead, name the role on the first call. A first call without `--role` defaults to worker": the first call defaults to worker only while the lead is held; while it is vacant the bus asks.
- New: take lead only when the operator tells you to. When lead is offered, ask the operator first. Never choose it alone (D1).
- `claude.md`: the conversation reference is the shell variable `AGENT_BUS_CONVERSATION`; if it is empty, use `CLAUDE_CODE_SESSION_ID` and expect no wakes.
- `codex.md`: the conversation reference is the shell variable `CODEX_THREAD_ID`; if it is empty, ask the operator for one.

## Freeze row D133 (draft)

In the "Phase-5 contract changes (slice-2)" table of `docs/design/slice-1-contracts/freeze.md`.

| Item | Change | Location | Reason |
|---|---|---|---|
| D133 | 2026-12-24, join-from-session (S1 and S2 of the join design; decisions D1 to D3 of the mission). Amends D107 and D91. **Enrol menu.** At the project boundary a project whose lead is vacant is labelled `P (lead vacant)`; a project whose lead is not vacant hands back a command that names `--role worker` when worker is open. At the role boundary with a vacant lead the choices are `Lead P (vacant)`, then the other open roles, then the wait choice, and no call defaults to worker. With the lead held, D107's first-call default stands, and a started join without a role gets the worker command as `next_command`. The slice-1 sentence "Lead appears only as an explicit `--role lead` command" becomes "Lead appears as a choice only while it is vacant, or as an explicit `--role lead` command". **Installer.** `install configure` gains `--agents` and `--alias` and the data members `executable`, `claude_config_dir`, `skills` and `alias`; `unsafe_location` gains the roles `skill` and `rc_file`. It takes over writing the provider skill; D91's `install skill` stays deferred and will share the renderer. **Launcher.** New operator command `agent-bus claude [args...]`: pre-dispatched, pass-through by rule, no `--strict-mcp-config`. | `surfaces.md`: Enrollment, the `install configure` section, the CLI table, new section "Plain session launch (`agent-bus claude`)". `schemas/cli/install.configure.response.schema.json`; `schemas/common.schema.json` (`role`). Installed skill sources. | New vectors `cl-install-agents`, `cl-enroll-lead-vacant`, `cl-enroll-lead-held`. Changed outcomes: listed here once measured (see below). D107 and D91 gain "Amended by D133". |

## Pins and vectors that change

| Item | Change | Mechanics |
|---|---|---|
| `freeze.md` rows D107, D91 | Gain "**Amended by D133**" | `TestFreezeRows`: run with `-update-freeze-rows`, commit `testdata/freeze-rows.txt` |
| `surfaces.md` | The enrolment sentence; the `install configure` section and the CLI table row (which lags the code today and is brought level); the new `claude` row and section | Any pin over `surfaces.md` anchors is re-run |
| `install.configure.response.schema.json`, `common.schema.json` | The fields and roles above | Schema bundle pins, and the MCP schema mirror in `internal/wake/tools.go` only if it embeds the `role` list; checked first, and if it does, the refusals use the existing role `config` instead so `wake` does not grow |
| `TestCommandTable`, surface class and help tests | The `claude` row (operator) and the two options | Updated in the commit that adds them |
| New vectors | `cl-install-agents`: `--agents claude,codex` in the harness's scratch home gives the fields; a repeat gives `unchanged`. `cl-enroll-lead-vacant`: project label and role order. `cl-enroll-lead-held`: the project choice carries `--role worker`. | Added to `frozen-vector-ids.txt` |
| `cl-enroll-boundary` step 5 | The only existing vector step that runs `enroll advance` without a role and expects a join. It changes only if its fixture publishes a vacant lead. If it does, the step names `--role worker` and keeps its outcome. | The vector postdates the pre-slice-2 baseline, so no exception hook is expected. If `TestFrozenFields` reports it, add an `applyFrozen…` hook in `frozen_fields_test.go` on the pattern of `applyFrozenFullRoles`, which rewrites the baseline copy for the named step before the comparison. |
| Not changed | `join.json`, `session-offer.json`, `project.json`, `roster.json`, `identity.json`, `cli-attach.json`, `cli-join-menu-verbatim`, the pre-slice-2 baselines, `choices_test.go`, the wake supervisor tests | They pin the server's menu, which this mission leaves alone |

Evidence for the last two rows: every vector step whose argv runs `enroll advance` was listed at 340b8e50. Eight steps exist in five vectors; all but `cl-enroll-boundary` step 5 either name a role or expect a refusal.

Go tests that pin `enroll advance` output for a fixture with a vacant lead (`enroll_advance_acceptance_test.go` and the enrol tests in `internal/cli`) are updated by the enrol-menu package, each to name its role or to expect the new menu.
