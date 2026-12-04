---
affected_files: []
cycle_number: 1
mission_slug: slice-4e1-live-harness-01M90B4B
reproduction_command:
reviewed_at: '2026-12-04T13:30:48Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

## reviewer-renata · Codex gpt-6.2-astra · 2026-12-04

WP04, cycle 1 of 2. I reviewed `ffa18e5d` by source inspection. The offline test results are driver-reported. I did not execute the live body or contact T3.

### Findings

- **Likely · blocking · bearer retained in the evidence directory.** The live suite creates its controller root under `hosted-evidence-*/suite-*/root`. `PublishT3Pairing` writes the bearer there as `t3-pairing.json`. A successful two-provider run therefore leaves two credential files in the evidence tree. The canary scan covers the named captures and `evidence.json`, so it can pass with both files present. Keep private controller state in a sibling directory and collect controller logs explicitly. [hosted_live_test.go:84](cmd/agent-bus/hosted_live_test.go#L84) · [t3_pairing_integration.go:92](internal/install/t3_pairing_integration.go#L92)
- **Plausible · blocking · free-form labels reach `evidence.json`.** `Machine` and each account value come directly from the environment. The harness checks only that they are nonempty. The writer validates row symbols, but accepts arbitrary machine and account strings. A path, email address, or unrelated credential entered as an account label survives the two-secret scan. Map approved aliases to fixed evidence symbols and reject unknown values before pairing. [hosted_live_test.go:28](cmd/agent-bus/hosted_live_test.go#L28) · [hosted_live_test.go:82](cmd/agent-bus/hosted_live_test.go#L82) · [hosted_live_guard_test.go:147](cmd/agent-bus/hosted_live_guard_test.go#L147)
- **Plausible · blocking · removal prompt after failed identity verification.** If code input or exchange fails, the bearer is empty. In that branch the harness tells Kent to stop T3 and remove the base even if he never confirmed `revoked` or the teardown witness found a different instance. The later test failure comes after the destructive instruction. Require confirmed grant disposition and a matching witness before issuing that prompt, including on the unused-grant path. [hosted_live_test.go:38](cmd/agent-bus/hosted_live_test.go#L38)
- **Rare · blocking · replay can use a different T3 origin.** Publication compares only the environment ID. Replay then rediscovers T3 from the base and loads the bearer by ID. A runtime record that changes to another loopback origin reporting the same ID can therefore redirect authenticated replay away from the witnessed origin. Bind live replay to the witnessed `(ID, origin)` before credential use. This requires no listener-identity proof. [hosted_live_test.go:92](cmd/agent-bus/hosted_live_test.go#L92) · [hosted_create_integration.go:77](internal/cli/hosted_create_integration.go#L77)
- **Rare · nonblocking · the first confirmation sits outside the 15-minute budget.** The private-terminal confirmation can wait about two minutes before `hostedRun` starts its 15-minute clock. Anchor the deadline at test entry while preserving the selector-first skip. [hosted_live_test.go:24](cmd/agent-bus/hosted_live_test.go#L24) · [hosted_create_test.go:96](cmd/agent-bus/hosted_create_test.go#L96)

### Verdicts

1. **FAIL.** The constructor extraction preserves the double’s provisioning behavior. Live setup uses the witnessed base, but replay does not enforce the witnessed T3 origin.
2. **FAIL.** All eight channel names remain required. The harness scans its argv and environment in memory and emits only symbolic scan failures. Machine and account values bypass symbol validation.
3. **FAIL.** The code enters once through the no-echo reader and is exchanged once. The harness places the bearer in the evidence tree before the scan. Actual T3 output and request-log contents remain for the authorized live run to verify.
4. **PASS for harness deletion.** The live path registers no deletion of the dedicated base, T3 home, or threads. The unsafe operator prompt is a separate teardown defect.
5. **FAIL overall.** With a successful row, teardown uses the same Lookup, thread, and bearer on both sides of revocation and rechecks the witness between them. A no-success run fails. The unused-grant branch can still prompt removal with unresolved disposition or identity.
6. **PASS by inspection.** The selector check precedes setup and terminal access. The Linux/macOS Bash step supplies the release binary to the focused suite, propagates a failed broad invocation, and requires both the selector-specific reason and the exact live-test skip marker.

REJECT
