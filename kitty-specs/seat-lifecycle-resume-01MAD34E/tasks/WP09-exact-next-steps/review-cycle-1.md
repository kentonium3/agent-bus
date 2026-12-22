---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-22T12:05:57Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP09
---

# WP09 review round 1 (combined)

Orchestrator ruling: REJECT for one round (the last). Take:
- Codex 1: an option-like conversation reference (leading "-", which the ref pattern allows) must yield a usable command. Emit `--conversation=<C>` when the reference starts with "-" (keep `--conversation <C>` otherwise, so D100 text is unchanged), in both producers. Add a regression and a grammar row.
- Codex 3: poll worker. Route session failures from `held` (seat.status) and `staleReminders` (session.status) through reportFailure; keep the existing fallback for ordinary read errors.
- Codex 4: add the WP08 live-holder `session leave --conversation <C>` row to the grammar test.
- Codex deviation 1: identify the CLI's own --attempt replay command precisely, not by substring, so a genuine bus command is never dropped.
- st-a2 (both reviewers: intended WP04 advance, stale vector expectation): fix the vector in this WP. Bind gen.before after the first refused send, repeat the identical send and assert the generation is unchanged, keep the replay-count check, and remove the WP09 marker. Out-of-map edit of WP02's vector; record it.
- renata 2 / Codex deviation 2: one dated sentence in slice-1 surfaces.md wake step 6 (D100): next_step carries the bus's command when the reply gave one, otherwise the catalogue text. Out-of-map; refresh pins.
- renata 3: a cross-reference comment on each server-side pin naming its grammar-test row. renata 4: correct TestAwayReturnHeartbeatSendsNoJoin's comment.
Known limitation (commit message), not fixed: Codex 2 / renata deviation 3, the launch-challenge read (confirm.go, not owned) loses a terminal refusal's command if the session retires between the seat read and the challenge read.

## Codex gpt-6.2-astra, effort high
Reviewer: GPT-6.2-Astra, effort high, 2026-12-22  
VERDICT: REJECT

1. **Should-fix, plausible — valid conversation references can produce unusable commands.** Both expiry producers use the caller’s stored conversation. The accepted alphabet excludes whitespace and shell metacharacters but permits `--help`. Returned as `agent-bus session join --conversation --help`, it displays help. Other `--`-prefixed values fail parsing. Use `--conversation=<value>` for option-like references and add one regression. `internal/membership/shapes.go:17`, `internal/membership/sessions.go:286`, `internal/messaging/program_read.go:48`, `internal/cli/grammar.go:40,67`.
2. **Should-fix, plausible — launch confirmation loses a terminal refusal’s command.** The challenge read undergoes session admission. If the session retires after the seat read, the bus can return `session_retired` with its enrol command. `launchChallenge` returns only the code, so both terminal outputs show catalogue prose. Carry the reply’s command through this read. `internal/api/pipeline.go:297,325`, `internal/wake/confirm.go:86`, `internal/wake/supervisor.go:708`.
3. **Should-fix, plausible — two poll-worker reads swallow session failures.** `held` treats a refused `seat.status` as a held seat. `staleReminders` treats a refused `session.status` as an empty reminder and continues toward notification. Route session failures from both through `reportFailure`, preserving the existing fallback for ordinary read errors. `internal/wake/poller.go:49,90,96,208`.
4. **Should-fix, plausible — the grammar table misses the live-holder refusal.** WP08 returns `session leave --conversation <C>`. Its exact server-side pin exists. Add the corresponding parser row. `internal/membership/resume.go:104`, `internal/membership/resume_test.go:223`, `internal/cli/commandgrammar_test.go:44`.

**`st-a2` — WP02 owns the vector correction.** The clock crosses both the worker’s lease deadline and its 72-hour hold, with retirement still pending. `health.ready` binds `gen.before` without advancing membership. On the first send, WP04’s `Authorize` advances `membership/sessions[worker.session]` through `away` to `gone`, sets its retirement deadline, updates the deadline index, then returns a committing `session_expired`. That is one generation increment across multiple record operations. Authorization exits before replay lookup. The second send has no due transition, so generation stays fixed. Bind generation after the first refusal, assert an identical refusal preserves it, retain the restored-access replay-count check, and retire the WP09 marker. `docs/design/slice-1-contracts/vectors/store.json:1438,1440,1517`, `internal/membership/sessions.go:231,252`, `internal/membership/expiry.go:159,215`, `internal/api/pipeline.go:111,434`.

