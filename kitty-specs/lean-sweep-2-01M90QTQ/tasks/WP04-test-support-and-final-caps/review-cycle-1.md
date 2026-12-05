---
affected_files: []
cycle_number: 1
mission_slug: lean-sweep-2-01M90QTQ
reproduction_command: spec-kitty agent tasks move-task WP04 --to approved --mission lean-sweep-2-01M90QTQ --agent claude:sonnet:reviewer-renata
reviewed_at: '2026-12-04T19:41:03Z'
reviewer_agent: claude:sonnet:reviewer-renata
wp_id: WP04
---

Approved by claude:sonnet:reviewer-renata: approval:WP04

#143 WP04 review (2026-12-04). Reviewer: Claude Sonnet 5.5 (claude-sonnet-5-5, Anthropic; agent reviewer-renata). Implementer: Codex gpt-6.2-sol (dedup d483a93, fixture pins d2a2e8c, consolidation fe5a4c4, caps a5fe4c3). Cross-provider per C-002.
VERDICT: APPROVE. No blockers.
Dedup, verified by the reviewer's scratch-copy mutations: the removed configured join-expiry case is truly owned by TestIntentDeadline (101s); the kept Cancel write order, NotBegun default/found-zero and Handover found-zero pins are each the sole killer of their mutation.
Plausible: three kept rows (NotBegun index units; Ack/StallHeldBy/reconcile required-message errors; Wake replay/elapsed/acceptance) concede that existing tests also kill the shared mutation and were kept on a distinct-entry-point rationale. Under the 17:30Z one-owner rule they are candidates (about 10-30 lines) pending a mutation check.
Consolidations preserve behaviour: storagetest.TempStore is byte-identical to the removed copies, storage keeps its own, and no other copy remains; the certs package wraps with the same curve and arguments (the API test now verifies chain and hostname, which is stricter); the 4d readiness helpers keep the probe/exit/retry order, the 10ms retry, close-error propagation and the TLS 1.2 trust pool.
Caps recomputed from TestSizeGate: membership 4925, messaging 2421, cli 6118, install 8469, transport 530, t3double 355, wake 2280 = min(old, floor(x1.03)); contract 1,327 and launcher 797 exact; the exact check fails either side. Production 40,766 (from 40,826). Three numbers: 859 retained pins, 1 duplicate removed, 101 saved by consolidation (net +758).
Scope: no counted production file changed by WP04 (4 support files only); frozen diff empty.
Optional trims: the certs package nets +13 (revert saves about 40-65 with its trust-shape tests, unless one shared cert source is wanted); the dedup candidates (about 10-30); the readiness-helper tests (rare, about 58); the fixture wrappers (rare, about 15).
Not run by the reviewer: the loopback-blocked suites (the orchestrator runs them natively).

## Gate results (verify-ci.sh, head a5fe4c3): all green; hostedintegration and contractclock suites green natively (covering the loopback-blocked pins); size gate passes; frozen unchanged.

```
head a5fe4c3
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

## Remaining dedup (10f2850, Codex gpt-6.2-sol, tests only): mutation-checked the three conceded rows. NotBegun index units: 7 redundant pre-delete read lines removed (other tests kill every writer, shared and assignment mutation). Required-message errors: each caller-local bypass is killed only by its own case, so all are kept. Wake replay/elapsed/acceptance: pre-mission cases own them, 0 removed. Messaging and wake green natively. Final ledger: 852 kept as new coverage, 8 duplicates removed, 101 saved by consolidation, net +751 test support; production 40,826 to 40,766.
