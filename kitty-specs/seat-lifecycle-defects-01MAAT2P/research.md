# Research: Seat lifecycle defects

**Date**: 2026-12-20. **Base**: `main` at `1e2e6f27`.
**Method**: read-only code research by Codex (codex exec, read-only sandbox, no Go toolchain on the host, so nothing was compiled or run), followed by targeted reads by the planner. Citations are repo-relative `path:line` at the base commit. "Verified" means read in code; "inferred" means reasoned from code without running it.

## R-1 What seats acknowledge today (FR-001)

**Verified.**
- `policyDigests` hashes canonical JSON of `schema_version`, `project`, the entire `expiry`, and one `role` (role digests) or all `roles` (project digest). Export v2 adds non-empty `exceptions` and `programs`. `internal/governance/digest.go:10-39`.
- `expiry` holds `session_lease_seconds`, `heartbeat_seconds`, `retirement_seconds`, `observation_interval_seconds`, `handover_lease_seconds`, `join_intent_seconds`, `launch_join_seconds`, `stall_not_begun_seconds` and optional `stall_inactive_seconds`. `internal/core/types.go:69`.
- Sessions acknowledge the effective role digest: the shared fields plus the role after live exceptions modify its grants, with programs removed. `internal/governance/source.go:23`, `internal/governance/exceptions.go:32`, `internal/membership/wiring.go:32`.
- Republication computes each session's effective digest, marks mismatches stale (`MarkStale`), then sends `instruction_changed`, deduplicated by `ack.Digest != digest && ack.NotifiedDigest != digest`. `internal/governance/publish.go:135-192`, `internal/membership/standing.go:96`.
- The project digest is also the operator's approval digest: `if compiled.ProjectDigest != req.ApprovedDigest`. `internal/governance/publish.go:89`.
- The program directive digest covers `program`, `projects`, `directives` and `role_filter` and holds no timers. `internal/governance/programs.go:24-62`.

