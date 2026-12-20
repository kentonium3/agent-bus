# Implementation Plan: Go status line

**Branch**: `kitty/mission-go-statusline-01MAAR8K` (target `feat/go-statusline`) | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/go-statusline-01MAAR8K/spec.md`

## Summary

Add `agent-bus statusline`, a local CLI command that reads Claude Code's status-line JSON on stdin, takes `session_id` as the conversation ref, and prints one line. "Not joined" and "joining" come from the local bearer store with no network call. A joined session's presence and wake readiness come from one new GET operation, `wake.self`. That operation is a `PureRead`: it reads only the caller's own records in a read-only transaction and never renews the lease. The frozen contract gains the operation, the command and a named exception to the read-renewal rule.

## Engineering Alignment

Agreed with the lead on 2026-12-20 (m-iervwk00nuxb72qlh3hnb667os, m-6e8qkb0q9hjnmucfc480eqmp41):

- The brief named `op.RenewNever`, but that policy is consulted only for POSTs. A session-bearer GET renews the lease at authorization unless the operation is `PureRead` (internal/api/pipeline.go:94 and :305, op.go:100). The frozen text requires this (slice-1 surfaces.md:402-412). So the status line uses a new `PureRead` GET scoped to the caller, and the renewal paragraph gains a named exception.
- Rejected alternatives:
  - An operator-bearer read: seats do not hold one.
  - A no-renew flag on `wake.status`: it would change an existing frozen operation.
  - Local state only: it cannot report presence or wake readiness, and it would show a dead seat as joined.
- Tests must prove that the lease does not move, and that a polled seat still lapses on schedule.
- The operation touches only the caller's own records, and the spec states the polling load.

## Technical Context

**Language/Version**: Go 1.27.4 (go.mod `go 1.27.4`)
**Primary Dependencies**: Go standard library only, with no new modules. The existing internal packages are `internal/api` (pipeline), `internal/api/op`, `internal/status` (wake operations), `internal/membership` (session gate), `internal/cli` (client, commands, local handlers) and `internal/contracttest` (gates).
**Storage**: the existing embedded store. The new operation runs in a read-only `View` transaction (`PureRead`).
**Testing**: `go test`. HTTP pipeline tests in `internal/api` use the real handler, as in `TestReadRenewalPreservesSessionLastChange`, and the sweep-clock fixtures in `handover_sweep_clock_test.go`. The `internal/status` unit tests, `internal/cli` table tests for the line, the contract gates (`TestFreezeRows`, frozen IDs, catalogue), and the slice-4a wake vectors.
**Target Platform**: Linux, macOS and Windows clients, matching the CI matrix.
**Project Type**: single Go module (CLI plus controller).
**Performance Goals**: one request per status-line run, a 2 s response timeout, a single attempt, and completion within 2.5 s when the controller is unreachable.
**Constraints**: never renew or write. Exit 0, one line of at most 80 characters, nothing on stderr. No secrets in output.
**Scale/Scope**: about one request per assistant message per joined seat (debounced at 300 ms), plus occasional rate-limit or cache-expiry runs even when idle, plus 1/N per second with `refreshInterval` N. A handful of seats per bus.

## Charter Check

- **Review rule (charter.md section 5)**: the reviews at post-plan, each WP and post-merge are cross-vendor (Codex), at the implementer's tier or higher. Each brief names the no-renew property and the caller-only scope. Sonnet reviews are extras only. Pass.
- **Lean rule (lean-delivery@1)**: the change adds one small operation, one command and the contract text they need. There is no new configuration surface: the timeout is fixed at 2 s and there is no flag. Pass.
- **Design rules / frozen contract**: every contract change carries a freeze row and pin, and the frozen-ID and catalogue gates must stay green. Pass, with a freeze delta (see IC-03).
- **Public-repo hygiene**: no host names, tokens or paths in the PR. The `statusLine` setting in the PR body uses `$HOME`-relative install paths. Pass.

## Design

Revised 2026-12-20 after the post-plan review. The record is at the end of this file.

1. **Operation `wake.self`** (internal/status). `GET /v1/wake/self`, bearers: session only, OK 200, `PureRead: true`.
   - The request shape is a closed empty object, and any query member is refused as `request_invalid`. The only subject is `c.Principal.SessionID`, so no selector exists that could reveal another session.
   - The handler makes two point reads: `s.deps.Wake(tx, caller)` for presence and `s.Readiness(tx, caller, now)`. Data is `{"presence", "readiness": ReadinessView|null}`, with an explicit `Scope{Project}`; on the wire the scope carries `origin` and `project`. Liveness needs no state field: a successful authorization already means the session is live (`idle` or `working`). The gate refuses `left` and `retired` with `not_member`, and a passed lease with `session_expired`, before the handler runs (membership/sessions.go:190-230).
   - **Write boundary (P1)**: the operation writes no session, lease or client-visible state. The pipeline's authentication bookkeeping (recording an unknown bearer, clearing earlier failures) and telemetry apply to it as to every request (pipeline.go:155, observe.go:14) and are unchanged.
2. **Expired lease in a read-only transaction.** Proven by the Sonnet post-plan experiment on `seat.status`, a session-bearer PureRead: past the deadline it returns 401 `session_expired`, and the store generation is unchanged. The gate returns a non-committing refusal when `!tx.Writable()`, and the sweep owns the lapse. Pinned again for `wake.self` in IC-01.
3. **Command `statusline`** (internal/cli). These are two separate definitions:
   - **Private GET descriptor `wake.self`** with a validated result shape, so `acceptReply` accepts a real 200 (client.go:269). Its result-shape entry raises the `TestCommandTable` result-shape count from 50 to 51.
   - **Public local command**: dotted local operation ID `status.line`, with its path special-cased to `statusline` as `seat.start` is to `start` (commands.go:280). No options except the global `--json`. Its row raises the public table from 65 to 66.
   - **Input**: the handler wraps its raw stdin in `interruptibleReader` itself, because local handlers receive raw stdin (render.go:47; precedent hosted_attach_integration.go:86). The read is capped by `io.LimitReader` at 64 KiB plus 1 byte. Strip a leading UTF-8 BOM and surrounding whitespace, then decode exactly one JSON object; trailing data counts as malformed. Only `session_id` is used, and it must match the conversation-ref grammar (bearers.go:53).
   - **Local state**: the established session-entry lookup (`store.sessionFor(ref)` with the tuple check, attempts.go:295-318). The labels (project, role) and the bearer come from that one validated entry. The destination is `connectTarget(cfg, endpoint, &store.tuple())`, so the bearer is sent only to the origin, hat and trust root it was provisioned for. Precedence:
     - a session entry gives the remote call;
     - otherwise a pending join gives `joining <project>`, or `joining` when the join has no project yet;
     - otherwise `not joined`.
     A tuple mismatch or an unreadable endpoint sends nothing and prints `bus unreachable`. No locked bearer path is used.
   - **Remote state**: exactly one `callTarget`, with no `callWithRotation`. A child `context.WithTimeout(ctx, 2*time.Second)` bounds the whole call (dial, TLS, write and read), and the target timeout is also 2 s, as `RootReady` does both (ready.go:24-29). Outcomes:
     - OK gives `· <presence> · wake ready` when `readiness.value == "ready" && readiness.fresh`, otherwise `· <presence> · wake not ready`. Presence is allowlisted (`idle` or `working`); any other value is treated as `response_invalid`.
     - `session_expired`, `not_member` or `unauthenticated` gives `· not live`. On `unauthenticated` the handler also writes the back-off marker (FR-010, data-model.md). While a matching marker is younger than 5 minutes, no request is sent and the line is `· not live`.
     - Anything else (`bus_unreachable`, `interrupted`, `response_invalid`, `internal_error`, a deadline) gives `· bus unreachable`.
   - **Output**: fixed text built only from allowlisted values and the validated local labels. Raw stdin, remote messages and transport errors are discarded, and nothing goes to stderr. Human mode uses `TextOutput()`. `--json` returns an envelope whose data holds only `{"line"}`, with a CLI response schema. The handler never returns an error, so exit is 0. The line is capped at 80 runes: truncate project, then role, with `…`, and keep the status suffix whole.
4. **Load.** One GET per joined-session run, and zero for `not joined`, `joining`, a tuple mismatch and an active back-off. Claude Code runs the command at start or resume and on events (mainly each assistant message), debounced at 300 ms. Rate-limit and cache-expiry events can also trigger a run while the operator is idle. The last line shown stays until the next completed run. A `refreshInterval` of N adds 1/N per second.
5. **Contract text** (the freeze delta, IC-03):
   - **slice-1**: a `surfaces.md` command-table row for `agent-bus statusline`, plus the renewal-paragraph exception "`wake.self` is a pure read: it renews no session and writes no session or lease state". A `freeze.md` row D94, and the regenerated freeze-row pin.
   - **slice-4a**:
     - `surfaces.md`: an operation-table row and a `wake.self` section with the refusals (`unauthenticated`, `session_expired`, `not_member`, wrong-kind `forbidden`, `request_invalid`, `busy`), plus the command text.
     - `schemas/http/wake.self.request.schema.json` and `.response.schema.json`, with a scope that requires `origin` and `project`.
     - `schemas/cli/status.line.response.schema.json`.
     - Vectors covering own success, `busy`, an extra-member refusal, an expired caller, a departed caller, and caller isolation (a foreign and a missing session id as a query member get identical `request_invalid`).
     - The vector-index rows, the sorted frozen IDs and the active IDs.
     - `catalogue.json` needs no change: there are no new codes or warnings.
   - **slice-5**: add `wake.self` to the request-log and controller-status operation enums, and update the affected slice-4b pins.
   - **design docs**: split `statusline` out of target-design.md:992 to `agent-bus statusline`, and mark docs/roadmap.md:25 delivered.
6. **PR body**: for each supported install layout, a copyable and correctly quoted `statusLine` block with no `refreshInterval`. The Windows block uses the `.exe` path with spaces quoted. The body also carries the load estimate, and the PR reviewer checks each block. Host settings are not changed.
7. **Size budgets.** CLI and API are at their caps, and status has 13 lines of headroom. Measure each touched component, and raise a cap only by the measured amount, with a comment in internal/buildgate/gates_test.go as the earlier raises have.

## Project Structure

### Documentation (this mission)

```
kitty-specs/go-statusline-01MAAR8K/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/wake-self.md
└── tasks.md            (from /spec-kitty.tasks)
```

### Source Code (repository root)

```
internal/status/            wake.self operation (new file wake_self.go) and its tests
internal/api/               wiring (if ops are listed there); renewal and lapse pipeline tests
internal/cli/               commands.go entry, statusline handler (new file statusline.go), tests,
                            commands_test.go table update
