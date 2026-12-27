# S3 contract changes

Paths are relative to `docs/design/` unless they start with `internal/`. **P** marks a file pinned
by the slice-4b pins (`internal/contracttest/gates/slice4b_pins_test.go:23-62`; pin file
`internal/contracttest/gates/testdata/slice4b-contract-pins.txt`). Regenerate the pins with
`-update-slice4b-pins`. Base only, unless an item is marked add-on.

## C1. Catalogue (`slice-1-contracts/catalogue.json`, P) — amendment

One new code. The catalogue grows from 85 to 86.

```json
{"code": "seat_name_too_long", "status": "refused", "exit": 2, "http": [409], "retry": false,
 "message": "The agent name would be longer than the 48-character limit for a seat id.",
 "next_step": "Ask the operator to pick another project or role, or to shorten the machine, project or role name; nothing joined.",
 "owner": "lifecycle"}
```

- Data: null.
- Allowed in the `code` enum of `session.join` and `governance.acknowledge` (http and cli), and of
  `enroll.advance` (cli, P).
- `internal/contract/codes.go` gets the constant. The contract cap is exact: 1766 becomes 1768.
- `coverage-delegation.json` (P) gets a new row:
  `{"code": "seat_name_too_long", "owner": "slice-1-contracts", "go_test": "internal/membership.TestSeatNameTooLong"}`,
  only if no vector reaches the code; otherwise the vector in C8 owns it.

## C2. `slice-1-contracts/schemas/common.schema.json` (P) — amendment

- `$defs.refusal_data.properties.reason.enum`: add `project_full`. This is the value that comes
  with `limit`, `occupancy` and `source` when a project is full.
- `$defs.refusal_data.properties.limit.description`: change to say "the role's or, with reason
  project_full, the project's limit". The `maximum: 64` stays, because the setting is bounded at
  64.
- `$defs.full_role.description`: change to say "occupancy (holders and live reservations) at or
  above the effective limit, or the project at its seat maximum, or a name that would not fit".
  The shape is unchanged. `holders` now carries the admission occupancy (an amendment of D107).

## C3. `session.join.response` (http and cli, both P) — amendment

- The launch-redemption branch (http schema around lines 159-189): `reason` `const: role_full`
  becomes `enum: [role_full, project_full]`.
- The `next_step` rule for `role_full` (around lines 260-290): extend it to `project_full`, with
  the same `seat status --seat` pattern.
- The `code` enum gains `seat_name_too_long`.

## C4. Other admission response schemas — check, and amend only where closed

These schemas reference `refusal_data` and gain `reason: project_full` through C2:
- slice-1 `governance.acknowledge.response` (http and cli) and `session.offer.response` (http and
  cli);
- slice-4 `seat.start.response` (http and cli), `seat.restart.response` and `seat.add.response`
  (cli).

WP01 confirms that none of them pins `reason` with a const in an occupancy branch. The not_member
branch of `seat.start` (slice-4 http seat.start.response.schema.json:255-300) keeps
`reason: session_retired` with no limit members. That is unchanged and correct, because
resume.go:72-77 is unchanged.

## C5. `join.choices.response` (http and cli; not pinned) and its mcp-tools copy

- `pairs[].reason.enum`: `lead_taken | role_full | project_full | name_too_long | not_open`.
- `accepting.description`: add "and the project's seat maximum, and whether the agent's name would
  fit in 48 characters".
- slice-4a `schemas/local/mcp-tools.schema.json` `$defs.join_pair` (around line 1818): the same
  enum. The Go copy in `internal/wake/tools.go` (about lines 644-690) is kept equal by the existing
  contract test.

## C6. Admin settings

- slice-1 `schemas/local/admin-settings.schema.json`: the project entry gains
  `"seat_maximum": {"type": "integer", "minimum": 1, "maximum": 64}`.
- slice-5 `schemas/cli/controller.settings.check.response.schema.json`: the `values[].name` enum
  (lines 65-81) gains `seat_maximum`.

## C7. New operation `project.limits`

- New schemas:
  - slice-1 `schemas/http/project.limits.request.schema.json`, with no members, like
    `signal.status.request`;
  - `schemas/http/project.limits.response.schema.json`;
  - `schemas/cli/project.limits.response.schema.json`.
- Code enum: `ok`, `request_invalid`, `request_too_large`, `method_not_allowed`, `unauthenticated`,
  `forbidden`, `busy`, `internal_error`. This is the operator-read set used by `signal.status`.
- `ok` data, closed:

