# Implementation Plan: Program messaging parity

**Branch**: `kitty/mission-program-messaging-01M9MAJM` → `feat/program-messaging` → PR into `main` | **Date**: 2026-12-12 | **Spec**: `kitty-specs/program-messaging-01M9MAJM/spec.md` (`f8f4eff`, approved)
**Input**:
- the spec, worker B's design brief, and the lead rulings Q1, reply, wake and retry scope;
- lead context, 2026-12-12: drain-and-start-fresh cutover, so there is no Python import or forwarding adapter, and NFR-005 is a Go-to-Go reopen only;
- merge target before 2026-12-18;
- the independent Codex post-plan reviews (round 1 NO-GO, 15 findings; round 2 NO-GO, items 2, 5, 7, 8, 10, 11, 13, 14 and findings 16-26; dispositions in `research.md`), the lead rulings of 2026-12-12 05:28Z on PD-2, PD-3 and PD-9, and the mission owner's rulings on PD-14, PD-16 and file ownership (revision 3 of 2026-12-12).

Design draft: Claude Opus 5.5 (read-only), grounding in `research.md`. Implementation: Codex (sol), reviews: Claude (Sonnet, per the 2026-12-03 routing), so implementer and reviewer are always different models. Every reviewer, test-author and implementer prompt carries the lean posture block below, verbatim.

## Summary

Program members of different projects can send, read, listen, reply, be woken and recover uncertain sends on the Go bus, reusing the project machinery (C-001):
- **Writes** stay on `message send` (new `--program P`, `--to` optional for a program-wide send) and `message reply` (the persisted parent picks the scope).
- **History** is a new read `program.read` (`--after`, `--limit`, `--wait`).
- **Storage:** a program message is an ordinary message whose `conversation` is `program:<id>`. Every existing project check therefore fails closed, even when a program id equals a project id.
- **Authority:** one eligibility predicate (lease-aware) decides every recipient and every program read. Program deliveries go into the existing inbox (PD-3, ruled); the inbox, the delivery view and ack release them only while the party currently has program access; hosted handover and reconcile exclude them.
- **Wake and reply:** the poller emits one program event with `decision_id = program:<P>:<m>`; `reply_to_bus` on the same attach MCP server replies to the author once the event was written.
- **Role filter:** `program.configure` gains an optional per-project `role_filter`. Leads-only is one entry per project. A digest change sends a content-free `instruction_changed` notice to still-admitted holders.
- **Store:** no format step; format-3 records are widened in place (D51, D66 and D77 precedent).

## Decisions

