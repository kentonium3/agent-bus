# Contracts plan: Program messaging parity

These contracts come first (C-002). WP01 lands them before any product code. All edits amend the existing slice-1, slice-4a and slice-5 packages, and there is no new contract slice. Every catalogue code is **reused**, so there are no new codes and the catalogue is unchanged.

**Pin rule:** any `freeze.md` row change, including a new row, is followed in the same commit by

```
go test ./internal/contracttest/gates -run TestFreezeRows$ -update-freeze-rows
```

and the regenerated pin is committed. Then run `go test ./internal/contracttest/...`. The C15 frozen-ID list (`internal/contracttest/gates/testdata/frozen-vector-ids.txt`) gains every new id.

## Schema changes (paths under `docs/design/`)

| File | Change | FR |
|---|---|---|
| `slice-1-contracts/schemas/common.schema.json` | `message_view.conversation`: slug, or `program:<program_id>`. New `$defs/program_address` `^(s-[0-9a-z]{26}\|[a-z][a-z0-9-]{0,47}:[a-z][a-z0-9-]{0,47})$`. `message_view.to.items`: `address` or `program_address`. New `$defs/program_history_item` `{message}` | FR-001/2/5 |
| `slice-1-contracts/schemas/http/message.send.request.schema.json` | Optional `program` (`program_id`). `to` optional only with `program` (`if program then to: minItems 1 when present`, else `to` required), max 32, unique. Items: `address`, or `program_address` when `program` is present | FR-001-4 |
| `slice-1-contracts/schemas/http/program.read.request.schema.json` (**new**) | Query `program` (required), `after`, `limit`, `wait_seconds` (same patterns as `message.read`) | FR-005/6 |
| `slice-1-contracts/schemas/http/program.read.response.schema.json` (**new**) and `cli/program.read.response.schema.json` (**new**) | `data: {program, items: program_history_item[], more, cursor}`. Refusal codes: `not_found`, `not_member`, `acknowledgement_required`, `request_invalid`, `session_expired`, plus the shared pipeline codes | FR-005/6, FR-013 |
| `slice-1-contracts/schemas/http/message.reply.request.schema.json` | No change; the parent picks the scope | FR-007 |
| `slice-1-contracts/schemas/http/program.configure.request.schema.json` and the CLI export-file shape | Optional `role_filter` `[{project, roles}]`, unique by project, `roles` minItems 1 and unique | FR-014 |
| `slice-1-contracts/schemas/http/program.configure.response.schema.json`, `program.status.response.schema.json` | `program` view gains optional `role_filter` | FR-014 |
| `slice-1-contracts/schemas/store/messaging-messages.schema.json` | Widen `conversation` and `to.items` as above | NFR-005 |
| `slice-1-contracts/schemas/store/governance-programs.schema.json` | Optional `role_filter` | NFR-005 |
| `slice-1-contracts/schemas/envelope.schema.json` | Add `program.read` to the operation enum. Codes are unchanged | — |
| `slice-1-contracts/surfaces.md` | "Messages": program send, addressing, program-wide snapshot, the program reply rule (any eligible member replies; the reply goes to the author; an M5 exception), inbox release rule, retry scope, replay recheck. New `program.read` route row `GET /v1/program/read` (session, 200) and CLI row `agent-bus program read`. `message send` CLI row gains `[--program P]` with `--to` optional. `program.configure` export gains `role_filter`. "Stored records": format-3 widening and upgrade note | all |
| `slice-4a-contracts/schemas/local/mcp-tools.schema.json` | Add the `reply_to_bus` descriptor (`operation: message.reply`, input `{decision_id, body}` required, no `attempt`) | FR-009/10 |
| `slice-4a-contracts/surfaces.md` | "Notifications": program candidates wake whenever `wake=on`, regardless of kind or group; one event per program delivery; content framing; `meta {decision_id, delivery}`. "MCP tools": `reply_to_bus` rules (delivered-event map, deterministic key, refusals) | FR-008-10 |
| `slice-5-contracts/schemas/local/log-line.schema.json`, `slice-5-contracts/schemas/http/controller.status.response.schema.json` | Add `program.read` to the operation enum and the `last_change.name` enum (a read renews the lease and stamps the session) | — |
| `slice-1-contracts/schemas/vector.schema.json` | `fake_provider_assert` gains `notification_meta_include` (object subset match on one notification's `meta`) and `notification_content_prefix` | FR-008 |

## Catalogue codes (all reused)

| Situation | Code | `data` / next step |
|---|---|---|
| Program unknown (send, read) | `not_found` | — |
| Caller's project not in the program, or role filtered | `not_member` | — |
| Caller's program acknowledgement none or stale | `acknowledgement_required` | `{scope: "program:P"}`; command `agent-bus governance inspect --scope program:P`. The catalogue text "before this write" is unchanged; see open points |
| Malformed or unqualified program address, `program:` in a program send, empty `to` | `request_invalid` | `{pointer: "/to/i", reason: "format" \| "qualified_role_required" \| "required"}` |
| Project send naming `program:<id>` | `request_invalid` | `{pointer: "/to/i", reason: "program_address"}`; command `agent-bus message send --program <id>` (FR-015) |
| Self address | `request_invalid` | `{pointer, reason: "self_address"}` (existing) |
| Session or role outside the program, filtered, departed or unacknowledged | `recipient_unknown` | `{pointer, reason: "not_in_program" \| "not_acknowledged"}` |
| Role with no other eligible holder | `role_vacant` | `{pointer}` |
| Work kind (`request`) to a program | `request_invalid` | `{pointer: "/kind", reason: "kind_not_allowed", valid_kinds: [question, blocker, note, proposal, decision]}`, command `agent-bus work assign` |
| Reply parent unknown, in another program, own message, or `alert` | `reply_target_invalid` | — |
| `reply_to_bus` with a non-program id | `reply_target_invalid` (local) | command `agent-bus message reply` |
| `reply_to_bus` with an undelivered or unknown program id | `reply_target_invalid` (local) | — |
| Same key, changed intent | `retry_key_reused` | existing |

## Vectors (new file `slice-1-contracts/vectors/program-messaging.json`, surface `http`, setup `program_team`)

New fixture `vectors/fixtures/program_team.json` extends `team`:
- adds projects `example-other` and `example-third`, each with a published policy and a joined, acknowledged lead;
- configures program `example-program` over all three;
- program-acknowledges `lead`, `worker`, `other_lead` and `third_lead`;
- leaves `reviewer` joined but **not** program-acknowledged.

One owning vector per behaviour. Every expectation is a closed exact body, so nothing that is not asserted can appear in the output. That is the owning check for NFR-002, together with the closed `message_view`, which has no key or intent fields.

| Vector id | Intent (risk guarded) | Covers |
|---|---|---|
| `msg-program-three-projects` | A's lead sends a `question` to `example-other:lead` and `example-third:lead`. Both read the program history and one replies through `message reply`; the reply reaches only A's lead (likely: the cross-project path broken end to end) | SC-001, FR-001/2/5/7 |
| `msg-program-send-addressed` | A session entry plus an overlapping role entry give one message and one delivery per unique session, with `conversation` set to `program:example-program` (likely: duplicate deliveries) | FR-002 |
| `msg-program-room-wide` | `to` omitted: deliveries go to every eligible member except the sender and the unacknowledged reviewer, and `to` is `[]` (likely: sender or ineligible session included) | FR-003 |
| `msg-program-address-refused` | One step per refusal: unqualified `role:lead`, self, unknown session, a session of a project outside the program, vacant role, unacknowledged target, `[]`, and 33 entries. Each refusal names its pointer, and a final `program.read` shows no message (likely: partial send) | FR-004, NFR-003 |
| `msg-program-kinds` | `note`, `proposal` and `decision` publish. `blocked` and `progress` map with `kind_synonym`. `request` is refused with the program kind list and `work assign` (likely: work kind leaks into programs) | FR-001 |
| `msg-program-history` | Three messages (one addressed to others) read in order. `limit=2` returns `more` and `cursor`, then the next page follows. The reader's inbox is unchanged after reading (likely: read consumes or hides others' messages) | FR-005 |
| `msg-program-listen` | A held `program.read` at the latest cursor returns a scheduled send. A second hold with no send returns an empty page at the limit (plausible: listen never releases or returns early) | FR-006, NFR-004 |
| `msg-program-held-revoked` | During a held read, the operator reconfigures the program without the reader's project. The hold returns `not_member` with no items (likely, security: release after revocation) | FR-006, FR-013, NFR-001 |
| `msg-program-reply` | A member who was not addressed replies, the reply goes to the author only with `reply_to` set, and the work state is unchanged. A parent in a program the caller cannot access is refused with `reply_target_invalid`, and so is a reply to the caller's own message (likely) | FR-007 |
| `msg-program-replay` | The same key and body replay the original id and deliveries after roster churn. A changed body gives `retry_key_reused`. The same key in a second program publishes independently. After the sender's project leaves the program, the replay is refused with `not_member` (plausible, security: receipt released after revocation) | FR-011 |
| `msg-program-delivery-view` | The sender sees every recipient's consumption. A recipient sees its own row. A non-recipient member gets `not_found`. The operator sees all (likely: outcome invisible or over-shared) | FR-012 |
| `msg-program-access` | A session of a project outside the program gets `not_member` on send and read. A stale program acknowledgement gets `acknowledgement_required` with the inspect command, then works after re-acknowledging. A member of a second program cannot read this one (likely, security) | FR-013, NFR-001, SC-003 |
| `msg-program-role-filter` | Configure leads-only: the digest changes and acknowledgements go stale. After re-acknowledging, the worker is refused read and send (`not_member`) and inspect (`not_member`), the room-wide snapshot holds only leads, and the lead is admitted. A program without a filter keeps its digest (likely: widening the live audience) | FR-014, US5, NFR-005 |
| `msg-program-isolation` | A program with the id `example-project` over `example-project` and `example-other`:<br>• a roster-grant lead of `example-project` gets `not_found` on `message.delivery` for a program message it did not receive;<br>• reconcile on a program delivery by a non-party is refused;<br>• a project send to `program:example-program` gets `request_invalid` with the program command;<br>• a project send to `example-other:lead` gets `recipient_unknown` (likely, security: id collision leak) | FR-015, NFR-001 |
| `msg-program-inbox` | An addressee sees the program delivery in `message read` and acks it. A second delivery becomes invisible in the inbox after the program reconfigures without its project, and stays `pending` in the sender's delivery view (plausible: an inbox leak after revocation) | FR-008 prerequisite, NFR-001 |
| `st-program-widened-reopen` (`store-reopen.json`) | Stop the server after a program message and filter are written; strict reopen accepts the store (plausible: a widened record rejected by a strict reopen) | NFR-005 |

