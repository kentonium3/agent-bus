# S3 post-plan review r2: verification and folds

By architect-alphonso (Claude Opus 5.5), 2026-12-27. This verifies `postplan-r2.md` (Codex, CHANGES NEEDED, 8 findings) against the primary checkout at `b97caf66`, with plan.md modified in the working tree (the r1 folds). I read the code myself for each finding. Nothing in the repo was edited. I applied the review bar and lean-delivery@1 (`block:sha256:0a96fb54…`). This is the review cap, so these folds get no third Codex round.

Paths are relative to the repo root.

## Table

| # | Finding (short) | Verdict | Fold / limit | WP |
|---|---|---|---|---|
| 1 | Mint's `conversationUnowned` rejects valid joins | CONFIRMED | FOLD | WP05 |
| 2 | Format 9 breaks `controller.status` | CONFIRMED | FOLD | WP01, WP02 |
| 3 | r1 fold #2 reads `wake.status`, which has no seat | CONFIRMED | FOLD (correct r1 #2) | WP06 |
| 4 | An overlength explicit `enroll advance` returns an OK menu | CONFIRMED | FOLD, option A | WP04, WP05 |
| 5 | `project.limits` CLI schema would panic the loader | CONFIRMED | FOLD | WP01, WP06 |
| 6 | Expectations the script misses | CONFIRMED | FOLD: classes H-M; seat menus avoided by one rule | WP01, WP05 |
| 7 | Join seats block hosted-backend disable | CONFIRMED | FOLD | WP07 |
| 8 | Walkthrough and rollout wording | CONFIRMED | FOLD (wording) | plan, research, contracts, quickstart |

Summary: all 8 are folded. Three folds are wording or a correction (3, 5 in part, 8). One choice goes to the lead (Q1: hide join seats from the default seat menu).

---

## Per-finding detail

### 1. Mint calls `conversationUnowned` — CONFIRMED, FOLD

The two rules work at different scopes:
- `conversationUnowned` (`internal/membership/seats.go:213-223`) scans **every** seat that is not retired, for **any** agent. It refuses when that seat records the conversation, or when a reservation holds it.
- `conversationHeld` and `conversationFree` (`resume.go:100-118`, `acknowledge.go:199-205`) scope the conversation **per agent** (`r.Agent == agent`) and per session state. That is the frozen D109 holder rule.

Both cited vectors are real and would break:
- `join.json:3986`, **`join-conversation-per-agent`**: "Different agents can mint sessions for the same conversation reference." After the first agent's mint, its join seat records the conversation, so the second agent's mint would be refused `state_conflict {seat}`.
- `join.json:18034`, **`join-resume-retired-past-window`**: past the window, "the printed command enrols fresh". The old join seat stays `vacant` (a known limit) and records the same conversation, so the fresh enrolment would be refused.

**`conversationFree` is the right authority** for ordinary joins, and the mint already applies it (acknowledge.go:196-205). The seat check exists for one purpose: an operator seat that records a conversation before it joins (adoption preparation), and outstanding launch reservations.

Fold:
- `nameSeat` replaces the `conversationUnowned` call with `operatorSeatOwns(tx, conversation)`. It is the same scan, but it **skips seats listed in `join_seats`**. That leaves operator seats and reservations covered, and join seats from earlier conversations are never a blocker.
- Two join seats may then record one conversation reference: different agents, or the same conversation before and after its window. That is harmless, because continuity rebinds only `session.Seat`, the session's own seat (research 1.4).
- `seat.configure` keeps `conversationUnowned` unchanged, so adoption still refuses a conversation that a join seat records.
- Both vectors stay unchanged and are the test.

### 2. `controller.status` and the format-9 inventory — CONFIRMED, FOLD

- `buildStatus` errors on any registered family that is missing from `familyReads` (`internal/status/controller.go:128-134`; the map is at :33).
- The HTTP schema pins an ordered `prefixItems` inventory with `minItems: 36` (`slice-5 http/controller.status.response.schema.json:452-...`), and the CLI schema does the same (:121).
- The migrate test maps `len(frozenFamilies)-1` to the signals list (`internal/storage/migrate/families_test.go:174`). At format 9 that key becomes 9, so format 8 is left untested and format 9 is tested against the wrong list.
- 30 status-family expectations sit in 7 slice-5 vector files: `status.json` 17, `retention.json` 4, and `compact.json`, `snapshot.json`, `migrate-report.json`, `restore.json` and `logs.json` with 1-2 each.

