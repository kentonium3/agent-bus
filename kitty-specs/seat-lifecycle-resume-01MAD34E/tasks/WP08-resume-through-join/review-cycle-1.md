---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-22T08:33:03Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP08
---

# WP08 review round 1 (combined)

Orchestrator ruling: REJECT for one round. The Codex blocker (seated launch path rotates beside another role's away holder; renata note 3 is the same) and Codex should-fixes 2-6 are taken, as is renata should-fix 1. Holder rule, applied consistently (answers renata note 2 and Codex 5): a LIVE or AWAY holder of the agent's conversation, in any project or role, blocks a fresh join, a resume and a continuity acknowledgement by another session. A GONE holder blocks only a fresh join into its own scope, as WP04's approved test needs. resumeDecision, conversationFree and conversationHeld must agree, and surfaces.md says it in one sentence. Codex finding 7 (history note) is fixed by the orchestrator. Size: keep the rule as ruled (lead m-5uruvpu2oqhu9290xq4ws3hbl3).

## Codex gpt-6.2-astra, effort high
Reviewer: gpt-6.2-astra, effort high, 2026-12-22  
VERDICT: REJECT

1. **Blocker · plausible** — `internal/membership/join.go:169` dispatches launch joins before the conversation-holder check at line 225. An older gone seated session can reach `rejoin` through `seat_join.go:158` and rotate while another role holds its conversation away. Both sessions then retain authority over the conversation. `acknowledge.go:320` has the same gap because `resumeDecision` immediately accepts a gone session. Enforce the live/away holder check in the shared resume decision before either rotation or acknowledgement. Cover the seated path with one regression asserting both incarnations and credentials remain unchanged.
2. **Should-fix · plausible** — `internal/membership/resume.go:76` counts stored occupancy. If the last slot’s holder has passed its retirement deadline but the sweep is pending, an eligible resume gets `session_retired` and the CLI deletes its binding. The same request succeeds after the sweep. Have the shared slot counter judge occupants at the admission time.
3. **Should-fix · plausible** — `internal/cli/enroll.go:145`. When `wake.status` returns `fresh_conversation:true`, `enroll advance` clears the binding and retries the occupied conversation. The resulting `state_conflict` loses the instruction to choose a fresh conversation. After exact-entry clearing, return the original refusal when the hint is present.
4. **Should-fix · plausible** — `internal/cli/join.go:463`. A scoped join with a stale saved session correctly omits the workspace on its first request, then reuses that body for fresh base admission. Even in an approved workspace, the caller can land in `choosing_workspace`. Restore the first-join workspace default when preparing the fallback and journal the body used for replay.
5. **Should-fix · likely** — `docs/design/slice-1-contracts/surfaces.md:812` says a gone holder blocks fresh joins across scopes, contradicting the 72-hour messaging ruling. Line 935 says every CLI join sends a workspace. `vectors/cli.json:1150` and `contract-tests.md:315` still describe a departure probe before the one-request join. Update those descriptions to match the ruled behavior.
6. **Should-fix · plausible** — `internal/contracttest/validate/validate_test.go:757`. The wrong-code fixture also omits `reason`, so deleting the schema’s code constraint leaves all three negatives green. Give the forbidden fixture `reason: session_retired` to isolate the code check.
7. **Note · likely** — Coordination `status.events.jsonl:163` omits the two `contract-tests.md` marker edits documented in the commit. Add one grouped path-and-reason annotation.

**Security properties**

- Rightful caller — credential, conversation, scope and workspace checks confirmed. Only the session bearer rotates. An eligible base bearer can acknowledge continuity. Competing-holder admission has finding 1.
- Second session — fresh mint guard and ordinary `lx-rejoin` 409 confirmed. Launch continuity can restore a second active holder under finding 1.
- Older gone session versus another role’s away holder — finding 1. The ordinary-join regression covers only one entry point.
- Deliberate or past-window retirement — confirmed. Both return `not_member`, `session_retired` and the scoped enrol command. Revoked credentials get recovery.
- Rotation and return — atomic replacement, old-bearer rejection, new-bearer use, the three D-6 F7 negatives, `returned_at`, `HoldReturn` and `SessionBack` confirmed. Finding 1 limits acknowledgement parity.

**Reviewer Guidance**

- Requirement evidence and owned-file boundary — findings 1–5 and 7. Both production caps match.
- Red-first evidence — confirmed in archived failures. The ordinary-return test has a recorded mutation failure.
- Wrong, old, revoked, superseded and deliberately removed credentials — confirmed by source and recorded evidence. Three vectors stop at WP09 command text on this lane and pass in the separately recorded text probe.
- Cross-scope ownership at redemption and fresh admission — finding 1.
- Retired-session answer on every call — shared tag, command and hint confirmed. Finding 2 can produce a false refusal.
- Tagged refusal before fallback and exact-entry clearing — confirmed for direct join and heartbeat, including delayed replies. Finding 3 affects enrolment.
- Saved workspace omission and explicit validation — confirmed. Findings 4 and 5 cover fallback and prose.
- Base revocation and identity epoch at redemption — confirmed in the write transaction.
- Mission C decision and file boundary — protected files unchanged. Finding 1 limits reuse of the decision.
- Two-round cap — confirmed. This is round one.

**Rulings**

- Envelope and wake mirror — confirmed across all 22 bundles. Finding 6 concerns test coverage. The 5,720-byte increase brings `tools/list` to 961,818 bytes. Removing redundant `required` checks for globally mandatory `data` and `code` saves 880 bytes. `maxLine` limits incoming lines.
- D109 constant and future admin-setting wording — confirmed.
- `attach-restart-expired`, incarnation 1 after eight seconds — confirmed.
- `msg-delivery-nonparty-evidence`, 72-hour jump — confirmed. Finding 5 covers prose.
- `join-resume-after-removal`, three removal effects and one for revocation of a rule-retired session — confirmed.
- `cli-replay-not-ok`, one relay request and WP09 marker retained — confirmed. Finding 5 covers the stale description.
- Stale-join cleanup — confirmed. `internal/cli/join.go:455` clears `p.ReplacesSession`, the field replay checks.

Reviewed `67eefd12` read-only. No writable scratch cache or temporary directory was available for Go tests. I relied on source inspection and archived test results.

## reviewer-renata on Claude Opus 5.5
Reviewer: Claude Opus 5.5 (reviewer-renata profile), effort default, 2026-12-22
VERDICT: APPROVE

Subject: 67eefd12 on lane-h (base 3659894e + lane merges). Read-only review. Targeted tests rerun with a scratch GOCACHE/GOTMPDIR/TMPDIR, all ok: membership, cli, contracttest/... (gates, validate, run), wake, identity, buildgate. Red-first evidence checked in WP08/red/ (every new Go test and the schema test failed before the fix). Vectorgate evidence checked in WP08/vg2 and marker-audit-run2: the security-negative vectors join-resume-revoked-base, join-resume-after-removal, join-resume-slot-taken, join-resume-conversation-taken, rec-rejoin-rotation-lost, lx-rejoin, attach-restart-expired and msg-delivery-nonparty-evidence pass. No failing row names WP08.

## Findings (most severe first; none blocks)

1. **should-fix / plausible / internal/membership/join.go:597-601 (rule-retired branch of rejoin) + resume_test.go:178-183.** The comment says "Rule retirement released the conversation". It didn't: `retire` (expiry.go:256) never deletes the `session_by_conversation` entry, and nothing else does. The entry is lost only when a newer session in the same (agent, conversation, project, role) overwrites it. Scenario: S1 retires by rule, S2 joins fresh into the same scope (allowed, because S1 isn't a holder), S2 leaves, and S1 resumes inside the window. The re-put is what makes S1 visible to `conversationFree` and `conversationHeld` again. Without it, a base bearer could mint a second session on a live conversation. The code is correct, but no test pins it, and the failing-until-WP09 `join-resume-retired-window` tail doesn't reach it. Fix: reword the comment ("a newer session in the same scope may have replaced the index entry; the resume re-takes it"). Add one assertion to the rule-retired success case: after the resume, a fresh base-bearer join on the conversation gets 409 with the leave command.

