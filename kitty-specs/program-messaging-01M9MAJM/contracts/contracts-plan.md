# Contracts plan: Program messaging parity

Contracts come first (C-002): the behaviour text (surfaces, freeze rows, vectors, fixture) lands in WP01, before product code. All edits amend the existing slice-1, slice-4a and slice-5 packages; there is no new contract slice. Every catalogue code is **reused**; the catalogue and `envelope.schema.json` are unchanged (its operation pattern already admits `program.read`).

**Staging rule (finding 14).** An edit to a schema that a Go test mirrors lands in the same commit as the Go change that keeps the untagged suite green, in the WP that makes that change. The mirrors are: request and store shapes (`shapetest.AssertMatches`), the frozen format-3 families (`TestFrozenFormat3MatchesLiveFamilies`), the MCP descriptors (`TestToolDescriptors`), the route table (`TestTransportTable`), the slice-5 enums (`TestRoutedOperationLogSchema`) and the slice-4b pins. The "WP" column below says where each edit lands. If WP01 finds another test that its own edits turn red, it moves that edit to the WP that makes it green and records the move; it never lands a red suite.

**Pin rule:** any `freeze.md` row change is followed in the same commit by `go test ./internal/contracttest/gates -run TestFreezeRows$ -update-freeze-rows`; any change to a slice-4b-pinned file by `go test ./internal/contracttest/gates -run TestSlice4bContractPins$ -update-slice4b-pins`. Commit the regenerated pin, then run `go test ./internal/contracttest/...`.

## Schema changes (paths under `docs/design/`)

