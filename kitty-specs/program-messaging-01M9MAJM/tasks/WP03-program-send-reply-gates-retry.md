---
work_package_id: WP03
title: Program send and reply, delivery-operation gates, handover exclusion and retry scope
dependencies:
- WP02
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-007
- FR-010
- FR-011
- FR-012
- FR-015
- NFR-001
- NFR-003
- C-001
- SC-003
planning_base_branch: feat/program-messaging
merge_target_branch: feat/program-messaging
branch_strategy: Planning artifacts for this mission were generated on feat/program-messaging. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/program-messaging unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-program-messaging-01M9MAJM
base_commit: 6ef3c2dee1211720a880d51428867b9b81712ddc
created_at: '2026-12-12T08:34:07.117972+00:00'
subtasks:
- T016
- T017
- T018
- T019
- T020
- T021
- T022
agent: codex
history:
- at: '2026-12-12T06:06:47Z'
  actor: claude-opus-5.5 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent:
- internal/api/program_rollback_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/messaging/messages.go
- internal/messaging/messages_test.go
- internal/messaging/deliveries.go
- internal/messaging/deliveries_test.go
- internal/messaging/read.go
- internal/messaging/read_test.go
- internal/messaging/ack.go
- internal/messaging/ack_test.go
- internal/messaging/handover.go
- internal/messaging/handover_reconcile.go
- internal/api/program_rollback_test.go
- docs/design/slice-1-contracts/schemas/http/message.send.request.schema.json
- docs/design/slice-1-contracts/schemas/store/messaging-messages.schema.json
role: implementer
tags: []
tracker_refs: []
---

# WP03: Program send and reply, delivery-operation gates, handover exclusion and retry scope

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Make `message.send` with `program` and `message.reply` on a program parent publish program messages through the existing publish path (C-001), resolve recipients with WP02's one eligibility predicate, gate every delivery operation (inbox, delivery view, ack fresh and replayed) on current program access, exclude program deliveries from hosted handover and reconcile, and scope retry keys per sender per program with a replay recheck. Prove atomicity with one forced-rollback test.

**Requirement refs (owned here):** FR-001, FR-002, FR-003, FR-004, FR-007, FR-010 (server side), FR-011, FR-012, FR-015, NFR-001, NFR-003, C-001, SC-003.

## Context

Read first (under `kitty-specs/program-messaging-01M9MAJM/`): `data-model.md` (all of it: program message fields, delivery-operation table, retry reservation, state transitions, atomicity boundary), `contracts/contracts-plan.md` ("Authority order", "Catalogue codes", the `message.send` request row, the vector table rows for `msg-program-send-addressed`, `-room-wide`, `-address-refused`, `-kinds`, `-reply`, `-replay`, `-delivery-view`, `-access`, `-isolation`, `-inbox`, slice-4 `ho-program-excluded`), `research.md` R-a, R-d, R-e, R-g, R-h, `plan.md` PD-1, PD-5, PD-6, PD-7, PD-11, PD-12, PD-16, PD-17, PD-18.