2. **note / plausible / internal/membership/resume.go:46-63 vs resume.go:117-131.** The code has two definitions of "held". `resumeDecision` counts a **gone** session in another role as a holder, so the resume is refused with `fresh_conversation: true` and the CLI drops the binding. `conversationHeld` lets a gone session's continuity join pass beside another gone holder. Scenario: worker-role S1 goes gone, the agent joins the reviewer role on the same conversation, that session also lapses to gone, then S1 retires by rule. S1 is told to enrol in a new conversation, but a gone S1 would have been allowed back. This is arguably intended, because the newer session holds the conversation, and spec text ("held by no other session") doesn't settle it. Fix: the lead should rule, then add one sentence to surfaces.md that gone counts as a holder for a resume. No code change unless the ruling says otherwise.

3. **note / rare / internal/membership/seat_join.go:135-158 (pre-existing, mission C territory, unchanged here).** `join()` returns to `joinLaunch` before `conversationHeld`, and the launch-mode-resume `rejoin` runs no cross-scope ownership check. So a gone seat session could come back beside an away or live holder of the same conversation in another role. This WP's property ("an older gone session ... refused") holds for the ordinary continuity join only. Fix: one follow-up issue or mission C limitation line: call `conversationHeld(..., gone.ID, ...)` before `rejoin` in `joinLaunch`.

4. **note / rare / internal/cli/grammar.go:182 + cli/join.go:449-462.** If a session is saved, `session join` omits `workspace_ref`. If the reply then takes the ordinary staleJoin fallback (untagged `not_member` or `unauthenticated`), the base-bearer retransmission is a fresh join with no workspace. Projects with workspaces then get a workspace choice instead of a direct join. This is degraded UX only, not a security issue. Fix: one limitation line, or resolve `workspaceReference()` at the fallback.