| # | Decision | Status |
|---|---|---|
| PD-1 | `conversation = "program:<id>"` namespace (research R-a) | proposed |
| PD-2 | Writes on `message.*` (send and reply), history on new `program.read`; no `program send/reply`; one table per M5 (R-b) | **ruled** (lead, 2026-12-12 05:28Z: no objection) |
| PD-3 | Program deliveries live in the recipient's own inbox, gated per item by current program access (R-h). NFR-001's "project read" means project conversation, delivery and reconcile views. Added vectors: a recipient that loses access (project removed, role filtered, stale acknowledgement) no longer sees or is woken by the item; another member of the recipient's project never sees it in any view (`msg-program-inbox`, `msg-program-isolation`, `wake-program-event`) | **ruled** (lead, 2026-12-12 05:28Z: approved) |
| PD-4 | `role_filter [{project, roles}]`, digest `omitempty` (R-c) | proposed |
| PD-5 | Role expansion skips ineligible holders, and `role_vacant` if none remain; an explicit ineligible session is refused (R-d; deviates from Python) | proposed |
| PD-6 | Any eligible member may reply manually, and the reply goes to the author, who must still be eligible (lead "reply parity"; an M5 exception recorded in D83) | ruled |
| PD-7 | Retry scope `[session, sid, program, P]` for program send **and** for a reply whose persisted parent is in P, with a `Replay` access recheck on both (R-g) | ruled (scope) |
| PD-8 | No catalogue codes added. `acknowledgement_required` keeps "before this write" on reads | proposed |
| PD-9 | FR-016: committed `docs/agents/program-messaging.md` plus a test that every command in it parses with the CLI grammar. Go skill packaging is a cutover item the lead tracks in the cutover brief; repository-only delivery is accepted for this mission | **ruled** (lead, 2026-12-12 05:28Z: approved) |
| PD-10 | Wake owned by the `wake-program-event` vector (exact notification sequence, which also owns framing and secret exclusion); `reply_to_bus` owned by `TestReplyToBus`, because the harness cannot drive tool calls (SC-002 wording) | proposed |
| PD-11 | Program deliveries are **excluded** from hosted handover (claim, replay, confirm) and reconcile: `not_found` for every caller. Chosen over gating four handlers: program wake runs on the attach channel, hosted dispatch has no program use, and no party evidence can then exist (R-h) | proposed (Codex finding 2 allowed either) |
| PD-12 | One eligibility predicate, lease-deadline aware, for explicit targets, role expansion, snapshot, reply author and read access; expansion sorted by session id, first occurrence wins (R-e) | proposed |
| PD-13 | Stale program acknowledgement: content-free `instruction_changed` notice to still-admitted holders on a digest change, reusing the project publish path; chosen over a scope note because it keeps Python parity for about +25 lines and no new schema (R-l) | proposed |
| PD-14 | NFR-005 is owned by a one-time recorded baseline upgrade run (the `98388b5` binary is immutable), not a gated vector; `st-program-widened-reopen` dropped; the recovery input is a `controller snapshot` taken with the baseline (R-k) | **ruled** (worker B, mission owner, 2026-12-12) |
| PD-15 | Schema edits mirrored by Go tests land with their Go change (staging rule, contracts plan); no red intermediate | proposed |
| PD-16 | Qualified role addresses are `<project>:lead` and `<project>:worker` only (FR-002, Python parity); other roles are `request_invalid` format | **ruled** (mission owner, 2026-12-12) |
| PD-17 | Program write authority keeps the frozen grant-first order; reads and writes require current project **and** program acknowledgements | **ruled** (mission owner, 2026-12-12; security folds from Codex r2) |
| PD-18 | Replays of `message.ack` and `governance.acknowledge` recheck program access (replay hooks) | **ruled** (mission owner, 2026-12-12; security folds from Codex r2) |

## Technical Context

**Language/Version**: Go 1.27.4 (`GOTOOLCHAIN=local GOPROXY=off GOWORK=off`)
**Primary Dependencies**: standard library; bbolt via `internal/storage` (existing). No new modules.
**Storage**: store format 3, widened in place (`messaging/messages`, `governance/programs`). No new family and no migration step.
**Testing**:
- package tests;
- the slice-1, slice-4a and slice-5 vectorgates on the real binary (`go run ./internal/buildgate/vectorgate --bin … --secondary-bin … --select all-ci --require-zero-gaps <pkg>`);
- the gates in `internal/contracttest/gates` (`TestFreezeRows`, `TestSlice4bContractPins`, frozen IDs, active IDs);
- `internal/buildgate` size gates;
- one untagged `go test ./...` before calling a WP verified.

**Target Platform**: linux and darwin servers and CLI. Windows builds compile. Windows and Codex managed wake are out of scope (C-004).
**Project Type**: single Go module `github.com/kentonium3/agent-bus`
**Performance Goals**: a program listen returns within wait + 1 s, capped at 60 s (NFR-004), using the existing long poll; the CLI socket deadline is extended for `program.read` as for `message.read`.
**Constraints**: C-001 to C-005; contracts first; no live host changes; lean-delivery@1.
**Scale/Scope**:
- 16 FRs and 6 NFRs;
- 17 new vectors (15 slice-1, 1 slice-4, 1 wake) and 1 amended (`identity-lockout-all-routes`), 2 new Go owning tests, 2 extended Go tests, 1 recorded upgrade run;
- product about +520 to +760 lines: messaging +300 to +400, wake +130 to +180, governance +40 to +60, membership +20 to +35, storage +10, cli +20 to +35, api +5; harness (`internal/contracttest/run`) +40 to +70.

## Charter Check