internal/buildgate/         measured cli size budget raise, if needed
docs/design/slice-4a-contracts/  surfaces.md, catalogue.json, schemas/http, vectors
docs/design/slice-1-contracts/   surfaces.md renewal paragraph, freeze.md D94
internal/contracttest/gates/testdata/freeze-rows.txt
docs/design/target-design.md, docs/roadmap.md
```

**Structure Decision**: the existing module layout. The operation goes beside `wake.status` because it reads the same records. The command goes in the CLI package beside the other local handlers.

## Complexity Tracking

No charter violations.

## Implementation Concern Map

### IC-01 — Non-renewing self read

- **Purpose**: give a seat its own presence and wake readiness without renewing or writing session state.
- **Relevant requirements**: FR-006, FR-007, NFR-001, NFR-005, C-002.
- **Affected surfaces**: internal/status (new operation and its tests), internal/api (op registration if listed there, and pipeline tests), slice-4a and slice-5 contract files for the operation, the slice-1 renewal exception and D94.
- **Sequencing/depends-on**: none.
- **Risks**:
  - One real-pipeline test must poll across deadline D, check the stored deadline directly, and see the sweep lapse the session at D.
  - A seeded prior-failure case shows the agreed write boundary: bookkeeping may write, while the session and lease records stay byte-identical.
  - Run the contract gates early, because the vector coverage rules demand success and `busy` per operation.
  - `TestTransportTable` (internal/api/routes_test.go) needs a `wake.self` GET/200 row, raising the route count from 51 to 52.
  - The slice-5 enum change moves two slice-4b pins: the request-log schema and the HTTP controller-status schema.

### IC-02 — Status-line command

- **Purpose**: turn Claude's stdin and local plus remote state into one honest line in bounded time.
- **Relevant requirements**: FR-001 to FR-006, FR-008 (the command-table row and CLI schema), NFR-002 to NFR-004, C-001.
- **Affected surfaces**: internal/cli (commands.go, the private descriptor and the public command, render.go handler registration, new statusline.go, tests, commands_test.go counts), cmd/agent-bus dispatch if needed, internal/buildgate.
- **Sequencing/depends-on**: IC-01 (operation name and result shape).
- **Risks**:
  - The timing test must spend about 0.75 s establishing TLS, then withhold the response. That distinguishes the aggregate context deadline from per-phase timeouts alone, which a quick handshake would not. Assert under 2.5 s.
  - An open stdin pipe whose writer never closes must not hang the run.
  - Back-off: one `unauthenticated` reply, then a second run sends zero requests, and a new session ID clears it.
  - A real success envelope is needed in the line tests, so an invented state cannot pass.
  - The mismatched-hat case must send zero requests and print no credential on either stream.

### IC-03 — Design text and rollout

- **Purpose**: keep the design documents current and give Kent the exact setting.
- **Relevant requirements**: FR-008 (target-design and roadmap), FR-009.
- **Affected surfaces**: docs/design/target-design.md, docs/roadmap.md, PR body.
- **Sequencing/depends-on**: IC-01, IC-02.
- **Risks**: Windows quoting in the setting block.

## Known limitations

- A hand-joined session whose ref differs from Claude's `session_id`, and a forked or cleared session, show "not joined". This was accepted by the lead.
- Presence is the server's stored presence, as of the last write by the seat. The line does not ask the provider anything.
- The 2 s timeout is fixed, with no flag (lean rule).
- A bearer that the bus no longer knows (after a store reset or restore) counts toward the loopback lockout. FR-010 limits the status line to one failure every 5 minutes. The rest belongs with bearer recovery.
- During a bearer rotation, the stored bearer can read as `unauthenticated` for one run, so the line shows `not live` until the next run.

## Post-plan review record (2026-12-20)

| Reviewer | Model | Role | Verdict |
| --- | --- | --- | --- |
| Codex | gpt-6.2-astra, reasoning high, read-only | Cross-vendor review that counts | Reject: 7 blockers, 2 notes |
| debugger-debbie brief | Claude Sonnet 5.5 (general-purpose agent; the named agent type is not installed on this host) | Extra | Approve with changes |

Every finding is folded into Design, the concern map, the spec and these limitations:
- **Write boundary.** Scoped to session, lease and client-visible state, from the lead's brief; the lead was told.
- **Live-state branch.** Replaced: success means live, and presence is allowlisted.
- **No-scan boundary.** Limited to the handler.
- **Bounds.** A context deadline plus a cancellable stdin read.
- **Destination.** The credential and labels are bound to one tuple-validated entry.
- **Definitions.** Two separate definitions, with the table counts adjusted.
- **Contract artifacts.** The full gate list.
- **Joining.** Two wordings, and a session takes precedence.
- **Rollout.** Settings for each layout, and the load wording.
- **Lockout.** Mitigated by FR-010, a 5-minute local back-off after the first `unauthenticated` reply (lead, 2026-12-20). The rest is recorded as a limitation.

**Round 2** (Codex, 2026-12-20): approve with changes, 6 notes, all folded in:
- precise P1 wording in the contract sketch
- the handler wraps stdin itself
- a timing test that spends 0.75 s in TLS
- exact `unknown_member` refusals and the inherited outcomes
- the `TestTransportTable` route row
- idle-load wording

The back-off (FR-010) was added after round 2 at the lead's request. The WP review must check it specifically.

The debbie experiment confirmed that the read-only expiry path refuses with the generation unchanged.
