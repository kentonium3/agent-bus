# Contract: the enrol menu with a vacant lead, and freeze row D133

## The rule

The change is in `enroll advance` only. The server's join menu (`session.join`), its labels and the wake menu are unchanged.

**Lead vacant in project P** means: the server's menu for this join holds a join choice for P's `lead` role. That is the existing occupancy rule: the role is published and its holders are below its limit.

### When the worker shortcut applies

The bus picks worker for the caller only for a **fresh or demonstrably unscoped join**. All of these must hold:

- the run has no `--digest`;
- no remembered-request file and no cancel marker exists for the conversation;
- no project or role was ever named for it (`named_project` and `named_role` are empty), apart from a project named on this run;
- a known intent, if there is one, is the unscoped menu that attach's first join opened.

In every other case (a recovery, a digest retry, a remembered or conflicting scope) nothing is picked: the choices carry no added role and `next_command` is null, as D107's fallback says today.

### Project boundary

One choice per open project, in the server's order, then the server's `Wait to be assigned`.

| P's lead | Label | Command |
|---|---|---|
| vacant | `P (lead vacant)` | `agent-bus enroll advance --conversation C --project P` |
| held or not published, `worker` open, and the shortcut applies | `P` | `agent-bus enroll advance --conversation C --project P --role worker` |
| anything else | `P` | `agent-bus enroll advance --conversation C --project P` |

A role the caller named is kept on every command, as today.

### Role boundary, no role named

