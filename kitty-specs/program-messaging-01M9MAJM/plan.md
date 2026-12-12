# Implementation Plan: Program messaging parity

**Branch**: `kitty/mission-program-messaging-01M9MAJM` → `feat/program-messaging` → PR into `main` | **Date**: 2026-12-12 | **Spec**: `kitty-specs/program-messaging-01M9MAJM/spec.md` (`f8f4eff`, approved)
**Input**:
- the spec, worker B's design brief, and the lead rulings Q1, reply, wake and retry scope;
- lead context, 2026-12-12: drain-and-start-fresh cutover, so there is no Python import or forwarding adapter, and NFR-005 is a Go-to-Go reopen only;
- merge target before 2026-12-18;
- the independent Codex post-plan review (NO-GO, 15 findings; dispositions in `research.md`) and the lead rulings of 2026-12-12 05:28Z on PD-2, PD-3 and PD-9 (revision of 2026-12-12).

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
| PD-14 | NFR-005 is owned by a one-time recorded baseline upgrade run (the `98388b5` binary is immutable), not a gated vector; `st-program-widened-reopen` dropped (R-k) | **for the lead** |
| PD-15 | Schema edits mirrored by Go tests land with their Go change (staging rule, contracts plan); no red intermediate | proposed |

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
- 16 new vectors (15 slice-1, 1 wake), 2 new Go owning tests, 2 extended Go tests, 1 recorded upgrade run;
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

| IC | Concern | Files | FR/NFR |
|---|---|---|---|
| IC-01 | Contracts text and vectors | `docs/design/slice-1-contracts/**` (only the WP01 schema rows of the contracts plan), `slice-4a-contracts/{surfaces.md,contract-tests.md,vectors/**}`, `internal/contracttest/gates/testdata/**`, `internal/contracttest/gates/active_ids_test.go` | all (C-002) |
| IC-02 | Role filter, eligibility, access port, stale notice, governance store widening | `internal/governance/{programs,shapes,api,inspect}.go`, `internal/membership/{standing,sessions}.go`, `internal/api/wire.go`, `internal/storage/migrate/frozen.go` (programs override), `internal/messaging/{program_access.go (new),api.go}`; the WP02 schema rows (program configure request, export input, governance-programs store) | FR-013, FR-014, NFR-005 |
| IC-03 | Program send and reply, grammar check, inbox gate, delivery-operation gates, handover exclusion, retry scope and replay, messaging store widening, rollback test | `internal/messaging/{messages,deliveries,read,ack,handover,handover_reconcile}.go`, `frozen.go` (messages override), `internal/api/program_rollback_test.go` (new); the WP03 schema rows (message send request, messaging-messages store) | FR-001-4, 7, 11, 12, 15, NFR-001, 003 |
| IC-04 | History and listen; route; CLI; harness hold | `internal/messaging/program_read.go` (new), `internal/storage/scan.go`, `internal/api/{op/op.go,routes_test.go}`, `internal/cli/{commands,slice2,client,client_test}.go`, `internal/contracttest/run/{timing,harness}.go`, slice-5 schemas | FR-005, FR-006, NFR-004 |
| IC-05 | Wake event, handover skip and `reply_to_bus` | `internal/wake/{poller,notify,tools,mcp}.go`, `internal/wake/testdata/tool-schema-bundles.json`, `internal/contracttest/run/provider.go`, `slice-4a-contracts/schemas/local/mcp-tools.schema.json` | FR-008-10, NFR-002 |
| IC-06 | Agent instructions, upgrade run, known limits, audit | `docs/agents/program-messaging.md` (new), `internal/cli/program_messaging_doc_test.go` (new) | FR-016, NFR-005, SC-001 evidence |

## Test budget (posture rule 3)

**Layers:**
- black-box HTTP vectors on the real binary own routing, grammar, eligibility, authority, history, replay and isolation;
- one fake-provider vector owns the wake event (exact sequence, framing, secret exclusion, stale notice wake);
- `internal/wake` `TestReplyToBus` owns `reply_to_bus`;
- `internal/api` `TestProgramSendRollback` owns NFR-003 (one forced rollback of a real multi-recipient program send);
- `internal/cli` `TestLongPollDeadline` (extended) owns the CLI wait deadline; a CLI grammar test owns FR-016;
- a one-time recorded baseline upgrade run owns NFR-005 (PD-14).

**Must-cover security cases.** Each is in a named vector or test with a positive control on the same fixture:

| Case | Owner | Positive control |
|---|---|---|
| Non-member (project outside the program): send, read refused; explicit target refused; no content | `msg-program-access` | `lead` reads only `P:` content of P |
| Other program: a Q member cannot read P | `msg-program-access` | the Q member reads only `Q:` content of Q |
| Role filter narrowed: an admitted worker with a pending delivery loses read, send, inspect, status, acknowledge, inbox and ack; gets no notice | `msg-program-role-filter` | the lead re-acknowledges and is admitted; gets the notice |
| Expired-but-unswept holder excluded from every recipient path | `msg-program-room-wide` | an eligible holder of the same role receives |
| Revoked sender and recipient lose the delivery view | `msg-program-delivery-view` | both succeed on the same message id before revocation; operator header view unchanged |
| Revoked recipient (removed project, filtered role, stale ack) loses inbox and ack; deliveries stay pending; no hosted claim | `msg-program-inbox` | the addressee's first delivery is visible and acked; sender sees pending |
| Another member of the recipient's project never sees it (delivery, read, reconcile, project views; id collision) | `msg-program-isolation` | the program recipient sees only program content in `program.read` |
| Revocation during a held read | `msg-program-held-revoked` | a remaining member reads the post-revocation message |
| Revocation then replay (send and reply) | `msg-program-replay` | the earlier replays succeed |
| Secret-free output (views, refusals, wake event) | closed exact bodies in every new vector; `wake-program-event` exact sequence | — |
| Forged, unregistered or undelivered `reply_to_bus` id | `TestReplyToBus` | an id replies once immediately after successful output |