Fold:
- **WP02:**
  - Add `"membership/join_seats": statusRead` and `"membership/seat_numbers": statusRead` to `familyReads`. Add `internal/status/controller.go` to WP02's owned files.
  - In `families_test.go`, replace the computed key with explicit `8: signals` and `9: names`, where `names = signals + {membership/join_seats "s" index, membership/seat_numbers "ss" record}` in sorted position.
- **WP01:** in both controller.status schemas, insert the two `prefixItems` entries in name order (after `membership/join_intents`: `join_seats` index, then `seat_numbers` record), and set `minItems` from 36 to 38.
- **WP01 (script class M):** each status `families` array gains the two rows. Where a vector has joined sessions before the read, `membership/seats.records` and the new families' `records` rise by the number of join seats and pairs.

### 3. r1 fold #2 reads the wrong source — CONFIRMED, FOLD (correction)

- `enrollSession` calls `wake.status` (`internal/cli/enroll.go:608-616`), not `session.status`. Its rows are `WakeSession` (`internal/core/types.go:292-299`) and carry no seat. My r1 text said `session.status`. That was wrong, and the fold as written would always give null.
- The bearer store that `enrollSession` already loads (`before`, enroll.go:609) holds the seat. The CLI saves `sessionEntry.Seat` from the server's session view when it promotes the bearer (`internal/cli/secrets.go:754-757`).
- `renderEnroll` (`enroll.go:774-...`) prints only the selected fields, so the default text output would not show the name.

Fold (WP06, `internal/cli/enroll.go`, already owned):
- Set `data.Seat` from the entry in `before` whose conversation **and** session id match. Leave it unset when there is none.
- `renderEnroll` prints one line, `Agent name: <seat>`, when it is set.
- `join_acknowledge` forwards the same data.
- No frozen vector expects a completed enroll result (r1 measurement), so this costs one unit test.

### 4. An overlength explicit `enroll advance` returns an OK menu — CONFIRMED, FOLD (option A)

- `enroll advance` always sends its first join unscoped (`enroll.go:313-319`). It sends the scoped answer only for a pair the server menu **offers** (`enrollMenu`, `enroll.go:398-425` and 740-760). It returns `ok` with the menu otherwise (:495).
- r1's design lists an overlength pair under the server menu's `full_roles` (research 4.4, "The server menu"). So the scoped guard in `newJoin` is never reached, and FR-008's refusal by command never happens.
- The menu answer does go through `newJoin`: `checkMenuAnswer` passes an available intent through to `newJoin` (`join.go:270-305`).

The two options:
- **(A) Recommended.** Keep the length filter in `join.choices` only, which covers the form (FR-007). The **server menu** lists a pair by occupancy alone, so an overlength but open pair is offered. The CLI then sends the scoped answer, and `newJoin` refuses `seat_name_too_long` with its next step.
  - Cost: one branch **removed** from the menu design. No CLI change and no schema change.
  - A bonus: no frozen menu expectation changes for length, which drops the r2 #6 menu-preflight concern. For example, `join-menu` offering reviewer to a worker with a 49-character name stays as frozen.
- (B) Carry a structured length reason in `full_roles`, and have the CLI turn an explicitly requested pair into the refusal. That means CLI logic, a shape change and more vectors. Rejected.

Fold: delete the "server menu (joinMenu) lists that pair under `full_roles`" bullet of research 4.4. `name_too_long` exists only in `join.choices`. The command gets `seat_name_too_long` from `newJoin` (WP05) or at mint. WP04's menu change counts occupancy only.

### 5. `project.limits` CLI schema and registration — CONFIRMED, FOLD

- The CLI result loader handles a type array only as nullable **string** (`internal/cli/shapes.go:209-211`). Otherwise it falls through to `panic("unsupported result schema")` (:227). C7's `"type": ["integer","null"]` would therefore panic at load.
- `oneOf` with null is supported (`shapes.go:173-180`).
- Results are validated per registered operation (`client.go:330-339`). An operation that is not registered fails as `response_invalid`.
- The precedent `cli/signal.status.response` lists the HTTP operator codes plus the CLI-local codes (`usage_invalid`, `confirmation_required`, `interrupted`, `credential_missing`, `insecure_endpoint`, `root_not_found`, `unsafe_location`, `outcome_unknown`, `bus_unreachable`, `response_invalid`, `redirect_refused`, `response_too_large`, `could_not_check`, `prerequisite_missing`), lines 15-38.

