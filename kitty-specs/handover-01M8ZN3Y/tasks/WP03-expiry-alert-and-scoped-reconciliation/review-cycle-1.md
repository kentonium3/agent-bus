---
affected_files: []
cycle_number: 1
mission_slug: handover-01M8ZN3Y
reproduction_command: spec-kitty agent tasks move-task WP03 --to approved --mission handover-01M8ZN3Y --agent claude:sonnet:reviewer-renata
reviewed_at: '2026-12-04T08:53:43Z'
reviewer_agent: claude:sonnet:reviewer-renata
wp_id: WP03
---

Approved by claude:sonnet:reviewer-renata: approval:WP03

4f.1 WP03 review (2026-12-04). Reviewer: Claude Sonnet 5.5 (claude-sonnet-5-5, Anthropic; agent reviewer-renata). Implementer: Codex gpt-6.2-sol (tests cda5c2d, implementation ab6048f). Cross-provider per C-002.
VERDICT: APPROVE. No blockers. The reviewer ran gofmt, build, vet and native go test (core, messaging, manager, api, cli); the red log shows genuine assertion failures through production paths.
Properties verified:
- H3: Due() stamps the epoch only when the current lease matches; expireHandover removes a stale index entry without acting on it. handover_uncertain clears the lease and preserves the rest; a same-deadline replacement after sampling makes no write (test). Rule order: handover_uncertain after delivery_stalled, with subject tie-break (TestDueOrder).
- Alert: a plain alert to LiveLeadAt(project, now).
- Reconcile authority: the recipient, or the delivery's current own-project lead, with the reconcile grant; session bearers only; operator and sender refused (403).
- Proof: done requires provider_received with a matching effect key. safe_to_retry requires provider_idempotent, or provider_rejected bound to the disputed epoch. Stale proof gives 409 with state unchanged. A nil verifier gives state_conflict (safe default).
- Replay: rechecks authority and proof (G1: proof unavailable is refused, proof restored gives one evidence entry; a former lead is refused). An old replay leaves a newer lease alone, and nonparty replay omits evidence.
- An absent evidence object is request_invalid (/evidence) over HTTP and usage_invalid in the CLI, with zero requests.
- MCP guard: a stored handover attempt is refused locally with no HTTP call, and consumption replay is unchanged (D51).
- Frozen vectors: the new fields are internal only; no stored or response member is added.
Out-of-map edits: exactly the three authorized (observe.go one allowlist token; reconcile.go facet enum plus the H4/H5 branch, consumption untouched; api.go ProviderProof port). The orchestrator verified this mechanically against owned_files.
Notes (not folded): (plausible, low) Due() makes an extra loadDelivery per handover index row; (rare) an empty-effect-key equality edge (the claim always sets the key); (rare) a cross-principal replay view (not reachable); (rare) with no live lead the alert is dropped, as on the existing stall path; (observation, carried to WP04) ProviderProof is nil in production until WP04's controller verifier binding lands.

## Gate results (verify-ci.sh, 2026-12-04, head ab6048f)

```
head ab6048f
gotest exit=0 
gotest(contractclock) exit=0
vg1(logical) exit=0 passed (321) harness gaps (0) product failures (0) 
vg4(logical) exit=0 passed (67) harness gaps (0) product failures (0) 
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
