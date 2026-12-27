# S3 post-plan review r1: verification and folds

By architect-alphonso (Claude Opus 5.5), 2026-12-27. This verifies `postplan-r1.md` (Codex, CHANGES NEEDED, 14 findings) against the primary checkout at `9bacc90d` (branch `kitty/mission-agent-names-seat-limits-01MAV0GT`). I read the code myself for each finding. Nothing in the repo was edited. I applied the review bar and lean-delivery@1 (posture block as relayed by the coordinator, `block:sha256:0a96fb54…`).

Paths are relative to the repo root.

## Table

| # | Finding (short) | Verdict | Fold / limit | WP |
|---|---|---|---|---|
| 1 | Full project costs a returning agent its credential | PARTLY | KNOWN LIMIT (QUESTION Q1) | — |
| 2 | Join results do not show the name | CONFIRMED | FOLD | WP01, WP06 |
| 3 | Named worker can never become wake-ready | CONFIRMED | FOLD | WP05, WP06 |
| 4 | Named reconnect skips the current-clone check | CONFIRMED (mechanism) | KNOWN LIMIT | — |
| 5 | `project_full` command responses | PARTLY | FOLD (wording only) | WP01 |
| 6 | Removal misses vacant join seats; rebind drops a hold | CONFIRMED | FOLD | WP05 |
| 7 | Configure can rewrite a vacant join seat | PARTLY | KNOWN LIMIT | — |
| 8 | Length refusal: too broad at join, missing from the wire allowlists | CONFIRMED | FOLD | WP01, WP05, WP06 |
| 9 | Format 9 key layouts and strict reopen | CONFIRMED (layout) / PARTLY (reopen) | FOLD | WP02 |
| 10 | Restore can reissue a name | CONFIRMED (mechanism) | KNOWN LIMIT | — |
| 11 | `seat add`: cross-machine N, interrupted rerun | PARTLY | FOLD (rerun only); cross-machine is a KNOWN LIMIT | WP07 |
| 12 | Null-only vector rewrite cannot pass | CONFIRMED | FOLD (QUESTION Q2) | WP01 |
| 13 | `project.limits` enumeration and order; security wording | PARTLY | FOLD (wording only) | WP03 |
| 14 | Gates G1/G2 and the quickstart cannot pass as written | CONFIRMED | FOLD | plan, quickstart |

Summary: 9 folds (3 of them wording only), 4 known limits, 1 split (11). Two questions go to the lead (Q1, Q2) and one is optional (Q3).

---

## Per-finding detail

### 1. Full project and the `session_retired` credential drop — PARTLY, KNOWN LIMIT

What the code does:
- When the resume window is open and there is no room, `resumeDecision` returns `not_member {reason: session_retired}` with the enrol command (`internal/membership/resume.go:53-77`).
- This one function serves `session.join` continuity (`join.go:71`), acknowledgement continuity (`acknowledge.go:313`), launch resume (`seat_join.go:43`) and the session read path (`sessions.go:252`).
- **Yes, the CLI deletes the saved session bearer.** `writeRun.dropRetired` (`internal/cli/join.go:387-395`) calls `local.dropSession` on exactly this refusal. It is called after every write (`join.go:424,428`; `client.go:157`), and `enroll.go:164-169` does the same.
- This is frozen behaviour:
  - `surfaces.md:1452`: retired by rule with "its slot or conversation taken" gives `session_retired`.
  - `surfaces.md:1465`: "On `not_member` with `session_retired`, the CLI removes exactly the stored" entry.
  - D112 states the exception in so many words: "The exception is the resume of a rule-retired session, which keeps `not_member` with reason `session_retired`."
  - The slice-4 case `retired-resume-slot-taken` pins it (`seat-entry.json:732`, `seat_start_test.go:204`).

Why this is a known limit and not a fold:
- It already happens today for a full **role**. S3 adds a full **project** as a second way in.
- The base credential is not touched, so the agent is never locked out. It can re-enrol, but it gets the next number, and its old join seat stays vacant (that is already a listed known limit).
- To reach it, a project must be full and a session retired by rule (gone for at least `retirement_seconds`, 7 days by default) must come back inside its window. That is plausible but not common.
- The fix Codex proposes, a temporary `state_conflict`, would amend D112's explicit exception, the `surfaces.md` rows above, the slice-4 seat-entry case, and the existing role-full behaviour. That reopens a frozen contract.

