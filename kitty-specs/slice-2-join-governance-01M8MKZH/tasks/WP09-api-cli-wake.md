---
work_package_id: WP09
title: API, CLI and wake wiring
dependencies:
- WP02
- WP04
- WP05
- WP06
- WP07
- WP08
requirement_refs:
- FR-022
- FR-004a
- FR-014
- FR-015a
- FR-008
- NFR-004
planning_base_branch: feat/slice-2-join-governance
merge_target_branch: feat/slice-2-join-governance
branch_strategy: Planning artifacts for this mission were generated on feat/slice-2-join-governance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-2-join-governance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-2-join-governance-01M8MKZH
base_commit: 0ea26bdb525f76971a95dc9f5d7a9c50b371ea67
created_at: '2026-11-30T01:16:47.780405+00:00'
subtasks:
- T042
- T043
- T044
- T045
- T046
- T047
- T048
history:
- at: '2026-11-29T22:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/api/lockout.go
- internal/api/lockout_test.go
- internal/cli/renew.go
- internal/cli/renew_test.go
- internal/cli/slice2.go
- internal/cli/slice2_test.go
- internal/api/wiring_test.go
execution_mode: code_change
owned_files:
- internal/api/api.go
- internal/api/endpoint.go
- internal/api/endpoint_test.go
- internal/api/gate_registration_test.go
- internal/api/health.go
- internal/api/health_test.go
- internal/api/helpers_test.go
- internal/api/intake.go
- internal/api/intake_test.go
- internal/api/longpoll.go
- internal/api/longpoll_test.go
- internal/api/migrate.go
- internal/api/pipeline.go
- internal/api/pipeline_test.go
- internal/api/retry.go
- internal/api/retry_test.go
- internal/api/routes.go
- internal/api/routes_test.go
- internal/api/run_files.go
- internal/api/run.go
- internal/api/server.go
- internal/api/server_test.go
- internal/api/wire.go
- internal/api/lockout.go
- internal/api/lockout_test.go
- internal/api/wiring_test.go
- internal/api/op/**
- internal/cli/api.go
- internal/cli/attempts.go
- internal/cli/attempts_test.go
- internal/cli/bearers.go
- internal/cli/bearers_test.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/config.go
- internal/cli/config_test.go
- internal/cli/connect.go
- internal/cli/connect_test.go
- internal/cli/durable_unix.go
- internal/cli/durable_unix_test.go
- internal/cli/durable_windows.go
- internal/cli/grammar.go
- internal/cli/grammar_test.go
- internal/cli/helpers_test.go
- internal/cli/help.go
- internal/cli/help_test.go
- internal/cli/join.go
- internal/cli/join_test.go
- internal/cli/policycache.go
- internal/cli/policycache_test.go
- internal/cli/postmerge_test.go
- internal/cli/recovery.go
- internal/cli/recovery_test.go
- internal/cli/remove.go
- internal/cli/remove_test.go
- internal/cli/render.go
- internal/cli/render_test.go
- internal/cli/secrets.go
- internal/cli/secrets_test.go
- internal/cli/transport.go
- internal/cli/transport_test.go
- internal/cli/renew.go
- internal/cli/renew_test.go
- internal/cli/slice2.go
- internal/cli/slice2_test.go
- internal/wake/**
- cmd/agent-bus/**
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP09 - API, CLI and wake wiring

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Wire the eight new operations and the three cross-owner interfaces the slice needs into the
real product: routes and the owner-to-owner `wire` calls in `internal/api`, the per-peer
lockout check and the saved-receipt recheck in the request pipeline, the eight new CLI commands
and the lost-reply recovery for `identity renew` in `internal/cli`, and offer polling in
`attach` (`internal/wake`). After this WP every server WP's operation is reachable over HTTP and
from the CLI, and the managed run in WP10 can drive them.

## Context

WP09 is the integration WP of IC-07 (plan.md "Implementation Concern Map"; with IC-03, IC-05 and
IC-04 for what it wires). Every other server WP built its own package against interfaces it
declared itself and tested them with fakes; **WP09 is where the real implementations meet**.
Its tests may use every declared dependency (WP02 shapes, WP04 identity, WP05 governance, WP06
membership, WP07 renewal read, WP08 messaging and roster) and nothing else.

Binding design decisions (plan.md "Engineering Alignment" and "Contract changes"):

- **Alignment 5** - `governance publish` for revision > 1 asks `membership` to mark affected
  acknowledgements `stale` and `messaging` to commit one `instruction_changed` system message
  per affected live session, through owner interfaces, in the same store transaction. WP09 wires
  the real `membership` and `messaging` services into the `governance` service; WP05 tested
  with fakes.
- **Alignment 6 (R1-13)** - the acknowledgement and grant check runs inside each gated write's
  mutation transaction (messaging, through `membership`'s read interface; WP08) **and again in
  `api` before a saved receipt is released** (T044). Mint and continuity rejoin recheck the
  effective digest (R1-12, WP06).
- **Alignment 9 (R1-10, D15)** - `membership` looks the workspace mapping up through an
  interface that `governance` implements; WP09 wires it.
- **Alignment 11 (Q1, R1-7, N2-3)** - lockout key is a bounded, server-observed peer key, the
  same for one peer across fresh connections, derived by `api` from the accepted connection and
  never from the bearer; only explicit authentication failures count; 5 in 15 minutes, locked
  15 minutes; a second peer stays admitted; every authenticated route answers `busy`, and the
  `Retry-After` header equals `retry_after_seconds` (D16).
- **Alignment 12 (R1-8, R1-9)** - renew eligibility and the lost-reply replay: the CLI keeps the
  pending new secret, and on restart replays the renewal authenticated with the pending new
  bearer and the original retry key and body; the server returns the saved result for that key;
  the CLI verifies the credential id and promotes the new bearer. Both bearer kinds are tested.
- **Alignment 7 (N2-2)** - `acknowledgement_required` is in the CLI's own code list (WP02's
  `internal/cli/client.go`); WP09 proves a real CLI write refused with it exits 2.
- **Alignment 10 (R1-11, N2-4)** - the offer names the intent by the roster selection handle;
  `attach` polls the waiting intent and renders the offer's choices (FR-004a).
- **Alignment 14 / D12 / Size budget** - `cli` is a shared budget (about 3,697 of 3,700 per the
  lead; `TestSizeGate` read 3,655 at `main` 8df45d9f). WP02 reports the honest, gofmt-normalised
  figure to the lead; **WP09 does not grow `internal/cli` or `cmd/agent-bus` until the lead
  confirms the cli gate** (T048). `api` gate is 1,500 (1,257 at 8df45d9f).
- **D12** - route table 28 to 36; the code-side pins `internal/api/routes_test.go` and
  `internal/cli/commands_test.go` move here. `controller.migrate` is local and adds no route.
- **Contract standard** - the eight operations are specified in
  `docs/design/slice-1-contracts/` (WP01's `surfaces.md`, `schemas/http/`, `schemas/cli/`,
  `vectors/`) and summarised in this mission's `contracts/slice-2-surfaces.md`. The code follows
  the contract; do not edit any contract file (STOP and ask the orchestrator).

Folded review criteria for WP09 (plan.md "WP criteria (folded findings)"):

1. Routes and commands (FR-022, FR-004a).
2. **R1-7, N2-3**: `api` derives the peer key from the accepted connection and answers `busy` on
   every authenticated route during lockout, with `Retry-After` equal to `retry_after_seconds`.
3. Receipt recheck (R1-13, FR-008).
4. **R1-9**: CLI lost-reply recovery replaying with the pending bearer, both bearer kinds.
5. The lead's confirmed cli gate before any cli growth.

The eight new operations (contracts/slice-2-surfaces.md):

| Operation | Route | Owner | Keyed |
|---|---|---|---|
| `session.offer` | POST `/v1/session/offer` | membership | yes |
| `session.cancel` | POST `/v1/session/cancel` | membership | yes |
| `governance.inspect` | GET `/v1/governance/inspect` | governance | no |
| `governance.status` | GET `/v1/governance/status` | governance | no |
| `program.configure` | POST `/v1/program/configure` | governance | yes |
| `program.status` | GET `/v1/program/status` | membership | no |
| `identity.renew` | POST `/v1/identity/renew` | identity | yes (lost reply replayed, R1-9) |
| `identity.list` | GET `/v1/identity/list` | identity | no |

## Owned files

Exactly the `owned_files` list in the frontmatter, copied verbatim from `wps.yaml`. In summary:

- `internal/api/**` **except** `internal/api/renew.go` and `internal/api/renew_test.go` (WP07's,
  the N1 edit), including the new `internal/api/lockout.go` and `lockout_test.go` and
  `internal/api/op/**`.
- `internal/cli/**` **except** `client.go`, `client_test.go`, `shapes.go`, `shapes_test.go`
  (WP02's), including the new `internal/cli/renew.go`, `renew_test.go`, `slice2.go` and
  `slice2_test.go`.
- `internal/wake/**` and `cmd/agent-bus/**`.

No sanctioned out-of-map edit exists for this WP. If the work needs a change in a server package
(`internal/identity`, `governance`, `membership`, `messaging`, `roster`), in WP02's cli files, in
`internal/storage`, in any contract file or in `internal/buildgate`: **STOP and ask the
orchestrator**. Do not stub anything in another WP's package.

## Branch Strategy

- Planning base branch: `feat/slice-2-join-governance`.
- Final merge target: `feat/slice-2-join-governance`.
- Execution worktrees are allocated per computed lane from `lanes.json`; the implement command
  below places you in the right one.
- Never move the mission branch by hand. Never rebase a lane: on "rebase before review", merge the
  mission branch into the lane (spec-kitty#7927).

Start with:
`spec-kitty agent action implement WP09 --agent codex --mission slice-2-join-governance-01M8MKZH`

Before any code, confirm the dependency WPs are merged into your lane and read their real
exported surfaces (names below marked "confirm at WP start" were not fixed when this prompt was
written).

---

### Subtask T042: Routes for the 8 new operations and the cross-owner wiring

**Purpose**: make the eight operations reachable and connect the real owners through the
interfaces each consumer declared (plan.md "Phase-5 workflow rules": consumers declare, WP09
wires).

**Steps**:

1. Read how routes are built. `internal/api/routes.go` `routes(ops []op.Op)` derives each path
   from the operation name (`noun.verb` becomes `/v1/<noun>/<verb with _ as ->`) and panics on a
   duplicate or an incomplete descriptor. `internal/api/wire.go` `wire(...)` builds the table as
   `slices.Concat(identityService.Ops(), governanceService.Ops(), memberService.Ops(),
   messageService.Ops(), rosterService.Ops(), managerService.Ops(), statusService.Ops())`. So the
   eight routes appear **when each owner's `Ops()` returns its descriptors** (WP04, WP05, WP06);
   WP09 verifies that, it does not hand-write descriptors for another owner's operation. Confirm
   at WP start that each owner's `Ops()` carries its new operations, and that `program.status`
   comes from `membership`'s `Ops()` and `program.configure` / `governance.inspect` /
   `governance.status` from `governance`'s.
2. Wire the real cross-owner interfaces in `wire(...)`, each next to the existing `SetIntents`,
   `SetCredentials`, `SetHolds` calls. The four interfaces (plan.md alignment 5, 6, 9; exact
   names and setter-or-`Deps` style: confirm at WP start from the consumer packages):
   - governance to membership: stale marking of affected acknowledgements (governance consumer;
     membership implements; WP05, WP06).
   - governance to messaging: commit one `instruction_changed` system message per affected live
     session (governance consumer; messaging implements; WP05, WP08).
   - membership to governance: the approved workspace-mapping lookup keyed by the authenticated
     base, project and workspace reference (membership consumer; governance implements; WP05,
     WP06).
   - messaging to membership: the acknowledgement-standing read used inside each gated write's
     transaction (messaging consumer; membership implements; WP06, WP08).
   Each new wiring gets a compile-time assertion in the `var (...)` block at the foot of
   `wire.go`, in the existing style (`_ governance.X = (*membership.Service)(nil)`).
3. Mind construction order. `governance.New` and `membership.New` currently reference each other
   through `Deps` and setters (`Policies: governanceService` in `membership.Deps`;
   `governanceService.SetIntents(memberService)`). Use the existing pattern (a setter on the
   consumer when the owner is built later); do not introduce an import cycle, and do not let
   `api` reach into a package's internals.
4. Update `internal/api/routes_test.go` `TestTransportTable`: the count pin `28` becomes `36`,
   and the table gains the eight rows with the contract's method and OK status. Confirm each OK
   status in WP01's `surfaces.md` Transport table (200 for a plain read or write, 201 only for a
   create such as `identity.register`). The table test fails on any route not listed, so the 36
   rows must be exact.
5. Check `internal/api/gate_registration_test.go` and `helpers_test.go` for tests that pin the
   family or operation set; update only what the new operations change.
6. Add an end-to-end wiring test in `internal/api` using the real `wire(...)` (as
   `TestTransportTable` does with `tempStore`): publish a revision 2 and assert the stale
   acknowledgement and the `instruction_changed` message appear in one transaction, and that an
   unmapped intent cannot mint. These prove the real interfaces, which the owners' fake-based
   tests could not.

**Files**: `internal/api/wire.go`, `internal/api/routes.go` (only if a descriptor rule changes),
`internal/api/routes_test.go`, `internal/api/gate_registration_test.go`,
`internal/api/helpers_test.go`, and the new integration test file `internal/api/wiring_test.go`
(real services, no fakes, for the four cross-owner wirings).

**Validation**: `go test ./internal/api/...` passes with exactly 36 routes; `go vet ./...`; the
compile-time assertions compile; no import cycle.

---

### Subtask T043: Lockout in api (R1-7, N2-3)

**Purpose**: answer `busy` for a locked peer on every authenticated route, before credential
verification, keyed per server-observed peer (FR-014, NFR-004).

**Steps**:

1. New `internal/api/lockout.go` (create) with a `peerKey(r *http.Request) string` that derives a
   **bounded, server-observed** key from the accepted connection: parse `r.RemoteAddr` with
   `net.SplitHostPort`, drop the port and any IPv6 zone, unmap an IPv4-in-IPv6 address
   (`netip.Addr.Unmap`), and for IPv6 reduce to the /64 prefix so a peer cannot mint unbounded
   keys by cycling addresses inside its own prefix (confirm the prefix rule against WP04's
   identity lockout shape and the `identity-lockouts` family key layout from WP01). Hash it to a
   fixed-size lowercase token (for example SHA-256, hex, truncated to the length WP01's
   `identity-lockouts` key layout allows). The key **must not** come from the `Authorization`
   header, any request header (including `X-Forwarded-For`), the body or the credential: it is
   the same for a peer across fresh connections and different invalid bearers (R1-7). A unix
   or unparsable `RemoteAddr` maps to one fixed bucket, never to an empty key.
2. Hold the key where `authorize` can reach it. `requestInput` (`internal/api/intake.go`)
   currently carries `authorization` and `retryKeys`; `readInput(r)` is the single place that
   sees the `*http.Request`. Add the derived key there (a `peer string` member) so
   `snapshot -> authorize` receives it without changing the `op.Op` contract.
3. In `internal/api/pipeline.go` `authorize`, **before** `h.app.Authenticator.Lookup(...)` and
   before the syntax checks on the header (so the answer is identical for every presented
   credential, including a missing or malformed header), call identity's lockout check with the
   peer key and the transaction time. The check lives in `internal/identity` (WP04); its exact
   name and return shape: confirm at WP start. It returns either admitted or locked with a
   `retry_after_seconds`. When locked, return `contract.Refuse(contract.CodeBusy)` with
   `RetryAfter` set to that value and data `retry_after_seconds` (see how `writeRefusal` in
   `server.go` already sets `Retry-After` from `refusal.RetryAfter`; confirm the data member name
   in WP01's `schemas/http` `busy` shape). The header and the member must be equal (N2-3); a test
   asserts it on a real response.
4. Count only authentication failures. When `Lookup` returns an unauthenticated refusal (missing,
   malformed or unknown bearer; the cases `authorize` already refuses with
   `CodeUnauthenticated`), record one failure for the peer key through identity's record call.
   That refusal must **commit** the counter: use the existing committing-refusal mechanism
   (`Refusal.Committing()`, as `authorize` already does for the join path) so the failed
   transaction does not roll the count back. A `forbidden`, `not_member`, `session_expired`,
   `request_invalid` or any other non-authentication refusal never counts, and a successful
   authentication does not count (whether it resets the window is identity's rule; follow WP04).
5. Cover **every authenticated route**: the check sits in `authorize`, which already runs for any
   `operation.Bearers != 0` route (health routes have `Bearers == 0` and stay unauthenticated, so
   they are not locked). Add a coverage test that enumerates `routes(...)` and, for each route
   with `Bearers != 0`, checks that a locked peer receives `busy` (this is the api side of
   WP01's coverage check; N2-3).
6. Tests in `internal/api/lockout_test.go` (create), driving a real `handler` over
   `httptest` with distinct fresh connections:
   - 5 wrong bearers inside the window from one peer, then a **valid** bearer from the same peer
     is `busy`, with `Retry-After` equal to `retry_after_seconds`, and the body identical for
     every presented credential (compare bytes);
   - a second peer (a different `RemoteAddr`) with a valid bearer stays admitted;
   - a non-authentication refusal (for example `forbidden`) does not advance the count;
   - expiry: a persisted counter older than the lock window admits again (write the counter with
     the store's test seam, not by sleeping);
   - the peer key is stable across connections and never contains the bearer (assert the stored
     key bytes do not include any presented secret: NFR-004).
7. Keep `lockout.go` small: `api` has a 1,500 gate (T048).

**Files**: `internal/api/lockout.go`, `internal/api/lockout_test.go`, `internal/api/intake.go`,
`internal/api/pipeline.go`, `internal/api/server.go` (only if the refusal header path needs it).

**Validation**: the lockout tests above pass; `go test ./internal/api/...`; response bodies carry
no bearer or retry key.

---

### Subtask T044: Receipt recheck (R1-13)

**Purpose**: a saved receipt for a gated write must not be released to a session whose
acknowledgement or grants have since gone stale (FR-008, R1-13).

**Steps**:

1. Read `internal/api/pipeline.go` `invoke` and `internal/api/retry.go`. For a keyed POST,
   `findRetry` returns a saved `*storage.Reservation` when the scope and key match, and
   `invoke` returns `replay(operation, call, retry, saved)` **before** `checkGrant` and before
   `operation.Handle`. `replay` itself calls `checkGrant` only. That is the gap: a replay of a
   previously successful `message.send` (or `message.reply`, `work.assign`, `work.begin`,
   `work.finish`) would be released with no standing check.
2. Add the standing check in `replay` (or just before it in `invoke`), for the five gated
   operations only (the gated set is exactly `message.send`, `message.reply`, `work.assign`,
   `work.begin`, `work.finish`; derive the set from the operation descriptors WP08 gave them if
   they carry a marker, otherwise a small name list in `internal/api`, confirm at WP start).
   The check calls `membership`'s standing read (the same read interface messaging uses inside
   the transaction, T042 wiring) for the call's session, asks whether the session's current
   grants include the operation's grant and its acknowledgement of the effective digest is
   current, and when not, returns `contract.Refuse(contract.CodeAcknowledgementRequired)` (the
   constant is WP01's, in `internal/contract/codes.go`) with the same data shape the in-
   transaction refusal uses (`governance inspect` as the next step, per WP08). Reads, `governance
   inspect` and `governance acknowledge` never go through it (no display or read operation ever
   returns this code).
3. The refusal must not consume or alter the reservation: `call.Tx.Replay(retry.scope, retry.key)`
   is what records a replay, so run the standing check before it and return the refusal without
   calling `Replay`. The refused request leaves the key free and the saved receipt intact, so
   re-acknowledging and retrying with the same key still returns the saved result.
4. Effective grants and digest are computed at authorization time (alignment 6, R1-14), so an
   exception's `valid_until` takes effect with no publish: do not cache the standing across
   requests; read it in the request's own transaction.
5. Tests (extend `internal/api/retry_test.go`, owned): commit a gated write under key K, make the
   acknowledgement stale (publish revision 2), replay K and expect `acknowledgement_required`
   with nothing written and the reservation unchanged; acknowledge, replay K and expect the saved
   result with `replayed` true; a different-body replay still returns `retry_key_reused` first
   (the existing order in `findRetry` is unchanged).

**Files**: `internal/api/pipeline.go`, `internal/api/retry.go`, `internal/api/retry_test.go`,
`internal/api/pipeline_test.go`.

**Validation**: the retry and pipeline tests above pass; a read replay is unaffected;
`go test ./internal/api/...`.

---

### Subtask T045: CLI commands for the 8 new operations (one grammar)

**Purpose**: each new operation has a command in the one grammar, with the envelope and exit
codes of the contract standard (FR-022); a real CLI write refused with `acknowledgement_required`
exits 2 (N2-2).

**Steps**:

1. **STOP gate**: do not start this subtask until the lead has confirmed the cli gate (T048).
2. Read `internal/cli/commands.go`: the `commands` slice of `define(operation, method, bearer,
   okStatus, keyed, specs, oneOf)` rows (option spec syntax in the comment on `define`: brackets
   optional, `...` repeat, `:` value placeholder, `|` alternatives). Routes are derived by
   `define` as `/v1/<noun>/<verb>`. `internal/cli/grammar.go` `parseArgs` matches a command by its
   path words and `request()` builds the body and query from each option's `member`.
3. Put the eight new `define(...)` rows in `internal/cli/slice2.go` (create) as one package-level
   `var slice2Commands = []command{...}` and make `commands` include them (a one-line change in
   `commands.go`, which WP09 owns: for example build `commands` with `slices.Concat`; confirm the
   chosen form compiles with the existing `commandFor` and `parseArgs`, which iterate `commands`).
   Take each command's option list, bearer kind and keyed flag from WP01's
   `schemas/inputs` and `surfaces.md` CLI table for the operation (confirm at WP start), and the
   contract's bearer:
   - `session offer` - operator or lead session (`sessionOrOperatorBearer`); keyed; takes the
     roster selection handle (N2-4) and the project; no machine label.
   - `session cancel` - the agent's base bearer (`baseBearer`); keyed; names the conversation.
   - `governance inspect` - session or operator, GET, not keyed.
   - `governance status` - GET, not keyed (project member or operator: bearer kind per the
     contract).
   - `program configure` - operator, keyed, takes the program directives export as a file
     (`export-file:F`, same decode path as `governance.plan`).
   - `program status` - GET, not keyed.
   - `identity renew` - keyed; handled by T046 (it needs special secret handling) but its
     `define` row and help text live here. Bearer kind: base or session (R1-8; confirm how the
     existing `bearerKind` enum expresses "base or session" and whether a new constant is
     needed; a new constant is a small edit in `commands.go`).
   - `identity list` - operator, GET, not keyed.
   The mapping of option name to body member follows `define`'s switch on option name; add a
   case only where the member differs from the option name with `-` as `_`.
4. Help and grammar: `internal/cli/help.go` renders from the `commands` rows; add help text only
   if help is hand-written for any row (read `help.go` first; `help_test.go` pins output).
5. Exit codes and envelope: nothing new in `render.go` is expected, since the CLI maps a reply's
   `code` to its exit through the shared table. For `acknowledgement_required` the exit is 2 by
   WP02's code-list edit in `client.go`; WP09's job is the real-write test below. If a refusal of
   a gated write still maps to `outcome_unknown`, that is a defect in WP02's list or the response
   shape: STOP and report, do not patch WP02's files. Note also the `busy` reply: confirm the
   CLI prints the `retry_after_seconds` and exit code the contract states.
6. `internal/cli/commands_test.go`: the `TestCommandTable` rows and the result-shape count pin
   (`len(resultShapes) != 28`) move with WP02's generated shapes. WP09 updates the command rows
   in the test for the eight new commands and the count to whatever WP02's generated map holds
   (28 existing result rows plus the new operations that have a CLI schema; confirm the number
   against WP01's `schemas/cli/`). Add the new rows to the request-member test
   (`TestRequestMembers`) so each option lands in the right body or query member.
7. `internal/cli/slice2_test.go` (create): one table-driven test per command with the fake
   transport used by the existing tests (`helpers_test.go`, `transport_test.go`): argument parsing,
   the exact request path, method, body and query, a usage error (exit 2 via `usage_invalid`) on a
   missing required option, and the retry-key behaviour for keyed commands (`--retry-key-file`,
   `--attempt`, `--discard` are added by `define` for keyed commands). Include the real-write case:
   a gated write (`message send`) against a fake server answering `acknowledgement_required`
   (HTTP 409) must render the code and exit 2, never `outcome_unknown` (N2-2).
8. Keep the added cli lines minimal; reuse `define`; no new helper if an existing one fits.

**Files**: `internal/cli/slice2.go`, `internal/cli/slice2_test.go`, `internal/cli/commands.go`,
`internal/cli/commands_test.go`, `internal/cli/help.go`, `internal/cli/help_test.go`,
`internal/cli/grammar.go` (only if a new option kind is unavoidable).

**Validation**: `go test ./internal/cli/...`; the size gate (T048) after the lead's confirmation;
every new command's `--help` renders; `agent-bus <cmd> --json` prints the shared envelope.

---

### Subtask T046: identity renew CLI with lost-reply recovery (R1-9)

**Purpose**: a dropped `identity renew` reply followed by a CLI restart must not strand the
holder with a server that has the new secret and a CLI that only has the old one (FR-015a).

**Steps**:

1. **STOP gate**: same lead confirmation as T045.
2. Study the existing durable machinery you must reuse, not copy: `internal/cli/bearers.go`
   (`bearerStore` with `Operator`, `Base`, `Session` entries and the `Pending []pendingEntry`
   list, file `bearers.json`, `withBearersLockedThen`), `internal/cli/secrets.go`
   (`prepareSecret` generates the secret with `GenerateSecret()`, appends a `pendingEntry`
   **before** sending, records `bearer_sha256` in the attempt body, then `promote(reply)`
   publishes the pending bearer on success), `internal/cli/attempts.go` (`executeWrite`,
   `writeRun`, the durable attempt record holding the retry key and the original body), and
   `internal/cli/recovery.go` (`replay`, `ReplayAttempt`, `verifiedRotation`, which already
   recover a rotated session bearer). Renew should follow the same pending-then-promote shape.
3. `internal/cli/renew.go` (create). The sequence for `identity renew`:
   1. Generate the new secret; **persist it durably as a pending entry, together with the
      attempt (retry key and body, including the new hash member `bearer_sha256`), before any
      byte is sent**. The new secret is never in the request body or any output (NFR-004): the
      body carries only the hash the server will store, as `identity.register` and `session.join`
      already do.
   2. Send the request authenticated with the **current** bearer (the target comes from
      authentication; R1-8). Which stored entry is the current bearer depends on the caller:
      the base entry or the session entry for the conversation named by `--conversation`.
   3. On success: verify the reply's credential id equals the id of the stored entry being
      renewed, then promote the pending bearer into that entry (replace the secret, keep the
      id/session/agent), drop the pending entry and settle the attempt.
   4. On an unknown outcome (reply lost, timeout, kill after the write): leave the pending entry
      and the attempt in place. **On restart** (the next `identity renew --attempt`, or any
      command that sweeps attempts; confirm how `executeWriteMode` resumes an unresolved attempt
      and follow it), replay the renewal **authenticated with the pending new bearer** (the old
      one is already `unauthenticated` if the server committed) and the **original retry key and
      body**. The server returns the saved result for that key; verify the credential id as in
      step 3, then promote. If the server instead answers `unauthenticated` for the pending
      bearer **and** the old bearer is still accepted, the renewal never committed: replay with
      the old bearer and the same key and body (the key is still free) and then promote. Anything
      else (a credential id mismatch, a different code): stop with the contract's error, keep the
      pending entry, do not promote and do not delete.
   5. A pending secret is never deleted by the sweep while its attempt record exists (the
      existing `sweepPending` rule: drop only when no attempt file remains).
4. Both bearer kinds: the base renewal updates `st.Base.Bearer`; the session renewal updates the
   `sessionEntry` for the conversation. The operator and registration bearers are not eligible
   (R1-8: a live base credential and a live session credential renew themselves only); a CLI
   attempt with only an operator bearer fails with `forbidden` from the server, so the CLI sends
   it as the contract directs and renders the code.
5. Reuse `verifiedRotation`'s check style for the credential id comparison; add as little new
   code as possible (cli budget). If the existing `prepareSecret` can take a new `case
   "identity.renew":` that sets `p.Kind` and the target, prefer that and keep `renew.go` to the
   replay and promote logic; confirm at WP start.
6. Tests in `internal/cli/renew_test.go` (create), using the fake transport and the durable
   directory helpers in `helpers_test.go`:
   - base credential: send, drop the reply (transport error after the last byte, as the sent hook
     models), "restart" (new `Client` over the same `Local`), replay with the pending bearer, id
     verified, new bearer promoted, old bearer gone, pending gone;
   - session credential: the same, for the conversation's session entry;
   - the server never committed: old bearer still valid, replay with the old bearer and the same
     key and body, then promote;
   - credential id mismatch: no promotion, pending retained;
   - crash points: kill between pending-write and send, and between send and promote, using the
     existing `published(step)` seams in `attempts.go` (read them; add a step name only if
     needed);
   - no secret or retry key in stdout, stderr, JSON output or logs (NFR-004).

**Files**: `internal/cli/renew.go`, `internal/cli/renew_test.go`, `internal/cli/secrets.go`,
`internal/cli/attempts.go`, `internal/cli/recovery.go` (only the smallest edits that route
`identity.renew` into the existing pending-and-promote path), `internal/cli/bearers.go`.

**Validation**: `go test ./internal/cli/...` including the new tests under `-race` on Unix;
`internal/cli/durable_unix_test.go` still passes; Windows build (`durable_windows.go`) still
compiles (`GOOS=windows go vet ./internal/cli/...`).

---

### Subtask T047: wake attach polls the waiting intent and renders an offer's choices (FR-004a, R1-11)

**Purpose**: a waiting agent learns of an offer without being told out of band: `attach` polls
the agent's waiting intent and shows the offer's choices with their exact commands.

**Steps**:

1. `internal/wake` has its own gate (1,900; 882 now), so this subtask does not wait for the lead
   unless it needs an edit in `internal/cli`. Prefer none; an `internal/cli` edit is cli growth and
   needs the lead's confirmation first (T048).
2. Read `internal/wake/supervisor.go`. `supervisor.join(ctx, state)` calls `AttachJoin` and parses
   `joinResult` (`Intent{ID, State, Scope}`, `Choices []struct{ Command *string }`, `Policy`);
   the `choices` already carry commands (`Command *string`), and an intent that is waiting for
   the operator is where the loop ends today. Read the rest of `join` (it handles
   `awaiting_acknowledgement` and renders choices through `s.peer.notify`/`s.log` after line 140)
   and `internal/wake/poller.go` for the existing interval/timing machinery (`s.intervals`,
   `s.second`).
3. Add polling of the waiting intent: while the join reply says the intent is waiting (the
   waiting state name is WP06's; use the constant or schema enum value, confirm at WP start),
   repeat the join-status read at the existing poll cadence (`s.second`, so tests with a short
   second stay fast), stop on context cancellation, and stop when the intent leaves the waiting
   state. The read is `session.join` replay or `session.status` as the WP06 contract says; reuse
   the existing `attachClient` interface methods (`AttachJoin`, `AttachRecover`, `Call`); a new
   interface method is a `wake`-local edit (the interface is declared here, in `supervisor.go`).
4. When the intent is `offered`, render its `choices` with their **exact commands**: each choice
   (accept, decline) has a `command` string from the server (surfaces.md, `choice_required`);
   print it unchanged through the same output path used for the other choices (the existing
   notification/log writer; do not paraphrase or rebuild the command locally, and never echo a
   secret). `choices` commands fit CR-6's 400-character limit by contract. When the state moves
   to `awaiting_acknowledgement` or the offer is declined or cancelled, continue or stop as the
   existing state machine does (join-intent machine in `docs/design/state-machines.md`,
   WP01-owned; read it).
5. Keep the readiness and the 1,900 gate in mind: this is about 80 lines (plan.md "Size budget").
6. Tests: `internal/wake/attach_test.go` / `supervisor_test.go` with `fakes_test.go`'s fake
   client: waiting then offered renders both commands exactly; offered then accepted continues to
   acknowledgement; declined returns to available and keeps polling or exits per the contract;
   cancelled stops cleanly; context cancel stops the poll with no goroutine left (the existing
   tests use `-race`); a vector accepts from the displayed command (the managed vector is WP10's
   proof; the unit test pins the rendered text).

**Files**: `internal/wake/supervisor.go`, `internal/wake/attach.go` (only if the entry flow
changes), `internal/wake/attach_test.go`, `internal/wake/supervisor_test.go`,
`internal/wake/fakes_test.go`.

**Validation**: `go test -race ./internal/wake/...`; the wake size gate stays under 1,900.

---

### Subtask T048: cli size, shared budget gate

**Purpose**: `cli` (`internal/cli` plus `cmd/agent-bus`) is a **shared** budget with slice 5:
gate 3,700, lead's figure about 3,697, `TestSizeGate` read 3,655 at `main` 8df45d9f. This
subtask is the guard, not a feature.

**Steps**:

1. Before T045 and T046, read WP02's recorded gofmt-normalised cli figure and the lead's answer
   (the orchestrator relays it; do not act on any relayed ruling you cannot see on the mission
   record or in the orchestrator's message to you).
2. If the lead has not confirmed the cli gate, or the figure leaves less room than the work needs
   (plan.md estimates about 350 lines for 8 commands and renew replay, less N7's saving):
   **STOP and report** to the orchestrator with the measured figure. Do not trim behaviour, do
   not move code into another component to dodge the gate, and do not edit
   `internal/buildgate`.
3. Measure at the end of each cli subtask with
   `go test -count=1 -v -run TestSizeGate ./internal/buildgate` and record the cli and api
   figures in the commit message or the mission record. `api` gate is 1,500 (1,257 now; plan
   estimate about 1,417, minus 5 for N1): stop and report before passing it.
4. Prefer deletion and reuse: `define` rows are one expression each, and generated shapes (WP02)
   replaced the hand-copied ones.

**Files**: none beyond the T042 to T047 files.

**Validation**: `TestSizeGate` green for api, cli and wake; the final figures reported to the
orchestrator.

---

## Acceptance commands

```
go vet ./...
go test ./...
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test -count=1 -v -run TestSizeGate ./internal/buildgate
go run ./cmd/hygiene
```

WP-specific:

```
go test -race ./internal/api/... ./internal/cli/... ./internal/wake/...
GOOS=windows go vet ./internal/cli/... ./internal/api/... ./internal/wake/... ./cmd/agent-bus/...
```

`gofmt -l .` must print nothing; `go run ./cmd/hygiene` runs before push.

## Size budget

Measured with `TestSizeGate` (non-test `.go` lines), plan.md "Size budget":

| Component | Now (8df45d9f) | This WP adds (est.) | Gate |
|---|---|---|---|
| api | 1,257 | about 160 (8 routes, lockout precheck and peer key, receipt recheck; minus 5 for N1) | 1,500 |
| cli (`internal/cli` and `cmd/agent-bus`) | 3,655 (lead's shared figure about 3,697) | about 350 (8 commands, renew replay), minus N7's saving | 3,700, **shared** |
| wake | 882 | about 80 | 1,900 |

Stop and report to the orchestrator before passing any gate. **cli is a shared budget: any cli
growth needs the lead's answer first** (T048). If the work does not fit, STOP and report; do not
exceed the gate to finish.

## Definition of Done

- All seven subtasks recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`
  (event-sourced, not a checkbox): T042, T043, T044, T045, T046, T047, T048.
- 36 routes pinned in `internal/api/routes_test.go`; the new rows in
  `internal/cli/commands_test.go`; the real-owner wiring proven by an integration test, not only
  by fakes.
- Lockout: a locked peer is `busy` on every authenticated route, before verification, with
  `Retry-After` equal to `retry_after_seconds`; a second peer stays admitted; only authentication
  failures count; the peer key is server-observed, bounded and not derived from the bearer.
- Receipt recheck: a replay of a gated write after a stale acknowledgement returns
  `acknowledgement_required`, leaves the reservation intact, and succeeds after re-acknowledging.
- A real CLI gated write refused with `acknowledgement_required` exits 2.
- `identity renew` lost-reply recovery passes for a base and a session credential, with no secret
  in any output.
- `attach` renders an offer's choices with their exact commands.
- Acceptance commands green; sizes under the gates with the lead's confirmed cli figure recorded.
- No file outside the owned list is touched; no contract file, `docs/design/contract-standard.md`
  or `target-design.md` edit; no new Go module; public-repo hygiene (placeholders such as
  `bus.example.test`, no secrets, tokens, tailnet names or IPs in tests or fixtures).
- Commits use `spec-kitty agent safe-commit` (or the runbook's commit command) with each path as
  a separate argument.

## Risks

| Risk | Handling |
|---|---|
| cli over its shared gate | T048 stop gate; lead confirms before T045 to T047 growth; report the figure. |
| Peer key derivable from attacker-chosen input (forwarded headers, bearer) | Key from `RemoteAddr` only; test that fresh connections and different bearers share one key. |
| Failed-auth count rolled back with the refusal | Committing refusal for the unauthenticated case; test the count persists. |
| Lockout blocks health or readiness | Health has no bearers and is not checked; test it. |
| Replay releases a stale write | Standing check before `Replay` in the same transaction; reservation untouched on refusal. |
| Renew replay promotes the wrong credential | Verify the credential id before promoting; keep the pending entry on mismatch. |
| Owner interface names differ from this prompt | Marked "confirm at WP start"; read the consumer packages; STOP if an interface is missing. |
| Import cycle from the cross-owner wiring | Consumers declare interfaces; `wire.go` is the only package that sees both sides. |
| A needed edit in another WP's file | STOP and ask the orchestrator; no stubs, no edits outside the owned list. |

## Reviewer Guidance

The Claude Sonnet per-WP reviewer checks:

1. Owned files only; none of WP02's, WP07's or any server package's files touched; no contract
   or design-doc edit.
2. This WP's tests need only its declared dependencies (WP02, WP04, WP05, WP06, WP07, WP08); a
   test that needs WP03, WP10 or an undeclared WP is a defect.
3. Lockout (R1-7, N2-3): the key comes from the accepted connection only; the check precedes
   credential verification and header-syntax checks; every authenticated route is covered; a
   second peer is admitted; only authentication failures count and the count commits;
   `Retry-After` equals `retry_after_seconds` on a real response; no bearer in the stored key.
4. Receipt recheck (R1-13): runs for exactly the five gated writes, before the reservation is
   replayed, in the request's transaction; no cache; reads and acknowledge unaffected.
5. Wiring (T042): all four cross-owner interfaces have compile-time assertions; 36 routes;
   the integration test uses the real services.
6. Renew (R1-9): pending secret durable before send; replay with the pending bearer, original
   key and body; id verified before promotion; both bearer kinds tested; no secret in output
   (NFR-004); operator and registration bearers not promoted.
7. `acknowledgement_required` through a real CLI write exits 2, never `outcome_unknown` (N2-2).
8. `attach` shows the server's choice commands unchanged and stops on cancel.
9. Sizes: api, cli and wake figures recorded; cli growth only after the lead's confirmation.
10. Acceptance commands pass, including offline validate, the Windows vet and hygiene.