| File | Exact change | WP |
|---|---|---|
| `slice-1-contracts/schemas/common.schema.json` | New `$defs/conversation_ref` `^([a-z][a-z0-9-]{0,47}\|program:[a-z0-9][a-z0-9-]{0,63})$`. New `$defs/message_to_entry` `^(s-[0-9a-z]{26}\|[a-z][a-z0-9-]{0,47}:[a-z][a-z0-9-]{0,47}\|program:[a-z0-9][a-z0-9-]{0,63})$` (one string pattern; `role:x` is its slug-colon-slug form). New `$defs/program_address` `^(s-[0-9a-z]{26}\|[a-z][a-z0-9-]{0,47}:[a-z][a-z0-9-]{0,47})$`. New `$defs/role_filter` (array of closed `{project: slug, roles: slug[] minItems 1 uniqueItems}`). New closed `$defs/program_history_item` `{message: message_view}`. `message_view` **and** `message_header`: `conversation` → `conversation_ref`, `to.items` → `message_to_entry`. `refusal_data.reason` enum gains `program_address` and `qualified_role_required` (nothing else; no `scope` member) | WP01 |
| `slice-1-contracts/schemas/http/message.send.request.schema.json` | Optional `program` (`program_id`). `to` items → `message_to_entry`, `uniqueItems` removed, `minItems 1`/`maxItems 32` kept; `to` removed from `required`. `if {not: {required: [program]}} then {required: [to], properties: {to: {items: {$ref: address}, uniqueItems: true}}}`; `else {properties: {to: {items: {$ref: program_address}}}}`. The `role:`/`program:` refusals inside program mode are decoder rules stated in surfaces.md (the schema regex cannot exclude a prefix) | WP03 |
| `slice-1-contracts/schemas/http/message.send.response.schema.json` and `cli/message.send.response.schema.json` | `code` enum gains `not_found` (unknown program) | WP01 |
| `slice-1-contracts/schemas/http/program.read.request.schema.json` (**new**) | Query: `program` (`program_id`, required), `after`, `limit`, `wait_seconds` (the `message.read` patterns). New file, no Go mirror until WP04 adds its shape test | WP01 |
| `slice-1-contracts/schemas/http/program.read.response.schema.json`, `cli/program.read.response.schema.json` (**new**) | `data: {program, items: program_history_item[], more, cursor}`, closed. Codes: `ok`, `not_found`, `not_member`, `acknowledgement_required`, `forbidden`, `request_invalid`, `request_too_large`, `method_not_allowed`, `unauthenticated`, `session_expired`, `busy`, `internal_error` | WP01 |
| `slice-1-contracts/schemas/http/message.reply.request.schema.json` | No change | — |
| `slice-1-contracts/schemas/http/program.configure.request.schema.json` and the CLI export-file input schema | Optional `role_filter` (`$ref role_filter`); uniqueness by project is a decoder rule stated in surfaces.md | WP02 |
| `slice-1-contracts/schemas/http/program.configure.response.schema.json`, `http/program.status.response.schema.json`, `cli/program.configure.response.schema.json`, `cli/program.status.response.schema.json` | The closed `program` projection in each gains optional `role_filter` (`$ref role_filter`) | WP01 |
| `slice-1-contracts/schemas/store/messaging-messages.schema.json` | `conversation` → `conversation_ref`; `to.items` → `message_to_entry` | WP03 (with `messages.go` store shape and the `messaging/messages` override in `frozen.go`) |
| `slice-1-contracts/schemas/store/governance-programs.schema.json` | Optional `role_filter` | WP02 (with `governance/shapes.go` and the `governance/programs` override in `frozen.go`) |
| `slice-1-contracts/schemas/vector.schema.json` | `fake_provider_assert.args` gains `notifications_exact`: array of closed `{line: string, message: object\|null, meta: object}`; the runner compares the complete ordered list of notifications since the previous `notifications_exact` (or attach) after variable substitution, `message` as parsed JSON (`null` for a generic hint) | WP01 |
| `slice-1-contracts/surfaces.md` | "Messages": program send, R-d grammar and mode rules, eligibility, snapshot, reply rule (any eligible member replies; reply to the author; M5 exception), inbox release rule, delivery-operation table (data-model), handover/reconcile exclusion, retry scope for send and reply, replay recheck, stale notice. Route row `GET /v1/program/read` (session, 200), CLI row `agent-bus program read`, `message send` row `[--program P]` with `--to` optional. `program.configure` export gains `role_filter`. "Stored records": format-3 widening and the pre-write-snapshot upgrade note | WP01 |
| `slice-4a-contracts/surfaces.md` | "Notifications": program candidates wake whenever `wake=on`, regardless of kind or group; one event per program delivery; exact content line and `meta`; poller skips handover for program candidates. "MCP tools": `reply_to_bus` rules (replyable after successful output, deterministic key, refusals) | WP01 |
| `slice-4a-contracts/schemas/local/mcp-tools.schema.json` | `reply_to_bus` descriptor (`operation: message.reply`, input `{decision_id, body}` required, `additionalProperties: false`, no `attempt`) | WP05 (with `frozenToolDescriptors`, `advertisedTools` count 20→21, `internal/wake/testdata/tool-schema-bundles.json`) |
| `slice-5-contracts/schemas/local/log-line.schema.json`, `http/controller.status.response.schema.json`, `cli/controller.status.response.schema.json` | `program.read` in the operation enum and the `last_change.name` enum | WP04 (with the route; regenerate the slice-4b pins) |

## Catalogue codes (all reused)

| Situation | Code | `data` / next step |
|---|---|---|
| Program unknown (send, read) | `not_found` | `null` |
| Caller's project not in the program, or role filtered | `not_member` | `null` |
| Caller's program acknowledgement none or stale | `acknowledgement_required` | `null`; command `agent-bus governance inspect --conversation <C> --scope program:<P>` (C the caller's conversation) |
| Program-mode `role:x` | `request_invalid` | `{pointer: "/to/i", reason: "qualified_role_required"}` |
| Program-mode `program:x`, malformed entry, `[]`, over 32 | `request_invalid` | `{pointer, reason: "format"}` (existing) |
| Project send naming `program:<id>` | `request_invalid` | `{pointer: "/to/i", reason: "program_address"}`; command `agent-bus message send --program <id>` (FR-015) |
| Project send naming `<project>:<role>` | `request_invalid` | `{pointer, reason: "format"}` (unchanged) |
| Project send literal repeat | `request_invalid` | `{pointer, reason: "duplicate_item"}` (unchanged) |
| Self address | `request_invalid` | `{pointer, reason: "self_address"}` (existing) |
| Session or `<project>:<role>` not eligible, outside the program, filtered, or role unknown | `recipient_unknown` | `{pointer}` |
| Role with no other eligible holder | `role_vacant` | `{pointer}` |
| Work kind (`request`) to a program | `request_invalid` | `{pointer: "/kind", reason: "kind_not_allowed", valid_kinds: [question, blocker, note, proposal, decision]}`, command `agent-bus work assign` |
| Reply parent unknown, in a program the caller cannot access, own message, `alert`, or author not eligible | `reply_target_invalid` | `null` |
| Program delivery: ack or delivery view without current access; any handover claim/confirm/reconcile | `not_found` | `null` |
| `reply_to_bus` with a non-program id | `reply_target_invalid` (local) | command `agent-bus message reply` |
| `reply_to_bus` with an unregistered id or failed output | `reply_target_invalid` (local) | `null` |
| Same key, changed intent | `retry_key_reused` | existing |