**Checked properties**

- **Expiry command:** Both sources use the session’s conversation. A missing program-read session yields no guessed command. Finding 1 covers the grammar exception.
- **Terminal delivery:** Attach refresh, heartbeat and inbox refusal pass byte-for-byte channel and stderr assertions. Findings 2–3 identify uncovered paths. `internal/wake/attach_terminal_test.go:128,143,146`.
- **Acknowledgement:** Wake prints the returned agent acknowledgement choice verbatim. `internal/wake/supervisor.go:363`, `internal/wake/prompt_test.go:93`.
- **FR-011:** The away test proves wake’s response to successful heartbeats, while membership owns the actual transition. Repeated expiry rejoins produce one prompt. A separate continuity test verifies bearer rotation and unchanged session ID. `internal/wake/attach_terminal_test.go:165`, `internal/wake/supervisor_test.go:585,983`.
- **Replay:** `withAttempt` retains its signature. Generic refused replay preserves the prerequisite and handle. Uncertain sends retain the replay command. `internal/cli/attempts.go:507,552,565`.
- **Markers:** Supplied `vg2` evidence confirms all three positive resume tails passed. Slice 1 had 377 passes and 21 marked failures. Slice 4 had nine fixture failures. `WP09/vg2/vectorgate-slice1.txt:228,233`, `WP09/marker-audit.txt:1,7`.
- **Caps:** Independently recounted membership 6051, messaging 3684, CLI 8167, wake 2625. `internal/buildgate/gates_test.go:36,42,48`.
- **C-006:** No warning added. The poller reads the existing stale-acknowledgement warning. `internal/wake/poller.go:149`.

**Deviations**

1. Catalogue fallback is correct for CLI-generated replay commands. The substring filter also drops a genuine enrol command for conversation `--attempt`. Identify the generated replay command precisely. `internal/wake/attach.go:178`, `internal/membership/resume.go:68`.
2. Accept WP01 ownership. Clarify command precedence in wake step 6. `docs/design/slice-1-contracts/surfaces.md:2516`.
3. Accept the unchanged nonce-bearing enrolment prompt. Fix the challenge refusal in finding 2.
4. Accept the `finish` change for generic recovery. Seat-start replay has separate settlement semantics and can return a prerequisite without a handle. `internal/cli/recovery.go:159`, `internal/cli/seat_attempt.go:177,398`.
5. Listed server shapes have exact pins. Correct `TestIntentChoices` to `TestChoiceCommandsVerbatim`. The WP06 away-command pin runs at consolidation. `internal/membership/choices_test.go:81,108`, `docs/design/slice-1-contracts/vectors/session-away.json:232`.

Read-only source and evidence review. I did not rerun the suites.

## reviewer-renata on Claude Opus 5.5
Reviewer: Claude Opus 5.5 (reviewer-renata profile), effort default, 2026-12-22

VERDICT: APPROVE

Subject: 076d0ed4 on 341aafb8. My read-only checks pass: the targeted go tests, the gates, gofmt and the exact caps. The worktree stayed clean. I relied on vg2 for the vectors.

Findings