Under the bar, this is a loss of continuity and a name, not of a credential that grants access. My recommendation is a known limit plus a follow-up issue. See Q1.

### 2. Neither user-facing join result shows the name — CONFIRMED, FOLD

- `enrollSession` (`internal/cli/enroll.go:620-660`) builds a completed result as `enrollData{... Session: &session ...}`. `enrollData` (`enroll.go:78-90`) has no seat member.
- `join_acknowledge` forwards that data (`internal/wake/joinform.go:237-255`).
- `cli.enroll.advance.response` is closed (`additionalProperties: false`, around line 249) and pinned (pins line 5). Its mcp-tools copy is `mcp-tools.schema.json:1609`.
- FR-001 says "report the name in the join result". The plan's claim that "no response schema changes to carry it" holds only for the HTTP `session.join` and `governance.acknowledge` replies, not for the CLI and MCP results that people actually see.
- Vector impact: **none.** I scanned every vector and fixture, and no frozen vector expects a completed `enroll advance` result: 0 objects with `waited_seconds` and a non-null `session`, and 0 with `boundary` `ready` or `channel`. So an optional member breaks nothing.
- Fold:
  - Add an optional, non-required `seat` member (seat id or null) to the enroll result.
  - `enrollSession` already reads `session.status` for that session, so it parses `Seat *string` from the same read. That also covers recovery after a lost reply, because recovery goes through `enrollSession` (`enroll.go:378-384`).
  - The session-id field is unchanged.

### 3. A named worker cannot become wake-ready — CONFIRMED, FOLD

- `ReadinessAllowed` (`internal/membership/seat_evidence.go:261-286`) returns `false` whenever `session.Seat != nil` and the observation has no `launch_id` (lines 269-271).
- `reportObservation` then records `applied: false` (`internal/status/observations.go:157-166`).
- On the client side, the supervisor sets `session.launch = seat.Reservation.ID` and clears the enrolment nonce for any seated binding (`internal/wake/supervisor.go:234-240`).
- Result: after S3, every ordinary named worker has no readiness. The default roster then excludes it with `wake_unknown` (`internal/roster/eligibility.go:59-62`). That is reached by every join. It also breaks the frozen roster vectors, whose team fixture has a worker with fresh readiness.
- Fold (server): in `ReadinessAllowed`, a session whose seat is bound to it and has **no reservation** follows the unseated rule. This uses the derived test that research 1.1 already declares exact (`BoundSession == session && Reservation == nil`). Launch-proof checks stay for seats with a reservation.
- Fold (client): the supervisor sets `session.launch` and clears the nonce only when `Reservation != nil`. D-9 already makes `Reservation` a pointer, so this is the same edit.

### 4. Named reconnect does not send `workspace_ref` — CONFIRMED (mechanism), KNOWN LIMIT

- `attempts.go:397` omits `workspace_ref` whenever the saved entry has a seat. The CLI saves any seat the server returns (`secrets.go:755-757`), and the attach marks every seated reconnect (`supervisor.go:159-161`). This is D67.
- For a join seat, the continuity join then inherits the previous intent's workspace (`join.go:614-616`), and `resolveContinuityWorkspace` (`join.go:553-560`) never runs.
- To reach it, the **same conversation** must come back from a **different clone**. Claude Code conversations are tied to their directory, and attach reconnects from its own process. So this is rare.
- The effect is a stale workspace mapping. No data, credential or conversation is lost.
- One-line known limit. The real fix needs the client to tell launch-backed bindings from named ones, which means a bearer-store change (D67), and the case is not worth it.

### 5. `project_full` responses — PARTLY, FOLD (wording)