```json
{"type": "object", "required": ["projects"], "additionalProperties": false,
 "properties": {"projects": {"type": "array", "items": {
   "type": "object", "required": ["project", "seat_maximum", "roles"], "additionalProperties": false,
   "properties": {
     "project": {"$ref": "urn:agent-bus:contract:common:1#/$defs/slug"},
     "seat_maximum": {"type": "object", "required": ["value", "source"], "additionalProperties": false,
       "properties": {"value": {"type": ["integer", "null"], "minimum": 1, "maximum": 64},
                      "source": {"enum": ["projects", "built_in"]}},
       "description": "value null with source built_in: no limit."},
     "roles": {"type": "array", "items": {"type": "object", "required": ["role", "limit", "source"],
       "additionalProperties": false,
       "properties": {"role": {"$ref": "urn:agent-bus:contract:common:1#/$defs/slug"},
                      "limit": {"type": "integer", "minimum": 1, "maximum": 64},
                      "source": {"enum": ["projects", "built_in"]}}}}}}}}}
```

- A refusal of a bearer that is not an operator: `forbidden` with `data.capability: "operator"`,
  from the pipeline (api/pipeline.go:328-344).
- `surfaces.md`:
  - the Transport table row `project.limits | GET /v1/project/limits | operator | | 200`;
  - the CLI table row `agent-bus project limits`;
  - a new section "Project limits: agent-bus project limits (D135)".

## C8. Vectors

New:
- `slice-1-contracts/vectors/names.json`, with setup `project`:
  - `names-first-join`, which gives `-1`;
  - `names-second-join`, which gives `-2`;
  - `names-retired-not-reused`;
  - `names-too-long`, which gives `seat_name_too_long`;
  - `names-continuity-keeps-seat`.
- `slice-1-contracts/vectors/project-limits.json`:
  - `limits-read`;
  - `limits-forbidden-session`, `limits-forbidden-base` and `limits-forbidden-producer`;
  - `limits-project-full-join`, with a fixture `admin_settings.projects.P.seat_maximum`;
  - `limits-project-full-choices`, which shows `join.choices` with `project_full`.

Amended (only as G1 and G2 show):
- slice-1 `store-migrate.json` and `store-reopen.json`: steps to format 9, and fields already bound
  to `current_format` (D33), so they need little change. slice-5 `migrate-report.json`.
- **L1, ruled (a)** (lead m-juq3hzjb67m19bmhlvsb8cs3ur): the `"seat": null` expectations on ordinary joins (484 in 106 files) are amended by a committed script. It rewrites each one to a bound variable for the assigned name, and nothing else. The review checks the diff is only that rewrite. Recorded in D135.

## C9. Store schemas

All are declared in D135.
- New: slice-1 `schemas/store/membership-seat_numbers.schema.json` (E2) and
  `schemas/store/membership-join_seats.schema.json` (E3).
- Amended: `schemas/store/storage-meta.schema.json`, `format_version` to 9.
- `membership-seats.schema.json` (P): **unchanged**.
- `internal/storage/migrate/frozen.go` gains `namesFormat`. `step9.go` is new.

## C10. Freeze row D135 (outline, `slice-1-contracts/freeze.md`) — new row

Status column: "2026-12-2x, agent-names-seat-limits (mission agent-names-seat-limits-01MAV0GT);
lead rulings m-5wu7ma3ytqlvc5uaz46cfc0w1g and m-6k7mk3n6u9x304y4f1wc5hiaxz. Amends D107, D110,
D112 and D134."

The row's text, in outline:

1. **Names.**
   - A join from a session that commits without a launch creates an attended seat. Its id is
     `<machine>-<project>-<role>-<N>`, its machine and provider come from the agent record, and it
     has no workspace and no reservation. The session is bound to it, so `session.seat` is the
     name.
   - N is one more than the highest number given for the pair, skipping existing ids, and is never
     given again.
   - A name longer than 48 characters is refused `seat_name_too_long`.
   - The same conversation keeps the seat through away, a continuity rejoin and a resume after
     rule retirement.
   - The seat goes vacant when its session is gone, and is retired when its session leaves, is
     retired deliberately or is removed.
   - Seat start of a join seat is refused by the existing D121 rules.
   - A configure that adopts a conversation recorded by a join seat is refused `state_conflict`
     with `data.seat`.
   - `seat.configure` remove accepts the seat's own recorded provider, codex included.
   - `seat.configure` that creates a seat whose id fits its own pair's pattern raises the counter.
   - `wake_not_observed` is now decided by `intent.launch_id`.
