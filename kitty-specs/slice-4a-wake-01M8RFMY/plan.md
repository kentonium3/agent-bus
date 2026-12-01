# Implementation Plan: Slice 4a, wake channel, preferences and continuity

**Branch**: `kitty/mission-slice-4a-wake-01M8RFMY` (head 6611257, main b9140d5e plus #73 fa4bdf7d) → target `feat/slice-4a-wake` → one PR to `main` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)
**Input**: lead rulings 09:33Z/09:34Z/09:40Z (s2-rulings.md "SLICE 4 RULINGS", "4a RULINGS"), agent-bus #51, #56, #65, `docs/design/target-design.md:916-917`, slice-1 surfaces "The wake channel" (surfaces.md:1576-1745).
**Status**: Draft for the post-plan review; items marked **DECISION** await lead rulings (sent 2026-12-01).

## Summary

4a adds, on the existing seams and without seats:

1. **Preferences.** `wake.configure` (membership owner, POST) stores `conduct`, `wake`, `wake_group_progress` on the session record. `wake.status` (status owner, GET) reports them with presence and readiness. `wakes_for` is derived, never stored.
2. **Notify gating.** Today the notify decision is entirely client-side in wake and ignores kind and addressing (poller.go:78-88). 4a keeps it client-side (the Python system's `wakes()` is also in the wake bridge) and feeds it the stored preferences.
3. **MCP tools.** wake's `tools/list` (mcp.go:151-152 answers `[]` today) lists about 20 agent-facing tools. Each one builds the same `cli.Request` the CLI builds, through the cli client.
4. **#51, #56, #65.** Automatic continuity resume, the shadowed scoped pending entry, and the cold approval wait.
5. **Contract.** `slice-4-contracts` stops being deferred and is amended (freeze row D43).

The two findings that reshape the mission are in "Findings the lead must see first".

## Findings the lead must see first

**F1. Storing preferences is a store-format change (format 3 to 4), and format bumps are expensive.** `membership/sessions` is a strict record (`internal/membership/shapes.go:115-119`, `contract.Decode` at reopen, `internal/storage/store.go:136-150`). A new member makes an older binary refuse the store as `record_corrupt` (vector `st-format-2-unknown-member`, store-reopen.json:88). ARCH-12 (slice-plan.md:99-107) names "a new family" and a changed stored shape as migrator-plus-fixture work. Precedent: slice 2 added optional members as format 2 (`frozen.go:83-100`); format 3 was the whole 5b mission (f6c4a6e: 6 WPs, 116 files). A format-4 bump touches:
- `storage.CurrentFormat` (format.go:11) and `migrate/frozen.go:17-18` (`frozenFamilies`), plus a `step4.go` registered like `step3.go:9-13`;
- the store-meta anchor schema (`schemas/store/storage-meta.schema.json`, "store format 3", read by `load/anchor.go:14`), and every vector using `current_format`;
- frozen vectors that name format 4 as "newer than this reader" (`st-newer-format-3`, store-reopen.json:267-287, "Format 4 is the future format for the format-3 binary", :419). They must move to 5, which is a frozen-field change recorded in D43;
- surfaces text for `controller run` and `controller migrate` (surfaces.md:1727-1745: "Formats 1 and 2 require ...", "Format 4 and later are newer");
- slice-5 `migrate-report` and `restore` vectors, the rehearsals in `internal/e2e`, and CI: the pinned format-2 binary (`FORMAT2_PIN`, ci.yml:16) becomes insufficient. A format-3 pin and a `format_3` selector in `run/probe.go:15-31` are needed so the upgrade fixture can start from a real format-3 store.

**DECISION D-1 (largest).** Options:
- **A (recommended for rule compliance):** format 4. The step is shape-only (the new member is optional, so there is no row rewrite), plus the ARCH-12 fixture (format-3 store with a pending delivery and an open obligation upgrades and both survive). Adds one WP and about 3 of the 5 total WPs' risk. Estimate: storage +60 (3,151 of 3,250), contracts and CI work is the cost, not the Go lines.
- **B:** no bump; add the optional member and record in D43 that ARCH-12 is read as "new required shape". Rollback to a pre-4a binary then fails `record_corrupt` instead of `migration_required`. Cheap, but it contradicts the written rule and the reopen vector's own reasoning.
- **C:** keep preferences out of the store (wake-local file). Rejected: spec FR-004 and target-design:916 say a server membership write, and `wake.status` for the lead must read another session's preferences.

I recommend A, planned as WP02 (storage and membership) so the contract-first order still holds. If the lead picks B, WP02 shrinks by about a third and the format files in this list drop out.

**F2. `cli` cannot absorb 4a inside 4,250.** Estimated +55 (see Size budget). **DECISION D-2:** recalibrate the cli gate to 4,350, recorded in D43 with the reason "lead recalibration 2026-12-01 (4): 4a estimate after the post-plan review", the same mechanism as D42 (membership 3,400). The same applies to membership (+90 against 36 of headroom) and status (+110 against 110): see Size budget.

**F3. `wakes_for` on join changes a frozen slice-1 response.** `session.join` data gains `wakes_for` only when `session` is non-null. This is an additive change to the frozen join schemas (HTTP and CLI) and needs the freeze-row entry plus the frozen-fields baseline update (`gates/frozen_fields_test.go`; same mechanism as D6/D7/D15). I did not put it on `SessionView` (`core/types.go:5-18`) because that object is shared by refresh, status, offer and join, and would widen the frozen surface to every one of them. **DECISION D-3:** join-data member (recommended) versus a `SessionView` member.

## Technical Context

**Language/Version**: Go 1.27.4. **Dependencies**: none added. **Storage**: format 4 if D-1 is A.
**Testing**: `go test ./...`, vet on 3 OS, gofmt, hygiene, `contract-test validate` for slices 1, 4 and 5, both vectorgates with `--secondary-bin`, TestSizeGate, `TestFreezeRows -update-freeze-rows`, `TestFrozenVectorIDs`, `TestMoves`.
**Constraints**: C-001..C-004. **Scale/Scope**: 4 WPs.

## Charter Check

| Rule | How met |
|---|---|
| P3 One writer / owner | membership owns `wake.configure`; status owns `wake.status`; wake only reads. |
| P11 Least privilege | MCP tools exclude operator operations, `observation.report`, session lifecycle and every file-path option. |
| P2 Contracts first | WP01 lands surfaces, schemas, vectors, freeze row and CI before code. |

No violations, subject to D-1.

## 1. Un-deferring slice-4-contracts

**Today.**
- CI step "Validate slice-4 contracts (deferred)" runs `validate --deferred` (ci.yml:63-64). Run now without `--deferred`, the package has 348 errors, all check 7 (coverage): the catalogue snapshot lists 59 codes and the 14 HTTP plus 5 CLI seat and launch operations list every response code, and 41 vectors cannot cover them. Read-only run: `schemas=72 files=84 vectors=41 steps=359 errors=348`.
- The runner does not load the package: `vectorgate --select all-ci docs/design/slice-4-contracts` fails with `schemas/store/storage-meta.schema.json is missing` (load/anchor.go:17). The package is a standalone snapshot with no `package.json`.
- No CI job runs slice-4 vectors. `TestRealPackages` validates it with `Deferred: slice == 4` (validate_test.go:188). `TestMoves` requires the package to hold exactly the moved vectors (`gates/move_test.go:51-67`, "unexpected slice-4 vector"). `frozenPackages = {slice 1, slice 5}` (frozen_ids_test.go:20), so slice-4 ids are not in `testdata/frozen-vector-ids.txt`.

**Plan (mirror slice 5, `docs/design/slice-5-contracts/package.json`: `{"base": "../slice-1-contracts", "extends_schemas": [vector schema urn]}`).**
1. Add `package.json` with the slice-1 base. Remove the 53 shared snapshot schemas and the catalogue snapshot (a local declaration duplicating an inherited id is a load error, slice-5 README "Base package"). Keep only the 19 seat/launch schemas and local files. The catalogue keeps only additions (slice 4's seat codes already exist in the base; check which, since coverage of inherited codes is checked in the declaring package).
2. Add the 4a schemas (section 4/5): `http/wake.configure.*`, `http/wake.status.*`, `cli/wake.configure.response`, `cli/wake.status.response`, `local/mcp-tools` (the tool table with the underscore mapping, spec FR-007, ruling Q2), and the wake-preferences member.
3. Vectors for 4a go in new suites `wake-prefs`, `wake-status` (HTTP and CLI) and `wake-notify`. The notify cases need a live attach, so they are Go tests in `internal/api` and `internal/wake` where a vector cannot drive an MCP peer (spec FR-005 allows "a vector or Go test per case").
4. **Keeping the 41 seat, handover and start vectors out of all-ci until 4b.** The existing mechanism is the per-vector `"ci": false` field: vectorgate skips it (`vectorgate/main.go:121-123`: `if v.CI != nil && !*v.CI { continue }`) and `validate` still checks the vectors statically. Slice 5 uses it for 7 of 75 vectors (README "Of these, 68 run in CI"; logs.json:307, status.json:1664). Alternatives, and why not:
   - a pending list: nothing consumes one, and unimplemented harness actions (`fake_terminal`, `seat` steps) report as *gaps*, which `--require-zero-gaps` fails (`main.go:136-142`, `gapReason`);
   - the `contract-test-run.yml` all-pending job: it asserts that the slice-1 package with no target is 100% pending (`TestFrozenRunMatchesIndex`); it does not select vectors by slice and is the wrong tool;
   - `--deferred`: remains in the validator for the future, but it hides every error, so the 4a vectors would not be validated.
   Recommended: set `"ci": false` on the 41 vectors, and add one sentence to `contract-tests.md` and the README that `ci: false` in this package means "pending 4b/4c, implemented by the seat missions", extending the slice-1 README:125 definition (which says rehearsals). **DECISION D-4:** accept that meaning of `ci:false`, or add a distinct vector field (`pending_until`) to the shared vector schema (a bigger change: both vector schemas and the loader).
   Check-7 errors on seat operations whose codes only `ci:false` vectors cover: confirm `validate` counts a `ci:false` vector for coverage (slice 5's `stat-heartbeat-stale` covers codes while `ci:false`). If it does not, the seat codes need `coverage_exempt`-style handling and that is a validator change. This is the first thing WP01 must measure.
5. CI (`ci.yml`): change the "(deferred)" step to plain `validate docs/design/slice-4-contracts`; add a "Slice-4 vector gate" job copied from `vectors-slice5` (ci.yml:130-190) with `--select all-ci --require-zero-gaps docs/design/slice-4-contracts`, on 3 OS (the slice-5 job runs 3 OS; the slice-1 job runs only Linux). Both use the format-2 `--secondary-bin`. Windows: the 4a HTTP and CLI vectors use no OS-specific harness, but the nonce vectors are pending on Windows today (README:244).
6. Tests: `TestRealPackages` drops `Deferred` for slice 4 and asserts zero errors; `TestMoves` is rewritten to "the 41 moved vectors are present and `ci:false`" (the "unexpected slice-4 vector" rule must allow the new 4a suites); `frozenPackages` gains `sliceFour`, and `frozen-vector-ids.txt` gains a `# slice 4` section with the 41 plus the new ids in sorted order (the file allows `#` section breaks, frozen_ids_test.go:45-48). **DECISION D-5:** freeze the 41 pending ids now (recommended: the ids exist and are only retargeted by 4b/4c, which update the file in their own freeze row) or exempt them from the frozen list.
7. `README.md`, `contract-tests.md`, `surfaces.md` in the package lose "(deferred)". The cross-reference from slice-1 surfaces (slice-4 owns seats and launch) and `docs/design/README.md` are updated.
8. Freeze row **D43** in `slice-1-contracts/freeze.md` (D42 is the last row, freeze.md:287) lists: the un-deferral, the `ci:false` meaning, the join `wakes_for`, the store-format change, the `wake.configure` and `wake.status` surfaces, the three gate recalibrations, and the changes to the two slice-5 and slice-1 format vectors. Run `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`.

## 2. Wake preferences

**Storage (D-1 recommendation).** An optional member `wake` on `membership/sessions`, shape `{conduct enum, wake enum, wake_group_progress boolean}` (all three required inside the object). Absent means defaults. Reasons against a new family `membership/wake_preferences`: it is a second persisted-format change for the same data, needs cleanup when the session retires, and adds a keylayout registration; the sessions record is already loaded by every path that needs the preferences (`loadSession`, sessions.go:20). The `sessionRecord` struct (membership/api.go:147-160) gains `Wake *wakePrefs` with `omitempty`, so renewals (`renew.go:12`, `PutRecordKeepingLastChange`) keep it. The shape change goes in `shapes.go:115` as `Member{Name:"wake", Shape: ...}` (optional, like `offer`, shapes.go:111).

**Defaults.** `conduct=headlines`, `wake=on`, `wake_group_progress=true` (spec; Kent 2026-11-12, local-agent-bus #221; `JOIN_PREFERENCES` in the Python `participation.py`). Note the 4a rulings' first paragraph still says `false`; the 09:34Z line and the spec say TRUE. The plan follows TRUE and the contract text states the default once. Absent record reads as the defaults with `source: "default"`.

**Request.** `POST /v1/wake/configure`, session bearer, keyed (`Idempotency-Key`), body `{"schema_version":1, "conduct"?, "wake"?, "wake_group_progress"?}`. Every member optional; **at least one required** (an empty declaration is `request_invalid`, matching Python where "with no option the command is refused"). `null` is not accepted (omit instead). Keep-on-omit: the handler merges onto the stored value or the defaults. Python's wire used `null` to keep; omission is the honest JSON form here. Retry scope: standard keyed session write, `RenewByHandler` like `session.refresh` (sessions.go:244-247).

**Response.** `{"session": <id>, "preferences": {conduct, wake, wake_group_progress}, "wakes_for": {...}}`. `ok` when the stored value changed, `unchanged` when the merge equals what is stored (codes exist in the catalogue; `unchanged` is how `session.refresh`-like idempotent writes answer elsewhere). **DECISION D-6:** `unchanged` versus always `ok` (recommend `unchanged`; vectors for both).

**`wakes_for` shape** (derived by a pure function in membership, `core` type shared with status):
`{"wake":"on|off","direct":"every kind"|[],"group":[kinds],"source":"membership|default","summary":"..."}` mirroring Python `wakes_for` (`participation.py:244`). `group` is `["blocker","progress"?,"question","request"]`: the four kinds from Python's `GROUP_WAKE_KINDS = {question, request, blocker}` plus `progress` when `wake_group_progress`. Kinds exist in Go: messages.kind enum (`frozen.go:128`: request, question, progress, blocker, reply, note, proposal, decision, alert, instruction_changed).

**Operator versus session precedence (DECISION D-7).** In Python an operator's `conduct` and `wake` win over later member declarations (`participation.md` "Membership facts"), and `wake_group_progress` is last-write-wins. In this server there is no operator write path for preferences: `wake.configure` is `Bearers: op.Session`. **Recommendation:** keep it that way in 4a. Then precedence is moot, the record needs no `set_by` member (which would be another stored-format change), and the operator's levers remain `session.remove` and seat holds (4b). If the lead wants Python parity, the cost is: `Bearers: Session|Operator` with a required `session` selector for the operator, a stored `locked: [conduct, wake]` member, and a session write of a locked field answering `forbidden` (data `{"capability":"operator"}`) while an unlocked field in the same body still applies. State the choice in the contract text either way.

**Join.** `wakes_for` appears in the `session.join` result when `session` is non-null (D-3). `membership.mint` and the continuity path read the stored record (absent at first mint: defaults, `source: default`).

## 3. The notify decision

**Where it is today (evidence).**
- Client side, wake only: `poller.go:66-97`. For each `message.read` page (`readInbox`, poller.go:99-131) it collects deliveries with `Consumption == "pending"`, not yet in `s.hinted`, and sends one `notifications/claude/channel` (poller.go:78-82), then marks them hinted and reports `observation.report wake_notification` (poller.go:83-86).
- The only existing gate is `holdCheck.held` (`seatless`, poller.go:53-56, "slice 4 can supply a seat.status check"). 4b owns it; 4a leaves it.
- `readPage` decodes only `Message.Sequence` and `Delivery.{ID,Consumption}` (poller.go:58-64). It does not read `kind` or `to`.
- Server side, nothing decides notification. `messaging/notifier.go` is the long-poll wakeup for blocked readers. `status` stores the `wake_notification` observation (`status/observations.go:106-120`, `LastNotified`, readiness.go:57-69). There is no `wakes_for`, `wake_group_progress`, or `wakes_for` in Go code today (repo-wide grep).
- Group addressing is visible to the reader: `message_view` has `kind` and `to` (addresses `s-...` or `role:<role>`, common.schema.json `message_view`). There is no `recipients` member on the wire.

**Design.** Keep the decision in wake. A pure function in a new `internal/wake/notify.go`:

```
wakes(prefs, session, kind, to) bool:
  if prefs.wake != "on": false
  if session in to: true                       // direct: every kind
  group: kind in {question, request, blocker} || (kind == "progress" && prefs.wake_group_progress)
```

`to` containing the session id is "direct". A delivery whose `to` has only `role:<x>` is group. Rule parity with Python `wakes()` (`wake_bridge.py:134-150`): direct beats group; `wake=off` never wakes. `readPage.Items[].Message` gains `Kind` and `To`. `wake_group_progress` default true means the lead hears worker progress to `role:lead` (spec US-2.1).

**Fetching preferences.** Wake calls `wake.status` (own session, one GET) only when a candidate delivery exists, so a quiet channel costs nothing and preferences are never stale. If the call fails with a transient code, wake falls back to the defaults (notify) rather than going silent, and logs once; a non-transient refusal ends as today. Spelled out so the reviewer can reject it: failing open is a delivery-favouring choice, and a failed read is already visible in the logs.

**Suppressed deliveries must not hot-loop.** Today `readInbox` repeats a pending, unhinted delivery on every read and `continue`s immediately after a notify (poller.go:87). A suppressed delivery is *not* added to `s.hinted` (so it hints when `wake` later turns on or the lead sets `wake_group_progress`), but the loop must wait `timing.heartbeat` instead of re-reading at once. Change: `poll` tracks `suppressed` and falls through to the `wait(ctx, timing.heartbeat)` at poller.go:93 (the existing path for "nonempty, nothing to hint"). A subtle point: `message.read` with `wait_seconds=30` returns immediately while a pending delivery exists, which is why the wait is needed.

**Tests.** One Go test per case, in `internal/wake/notify_test.go` (pure function table) plus one acceptance test over the real handler in `internal/api` (like `attach_acceptance`): defaults notify on lead progress; `wake_group_progress=false` suppresses group progress but not group question, request and blocker; `wake=off` suppresses everything but `message.read` still returns the delivery; re-declare omitting a preference keeps it; turning `wake` on later hints the suppressed pending delivery. The `wakes_for` outputs are vectors (section 4).

## 4. `wake.status`

**Owner.** status, per `target-design.md:917` (GET, status, "not slice 1"). Registered by `status.Service.Ops()` (status/api.go:51 now returns `observationOps()` only).

**Inputs and wiring.** `status.Deps` gains (api/wire.go:45-60 is the only construction site):
- `Wake func(tx, sessionID) (WakeView, bool, error)`: the stored preferences and presence. Membership supplies it (`loadSession`).
- `Lead func(tx, sessionID, project, at) (bool, error)`: membership's `CurrentLead` (membership/lead.go:57), the one predicate from #50.
- `Project func(tx, project) ([]sessionRef, error)` listing live sessions of a project (membership has `sessionViews`, sessions.go:297).
- Readiness: `s.Readiness(tx, id, now)` (status/readiness.go:25) and `LastNotified` (readiness.go:57), both already in status.

**Request.** `GET /v1/wake/status?project=<p>&session=<s>`, session or operator bearer (`Policy: sessionReadPolicy`-like, renew on session success).
- Own session (session bearer, no `session`, or `session` equal to its own id): always allowed. `project` is derived from the session; if given it must match (`not_member`).
- Another session, or the whole project (no `session`): operator, or a session that passes `CurrentLead(project)`. Anything else is `forbidden` with `{"capability":"lead"}`, the same refusal the other lead-only paths use after #50. A removed lead is therefore refused automatically.
- Operator must name `project` (`request_invalid` otherwise, as `session.status` requires it: sessions.go:259-261).

**Response.** `{"sessions":[{"session","role","state","presence","preferences":{...},"wakes_for":{...},"readiness":{value,observed_at,received_at,fresh}|null,"last_notified_at":...}]}`, one item per session, sorted by role like `session.status` (sessions.go:312). Departed sessions are omitted unless `include_departed=true` (same rule as `session.status`). For a session whose preferences are unset, `preferences` carries the defaults and `wakes_for.source` is `default`.

**Do not duplicate `session.status`.** `session.status` already returns the own session's `readiness` (readiness.go statusItem). `wake.status` adds only the preferences, `wakes_for` and `last_notified_at`, and extends scope to the lead and operator. Estimated +110 lines in status, which is the entire headroom of 110, so D-2 applies to status too.

## 5. MCP tools

**Mapping to CLI operations** (name is the operation with `.` and `-` replaced by `_`, ruling Q2; the table is generated into `schemas/local/mcp-tools.schema.json`):

| Tool | CLI operation | Notes |
|---|---|---|
| `message_send`, `message_reply`, `message_read`, `message_ack`, `message_plan`, `message_delivery`, `message_reconcile` | same | `body` inline (see below) |
| `work_assign`, `work_begin`, `work_finish`, `work_cancel`, `work_read` | same | |
| `project_roster` | `project.roster` | session form only |
| `session_status` | `session.status` | |
| `governance_acknowledge` | `governance.acknowledge` | digest check below |
| `governance_inspect`, `governance_status`, `program_status` | same | read-only |
| `wake_configure`, `wake_status` | new | |

**Excluded** (C-001, no operator tools): everything with an operator-only bearer (`identity.*`, `project.configure`, `governance.plan`, `governance.publish`, `program.configure`, `controller.*`, `install.configure`); `observation.report` (a tool could forge `wake_readiness`, which only the confirmed channel may attest); `session.refresh`, `session.join` and `session.leave` (attach owns the lifecycle); `session.remove`, `session.offer`, `session.cancel` (lead or base authority, interactive confirmation; **DECISION D-8:** keep out of 4a, recommended). The tool schema omits `conversation` and `root`: wake always supplies its own conversation, so a tool cannot address another conversation's bearer.

**Byte-identical requests, by construction.** wake does not rebuild requests. It synthesizes the argv the CLI would parse (`["message","send","--conversation",C,"--kind",...,"--body-file","-"]`), and runs the CLI's own `parseArgs` then `invocation.request(stdin)` (cli/grammar.go:28-155 and 118-234). Body options of kind `F|-` take the inline `body` as stdin, identical to `--body-file -`. That needs one exported function in cli:

```go
// ToolRequest parses argv exactly as Main does and returns the request it would send.
func ToolRequest(args []string, stdin io.Reader) (Request, error)
```
(about 12 lines). The request then goes through `Client.Call` (client.go:52-61), which is the same path the CLI takes for keyed writes (`executeWrite`, attempts.go:331) and unkeyed reads (`callUnkeyed`, client.go:63-84). wake already uses `client.Call` for `message.read` and `session.refresh` (poller.go:106, timers.go:67).

**File-path options are not exposed.** `note-file`, `retry-key-file`, `export-file` read local paths (grammar.go:176-190, attempts.go:191-205). Tools take inline text only for `body`; `note` is omitted in 4a (the evidence `kind`, `effect-key` and `reference` remain). Otherwise a tool call would read arbitrary files as the wake process's account.

**Retry keys.** An MCP write leaves `Request.RetryKey` empty, so the client generates a fresh key (`writeCommand.key`, attempts.go:190-207, `GenerateSecret()`), exactly like a CLI write without `--retry-key-file`. The durable attempt file is the replay handle (attempts.go `executeWriteMode` records before sending). When the outcome is uncertain the envelope carries `attempt`; the tool schema accepts an optional `attempt` argument, handled by `Client.ReplayAttempt(ctx, ref)` (recovery.go:36), the same call as `--attempt`. `--discard` is not offered. A replay of a key that an earlier CLI write used is the existing retry-scope rule (`TestMembershipRetryScope`), and needs no new code. A test pins the byte-identity: for each tool the test runs the CLI with `--retry-key-file` and the tool with `Request.RetryKey` set to the same key against a recording transport, and compares method, path, headers (including `Idempotency-Key`) and body. **DECISION D-9:** also expose an optional `retry_key` tool argument (validated by the existing `retryKey` pattern). Recommended: no. The per-call random key already gives the same retry rules, and agent-chosen keys add nothing the CLI path needs.

**Envelope and errors.** Every tool returns one MCP `tools/call` result: `content: [{"type":"text","text": <the envelope JSON, `Reply.Raw`>}]`, `structuredContent: <envelope>`, and `isError = (code != "ok")`. `unchanged` counts as success? The spec says `isError` is set "exactly when the code is not `ok`". **DECISION D-10:** `unchanged` is an ok-status envelope (`status: ok`, catalogue). Recommend `isError = envelope.status != "ok"`, so `unchanged` is not an error; the spec's wording is tightened in the surfaces text. Local refusals (client-side usage errors, a tool called before the channel has a session) use `contract.RefusalEnvelope`, as `render` does (render.go). A malformed `tools/call` (unknown tool, schema mismatch) is a JSON-RPC `-32602`, not a tool result.

**"Acknowledge only the presented digest."** wake keeps `presented map[channelDigest]struct{}` guarded by a mutex, filled at exactly the places that notify instructions: `instructions()` (confirm.go:15-26, join) and `continuityWait` (supervisor.go:124-146 today, and the automatic path below). The `governance_acknowledge` handler checks `(intent, digest)` against it and answers a local `forbidden` (no data) otherwise; it never reaches the bus. This also holds for a `digest` presented on another channel (another wake process), because the set is in process memory. When the tool is accepted wake calls the exported `Client.Acknowledge(ctx, conversation, intent, digest, &nonce)` (join.go:228) with the channel's outstanding nonce, which is exactly what `--channel-nonce` does, so the existing confirmation protocol (surfaces.md:1676-1708) needs no change. That function always sends `"intent"`, so it is only valid for a join or continuity intent; a standing acknowledgement (no intent) goes through `ToolRequest`. **DECISION D-11:** what counts as "presented on that channel" for a standing digest. A live session learns of changed instructions from an `instruction_changed` message (`messaging/instruction.go:21`), whose body names the digest, and the channel only hints delivery ids. Strict reading: only digests in a notification's `meta`; then standing acknowledgement of a live session stays CLI-only in 4a. Broad reading: also digests in `instruction_changed` messages returned by this channel's own `message_read`. Recommend strict for 4a (it is what ruling D2(ii) says literally, and the broad form needs wake to parse message bodies), and note that the digest check fails safe.

**Availability before and during the session.** Tools other than `governance_acknowledge` before a session exists answer a local `not_member`; during automatic continuity wait (below) `governance_acknowledge` for the presented digest is the one allowed call. The wake supervisor owns a `tools` object created in `attach()` (attach.go:198-202) and handed `liveCtx` once `BindSession` succeeds (supervisor.go:111), the same bound context all other calls use.

**cli package changes (minimal).** `ToolRequest` (+12), `wake.configure` and `wake.status` commands (+10 with gofmt wrapping, commands.go:105-220 style), result shapes (+10: `controller.status`-style Go shapes at client.go:262, or embedded slice-4 schemas), a boolean-valued option kind so `--wake-group-progress true|false` becomes a JSON boolean (grammar.go:206-212 passes every other non-integer value as a string, +4), `Version` unchanged. About +36 to +55. The estimate in Size budget uses +55.

## 6. #51 automatic continuity

**Current behaviour (evidence).** `continuityWait` (supervisor.go:124-146) is called from the startup recovery path (supervisor.go:78-86) and the expiry path (92-100). It presents the policy once, prints the manual command and returns `CodeAcknowledgementRequired`, so `run` returns and `attach` exits 2 (attach.go:206-211). The exit is the "manual exit" the lead wants replaced.

**State machine change.** `continuityWait` becomes `continuityResume(ctx, reply) (ok bool, code)`:
1. Decode the waiting reply as today (same validation, supervisor.go:125-135).
2. Present once per `(intent, digest)`: notify with `meta {intent, digest}` and `channel_nonce` as `instructions()` does (confirm.go:15-26), record `presented`, and keep the stderr line with the manual command (the manual command stays valid and visible). Deduplication key `(intent, digest)` (as `presented[[2]string{id, digest}]` in `join`, supervisor.go:151,252-257).
3. Poll: `AttachRejoin`-style scoped continuity joins (`c.join(..., continuityAttachJoin)`, join.go:221-226) on the old bearer, the same candidate hash, a fresh key per completed poll. The existing `replayable` + `retry` helpers (supervisor.go:445-489) already give "keep the attempt while uncertain, fresh call after a definitive reply". Polling interval: `cachedHeartbeat()` (30 s when nothing is cached), bounded by the intent's remaining lifetime exactly as #65 (section 8) so a short intent is not missed.
4. Branch on the reply: `awaiting_acknowledgement` with the same digest, keep waiting; a different digest (policy republished again), present again once for the new key; `joined` with a session equal to the *original* session id, then promote and bind (`BindSession(ctx, conversation, original)`, supervisor.go:82/111) and fall through to `live`, with the fresh channel confirmation unchanged (confirm.go:28-37); `state_conflict`/`cancelled` or any other refusal, return the code as today.
5. **Promote-and-bind check.** Only a verified `joined` reply for the original membership counts: `reply.Session.ID == state.Session` (the stored original) and `Intent.State == "joined"`. The CLI side already refuses to promote an unverified rotation (`verifiedRotation` / `matchesRotation`, #51 B2). A `joined` reply with a different session id is `response_invalid`. The original id comes from `s.local.ReadConversation` before the poll.
6. The manual acknowledgement by CLI (`governance acknowledge --conversation C --intent J --digest D`) and the MCP `governance_acknowledge` tool are both standing-only for a continuity intent; the next poll sees `joined`. Nothing else changes server-side.
7. **Bounds.** Wait for the intent's deadline (`joined.Intent.Deadline`, in the server's `IntentView`, core/types.go:23-28; the `joinResult` struct in supervisor.go:36-51 must start decoding it). On expiry or `cancelled`, exit with the existing code and print the manual command again. DECISION is not needed: a stuck wait ends where today's exit does.
8. MCP calls arriving during the wait: only `governance_acknowledge` for the presented digest is allowed (section 5).
9. cli: the plan expects +0 to +25 (the issue's estimate). The scoped continuity join helper exists; the likely change is making `AttachRejoin` callable repeatedly without re-running `AttachRecover` (join.go:221-226 runs recovery first).

**Acceptance test: `internal/api/continuity_acceptance_test.go` (6611257).** The test `TestAttachManualContinuityAfterPolicyChange` today proves attach presents the policy once, **exits** with the exact manual command (the `<-waiting.exited` wait at line ~133 and the displayed-command check at ~160), runs that command through the real CLI, restarts attach, and reaches ready. Automatic resume removes the exit, so the test changes as follows (the manual command stays valid and keeps coverage):
- **Rename and split into three subtests per scenario (`waiting_reply_delivered`, `waiting_reply_lost`):**
  1. `automatic`: attach stays running. Assert it presents once (one notification with meta intent and digest, as the current count, test lines ~137-151), that `waiting.exited` does *not* fire, run the displayed command through the real CLI (the standing-only checks and the base-bearer check stay), then assert the **same process** joins as the original session and reaches fresh `wake_readiness=ready` (the existing final checks, now on `waiting` instead of `restarted`). Bearer sequence old, base, old; same candidate hash across both joins; fresh key for the post-ack join (existing assertions at ~189-193).
  2. `manual_after_stop`: stop attach after the presentation (the old path's state), run the command, restart attach, assert it rejoins the original session. This is the previous test body, minus the exit expectation. It keeps the "manual command still valid" guarantee (spec US-1.2).
  3. `lost` variant: keep the existing drop-after-commit (`dropWait`), restart, require that startup replays the retained join *before the first refresh* (below), then continue as `automatic`.
- **Loosen two assertions to the contract (lead ruling, re-review finding 5, rereview.answer.md item 5; reconnect contract surfaces.md:1595-1601 "If a retained rotation replayed at startup (before the refresh)"):**
  - `firstPath` (line ~120-126, `f.requests[waiting.first].path != "/v1/session/join"`): replace with a position comparison. In `f.requests[waiting.first:]`, find the index of the verified replayed join (`path == "/v1/session/join"`, `r.replay`, same key as `lost.key`) and the index of the first `/v1/session/refresh`; require the replay to exist and to precede the first refresh (or no refresh yet). Read-only probes (for example `/v1/health/ready`) before the replay no longer fail it. The existing key, hash and saved-receipt equality checks (lines ~165-168) stay.
  - `len(manual) == 1` (line ~184): count only `/v1/governance/acknowledge` requests inside the manual window `f.requests[before:]`, and require exactly one with `status == 200`, `code == ok` and `bearerHash == wiringHash(wiringBase)`. Other reads in the window no longer fail it. Keep "no second *successful* acknowledgement" and, per the earlier finding 2, no successful acknowledgement on the old bearer. A failed acknowledgement on another bearer remains visible in the log but is not counted as the single successful one.
  Loosened "to the contract and no further": the other assertions (bearer hash, scope, no further acknowledgement after rejoin, presented count == 1) stay as they are.
- For the `automatic` subtests the "restart did not request further acknowledgement" checks (lines ~245-262) apply to the one attach process after the join, and `acknowledgement_required` must not appear on stderr after readiness.
- Also add: one test where the policy is republished a second time during the wait (one more presentation, only the new digest acknowledges; the old digest is refused by the MCP presented-digest check), and one where the intent expires.

## 7. #56: which fix

Mechanism, from current code. `ReadConversation` (cli/bearers.go:195-218) walks pending entries newest first (`slices.Backward`) and takes the first with an intent (`break` at :213). A `from_intent` poll goes through `prepareSecret`; when it finds a matching older entry it reuses the bearer and intent (`p.Bearer, p.Intent = old.Bearer, old.Intent`) **and copies the old scope when its own is nil** (secrets.go ~lines 207-212), then appends the new attempt-scoped entry at the end (`st.Pending = append(st.Pending, p)`, ~line 214). The appended copy is therefore the newest entry for the *older* intent, ahead of the scoped entry B the CLI wrote in between.

- **Candidate 2 as worded (ReadConversation prefers the newest scoped entry): does not discriminate any more.** The poll's copy inherits the old scope, so both entries are scoped; "newest scoped" still picks the stale copy.
- **Candidate 1 as worded (prepareSecret does not append a scope-less copy): moot** for the same reason, and a copy is required: each attempt owns its pending entry for settlement (`st.pending(a.Ref)`, `retainAcknowledgement`, `dropPending`), so a reused entry would break attempt journals.
- **Recommended fix:** in `prepareSecret`, when a `from_intent` poll matches an older entry, **insert the poll's copy immediately after the matched entry** instead of appending (`slices.Insert(st.Pending, i+1, p)`). Order then reflects intent age, not poll time, so a newer intent's entry stays last and `ReadConversation` returns it first. It is two to four lines, keeps one entry per attempt, and does not change who reads what.
- **Risks to measure first (WP04 starts with the failing test):** other readers that assume "last entry is newest" (`ReadConversation`, `AdoptJoinCandidate`, `sweepPending`); the test must reproduce #56's sequence (CLI scoped join lands between two polls) and assert no `choice_required` is needed. If measurement shows the entry already carries the scope on current main (the issue was measured at 9637d869), the test may already pass and the issue is closed as fixed by #62; **DECISION D-12:** accept "verify and close" as the outcome in that case.

## 8. #65 cold approval wait

**Where.** `join()` handles `awaiting_approval` with no body (supervisor.go:258) and then waits `delay := s.cachedHeartbeat()` (supervisor.go:266-271). `cachedHeartbeat` returns 30 s (`defaultSeconds`, timers.go:17,31-37) when `ReadPolicy` fails, which is the cold case. The fixed 30 s can exceed a short intent's lifetime.

**Formula.** In `join`, when `joined.Intent.State == "awaiting_approval"` (and, for continuity, `awaiting_acknowledgement` with no cached policy), `delay = clamp(remaining / 4, s.second, s.cachedHeartbeat())` where `remaining = joined.Intent.Deadline - now` (`now` from the wake clock; wake has none injected, so use `time.Now()` like `observe`, timers.go:126). Bounds: **floor 1 s** (`s.second`, so tests scale), **cap = the cached heartbeat or 30 s**, so the long-lifetime case (1,800 s) is unchanged. A non-positive or unparsable remaining uses the floor. Worst-case delay between approval and notice is `remaining/4`, so a 10 s intent polls at 2.5 s and always gets at least three tries. Clock skew between wake and the server only shifts the quarter-point; the floor and cap bound it. Timers live in `timers.go` with the other interval helpers (`cachedHeartbeat`, `intervals`); the function `coldWait(remaining time.Duration) time.Duration` goes there (+15 lines) and `joinResult.Intent` gains `Deadline string` (supervisor.go:37). **DECISION D-13:** divisor 4 and floor 1 s as above, or a tighter divisor (recommended 4; the test uses a 10 s intent).

**Test.** The acceptance fixture preloads a 1 s heartbeat (the issue's note), which hides the case. A new test deletes the cached policy for the conversation, uses a 10 s intent lifetime (the governance export's `session_intent` setting, or the fake clock), approves 3 s in and asserts the join completes before expiry, plus a pure test of `coldWait`.

## Work package design

| WP | Scope | Owns (files) | Depends on | Lane |
|---|---|---|---|---|
| WP01 | Contracts first: un-defer slice 4 (package.json, trimmed schemas and catalogue, `ci:false` on the 41), 4a surfaces, schemas, vectors for prefs and status, `mcp-tools` schema, the format-4 text if D-1 is A, CI, `TestRealPackages`, `TestMoves`, frozen ids, D43 and pins | `docs/design/slice-4-contracts/**`, `docs/design/slice-1-contracts/{freeze.md,surfaces.md,schemas,vectors}` (join `wakes_for`, formats), `.github/workflows/ci.yml`, `internal/contracttest/**`, `internal/buildgate/gates_test.go` (gate limits) | none | a |
| WP02 | Server: format 4 and migrator step plus ARCH-12 fixture (if D-1 A), membership record and `wake.configure`, join `wakes_for`, status `wake.status`, api wiring, and the wake-prefs vectors passing | `internal/storage/**`, `internal/membership/{api,shapes,sessions,join,wake}.go`, `internal/status/{api,wake}.go`, `internal/api/wire.go`, `internal/core/types.go`, `internal/install/**` (format reporting) | WP01 | a |
| WP03 | Wake and cli: notify gating, `wake.configure`/`wake.status` commands, `ToolRequest`, MCP tools with the presented-digest guard, byte-identity tests | `internal/cli/{commands,grammar,client}.go` (+ `slice2.go` style file if cheaper), `internal/wake/{mcp,tools,notify,poller,confirm}.go` | WP02 (needs the server routes for the acceptance tests; unit work can start on the WP01 contracts) | b |
| WP04 | #51 automatic continuity, #56, #65, acceptance test rewrite | `internal/wake/{supervisor,timers,attach}.go`, `internal/cli/{secrets,bearers,join}.go`, `internal/api/continuity_acceptance_test.go` | WP03 for the `presented` registry API (small) | c, after WP03's registry commit |

Notes: WP03 and WP04 both touch wake and cli. Ownership is split by file (above); the one shared seam is `presented` (WP03 defines it in `tools.go`, WP04's continuity path calls it). cli files differ (`commands/grammar/client` versus `secrets/bearers/join`), so they do not conflict. If D-1 is B, drop the storage/migrate items from WP02 and the format-3 CI pin from WP01.

## Size budget (measured with `TestSizeGate`, main + #73 branch head)

| Package | Now | Limit | Estimate after 4a | Verdict |
|---|---|---|---|---|
| wake | 1,064 | 1,900 | +480 (tools 330, notify 45, continuity 80, cold wait 25) = ~1,545 | fits |
| cli | 4,206 | 4,250 | +55 = ~4,261 | **over; D-2: raise to 4,350** |
| membership | 3,364 | 3,400 | +90 (record, handler, wakes_for, join) = ~3,454 | **over; D-2: raise to 3,500** |
| status | 1,490 | 1,600 | +110 = ~1,600 | at the limit; **D-2: raise to 1,700** |
| api | 1,691 | 1,750 | +20 wiring = ~1,711 | fits |
| storage | 3,151 | 3,250 | +60 (step4, format) = ~3,211 (if D-1 A) | fits |
| core | measure | measure | +15 | fits |
| total | 23,999 | 30,000 | about +860 | fits |

Estimates carry the usual 2 to 4 times risk the lessons file records (feedback-estimate-size-after-review); they are re-measured after the post-plan review, and nothing is squeezed to fit.

## Implementation Concern Map

### IC-01 — Contract package and un-deferral
- **Purpose**: C-002, FR-004..FR-008 contract text, NFR-002.
- **Relevant requirements**: FR-004, FR-005, FR-006, FR-007, FR-008, C-002.
- **Affected surfaces**: `docs/design/slice-4-contracts`, slice-1 freeze.md and vectors (join, formats), `ci.yml`, `internal/contracttest/{validate,gates}`, `buildgate/gates_test.go`.
- **Sequencing/depends-on**: none.
- **Risks**: `ci:false` meaning (D-4); check-7 coverage of seat codes (measure first); frozen-id list for the 41 (D-5); a format bump rippling into frozen vectors (D-1).

### IC-02 — Preferences store, `wake.configure`, `wake.status`
- **Purpose**: FR-004, FR-005 (`wakes_for`), FR-006.
- **Relevant requirements**: FR-004, FR-005, FR-006.
- **Affected surfaces**: `internal/membership`, `internal/status`, `internal/storage` and `migrate` (D-1), `internal/api/wire.go`, `internal/core`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: the store format (F1); membership and status gates (D-2); precedence (D-7); join `wakes_for` freeze (D-3).

### IC-03 — Notify gating and MCP tools
- **Purpose**: FR-005, FR-007, FR-008, C-001.
- **Relevant requirements**: FR-005, FR-007, FR-008, C-001.
- **Affected surfaces**: `internal/wake` (poller, mcp, tools, notify, confirm), `internal/cli` (commands, grammar, client, one exported function).
- **Sequencing/depends-on**: IC-02 (routes).
- **Risks**: the cli gate; exposing no file paths and no operator tools; `isError` for `unchanged` (D-10); presented-digest scope (D-11); a hot loop on suppressed deliveries.

### IC-04 — Automatic continuity, #56, #65
- **Purpose**: FR-001, FR-002, FR-003.
- **Relevant requirements**: FR-001, FR-002, FR-003.
- **Affected surfaces**: `internal/wake/{supervisor,timers,attach}.go`, `internal/cli/{secrets,bearers,join}.go`, `internal/api/continuity_acceptance_test.go`.
- **Sequencing/depends-on**: IC-03 (the `presented` registry).
- **Risks**: promote-and-bind correctness (original session id only); the polling rate against the intent lifetime; the #56 fix's ordering assumptions; the acceptance test timing (the lost-reply residual, finding 3 of the re-review).

## Risks

1. **Format 4 (F1)** can double the mission's size. Decide D-1 before tasks.
2. **Three gate recalibrations at once** (D-2): cli, membership, status. Precedent D42; the lead approves the numbers after the post-plan review.
3. **Frozen-surface edits**: join `wakes_for`, format-number vectors, `ci:false` semantics. Each needs a line in D43 and a baseline update; the frozen-field gates fail loudly if one is missed.
4. **Check-7 coverage** of the seat operations may not pass without a validator change. This is measured first in WP01; if it fails, the fallback is moving the seat schemas out of the validated package until 4b (a larger restructure).
5. **MCP authority leaks**: file-path options and `observation.report` are excluded by construction, and a test enumerates the tool table against the CLI command table and fails when an operator-bearer or file-kind option appears.
6. **Fail-open notify** on a transient `wake.status` failure (section 3) is a choice the reviewers should challenge.
7. **Timing-dependent acceptance tests** (automatic continuity, cold wait) are the likely source of CI flakes, particularly on Windows (#53 precedent). They use the fake clock and the recorder's ordering, not wall time, where possible.
8. **Operator-wins parity** is deliberately dropped (D-7). Stated in the contract so nobody assumes it.

## Decisions requested

D-1 format 4 (A/B), D-2 gate numbers (cli 4,350, membership 3,500, status 1,700), D-3 `wakes_for` placement, D-4 meaning of `ci:false`, D-5 frozen ids for the 41, D-6 `unchanged` on configure, D-7 operator versus session precedence, D-8 excluded lifecycle tools, D-9 `retry_key` tool argument, D-10 `isError` for `unchanged`, D-11 "presented" for standing digests, D-12 #56 verify-and-close, D-13 cold-wait divisor and floor.

## Post-plan review fold (Codex gpt-6.2-astra round 1, 2026-12-01: NOT READY, 9 blockers; lead rulings 09:51Z and 10:10Z)

Report: `~/agent-bus-work/da71c6be/p1fix/s4a/postplan-r1.md`. **This section supersedes everything above where they conflict.**

### Decisions as ruled
- **D-1: (B), no format bump.**
  - Widen the live session shape, the store JSON schema, and **only the frozen format-3 session definition**. Keep format parity.
  - A digest-pinned pre-4a format-3 fixture proves three things: strict reopen; that a pending delivery and an open obligation are preserved (ARCH-12's fixture); and snapshot rollback.
  - D43 and the upgrade note state that an older binary refuses the store once a preference is stored, and that the fix is to restore from the snapshot.
- **Gates (D43, measured at the end):**
  - membership **3,550**;
  - cli **4,450**, shared with 6a, reason "lead recalibration 2026-12-01 (4): 6a and 4a estimates after plan";
  - contract **1,200**, shared;
  - status **1,700**.
  - wake (1,900) and api (1,750) are unchanged.
- **R1: contracts in a new live package, `docs/design/slice-4a-contracts`.** It is based on slice-1 exactly as slice-5 is (base `package.json`, live in CI, its own vectors and coverage).
  - It holds the `wake.configure` and `wake.status` HTTP and CLI schemas, the MCP tool descriptors with input and output schemas and the dotted-to-underscore mapping, and the notify, preference and status vectors.
  - The parked `slice-4-contracts` **stays deferred**, untouched, for 4b to reconcile. D-4 and D-5 (`ci:false` on the 41) are void.
- **R2: `wakes_for` appears only in the `wake.status` and `wake.configure` results, plus attach's one-time stderr line at readiness.**
  - The frozen `session.join` and `governance.acknowledge` responses are untouched. D-3 is void.
- **R3: MCP acknowledgement.**
  - `governance_acknowledge` takes `channel_nonce` as a **required argument**, which the agent copies from the notification meta. wake never supplies its own nonce.
  - It is accepted only for the channel's **current** presentation `(intent, digest)`. Earlier presentations are void.
  - It is refused locally while an acknowledgement is in flight or uncertain.
  - It has no `attempt` argument. An uncertain outcome returns the manual CLI command.
  - Every other tool's `attempt` replay is bound to the same tool, conversation and membership under the attempt lock.
  - Through `tools/call`, these cases are tested with **zero outbound writes**: wrong tool, another channel, stale digest, no intent, and a wrong or absent nonce.
  - The manual CLI path stays available. Continuity presentation carries no nonce, and fresh post-rotation confirmation is required (blocker 2).
- **R4: notify uses the last-known preferences.**
  - wake caches the last successful own `wake.status` read for the session. On a transient failure it decides with the cached values.
  - With no cached read yet, it fails **closed** (no hint) and logs once per failure episode. It recovers on the next successful read.
  - Tests: a `wake=off` session through a failure (stays silent); a `wake=on` session through a failure (still notifies); and no cache plus a failure (closed).
- D-6, D-7, D-8, D-9 (as narrowed by R3), D-10, D-11 (strict), D-12 and D-13 stand. D-13 is revised below.

### Folded blockers
- **B3, MCP discoverability and wire identity.**
  - `initialize` advertises `tools`, and `tools/list` publishes the descriptors with their input and output schemas. The pinned handshake test is updated deliberately.
  - Tool requests go through the CLI's own invocation path, including keyed execution with its options. Byte identity is tested on actual traffic, comparing a CLI run and an MCP call with matched test keys: method, path and query, authorization, body bytes and the key header. Cases: a GET (no key), an uncertain write and its replay, and a refused grant.
- **B4, #51 continuity.**
  - Capture once: the original bound membership, its scope, the waiting intent and its deadline.
  - Use attach-specific verification for fresh polls **and** retained replays. Preserve the candidate hash, and reuse a key only for its own uncertain attempt.
  - Promote locally only after a verified `joined` for the original membership, then rebind from the parent context.
  - Apply the original deadline to sleeps, in-flight calls and transport retries.
  - Expiry, cancellation and membership replacement each have an explicit terminal outcome. The manual command is printed when the intent is no longer eligible.
- **B5, the #73 rewrite (finding 5 loosened only to the contract).** The verified replay must precede the first refresh, and the original key, candidate hash and saved-receipt checks stay. In the manual window, filter by acknowledge **path**: exactly one such request, HTTP 200, `ok`, base bearer. So a failed old-bearer acknowledgement followed by a base retry still fails (finding 2). Unrelated reads are allowed. The automatic subtest holds the acknowledgement through two completed waiting polls, counts presentations through the final scanner drain, and keeps the same-process original session, the rotated-bearer refresh, fresh confirmation and readiness. Acknowledgement is exercised via both the CLI and MCP.
- **B7, #56, test first (D-12).**
  - The failing test reproduces the sequence on the **running** poller: the first poll started after B is locally committed selects B, with no unnecessary `choice_required`, allowing an already in-flight A to finish. A restart also selects B.
  - Only if both hold on main is the outcome "verify and close". Otherwise the fix:
    - a replacement keeps its original position;
    - unresolved attempts keep separate entries;
    - the running supervisor rereads the local intent when a newer scoped entry exists.
  - `pin_test.go`'s stale-order expectation is revisited explicitly.
- **B8, #65 (D-13 revised).** The nominal cadence is remaining/4. Near expiry, wake reserves a final bounded poll before the deadline and stops at the deadline. The floor never sleeps past a valid intent (a 1 s `join_intent_seconds` is legal), and the unconditional three-tries claim is dropped. Wake and server are driven by one shared test clock (a clock seam in wake), and the test asserts the approval was observed **before** server expiry. The deadline bound also applies with a warm cache (#51).
- **B9 (status selectors).** `wake.status` with no selector reads the caller's own session. A project-only selector is a privileged listing for the operator or the current lead (`CurrentLead`). An explicit target is checked as same-project in the same transaction. Tests cover a worker, a removed lead, a current lead, the operator and a cross-project target.
- **Notify implementation (NOTES).**
  - Fetch the preferences once per candidate batch.
  - Keep each candidate's `to` and kind until filtering. An explicit self address wins even in a mixed list. Otherwise the group rule applies: question, request and blocker always wake, and progress wakes only when opted in, in both lead-to-worker and worker-to-lead directions.
  - Mark only the emitted ids. A suppressed-only batch waits a heartbeat.
  - Tests: mixed eligible and suppressed pages, re-enable, bounded read and status counts, and negative assertions synchronised after an observed poll.
  - The plan's claim that every non-transient refusal ends the poller is corrected: only the four membership and authentication codes do.

### Work packages (four, revised ownership)

| WP | Scope | Depends on |
|---|---|---|
| WP01 | The `slice-4a-contracts` package: wake.configure and wake.status schemas, MCP tool descriptors and schemas, executable notify, preference and status vectors, CI wiring, D43 text | — |
| WP02 | Server: the session preferences (the format-3 widening, the pre-4a fixture and parity), `wake.configure` (membership), `wake.status` (status, with selectors and authorization), api wiring, CLI commands for both | WP01 |
| WP03 | wake: notify gating with last-known preferences, the MCP tools (handshake, list, call, the R3 acknowledge rules, bound replay), the cli `ToolRequest` invocation path, and the readiness stderr `wakes_for` | WP02 |
| WP04 | #51 (attach-specific continuity, deadline bounds, terminal outcomes), #56 (test first), #65 (cadence and the clock seam), the `continuity_acceptance_test.go` rewrite (B5), `pin_test.go`, `policy_wait_test.go` | WP03 |

The live 4a vectors can only go green after WP02's routes and commands exist. WP01 lands them as executable vectors, and the gate is exercised from WP02 on (WP01's own gate uses `--only` on the 4a ids, which are expected to fail until WP02 — noted in WP01's prompt).

## Post-plan review round 2 fold (Codex gpt-6.2-astra, final round; lead ruling 10:25Z)

Report: `~/agent-bus-work/da71c6be/p1fix/s4a/postplan-r2.md`. Blockers 1, 3, 6, 7, 8 and 9 are CLOSED. The four still open are resolved as follows. This section supersedes earlier text.

- **Continuity acknowledgement over MCP.**
  - MCP `governance_acknowledge` serves **enrollment only**, where the caller holds the nonce. Continuity acknowledgement stays **CLI-only** in 4a. This is a deliberate 4a limit, stated in the spec.
  - Attach shows the policy once with the exact CLI acknowledge command, then resumes automatically once that acknowledgement succeeds, with no restart (#51).
  - Enrollment-acknowledge tests:
    - immediate echo;
    - failed output, where the presentation is not armed;
    - in-flight and post-success duplicates, refused locally with zero extra writes;
    - a lost reply, which returns the CLI `--attempt <ref>` command;
    - wrong-tool and replaced-membership replay controls, using a genuine journal.
- **B2, continuity ordering.**
  - On fresh and retained replies, compare the captured waiting intent id **before** `finish` can promote. A scoped rejoin that selects a new intent never promotes the original.
  - Show the acknowledge command while the intent is eligible, and report expiry, cancellation or replacement at termination.
  - In #73, withhold the fresh-challenge echo through the rotated-bearer refresh, assert zero readiness reports on that bearer, then echo and require a later report.
- **B3, staged live gates** (vectorgate has no `--only`, and an empty CI selection errors):

  | WP | Gate |
  |---|---|
  | WP01 | Executable vectors land, with implementation-dependent ids set to `ci:false`. Full static validation, index and freeze checks pass. The 4a live job is not yet enabled. A targeted red run counts as TDD evidence only. |
  | WP02 | Flip the preference and status ids to `ci:true`, and enable the managed 4a `all-ci --require-zero-gaps` job (CI and local). |
  | WP03 | Flip the notify ids, and add an assertion of the final runnable-id set and the declared OS exclusions, so disabling a case fails CI. |
  | WP04 | Owns the real #51 acceptance. |

  WP01 also adds the R1 package pieces Codex listed:
  - `package.json` with its base, an additions-only `catalogue.json`, the local schemas, `surfaces.md` and the `contract-tests.md` rows;
  - local check-7 coverage, including a CLI `internal_error` step;
  - a strict 4a case in `TestRealPackages`, and 4a validation in CI;
  - `frozenPackages`, `frozen-vector-ids.txt` and `copyPackages`;
  - D43 with regenerated pins.
  The format-3 store-schema widening stays in slice-1, which declares it.
- **B4, R4 silence tests observe a completed decision.**
  - Wait for the decision and drain output, or observe an eligible id from the same batch.
  - With a forced status failure: a new direct delivery still notifies (cached `wake=on`) while group progress stays silent (cached `wake_group_progress=false`).
  - With no cache: the same pending id notifies after recovery.
  - Inbox and status counts stay bounded across heartbeats.
  - Exactly one log per failure episode. An inbox success must not reset the preference-failure episode.
  - The fallback applies to transient failures only, with the cache scoped to the bound session.
- **Notes.**
  - The spec is updated for R1, R2, D-10, R4 and the continuity limit.
  - The R2 test uses a quiet, confirmed attach with non-default preferences, which prints `wakes_for` once, from an own-status read.
- **Shared contract gate.** Our estimate is +15 to 30 on top of 6a's roughly 1,142, which should fit within 1,200. Report it to the lead if it does not.