1. Should-fix, likely. The st-a2 marker still says "Expected red until WP09 (command)" (slice-1 contract-tests.md:409). WP09 no longer owns that red (see the st-a2 answer). Point the marker at the vector's owner, or consolidation will treat WP09 as unfinished. This is a one-line edit.
2. Should-fix, plausible. This is deviation 2. The text of wake step 6 in slice-1 surfaces.md:2513-2517 still says the D100 `next_step` is `<next step text>`. The code now sends the bus's command there, as K-11 requires. WP01 left the text unchanged, so the contract disagrees with the code. It needs one sentence; the lead names the owner.
3. Note, plausible. This is deviation 5. The server rows in commandgrammar_test.go:44-58 are typed by hand. Each has a server pin (expiry_test.go:217, program_read_test.go:105, resume_test.go:72, choices_test.go:90,100), so a producer change fails a test. Updating the pin does not force the grammar row to change, though. The cheap fix: add the cross-reference comment from expiry_test.go:215 to the other pins. The WP06 row has no pin on this lane; check it at consolidation.
4. Note, rare. TestAwayReturnHeartbeatSendsNoJoin (attach_terminal_test.go:159) never models a lapse: every heartbeat is answered OK. Its comment, "the lapse and the in-place return fall between heartbeats", claims more than the test does. Reword it.
5. Note, rare. Two wake checks match command text. `stopped` treats " --attempt " as the CLI's own command (attach.go:177-179). `acknowledgeLine` matches the prefix of the acknowledge command (supervisor.go:365). Both work today. The choice label, or whether the CLI set `attempt`, would be sturdier.
6. Note, rare. On a store error, program_read.go:45-49 now returns the error instead of the refusal. Acceptable.

st-a2 answer

The write is intended behaviour, not a defect, and the vector's expectation is stale. The first refused send commits the worker's own session record, with the effects of its due transitions. message.send authorizes in a writable transaction. `Authorize` calls `s.advance` (membership/sessions.go:231), which applies `session_lease` (`lapse`: away) and then `away_hold` (`gone`), each at its own time. At t.past nothing has swept the worker, and it is 2 s past held_until. Each transition is applied in membership/expiry.go:124-145. Then `Authorize` returns `expiredSession(...).Committing()` (sessions.go:252), and the pipeline commits (api/pipeline.go:326-337): one generation.

A second identical send has nothing due, so it writes nothing, as the probes showed. No replay receipt is stored: steps 8-12 pass. This is WP04's admission rule (sessions.go:216-220), which D109 items (1) and (5) require. The note on st-request-expiry says the same.

WP02's rewrite (ed029bed) swapped the old wait, under which the sweep applied the lapse first, for a set_time jump, and it binds `gen.before` before the send.

The fix belongs to the vector expectation, which WP02 owns; the lead assigns it. Suggested fix: bind `gen.before` after the first refused send, repeat the identical refused send, and check the generation is unchanged. That is the implementer's probe 2, which passes.

Checked properties

- The session_expired command is `agent-bus session join --conversation <C>`, with the session's own ref, from Authorize (sessions.go:252, :258) and from program_read.go:44-49. The latter uses the caller's view and adds no command when the view is not found. The ref pattern `^[A-Za-z0-9._:-]{1,128}$` has no spaces or shell characters, so the command is grammar-safe: pass.
- The attach, heartbeat and poll paths carry the reply's command byte for byte to the meta and to stderr (attach.go:190-194, timers.go:143, poller.go:72-73 and :105-106, notify.go:33). TestAttachTerminalReportCarriesCommand covers all three: pass.
- The returned acknowledgement choice is used (supervisor.go:363-370). `continuityCommand` is gone from production code, and a reply with no choice prints no command: pass.
- FR-011: TestAttendedRejoinsKeepOnePrompt shows that session_expired leads to one rejoin, no new prompt and no terminal path. The no-join half is weak (finding 4). The enrol command is checked through the heartbeat case: pass.
- `withAttempt`'s signature is unchanged (attempts.go:552). A non-OK replay keeps the bus command, with the handle in `attempt` (:507-510), and an uncertain send keeps `--attempt`: pass.
- Markers: the removed markers pass in vg2. Slice 1 shows 377 passed and 21 failures, all marked. The removed vectors assert the new command or T040 (cli-lost-begin, join-resume-gone-cli). Caps are exact: pass.
- C-006: no warning added: pass.

Deviations

1. The `--attempt` command is dropped from wake's report: accepted. It is the CLI's command, not the bus's (finding 5).
2. The surfaces.md wording: accepted for WP09; the doc fix is finding 2.
3. A refusal from the launch-challenge read is not carried (supervisor.go:707): accepted, rare. Add one known-limitations line.
4. T040 changes only `finish`: accepted. The other callers return only busy, unknown or local refusals, none of which carries a command.
5. The grammar table rows: accepted, see finding 3.