WP01 wrote the vectors and the text; WP02 built `eligible()`, `access()`, `programOf()`, the `Programs` port and `Members.LiveInProject` in `internal/messaging/program_access.go` / `api.go`. Use them; do not re-implement them. If you need to change their behaviour, stop and report to the lead (those files are WP02's).

Grounding (base `98388b5`; confirm lines before editing):
- `internal/messaging/messages.go:31` `addressShape` (`s-…` or `role:…`); `:50-54` `messageStoreShape` (`conversation` slug, `to` array of `addressShape`); `:59-62` `sendKinds` and `sendShape` (`to` unique, 1..32, required; `session`, `project` required); `:110-120` `messageOps()` (op registrations: `message.send`, `message.reply`, `message.ack`, ...); `:146-188` `publish` (stores `Conversation: m.Project`; keeps the first occurrence of each recipient; one delivery and inbox entry each); `:225-238` `sendWarnings`; `:240-285` `send`; `:287-327` `resolveRecipients`; `:329-361` `reply`; `:376-400` `publishDiscussion` (intent digest, publish, projection).
- `internal/messaging/deliveries.go:80` `DeliveryRef.Project = m.Conversation`; `:111-158` `delivery` (historical sender/recipient admitted before any project test; roster branch compares `caller.Project == m.Conversation`; `:157` puts `m.Conversation` into `Scope.Project`, whose envelope schema is a slug).
- `internal/messaging/read.go:29-85` inbox scan (`messaging/inbox` for the caller; items `{delivery, message}`).
- `internal/messaging/ack.go:22-79` ack (uses `recipientDelivery`, `handover.go:40`); no `Replay` hook today.
- `internal/messaging/handover.go:28-33` op registrations; `:48-58` `handoverDelivery` (claim, claim replay and confirm all pass here); `:60-71` `claimDelivery` / `replayHandoverClaim`.
- `internal/messaging/handover_reconcile.go:16-30` `reconcileParty` (called by `reconcile.go:36-46` `reconcileDelivery` for both `reconcile` and `replayReconcile`).
- `internal/api/retry.go:75-90` default scope `["session", id]` unless `op.Scope` is set; `:93-125` replay: grant and project standing for `message.send`/`message.reply` first, then `op.Replay`.
- `internal/contract/intent.go:28-73` `to` is a sorted intent set (vector `msg-reorder`).
- `internal/contract/shapetest` (`AssertMatches`, `shapetest.go:115-160`): checks **validity agreement** between the Go decoder (including an object `Check`) and the schema over every vector instance and its mutations. Your `Check` and the schema's `if/then/else` must accept and refuse the same bodies.

## Standing rules (binding)

- Never commit on the `kitty/mission-*` branch; commit only in this WP's lane worktree. Run no Spec Kitty command yourself (the driver moves the task).
- No live host changes; only isolated roots (C-003). Never touch the Python bus, a live Go root, `~/.codex`, or any bearer, token or state file. Never print the process environment.
- No bare `#N` issue references (use PD-n, R-x, D83, vector ids, or `kentonium3/agent-bus#N`).
- Staging rule (PD-15): the request schema and `sendShape` change in one commit; the store schema, `messageStoreShape` and the `frozen.go` `messaging/messages` override in one commit.
- Caps: the `messaging` row (2,351/2,421 at base) will need raising; raise by the **measured** delta, reason in the comment, same commit.
- Every test names the risk it guards; one owning test per behaviour. The vectors own routing, grammar, eligibility, authority, replay and isolation; Go tests here own only NFR-003 (rollback). The expired-but-unswept holder is owned by WP02's `program_access_test.go` row alone (plan r4, analyze r1 C3); add no test for it here.
- No retry key, intent digest, bearer or nonce in any projection or refusal (NFR-002).
- `gofmt -l .` must print nothing before every push.

## Lean posture

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

**Amendments in force:**
- Tightened: Codex reviews run one effort level lower (Kent, 2026-12-01).
- Tightened: size caps in `internal/buildgate` are soft; a cap is raised only by the measured delta, with the reason, in the same commit (Kent, 2026-12-01).
- Tightened: the design spike sizes for the thin slice and its seams; anything speculative goes in the roadmap-fit list.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

## Sanctioned out-of-map edits

| File (owner) | Exact limited change | Rationale |
|---|---|---|
| `internal/storage/migrate/frozen.go` (WP02) | The `messaging/messages` format-3 override only: `conversation` gets the `message_conversation` pattern, `to.items` the `message_to_entry` pattern | `TestFrozenFormat3MatchesLiveFamilies` (`internal/storage/migrate/families_test.go:21`) needs it in the commit that widens the live shape |
| `internal/buildgate/gates_test.go` (WP02) | The `messaging` row only | Cap raised by measured delta in the introducing commit |

No other cross-WP edit. In particular `internal/messaging/reconcile.go`, `program_access.go`, `api.go` and `internal/api/retry.go` are not yours.

## Authority and security rules that apply

Writes (`message.send` with `program`, `message.reply` on a program parent), fresh or replayed, in this exact order (contracts plan "Authority order", PD-17):
1. effective grant `send`/`respond` → `forbidden` (the pipeline, already first, also before a saved receipt);
2. project standing → `acknowledgement_required` (existing `requireStanding`, and `retry.go:94-106` on replay);
3. program exists → `not_found`; 4. caller's project in P and role admitted → `not_member`; 5. program acknowledgement current → `acknowledgement_required` with the inspect command (WP02's `access`);
6. entries resolve (refusals below); nothing is written on any refusal (FR-004, NFR-003).