- **P1 Deterministic core:** pass. Resolution, snapshot, eligibility, access and the reply target are server decisions. Agents choose kind, text and recipients.
- **P2 Contracts first:** pass. WP01 lands surfaces, D83-D86, fixture and vectors before product code; schema edits that Go tests mirror land with that Go change (PD-15).
- **P3 One writer:** pass. Governance writes programs, membership writes acknowledgements, messaging writes messages and deliveries and decides release by reading the other two through interfaces. Governance asks messaging to publish the notice through the existing `Notifier`.
- **P4 Explicit state machines:** pass. The delivery machine is unchanged; program deliveries never leave `not_handed`. Access is a derived predicate, and transitions are listed in `data-model.md`.
- **P5 Idempotent:** pass. Keys are scoped per sender per program for send and reply, the replay is rechecked, and `reply_to_bus` uses a deterministic key.
- **P6 Honest results:** pass with a note. Codes are catalogued and refusals name the next step; the "before this write" text on read refusals is a known wording limit (PD-8).
- **P7 Nothing hidden:** pass. The sender's delivery view (while it has access), program status and history are readable; the operator keeps its header view.
- **P8 Deep modules:** pass. One publish path and one inbox, with one new read op.
- **P9 API first:** pass. `reply_to_bus` routes through the CLI and HTTP path.
- **P10 Seams:** pass. A new `Programs` port in messaging, with no speculative adapters.
- **P11 Least privilege:** pass. Release, ack and the delivery view require current access; outputs are closed projections with no keys.
- **P15 Fix forward:** pass. An explicit in-place widening with an upgrade note; restore of a pre-write snapshot is the downgrade path.
- **P16 Deletion:** n/a. No transitional code.
- **Review rule:** pass. Codex implements and Claude reviews.
- **Lean rule:** pass. One owner per behaviour; no format step, index family or new codes.

## Architecture

```mermaid
flowchart LR
  CLI["agent-bus message send --program / program read / message reply"] --> API[api pipeline: retry scope, replay hook, long poll]
  API --> MSG[messaging: grammar check, eligible(), publish, program.read, delivery-op gates]
  MSG -->|Programs port| GOV[governance: program + role_filter + stale notice]
  MSG -->|Members / Standing| MEM[membership: sessions, program acks]
  GOV -->|Notifier| MSG
  MSG --> STORE[(messages · deliveries · inbox · retry_keys)]
  WAKE[attach poller + reply_to_bus] -->|message.read / message.reply| API
```

## Implementation Concern Map

| IC | Concern | FR/NFR | WP |
|---|---|---|---|
| IC-01 | Contracts text, schemas without Go mirrors, vectors and fixtures | all (C-002) | WP01 |
| IC-02 | Role filter, eligibility, access port, program stale notice, governance-ack replay, governance store widening | FR-013, FR-014, NFR-005 | WP02 |
| IC-03 | Program send and reply, grammar check, inbox gate, delivery-operation gates (ack replay included), handover and reconcile exclusion, retry scope and replay, messaging store widening, rollback test | FR-001-4, 7, 11, 12, 15, NFR-001, 003 | WP03 |
| IC-04 | History and listen; route; CLI; harness hold | FR-005, FR-006, NFR-004 | WP04 |
| IC-05 | Wake event, handover skip and `reply_to_bus` | FR-008-10, NFR-002 | WP05 |
| IC-06 | Agent instructions, upgrade run, known limits, audit | FR-016, NFR-005, SC-001 evidence | WP06 |

## Test budget (posture rule 3)

**Layers:**
- black-box HTTP vectors on the real binary own routing, grammar, eligibility, authority, history, replay and isolation; `ho-program-excluded` (slice-4) owns the hosted handover exclusion;
- one fake-provider vector owns the wake event (exact sequence after enrollment, framing, secret exclusion, revoked-never-presented, stale notice wake);
- `internal/wake` `TestReplyToBus` owns `reply_to_bus`;
- `internal/api` `TestProgramSendRollback` owns NFR-003 (one forced rollback of a real multi-recipient program send);
- NFR-004: the existing `internal/api` `TestLongPollDeadlineWithEmptyResult` owns the server's wait-plus-one-second bound on the shared long poll; the extended `internal/cli` `TestLongPollDeadline` owns the CLI socket headroom; `msg-program-listen` owns release behaviour;
- a CLI grammar test owns FR-016 and the program notice commands;
- a one-time recorded baseline upgrade run owns NFR-005 (PD-14, ruled).

**Must-cover security cases.** Each is in a named vector or test with a positive control on the same fixture:

