---
affected_files: []
cycle_number: 1
mission_slug: lean-sweep-2-01M90QTQ
reproduction_command: spec-kitty agent tasks move-task WP01 --to approved --mission lean-sweep-2-01M90QTQ --agent claude:sonnet:reviewer-renata
reviewed_at: '2026-12-04T16:13:55Z'
reviewer_agent: claude:sonnet:reviewer-renata
wp_id: WP01
---

Approved by claude:sonnet:reviewer-renata: approval:WP01

#143 WP01 review (2026-12-04). Reviewer: Claude Sonnet 5.5 (claude-sonnet-5-5, Anthropic; agent reviewer-renata). Implementer: Codex gpt-6.2-sol (pins 0b64000; refactor 08892dc; FR-019 5b66980; FR-014-016 patch d58b98d, applied by the orchestrator). Cross-provider per C-002.
VERDICT: APPROVE. No blockers. Verified at d58b98d: gofmt; build; vet (default, hostedintegration, contractclock; GOOS=windows tagged contract); default WP01 package tests; hostedintegration tests for contract, cli, install and hostedtransport.
Behaviour preserved:
- FR-009: the !bound guard, the storeErr return and the session/bearer update are kept.
- FR-017: validate-before-decode is kept, with a non-vacuous control.
- FR-018: a single map; the tagged init adds re_pair_required; base entries are untouched.
- FR-019: same field names, so the wire keys are unchanged; the five keys and the Outstanding/Unresolved decodes are pinned; nil rows on error.
- FR-015: Launch returns only error, and the top-level ThreadID case is pinned.
- FR-016: Main goes through MainWithTiming.
Pins non-vacuous: the reviewer's own mutations (dropping !run.bound; removing nil-to-empty) failed their tests.
Size: production -40 (plus about -7 from the FR-014-016 patch). Contract is 1,315/1,321. FR-019 is -1 including its seam; keep it, since it removes a duplicate struct and the adapter.
Scope: no frozen schema, vector, store schema or pin changed. Outside owned_files: exactly the two orchestrator-authorized WP04 test files (cmd/agent-bus/hosted_create_test.go and internal/wake/fakes_test.go, one-line caller migrations); the orchestrator verified this against the manifest.
Notes (rare): FR-009 reads the bound flag captured at writeTarget (in sync today); t3double.CleanCapture was deleted (unused); cli.DecodeMachine is a new export (needed for reuse).
Test support +232 net in WP01. The reviewer lists trims that keep every guard (about -35 to -40 lines): merge TestHostedSeatSnapshotErrors into the adapter table (about -11); drop the redundant empty-snapshot assertion (-3); inline checkIntegrationRow (-5); simplify the recovery_test bearer-store fault (-10 to -14); collapse the null-messages and null-runs cases (-1 to -2); fold the two legacy rows (-4 to -6).
Not run by the reviewer: contractclock tests, the cross-OS matrix, the vectorgates.

## Gate results (verify-ci.sh, head d58b98d): all green (slice 4 78/78); hostedintegration tests pass for cli, install, hostedtransport and contract; frozen dirs unchanged vs c6253109.

```
head d58b98d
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

## Trim (4fef509, Codex gpt-6.2-sol, tests only): applied the reviewer's trims; test support +232 to +208; each trimmed pin still fails its recorded mutation. Native rerun green: cmd/agent-bus, cli, contract and api (default), plus cli, contract and cmd/agent-bus (hostedintegration).