5. **note / rare / internal/cli/join.go:415.** `dropSession`'s error is discarded. If the local write fails, the binding stays, and the next call gets the same tagged refusal and tries again. This is harmless and needs no action beyond awareness.

6. **note (ruling check, size) / internal/wake/testdata/tool-schema-bundles.json.** The 5,720 bytes come to about 260 bytes in each of the 22 inlined envelope copies. About 62 bytes per copy, roughly 1.4 KB in total, is the sentence added to `fresh_conversation`'s description in common.schema.json ("The envelope schema refuses it with any other code or reason."). The mirror copies that sentence into every bundle. Dropping the sentence saves about 25%. Dropping `"type":"object"` from the `if` saves about 16 bytes per copy and keeps the meaning, since `required` is vacuous on non-objects and `fresh_conversation` only appears inside an object. The bundles are about 958 KB in compact form against the 1 MiB `maxLine` that the test client's scanner uses for tools/list. That leaves about 90 KB of headroom, which is worth watching but doesn't block.

7. **note / vector coverage until WP09.** The positive tails of `join-resume-wrong-session` (steps 6.5 and 6.6, where the rightful holder resumes), plus `join-resume-retired-window` and `join-resume-gone-cli`, stop at command-text steps that are expected to stay red until WP09. Their negative halves (4.1-4.3 and 6.1-6.3) do run and pass. `TestResumeDecisionOrder` covers the rule-retired resume at the Go layer: rotation once, incarnation 2, retirement cleared, expiry present. When WP09 lands, re-check that these tails pass.

## Security properties
- Resume only for the rightful caller (own session bearer, own conversation/scope; wrong session, other conversation, other project/role, revoked base, pre-rotation bearer refused without rotation): confirmed. `boundJoinBody` binds the principal's own session, conversation and scope, and `resumeDecision` runs again in the join's own tx. `BaseRevoked` is checked first, and the issuer refuses a revoked credential or a stale epoch. Base bearers never resume; acknowledgement continuity goes through the same decision.
- No path mints a second session on a conversation held live or away: confirmed for `mint` (only behind `conversationFree`) and for the join (`conversationHeld`). lx-rejoin passes. Finding 1 covers the re-take that keeps this true after a rule-retired resume, and finding 3 covers the launch-resume rejoin.
- An older gone session is refused while another role holds the conversation away, with no rotation: confirmed (`TestContinuityRefusedWhileAnotherRoleHoldsConversationAway`, red-first) for the ordinary join. For the launch path, see finding 3.
- Deliberate retirement, and rule retirement past the window, answer `not_member` + `session_retired` + the enrol command: confirmed in `resumeDecision`, Authorize and the join (TestResumeDecisionOrder; join-resume-after-removal passes).
- Rotation, the old bearer dying, acknowledgement continuity (F7), and the ordinary return from away: confirmed. `ReplaceSession` revokes the old credential. `TestAcknowledgeContinuityFollowsResumeDecision` and `TestJoinFromAwayRunsTheOrdinaryReturn` (red evidence: mutation) cover the rest.

## Reviewer Guidance
- Requirement evidence and owned-file boundary: confirmed. Every out-of-map edit is listed in the commit message.
- Red-first evidence for each Go test: confirmed (WP08/red/).
- Security property against the named vectors: confirmed. join-resume-wrong-session's negative halves pass and its positive tail waits for WP09 (finding 7).
- R-17 fix 3 (ownership across project and role): confirmed. join-resume-conversation-taken passes. See findings 2 and 3.
- R-17 fix 4 (`session_retired`, the heartbeat agreeing with the join): confirmed. Authorize uses `resumeDecision`.
- R-17 fix 5 (tagged refusal before the fallback, exact-entry clear, newer binding survives): confirmed (`dispatch` and `dropSession`; red-first for the direct, heartbeat and newer-binding cases).
- Workspace omitted when a session is saved, explicit `--workspace-ref` still validated: confirmed. See finding 4.
- Base revocation and epoch rechecked at redemption inside the join tx, leading to credential recovery: confirmed.
- Mission C can call the decision; no mission C file changed: confirmed. `resumeDecision` takes (tx, record, now), and seat_join.go is untouched.
- Two-round cap: this is round 1.

## Rulings
- envelope if/then and its mirror: confirmed. The schema and the mirror are consistent, and the negative test (three cases) was red first. The smaller encoding is in finding 6.
- D109/contract prose ("a constant ..., which agent-bus#296 makes an admin setting"): confirmed in freeze.md, surfaces.md and state-machines.md.
- attach-restart-expired expects incarnation 1: confirmed and passes.
- msg-delivery-nonparty-evidence +72 h: confirmed and passes.
- join-resume-after-removal / remove.go three effects, revocation keeps one: confirmed and passes. RetireAgentSessions is unchanged.
- cli-replay-not-ok relay count 1: confirmed in the vector. The row still fails at step 11 on the WP09 command-text marker, as ruled.
- Stale-join fallback still clears the replaced session: confirmed (`p.ReplacesSession = nil` at cli/join.go:455). `p.Intent = nil` is not in this lane, as stated.