- An explicit join to a full pair returns the menu, `ok` with `full_roles` (`join.go:317-355`, `menuResult`). That is today's D107/D134 behaviour for a full role, and the plan keeps it on purpose (research 4.3, the `joinRoleOpen` row). **No change**: an explicit full pair gets the same answer for project_full as for role_full.
- **Confirmed defect in C3.** The `session.join` response schema has a generic rule: when `data.reason` is `role_full`, `next_step.command` must match `seat status --seat ` (`http/session.join.response.schema.json:262-299`; cli at :240). C3 extends it to `project_full`.
  - But an offer acceptance is a `session.join` with `choice: accept_offer`. With no room it goes through `answerOffer` → `returnToMenu` (`offer.go:177-183`, `acknowledge.go:173-181`), which returns `choice_required` with `room.data()`.
  - After D-5 that data carries `reason: project_full` and no seat command, so the extended rule would reject a correct reply.
- Fold:
  - Key the C3 `next_step` rule on `reason ∈ {role_full, project_full}` **and** `required: [seat]`. That is the launch-redemption branch, the only one that carries `seat`.
  - Correct the quickstart step 7 wording: by command, the explicit join returns the menu with the full pair, not a refusal.

### 6. Removal misses vacant join seats; rebind drops a hold — CONFIRMED, FOLD

- The research 1.3 branch sits inside `seatSessionEnded`, which returns early unless `BoundSession == session.ID` (`seat_evidence.go:212-222`). After `gone`, the join seat is vacant with `BoundSession` null. So `depart` (`remove.go:168`) on a gone session leaves it vacant.
  - That is exactly the documented remedy for a full project ("`session remove` a crashed agent"), so normal operation reaches it.
- Removing a rule-retired session takes `supersedeRule` (`remove.go:124-125,136-139`) and never calls `depart`, so its join seat also stays vacant.
- `bindJoinSeat` sets `State "ready"` unconditionally (research 1.1). A seat paused by `seat.pause` (`seats.go:433-436`) is therefore silently unpaused when its conversation comes back.
- Fold:
  - Add one helper in `names.go`, `endJoinSeat(tx, session, retire bool)`. It acts only when `session.Seat` is in `join_seats`, records `ConversationRef == session.ConversationRef`, and has `BoundSession` null or equal to the session.
  - Call it from `seatSessionEnded` (the new no-reservation branch) and from `supersedeRule`.
  - `bindJoinSeat` uses `applyHold()` (`seats.go:443-448`) in place of a fixed `ready`.
  - `remove.go` joins WP05's owned files.

### 7. Configure can rewrite a vacant join seat — PARTLY, KNOWN LIMIT

- Confirmed that it can. Configuring an existing vacant seat replaces `seatConfiguration` (project, role) (`seats.go:310-315`) and can set or clear `conversation_ref` (`seats.go:322-324`). Only `state != vacant` is refused (`seats.go:346-348`).
- But it needs an operator `seat.configure` that names the join seat's id with the same machine, backend and provider (`seats.go:307-309`). That is a deliberate operator act on that seat, not normal operation.
- With 11's fold, `seat add` no longer lands on an existing number.
- Known limit, in one line: "An operator `seat configure` on a vacant join seat can change its pair or conversation. The returning conversation then goes on unnamed."

### 8. Length refusal: too broad, and missing from the wire allowlists — CONFIRMED, FOLD

- `newJoin` treats a launch as open (`join.go:317`), and launch redemption reaches `newJoin` with the seat's configured project and role (`seat_join.go:294`). The research 4.4 check "when project and role are named" would therefore refuse a launch whose existing seat id is fine.
  - Fold: check only when `r.LaunchID == nil` and the pair is open, after `joinRoleOpen`. An unpublished or full pair goes to the menu first.
- The CLI has a closed code allowlist, `responseCodes` (`internal/cli/client.go:189-195`), and `acceptReply` rejects any other code as `response_invalid` (`client.go:268-271`). The slice-1 envelope code enum is closed too (`schemas/envelope.schema.json` around line 108), and D112/D71 note an MCP envelope copy in wake.
  - C1 names only the per-operation enums. Without these copies the operator would see `response_invalid` instead of the refusal.
  - Fold: add `seat_name_too_long` to the envelope schema (and its MCP copy) in WP01, and to `responseCodes` in WP06.

### 9. Format 9 key layouts — CONFIRMED (layout), PARTLY (reopen)