Fold:
- **WP01:** in C7, change `value` to `{"oneOf": [{"type": "null"}, {"type": "integer", "minimum": 1, "maximum": 64}]}`. The CLI schema's code enum is signal.status's full list.
- **WP06:** define `project.limits` in `commands.go` (`define(..., get, operatorBearer, 200, ...)`, as at :262) and add it to the result-shape list in `shapes.go:45`. Add `internal/cli/shapes.go` to WP06's owned files. The unit test is that the CLI loads its schemas, which already runs at init.

### 6. Expectations without `"seat": null` — CONFIRMED, FOLD

I verified each mechanism and counted the frozen expectations.

| Class | Mechanism (code) | Frozen expectations | Rewrite |
|---|---|---|---|
| **H** Wait declarer | `r.DeclaredBy = {role, seat omitempty}` from the caller (`internal/manager/waits.go:385-390`) | 158 `declared_by` objects without `seat`, in 7 files | add `"seat": <var of the declarer's session>` |
| **I** Wait end actor | `waitActor` returns the seat before the role (`waits.go:547-555`), used at :666 and :698 | 45 `end.by` role strings (`worker` 40, `reviewer` 4, `lead` 1), in about 9 files. `operator`, `rule` and session-id values are unchanged | role string → seat var |
| **J** Ambiguous owner command | `role_owner_ambiguous` adds `--owner-seat <seat>` when a holder has a seat (`internal/manager/commitments.go:307-326`) | 1, `commitments.json:418` (`next_step.command: null`) | null → `templates`: `agent-bus commitment create --conversation <C> --owner-seat {var} --statement '<statement>'` (or `--project` for an operator) |
| **K** Seat menus | `menuSeats` lists every non-retired seat, sorted by project, role, id (`seats.go:551-563`). Team join seats insert rows and shift indexed pointers such as `/data/choices/0/...` (`seat-acceptance.json:704`) | about 58 `seat.status` replies in 7 slice-4 files, plus their pointers | **avoided by a rule, not rewritten**: see Q1 |
| **L** `join.choices` name check | the form's `name_too_long` | 1: `jc-choices-read` (setup `project`). Its worker (`example-machine-worker`) reading the `reviewer` pair gives 49 characters | the reviewer pair becomes `accepting: false, reason: "name_too_long"`, and the step note is updated |
| **M** Status inventory | finding 2 | 30 `families` arrays in 7 slice-5 files | finding 2's rows and counts |

Under option A (finding 4), the **server menu** has no length filter, so offered pairs need no preflight. The script's length preflight covers:
- (i) every candidate-binary join on an open pair;
- (ii) every `join.choices` read: the reading agent's machine combined with each listed pair.

Only `jc-choices-read` trips (ii). I recommend amending it under class L rather than renaming `example-machine-worker`, which appears 63 times in 17 files.

Not a script class. With a named declarer, wait-change authority also admits the declarer by seat (`waits.go:580`). A frozen vector that expects `forbidden {capability: owner}` for a declarer whose lease went elsewhere could **change outcome**. The script cannot rewrite that. If a G2 or G3 run shows one, it goes to the lead as a ruling, not into a class. I found no such vector by inspection, but I did not search exhaustively.

Fold (WP01): the script gains classes H, I, J, L and M, each with a count and a check that nothing falls outside the classes, as ruled in Q2. Class K is avoided as described in Q1 (WP05, `seats.go`, already owned).

### 7. Hosted-backend disable — CONFIRMED, FOLD

- `HostedSeatSnapshot` lists every non-retired seat with its backend (`seats.go:565-586`). It is reached through the private route (`internal/api/run.go:159-166`) and the offline read.
- `checkDisable` returns `could_not_check` on any backend other than `terminal` or `hosted` (`internal/install/hosted_feature.go:373-376`). With S3, every ordinary join adds an `attended` seat, so normal operation reaches this.
- Fold (WP07, add `internal/install/hosted_feature.go` to its owned files):
  - Accept `attended` as a known backend. The hosted blocker predicate (:377-379) is unchanged.
  - One unit test: an attended seat in the snapshot does not block disable.