| Case | Owner | Positive control |
|---|---|---|
| Non-member (project outside the program): send, read refused; explicit target refused; no content | `msg-program-access` | `lead` reads only `P:` content of P |
| Other program: a Q member cannot read P | `msg-program-access` | the Q member reads only `Q:` content of Q |
| Only project standing stale (program ack current): read withheld | `msg-program-access` | a reader in a second project reads the same `P:` content; the re-acknowledged reader then reads it |
| Role filter narrowed: an admitted worker with a pending delivery loses read, send, inspect, status, acknowledge (fresh and replayed), inbox and ack; gets no notice | `msg-program-role-filter` | the lead follows the notice's inspection, re-acknowledges and is admitted |
| Expired-but-unswept holder excluded from every recipient path | `msg-program-room-wide` | an eligible holder of the same role receives |
| Over-broad qualified role (`<project>:reviewer`) after a valid prefix: whole list refused | `msg-program-address-refused` | the valid target alone then succeeds |
| Revoked sender and recipient lose the delivery view | `msg-program-delivery-view` | both succeed on the same message id before revocation; operator header view unchanged |
| Revoked recipient (removed project, filtered role, stale ack) loses inbox, fresh ack and ack replay; deliveries stay pending | `msg-program-inbox` | the addressee's first delivery is visible and acked; sender sees pending |
| Hosted handover never claims a program delivery | `ho-program-excluded` (slice-4) | the project delivery's claim succeeds |
| Revoked recipient with a pending, never-presented program message is not woken | `wake-program-event` | after access returns, exactly one event for it |
| Another member of the recipient's project never sees it (delivery, read, reconcile, project views; id collision) | `msg-program-isolation` | the program recipient sees only program content in `program.read` |
| Revocation during a held read | `msg-program-held-revoked` | a remaining member re-acknowledges and reads the post-revocation message |
| Revocation then replay (send and reply) | `msg-program-replay` | the earlier replays succeed |
| Secret-free output (views, refusals, wake event) | closed exact bodies in every new vector; `wake-program-event` exact sequence (enrollment frame excluded) | — |
| Forged, unregistered or undelivered `reply_to_bus` id | `TestReplyToBus` | an id replies once immediately after successful output |

## Work packages

Two lanes over about 5 days. Codex implements each WP, so each WP prompt is self-contained:
- paste the posture block;
- name the owned files, the sanctioned out-of-map edits, the vectors to turn green, and the caps the WP raises (measured delta, reason, same commit);
- give the exact commands: `gofmt -l`, targeted `go test`, the pin regenerations the WP triggers, one untagged `go test ./...`.

**Ownership.** Every file has exactly one owning WP and the owned-file lists are disjoint. When a WP must touch a file another WP owns, it is listed below as a **sanctioned out-of-map edit** with its rationale; no other cross-WP edit is allowed. Paths under `docs/design/` are abbreviated `s1/` (slice-1-contracts), `s4/`, `s4a/`, `s5/`; `gates/` is `internal/contracttest/gates/`.