## Vectors (new file `slice-1-contracts/vectors/program-messaging.json`, surface `http`, setup `program_team`)

New fixture `vectors/fixtures/program_team.json` extends `team` (lead, worker, reviewer in `example-project`):
- adds `example-other` with `other_lead`, `other_worker`, `other_worker_2`, and `example-third` with `third_lead`, each project with a published policy and every session joined and project-acknowledged;
- configures `example-program` over all three, no filter;
- program-acknowledges every session except `reviewer`.

Every expectation is a closed exact body (NFR-002 owner, with the closed `message_view`). Each vector seeds content distinguishable by scope (`P:`, `Q:`, `project:` body prefixes) so a wrong-scope leak shows in the exact body.

| Vector id | Steps (risk guarded) | Covers |
|---|---|---|
| `msg-program-three-projects` | `lead` sends a `question` to `example-other:lead` and `example-third:lead`; both read it in `program.read`; `other_lead` replies with `message reply`; only `lead` has the reply delivery and `third_lead`'s inbox has none (likely: cross-project path broken) | SC-001, FR-001/2/5/7 |
| `msg-program-send-addressed` | `to` = [`other_worker` id, `example-other:worker`, `other_worker` id again, `third_lead` id]: one message, deliveries to `other_worker`, `other_worker_2`, `third_lead` once each in expansion order; `to` stored as sent; `conversation` `program:example-program` (likely: duplicate deliveries) | FR-002, R-d |
| `msg-program-room-wide` | `other_worker_2`'s lease is let expire before the sweep (the existing contract-clock technique; if none fits, this step moves to a messaging Go test owned by WP03). Program-wide send by `lead`: deliveries to `worker`, `other_lead`, `other_worker`, `third_lead` only, `to` `[]`; `example-other:worker` resolves to `other_worker` only; explicit `other_worker_2` → `recipient_unknown` (likely: expired or ineligible holder included) | FR-003, R-e |
| `msg-program-address-refused` | One step each: `role:lead` (`qualified_role_required`), `program:x` (`format`), self, unknown session, unacknowledged `reviewer`, `example-none:lead`, `example-other:ghost`, vacant `example-third:worker` (`role_vacant`), `[]`, 33 entries; each names its pointer; a final `program.read` shows no message (likely: partial send) | FR-004, NFR-003 |
| `msg-program-kinds` | `note`, `proposal`, `decision` publish; `blocked`, `progress` map with `kind_synonym`; `request` refused with the program kinds and `work assign` (likely: work kind leaks) | FR-001 |
| `msg-program-history` | Three messages, one addressed to others, read in order; `limit=2` gives `more` and `cursor`, then the next page; the reader's inbox unchanged (likely: read consumes or hides) | FR-005 |
| `msg-program-listen` | A held `program.read` at the latest cursor returns a scheduled send; a second hold with no send returns an empty page at the limit (plausible: never releases or returns early) | FR-006, NFR-004 |
| `msg-program-held-revoked` | `worker` holds `program.read`; after the harness barrier confirms the read is suspended, the operator reconfigures P without `example-project`, then `other_lead` publishes; the hold returns `not_member` with no items, and `other_lead` reads the new message (likely, security) | FR-006, FR-013, NFR-001 |
| `msg-program-reply` | A non-addressed member replies: one delivery to the author, `reply_to` set, work state unchanged; own message → `reply_target_invalid`; parent in a program the caller cannot read → `reply_target_invalid`; after a leads-only filter and re-acks, `other_lead` replying to `worker`'s message → `reply_target_invalid` (author not eligible) (likely) | FR-007, R-e |
| `msg-program-replay` | Same key and body replay the original id and deliveries after roster churn; changed body → `retry_key_reused`; the same key sends independently in Q; the same key replies independently to parents in P and Q; after `lead`'s project leaves P, both the accepted send and the accepted reply replay as `not_member` (likely, security) | FR-011, FR-010 server side |
| `msg-program-delivery-view` | Before revocation: sender `worker` sees every row; recipient `other_worker` sees its own row; non-recipient `other_lead` → `not_found`; operator sees the header and all rows. After a leads-only filter (sender and recipient filtered; `lead`, `other_lead` re-ack): sender and recipient → `not_found` for the same message id (no body, rows or evidence); operator unchanged (likely, security) | FR-012, NFR-001 |
| `msg-program-access` | P reconfigured over `example-project`, `example-other`; Q configured over `example-third`; each acknowledged. `third_lead`: P send and P read → `not_member`; explicit `third_lead` in a P send → `recipient_unknown`; `third_lead` reads Q and sees only `Q:` content; `lead` reads P and sees only `P:` content. Stale: P directives change, `lead`'s read → `acknowledgement_required` with the inspect command, works after re-ack (likely, security) | FR-013, NFR-001, SC-003 |
| `msg-program-role-filter` | `other_lead` sends to `worker` (pending). Leads-only filter: digest and revision change; `lead` gets one `instruction_changed` (`program:example-program`, new digest), `worker` none; `worker`: `program.read`, send, `governance.inspect` and `program.status` → `not_member`, `governance.acknowledge` → `forbidden`, inbox hides the delivery, ack → `not_found`. `lead` re-acks: read and send work, `program.status` lists only leads, a program-wide send reaches only leads (likely, security) | FR-014, US5, R-l |
| `msg-program-isolation` | Program `example-project` over `example-project`, `example-other`; `lead` sends a `project:` message to `worker` in the project; `other_lead` sends a `P:` message to `example-project:worker`. `worker`: `program.read` shows only the `P:` item, project inbox shows both items with their own conversations. `reviewer` (project member, not program-acknowledged): `message.delivery` → `not_found`, `message.read` has no program item, `program.read` → `acknowledgement_required`. `lead` (roster grant, non-party): `message.delivery` → `not_found`, `message.reconcile` → `not_found`. Project sends: `program:example-program` → `program_address` with the command; `example-other:lead` → `format` (likely, security) | FR-015, NFR-001 |
| `msg-program-inbox` | `worker` sees its program delivery and acks it. Then `lead` sends to `worker`, `other_lead`, `third_lead` (d1-d3, pending). `worker`'s `wake.handover_claim` on d1 → `not_found`. Directive change: `third_lead` (not re-acked) has d3 hidden, ack d3 → `not_found`. Leads-only filter: d1 hidden from `worker`. `example-other` removed: d2 hidden from `other_lead`. The re-acked sender's delivery view shows d1-d3 still `pending` (likely, security) | NFR-001 (PD-3 vectors), FR-008 prerequisite |