Program-mode entry refusals (in index order, pointer `/to/<i>`): malformed, `program:x`, `<project>:<role>` with a role other than `lead`/`worker`, `[]`, >32 → `request_invalid {pointer, reason: format}`; `role:x` → `request_invalid {pointer, reason: qualified_role_required}`; self → `request_invalid {pointer, reason: self_address}`; session not eligible → `recipient_unknown {pointer}`; `<project>:<lead|worker>` whose project is outside P, role filtered, or role absent from that project's policy (`Policy.Role`) → `recipient_unknown {pointer}`; no eligible holder apart from the sender → `role_vacant {pointer}`. Work kind `request` → `request_invalid {pointer: /kind, reason: kind_not_allowed, valid_kinds: [question, blocker, note, proposal, decision]}` with command `agent-bus work assign`.

Project-mode (unchanged except): `program:<id>` → `request_invalid {pointer, reason: program_address}` with command `agent-bus message send --program <id>` (FR-015); any other `<a>:<b>` → `request_invalid {pointer, reason: format}` (byte-identical to today); literal repeat → `request_invalid {pointer, reason: duplicate_item}` at the second occurrence.

Delivery operations on a program delivery (data-model table): inbox item only while `eligible(recipient, P)`; `message.delivery` for a session caller only if sender or recipient **and** currently eligible, else `not_found` (operator keeps header and all rows); `message.ack` fresh or replayed: each program delivery's recipient must be eligible, else `not_found`, nothing changes, no saved effects released; hosted claim, its replay, confirm, and `message.reconcile` → `not_found` for every caller.

## Subtasks

### Subtask T016: Address grammar - request schema and the mode `Check`

**Purpose**: Let a program send carry cross-project entries while project sends keep their exact refusals (R-d).