- `newStoreWithMeta` rejects a family with no key layout (`internal/storage/families.go:108-110`). The layout table (`internal/storage/keylayout/keylayout.go:51-59`) has neither `seat_numbers` nor `join_seats`. WP02 does not own that file. Confirmed.
- The strict reopen rejects an absent family unless it is `Additive` (`store.go:144`). The precedent is `manager/signals`, `Additive: true` (`step8.go:86`, `signalrecord.go:53`). So no bucket creation is needed: mark both families `Additive: true` in the live (`shapes.go`) and frozen declarations. An empty `join_seats` is then valid after migration.
- Fold, in WP02:
  - Add `"seat_numbers": {PartString, PartString}` and `"join_seats": {PartString}` to the membership layouts.
  - Mark both families `Additive: true`.
  - The step-9 test strictly reopens the migrated store.
  - Add `internal/storage/keylayout/keylayout.go` to WP02's owned files.

### 10. Restore can reissue a name — CONFIRMED (mechanism), KNOWN LIMIT

- Restore replaces the store with the snapshot and carries forward only later join intents (`internal/install/restore.go` around line 565). A counter row from the snapshot is older than the live one, so numbers given after the snapshot can be given again.
- Restore is disaster recovery and not normal operation. It moves the identity epoch, so the sessions that held those names cannot come back anyway.
- Known limit, in one line: "After `controller restore`, numbers given after the snapshot can be given again."

### 11. `seat add` numbering — PARTLY

- **Cross-machine same N** (`m1-p-r-3` and `m2-p-r-3`): this needs two operators adding seats for one pair on two machines at the same moment. It is rare, the server bump keeps the counter at or above both, and P2 already accepts the race. **Known limit.**
- **An interrupted no-name add, then a rerun.** Today the default name is deterministic (`seatadd.go:92-94`), so a rerun takes the same lock and resumes `provision.json` (`seatadd.go:113-142`).
  - Under option (c), once the first configure has succeeded (`seatadd.go:176-180`), the list shows N, so the rerun picks N+1. It strands the first seat and its checkpoint (a partial clone, a conversation, retry keys) and makes a second one.
  - A rerun after an interrupted clone is what the checkpoint exists for, so this is normal operation. **Fold.**
- Fold in WP07:
  - Before numbering, scan the local seat state directories for an unfinished `provision.json` (step not `approved`) whose recipe (`sameRecipe`) matches project, role, machine, backend and repo. Resume it.
  - Only otherwise compute N from `seat list --all`.
  - An explicit `--seat` and replay are unchanged.
  - I do not recommend Codex's in-transaction counter check: it would refuse legitimate explicit pattern names.

### 12. The scripted `"seat": null` amendment — CONFIRMED, FOLD (QUESTION Q2)

I classified all 484 `"seat": null` occurrences with a script that tracks the setup chain (`extends`) and which binary served each step (`secondary_executable`). They sit in 46 vector files plus 7 fixtures.

| Class | Count | Rewrite |
|---|---|---|
| A. Session view in a single-session reply (join, acknowledge, refresh, leave and so on), candidate binary | 266 | null → seat string (variable) |
| B. Session view in `session.status` lists, candidate binary | 108 | null → seat string (variable) |
| C. Session view in fixtures `team`, `lease-expiry-team`, `program_team`, `wake-two-projects`, `wake-program-channel`, `wake-notify-channel`, candidate binary | 13 | null → seat string; these **bind** the variable |
| D. **Sessions minted by the pinned format-4 binary**: `format4-team` fixture (3), and `store-migrate.json` vectors `st-migrate-format-4-acknowledgements` (3) and `st-migrate-format-5` (3), including reads by the candidate after migration (for example `store-migrate.json:2713`) | 9 | **must stay null** (FR-012; the migration creates no seats) |
| E. Away alert data `alert.away.seat` | 53 | null → seat string, **plus** the rendered body text: 66 occurrences of `seat none` in 6 files (for example `lead-absent.json:528`) become `seat <name>` through a `templates` rule |
| F. Roster `eligible[].seat` | 35 | **shape changes**: null → `{"id": <seat var>, "state": "ready"}`, as for launched seats (`seat-ready.json:1845`, `eligibility.go:69-79`). A candidate that is absent keeps null (`eligibility.go:69`, `!absent`), but no frozen eligible entry is absent |
| G. Stored session records (`store` step expectations, `store.json` st-e, st-c1, st-request-expiry) | 4 | null → seat string; a raw-record expectation, not a reply |

