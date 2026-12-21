# Surfaces: Commitments and the absence ladder

The normative schemas will be files under `docs/design/slice-1-contracts/` (with slice-4a and slice-5 changes noted), written before each implementation is approved (P2, NFR-001). This page is their summary. Every change is recorded on freeze row **D95** with a dated clause per work package. All refusal codes are existing catalogue codes; none is added.

## New operations (HTTP and CLI)

All take `schema_version: 1`. Writes are keyed: the `Idempotency-Key` header, and on the CLI the retry-key file or `--attempt`. A replay with the same key and body returns the saved result after re-checking membership, standing and authority (research F-04). The same key with a different body is `retry_key_reused`. Every session op refuses a non-member (`not_member`) and a stale acknowledgement (`acknowledgement_required`).

| Operation | HTTP | Bearer | Who (research F-04) | Request | `ok` data | Refusals |
|---|---|---|---|---|---|---|
| `commitment.create` | `POST /v1/commitment/create` (201) | session or operator | the current lead; the operator; a member owning it by its own seat or own role | `owner_role` (slug) **or** `owner_seat` (slug), exactly one; `statement` (1–2000); `tracks` (optional, 0–32 unique, 1–200 each); `project` (slug, **operator only**, required for the operator, refused for a session) | `{commitment: commitment_view}` | `request_invalid` (`/owner_role` `role_not_unique` or `unknown`; `/owner_seat` `unknown`; `/project` `missing` or `not_allowed`; bounds; both or neither owner), `forbidden` (`capability: lead`: not lead, and not the caller's own seat or role), `not_found` (the operator names an unknown project), `not_member`, `acknowledgement_required`, `retry_key_reused`, `busy` |
| `commitment.read` | `GET /v1/commitment/read` (200) | session or operator | an acknowledged member; the operator with `project` | query: optional `commitment` (`cm-` id); `project` (operator only) | `{commitments: [commitment_view]}`, all of the project's commitments, or the one named | `not_found` (an id not in the caller's project), `request_invalid` (`/project`), `not_member`, `acknowledgement_required`, `busy` |
| `commitment.keep` | `POST /v1/commitment/keep` (200) | session | the owner (holds the owner role, or its seat is the owner seat) | `commitment`, `evidence_ref` (1–200, required) | `{commitment}` | `request_invalid` (`/evidence_ref` missing), `not_found`, `forbidden` (`capability: owner`), `state_conflict` (not active), `not_member`, `acknowledgement_required`, `retry_key_reused`, `busy` |
| `commitment.withdraw` | `POST /v1/commitment/withdraw` (200) | session or operator | the current lead; the operator | `commitment`, `reason` (1–2000) | `{commitment}` | `not_found`, `forbidden` (`capability: lead`), `state_conflict` (not active), `not_member`, `acknowledgement_required`, `retry_key_reused`, `busy` |
| `commitment.pause` | `POST /v1/commitment/pause` (200; `unchanged` if already paused) | operator | the operator | `commitment`, `reason` (1–2000) | `{commitment}` | `not_found`, `state_conflict` (not active), `retry_key_reused`, `busy`. A session bearer gets the framework's bearer refusal |
| `commitment.resume` | `POST /v1/commitment/resume` (200; `unchanged` if not paused) | operator | the operator | `commitment` | `{commitment}` | as for pause |

**Operator addressing (orchestrator ruling 2026-12-21, tasks phase):** `cm-` ids are globally unique, so operator `withdraw`, `pause` and `resume` locate the commitment by id alone and take no `project`, over HTTP and on the CLI; only `create` and `read` need `project` for the operator.

`commitment_view` is the stored record plus `owner_session` ([data-model.md](../data-model.md)). For a session bearer, a `cm-` id in another project is indistinguishable from an unknown id (`not_found`). No record, view or alert carries bearer material; operator actions record `"operator"`.

### CLI rows

| Command | Bearer |
|---|---|
| `agent-bus commitment create --conversation C (--owner-role R \| --owner-seat S) [--tracks REF]... --statement T` | session |
| `agent-bus commitment create --project P (--owner-role R \| --owner-seat S) [--tracks REF]... --statement T` | operator |
| `agent-bus commitment read --conversation C [--commitment ID]` | session |
| `agent-bus commitment read --project P [--commitment ID]` | operator |
| `agent-bus commitment keep --conversation C --commitment ID --evidence-ref REF` | session |
| `agent-bus commitment withdraw [--conversation C] --commitment ID --reason T` | session (with `--conversation`) or operator (without) |
| `agent-bus commitment pause --commitment ID --reason T` | operator |
| `agent-bus commitment resume --commitment ID` | operator |

Keyed commands take the standard `[--retry-key-file F|-] [--attempt A] [--discard]`, and every command takes `[--root P] [--json] [--help]` (`internal/cli/commands.go:65-75`). CLI response schemas are `cli.commitment.<verb>.response`. Help text is one sentence per command, stating that the bus never reassigns or changes work because of a commitment.

## Changed operation: `message.send`

- `relates_to` is `{request: m-…}` (unchanged) **or** `{commitment: cm-…}`. On the CLI, `--relates-to ID` chooses by prefix: `cm-` gives `commitment`, otherwise `request`. On MCP, `message_send.relates_to` is a flat id whose schema becomes the new common definition `relates_to_id` (`anyOf` `message_id`, `commitment_id`).
- With a commitment:
  - `kind` must be `question`, `progress` or `blocker` (`request_invalid` `/relates_to` `kind`);
  - the commitment must be in the sender's project (`not_found`) and active (`state_conflict`);
  - `program` is refused, as today (`/relates_to` `program_address`).