2. **Project seat maximum.**
   - `projects.<P>.seat_maximum`, from 1 to 64, unset means no limit, read at start.
   - Every admission that compares role room also compares the project's holders and live
     reservations across all roles.
   - A full project is refused with `reason: project_full` beside `limit`, `occupancy` and
     `source`. `project_full` takes precedence over a full role.
   - The server menu and `joinRoleOpen` use the admission count (amends D107's holders-only menu).
   - `join.choices` reasons gain `project_full` and `name_too_long`, and the form words are
     "project full" and "name too long" (amends D134).
3. **`project.limits`.** The new operator read, with its schema, codes and refusal.
4. **Store format 9.**
   - It adds `membership/seat_numbers` and `membership/join_seats`.
   - The step rewrites no existing row, and seeds counters by suffix match for every known pair.
   - It is offline through `controller migrate`; the binary refuses format 8.
5. **Artifacts.** C1 to C9, plus `contract-tests.md`, `coverage-delegation.json` and the pins.
6. **Rollout.** Update every client and restart every `attach` before the controller. An older
   attach ends its binding with `state_conflict` on a seat that has no reservation, and an older
   client rejects the new `join.choices` reasons with `response_invalid`.
7. **Known limits.**
   - Seats whose resume window has closed stay vacant until the operator retires them.
   - Away and gone sessions hold project places (D109), and `session remove` frees one.
   - There is a race between `seat add`'s numbering read and a join on the same machine.
   - `project.limits` shows configured limits, not the commitment clamp.
   - Sessions from before the upgrade stay unnamed.


---

## Post-plan review round 1 folds (2026-12-27)

Codex gpt-6.2-astra (high) returned CHANGES NEEDED with 14 findings (`reviews/postplan-r1.md` in the mission notes). architect-alphonso (Claude Opus 5.5) verified each against the code at 9bacc90d. Nine are folded, four are known limits (1, 4, 7, 10), and 11 is split. These amendments take precedence over the sections above where they differ.

- **C1, after "Allowed in the `code` enum of …":**
  > Also added to `slice-1-contracts/schemas/envelope.schema.json`'s code enum, the MCP envelope copy in slice-4a `mcp-tools.schema.json` and wake's embedded copy (D71 precedent), and the CLI `responseCodes` list (`internal/cli/client.go:189`, WP06). Otherwise the CLI answers `response_invalid` (r1 #8).
- **C3, second bullet:** replace with
  > - The `next_step` rule for `role_full` (around lines 262-299 http, 240 cli): extend it to `project_full`, **conditioned on `data.seat` being present** (`required: ["reason", "seat"]`). An offer acceptance on `session.join` that finds no room returns `choice_required` with `reason: project_full` and the menu, and no seat command (offer.go:177-183, r1 #5).
- **New C3a, `cli.enroll.advance.response` (P) and its mcp-tools copy (`mcp-tools.schema.json:1609`):**
  > The `data` object gains an optional `seat` (`oneOf` null or `common:1#/$defs/slug`, not in `required`), the agent's name when the session is bound to a seat. No frozen vector expects a completed enroll result, so no vector changes. Regenerate `internal/wake/testdata/tool-schema-bundles.json` (r1 #2).
- **C8, replace the L1 bullet** with the D-11 text from the plan snippet, and add:
  > Companion changes (ruled in Q2): `internal/contracttest/run/run.go` `notMinted` exempts seat variables. The reviewer machine in `fixtures/project.json` and `fixtures/lease-expiry-project.json` (and its 2 echoes in `roster.json`) becomes `example-m-reviewer`. Machines change in the vector-local joins the script lists. `frozen_fields_test.go` allows exactly these changes.
- **C9:** add
  > Both new families are `Additive: true`, and `internal/storage/keylayout/keylayout.go` gains their layouts.
- **C10 item 7, known limits:** add the four lines from the plan's known-limits snippet: resume to a full project, the named reconnect workspace, configure on a vacant join seat, restore.


## Post-plan review round 2 folds (2026-12-27)

Codex gpt-6.2-astra (high), round 2 of 2: CHANGES NEEDED, 8 findings, all confirmed and folded by architect-alphonso (Claude Opus 5.5) at b97caf66. These amendments take precedence over everything above where they differ. Extra owned files: WP02 `internal/status/controller.go`; WP06 `internal/cli/shapes.go`; WP07 `internal/install/hosted_feature.go`.

- **C7:** replace the `seat_maximum.value` line with
  > `"value": {"oneOf": [{"type": "null"}, {"type": "integer", "minimum": 1, "maximum": 64}]}`

  and add
  > The CLI schema's code enum is `cli.signal.status.response`'s list (the HTTP operator codes plus the CLI-local codes).
- **New C6a, slice-5 `controller.status.response` (http and cli):**
  > `families.prefixItems` gains `membership/join_seats` (index, `controller.status`) and `membership/seat_numbers` (record, `controller.status`) after `membership/join_intents`, and `minItems` goes from 36 to 38.
- **C8:** add the classes H, I, J, L and M with their counts (as in plan D-11), and
  > Seat menus are not amended: the default menu leaves out join seats (D-12).
- **C10 item 1, add:**
  > - The mint checks the conversation against operator seats and reservations only; `conversationFree` stays the per-agent rule.
  > - The default seat menu leaves out join seats, and `seat list --all` shows them.
  > - The hosted-disable check accepts attended seats.
- **C10 item 2, replace the `join.choices` bullet with:**
  > `join.choices` reasons gain `project_full` and `name_too_long`, with the form words "project full" and "name too long" (amends D134). The server menu filters by occupancy only.
- **C10 item 6:** replace "and an older client rejects the new `join.choices` reasons with `response_invalid`" with
  > and an older form shows an empty reason label for the new reasons.