| P's lead | Choices | Default |
|---|---|---|
| vacant | 1. `Lead P (vacant)`, command `… --project P --role lead`. Then every other open role of P in the server's order, with the server's label. Then `Wait to be assigned`. | None, also on a first call. `next_command` is null. |
| held or not published, first call | As today | Worker, named as `--role worker` (D107, unchanged) |
| held or not published, join opened by attach, and the shortcut applies | As today | No join is sent. `next_command` is the `--role worker` command when `worker` is open. |
| held or not published, any other started join | As today | None. `next_command` is null (D107's fallback, unchanged). |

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

## Skill text

**shared.md, the numbered exchange (D3).** The skill owns how the menu is shown; the CLI output and the wake menu are its data.

- Run `enroll advance` and use its result. Do not present the wake channel's flat menu in its place.
- First say that this session is connected to the origin named in the skill header, as a bare agent on no project.
- Show `data.choices` as a numbered list, in the order given, each with its label. Add nothing and leave nothing out.
- Wait for the operator to pick a number. Never pick for them, except to run a `next_command` the bus returned.
- Run the command of the picked choice exactly. A choice whose command is null means wait: say so and do nothing.
- Repeat at the next boundary.

**shared.md, lead (D1).**

- Replaces "If you were told to join as lead, name the role on the first call. A first call without `--role` defaults to worker": the first call defaults to worker only while the lead is held; while it is vacant the bus asks.
- Take lead only when the operator tells you to. When lead is offered, ask the operator first. Never choose it alone.

**Where the conversation reference comes from.**

- `claude.md`: use the shell variable `AGENT_BUS_CONVERSATION` when it is set. Otherwise use the reference the launch command or the attach channel gave, as today. Only if there is neither, use `CLAUDE_CODE_SESSION_ID`. Whether wakes arrive is read from the channel (`wake status`), never from these variables.
- `codex.md`: use the shell variable `CODEX_THREAD_ID`; if it is empty, ask the operator for a reference.

The origin in the header comes from the installer's `--origin` input. The text names no installer command and no admin setting.

## Freeze row D133 (draft)

In the "Phase-5 contract changes (slice-2)" table of `docs/design/slice-1-contracts/freeze.md`.

| Item | Change | Location | Reason |
|---|---|---|---|
| D133 | 2026-12-24, join-from-session (S1 and S2 of the join design; decisions D1 to D3 of the mission). Amends D107 and D91. **Enrol menu.** At the project boundary a project whose lead is vacant is labelled `P (lead vacant)`; a project whose lead is not vacant hands back a command that names `--role worker` when worker is open. At the role boundary with a vacant lead the choices are `Lead P (vacant)`, then the other open roles, then the wait choice, and no call defaults to worker. With the lead held, D107's first-call default stands. A join that attach opened and that was never scoped gets the worker command as `next_command`; every other started join keeps D107's fallback (no default, `next_command` null). The Fallback paragraph and step 5 of the algorithm ("Menu (`available`)") in the Enrollment section are amended to say so. The slice-1 sentence "Lead appears only as an explicit `--role lead` command" becomes "Lead appears as a choice only while it is vacant, or as an explicit `--role lead` command". **Installer.** `install configure` gains `--agents`, `--alias`, `--registration-secret-file` and `--model`, and the data members `executable`, `registration`, `registration_command`, `claude_config_dir`, `skills` and `alias`; its own refusal branch gains the roles `skill`, `skill_backup` and `rc_file`. It hands the registration secret to the existing `identity.register` operation. It takes over writing the provider skill, whose header also names the origin; D91's `install skill` stays deferred and will share the renderer. **Launcher.** New operator command `agent-bus claude [args...]`: pre-dispatched, pass-through by rule, no `--strict-mcp-config`. | `surfaces.md`: Enrollment, the `install configure` section, the CLI table, new section "Plain session launch (`agent-bus claude`)". `schemas/cli/install.configure.response.schema.json`; the description of `schemas/cli/enroll.advance.response.schema.json` (its shape is unchanged). Installed skill sources. | New vectors `cl-install-agents`, `cl-enroll-lead-vacant`, `cl-enroll-lead-held`. Changed vector: `cl-enroll-boundary` step 5 names `--role worker` and keeps its outcome. D107 and D91 gain "Amended by D133". |

## Pins and vectors that change

**Amended 2026-12-24 (orchestrator ruling, 2026-12-24; analysis findings F1 and F2).** The description of `enroll.advance.response.schema.json` restated D107's worker default and fallback. WP01 now rewrites those sentences and regenerates the slice-4b pins. Earlier text here said that only the install schema changes and that no slice-4b pin moves. `common.schema.json` is still not edited.

| Item | Change | Mechanics |
|---|---|---|
| `freeze.md` rows D107, D91 | Gain "**Amended by D133**" | `TestFreezeRows`: run with `-update-freeze-rows`, commit `testdata/freeze-rows.txt` |
| `surfaces.md` | The enrolment sentence; the `install configure` section and the CLI table row (which lags the code today and is brought level); the new `claude` row and section | Any pin over `surfaces.md` anchors is re-run |
| `install.configure.response.schema.json` | The fields above, and the three roles in its own refusal branch | `common.schema.json` is not edited, so its slice-4b pin line (`slice4b_pins_test.go`) and the wake tool definitions (`internal/wake/tools.go`, which load the common definitions) do not move |
| `enroll.advance.response.schema.json` | Its description only: the D107 worker-default and fallback sentences are rewritten to match D133. The response shape does not change. Only WP01 edits it. | Slice-4b pin regenerated by WP01: `go test ./internal/contracttest/gates/ -run '^TestSlice4bContractPins$' -update-slice4b-pins`; the pin diff shows exactly one moved line |
| `TestCommandTable`, surface class and help tests | The `claude` row (operator) and the two options | Updated in the commit that adds them |
| New vectors | `cl-install-agents`: `--agents claude,codex` in the harness's scratch home gives the fields; a repeat gives `unchanged`. `cl-enroll-lead-vacant`: project label and role order. `cl-enroll-lead-held`: the project choice carries `--role worker`. The vacant-lead vector owns the role-menu behaviour. | Added to `frozen-vector-ids.txt` |
| `cl-enroll-boundary` step 5 | Its fixture (`fixtures/project.json`) publishes a lead that nobody holds, and the step runs `enroll advance` with no role and expects the worker acknowledgement. Under D133 that call would stop at the role step. The step gains `--role worker` and keeps its acknowledgement assertion. | Edit in `vectors/cli-local.json`. The vector is not in the pre-slice-2 baseline, so no exception hook is needed. |
| Not changed | `join.json`, `session-offer.json`, `project.json`, `roster.json`, `identity.json`, `cli-attach.json`, `cli-join-menu-verbatim`, the pre-slice-2 baselines, `choices_test.go`, the wake supervisor tests | They pin the server's menu, which this mission leaves alone |

Evidence for the last two rows: every vector step whose argv runs `enroll advance` was listed at 340b8e50. Eight steps exist in four vectors; all but `cl-enroll-boundary` step 5 either name a role or expect a refusal.

Go tests that pin `enroll advance` output for a fixture with a vacant lead (`enroll_advance_acceptance_test.go` and the enrol tests in `internal/cli`) are updated by the enrol-menu package, each to name its role or to expect the new menu. The existing menu test gains one recovery row: a cancel marker that keeps `named_role` `lead`, lead held, worker open, expects no `--role worker` anywhere and a null `next_command`.
