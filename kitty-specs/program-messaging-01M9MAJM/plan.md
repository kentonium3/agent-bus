# Implementation Plan: Program messaging parity

**Branch**: `kitty/mission-program-messaging-01M9MAJM` → `feat/program-messaging` → PR into `main` | **Date**: 2026-12-12 | **Spec**: `kitty-specs/program-messaging-01M9MAJM/spec.md` (`f8f4eff`, approved)
**Input**:
- the spec, worker B's design brief, and the lead rulings Q1, reply, wake and retry scope;
- lead context, 2026-12-12: drain-and-start-fresh cutover, so there is no Python import or forwarding adapter, and NFR-005 is a Go-to-Go reopen only;
- merge target before 2026-12-18.

Design draft: Claude Opus 5.5 (read-only), grounding in `research.md`. Implementation: Codex (sol), reviews: Claude (Sonnet, per the 2026-12-03 routing), so implementer and reviewer are always different models. Every reviewer, test-author and implementer prompt carries the lean posture block below, verbatim.

## Summary

Program members of different projects can send, read, listen, reply, be woken and recover uncertain sends on the Go bus, reusing the project machinery (C-001):
- **Writes** stay on `message send` (new `--program P`, `--to` optional for a program-wide send) and `message reply` (the parent picks the scope).
- **History** is a new read `program.read` (`--after`, `--limit`, `--wait`).
- **Storage:** a program message is an ordinary message whose `conversation` is `program:<id>`. Every existing project check therefore fails closed, even when a program id equals a project id.
- **Deliveries** go into the existing inbox, released only while the recipient has program access, so the attach poller wakes on them.
- **Wake and reply:** the poller emits one program event with `decision_id = program:<P>:<m>`, and `reply_to_bus` on the same attach MCP server replies to the author.
- **Role filter:** `program.configure` gains an optional per-project `role_filter`. Leads-only is one entry per project.
- **Store:** no format step; format-3 records are widened in place (D51, D66 and D77 precedent).

## Decisions

| # | Decision | Status |
|---|---|---|
| PD-1 | `conversation = "program:<id>"` namespace (research R-a) | proposed |
| PD-2 | Writes on `message.*`, history on new `program.read`; no `program send/reply` (R-b; P8 and the M5 one-table rule) | **for the lead** |
| PD-3 | Program deliveries live in the session inbox, gated per item by current access (R-h). This interprets NFR-001's "project read" as project conversation views | **for the lead (likely)** |
| PD-4 | `role_filter [{project, roles}]`, digest `omitempty` (R-c) | proposed |
| PD-5 | Role expansion skips unacknowledged holders, and `role_vacant` if none remain; an explicit unacknowledged session is refused (R-d; deviates from Python) | proposed |
| PD-6 | Any eligible member may reply manually, and the reply goes to the author (lead "reply parity"; an M5 exception recorded in D83) | ruled |
| PD-7 | Retry scope `[session, sid, program, P]` with a `Replay` access recheck (R-g) | ruled (scope) |
| PD-8 | No catalogue codes added. `acknowledgement_required` keeps "before this write" on reads | proposed |
| PD-9 | FR-016: no Go-installed participation skill exists (no source in the repo; only the release layout reserves `providers/skills`). Proposal: a committed instruction text (`docs/agents/program-messaging.md`) checked against the CLI grammar, with packaging out of scope | **for the lead (likely)** |
| PD-10 | Wake and `reply_to_bus` are owned by `internal/wake` Go tests plus one fake-provider vector (`wake-program-event`). `reply_to_bus` has no vector, because the harness cannot drive tool calls (SC-002 wording) | proposed |

## Technical Context

**Language/Version**: Go 1.27.4 (`GOTOOLCHAIN=local GOPROXY=off GOWORK=off`)
**Primary Dependencies**: standard library; bbolt via `internal/storage` (existing). No new modules.
**Storage**: store format 3, widened in place (`messaging/messages`, `governance/programs`). No new family and no migration step.
**Testing**:
- package tests;
- the slice-1, slice-4a and slice-5 vectorgates on the real binary (`go run ./internal/buildgate/vectorgate --bin … --secondary-bin … --select all-ci --require-zero-gaps <pkg>`);
- the gates in `internal/contracttest/gates` (`TestFreezeRows`, frozen IDs);
- `internal/buildgate` size gates;
- one untagged `go test ./...` before calling a WP verified.

**Target Platform**: linux and darwin servers and CLI. Windows builds compile. Windows and Codex managed wake are out of scope (C-004).
**Project Type**: single Go module `github.com/kentonium3/agent-bus`
**Performance Goals**: a program listen returns within wait + 1 s, capped at 60 s (NFR-004), using the existing long poll.
**Constraints**: C-001 to C-005; contracts first; no live host changes; lean-delivery@1.
**Scale/Scope**:
- 16 FRs and 6 NFRs;
- 17 new vectors (15 messaging, 1 store reopen, 1 wake) plus 3 Go owning tests;
- product about +420 to +620 lines: messaging +250 to +330, wake +110 to +160, governance +25 to +40, membership +10 to +20, storage +10, cli +15 to +30, api +5.