**Steps**:
1. `docs/design/slice-1-contracts/schemas/http/message.send.request.schema.json`, exactly per the contracts plan: optional `program` (`$ref program_id`); `to` items → `$ref message_to_entry`, `uniqueItems` removed, `minItems 1`/`maxItems 32` kept; `to` removed from `required`; `if {not: {required: [program]}} then {required: [to], properties: {to: {items: {$ref: address}, uniqueItems: true}}} else {properties: {to: {items: {$ref: program_to_entry}}}}` (`program_to_entry` is WP01's `$def`; `program_address` is only a refusal reason).
2. `internal/messaging/messages.go`: add `messageToEntryShape` (the union pattern) and use it for `sendShape.to` items, without array `Unique`; make `to` optional; add optional `program` (program id pattern `^[a-z0-9][a-z0-9-]{0,63}$`). Add an object `Check` on `sendShape` that applies the mode rules in index order (precedent: `work.go:22`; `Check` runs after member validation, `internal/contract/shape.go:131-133`):
   - project mode (no `program`): `to` required; each entry must be `s-…` or `role:…`; `program:<id>` → `program_address` with the command; other `<a>:<b>` → `format`; literal repeat → `duplicate_item` at the second index.
   - program mode: entries `s-…` or `<project>:lead|worker`; `role:x` → `qualified_role_required`; `program:x` and any other role → `format`; repeats accepted.
   Return refusals with `WithData({"pointer": "/to/<i>", "reason": ...})` and, for `program_address`, `WithCommand("agent-bus message send --program <id>")`.
3. Keep `TestSendAndReplyShapes` (`messages_test.go:417`) green: it is the validity-agreement owner between `sendShape` and the schema over every vector body. If it disagrees, fix the `Check` or the schema, never the test helper.

**Files**: schema (+~25), `messages.go` (+~50).

**Validation**: `go test ./internal/messaging -run 'TestSendAndReplyShapes|TestSendRefusals'`. Existing project vectors (`msg-recipient-project-scope`, `msg-reorder`, `msg-delivery-other-project`) must stay byte-identical (NFR-006).

**Edge cases (known limitations, no defence)**: a project literally named `role` or `program` cannot be role-addressed in program mode; in project mode a body with a duplicate and a later malformed member now reports the malformed member first.

### Subtask T017: The program send path, snapshot and store widening

**Purpose**: Publish one program message with one delivery per resolved eligible recipient, in one transaction (FR-001..FR-004, NFR-003).

**Steps**:
1. Extend `sendRequest` with `Program string`. In `send` (`:240`), after the existing membership check and `requireStanding` (`:249-253`), branch on `request.Program != ""`:
   - call WP02's `access(c, program, write)`; return its refusal unchanged;
   - kinds: `question`, `blocker`, `note`, `proposal`, `decision`; `blocked` → `blocker`, `progress` → `note`; anything else → `kind_not_allowed` with `valid_kinds` = the five program kinds; command `agent-bus work assign` for `request`, `agent-bus message reply` for `reply`/`response`;
   - extend `sendWarnings` so a program `progress` also yields `kind_synonym` (the project path keeps warning only for `blocked`);
   - resolve entries left to right with a new `resolveProgramRecipients`: session entry → self check, then `eligible`; `<project>:<role>` → project in P, role admitted by the filter, `Policy.Role(tx, project, role)` known, then `Members.LiveInRole(project, role)` filtered by `eligible` and `!= caller`, sorted by session id, none → `role_vacant {pointer}`;
   - **absent** `to` (no member in the body) → program-wide snapshot (an explicit `to: []` never reaches here: `minItems 1` refuses it as `request_invalid {pointer: /to, reason: format}`, as the contracts plan's catalogue says; analyze r1 I2): for each project in P, `Members.LiveInProject`, filter by `eligible` and `!= caller`, then sort by session id; an empty snapshot still publishes (history only; known limitation);
   - publish via `publishDiscussion(c, "message.send", core.NewMessage{Project: "program:" + P, Kind: kind, Sender: sessionSender(caller), To: <entries as sent; [] when the member was absent>, Recipients: <resolved>, Subject, Body})`. `publish` already dedups recipients keeping the first occurrence. Store `to` as `[]`, never null.
2. Project path: unchanged behaviour.
3. Store widening: `messageStoreShape` `conversation` → message-conversation pattern `^([a-z][a-z0-9-]{0,47}|program:[a-z0-9][a-z0-9-]{0,63})$`; `to` items → the union pattern. Same commit: `docs/design/slice-1-contracts/schemas/store/messaging-messages.schema.json` (`conversation` → `$ref message_conversation`, `to.items` → `$ref message_to_entry`) and the sanctioned `frozen.go` override. `TestStoreShapes` (`messages_test.go:422`) and the frozen-family test must pass.
4. Check every other reader of `messageRecord.Conversation` and `DeliveryRef.Project` (`git grep -n "Conversation\|\.Project" internal/messaging`): a `program:` value must never reach a project equality that could succeed, a `Scope.Project`, or a project-scoped rule. Program messages are never `request` or `alert`, so obligations, stall and not-begun rules never see them; confirm and note it.

**Files**: `messages.go` (+~120), store schema (+~4), `frozen.go` (sanctioned, +~4).

**Validation**: `go test ./internal/messaging ./internal/storage/...`; vectors `msg-program-three-projects` (send half), `-send-addressed`, `-room-wide`, `-address-refused`, `-kinds` on the binary (T022).

### Subtask T018: Program reply rule

**Purpose**: Any eligible member replies to a program message; the reply goes to the author in the same program (FR-007, PD-6, an M5 exception recorded in D83).

**Steps**:
1. In `reply` (`:329`), after `requireStanding` and loading the parent: if the parent's conversation is `program:P` (`programOf`), take the program branch **before** the project rule `slices.Contains(target.Recipients, caller)` (which must stay for project parents):
   - caller without current access to P → `reply_target_invalid` (data `null`) on a **fresh** call (contracts plan: "parent in a program the caller cannot access"); the replay recheck in T019 returns the live access refusal instead;
   - parent `alert` or `instruction_changed`, parent sent by the caller, parent with no session sender, or author not `eligible` → `reply_target_invalid`;
   - publish with `Project: target.Conversation`, `Kind: "reply"`, `To` and `Recipients` = `[author]`, `ReplyTo: &request.ReplyTo`.
2. A project parent keeps today's rule exactly (`msg-reply-work` stays green). An unknown parent stays `reply_target_invalid`.
3. No obligation is created or discharged (program messages are never `request`).

**Files**: `messages.go` (+~30).

**Validation**: vectors `msg-program-reply`, `msg-program-three-projects` (reply half).

### Subtask T019: Retry scope and replay recheck for send and reply

**Purpose**: Keys are scoped per sender per program, and a saved receipt never bypasses revocation (FR-011, PD-7, PD-18).

**Steps**:
1. In `messageOps()` (`:110-120`), set on `message.send`: `Scope: s.sendRetryScope` → `["session", sid, "program", P]` when the body has `program`, else `["session", sid]` (the default, `retry.go:80-81`).
2. On `message.reply`: `Scope: s.replyRetryScope` → load the parent by `reply_to` in `c.Tx`; if its conversation is `program:P` return `["session", sid, "program", P]`, else (or unknown parent) the default. The persisted parent decides, never the client.
3. On both: `Replay: s.replayDiscussion` → read the saved message's conversation from `saved.Data` (handle both `map[string]any` and `json.RawMessage`, as `replayReconcile` does at `handover_reconcile.go:85-88`); if it is `program:P`, run `access(c, P, write)` and return its refusal (for example `not_member` after the sender's project left P); else return `saved`.
4. The intent digest is unchanged (`IntentSHA256(op, body)`), so a changed body under the same key is `retry_key_reused` via `retry.go:68-70`; a reordered `to` already replays.

**Files**: `messages.go` (+~50).

**Validation**: vector `msg-program-replay` (same key replays the original id and deliveries after roster churn; changed body `retry_key_reused`; same key independent in Q; replies to parents in P and Q independent; both replay as `not_member` after the project leaves P).

### Subtask T020: Inbox, delivery view and ack gates (fresh and replayed), and the scope fix

**Purpose**: A historical party never reads, consumes or replays a program delivery without current access (NFR-001, PD-3, PD-18).

**Steps**:
1. `read.go` inbox scan (`:42-73`): for an item whose message conversation is `program:P`, skip it unless `eligible(caller, P, c.Now)`; cache the verdict per program for this snapshot (a held read reruns the handler, `internal/api/longpoll.go:29-66`, so the check is per snapshot). Hidden items stay `pending`.
2. `deliveries.go` `delivery` (`:111`): for a program message, a session caller must be the sender or a recipient **and** currently eligible for P, else `not_found`; the roster branch must not apply (it already fails closed; make it explicit). The operator keeps the header view with all rows. **Scope fix** (`:157`): never put a `program:` conversation into `Scope.Project`; for a program message use the caller's session scope (`{Project: caller.Project, Session: id}`) for a session and `&contract.Scope{}` for the operator.
3. `ack.go` (`:31-45`): for each requested delivery whose message is a program message, refuse the whole batch with `not_found` and change nothing unless the recipient (the caller) is currently eligible.
4. Add `Replay: s.replayAck` to `message.ack` in `messageOps()`: decode `deliveries` from `c.Body`; for every program delivery in the batch, if the caller is not currently eligible → `not_found` (no saved effects released); else return `saved`.

**Files**: `read.go` (+~20), `deliveries.go` (+~20), `ack.go` (+~30), `messages.go` (registration).

**Validation**: vectors `msg-program-inbox`, `msg-program-delivery-view`, `msg-program-isolation`; existing `msg-held-read`, `msg-delivery-other-project` stay green.

### Subtask T021: Exclude program deliveries from hosted handover and reconcile

**Purpose**: No party evidence ever exists for a program delivery (PD-11).

**Steps**:
1. `handover.go` `handoverDelivery` (`:48-58`): after the delivery is loaded for the recipient, load its message; if the conversation is `program:` → `not_found`. This covers the claim, its replay (`replayHandoverClaim` → `claimDelivery` → `handoverDelivery`) and the confirm. Do **not** put the check in `recipientDelivery` (ack and work use it).
2. `handover_reconcile.go` `reconcileParty` (`:16`): first statement after loading the message (move the load before the recipient short-circuit): a `program:` delivery → `not_found` for every caller. `reconcile.go` calls it for both `reconcile` and `replayReconcile`, so both are covered without touching `reconcile.go`.
3. The attach poller's skip is WP05's.

**Files**: `handover.go` (+~10), `handover_reconcile.go` (+~8).

**Validation**: slice-4 vector `ho-program-excluded` (positive control: the project delivery's claim succeeds); `msg-program-isolation` (reconcile `not_found`); existing `ho-*` vectors stay green.

### Subtask T022: Forced-rollback test, caps and the early real-binary run

**Purpose**: Own NFR-003 and prove this WP's vectors on the real binary before WP04 joins.

**Steps**:
1. New `internal/api/program_rollback_test.go` (untagged), `TestProgramSendRollback` (risk: a failure after the handler wrote leaves a partial program message or orphan deliveries). Use the `renew_test.go:310-345` technique: build the real app with the api test helpers (`helpers_test.go`, `seededGate`/`wire` patterns), seed a program over two projects with at least two eligible recipients, wrap the real `message.send` op's `Handle` so it runs the real handler and then returns an error. Assert in a `store.View`: no `messaging/messages` row for the program, no `message_ids` entry, no delivery, no inbox entry, and no reservation under `["session", sid, "program", P]` with the key. Then restore the real handler and send again with the **same key**: it succeeds with the expected recipients.
2. Measure and raise the `messaging` cap (sanctioned row) by the measured delta.
3. Run the commands below. Required green **now**: `msg-program-send-addressed`, `msg-program-room-wide`, `msg-program-kinds`, `msg-program-reply`, `msg-program-replay`, `msg-program-delivery-view`, `msg-program-inbox` (slice-1) and `ho-program-excluded` (slice-4), plus every vector green before this WP. Other new-vector failures (`-three-projects`, `-history`, `-listen`, `-held-revoked`, `-access`, `-role-filter`, `-isolation`, `-address-refused` steps that use `program.read`) are expected until WP04.

## Verification (literal commands)

```sh
export PATH=$HOME/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
gofmt -l .                                                         # must print nothing
go test ./internal/messaging ./internal/storage/... ./internal/governance ./internal/membership
go test ./internal/api -run 'TestProgramSendRollback|TestTransportTable|TestLongPoll'
go test ./internal/contracttest/...
go test ./internal/buildgate                                       # messaging cap: measured delta, reason, same commit
# real binary, isolated temporary roots only (C-003)
PMBIN=$HOME/agent-notes/agent-bus-go-p5/pm-bin/WP03; mkdir -p -m 0700 "$PMBIN"
go build -tags contractclock -o "$PMBIN/agent-bus" ./cmd/agent-bus
rm -rf "$PMBIN/format2-src"; mkdir -m 0700 "$PMBIN/format2-src"
git archive 7e40c52ca0e811e298ecc13864478b6ed42851e0 | tar -x -C "$PMBIN/format2-src"
(cd "$PMBIN/format2-src" && go build -o "$PMBIN/agent-bus-format2" ./cmd/agent-bus)
go run ./internal/buildgate/vectorgate --logical-time --bin "$PMBIN/agent-bus" --secondary-bin "$PMBIN/agent-bus-format2" \
  --select all-ci --require-zero-gaps docs/design/slice-1-contracts 2>&1 | tee "$PMBIN/slice1.txt"
go run ./internal/buildgate/vectorgate --logical-time --bin "$PMBIN/agent-bus" --secondary-bin "$PMBIN/agent-bus-format2" \
  --select all-ci --require-zero-gaps --require-zero-exclusions docs/design/slice-4-contracts 2>&1 | tee "$PMBIN/slice4.txt"
for id in msg-program-send-addressed msg-program-room-wide msg-program-kinds msg-program-reply msg-program-replay msg-program-delivery-view msg-program-inbox; do
  awk -v id="$id" '/^passed \(/{g="passed"} /^harness gaps \(/{g="gap"} /^product failures \(/{g="failed"} /^declared OS exclusions \(/{g="excluded"} $1==id && g!=""{print id": "g}' "$PMBIN/slice1.txt"
done
awk -v id=ho-program-excluded '/^passed \(/{g="passed"} /^harness gaps \(/{g="gap"} /^product failures \(/{g="failed"} /^declared OS exclusions \(/{g="excluded"} $1==id && g!=""{print id": "g}' "$PMBIN/slice4.txt"
go test ./...                                                      # untagged, once before marking done
```

Every listed id must print `passed`. The gate exit status is expected non-zero until WP04 (other new vectors); verify that no vector that passed on the WP02 commit now fails. The slice-4 gate needs the slice-4 hosted fixtures' environment exactly as CI sets it (`.github/workflows/ci.yml:395-405`); if a hosted vector reports a harness gap locally for a reason unrelated to this WP, note it and compare with a run on the WP02 commit.

## Definition of Done

- T016-T022 recorded done (`spec-kitty agent tasks mark-status`, by the driver).
- Program send/reply publish through the existing path with `conversation = program:<P>`; project behaviour byte-identical on the frozen vectors.
- Authority order, entry refusals and kinds exactly as above; whole-list refusal publishes nothing.
- Inbox, delivery view and ack (fresh and replay) gated; scope fix at `deliveries.go:157`; handover claim/replay/confirm and reconcile return `not_found` for program deliveries.
- Retry scope per sender per program for send and reply, with replay recheck.
- `TestProgramSendRollback` green; the seven slice-1 vectors and `ho-program-excluded` green on the real binary; messaging cap raised by measured delta; untagged suite green; `gofmt -l .` empty.

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| likely | A reused path projects `program:` as a project (envelope scope at `deliveries.go:157`) | T020 scope fix; T017 step 4 audit; `msg-program-isolation` |
| likely | A historical party reads, consumes or replays after revocation | T020 gates and ack replay hook, T019 replay recheck, T021 exclusion |
| likely | Messaging cap exceeded | Measured delta, same commit |
| plausible | `Check` and schema disagree on some mutation (`TestSendAndReplyShapes`) | Align both; never weaken the helper |
| plausible | Snapshot includes an expired-but-unswept holder | Only `eligible()` decides; `LiveIn*` supply candidates; WP02's unit row owns the clause |

## Reviewer Guidance

- `git grep -n "Conversation" internal/messaging`: no `program:` value reaches a project equality, a `Scope.Project`, or an obligation path.
- One `eligible()` used by explicit entries, role expansion, snapshot, reply author and inbox/ack/delivery gates.
- Grant-first order preserved; qualified roles `lead`/`worker` only; `role:x` in program mode gives `qualified_role_required`.
- `Scope` and `Replay` hooks on both `message.send` and `message.reply`; the reply scope comes from the stored parent; `Replay` on `message.ack`.
- `not_found` on hosted claim, its replay, confirm and reconcile for program deliveries, without changing `recipientDelivery`.
- The rollback test exercises the **real** handler with several recipients and checks every family plus the program-scoped reservation.
- Only an absent `to` is program-wide; `to: []` stays a format refusal.
- No expired-lease Go test here (single owner: WP02).
- **Reviewer:** Claude Opus (top Claude tier, other vendor than the gpt-6.2-sol implementer: the charter's "author's tier or higher"; mission owner ruling 2026-12-12). Paste the lean posture block above verbatim into the review prompt; two review rounds per checkpoint, one for test-only or tooling fixes.

## Implementation command

```bash
spec-kitty agent action implement WP03 --agent codex --mission program-messaging-01M9MAJM
```

## Branch Strategy

Planning base and final merge target: `feat/program-messaging`. Execution worktrees are allocated per computed lane from `lanes.json`; this WP is plan lane A, day 3, after WP02 (computed `lane-c` in `lanes.json`). Never commit on `kitty/mission-*`; commit only in this WP's lane worktree.
