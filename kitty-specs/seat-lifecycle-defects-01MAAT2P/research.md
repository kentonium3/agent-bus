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

**Decision (AD-3, revised after review round 1; lead to confirm).** An explicit store step from format 3 to 4 marks every project acknowledgement's `digest` and `notified_digest` with a fixed pre-formula marker, so each reads stale once. Program acknowledgements are untouched. Seats re-acknowledge on their own. Under AD-4 and AD-5 nothing blocks meanwhile, and AD-6 reminds them. Source: `docs/design/contract-standard.md:700` (every persisted change of meaning ships with an explicit migration) and `:66` (no dual reader).
- *Alternative (first draft)*: translate old-formula digests to new-formula ones. Rejected after review: the old effective digest needs the authenticated base, evaluation time, and policy and restore generations (`internal/governance/exceptions.go:32`, `internal/membership/wiring.go:12`). An offline adjacent step (`internal/storage/migrate/step.go:43`; current format 3 at `internal/storage/format.go:11`) does not have them, and computing them at runtime would be a dual reader.
- *Alternative*: no migration. Rejected: contract-standard.md:700 counts a changed meaning of stored records as a persisted change.
- *Note (lean)*: an acknowledgement record the step cannot parse fails the migration with `record_corrupt`, per the store's usual rule.

## R-3 Where stale standing refuses or hides today (FR-002, FR-003, FR-005)

**Verified.**
- Caller gate: `requireStanding` returns `acknowledgement_required` for the calling session on `message.send`, `message.reply`, `work.assign`, `work.begin`, `work.finish` and `work.defer`. Receipt replay rechecks the first five. `internal/messaging/gate.go:10`, `messages.go:322`, `messages.go:508`, `work.go:69`, `work.go:153`, `work.go:294`, `defer.go:27`, `internal/api/retry.go:95`.
- Assignee gate: `work.assign` checks assignee eligibility, and staleness adds `acknowledgement_not_current`. The refusal carries only `{"reasons": reasons}`, with no session, digest or scope. `allow_not_wake_ready` does not waive it. `internal/messaging/work.go:75`, `internal/roster/eligibility.go:82`, `internal/messaging/work_test.go:550`.
- Project inbox: a stale project acknowledgement does **not** filter project messages; eligibility applies only to program conversations. `internal/messaging/read.go:29`, `read.go:70`, `messages.go:614`.
- Program scope: eligibility needs current project standing and a matching program acknowledgement. It filters program inbox deliveries, returns `not_found` for inaccessible deliveries and acknowledgements, excludes send recipients and reply authors, and refuses program history with `acknowledgement_required`. `internal/messaging/program_access.go:36`, `program_access.go:82`, `deliveries.go:135`, `ack.go:38`, `ack.go:55`, `messages.go:398`, `messages.go:559`.
- Roster: stale candidates become excluded entries with only `{session, reasons}`. `internal/roster/roster.go:58`, `roster.go:107`.
- Wake: the channel supervisor applies no standing filter (`internal/wake/` has no standing check outside the enrolment acknowledgement flow).

