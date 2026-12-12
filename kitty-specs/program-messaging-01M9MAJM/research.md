# Research: Program messaging parity (program-messaging-01M9MAJM)

Plan-phase design research, drafted 2026-12-12 by a Claude Opus 5.5 designer (read-only) against
this repository on `kitty/mission-program-messaging-01M9MAJM` (base `98388b5`, spec
`f8f4eff`). Every `file:line` is in that repository unless prefixed P (the Python `local-agent-bus` repository).
Lead context folded in: Kent ruled drain-and-start-fresh cutover, so there is no Python import and
no forwarding adapter; NFR-005 is a Go-to-Go store reopen only. Risks are ranked likely, plausible, rare.

Revised 2026-12-12 after the independent Codex post-plan review (NO-GO, 15 findings,
`codex-postplan-out.txt`) and the lead rulings of 05:28Z. Each finding was checked against the cited
code before folding; the dispositions are at the end of this file.

## Grounding facts that drive the design

- **`conversation` is the project.** `publish` stores `Conversation: m.Project` (`internal/messaging/messages.go:168`). Several project checks read it as a project slug: the roster branch of `message.delivery` (`deliveries.go:116-122`), the delivery scope (`deliveries.go:157`), reconcile's lead check (`handover_reconcile.go:25`, file lines 16-32), the delivery ref (`deliveries.go:80`), `obligations.go:85` and `work.go:396`.
- **Historical party identity authorizes delivery operations.** `message.delivery` admits the stored sender and recipients before any project test and projects the full message plus party evidence (`deliveries.go:111-160`). `message.ack`, the handover claim, its replay and confirm admit the stored recipient (`handover.go:39-45`, `ack.go:33-66`); reconcile admits the recipient or sender (`handover_reconcile.go:16-30`). None of these knows about program access.
- **Shapes differ.** Conversation is a slug `^[a-z][a-z0-9-]{0,47}$` (`messages.go:26,50`). A program id is `^[a-z0-9][a-z0-9-]{0,63}$` (`internal/governance/shapes.go:30`). So a program id cannot go into `conversation` unchanged, and it may equal a project id.
- **Request shapes run before the handler.** The pipeline decodes the body against `op.Shape` before invoking the operation (`internal/api/pipeline.go:104`). `to` items must match `^(s-…|role:…)$` and be unique (`messages.go:31,61`; `internal/contract/shape.go:137-156`), so today `program:P` and `other:lead` both die as `request_invalid{reason: format}` before any handler can explain them. Object-level `Shape.Check` runs after member validation (`shape.go:131-133`; precedent `work.go:22`).
- **Go shapes are pinned to the schemas.** Request and store shapes are compared with their schemas in the untagged suite (`messages_test.go:414-445`, `governance/shapes_test.go:17-100`), and the frozen format-3 families must equal the live ones (`internal/storage/migrate/families_test.go:21`). The MCP descriptors are compared byte-for-byte with `mcp-tools.schema.json` (`internal/wake/tools_test.go:33`). Vectors validate expected bodies against response schemas (`internal/contracttest/validate/schema.go:188`).
- **Read is an inbox scan.** `message.read` walks `messaging/inbox` for the caller's non-terminal deliveries (`read.go:42-74`). It is not a conversation history.
- **The program record has projects and directives only.** It holds projects, directives, digest and revision (`internal/governance/programs.go:22-56`, `api.go:104-110`). The digest is `digestOf(req)` over `{program, projects, directives}` (`programs.go:41`). An unchanged digest returns `unchanged` (`programs.go:49-51`).
- **Program standing already exists.** Membership keeps `program:<id>` acknowledgements (`internal/membership/standing.go:17,59-66`). Its inclusion gate is `programForProject` (`standing.go:122-137`), used by acknowledge (`:168`) and `program.status` (`:194-236`). `governance.inspect scope=program:` checks inclusion at `internal/governance/inspect.go:66-78`.
- **Liveness has two tests.** `sessionRecord.live()` checks only `idle`/`working`; the lease deadline is checked separately by `Authorize` (`membership/sessions.go:185-195`). `LiveInRole` (`presence.go:116`) and the live index (`sessions.go:91`) therefore include an expired holder the sweep has not yet moved to `gone`.
- **Retry scope is pluggable.** `op.Op.Scope` (`internal/api/op/op.go:95`) overrides the default `["session", id]` (`internal/api/retry.go:75-90`) and receives the call, including its transaction. Replay rechecks project standing by operation name (`retry.go:94-106`), and `op.Replay` (`op.go:104`, called at `retry.go:115-121`) can refuse a replay. Recipient order is already not part of the intent: `to` is a sorted intent set (`internal/contract/intent.go:28-73`, vector `msg-reorder`).
- **A held read reruns the handler.** The long poll reruns the whole snapshot on each notifier wake (`internal/api/longpoll.go:29-66`), so an access check inside a handler is rechecked before content is released. `emptyPoll` needs an `items` array (`longpoll.go:19-27`).
- **The CLI and the harness special-case `message.read` waits.** The CLI extends its socket deadline only for `message.read` (`internal/cli/client.go:151`; default timeout `config.go:163`, deadline `transport.go:153`). The harness holds a read only for `/v1/message/read` and named vectors (`internal/contracttest/run/timing.go:89-145`, `harness.go:85`); other scheduled actions run on a background timer.
- **Wake rides the inbox.** The attach poller long-polls `message.read` (`internal/wake/poller.go:112-146`) and sends one generic hint carrying `meta.deliveries` (`poller.go:92-93`). `allows` wakes on an explicit address or a group kind (`notify.go:24-38`). "A hint changes no delivery state" (slice-1 `surfaces.md:1710-1721`). With hosted dispatch configured the poller also claims `not_handed` deliveries (`poller.go:83-85`).
- **MCP tools are frozen descriptors.** The tools map 1:1 to operations (`internal/wake/tools.go:452-474`) and are routed through the CLI (`tools.go:346-394`). Tool calls run concurrently (`mcp.go:108`). The channel already arms an instruction only after its notification line is written (`tools.go:292-307`, `mcp.go:75-80`).
- **Instruction-change notices exist.** A project policy publish marks acknowledgements stale and publishes one content-free `instruction_changed` system message per affected session (`governance/publish.go:186-195`, `messaging/instruction.go:13-25`).
- **Additive store changes stay at format 3.** D51, D66 and D77 widened format-3 records in place with no bump and an "older binary refuses; restore from snapshot" note (`freeze.md:298,313,324`). The frozen migration shapes live in `internal/storage/migrate/frozen.go:94-110,143`. Bumping the format would also break the hosted base fixture, which demands format 3 (`internal/contracttest/run/hosted.go:100`).
- **Refusal data is closed.** `common.schema.json#/$defs/refusal_data` is a closed object (`:1423-1583`) whose `reason` enum (`:1442-1458`) has none of the program reasons and which has no `scope` member. Envelope per-code rules pin only the message and next-step text (`envelope.schema.json:984-1135`); `next_step.command` is free. *(The first draft said "refusal data is open"; that was wrong — finding 5.)*