Slice-4a (`vectors/wake-notify.json`, setup `wake-notify-channel` extended with a two-project program like `wake-two-projects.json`):

| Vector id | Steps | Covers |
|---|---|---|
| `wake-program-event` | `notifications_exact` after each step: a program message to the bound session, then to its `project:role`, then program-wide, then a `note`: one program event each with the exact line, view and `meta {decision_id, delivery}`. Directive change: exactly one generic hint (the `instruction_changed` notice) and no program event; after re-ack a new send gives one program event. Wake off: a send gives no event (likely: missed wake, framing, extra field) | FR-008, NFR-002, R-l |

Go owning tests (the harness cannot drive MCP tool calls; posture: harden tools only when they gave a wrong result):

| Test | Intent (risk) | Covers | WP |
|---|---|---|---|
| `internal/wake` `TestReplyToBus` | An emitted id replies once immediately after successful output, with the deterministic key; identical retry replays; changed body → `retry_key_reused`; failed output → local refusal and no request; project, bare or unregistered id → local refusal, no request; server refusal passes through with `isError` (likely, security: forged or undelivered replies) | FR-009, FR-010 | WP05 |
| `internal/api` `TestProgramSendRollback` | Forced failure after the real handler wrote a multi-recipient program send leaves no message, id index, delivery, inbox entry or program-scoped reservation; the same key then succeeds (likely: partial publication) | NFR-003 | WP03 |
| `internal/cli` `TestLongPollDeadline` (extended) | `program.read` with `--wait` gets the extended socket deadline (likely: CLI timeout at 30 s) | NFR-004 | WP04 |
| `internal/cli` instruction-text test | Every `agent-bus` command line in `docs/agents/program-messaging.md` parses with the CLI grammar | FR-016 | WP06 |
| One-time baseline upgrade run (recorded evidence) | `98388b5` store reopens with binding, pending delivery, open obligation and current program standing; baseline refuses the widened copy with `record_corrupt`; candidate opens it (likely: NFR-005 unproven) | NFR-005 | WP06 |