Slice-4a (`vectors/wake-notify.json`, setup `wake-notify-channel`, extended with a two-project program like `wake-two-projects.json`):

| Vector id | Intent | Covers |
|---|---|---|
| `wake-program-event` | With wake on, a program message to the bound session, then one to its `project:role`, then a program-wide send each produce one notification. Each has `meta.decision_id = program:…:m-…` and a content starting with the data framing. A `note` wakes too, regardless of kind. With wake off, there is no event (likely: missed wake or instruction framing) | FR-008 |

Go-test owners (no vector; the harness cannot drive MCP tool calls, and the posture says to harden tools only when they gave a wrong result):

| Test | Intent | Covers |
|---|---|---|
| `internal/wake` `TestReplyToBus` | An emitted id plus a body give one `message.reply` with a deterministic key. The identical retry replays, and a changed body gives `retry_key_reused`. A project or bare id is refused locally with `message reply`; an unemitted program id is refused locally; there is no request in either case. A server refusal passes through with `isError` (likely: forged or misrouted replies) | FR-009, FR-010 |
| `internal/wake` `TestProgramEventFraming` | Exact `content` prefix and exact `meta` key set; no retry key, nonce or bearer in either (security) | NFR-002 |
| `internal/cli` command-table test (extended) | Every agent-bus command line in the FR-016 instruction text parses with the CLI grammar | FR-016 |

