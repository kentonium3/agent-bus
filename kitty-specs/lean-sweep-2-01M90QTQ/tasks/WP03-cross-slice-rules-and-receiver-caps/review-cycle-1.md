---
affected_files: []
cycle_number: 1
mission_slug: lean-sweep-2-01M90QTQ
reproduction_command: spec-kitty agent tasks move-task WP03 --to approved --mission lean-sweep-2-01M90QTQ --agent claude:sonnet:reviewer-renata
reviewed_at: '2026-12-04T18:44:17Z'
reviewer_agent: claude:sonnet:reviewer-renata
wp_id: WP03
---

Approved by claude:sonnet:reviewer-renata: approval:WP03

#143 WP03 review, round 1 (2026-12-04). Reviewer: Claude Sonnet 5.5 (claude-sonnet-5-5, Anthropic; agent reviewer-renata). Implementer: Codex gpt-6.2-sol (a3c77d1, 00045d1, 57602de; handoff patches d16bd40 and 7967d49, applied by the orchestrator). Cross-provider per C-002.
VERDICT: CHANGES. BLOCKER (likely): internal/wake/supervisor_test.go:658-714 TestHandoverRecoveryOnStartup fails in all 3 subtests (line 672). It matches the operation name "wake.handover_confirm", but the fake bus records the wire name "wake.handover-confirm". Codex's sandbox skipped it (loopback), so FR-003's proof that recovery is called was never seen green. With a hyphenated wire constant (scratch copy), replay and startup_refusal pass and replay fails when recovery is removed; "recovery error" still times out waiting for message.read (the os.Mkdir(attempts/candidate.json) trick doesn't produce the intended non-fatal recovery error).
Verified:
- FR-001: launcher.ResolveLaunchAccount is the single resolver used by cli, install and contracttest/run; install's remaining cli imports are account-agnostic; fallback, tuple-mismatch discard and trust-when-configured are preserved. The fingerprint is independently encoded; an account change at dispatch gives state_conflict with 0 writes; 7 default-selection cases.
- FR-002: contract.HandoverEffectKey in messaging and wake, with a vector pinning preimage and digest; wake still fails closed on mismatch.
- FR-003: the production wiring is correct (only the test is broken).
- FR-004: core.ExpirySeconds at 900, 300 and 1800; found and zero pinned; read error untouched.
Size: launcher 797 (+12); contract 1,327 with a recorded diagnostic and rerun; the others shrink or stay flat; production -53 vs baseline. No frozen change.
Notes: (plausible) ResolveLaunchAccount looks up even when configured (as before); (rare) the exported cli wrappers ReadEndpoint, ReadDefaultConfig and CheckTrust widen the API by about 18 lines.
Trims (about 50-70 lines, keeping every guard): wake startup subtests (about 15); merge default-selection cases (about 12); fold wake attach_test and supervisor_test setup boilerplate (about 25); table the membership expiry cases (about 10); the fingerprint "unchanged account" subtest only if another test asserts one launch frame (about 8).

## Round 2 (2026-12-04, the last). Reviewer: Claude Sonnet 5.5 (claude-sonnet-5-5). Fix commit b3f0c43 (Codex gpt-6.2-sol, tests only).
VERDICT: APPROVE. The blocker is resolved: replay calls with the operation name and matches the wire name; recovery_error makes recovery return context.DeadlineExceeded with the receiver live, and asserts 1 check, 1 recovery with the bound context, the diagnostic and a later message.read; startup_refusal asserts 0 recoveries, 0 polls and not_member.
Non-vacuous, verified by the reviewer's scratch-copy mutations: stubbing out RecoverHandoverConfirms fails replay and recovery_error; making the non-fatal error fatal fails recovery_error (exit not_member, 0 polls).
Trims kept their guards: hosted target selection still asserts both outcomes; the join-expiry table covers unscoped, configured, zero and read-error; confirmed-checkpoints asserts writes == 1 && replies == 1.
Rare: the dropped "unchanged account" subtest used a configured account; the pre-change journal subtest still catches refusal of an unchanged configured account. No new data-loss or security issue.
Orchestrator native runs: TestHandoverRecoveryOnStartup passes 3x; wake, membership, cli and install pass (plus hostedintegration for cli and install).

## Gate results (verify-ci.sh, head b3f0c43): all green; frozen unchanged vs c6253109.

```
head b3f0c43
gotest exit=0 
gotest(contractclock) exit=0
vg1(logical) exit=0 passed (321) harness gaps (0) product failures (0) 
vg4(logical) exit=0 passed (78) harness gaps (0) product failures (0) 
vg4a(logical) exit=0 passed (28) harness gaps (0) product failures (0) 
vg5(logical) exit=0 passed (76) harness gaps (0) product failures (0) 
vg6 exit=0 passed (56) harness gaps (0) product failures (0) 
vet linux ok
vet darwin ok
vet windows ok
gofmt ok
hygiene ok
OVERALL: GREEN
```