- The Q1 rule would not cover this, because the snapshot reads the unfiltered list. That is right, since the snapshot comment says so (`run.go:170`).

### 8. Walkthrough and rollout wording — CONFIRMED, FOLD (wording)

- Settings are read once at start (governance/settings.go:12-16), but quickstart step 1 starts the controller before setting the worker limit.
- `enroll advance` requires `--conversation` (`enroll.go:123`).
- **The old-client symptom is wrong in plan, research §7 and C10.6.**
  - The CLI result decoder reduces an enum to a plain string (`shapes.go:221-225`), and the comment at :188-189 leaves value checks to the frozen tests. So an old CLI **accepts** `project_full` and `name_too_long`.
  - The old form renders `notAcceptingWords[reason]` (`internal/wake/joinform.go:99`), so it shows an **empty** reason label for an unknown reason.
  - The old-attach `state_conflict` claim is accurate (`internal/wake/poller.go:36`).
  - The clients-first ruling stands.

---

## Plan edits (replacement snippets)

### plan.md

**D-1, first sub-bullet:** replace
> - It reads the agent's machine and provider, allocates N, and checks `conversationUnowned`.

with
> - It reads the agent's machine and provider and allocates N. The conversation rule stays `conversationFree` (per agent, D109), which the mint already applies. In addition, `operatorSeatOwns` refuses a conversation that an **operator** seat records or that a reservation holds. It is `conversationUnowned`'s scan with join seats skipped, so different agents with one conversation reference, and a fresh enrolment after the resume window, are admitted (review r2 #1; vectors `join-conversation-per-agent`, `join-resume-retired-past-window`).

**Summary, the length bullet:** replace it with
> - A name that would exceed the 48-character seat-id limit is refused `seat_name_too_long` by command (in `newJoin` for a join with no launch on an open pair, and again at mint). The form lists the pair as not accepting (`name_too_long`, `join.choices` only). The server menu lists pairs by occupancy alone, so an explicit or default `enroll advance` reaches the refusal (review r2 #4). The code is added to the shared envelope enum, its MCP copy and the CLI response-code list (review r1 #8).

**Summary, the result bullet:** replace "filled from the session read the CLI already makes (review r1 #2)" with
> filled from the saved bearer entry for that conversation and session, which holds the seat from the acknowledgement reply, and printed as `Agent name: <seat>` (review r2 #3).

**D-5:** replace "The menu and `joinRoleOpen` use the same predicate (amending D107's holders-only menu)." with
> The menu and `joinRoleOpen` use the same occupancy predicate (amending D107's holders-only menu). The menu does not filter by name length (review r2 #4).

**D-7, append:**
> The CLI result schema spells the maximum as `oneOf` null or integer, because the CLI loader does not take an integer type array (cli/shapes.go:209-227). Its code enum is signal.status's operator list plus the CLI-local codes. WP06 registers the command and its result shape (review r2 #5).

**D-11, add to the class list:**
> - wait `declared_by` of a session declarer: add `seat` (class H, 158);
> - wait `end.by` role strings → the seat var (class I, 45);
> - the `role_owner_ambiguous` command in `commitments.json` → its `--owner-seat` template (class J, 1);
> - `jc-choices-read`'s reviewer pair → `accepting: false, reason: name_too_long` (class L, 1);
> - controller.status `families`: two new rows, and records counts where joins happened (class M, 30 arrays in 7 files).
>
> Seat menus are not a class (Q1 rule). The length preflight covers candidate joins on open pairs and every `join.choices` read. An outcome change, such as a wait authority change, is not a class: G2 or G3 shows it, and it goes to the lead (review r2 #6).

**New D-12:**
> - **D-12 Join seats and other seat readers** (review r2 #6, #7). The default seat menu (`seat.status?menu=true` without `all`) leaves out seats listed in `join_seats`, because a join seat can't be started (D121). `seat list --all` shows them, and `install seat add` numbering reads that list. The hosted-disable check accepts `attended` as a known backend.

**Restart and upgrade table, client row:** replace "and an old client rejects the new `join.choices` reasons (`response_invalid`)" with
> and an old form shows an empty reason label for `project_full` and `name_too_long`. The old CLI accepts them as strings (review r2 #8).

**Test budget, add:**
> - `join-conversation-per-agent` and `join-resume-retired-past-window` pass unchanged (r2 #1).
> - controller.status on a format-9 store, and the migrate family matrix at 8 and 9 (r2 #2).
> - The hosted disable is not blocked by an attended seat (r2 #7).

**Decomposition sketch:** under WP02, add `internal/status/controller.go`. Under WP06, add `internal/cli/shapes.go`. Under WP07, add `internal/install/hosted_feature.go`.

### research.md (append as "Post-plan review round 2 folds")

- **1.1, step 3:** replace with
  > 3. Checks the conversation against operator seats only: `operatorSeatOwns(tx, r.ConversationRef)`, the `conversationUnowned` scan (seats.go:213-223) skipping seats listed in `join_seats`. A conversation that an operator seat records or a reservation holds is refused `state_conflict` with `data.seat`. The per-agent holder rule is `conversationFree` (acknowledge.go:199-205), which the mint already applies. A raw-reference check across agents would break `join-conversation-per-agent` and the fresh enrolment past the window (r2 #1).
- **r1 fold for 1.1 "The join result":** replace "reads `session.status` and reports the session id only. It gains an optional `seat` from that read" with
  > reads `wake.status`, whose rows carry no seat (core/types.go:292). It takes `seat` from the bearer entry it has already loaded (`before`, matching conversation and session id; saved at secrets.go:754-757), and `renderEnroll` prints it (r2 #3).
- **1.5, seat list bullet:** append
  > The default seat menu leaves out join seats (seats.go:513-548, filtered by `join_seats` when `all` is false). `seat list --all` shows them. `HostedSeatSnapshot` keeps the unfiltered list, and `checkDisable` (install/hosted_feature.go:373-376) accepts `attended` (r2 #6, #7).
- **3.3:** append
  > `internal/status/controller.go` `familyReads` gains both families (`statusRead`), and the slice-5 controller.status schemas gain both inventory rows (`minItems` 38). `migrate/families_test.go` names formats 8 and 9 explicitly in place of `len(frozenFamilies)-1` (r2 #2).
- **4.4:** delete the bullet "**The server menu** (joinMenu) lists that pair under `full_roles`…", and add
  > The server menu does not check the name. `enroll advance` sends a scoped answer only for a pair the menu offers (cli/enroll.go:313-319, 398-425), so an overlength pair must be offered for `newJoin`'s refusal to be reached (r2 #4). Only `join.choices`, which the form reads, reports `name_too_long`.
- **5:** append
  > The CLI response schema's `seat_maximum.value` is `oneOf` null or integer (cli/shapes.go:173-180; a type array panics at :227).
- **7, client row:** replace the `response_invalid` sentence with
  > An old form shows an empty reason label for the new reasons (wake/joinform.go:99), and the old CLI accepts them, because enum values decode as strings (cli/shapes.go:221-225).
- **9, WP table:**
  - WP02 adds `internal/status/controller.go`.
  - WP06 adds `internal/cli/shapes.go`.
  - WP07 adds `internal/install/hosted_feature.go`.

### contracts/contract-changes.md (append as "Post-plan review round 2 folds")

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

### quickstart.md

- Step 1: replace with
  > 1. Build the branch binary. On a fresh root, write the scratch admin settings with `projects.example-proj.role_limits.worker: 4` (the built-in limit is 1; settings are read only at start), run `controller settings check`, then start the scratch controller (format 9).
- Step 7: replace the "By command" sentence with
  > By command (`enroll advance --conversation <C4> --project example-proj --role worker`), the menu lists the pair under `full_roles` with "Project example-proj is full (2 of 2)". Acknowledging a pair that filled in the meantime gives `choice_required` with `reason: project_full` and `limit 2`.
- Add after step 3:
  > 3a. `enroll advance` prints `Agent name: example-m-example-proj-worker-1`.

---

## QUESTIONS

**Q1 (lead). Should the default seat menu leave out join seats?**
- Without this, every `seat.status` menu in the slice-4 vectors (about 58 replies in 7 files) gains whole seat-entry rows for the team's join seats, and its indexed pointers shift. That is not a mechanical rewrite.
- **Recommendation: yes.** A join seat cannot be started (D121), and the default menu is the start and launch menu. `seat list --all` still shows join seats, and the roster and session status show names.
- Cost: one filter in `seatMenu` (WP05) and zero vector changes. P7's "names are visible in the seat list" becomes "in `seat list --all`".
- If you rule no, the script gains class K, with whole-row inserts and pointer renumbering, and the WP01 review grows to match.