| WP | Lane | Scope | Depends | Size |
|---|---|---|---|---|
| WP01 | A, day 1 | **Contracts.** Surfaces (slice-1, slice-4, slice-4a), D83-D86 and the freeze-row pin, the WP01 schema rows of the contracts plan, `program_team` fixture, the 15 slice-1 vectors, `ho-program-excluded`, `wake-program-event` with its fixture, the amended `identity-lockout-all-routes` and any program vector that gains the stale notice, index and count updates, the exact active lists. Vectors validate (`go test ./internal/contracttest/...`) and stay red on the binary. Untagged suite green | — | JSON-heavy; 0 product |
| WP02 | A, day 2 | **Role filter, eligibility, access, notice.** `program.configure role_filter` (request, export and store schemas with their shapes and the `governance/programs` frozen override); inspect, acknowledge and status gates; `governance.acknowledge` program replay recheck; `ProgramView.RoleFilter` through `api/wire.go`; messaging `Programs` port with `eligible()` and `access()`; `membership.LiveInProject` and the acknowledgement read for the notice; the notice in `configureProgram` with the program notice body. Runs the 5 existing program vectors. Caps: governance, membership, messaging | WP01 | +100 to +150 |
| WP03 | A, day 3 | **Send, reply, gates, retry.** R-d grammar `Check` with the `message.send` request schema; send path, snapshot and reply rule; authority order; inbox, delivery-view and ack gates and the `message.ack` replay hook; handover and reconcile exclusion; `deliveries.go` scope fix; send and reply `Scope` and `Replay` hooks; messaging store widening; `TestProgramSendRollback`. **Early real-binary run of its own vectors only:** `msg-program-send-addressed`, `-room-wide`, `-kinds`, `-reply`, `-replay`, `-delivery-view`, `-inbox`, and slice-4 `ho-program-excluded`. Cap: messaging | WP02 | +210 to +270 |
| WP04 | A, day 4 | **History, listen, route, CLI.** `program.read` op, handler and shape test; registration and `TestTransportTable` row; slice-5 enums and the slice-4b pin regeneration; `Bucket.ScanFrom`; CLI `program read`, `message send --program` with `--to` optional, the `program.read` socket deadline and its `TestLongPollDeadline` case; harness hold and schedule hook for `/v1/program/read`, `msg-program-listen` and `msg-program-held-revoked`. **Then the full slice-1, slice-4 and slice-5 vectorgates** (WP03 and WP04 joined). Caps: messaging, cli, storage, api | WP03 | +80 to +130 |
| WP05 | B, days 2-4 | **Wake.** Poller program candidates, event and handover skip; `reply_to_bus` with output-armed registration; descriptor, embedded table, count and bundle in one commit; `notifications_mark`/`notifications_exact` in the provider harness; `TestReplyToBus` first (fake client), then the slice-4a vectorgate with `wake-program-event` once WP03 (and WP02 for the notice) are in. Cap: wake | WP01 (tests); WP03 (vector) | +180 to +260 |
| WP06 | B, day 5 | **Instructions, upgrade run, audit.** `docs/agents/program-messaging.md` (including the program notice commands) and its grammar test; the baseline upgrade run with archived evidence (quickstart); known limitations; lean audit. The isolated-root walkthrough is optional evidence outside the acceptance budget | WP04, WP05 | +0 product |
| — | days 5-6 | Mission review (Claude), post-merge Codex review, fixes, PR; merge before 2026-12-18 | all | — |

**Owned files**

- **WP01:** `s1/{surfaces.md,freeze.md,contract-tests.md}`; `s1/schemas/common.schema.json`; `s1/schemas/http/{message.send.response,program.read.request,program.read.response,program.configure.response,program.status.response}.schema.json`; `s1/schemas/cli/{message.send.response,program.read.response,program.configure.response,program.status.response}.schema.json`; `s1/schemas/vector.schema.json`; `s1/vectors/{program-messaging.json,identity-lockout.json}` and the existing program vector file if the notice changes it; `s1/vectors/fixtures/program_team.json`; `s4/{surfaces.md,contract-tests.md,vectors/handover.json}`; `s4a/{surfaces.md,contract-tests.md,vectors/wake-notify.json,vectors/fixtures/wake-program-channel.json}` (new fixture extending `wake-notify-channel`); `gates/testdata/{freeze-rows.txt,frozen-vector-ids.txt}`; `gates/active_ids_test.go`.
- **WP02:** `internal/governance/{programs,shapes,api,inspect}.go` and their tests; `internal/membership/{standing,sessions,join}.go` and their tests; `internal/api/wire.go`; `internal/storage/migrate/frozen.go`; `internal/messaging/{program_access.go (new),program_access_test.go (new),api.go,instruction.go}`; `s1/schemas/http/program.configure.request.schema.json`, the CLI export-file input schema, `s1/schemas/store/governance-programs.schema.json`; `internal/buildgate/gates_test.go`.
- **WP03:** `internal/messaging/{messages,deliveries,read,ack,handover,handover_reconcile}.go` and their tests; `internal/api/program_rollback_test.go` (new); `s1/schemas/http/message.send.request.schema.json`, `s1/schemas/store/messaging-messages.schema.json`.
- **WP04:** `internal/messaging/{program_read.go,program_read_test.go}` (new); `internal/storage/scan.go` and its test; `internal/api/{op/op.go,routes_test.go}`; `internal/cli/{commands,slice2,client,client_test}.go`; `internal/contracttest/run/{timing,harness}.go`; `s5/schemas/local/log-line.schema.json`, `s5/schemas/{http,cli}/controller.status.response.schema.json`; `gates/testdata/` slice-4b pin file.
- **WP05:** `internal/wake/{poller,notify,tools,mcp}.go` and `internal/wake/{tools_test,poller_test}.go`; `internal/wake/testdata/tool-schema-bundles.json`; `internal/contracttest/run/provider.go`; `s4a/schemas/local/mcp-tools.schema.json`.
- **WP06:** `docs/agents/program-messaging.md` (new); `internal/cli/program_messaging_doc_test.go` (new).