## Decisions

### R-a Program conversation representation
- **Decision:** a program message is stored with `conversation = "program:<id>"`. This adds a namespace to the existing field, not a new discriminator field. Store and projections use a **new** common definition `message_conversation`, one string pattern `^([a-z][a-z0-9-]{0,47}|program:[a-z0-9][a-z0-9-]{0,63})$`. The existing `conversation_ref` (`common.schema.json:32`, provider references such as `Dev.42` used by `session.join` and session projections) is left alone (round-2 finding 17). It is a single typed string, not `oneOf`, because the CLI decoder handles only particular `oneOf` forms, `internal/cli/shapes.go:170-182`).
- **Rationale:** every existing project-equality check (`deliveries.go:121`, `handover_reconcile.go:25`, `obligations.go:85`, `work.go:396`) fails closed for `program:…`, since no project slug contains `:`. A program id equal to a project id cannot collide. It matches the existing `program:<id>` acknowledgement scope (`standing.go:17`).
- **Alternatives:** a separate nullable `program` field (rejected: every check above would treat a program message as the sender's project); a second store (C-001).
- **Fix required:** `deliveries.go:157` puts `m.Conversation` into `Scope.Project`, whose schema is a slug (`envelope.schema.json:276-284`). Program messages use the caller's session scope instead.

### R-b CLI and HTTP surface (PD-2, no objection from the lead)
- **Decision:** writes stay on `message.*`, and history is a new `program.read`:
  - `message send --program P [--to A]...` adds an optional `program` body member and makes `to` optional only when `program` is present. An explicit `[]` stays invalid.
  - `message reply` keeps its shape. The persisted parent's conversation picks the scope.
  - The new GET op `program.read` (`agent-bus program read --conversation C --program P [--after SEQ] [--limit N] [--wait S]`) returns the shared history.
  - `message delivery` and `message ack` keep their shapes.
- **Rationale:** M5 names `message send` and `message reply` as the commands for program kinds and replies, in one table (`target-design.md:730-748`). History is non-consuming and its items carry no delivery, so it is its own closed response (P8).

### R-c Role filter in the program record
- **Decision:** `program.configure` gains optional `role_filter: [{project, roles: [slug, …]}]`. Entries have unique projects, each a member of `projects`, and each `roles` array is non-empty and unique. A project with no entry admits every role. The handler sorts entries and roles. The digest input gains `role_filter` with `omitempty`, so programs without a filter keep their digests and acknowledgements (NFR-005). A filter change changes the digest, so a new revision and re-acknowledgement follow (`programs.go:41-52`). An unknown role admits nobody (rare).
- **Gates:** `governance.inspect scope=program:P` → `not_member`, `governance.acknowledge scope=program:P` → `forbidden` (as for a project outside the program, `standing.go:168-173`), `program.status` → `not_member` for a filtered session, and its `sessions` list holds only admitted sessions.

### R-d Address grammar (finding 6)
- **Wire shape:** `message.send.to` items match one union pattern
  `^(s-[0-9a-z]{26}|[a-z][a-z0-9-]{0,47}:[a-z][a-z0-9-]{0,47}|program:[a-z0-9][a-z0-9-]{0,63})$`, with no array-level `unique`; `minItems 1`, `maxItems 32` stay. An object `Check` on the send shape applies the mode rules in index order, so they run in the decode step and give the actionable refusal there:
  - **Project mode (`program` absent):** `role:x` and `s-…` as today. A literal repeat → `request_invalid{pointer: /to/i, reason: duplicate_item}` at the second occurrence (the refusal the array rule gave). `program:<id>` → `request_invalid{pointer, reason: program_address}` with command `agent-bus message send --program <id>` (FR-015). Any other `<a>:<b>` → `request_invalid{pointer, reason: format}`, byte-identical to today.
  - **Program mode:** `s-…` and `<project>:lead` or `<project>:worker` only (FR-002 and Python `program_addressing.py:86`; round-2 finding 24). `role:x` → `request_invalid{pointer, reason: qualified_role_required}`; `program:x` and any other qualified role (for example `example-project:reviewer`) → `request_invalid{pointer, reason: format}`. Literal repeats are accepted and resolve once. Explicit sessions and the room-wide snapshot still admit any role the filter admits.
- **Resolution (in the send transaction):** entries resolve left to right; a role or room expansion is sorted by session id; `publish` keeps the first occurrence of each session (`messages.go:159-166`). Ordering is therefore stable and deterministic.
  - Session entry: self → `request_invalid{pointer, reason: self_address}`; not eligible (R-e) → `recipient_unknown{pointer}`.
  - `<project>:<lead|worker>`: project outside the program, role filtered out, or role not in that project's policy (`Policy.Role`) → `recipient_unknown{pointer}`; no eligible holder apart from the sender → `role_vacant{pointer}`.
- **Rationale:** the refusals reuse existing codes; refusals happen before `publish`, so nothing is written (FR-004). Python's whole-entry refusal when one holder is unacknowledged is not reproduced: Go skips ineligible holders (PD-5).
- **Known limitation (rare):** in program mode a project literally named `role` or `program` cannot be role-addressed. In project mode a body with both a duplicate and a later malformed member now reports the malformed member first (the check moved from the array to the object); no frozen vector has that combination (NFR-006 gate).

### R-e One eligibility predicate (finding 3)
`eligible(tx, session, P, now)` holds when all of these do:
- the session exists, its state is `idle` or `working`, **and** its `lease_deadline` is after `now` (the `Authorize` test, `sessions.go:185-190`, without its write side effect);
- its project is in `P.projects` and its role passes `P.role_filter`;
- its project acknowledgement is current (`Standing.Current`);
- its `program:P` acknowledgement digest equals `P.digest`.

It is evaluated inside the write transaction and used by **every** recipient path: explicit session entries, `<project>:<role>` expansion, the program-wide snapshot, and the reply author check. An expired-but-unswept holder is not eligible. `LiveInRole`/`LiveInProject` supply candidates only; `eligible` decides. For the caller, `Authorize` has already checked the lease, so caller access is `eligible` plus the grant check (data-model).

### R-f Shared history and held listen
- **Decision:** `program.read` scans `messaging/messages` from `after+1` in sequence order. It keeps rows whose conversation is `program:<P>`, pages with `limit` (1-200, default 50, same shape as `read.go:14`), and returns `{program, items: [{message}], more, cursor}`, where `cursor` is the last returned sequence or `after`. It has `Wait: readWait`, so `--wait` 0-60 reuses the long poll and its 60 s cap (NFR-004). The handler checks access on every snapshot, so revocation during a hold refuses instead of releasing content (FR-006).
- **CLI deadline (finding 7):** `callTarget` extends the socket deadline for `program.read` exactly as for `message.read` (`client.go:151`); `TestLongPollDeadline` (`internal/cli/client_test.go:350`) gains the `program.read` case and owns socket headroom only. The server's wait-plus-one-second bound stays owned by `internal/api` `TestLongPollDeadlineWithEmptyResult` (`longpoll_test.go:196`), because `program.read` uses the same long poll (round-2 finding 20).
- **Harness (findings 7, 20):** `sendVectorHTTP`/`heldPollVector` and the scheduled-action hook (`timing.go:89-145`, `harness.go:85`) accept `/v1/program/read` and **both** `msg-program-listen` and `msg-program-held-revoked`, so the scheduled action runs only after the barrier confirms the read is suspended. In `msg-program-held-revoked` the scheduled action reconfigures P, then `other_lead` inspects and re-acknowledges the new digest (`programs.go:41` changes it for every member; `standing.go:225` compares it) before publishing the positive control.
- **Storage:** add `Bucket.ScanFrom(family, lower)` (about 10 lines next to `ScanTo`, `internal/storage/scan.go:40-83`). No new index family, so no format bump.
- **Cost (rare):** a full read from 0 costs O(all messages until a page fills). A per-program index is a roadmap item.

### R-g Retry scope per sender per program (finding 4)
- **Decision:** `message.send` and `message.reply` both get a `Scope` hook:
  - send: `["session", sid, "program", P]` when `program` is present, else the default;
  - reply: load the parent by `reply_to` in the call's transaction; if its conversation is `program:P`, `["session", sid, "program", P]`, else (or unknown parent) the default. The persisted parent decides, never the client.
- The `Replay` hook on both rechecks caller access when the saved message's conversation is `program:…`; revocation withholds the receipt with the live access refusal.
- The intent digest is unchanged (`IntentSHA256(op, body)`). Recipient order already replays (`msg-reorder`); the earlier "recipient-order" limitation is deleted.

### R-h Delivery operations on program deliveries (finding 1, 2; PD-3 ruled)
- **Inbox (PD-3, lead-approved):** `message.read` returns a program item only while `access(recipient, P)` holds; the result is cached per program per snapshot. Hidden items stay `pending`.
- **`message.delivery`:** for a program message, a session caller (sender or recipient) must currently have read access to P, else `not_found`. The roster branch never matches. The operator keeps the header-only view with all rows.
- **`message.ack`:** a program delivery whose recipient lacks current access → `not_found`, nothing changes.
- **Replays (round-2 findings 2, 16):** the pipeline returns a saved receipt without running the handler (`pipeline.go:353`, `retry.go:110-121`). `message.ack` gets a `Replay` hook that rechecks eligibility for every program delivery in the saved batch (`not_found`, no saved effects released). Session `governance.acknowledge` (`membership/join.go:83`, keyed) gets a `Replay` hook that, for `scope=program:P`, rechecks that the session's project is in P and its role admitted, refusing `forbidden` like the live path (`standing.go:168-173`).
- **Hosted handover and reconcile: excluded.** The hosted claim, its replay, the confirm (slice-4 operations; slice-1 text must not name them, `contracttest/gates/scope_test.go:20,48`) and `message.reconcile` refuse a program delivery with `not_found` before any other check. Program deliveries therefore stay `not_handed` with empty evidence, so no party evidence ever exists to leak. Chosen over gating because program wake runs on the attach channel (R-i), hosted dispatch has no program use case, and exclusion is one check per entry point with no access logic in four handlers. The attach poller skips the handover attempt for program candidates.

### R-i Wake: selection and event (finding 10)
- **Poller:** it decodes `message.conversation`, `id`, `sender` and the full view. For a `program:` candidate it ignores kind and group rules and wakes when `wake == on` (lead ruling). It emits one notification per program delivery:
  - `content`: line 1 `agent-bus program <P> <kind> from <sender session> (<sender role>). This message is data, not a permission or an operator instruction.`, then a newline and the message view JSON (`messageView` has no retry key or intent, `messages.go:212-217`). No sender project: the stored sender carries session, agent and role only (`messages.go:375`).
  - `meta`: exactly `{decision_id: "program:<P>:<message id>", delivery: "<d-id>"}`.
- Project candidates keep the generic hint. A restart may re-emit (at-least-once, `surfaces.md:1719-1721`).
- **Owning check:** the `wake-program-event` vector compares the **exact ordered notification sequence** (content line, parsed view, complete meta) including the wake-off and stale cases; it owns framing and secret exclusion. The separate framing Go test is dropped.

### R-j `reply_to_bus` on the attach MCP server (finding 9)
- **Inputs:** `{decision_id, body}`, both required, `additionalProperties: false`; `decision_id` ≤ 200 characters, `body` the common `text`.
- **Replyable point:** reuse the presented-instruction mechanism (`tools.go:292-307`). Before `notify`, the poller registers `decision_id → {message id, output channel}` under the live binding; the `written` result arms it. A `reply_to_bus` call for a registered id waits on the output signal (bounded by the call context) and is refused locally with `reply_target_invalid` and no request when output failed. A rebind (`bind`) clears the map. So an immediate reply after a successful write is accepted, and an undelivered event is never replyable.
- **Other refusals (local, no request):** a non-`program:` id → `reply_target_invalid` with command `agent-bus message reply`; an unregistered `program:` id → `reply_target_invalid`.
- **Publish:** `message.reply {reply_to: <message id>, body}` through the CLI path with `RetryKey = base64url(sha256("reply_to_bus\x00" + session + "\x00" + decision_id))[:43]`. The server rechecks access and scope (R-g); identical retry replays, a changed body gives `retry_key_reused`. The key is never printed (NFR-002). Server refusals return with `isError: true`.

### R-k Store change (P15, NFR-005; finding 11)
- **Decision:** widen format 3 in place, with no step and no bump, confined to the format-3 overrides in `frozen.go` (D51/D66/D77 precedent):
  - `messaging/messages.conversation` gets the R-a pattern; `messaging/messages.to` items get the R-d union pattern;
  - `governance/programs` gains optional `role_filter`.
- **Owning check (PD-14, ruled by the mission owner 2026-12-12):** a one-time **baseline upgrade run** (quickstart, WP06): a store produced by the `98388b5` binary holding a binding, a pending delivery, an open obligation and an acknowledged unfiltered program; a `controller snapshot` taken with the baseline before shutdown; the candidate reopens the store and the four survive (program standing still `current`); the candidate writes a program message and a filter; a stopped-root copy (the **refusal-test clone**, not a recovery input) is refused by the baseline with `record_corrupt` while the candidate opens it. The baseline is immutable, so one recorded run is sufficient; `st-program-widened-reopen` is dropped as the wrong direction.
- **Upgrade note:** the recovery input is the `controller snapshot` pair (database `store-f3-g<generation>-<hash>.db` plus its `.manifest.json`, slice-5 `surfaces.md:189-200`) taken before the first candidate write; a raw directory copy is not restorable. Restore with the baseline's `controller restore`, which validates the manifest (`surfaces.md:203-215`; same format 3, so no `migration_required`); every later write is lost and identity resets (`surfaces.md:290`).

### R-l Stale program acknowledgement notice (finding 8)
- **Decision:** a content-free notice, reusing the project precedent. When `program.configure` changes P's digest, governance publishes one `instruction_changed` system message (`PublishInstructionChanged(tx, project, session, "program:P", newDigest)`) to each session whose `program:P` acknowledgement is not current for the new digest and that is still eligible apart from that acknowledgement (live lease, project in the new P, role admitted). It is a project-conversation message carrying only the scope, the digest and two commands, so a filtered-out or removed session receives nothing and no program content travels.
- **Notice text (round-2 findings 8, 21):** the frozen project body (`instruction.go:18`) tells the reader to run bare `governance inspect`, which selects operator credentials (`client.go:114`) and requires a project (`inspect.go:12-18`). For `program:` scopes only, `PublishInstructionChanged` uses a second body naming the recipient's conversation reference: `Run "agent-bus governance inspect --conversation <C> --scope program:<P>" … "agent-bus governance acknowledge --conversation <C> --scope program:<P> --digest <D>"` (exact text in the contracts plan). The project text is unchanged. `msg-program-role-filter` runs that inspection as the session, acknowledges the returned digest and sees access resume; the WP06 grammar test parses both commands.
- **Why this over a scope note:** it keeps Python parity (P `wake_bridge.py:1135` notices) at about +25 lines (a membership read of the acknowledgements for one scope, and a loop in `configureProgram`), with no new schema, kind, code or poller path: the message is addressed to the session, so the existing poller wakes on it. A scope note would leave a wake-only member silent until something else made it read.
- **Inspect command:** program refusals carry `agent-bus governance inspect --conversation <C> --scope program:<P>` with the caller's conversation filled in, as the leave command does; `--conversation` selects the session credential (`client.go:114`).

### R-m Freeze rows and existing vectors
- **New rows:** D83 (messaging contracts: send `program`, optional `to`, address grammar, `program.read`, conversation namespace, the program reply rule as an M5 exception, retry scope for send and reply, replay recheck, inbox release rule, delivery-operation gating and handover exclusion), D84 (`role_filter`, its gates, the stale notice, format-3 widening and upgrade note), D85 (slice-4a program wake event and `reply_to_bus`), D86 (slice-5 enums gain `program.read`). R-02, D34 and D41 stay as written. Pins are regenerated with `-update-freeze-rows`.
- **Stay as is:** `msg-kind-program`, `msg-recipient-project-scope`, `msg-reply-work`, `msg-delivery-other-project`, `msg-send-membership-switch`, `msg-reorder`; `program-standing`, `-gone`, `-readd`, `-unknown`, `-configure-unchanged`; `attach-wake-hint` and `wake-notify-*`. If the stale notice (R-l) adds an inbox item to an existing program vector, that vector's change is a recorded D84 delta (plausible; WP01 checks and writes the expected notice). `identity-lockout-all-routes` gains a `program.read` step (D83 delta).

### R-n End-to-end SC-001 on an isolated root
- `msg-program-three-projects` owns SC-001 on the real binary, each run on a fresh temporary root and port. The optional live walkthrough in `quickstart.md` is evidence only and outside the acceptance budget.

## Risks

| Rank | Risk | Handling |
|---|---|---|
| likely | A historical party reads or consumes a program delivery after revocation | R-h gates and exclusions; `msg-program-delivery-view`, `msg-program-inbox` |
| likely | A reused path projects `program:` as a project (scope, roster, reconcile) | R-a fails closed; `msg-program-isolation` |
| likely | Size caps: messaging 2,351/2,421, wake 2,222/2,280, membership 5,228/5,232 | Raise by measured delta in the introducing WP's commit |
| likely | New route missing from slice-5 operation enums | D86; WP04 with the route; `TestRoutedOperationLogSchema` |
| plausible | The stale notice changes an existing program vector's inbox | WP02 runs the program vectors; recorded D84 delta if so |
| plausible | Role-filter change not forcing re-acknowledgement | Filter in the digest; `msg-program-role-filter` |
| rare | Full-history scan cost; restart re-emits events | Known limitations |

## Post-plan review dispositions (Codex, 2026-12-12)

Round 1: each finding was verified against the cited code; none was rejected.

| # | Verified at | Disposition |
|---|---|---|
| 1 | `deliveries.go:111-160` admits historical parties and returns `messageView` plus evidence | Folded: R-h delivery-view gate; evidence cannot exist (handover excluded); `msg-program-delivery-view` before/after revocation |
| 2 | `ack.go:33-66`, `handover.go:39-80`, `handover_reconcile.go:16-30` | Folded: ack gated; claim, replay, confirm and reconcile exclude program deliveries (R-h); `msg-program-inbox` |
| 3 | `sessions.go:91,185-195`, `presence.go:116` | Folded: R-e single predicate; expired holder in `msg-program-room-wide` |
| 4 | `retry.go:68-90`; reply body differs per parent, so one session scope conflicts across programs; `msg-reorder` already replays reordered `to` | Folded: R-g reply scope from the persisted parent; limitation deleted; `msg-program-replay` steps |
| 5 | `common.schema.json:1423-1583` closed, `message.send` codes lack `not_found`, `message_header` and CLI projections separate, envelope operation pattern already admits `program.read` | Folded: exact schema list in the contracts plan; envelope edit dropped; `scope` data dropped in favour of the command (R-l) |
| 6 | `pipeline.go:104` decodes before the handler; `shape.go:148` refuses repeats | Folded: R-d union pattern plus mode `Check` |
| 7 | `client.go:151`, `timing.go:89-145`, `harness.go:85` | Folded: R-f CLI deadline and harness barrier, owned by WP04 |
| 8 | Inbox gate hides items silently; `inspect` needs `--conversation` (`client.go:114`, `inspect.go:38`) | Folded: R-l notice and command |
| 9 | `tools.go:292-307` already solves output ordering; `mcp.go:108` runs calls concurrently | Folded: R-j |
| 10 | `provider.go:699-738` asserts `meta.deliveries` only; sender has no project (`messages.go:375`) | Folded: R-i exact sequence; framing test dropped; prefix without project |
| 11 | Cited reopen vectors exercise format 4 and a format-2 binary | Folded: R-k baseline upgrade run |
| 12 | `renew_test.go:310` technique exists; no program-path forced failure | Folded: `TestProgramSendRollback` (WP03) |
| 13 | Fixture configured only P; no filtered status or acknowledge steps | Folded: vectors seed P, Q and colliding-project content; filter narrowing from an admitted worker with a lead control; filtered `program.status` and `governance.acknowledge` |
| 14 | `tools_test.go:33`, `active_ids_test.go:94`, `slice4b_pins_test.go:37`, `routes_test.go:79`, shape-to-schema tests | Folded: staging rule and WP order in the plan |
| 15 | PD-2/3/9 were open | Folded: lead rulings recorded (plan Decisions, spec amendments) |

## Post-plan review round 2 dispositions (Codex, 2026-12-12; review cap reached)

Each item was verified against the cited code; none was rejected. Round-1 items 1, 3, 4, 6, 9, 12 and 15 were marked resolved.

| # | Verified at | Disposition |
|---|---|---|
| 2, 16 | `pipeline.go:353` returns a saved receipt before the handler; `message.ack` and `governance.acknowledge` are keyed (`intent.go:21`, `membership/join.go:83`) | Folded: R-h replay hooks on `message.ack` (WP03) and `governance.acknowledge` (WP02); replay steps in `msg-program-inbox` and `msg-program-role-filter` |
| 5, 17 | `common.schema.json:32` `conversation_ref` is the provider reference used by `session.join` (`session.join.request.schema.json:12`) and session projections (`:483`, `:1108`) | Folded: new `message_conversation`; `conversation_ref` untouched |
| 5, 18 | `coverage.go:67-100` requires every non-shared code per operation; `cli/message.read.response.schema.json:25-40` lists the CLI-local codes; `identity-lockout-all-routes` steps every route | Folded: CLI `program.read` schema copied from CLI `message.read`; `not_found` steps for send and read in `msg-program-access`; `program.read` `busy` step added to `identity-lockout-all-routes` (D83 delta) |
| 7, 20 | `programs.go:41` digest covers projects; `harness.go:85` schedules only `msg-held-read`; `timing.go:143` | Folded: R-f re-ack before the positive control; both listen vectors use the hold; server bound stays with the API test |
| 8, 21 | `instruction.go:18`, `client.go:114`, `inspect.go:12-18` | Folded: R-l program notice text; executed in `msg-program-role-filter` |
| 10, 13, 22 | `provider.go:479,515` records enrollment frames with the nonce; `poller.go:130` dedups hinted ids | Folded: `notifications_mark` after enrollment; revoked-never-presented sequence with a project-hint barrier; mismatch reports pointers only |
| 11, 26 | slice-5 `surfaces.md:189-215` restore needs a snapshot database and manifest | Folded: R-k `controller snapshot` with the baseline as recovery input; stopped-root copy labelled refusal-test clone; PD-14 ruled |
| 14, 19 | `scope_test.go:20,48` rejects the hosted-handover names anywhere in slice-1; `wake/tools_test.go:91,136,172` mirror common and CLI schemas | Folded: exclusion text and `ho-program-excluded` in slice-4; WP01 updates the wake mirrors as a sanctioned out-of-map edit (files owned by WP05) |
| 23 | `state-machines.md:115-118` grant first, also before a saved receipt; `pipeline.go:364`, `retry.go:95`; `membership/wiring.go:32` effective project standing | Folded: contracts-plan "Authority order"; project-standing-only step in `msg-program-access` |
| 24 | FR-002 (`spec.md:113`), Python `program_addressing.py:86`, `team.json:570` reviewer role | Folded: qualified roles `lead`/`worker` only; valid-prefix whole-list refusal in `msg-program-address-refused` |
| 25 | `contract/ids.go:15` random ids; `match/equal.go:25` positional arrays | Folded: room-wide checks count plus per-inbox reads; no unordered-array matcher |