Classes that are **not** ordinary-join string results:
- D must not change.
- E, F and G change, but not by the plain "null → bound string" rule. F changes shape, E also changes a text body, and G is a store record.

Other blockers for the amendment:
1. **OI-44 rejects the binding.** A bound string that contains `example` fails (`internal/contracttest/match/body.go:249-253`) unless `notMinted` exempts the variable (`internal/contracttest/run/run.go:687-690`; today only `menu.choice` and launch `attach_command`). Every fixture name starts `example-machine-…`.
   - Companion change: a one-line `notMinted` rule for seat variables, for example a name suffix `.seat`. The precedent is the attach command, which also embeds echoed inputs.
   - Alternative: the script writes literal expected names. That needs a per-vector simulation of N, which is more fragile.
2. **The 51-character name is real.** `example-machine-reviewer` + `-example-project-reviewer-1` = **51** characters (computed). The worker gives 47 and the lead 43.
   - The reviewer joins in the shared `team` and `lease-expiry-team` fixtures, so every vector built on `team`, `team_cli`, `program_team`, `seated`, `lease-expiry-team` and the slice-4a wake fixtures would fail at setup with `seat_name_too_long`. That is 88 vector instances in 23 files.
   - `format4-*` fixtures are not affected, because the old binary has no cap.
   - Companion change: rename the reviewer machine in `fixtures/project.json` and `fixtures/lease-expiry-project.json` (2 occurrences each) and its 2 echoes in `roster.json`, for example to `example-m-reviewer`, which gives 45 characters. Leave `format4-project.json` as it is.
3. **Vector-local joins over 48** (HTTP `session.join` only; CLI joins not counted):
   - `roster.json`: worker3 and worker4 as reviewer, 50 each;
   - `join.json`: worker3 as reviewer, 50;
   - `messaging.json`: worker3 as operator, 50, twice;
   - `restore.json` (slice 5): `example-machine-unused-worker` and `example-machine-new-worker` as worker, 54 and 51;
   - `enroll-lead.json` on `program_team`: `example-machine-other-worker` and `-other-worker-2` in example-other as worker, 51 and 53;
   - `lease-expiry-team` vectors: `example-machine-worker` as reviewer, 49, three times.

   Some of these are unpublished or full pairs that never reach the length check once 8's fold orders it after `joinRoleOpen`. The rest need a shorter machine in that vector, which touches 1 to 9 strings per file. The amendment script should list every candidate-binary join on an open pair whose name exceeds 48, and fail on any.
4. **Readiness.** Fixture workers with fresh readiness only stay ready if 3's fold lands. Roster vectors fail without it.
5. **Gate files.** `internal/contracttest/gates/frozen_fields_test.go` must allow exactly these rewrites (the D112 precedent), and the frozen-vector digest files (`frozen-vector-ids.txt`, `frozen-superseded-d109.txt` where they apply) must be updated.

Recommendation: keep the scripted amendment, with **per-class rules** (A, B, C, E, F, G as above, D excluded by the producing binary). Bind on first sight, keyed by the session-id variable of the same view, and use `vars` afterwards. Treat items 1-3 as companion changes that the lead rules on (Q2).

### 13. `project.limits` enumeration, order and security wording — PARTLY, FOLD (wording)

- `Roles()` scans `policy_current` and **sorts roles alphabetically** (`internal/governance/policies.go:92-113`). That contradicts research 5's "roles in published order".
- A project in `governance/projects` with no current policy is left out. Such a project has no roles, so no join, so this is rare.
- Settings inspection already enumerates `governance/projects` and then `ProjectRoles` (policy order) (`internal/api/run_files.go:69-80`). Reusing that pattern costs the same as `Roles()`. Fold as wording.
- Security wording: on a successful authentication the pipeline clears lockout failures (`clearFailures`, `pipeline.go:343-345`), and failures write lockout state (`pipeline.go:224-230`). So "writes nothing" must mean **no domain write** (the `PureRead` transaction, `pipeline.go:62`).
- The bearer list base, session, registration and producer is right. `Registration` is a kind (`op/op.go:15-20`). Codex's remark about launch proofs does not apply to anything the plan says.