## Work packages

Two lanes over about 5 days. Codex implements each WP, so each WP prompt is self-contained:
- paste the posture block;
- name the owned files, the vectors to turn green, and the caps the WP raises (measured delta, reason, same commit);
- give the exact commands: `gofmt -l`, targeted `go test`, the pin regenerations the WP triggers, one untagged `go test ./...`.

Owned files are disjoint except three sequential hand-offs, each between WPs in lane A that run one after another: `internal/storage/migrate/frozen.go` (WP02 edits the `governance/programs` override, WP03 the `messaging/messages` override), `internal/messaging/api.go` (WP02 adds the `Programs` port, WP04 adds `programOps()` to `Ops()`), and `internal/buildgate/gates_test.go` (each WP raises only its own package rows; lane B touches only the `wake` row).

| WP | Lane | Scope | Owned files (beyond IC) | Depends | Size |
|---|---|---|---|---|---|
| WP01 | A, day 1 | **Contracts.** Slice-1 and slice-4a surfaces, D83-D86 and the freeze-row pin, `program_team` fixture, the 15 slice-1 vectors and `wake-program-event`, the WP01 schema rows of the contracts plan (common defs, response schemas, new `program.read` schemas, `vector.schema.json`), index and count updates, the exact active lists (C15 list gains the 16 ids; slice-4a `wantIDs` gains `wake-program-event`). Vectors validate (`go test ./internal/contracttest/...`) and stay red on the binary. Untagged suite green | IC-01 | — | JSON-heavy; 0 product |
| WP02 | A, day 2 | **Role filter, eligibility, access, notice.** `program.configure role_filter` (request, export and store schemas with their shapes and the `governance/programs` frozen override); inspect, acknowledge and status gates; `ProgramView.RoleFilter` through `api/wire.go`; messaging `Programs` port with `eligible()` and `access()`; `membership.LiveInProject` and the acknowledgement read for the notice; the notice in `configureProgram`. Runs the 5 existing program vectors; records a D84 delta if the notice changes one. Caps: governance, membership, messaging | IC-02 | WP01 | +90 to +140 |
| WP03 | A, day 3 | **Send, reply, gates, retry.** R-d grammar `Check` with the `message.send` request schema; send path, snapshot and reply rule; inbox, delivery-view and ack gates; handover and reconcile exclusion; `deliveries.go` scope fix; send and reply `Scope` and `Replay` hooks; messaging store widening with its schema and frozen override; `TestProgramSendRollback`. **Early real-binary run of its own vectors only:** `msg-program-send-addressed`, `-room-wide`, `-kinds`, `-reply`, `-replay`, `-delivery-view`, `-inbox`. Cap: messaging | IC-03 | WP02 | +200 to +260 |
| WP04 | A, day 4 | **History, listen, route, CLI.** `program.read` op and handler; its registration and `TestTransportTable` row; slice-5 enums and the slice-4b pin regeneration; `Bucket.ScanFrom`; CLI `program read`, `message send --program` with `--to` optional, the `program.read` socket deadline and its `TestLongPollDeadline` case; harness hold for `/v1/program/read` and `msg-program-held-revoked`. **Then the full slice-1 and slice-5 vectorgates** (WP03 and WP04 joined). Caps: messaging, cli, storage, api | IC-04 | WP03 | +80 to +130 |
| WP05 | B, days 2-4 | **Wake.** Poller program candidates, event and handover skip; `reply_to_bus` with output-armed registration; descriptor, embedded table, count and testdata bundle in one commit; `notifications_exact` in the provider harness; `TestReplyToBus` first (fake client), then the slice-4a vectorgate with `wake-program-event` once WP03 (and WP02 for the notice) are in. Cap: wake | IC-05 | WP01 (tests); WP03 (vector) | +170 to +250 |
| WP06 | B, day 5 | **Instructions, upgrade run, audit.** `docs/agents/program-messaging.md` and its grammar test; the baseline upgrade run with archived evidence (quickstart); known limitations; lean audit. The isolated-root walkthrough is optional evidence outside the acceptance budget | IC-06 | WP04, WP05 | +0 product |
| — | days 5-6 | Mission review (Claude), post-merge Codex review, fixes, PR; merge before 2026-12-18 | — | all | — |

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| likely | Size caps exceeded in messaging, wake and membership | Raise by measured delta in the introducing WP's commit |
| likely | A reused path projects `program:` as a project (envelope scope at `deliveries.go:157`) | WP03 fix plus `msg-program-isolation` |
| likely | A historical party reads or consumes after revocation | PD-3 gates, PD-11 exclusion; `msg-program-delivery-view`, `msg-program-inbox` |
| plausible | The R-l notice changes an existing program vector's inbox | WP02 runs them; recorded D84 delta |
| plausible | Vector volume (a three-project fixture, 15 vectors) slips WP01 | Fixture first; reuse `wake-two-projects` and `msg-delivery-other-project` patterns |
| plausible | A WP01 edit turns a mirrored Go test red | Staging rule (contracts plan): move the edit to the WP that makes it green |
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
- Downgrade after the first program write needs a pre-write snapshot and loses every later write.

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