## Active-vector lists and shared pins (WP01 exact)

- `internal/contracttest/gates/testdata/frozen-vector-ids.txt` (C15) gains: `msg-program-three-projects`, `msg-program-send-addressed`, `msg-program-room-wide`, `msg-program-address-refused`, `msg-program-kinds`, `msg-program-history`, `msg-program-listen`, `msg-program-held-revoked`, `msg-program-reply`, `msg-program-replay`, `msg-program-delivery-view`, `msg-program-access`, `msg-program-role-filter`, `msg-program-isolation`, `msg-program-inbox`, `wake-program-event`.
- `internal/contracttest/gates/active_ids_test.go` slice-4a `wantIDs` gains `wake-program-event`.
- Freeze-row pin (`testdata/freeze-rows.txt`): regenerated for D83-D86 in WP01.
- Slice-4b pins: unchanged in WP01 (no pinned file edited); regenerated in WP04.

## Freeze rows (new; labels confirmed free at commit, the last is D82)

| Row | Content |
|---|---|
| D83 | Program messaging on `message.send` and `message.reply`, plus `program.read`; the `program:<id>` conversation namespace; the R-d address grammar and mode rules; one eligibility predicate; program-wide snapshot; the program reply rule (an M5 addressee-rule exception, lead ruling "reply parity"); the inbox release rule and delivery-operation gating; program deliveries excluded from hosted handover and reconcile; retry scope `[session, program]` for send and program reply; replay recheck. Vectors: the `msg-program-*` list. References R-02, D34 and D41 without amending them |
| D84 | `program.configure role_filter`: digest `omitempty`; inspect, acknowledge and status gated; content-free `instruction_changed` notice on a digest change. Format-3 in-place widening of `messaging/messages` and `governance/programs`; upgrade note: older binary refuses once written; restore a pre-write snapshot |
| D85 | Slice-4a program wake event and the `reply_to_bus` descriptor. Program candidates bypass kind and group preferences (lead ruling, Kent 2026-11-23, superseding M5's per-kind wake for programs). Vector `wake-program-event` |
| D86 | Slice-5 operation enums gain `program.read` (as D52 did) |

## Existing vectors

- **Unchanged and expected to pass** (NFR-006): the 37 messaging vectors (including `msg-kind-program`, `msg-recipient-project-scope`, `msg-reply-work`, `msg-delivery-other-project`, `msg-send-membership-switch`, `msg-held-read`, `msg-reorder`); the 5 program vectors; `attach-*` and `wake-notify-*`; every store vector. A program vector whose inbox changes because of the R-l notice is a recorded D84 delta.
- **Index updates (WP01):** `contract-tests.md` in slice-1 (new "Program messaging" section) and slice-4a, and any hard-coded vector counts (`grep -rn` for counts such as "All 28 vectors" in `slice-4a-contracts/contract-tests.md`).