**Sanctioned out-of-map edits**

| WP | File (owner) | Edit | Rationale |
|---|---|---|---|
| WP01 | `internal/wake/tools.go` (WP05) | the embedded copies of the CLI response schemas WP01 changes | `TestToolSchemaDefinitionsMatchContracts` compares them with the contracts in the same commit |
| WP01 | `internal/wake/tools_test.go` (WP05) | the common-definition count (63 plus the new definitions) | same test counts `common.schema.json` definitions |
| WP01 | `internal/wake/testdata/tool-schema-bundles.json` (WP05) | regenerate the advertised bundles | bundle equality resolves the widened `message_view` and send response |
| WP03 | `internal/storage/migrate/frozen.go` (WP02) | the `messaging/messages` format-3 override only | `TestFrozenFormat3MatchesLiveFamilies` needs it in the commit that widens the live shape |
| WP03 | `internal/buildgate/gates_test.go` (WP02) | the `messaging` row | cap raised by measured delta in the introducing commit |
| WP04 | `internal/messaging/api.go` (WP02) | add `s.programReadOps()` to `Ops()` | route registration belongs with the handler and its table test |
| WP04 | `internal/buildgate/gates_test.go` (WP02) | the `messaging`, `cli`, `storage`, `api` rows | cap raised by measured delta |
| WP05 | `internal/buildgate/gates_test.go` (WP02) | the `wake` row | cap raised by measured delta (lane B; a different line from lane A's rows) |
| WP02 | `internal/cli/slice2.go` (WP04) | only if the export file is parsed in Go rather than by schema | `role_filter` must reach `program.configure`; WP02 runs before WP04 in lane A |

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| likely | Size caps exceeded in messaging, wake and membership | Raise by measured delta in the introducing WP's commit |
| likely | A reused path projects `program:` as a project (envelope scope at `deliveries.go:157`) | WP03 fix plus `msg-program-isolation` |
| likely | A historical party reads, consumes or replays after revocation | PD-3 gates and replay hooks, PD-11 exclusion; `msg-program-delivery-view`, `msg-program-inbox`, `msg-program-role-filter` |
| plausible | The R-l notice changes an existing program vector's inbox | WP01 writes the expected notice now; recorded D84 delta |
| plausible | Vector volume (a three-project fixture, 17 new vectors) slips WP01 | Fixture first; reuse `wake-two-projects` and `msg-delivery-other-project` patterns |
| plausible | A WP01 edit turns a mirrored Go test red | Staging rule: the sanctioned mirror edits above, otherwise move the edit to the owning WP |
| plausible | No contract-clock technique to expire a lease before the sweep | The `room-wide` expired-holder step moves to a WP03 messaging Go test |
| plausible | Schedule: 5 implementation days leave little slack before 2026-12-18 | WP06 holds no product code; the walkthrough is optional |

## Known limitations (rare; no defence, no test)

- A full `program.read` from 0 scans all messages until a page fills; a per-program index is a roadmap item.
- An attach restart may re-emit program events (at-least-once, as for hints).
- In program mode a project literally named `role` or `program` cannot be role-addressed.
- A retry that changes only literal repeats in `to` gets `retry_key_reused` (the repeats are part of the intent set).
- In a project send with both a duplicate and a later malformed member, the malformed member is now reported first.
- An unknown role in `role_filter` admits nobody; an empty program-wide snapshot publishes to history only.
- `not_found` versus `not_member` on an unknown program reveals whether a program id exists.
- A recipient that permanently loses access leaves its program delivery `pending` (the state machine's rule).
- Downgrade after the first program write needs a `controller snapshot` taken before it and loses every later write.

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