## Freeze rows (new; labels confirmed free at commit, the last is D82)

| Row | Content |
|---|---|
| D83 | Program messaging on `message.send` and `message.reply`, plus the new `program.read`; the `program:<id>` conversation namespace; program address grammar; program-wide snapshot; the program reply rule (an M5 addressee-rule exception, lead ruling "reply parity"); the inbox release rule; retry scope `[session, program]`; replay recheck. Vectors: the `msg-program-*` list. References R-02, D34 and D41 without amending them |
| D84 | `program.configure role_filter`: digest `omitempty`; inspect, acknowledge and status gated by the filter. Format-3 in-place widening of `messaging/messages` and `governance/programs` with an upgrade note (older binary refuses once written; restore from snapshot). Vector `st-program-widened-reopen` |
| D85 | Slice-4a program wake event and the `reply_to_bus` tool descriptor. Program candidates bypass kind and group preferences (lead ruling, Kent 2026-11-23, superseding M5's per-kind wake for programs). Vector `wake-program-event` |
| D86 | Slice-5 operation enums gain `program.read` (as D52 did) |

## Existing vectors

- **Unchanged and expected to pass** (NFR-006):
  - the 37 messaging vectors, including `msg-kind-program`, `msg-recipient-project-scope`, `msg-reply-work`, `msg-delivery-other-project`, `msg-send-membership-switch` and `msg-held-read`;
  - the 5 program vectors;
  - `attach-*` and `wake-notify-*`;
  - every store vector.
- **Index updates:** `contract-tests.md` in slice-1 (new "Program messaging" section) and slice-4a, the C15 frozen-ID list, and any hard-coded vector counts. `grep -rn` for counts such as "All 28 vectors" in `slice-4a-contracts/contract-tests.md`.