## Charter Check

- **P1 Deterministic core:** pass. Resolution, snapshot, access and the reply target are server decisions. Agents choose kind, text and recipients.
- **P2 Contracts first:** pass. WP01 lands schemas, surfaces, D83-D86 and vectors before product code.
- **P3 One writer:** pass. Governance writes programs, membership writes acknowledgements, and messaging writes messages and deliveries and makes the release decision by reading the other two through interfaces.
- **P4 Explicit state machines:** pass. The delivery machine is unchanged. Access is a derived predicate, and transitions are listed in `data-model.md`.
- **P5 Idempotent:** pass. Keys are scoped per sender per program, the replay is rechecked, and `reply_to_bus` uses a deterministic key.
- **P6 Honest results:** pass with a note. Codes are catalogued and refusals name the next step; the "before this write" text on read refusals is a known wording limit (PD-8).
- **P7 Nothing hidden:** pass. The sender's delivery view, program status and history are all readable.
- **P8 Deep modules:** pass. One publish path and one inbox, with one new read op.
- **P9 API first:** pass. `reply_to_bus` routes through the CLI and HTTP path.
- **P10 Seams:** pass. A new `Programs` port in messaging, with no speculative adapters.
- **P11 Least privilege:** pass. Release requires current access, and the outputs are closed projections with no keys.
- **P15 Fix forward:** pass. An explicit in-place widening with an upgrade note; restore from snapshot is the downgrade path.
- **P16 Deletion:** n/a. No transitional code.
- **Review rule:** pass. Codex implements and Claude reviews.
- **Lean rule:** pass. One owner per behaviour; no format step, index family or new codes.

## Architecture

```mermaid
flowchart LR
  CLI["agent-bus message send --program / program read / message reply"] --> API[api pipeline: retry scope, replay hook, long poll]
  API --> MSG[messaging: resolve, publish, program.read, inbox gate]
  MSG -->|Programs port| GOV[governance: program + role_filter]
  MSG -->|Members / Standing| MEM[membership: sessions, program acks]
  MSG --> STORE[(messages · deliveries · inbox · retry_keys)]
  WAKE[attach poller + reply_to_bus] -->|message.read / message.reply| API
```

## Implementation Concern Map

| IC | Concern | Files | FR/NFR |
|---|---|---|---|
| IC-01 | Contracts and vectors | `docs/design/slice-1-contracts/**`, `slice-4a-contracts/**`, `slice-5-contracts/schemas/**`, `internal/contracttest/gates/testdata/**` | all (C-002) |
| IC-02 | Role filter and program access | `internal/governance/{programs,shapes,api,inspect}.go`, `internal/membership/{standing,sessions}.go`, `internal/api/wire.go`, `internal/storage/migrate/frozen.go`, `internal/messaging/{program_access.go (new),api.go}` | FR-013, FR-014, NFR-005 |
| IC-03 | Program send, reply, inbox gate, retry scope, replay recheck | `internal/messaging/{messages,deliveries,read}.go` | FR-001-4, 7, 11, 12, 15, NFR-001, 003 |
| IC-04 | History and listen; CLI | `internal/messaging/program_read.go` (new), `internal/storage/scan.go`, `internal/api/op/op.go` (Wait comment), `internal/cli/{commands,slice2}.go` | FR-005, FR-006, NFR-004 |
| IC-05 | Wake event and `reply_to_bus` | `internal/wake/{poller,notify,tools}.go`, `internal/wake/testdata/tool-schema-bundles.json`, `internal/contracttest/run/provider.go` | FR-008-10, NFR-002 |
| IC-06 | Agent instructions, size caps, live demo, known limits | `docs/agents/program-messaging.md` (PD-9), `internal/cli/*_test.go` (command check), `internal/buildgate/gates_test.go` (caps by measured delta) | FR-016, SC-001 evidence |

## Test budget (posture rule 3)

**Layers:**
- black-box HTTP vectors on the real binary own routing, authority, history, replay and isolation;
- one fake-provider vector owns the wake event;
- `internal/wake` Go tests own `reply_to_bus` and the event framing;
- a CLI grammar test owns FR-016;
- the existing transaction and storage tests own atomicity (NFR-003). No new fault test: the send is one transaction, as today.

**Must-cover security cases.** Each is in a named vector or test with a positive control on the same fixture:

| Case | Owner | Positive control |
|---|---|---|
| Non-member (project outside the program): send, read and listen refused, no content | `msg-program-access` | a member reads on the same fixture |
| Role-filtered worker: read, send, inspect and wake refused; excluded from the snapshot | `msg-program-role-filter` | the lead is admitted |
| Other program: a member of program Q cannot read P | `msg-program-access` | the Q member reads Q |
| Project-view leak (id collision, roster delivery view, reconcile, project send to a program address) | `msg-program-isolation` | the program recipient sees its delivery |
| Secret-free output (views, refusals, wake event) | closed exact bodies in every new vector, plus `TestProgramEventFraming` | — |
| Revocation during a held read | `msg-program-held-revoked` | `msg-program-listen` releases |
| Revocation then replay | `msg-program-replay` (last step) | the earlier replay succeeds |
| Revocation then inbox | `msg-program-inbox` | the pre-revocation item is visible |
| Forged or undelivered `reply_to_bus` id | `TestReplyToBus` | an emitted id replies once |

## Work packages

The schedule is two lanes over about 4-5 days. Codex implements each WP, so each WP prompt must be self-contained:
- paste the posture block;
- name the owned files and the vectors to turn green;
- give the exact commands: `gofmt -l`, targeted `go test`, a TestFreezeRows update if rows changed, one untagged `go test ./...`.

Each WP's owned files are disjoint from the others'.

| WP | Lane | Scope | Owned files | Depends | Size |
|---|---|---|---|---|---|
| WP01 | A, day 1 | **Contracts.** All schema and surface edits, D83-D86 and pins, the `program_team` fixture, the 16 slice-1 vectors, `wake-program-event`, index and C15 updates, `vector.schema.json` assert args. Vectors validate (`go test ./internal/contracttest/...`) but stay red on the binary | IC-01 | — | JSON-heavy; 0 product |
| WP02 | A, day 2 | **Role filter and access port.** `program.configure role_filter` with digest `omitempty`; inspect, acknowledge and status gate; `ProgramView.RoleFilter` through `api/wire.go`; format-3 widening in live and frozen shapes; messaging `Programs` port and `access()` / `eligible()` helpers; `membership.LiveInProject` | IC-02 | WP01 | +60 to +90 |
| WP03 | A, day 3 | **Send, reply, inbox gate, retry.** Program send path with resolution and snapshot; the program reply rule; inbox gating; `deliveries.go` scope fix; `Scope` and `Replay` hooks; FR-015 refusal. Turns green: three-projects (minus history), addressed, room-wide, refused, kinds, reply, replay, delivery-view, access, role-filter, isolation, inbox, store reopen | IC-03 | WP02 | +180 to +240 |
| — | A, end of day 3 | **Early real-binary vectorgate** on slice-1 and slice-5, after WP01 and WP03 (memory: run the real-binary vectorgate early). Record failures as WP03 fixes | — | WP03 | — |
| WP04 | B, day 3 | **History and listen.** `program.read` op and handler; `Bucket.ScanFrom`; CLI `program read` and `message send --program`, `--to` optional; Wait comment. Turns green: history, listen, held-revoked, three-projects | IC-04 | WP02 | +70 to +110 |
| WP05 | B, days 2-4 | **Wake.** Poller program candidates and event; `reply_to_bus` descriptor and handler; frozen descriptors and testdata bundle; harness assert args; `TestReplyToBus` and `TestProgramEventFraming` first (fake client), then `wake-program-event` once WP03 lands | IC-05 | WP01 (tests); WP03 (vector) | +120 to +170 |
| WP06 | A, day 4 | **Instructions, caps, demo, audit.** FR-016 text and grammar test (after the PD-9 ruling); size caps raised by measured deltas; the isolated-root live demo (`quickstart.md`); known limits; lean audit | IC-06 | WP03-WP05 | +0 product |
| — | day 5 | Mission review (Claude), post-merge Codex review, fixes, PR | — | all | — |

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| likely | PD-3 inbox interpretation rejected by the lead → second poll loop plus a program-list op | Ruling before WP03; the fallback adds about +80 wake and +30 messaging |
| likely | FR-016 has no Go artifact to update (PD-9) | Ruling before WP06; the text plus grammar test is cheap |
| likely | Size caps exceeded in messaging, wake and membership | Raise by measured delta in the same commit with the reason |
| likely | A reused path projects `program:` as a project (envelope scope at `deliveries.go:157`) | WP03 fix plus `msg-program-isolation` |
| plausible | Vector authoring volume (a three-project fixture) slips WP01 | Fixture first; vectors reuse the `wake-two-projects` and `msg-delivery-other-project` patterns |
| plausible | The program `Replay` hook forgets the reply path | Both `message.send` and `message.reply` get the hook; replay vector step |
| plausible | Slice-5 enums and hard-coded vector counts missed | D86 in WP01; grep counts in the WP01 checklist |
| rare | Full-history scan cost; restart re-emits events; recipient-order replay conflict | Known limitations |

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