**Inferred, for the 12-18 incident (#231 comment).** The seat was woken and could read project messages, but any reply was refused for its own stale acknowledgement by `requireStanding`. From the lead's side, "nothing comes back". The fix therefore needs the caller gate removed, not only the assignee gate.

**Decision (AD-4, AD-5).** Remove project acknowledgement from every gate. For program scope, keep deliveries addressed to the seat visible and acknowledgeable, and keep the gate on program send, reply and history. Refusals that remain carry `stale: [{session, role, scope}]` in their data and name the party in the message. *(Superseded 2026-12-20, FR-005 amendment in spec.md: the stale party goes only in `data.stale`; the catalogue message is fixed text.)*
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

## R-10 Post-plan review, round 1 (2026-12-20)

**Reviewer**: Codex CLI 0.164.0, model `gpt-6.1-sol`, reasoning effort high, read-only sandbox. `gpt-6.2-astra` and `gpt-6.2-sol` were tried first and refused with `model_not_in_accessible_catalog` ("not supported when using Codex with a ChatGPT account"), so `gpt-6.1-sol` was the most capable Codex model available to this account. **Implementer of this plan**: Claude Opus 5.5. The two are different vendors (charter review rule). The planner spot-checked the cited lines for findings 1, 3, 4, 2 and 6/7 before folding.

| # | Severity | Finding | Disposition |
|---|----------|---------|-------------|
| 1 | Blocker | Continuity rejoin still enters acknowledgement wait on a stale digest (`internal/membership/join.go:522`, `internal/wake/supervisor.go:221`) | Fixed: AD-4 covers continuity rejoin; IC-03; K-11 |
| 2 | Blocker | Program recipient resolution still requires the recipient's program acknowledgement (`internal/messaging/messages.go:398`, `:446`, `program_access.go:58`) | Fixed: AD-5 splits admitted recipient from participant; IC-04 |
| 3 | Blocker | Program-change notices require current project standing (`internal/governance/programs.go:91`, `internal/api/wire.go:174`) | Fixed: AD-4 and AD-5; IC-04 |
| 4 | Blocker | The migration had no execution path, and translation needs live inputs | Fixed: AD-3 revised to an offline format 3 → 4 stale-marking step; IC-02; K-2. Lead to confirm the trade-off |
| 5 | Blocker | The warning cannot carry data, the CLI rejects unknown warning codes, and `attach` drops warnings (`internal/contract/envelope.go:13`, `internal/cli/client.go:182`, `:243`, `:251`, `internal/wake/poller.go:130`) | Fixed: AD-6 uses `{code, message}`, adds CLI acceptance and rendering, and forwards the reminder into wake notifications; IC-05; K-6 |
| 6 | Blocker | Keeping the confirmation across rejoin would keep a stale server launch challenge (`internal/membership/join.go:531`, `seat_join.go:233`, `seat_evidence.go:239`, `internal/wake/timers.go:171`) | Fixed: AD-9 separates the local confirmation from the server challenge, which is re-read after each binding |
| 7 | Blocker | The launch-bound deadline re-prompts an unanswered handle every 30 s (`internal/wake/supervisor.go:666-677`, `confirm.go:84`); the first draft's data model contradicted current behaviour | Fixed: the AD-9 transition table makes the deadline not re-prompt (D93 amended); data-model.md rewritten. Verified: this re-prompt applies only to launch-bound sessions (`session.launch != ""`) |
| 8 | Note | The program reply path turns every access refusal into `reply_target_invalid`, dropping the stale party (`messages.go:547-550`) | Fixed in AD-5: the caller's own acknowledgement refusal is returned unconcealed |
| 9 | Note | AD-8 conflicted with FR-007 and gave an explicit path precedence over the seat record | Fixed: AD-8 makes the bus seat authoritative (`workspace_mismatch`), uses a local record only without a seat, and adds `workspace_unverified`; FR-007 amended |
| 10 | Note | Missing contract pins: candidate shape, D17/D34/D41/D64, surfaces.md:492/:645, MCP schema bundle golden | Fixed: added to contract-deltas.md (K-4, K-6, K-11, K-12) |
| 11 | Note | FR-003's "reproduce hidden messages in each scope" contradicts verified project-inbox behaviour (`internal/messaging/read.go:70`) | Fixed: the spec amendment makes the project half a ratchet; the project failure is reproduced through blocked replies and assignment |

Round 2 (the charter allows two per checkpoint) re-reviews the revised plan; its result is recorded in R-11.

## R-11 Post-plan review, round 2 (2026-12-20)

**Reviewer**: Codex CLI 0.164.0, `gpt-6.1-sol`, reasoning effort high, read-only (same model as round 1; the most capable available to this account).

**Round-1 blockers**: 1, 2, 3, 4, 6 and 7 were reported resolved. Blocker 5 (the reminder) was reported partly resolved, because warnings carry only catalogue text (`internal/contract/envelope.go:42`, `internal/cli/client.go:243`, `:260`).

| # | Severity | Finding | Disposition |
|---|----------|---------|-------------|
| R1-5 | Partly | Variable warning messages cannot travel | Folded: AD-6 now uses fixed warning text, puts per-scope detail in `session status`, and has `attach` read it for wake text; K-6 |
| B1 | Blocker | A literal marker digest breaks the stored SHA-256 shapes (`internal/membership/shapes.go:117-119`, store schema `:63`), so upgraded stores would reopen as corrupt | Folded: AD-3 keeps the old valid digest (it is stale under the new formula), sets `state` stale, clears `notified_digest` where allowed; K-2 pins all three shape layers and migrate → reopen → roster → restore → acknowledge |
| B2 | Blocker | With timers out of the acknowledgement, nothing refreshes client timers: the policy cache is filled only by join and acknowledgement (`internal/wake/timers.go:75`, `internal/cli/policycache.go:81`), and continuity returns `policy: null` (`internal/membership/join.go:586`) | Folded as AD-10, IC-10 and K-13: heartbeat and rejoin responses carry current timers. The planner widened the reviewer's framing: a running seat that never rejoins needs this too, not only rejoin |
| B3 | Note | The reply path should check the original author as an admitted recipient (`internal/messaging/messages.go:559`) | Folded (AD-5) |
| B4 | Note | The continuity fast path writes the acknowledgement current unconditionally (`internal/membership/join.go:540`) | Folded (AD-4) |
| B5 | Note | `launch print`'s bus lookup credential and expired-session handling | Folded (AD-8) |
| B6 | Note | Plain `launch print` bypasses envelope rendering, so the warning goes to stderr | Folded (AD-8) |

**Status under the charter's lean rule**: this was the second and last allowed round. The two new blockers have folded fixes that no reviewer has yet checked. Per the charter, the lead decides whether to accept the folds with these notes, order a further review on a new reason, or park.

## R-12 Lead rulings at the plan-review point (2026-12-20, bus message m-7fvkm74f6d3rrfa1hyq0trlah7)

1. Round-2 folds accepted with notes. B1 (acknowledgement digest shape in the migration) and B2 (timer refresh through heartbeat and rejoin, AD-10) **must be named explicitly in the brief of the WP review that covers them**.
2. AD-3 accepted. The PR's rollout notes must state the expected one-time "instructions changed" wave after upgrade.
3. AD-8 accepted as written; never the current directory.
4. AD-5 kept: sending is an active step, and receiving is never hidden.
5. Program scope stays in (C-006 settled).
6. `gpt-6.1-sol` is accepted for the reviews run on Office3. Implementation and its WP and post-merge reviews run on an Office4 seat with Codex `gpt-6.2-astra`.
7. The specify runbook's `--start-branch` wording is stale. `mission create` putting artifacts on the `kitty/mission-*` working branch, with the feat branch as target, is expected behaviour (spec-kitty 4.0.0rc9, the version string only; the build provenance was not identified on this host).

## Open items

- The live check that Claude shows the final attach notification (R-5) needs a real Claude session on the implementing host.