**Conclusion.** Any timer change alters every role digest, so every seat is told its instructions changed (#231 d3, confirmed). The program half of FR-001 already holds; it needs a ratchet test only.

**Decision (AD-1, AD-2).** Drop `expiry` from the role and effective digests only. Keep the project digest whole.
- *Alternative*: drop `expiry` from every digest. Rejected because the approval digest would stop binding timers, so an operator could approve one set of timers and publish another.
- *Alternative*: also drop `limit`, `capacity` and `needs_approval`. Deferred: the assignment names timers, and these change rarely.

## R-2 Migration for the formula change (FR-001, NFR-002)

**Inferred.** Every stored acknowledgement holds an old-formula digest. After the change, none matches, so every seat would read as stale once. Under AD-4 that no longer blocks anything, but it would still raise a warning on every read until each seat re-acknowledges.

**Decision (AD-3).** Add a store migration. For each acknowledgement whose stored digest equals the old-formula effective digest for its scope at the current policy, rewrite it to the new-formula digest. Leave every other acknowledgement as it is. The migration is idempotent. Source: `docs/design/contract-standard.md:682` (persisted semantic changes require migration).
- *Alternative*: let everyone re-acknowledge once. Rejected because it repeats #231's harm (one forced acknowledgement round) as a side effect of fixing it.
- *Note (lean)*: an acknowledgement record the migration cannot parse is left unchanged and logged. The seat re-acknowledges.

## R-3 Where stale standing refuses or hides today (FR-002, FR-003, FR-005)

**Verified.**
- Caller gate: `requireStanding` returns `acknowledgement_required` for the calling session on `message.send`, `message.reply`, `work.assign`, `work.begin`, `work.finish` and `work.defer`. Receipt replay rechecks the first five. `internal/messaging/gate.go:10`, `messages.go:322`, `messages.go:508`, `work.go:69`, `work.go:153`, `work.go:294`, `defer.go:27`, `internal/api/retry.go:95`.
- Assignee gate: `work.assign` checks assignee eligibility, and staleness adds `acknowledgement_not_current`. The refusal carries only `{"reasons": reasons}`, with no session, digest or scope. `allow_not_wake_ready` does not waive it. `internal/messaging/work.go:75`, `internal/roster/eligibility.go:82`, `internal/messaging/work_test.go:550`.
- Project inbox: a stale project acknowledgement does **not** filter project messages; eligibility applies only to program conversations. `internal/messaging/read.go:29`, `read.go:70`, `messages.go:614`.
- Program scope: eligibility needs current project standing and a matching program acknowledgement. It filters program inbox deliveries, returns `not_found` for inaccessible deliveries and acknowledgements, excludes send recipients and reply authors, and refuses program history with `acknowledgement_required`. `internal/messaging/program_access.go:36`, `program_access.go:82`, `deliveries.go:135`, `ack.go:38`, `ack.go:55`, `messages.go:398`, `messages.go:559`.
- Roster: stale candidates become excluded entries with only `{session, reasons}`. `internal/roster/roster.go:58`, `roster.go:107`.
- Wake: the channel supervisor applies no standing filter (`internal/wake/` has no standing check outside the enrolment acknowledgement flow).

**Inferred, for the 12-18 incident (#231 comment).** The seat was woken and could read project messages, but any reply was refused for its own stale acknowledgement by `requireStanding`. From the lead's side, "nothing comes back". The fix therefore needs the caller gate removed, not only the assignee gate.

**Decision (AD-4, AD-5).** Remove project acknowledgement from every gate. For program scope, keep deliveries addressed to the seat visible and acknowledgeable, and keep the gate on program send, reply and history. Refusals that remain carry `stale: [{session, role, scope}]` in their data and name the party in the message.
- *Alternative*: keep the caller gate but wake the seat with an instruction. Rejected by the 12-18 ruling: the seat would still be paused until it acknowledged.
- *Alternative*: ungate program send and history too. Not chosen because the ruling concerns processing the lead's instructions, not publishing into a program. It is a one-gate change if the lead wants it.

## R-4 Reminder surface (FR-004)

**Verified.** The `instruction_changed` notice text is `Run "agent-bus governance inspect" ... then acknowledge with "agent-bus governance acknowledge"` (`internal/messaging/instruction.go:17`); program notices include the scope and digest. Notices are sent once per digest.

**Decision (AD-6).** Keep the one-time notice, which is what wakes the seat. Add an envelope warning `acknowledgement_stale` to every successful session-authenticated read while any scope is stale, listing each scope and its inspect command. *Alternative*: re-send the notice on every read. Rejected: it duplicates messages and breaks the notice deduplication pinned by the notice-episode vectors.

## R-5 Attach terminal refusals (FR-006)

**Verified.**
- `sessionFailure` covers `session_expired`, `not_member`, `unauthenticated` and `credential_missing`. `run` recovers only `session_expired`, by rejoin. `internal/wake/supervisor.go:800`, `supervisor.go:201`, `timers.go:109`, `poller.go:101`.
- On a non-empty `run` result, `attach` cancels its context, writes `agent-bus: <code>` to stderr, and exits 2, with no message or next step. `internal/wake/attach.go:103`, `attach.go:157`.
- No MCP error, channel notification or logging notification is sent on that path. `internal/wake/mcp.go:69`, `mcp.go:147`; pinned by `internal/wake/supervisor_test.go:482`.

**Observed (this session, 2026-12-17 and 2026-12-20).** Channel notifications from `attach` appear in the Claude conversation as `<channel source="agent-bus">` messages, so they reach both the model and the operator. A disconnected server shows only `×` in `/mcp`.

**Decision (AD-7).** Send a final channel notification carrying the refusal (`code`, `message`, `next_step`) before exiting, waiting up to a bounded time for the MCP handshake if it has not completed. Also write the full text to stderr. Exit 2 is unchanged.
- *Note (lean)*: whether Claude renders a notification that arrives just before the transport closes cannot be checked in CI. quickstart.md has a manual check. If it fails, the next step is to keep the server alive in a refused state, which would be a new design.

## R-6 `launch print` workspace (FR-007)

**Verified.**
- `launch print` reads `opts["workspace"]`, rejects an explicitly empty value, then calls `filepath.Abs(workspace)`, so an omitted workspace resolves to the current directory. There is no seat lookup. `internal/install/launchprint.go:23`.
- The rendered line changes directory (`Set-Location -LiteralPath` or `cd --`). `internal/install/render.go:72`, `launchprint.go:51`.
- Seats store a nullable `Workspace *string` (`internal/membership/seats.go:54`). The wake config stores only the MCP `command`, `args` and `env` (`internal/install/wakeconfig.go:16`, `wakeconfig.go:69`).
- The surface documents local operation, no seat state, and a current-directory default. `docs/design/slice-1-contracts/surfaces.md:1878`, freeze D83.

**Observed.** An attended seat enrolled with `enroll advance` reports `seat: null` in `session status`, so a bus seat record does not exist for every seat.

**Decision (AD-8, lead to confirm).** Source order: explicit flag (recorded into the wake config), then the bus seat record's workspace, then the wake config's recorded workspace; otherwise refuse with `workspace_unknown`. A recorded path that no longer exists is refused with `workspace_missing`. Never use the current directory.
- *Alternative*: bus seat record only. Rejected for now: it refuses every attended seat until mission C creates seats.
- *Alternative*: require `--workspace` always. Rejected because `--resume` should not need the operator to remember the path.

## R-7 Confirm-prompt pile-up (FR-008)

**Verified (the suspected mechanism is confirmed in code).**
- Heartbeat `session_expired` → `live` returns → `run` calls `AttachRejoin`, which clears `session`, `policy` and `nonce` → `live` again → `check(true)`. `internal/wake/timers.go:117`, `supervisor.go:130`, `supervisor.go:153`, `supervisor.go:694`.
- Each `live` starts a fresh `channelConfirmation{handle: nonce}` with an empty nonce. `initial || expired` calls `challenge`, which mints a new handle and sends "Confirm this wake channel by running: ...". Nothing checks an earlier, unanswered handle. `internal/wake/supervisor.go:660`, `supervisor.go:677`, `internal/wake/confirm.go:44`.
- Answers go to one overwritable local nonce file, consumed by `TakeNonce`. `internal/cli/secrets.go:516`, `secrets.go:543`.
- #192/PR #235 (1e2e6f27): a mismatched answer is discarded without re-prompting, and late answers after confirmation do not revoke readiness. D93 keeps this. `docs/design/slice-1-contracts/freeze.md:340`, `internal/wake/confirm_test.go:31`, `confirm_test.go:59`.

**Inferred, for #233.** One dark wake about every hour over a ~40-hour sleep, each with a lease lapse and a successful rejoin, would produce on the order of 37 prompts. That matches the 16 and 37 seen. Runtime proof is FR-008's first test: drive repeated `session_expired` → rejoin cycles against a fake bus and count the prompts.

**Decision (AD-9).** Hold the confirmation state at supervisor scope. After a rejoin, an unanswered challenge stays outstanding and no new prompt is sent. A confirmed handle carries over, and readiness is reported for the new session. *Alternative*: rate-limit prompts. Rejected because it still accumulates prompts, only more slowly.

## R-8 Inactivity and skill text (FR-009)

**Verified.**
- Only related progress (`--relates-to`) from the delivery's recipient on a leased delivery resets inactivity: `sender.ID == d.Recipient && request.Kind == "progress" && d.Consumption == "leased"`. `internal/messaging/related.go:79`, `related.go:110`, `internal/messaging/inactive.go:11`, `inactive.go:56`.
- The shipped skill says "Include the request ID in the body" and shows progress sent with `--to` and no `--relates-to`. `internal/install/skills/agent-bus/shared.md:88`; variants in `claude.md:14` and `codex.md:6`.

**Decision.** Change the skill text only. The timer semantics stay as they are (D89).

## R-9 Contract pins to update (C-002)

Listed in [contracts/contract-deltas.md](contracts/contract-deltas.md). Rule: schemas, vectors and black-box tests change before or with the implementation. A changed vector outcome is a breaking change and is recorded as such. `docs/design/contract-standard.md:682`.

## Open items

- AD-8's source order is the planner's call; the lead confirms or amends it at the plan-review report.
- AD-5 keeps the gate on program send and history; the lead can choose to remove it.
- The live check that Claude shows the final attach notification (R-5) needs a real Claude session on the implementing host.
