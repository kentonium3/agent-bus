---
affected_files: []
cycle_number: 1
mission_slug: handover-01M8ZN3Y
reproduction_command: spec-kitty agent tasks move-task WP04 --to approved --mission handover-01M8ZN3Y --agent claude:sonnet:reviewer-renata
reviewed_at: '2026-12-04T10:36:44Z'
reviewer_agent: claude:sonnet:reviewer-renata
wp_id: WP04
---

Approved by claude:sonnet:reviewer-renata: approval:WP04

4f.1 WP04 review (2026-12-04). Reviewer: Claude Sonnet 5.5 (claude-sonnet-5-5, Anthropic; agent reviewer-renata). Implementer: Codex gpt-6.2-sol (dabdba2, 53133ef, bda6aef, 3798e89, afb82c8, 48b49f0). Cross-provider per C-002.
VERDICT: APPROVE. No blockers. The reviewer ran build, vet (also contractclock) and go test on wake, cli, contracttest/gates and buildgate, and ran TestReceiverHandoverTrace on a scratch copy (both subtests pass: a dropped confirm reply plus a receiver restart replays under the original key and epoch with 1 provider call and 1 effect; the zero-byte first send recovers via reconcile with a single effect).
Properties verified:
- FR-008: keyed H1 claim, then dispatch with the claim's effect key and epoch, then confirm only when dispatch reports acceptance. A replayed, unverified, held or expired claim makes zero dispatches; rejection and ambiguity never confirm. Restart replays only the bound receiver's unsettled confirm attempts, separately from controller reopen.
- Seam closed: ProviderProof and AttachTiming.Dispatch are set only in the contractclock-tagged clockwire candidate (loopback-only fixture dispatch; proof refs constrained to ^example-(job|receipt)-N$). In production, handover reconcile returns state_conflict (fails closed) and wake never claims (dispatch nil).
- Provider double: failed keeps its meaning (accepted, then failed, one effect); a new rejected outcome writes epoch-bound provider_rejected proof with no effect; ambiguous applies the effect and reports ambiguous; a calls counter is added.
- Vectors: the activated st-i adds only the reference evidence plus bound pending_since and created_at; no new members are compared by previously frozen vectors; the confirm schema adds only busy with null data, covered by a lockout vector; ci.yml count is 73.
- Caps: all nine recomputed; only wake changed (2,310 to 2,288, measured 2,221); none raised.
- Out-of-map: only the approved handoffs, each minimal.
Notes (not folded under the lean rules; candidates for the post-merge round): (plausible) TestReceiverHandoverGates survives mutants of four client-side guards (wrong handover state, effect key, recipient, epoch binding; the fixture epoch is always 1). These are redundant with server enforcement, and table rows would fix it. (plausible) handover() runs synchronously in the poll loop (tagged fixture only). (rare) no unit test for the new double outcomes (vector-covered). (rare) RecoverHandoverConfirms logs only top-level failures. Deferred: leased/stalled H5 (#138); claims are never replayed.

## Fix round (2026-12-04): the first native gate run at 48b49f0 failed 2 of 73 slice-4 vectors. The orchestrator diagnosed them with a scratch debug matcher: ho-reconcile-scope step 5 expected the stale /data/policy/digest join shape; seat-http-pipeline step 52 never reached the lockout (only 3 failures after successful authentication, which clears the count). Codex gpt-6.2-sol fixed both in 8605558 (vector data only, zero Go lines): the joins repinned to the live slice-1 workspace-first-use shape with follow-up joins, and five consecutive 401s before the busy checks. Verified by the full gate run below; no further review round (vector-data-only change).

## Gate results (verify-ci.sh, head 8605558; both tagged receiver traces PASS; TestHostedConfigureDispatch and TestRunRecordUnsafeEntriesExitRefused pass natively)

```
head 8605558
gotest exit=0 
gotest(contractclock) exit=0
vg1(logical) exit=0 passed (321) harness gaps (0) product failures (0) 
vg4(logical) exit=0 passed (73) harness gaps (0) product failures (0) 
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