### 14. Gates and quickstart — CONFIRMED, FOLD

- **G1** runs after WP01 and WP02, but WP01 lands the amended vectors that expect names, and names arrive only in WP05. So G1 cannot pass. Scope G1 to the format-9 vectors: `store-migrate.json`, `store-reopen.json`, slice-5 `migrate-report.json`, plus the schema and pin gates.
- **G2** runs after WP03-WP05, before the attach and CLI changes (WP06). CLI and attach vectors (`cli-attach.json`, `cli-join.json`, the slice-4a wake vectors) need WP06. Scope G2 to HTTP vectors, and add **G3**, the full CI-faithful vectorgate, after WP06 and WP07, before WP08.
- The quickstart publishes no role limits, and the built-in limit is 1 (`internal/adminsettings/settings.go:243-244`), so step 3's second worker would get the menu.
  - Fold: set `projects.example-proj.role_limits.worker: 4` in the scratch settings at step 1.
  - The NFR-002 race test sets the worker limit to at least 20, through the fake settings or `Policies`.

---

## Plan edits (replacement snippets)

### plan.md

**Summary, first bullet list.** Replace the line
> - The seat id is the agent's name, `<machine>-<project>-<role>-<N>`. It is reported as `session.seat` in the join result, the roster and session status, so no response schema changes to carry it.

with
> - The seat id is the agent's name, `<machine>-<project>-<role>-<N>`. It is reported as `session.seat` in the HTTP join and acknowledgement replies, the roster and session status. The CLI `enroll advance` result and the `join_acknowledge` tool result gain an optional `seat` member, filled from the session read the CLI already makes (review r1 #2).

**Summary, the length bullet.** Replace
> - A name that would exceed the 48-character seat-id limit is refused `seat_name_too_long` by command, and listed in the form as not accepting (`name_too_long`).