- Recipients:

  | Case | `to` stored | Recipients |
  |---|---|---|
  | `to` named | as given | resolved by the existing rules |
  | `to` omitted, a lead is live and the sender is not that lead | `["role:lead"]` | the live lead |
  | `to` omitted, and the sender is the live lead or no lead is live | `[]` | none (recorded without delivery; `deliveries: []`) |

- Every accepted tagged message is progress for the commitment (FR-003). Untagged messages never are.
- Schemas: `http/message.send.request` (relates_to `oneOf`); `store/messaging-messages` (relates_to and alert, below); `cli.message.send.response` unchanged. Both response projections in `common.schema.json` (`:737` send/read, `:839` delivery) are widened to one shared `$defs/relates_to` union (post-plan fold 2, 2026-12-21).

## Work operations: progress, no surface change

`work.assign`, `work.begin` (code `ok` only), `work.defer`, `work.finish` and `work.cancel` (request or close) count as progress for every active commitment in the project whose `tracks` contains the request's `work_ref` exactly. Their requests, responses and refusals are unchanged.

## Alert event (`event.alert`, message kind `alert`)

| Rule | Required subject | Recipients | Sent |
|---|---|---|---|
| existing five | `delivery` | the lead | unchanged |
| `commitment_quiet` | `commitment` | the owner's live session (prompt) and the live lead; one alert when they are the same session | once each per episode; `owner_unreachable: true` on the lead alert when the owner had no live session |
| `commitment_unresponsive` | `commitment` | the live lead | once per episode, with an operator step |
| `commitment_abandoned` | `commitment` | the live lead | once per episode; the body is a reassignment proposal for the lead to decide; nothing changes |
| `lead_absent` | `project` | the next lead to arrive | once per absence episode, with an operator step |

- `request` is `null` and `episode` is the commitment or absence episode on the new rules.
- A lead alert with no live lead is retained and sent at the next `LeadArrived` or start, if still current (research F-11).
- `alert.subject` and `body` are fixed strings per rule, recorded in the slice-1 `surfaces.md` like the slice 3 strings.

## Store schemas

- New: `store/manager-commitments`, `store/manager-operator_steps`, `store/manager-lead_absence`.
- Widened in place: `store/messaging-messages` (`relates_to`, `alert`), `store/governance-policies` (expiry), `store/governance-programs` (`floors`).
- Unchanged: `store/manager-alerts`.

## Policy and program members

- **Governance export `expiry`** (`common.schema.json` `expiry`, used by `governance.plan`, `governance.publish` and `project.configure`): optional `commitment_window_seconds`, `commitment_unresponsive_windows`, `commitment_abandoned_seconds`, `commitment_away_limit_seconds` and `lead_absent_seconds`, with the ranges and defaults in [data-model.md](../data-model.md). Omission keeps existing digests.
- **`program.configure` request and `program_view`:** optional `floors {commitment_unresponsive_windows?, lead_absent_seconds?}`. Omission keeps existing program digests. A project in several programs takes the highest floor.

## Roster

`project.roster` (session bearer): each `eligible` candidate gains optional `commitments` (`cm-` ids of active commitments it owns), present only when non-empty. The operator's waiting roster is unchanged.

## Controller status and logs (slice 5, in place)

- The `families` table gains three rows: `manager/commitments` (read `commitment.read`), and `manager/operator_steps` and `manager/lead_absence` (read `controller.status`). The `read` enum gains `commitment.read`.
- The `last_change.name` enum and the log-line `operation` enum gain the six ops and four rules.
- These are freeze deltas on D95. The slice-5 status vectors gain the family rows only.

## MCP

There is no new tool. `message_send.relates_to` accepts a `cm-` id (above). The tool count stays 22. The slice-4a `mcp-tools.schema.json`, `tool-schema-bundles.json` and the wake definition pin are updated by measured count.

## Internal seams (Go; not wire surfaces)

| Seam | Owner → caller | Signature |
|---|---|---|
| `messaging.Commitments` | manager implements, messaging calls | `WorkProgress(tx, project, workRef, at)`, `Tagged(tx, project, commitment, at) error` (refusals `not_found`, `state_conflict`) |
| `manager.OperatorChannel` | default no-op; manager calls after each step | `Step(tx, OperatorStep) error` |
| `manager.Service.SetAway` | the FR-015 away seam; pause and resume call it | `SetAway(tx, project, id string, away *Away, at) error` |
| `membership.LeadHook.LeadDeparted` | manager implements, membership calls on a lead departure | `LeadDeparted(tx, project, at) error` |
| membership `OwnerSession` | membership implements, manager calls | `(tx, project, role, seat, at) (session string, live, known bool, err)` |
| governance `ProgramFloors` | governance implements, manager calls | `(tx, project) (unresponsiveWindows, leadAbsentSeconds int, err)` |
| messaging `OpenWork` | messaging implements, manager calls | `(tx, project) (bool, error)` |
| `roster.Commitments` | manager implements, roster calls | `Owned(tx, project, session core.SessionView) ([]string, error)` |