with
> - A name that would exceed the 48-character seat-id limit is refused `seat_name_too_long` by command, only for a join with no launch whose pair is open, and listed in the form as not accepting (`name_too_long`). The code is added to the shared envelope enum, its MCP copy and the CLI response-code list (review r1 #8).

**Summary, store bullet.** Replace
> The store moves to format 9: two new families, `membership/seat_numbers` and `membership/join_seats`, seeded by an offline migration step.

with
> The store moves to format 9: two new additive families, `membership/seat_numbers` and `membership/join_seats`, with their key layouts, seeded by an offline migration step (review r1 #9).

**Design decisions: add after D-4's bullets:**
> - A join seat ends through one helper, `endJoinSeat` in names.go. It acts only on a seat in `join_seats` that records the session's conversation and is bound to the session or to nothing. `seatSessionEnded` (gone → vacant; left or retired → retired) and `supersedeRule` (removing a rule-retired session → retired) both call it, so `session remove` of a gone or rule-retired session retires its seat (review r1 #6).
> - A rebind uses `applyHold()`, so a paused join seat stays paused.

**Design decisions: replace D-9:**
> - **D-9 Unlaunched bound seats** (research 1.5). `wakeSeat.Reservation` becomes a pointer, and a bound seat without a reservation is read as unlaunched. Attach sets the launch and drops the enrolment nonce only when there is a reservation. On the server, `ReadinessAllowed` applies the unseated rule to a session whose seat is bound to it with no reservation, so a named worker becomes wake-ready (review r1 #3).

**Design decisions: replace D-8's last sentence:**
> A same-machine race is refused `state_conflict`, and a rerun takes the next number (known limit). A rerun first resumes an unfinished local `provision.json` with the same recipe, so an interrupted add never moves to a new number (review r1 #11).

**Design decisions: replace D-11:**
> - **D-11 Scripted vector amendment** (lead ruling L1; classes from review r1 #12).
>   - WP01 commits a script that rewrites frozen vectors by class:
>     - session views in replies, in status lists and in fixtures: `"seat": null` → the seat variable, bound on first sight (keyed by the view's session-id variable) and compared with `vars` after that;
>     - away alerts: `away.seat` → the variable, and the body text `seat none` → `seat {var}` by a `templates` rule;
>     - roster `eligible[].seat`: null → `{"id": var, "state": "ready"}`;
>     - stored session records: null → the variable.
>   - Sessions minted by the pinned format-4 binary keep null.
>   - The script fails if any candidate join on an open pair would make a name over 48 characters.
>   - Companion changes, as ruled: the `notMinted` rule for seat variables, the shorter reviewer machine in the `project` and `lease-expiry-project` fixtures, and per-vector machine changes for the joins the script lists.
>   - The WP01 review checks the diff against these rules, and that the script reproduces it exactly from the base. D135 records the classes, the companion changes and the script path.

**Test budget: replace the bullet**
> - `project.limits` refuses every non-operator bearer kind (base, session, registration, producer) and writes nothing.

with
> - `project.limits` refuses every non-operator bearer kind (base, session, registration, producer) and makes no domain write. Its handler runs in a `PureRead` transaction. The pipeline's lockout bookkeeping is expected.

**Test budget: add**
> - A named worker's ordinary readiness report is applied, and it appears in the default roster (r1 #3).
> - `session remove` of a gone session and of a rule-retired session retires its join seat (r1 #6).
> - The 20-way race test runs with the worker limit at least 20.

**Decomposition sketch: replace the G1 and G2 lines and add G3:**
> - **G1:** a real-binary vectorgate run after WP01 and WP02, scoped to the format-9 vectors (`store-migrate.json`, `store-reopen.json`, slice-5 `migrate-report.json`) and the schema and pin gates. Named-join vectors are expected red until WP05.
> - **G2:** a vectorgate run after WP03 to WP05, scoped to the HTTP vectors. CLI, attach and slice-4a wake vectors are expected red until WP06.
> - **G3:** the full CI-faithful vectorgate (8 shards) after WP06 and WP07, before WP08. Zero product failures.

**Known limits (add a short list under "What a gone agent's seat does", or in D135 item 7):**
> - A rule-retired session that comes back to a full role or project gets `session_retired` (D112's exception, unchanged). The CLI drops its session bearer, and the conversation re-enrols under the next number.
> - A reconnect of a named session does not send `workspace_ref` (D67), so a conversation that comes back from another clone keeps its old workspace mapping.
> - An operator `seat configure` on a vacant join seat can change its pair or conversation. The returning conversation then goes on unnamed.
> - After `controller restore`, numbers given after the snapshot can be given again.
> - Two machines adding a seat for one pair at the same moment can both take the same N, with different machine prefixes.

### research.md

- **1.1, "The join result":** append
  > The CLI and MCP results do not carry `session`'s view. `enrollSession` (cli/enroll.go:620-660) reads `session.status` and reports the session id only. It gains an optional `seat` from that read (r1 #2).
- **1.3:** replace the body after the first sentence with
  > A join seat has no launch, so nothing would ever release it. Add `endJoinSeat(tx, session, retire)` in names.go. It acts only on a seat that is in `join_seats`, records `ConversationRef == session.ConversationRef`, and has `BoundSession` null or equal to the session. It sets `retired` when `retire`, and otherwise `vacant`, clears `BoundSession` and keeps `ConversationRef`.
  > - `seatSessionEnded` calls it when `r.Reservation == nil`, before the `BoundSession` test, with `retire` set for left or retired.
  > - `supersedeRule` (remove.go:136-139) calls it with `retire`, because removing a rule-retired session never reaches `depart`.
- **1.4, the continuity bullet:** replace "call `bindJoinSeat` (ready)" with "call `bindJoinSeat`, which sets `BoundSession` and then `applyHold()` (ready, or paused when held)".
- **1.5, Attach bullet:** append
  > The supervisor sets `session.launch` and clears the enrolment nonce only when `Reservation != nil` (supervisor.go:234-240). `ReadinessAllowed` (seat_evidence.go:261-271) treats a session whose seat is bound to it with no reservation as unseated, so its ordinary readiness is applied (r1 #3).
  >
  > Known limit: `WithSeatedReconnect` and the saved seat (cli/attempts.go:397) also stop `workspace_ref` for a named session, so a conversation that comes back from another clone keeps its old mapping (r1 #4).
- **3.3:** add after "Register `Step{...}`":
  > Both families are `Additive: true` (precedent step8.go:86), and `keylayout.go` gains `membership/seat_numbers {PartString, PartString}` and `membership/join_seats {PartString}`. Registration refuses a family without a layout (storage/families.go:108). The step test strictly reopens the result (r1 #9).
- **3.4 (c):** add a sub-bullet
  > - Before numbering, the client looks in its seat state directories for an unfinished `provision.json` whose recipe matches. If it finds one, it resumes it with its seat, conversation and retry keys (r1 #11).
- **4.4, "By command" first sub-bullet:** replace with
  > - `newJoin` (join.go:312-368) checks the length only when `r.LaunchID == nil` and `joinRoleOpen` found the pair open. A launch keeps its configured seat id. A name that would not fit is refused `seat_name_too_long` and commits nothing.
- **5, response paragraph:** replace "The projects are the known ones (published roles, through `s.Roles`), in the order of the policy read. The roles are in published order." with
  > The projects come from `governance/projects` and the roles from `ProjectRoles`, in policy order, as settings inspection does (api/run_files.go:69-80). A project with no policy is listed with no roles.
- **5, "It can never write":** append
  > "Never writes" means no domain write. The pipeline's lockout bookkeeping on authentication (pipeline.go:224-230, 343-345) is expected.
- **9, WP table:**
  - WP02 owned files add `internal/storage/keylayout/keylayout.go`.
  - WP05 owned files add `internal/membership/remove.go`.
  - WP06 owned files add `internal/cli/enroll.go` and `internal/cli/client.go`.
  - G1 and G2 acceptance as in the plan snippet above, and add the G3 row.
- **10, risk table:** replace the first `likely` row's mitigation with
  > Ruled L1 = (a), with per-class rules and companion changes (plan D-11, review r1 #12).

### contracts/contract-changes.md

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

### quickstart.md

- Step 1: append
  > In the scratch admin settings set `projects.example-proj.role_limits.worker: 4` (the built-in limit is 1).
- Step 7: replace "By command: refused with `reason: project_full`, `limit 2`." with
  > By command (`enroll advance --project example-proj --role worker`): the menu lists the pair under `full_roles` with "Project example-proj is full (2 of 2)". Acknowledging a pair that filled in the meantime gives `choice_required` with `reason: project_full`, `limit 2`.

---

## QUESTIONS

**Q1 (lead).** A rule-retired session coming back to a full project gets `session_retired`, and the CLI drops its session bearer, so the conversation re-enrols under a new number (finding 1).
- **Recommendation:** accept it as a one-line known limit for S3 and file a follow-up issue. It is D112's frozen exception, already true for full roles. Changing it reopens D112, `surfaces.md:1452/1465` and the slice-4 `retired-resume-slot-taken` case.
- If the lead wants it folded, the smallest change is in `resumeDecision` (resume.go:66-69): when the window is open and there is no room, return `state_conflict` with `room.data()` and the same command. All four callers pick it up. That amends D112's exception in D135, plus the seat-entry case and its tests, and adds `resume.go` to WP04.

**Q2 (lead).** Companion changes for the scripted amendment (finding 12).
- **Recommendation:** approve all of the following in D135 as part of L1:
  - (a) the per-class rules, including the roster object shape, the alert `seat none` text template and the store-record class;
  - (b) the one-line `notMinted` exemption for seat variables, which OI-44 otherwise blocks;
  - (c) renaming the reviewer machine in the `project` and `lease-expiry-project` fixtures to `example-m-reviewer` (51 → 45 characters);
  - (d) per-vector machine changes for the vector-local joins that the script reports over 48.
- The alternative to (b) is literal expected names, which needs the script to simulate N for each vector. I advise against it.

**Q3 (optional, lead).** Finding 4: should a named reconnect from another clone be re-checked? I recommend no for S3 (rare, no loss). A real fix needs a launch-backed marker in the bearer store (D67).
